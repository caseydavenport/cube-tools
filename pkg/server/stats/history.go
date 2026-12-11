package stats

import (
	"fmt"
	"math"
	"net/http"

	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/server/query"
	"github.com/caseydavenport/cube-tools/pkg/storage"
)

// defaultSmoothness is the smoothing reach, in drafts, when the request sets
// none. Six drafts looked right on polyverse's 48 drafts (December 2026).
const defaultSmoothness = 6

// maxSmoothness caps the reach; past it the curve is the all-time value.
const maxSmoothness = 30

// HistoryDraft names one draft on the time axis.
type HistoryDraft struct {
	Date string `json:"date"`
}

// HistorySeries is one measure over time: each draft's own value, a smoothed
// curve, and the all-time value. Percent measures are in percent.
type HistorySeries struct {
	// Points holds a value for each draft with anything to measure.
	Points []HistoryPoint `json:"points"`

	// Curve has one entry per draft, nil where no nearby draft has data.
	Curve []*CurvePoint `json:"curve"`

	// AllTime pools every draft.
	AllTime float64 `json:"all_time"`

	// Percent says the values are percentages rather than plain averages.
	Percent bool `json:"percent"`

	// HasRange says whether Curve carries a 95% range. Only rates that count
	// games or decks have one, since binomial noise describes them.
	HasRange bool `json:"has_range"`

	// WeightNoun names what a point's weight counts, such as "games".
	WeightNoun string `json:"weight_noun"`
}

// HistoryPoint is one draft's value and how many games, decks or cards it
// rests on.
type HistoryPoint struct {
	Draft  int     `json:"draft"`
	Value  float64 `json:"value"`
	Weight float64 `json:"weight"`
}

// CurvePoint is the smoothed value at one draft, with its 95% range when the
// series has one.
type CurvePoint struct {
	Value float64 `json:"value"`
	Low   float64 `json:"low,omitempty"`
	High  float64 `json:"high,omitempty"`
}

// historyMeasure says how a measure is shown: whether it's a percent, whether
// it gets a 95% range, and what its weights count.
type historyMeasure struct {
	percent    bool
	withRange  bool
	weightNoun string
}

// ratio is a measure's numerator and denominator in one draft.
type ratio struct {
	num float64
	den float64
}

// parseSmoothness reads the smoothness parameter, in drafts, defaulting to
// defaultSmoothness and rejecting values outside 1 to maxSmoothness.
func parseSmoothness(r *http.Request) (float64, error) {
	smoothness := query.GetInt(r, "smoothness")
	if smoothness == 0 {
		smoothness = defaultSmoothness
	}
	if smoothness < 1 || smoothness > maxSmoothness {
		return 0, fmt.Errorf("invalid smoothness: %d", smoothness)
	}
	return float64(smoothness), nil
}

// historyDrafts splits decks into drafts in date order, with their dates for
// the time axis.
func historyDrafts(allDecks []*storage.Deck) ([]decks.Bucket, []HistoryDraft) {
	drafts := decks.DeckBuckets(allDecks, 1, true)
	dates := make([]HistoryDraft, len(drafts))
	for i, draft := range drafts {
		dates[i] = HistoryDraft{Date: draft.Start()}
	}
	return drafts, dates
}

// historyBuilder collects per-draft numerators and denominators for named
// series, then smooths them.
type historyBuilder struct {
	numDrafts int
	ratios    map[string][]ratio
}

func newHistoryBuilder(numDrafts int) *historyBuilder {
	return &historyBuilder{numDrafts: numDrafts, ratios: map[string][]ratio{}}
}

// add adds to a series' numerator and denominator in one draft. A draft that
// never gets an add has nothing to measure, so it has no point.
func (b *historyBuilder) add(key string, draft int, num, den float64) {
	if _, ok := b.ratios[key]; !ok {
		b.ratios[key] = make([]ratio, b.numDrafts)
	}
	b.ratios[key][draft].num += num
	b.ratios[key][draft].den += den
}

// series smooths one collected series. A key never added comes back empty.
func (b *historyBuilder) series(key string, m historyMeasure, smoothness float64) *HistorySeries {
	ratios, ok := b.ratios[key]
	if !ok {
		ratios = make([]ratio, b.numDrafts)
	}
	return smoothSeries(ratios, smoothness, m)
}

// smoothSeries turns per-draft ratios into a series: each draft's own value,
// and a curve that averages every draft with Gaussian weights by distance,
// weighted by each draft's denominator.
func smoothSeries(draftRatios []ratio, smoothness float64, m historyMeasure) *HistorySeries {
	scale := 1.0
	if m.percent {
		scale = 100
	}
	series := &HistorySeries{
		Points:     []HistoryPoint{},
		Curve:      make([]*CurvePoint, len(draftRatios)),
		Percent:    m.percent,
		HasRange:   m.withRange,
		WeightNoun: m.weightNoun,
	}

	// Each draft's own value, and the all-time value pooled over every draft.
	totalNum, totalDen := 0.0, 0.0
	for i, r := range draftRatios {
		if r.den > 0 {
			series.Points = append(series.Points, HistoryPoint{Draft: i, Value: round2(scale * r.num / r.den), Weight: r.den})
		}
		totalNum += r.num
		totalDen += r.den
	}
	if totalDen > 0 {
		series.AllTime = round2(scale * totalNum / totalDen)
	}

	for i := range draftRatios {
		num, den, den2 := 0.0, 0.0, 0.0
		for j, r := range draftRatios {
			w := math.Exp(-0.5 * math.Pow(float64(i-j)/smoothness, 2))
			num += w * r.num
			den += w * r.den
			den2 += w * w * r.den
		}
		if den == 0 {
			continue
		}
		p := num / den
		point := &CurvePoint{Value: round2(scale * p)}

		// The weights spread the trials unevenly, so the range uses the
		// effective number of trials rather than the raw sum.
		if m.withRange {
			margin := 1.96 * math.Sqrt(p*(1-p)/(den*den/den2))
			point.Low = round2(scale * math.Max(0, p-margin))
			point.High = round2(scale * math.Min(1, p+margin))
		}
		series.Curve[i] = point
	}
	return series
}
