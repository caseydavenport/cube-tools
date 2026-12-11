package stats

import (
	"net/http"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// The archetype history's measures, keyed by the name the response uses.
var archetypeHistoryMeasures = map[string]historyMeasure{
	"win":        {percent: true, withRange: true, weightNoun: "games"},
	"build":      {percent: true, withRange: true, weightNoun: "decks"},
	"winning":    {percent: true, withRange: true, weightNoun: "decks"},
	"trophy":     {percent: true, withRange: true, weightNoun: "decks"},
	"last_place": {percent: true, withRange: true, weightNoun: "decks"},
	"mana_value": {weightNoun: "decks"},
}

// ArchetypeHistoryResponse is each archetype's and tag's measures draft by
// draft, with a smoothed curve through them.
type ArchetypeHistoryResponse struct {
	Drafts []HistoryDraft `json:"drafts"`

	// Groups maps each archetype or tag to its series by measure name.
	Groups map[string]map[string]*HistorySeries `json:"groups"`
}

// ArchetypeHistoryHandler serves the per-draft archetype measures and their
// smoothed curves for the requested cube and deck filters.
func ArchetypeHistoryHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &archetypeHistoryHandler{q: deckquery.New(store, src)}
}

type archetypeHistoryHandler struct {
	q *deckquery.Query
}

// ServeHTTP reads the smoothness, loads the filtered decks, and writes their
// archetype history.
func (h *archetypeHistoryHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	decksReq := decks.ParseDecksRequest(r)
	smoothness, err := parseSmoothness(r)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	logrus.WithField("params", decksReq).Info("/api/stats/archetype-history")

	allDecks, err := h.q.Decks(server.CubeFromRequest(r), decksReq)
	if err != nil {
		logrus.WithError(err).Error("could not load decks for archetype history")
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	writeJSON(rw, archetypeHistory(allDecks, smoothness), "archetype history")
}

// archetypeHistory measures every archetype and tag in each draft and smooths
// each measure across drafts.
func archetypeHistory(allDecks []*storage.Deck, smoothness float64) *ArchetypeHistoryResponse {
	drafts, dates := historyDrafts(allDecks)

	// First measure every draft, to learn every label that ever appears.
	draftRows := make([]map[string]*ArchetypeStats, len(drafts))
	groups := map[string]bool{}
	for i, draft := range drafts {
		draftRows[i] = archetypeStatsForDecks(draft.AllDecks(), 0).Archetypes
		for group := range draftRows[i] {
			groups[group] = true
		}
	}

	builder := newHistoryBuilder(len(drafts))
	for i, draft := range drafts {
		draftDecks := float64(len(draft.AllDecks()))
		finishes := playedThreeRounds(draft.AllDecks())
		for group := range groups {
			row, ok := draftRows[i][group]

			// A label missing from a draft was built zero times there, and
			// has no games or finishes to measure.
			if !ok || row.Count == 0 {
				builder.add(group+"/build", i, 0, draftDecks)
				continue
			}
			count := float64(row.Count)
			builder.add(group+"/win", i, float64(row.Wins)+float64(row.Draws)/2, float64(row.Wins+row.Losses+row.Draws))
			builder.add(group+"/build", i, count, draftDecks)
			builder.add(group+"/winning", i, float64(row.Winning), count)

			// A 3-0 or 0-3 finish takes three rounds, so drafts with fewer
			// don't count toward those rates at all.
			if finishes {
				builder.add(group+"/trophy", i, float64(row.Trophies), count)
				builder.add(group+"/last_place", i, float64(row.LastPlace), count)
			}

			// The row holds the average, so multiplying back gives the sum.
			builder.add(group+"/mana_value", i, row.AvgCMC*float64(row.numCMCDecks), float64(row.numCMCDecks))
		}
	}

	resp := &ArchetypeHistoryResponse{Drafts: dates, Groups: map[string]map[string]*HistorySeries{}}
	for group := range groups {
		resp.Groups[group] = map[string]*HistorySeries{}
		for name, m := range archetypeHistoryMeasures {
			resp.Groups[group][name] = builder.series(group+"/"+name, m, smoothness)
		}
	}
	return resp
}

// playedThreeRounds reports whether any deck in the draft played three
// matches, the fewest a trophy or last place needs. Two-player drafts, short
// pods and drafts recorded only as game tallies don't.
func playedThreeRounds(draftDecks []*storage.Deck) bool {
	for _, d := range draftDecks {
		if d.MatchWins()+d.MatchLosses()+d.MatchDraws() >= 3 {
			return true
		}
	}
	return false
}
