package stats

import (
	"fmt"
	"math"
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/server/query"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// defaultSmoothness is the smoothing reach, in drafts, when the request sets
// none. Six drafts looked right on polyverse's 48 drafts (December 2026).
const defaultSmoothness = 6

// maxSmoothness caps the reach; past it the curve is the all-time rate.
const maxSmoothness = 30

// ColorHistoryResponse is each color group's measures draft by draft, with a
// smoothed curve through them. Drafts are in date order, and every series
// indexes into them.
type ColorHistoryResponse struct {
	Drafts []HistoryDraft           `json:"drafts"`
	Groups map[string]*ColorHistory `json:"groups"`
}

// HistoryDraft names one draft on the time axis.
type HistoryDraft struct {
	Date string `json:"date"`
}

// ColorHistory is one color group's four measures over time.
type ColorHistory struct {
	Win      *HistorySeries `json:"win"`
	Build    *HistorySeries `json:"build"`
	Pick     *HistorySeries `json:"pick"`
	Devotion *HistorySeries `json:"devotion"`
}

// HistorySeries is one measure for one group: each draft's own value, a
// smoothed curve, and the all-time value, all in percent.
type HistorySeries struct {
	// Points holds a value for each draft with anything to measure.
	Points []HistoryPoint `json:"points"`

	// Curve has one entry per draft, nil where no nearby draft has data.
	Curve []*CurvePoint `json:"curve"`

	// AllTime pools every draft.
	AllTime float64 `json:"all_time"`

	// HasRange says whether Curve carries a 95% range. Only win and build
	// rates do: they count games or decks, which binomial noise describes.
	HasRange bool `json:"has_range"`
}

// HistoryPoint is one draft's value and how many games, decks, cards or
// devotion shares it rests on.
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

// ratio is a measure's numerator and denominator in one draft.
type ratio struct {
	num float64
	den float64
}

// groupRatios is one group's per-draft ratios for each measure.
type groupRatios struct {
	win      []ratio
	build    []ratio
	pick     []ratio
	devotion []ratio
}

// ColorHistoryHandler serves the per-draft color measures and their smoothed
// curves for the requested cube and deck filters.
func ColorHistoryHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &colorHistoryHandler{q: deckquery.New(store, src)}
}

type colorHistoryHandler struct {
	q *deckquery.Query
}

// ServeHTTP reads the color mode, mirror mode and smoothness, loads the
// filtered decks, and writes their history.
func (h *colorHistoryHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	colorsReq := parseColorsRequest(r)
	smoothness := query.GetInt(r, "smoothness")
	if smoothness == 0 {
		smoothness = defaultSmoothness
	}
	if err := validateColorsRequest(*colorsReq); err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	if smoothness < 1 || smoothness > maxSmoothness {
		http.Error(rw, fmt.Sprintf("invalid smoothness: %d", smoothness), http.StatusBadRequest)
		return
	}
	logrus.WithField("params", colorsReq).Info("/api/stats/color-history")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), colorsReq.DecksRequest)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for color history")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	writeJSON(rw, colorHistory(allDecks, colorsReq.ColorMode, colorsReq.Mirrors, float64(smoothness)), "color history")
}

// colorHistory splits the decks into drafts, measures every color group in
// each draft, and smooths each measure across drafts.
func colorHistory(allDecks []*storage.Deck, mode colorMode, mirrors mirrorMode, smoothness float64) *ColorHistoryResponse {
	drafts := decks.DeckBuckets(allDecks, 1, true)
	resp := &ColorHistoryResponse{Drafts: []HistoryDraft{}, Groups: map[string]*ColorHistory{}}
	ratios := map[string]*groupRatios{}

	for i, draft := range drafts {
		resp.Drafts = append(resp.Drafts, HistoryDraft{Date: draft.Start()})
		draftDecks := draft.AllDecks()
		rows := colorsForDecks(draftDecks, mode, mirrors, 0).Data

		// Build % and pick % divide by the whole draft, so a group missing
		// from a draft still gets a zero there.
		knownDecks := float64(len(decksWithKnownColors(draftDecks)))
		totalCards := 0.0
		for _, row := range rows {
			totalCards += float64(row.Cards)
		}

		for group, row := range rows {
			g := ratiosFor(ratios, group, len(drafts))
			games := float64(row.Wins + row.Losses + row.Draws)
			g.win[i] = ratio{float64(row.Wins) + float64(row.Draws)/2, games}
			g.pick[i] = ratio{float64(row.Cards), totalCards}
			devotion := 0.0
			for _, share := range row.DeckPercentages {
				devotion += share
			}
			g.devotion[i] = ratio{devotion, float64(len(row.DeckPercentages))}
			g.build[i] = ratio{float64(row.NumDecks), knownDecks}
		}

		// Groups seen in other drafts but not this one were built zero times here.
		for group, g := range ratios {
			if _, ok := rows[group]; !ok {
				g.build[i] = ratio{0, knownDecks}
				g.pick[i] = ratio{0, totalCards}
			}
		}
	}

	for group, g := range ratios {
		resp.Groups[group] = &ColorHistory{
			Win:      smoothSeries(g.win, smoothness, true),
			Build:    smoothSeries(g.build, smoothness, true),
			Pick:     smoothSeries(g.pick, smoothness, false),
			Devotion: smoothSeries(g.devotion, smoothness, false),
		}
	}
	return resp
}

// ratiosFor returns a group's ratios, adding them the first time the group
// appears. A group first seen in a later draft was built zero times in the
// earlier ones, so it copies their build and pick denominators.
func ratiosFor(ratios map[string]*groupRatios, group string, numDrafts int) *groupRatios {
	if g, ok := ratios[group]; ok {
		return g
	}
	added := &groupRatios{
		win:      make([]ratio, numDrafts),
		build:    make([]ratio, numDrafts),
		pick:     make([]ratio, numDrafts),
		devotion: make([]ratio, numDrafts),
	}

	// Earlier drafts didn't have this group, so it was built zero times
	// there: copy those drafts' denominators from any group already seen.
	for _, other := range ratios {
		for i := range numDrafts {
			added.build[i].den = other.build[i].den
			added.pick[i].den = other.pick[i].den
		}
		break
	}
	ratios[group] = added
	return added
}

// smoothSeries turns per-draft ratios into a series: each draft's own value,
// and a curve that averages every draft with Gaussian weights by distance,
// weighted by each draft's denominator. withRange adds a binomial 95% range.
func smoothSeries(draftRatios []ratio, smoothness float64, withRange bool) *HistorySeries {
	series := &HistorySeries{Points: []HistoryPoint{}, Curve: make([]*CurvePoint, len(draftRatios)), HasRange: withRange}
	totalNum, totalDen := 0.0, 0.0
	for i, r := range draftRatios {
		if r.den > 0 {
			series.Points = append(series.Points, HistoryPoint{Draft: i, Value: pct(r.num, r.den), Weight: r.den})
		}
		totalNum += r.num
		totalDen += r.den
	}
	if totalDen > 0 {
		series.AllTime = pct(totalNum, totalDen)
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
		point := &CurvePoint{Value: round2(100 * p)}

		// The weights spread the trials unevenly, so the range uses the
		// effective number of trials rather than the raw sum.
		if withRange {
			margin := 1.96 * math.Sqrt(p*(1-p)/(den*den/den2))
			point.Low = round2(100 * math.Max(0, p-margin))
			point.High = round2(100 * math.Min(1, p+margin))
		}
		series.Curve[i] = point
	}
	return series
}
