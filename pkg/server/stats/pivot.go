package stats

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/sirupsen/logrus"

	"github.com/caseydavenport/cube-tools/pkg/design"
	"github.com/caseydavenport/cube-tools/pkg/search"
	"github.com/caseydavenport/cube-tools/pkg/server"
	"github.com/caseydavenport/cube-tools/pkg/server/deckquery"
	"github.com/caseydavenport/cube-tools/pkg/server/decks"
	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

// The pivot engine groups decks or games by a dimension, measures a win-rate record, and optionally filters or splits by a second dimension. It overlaps colors.go and color_matchups.go on purpose.

// dnaTag is the Cube Cobra tag marking signature build-around cards.
const dnaTag = "🧬"

// PivotDimension names a way to key a deck (or its opponent). For color dims,
// Granularity picks mono/dual/trio and ColorMode picks inclusive/exact/primary.
type PivotDimension struct {
	Dim         string    `json:"dim"`
	Granularity int       `json:"granularity"`
	ColorMode   colorMode `json:"color_mode"`
}

// PivotPredicate is one filter on the deck population: does Dim's value satisfy
// Op against Value.
type PivotPredicate struct {
	Dim   string `json:"dim"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

// PivotRequest is the pivot query: what to group and split by, which decks to include, and the confidence of the intervals.
type PivotRequest struct {
	Start      string           `json:"start"`
	End        string           `json:"end"`
	GroupBy    PivotDimension   `json:"group_by"`
	SplitBy    PivotDimension   `json:"split_by"`
	BucketSize int              `json:"bucket_size"`
	Predicates []PivotPredicate `json:"predicates"`

	// Match is the page's deck filter. Like Predicates, it narrows only the
	// subject decks.
	Match string `json:"match,omitempty"`

	// ExcludePlayers drops these players entirely - both their own decks and
	// any game played against them - so a few heavy, outlier players can be
	// removed from the aggregate rather than skewing it.
	ExcludePlayers []string `json:"exclude_players,omitempty"`

	// Confidence level for the per-cell win-rate interval (0,1). Defaults to
	// defaultConfidence. See confidence.go.
	Confidence float64 `json:"confidence"`
}

// PivotCell is one group×split record: the shared win-rate Record plus how
// many distinct decks it covers. deckSet is internal bookkeeping for that
// count; it isn't serialized.
type PivotCell struct {
	Record

	Decks   int             `json:"decks"`
	deckSet map[string]bool `json:"-"`
}

// PivotRow is one group of the pivot with a cell per split column.
type PivotRow struct {
	Key   string                `json:"key"`
	Label string                `json:"label"`
	Cells map[string]*PivotCell `json:"cells"`
}

// PivotResponse is the pivot table: the rows, and the split columns their cells are keyed by.
type PivotResponse struct {
	GroupBy string      `json:"group_by"`
	SplitBy string      `json:"split_by"`
	Columns []string    `json:"columns"`
	Rows    []*PivotRow `json:"rows"`
}

// PivotHandler serves the pivot table for the POSTed request over the cube's decks.
func PivotHandler(store storage.DeckStorage, src types.CubeSource) http.Handler {
	return &pivotHandler{q: deckquery.New(store, src)}
}

type pivotHandler struct {
	q *deckquery.Query
}

// ServeHTTP decodes the pivot request, aggregates the decks, and writes the table as JSON.
func (h *pivotHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(rw, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PivotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(rw, fmt.Sprintf("invalid JSON: %v", err), http.StatusBadRequest)
		return
	}
	logrus.WithField("params", req).Info("/api/stats/pivot")

	cubeID := server.CubeFromRequest(r)

	// Cube cards carry the richer oracle text and Tags, so composition dims
	// prefer them over the deck's own (possibly sparser) card copies.
	cubeCards := make(map[string]types.Card)
	if cube, err := h.q.Cube(cubeID); err != nil {
		logrus.WithError(err).Warn("could not load cube for pivot, composition uses the decks' own cards")
	} else {
		for _, c := range cube.Cards {
			cubeCards[c.Name] = c
		}
	}

	// The deck filter and predicates pick the subject decks. Opponents come from
	// every deck in the date range, so they resolve even when a filter would
	// exclude them as subjects.
	allDecks, err := h.q.Decks(cubeID, &storage.DecksRequest{Start: req.Start, End: req.End})
	if err != nil {
		http.Error(rw, "could not load decks", http.StatusInternalServerError)
		return
	}
	subjects := allDecks
	if req.Match != "" {
		subjects, err = h.q.Decks(cubeID, &storage.DecksRequest{Start: req.Start, End: req.End, Match: req.Match})
		if err != nil {
			http.Error(rw, "could not load decks", http.StatusInternalServerError)
			return
		}
	}

	pkgs, err := pivotPackages(h.q, cubeID, req.Predicates)
	if err != nil {
		logrus.WithError(err).Error("could not load design graph")
		http.Error(rw, "could not load design graph", http.StatusInternalServerError)
		return
	}

	resp := computePivot(allDecks, subjects, &req, cubeCards, pkgs)

	writeJSON(rw, resp, "pivot")
}

// pivotPackages loads the cube's resolved packages when a card query
// predicate has a package: term, and returns nil otherwise.
func pivotPackages(q *deckquery.Query, cubeID string, preds []PivotPredicate) ([]design.PackageCards, error) {
	for _, p := range preds {
		if p.Dim == "card_query" && searchUsesPackages(p.Value) {
			return q.Packages(cubeID, p.Value)
		}
	}
	return nil, nil
}

// computePivot aggregates the subject decks' games into the request's group and
// split cells. allDecks is the whole date range: opponents and time bucket
// boundaries come from it, so narrowing the subjects with the deck filter
// doesn't lose an opponent or move a bucket's dates. A bucket with no subject
// games still gets no row or column.
func computePivot(allDecks, subjects []*storage.Deck, req *PivotRequest, cubeCards map[string]types.Card, pkgs []design.PackageCards) *PivotResponse {
	idx := storage.NewOpponentIndex(allDecks)

	// A time dimension needs a stable draft->bucket label map, built over the
	// whole population so the axis doesn't shift when predicates change.
	var draftBucket map[int]string
	if req.GroupBy.Dim == "time" || req.SplitBy.Dim == "time" {
		draftBucket = buildDraftBuckets(allDecks, req.BucketSize)
	}

	groupKeyer := deckKeyer(req.GroupBy, draftBucket, cubeCards)

	// The split can be opponent-derived (per game) or deck-derived (constant per
	// deck). splitLevel tells the loop which path to take.
	splitLevel := ""
	var splitKeyer func(*storage.Deck) []string
	switch {
	case req.SplitBy.Dim == "":
		// No split; only the overall column.
	case strings.HasPrefix(req.SplitBy.Dim, "opponent_"):
		splitLevel = "opponent"
		splitKeyer = opponentKeyer(req.SplitBy, cubeCards)
	default:
		splitLevel = "deck"
		splitKeyer = deckKeyer(req.SplitBy, draftBucket, cubeCards)
	}

	excluded := make(map[string]bool, len(req.ExcludePlayers))
	for _, p := range req.ExcludePlayers {
		excluded[strings.ToLower(p)] = true
	}

	rows := map[string]*PivotRow{}
	colsSet := map[string]bool{}

	getCell := func(rowKey, colKey string) *PivotCell {
		row, ok := rows[rowKey]
		if !ok {
			row = &PivotRow{Key: rowKey, Label: rowKey, Cells: map[string]*PivotCell{}}
			rows[rowKey] = row
		}
		cell, ok := row.Cells[colKey]
		if !ok {
			cell = &PivotCell{deckSet: map[string]bool{}}
			row.Cells[colKey] = cell
		}
		return cell
	}

	for _, d := range subjects {
		if excluded[strings.ToLower(d.Player)] {
			continue
		}
		if !deckPasses(d, req.Predicates, cubeCards, pkgs) {
			continue
		}
		groupKeys := groupKeyer(d)
		if len(groupKeys) == 0 {
			continue
		}
		var deckSplitKeys []string
		if splitLevel == "deck" {
			deckSplitKeys = splitKeyer(d)
		}
		deckID := fmt.Sprintf("%d|%s", d.Metadata.DraftID, d.Player)

		for _, g := range d.Games {
			if excluded[strings.ToLower(g.Opponent)] {
				continue
			}
			outcome := gameOutcome(g, d)

			// Overall column, counted once per group key.
			for _, gk := range groupKeys {
				addOutcome(getCell(gk, ""), outcome, deckID)
			}

			if splitLevel == "" {
				continue
			}
			splitKeys := deckSplitKeys
			if splitLevel == "opponent" {
				opp, ok := idx.OpponentDeck(d, g.Opponent)
				if !ok {
					continue
				}
				splitKeys = splitKeyer(opp)
			}
			for _, sk := range splitKeys {
				colsSet[sk] = true
				for _, gk := range groupKeys {
					addOutcome(getCell(gk, sk), outcome, deckID)
				}
			}
		}
	}

	// Finalize win percentages, Bayes rates, intervals, and distinct-deck counts.
	z := zForConfidence(req.Confidence)
	prior := pivotPriorGames(req.GroupBy)
	for _, row := range rows {
		for _, cell := range row.Cells {
			cell.Finalize()
			cell.SetBayesian(prior)
			cell.SetInterval(z)
			cell.Decks = len(cell.deckSet)
		}
	}

	return &PivotResponse{
		GroupBy: req.GroupBy.Dim,
		SplitBy: req.SplitBy.Dim,
		Columns: orderColumns(colsSet, req.SplitBy),
		Rows:    orderRows(rows, req.GroupBy),
	}
}

// addOutcome counts one game's outcome ("W", "L" or anything else for a draw)
// in the cell, and records the deck it came from.
func addOutcome(c *PivotCell, outcome, deckID string) {
	switch outcome {
	case "W":
		c.Wins++
	case "L":
		c.Losses++
	default:
		c.Draws++
	}
	c.deckSet[deckID] = true
}

// gameOutcome classifies a game from deck d's perspective: "W", "L", or "D".
// The stored won and tie flags decide it, so a loss in a match recorded
// without an opponent, whose winner name is empty, still counts as a loss.
func gameOutcome(g types.Game, d *storage.Deck) string {
	switch {
	case g.Tie:
		return "D"

	// Decks built in memory may set only the winner's name, so check it too.
	case g.Won || (g.Winner != "" && g.Winner == d.Player):
		return "W"
	default:
		return "L"
	}
}

// colorModeOf is the dimension's color mode, exact when unset.
func colorModeOf(dim PivotDimension) colorMode {
	if dim.ColorMode == "" {
		return ColorModeExact
	}
	return dim.ColorMode
}

// granularityOf is the dimension's color count (mono, dual or trio), clamped to 1 through 3.
func granularityOf(dim PivotDimension) int {
	if dim.Granularity < 1 {
		return 1
	}
	if dim.Granularity > 3 {
		return 3
	}
	return dim.Granularity
}

// deckKeyer returns a function mapping a deck to zero or more keys for the given
// dimension. A deck can produce several keys (inclusive color mode, multiple
// labels); an empty result drops the deck from that dimension.
func deckKeyer(dim PivotDimension, draftBucket map[int]string, cubeCards map[string]types.Card) func(*storage.Deck) []string {
	switch dim.Dim {
	case "color":
		return func(d *storage.Deck) []string {
			return colorGroups(d, colorModeOf(dim), granularityOf(dim))
		}
	case "archetype":
		return func(d *storage.Deck) []string {
			if d.MacroArchetype == "" {
				return nil
			}
			return []string{d.MacroArchetype}
		}
	case "label":
		return func(d *storage.Deck) []string { return d.Labels }
	case "player":
		return func(d *storage.Deck) []string {
			if d.Player == "" || d.IsAnonymous() {
				return nil
			}
			return []string{d.Player}
		}
	case "playgroup":
		return func(d *storage.Deck) []string { return []string{d.GetPlayGroup()} }
	case "time":
		return func(d *storage.Deck) []string {
			if b, ok := draftBucket[d.Metadata.DraftID]; ok {
				return []string{b}
			}
			return nil
		}
	}
	if isCompositionDim(dim.Dim) {
		return func(d *storage.Deck) []string {
			// A deck recorded without a list would land in a bogus zero bucket.
			if !hasDecklist(d) {
				return nil
			}
			return []string{compBucketLabel(dim.Dim, composition(d, cubeCards).value(dim.Dim))}
		}
	}
	return func(*storage.Deck) []string { return nil }
}

// opponentKeyer maps an opponent's deck to split keys for an "opponent_*" dim:
// color identity for opponent_color, composition buckets for the rest. Decks
// with no recorded mainboard produce no composition key rather than a bogus
// zero bucket.
func opponentKeyer(dim PivotDimension, cubeCards map[string]types.Card) func(*storage.Deck) []string {
	if dim.Dim == "opponent_color" {
		return func(opp *storage.Deck) []string {
			return colorGroups(opp, colorModeOf(dim), granularityOf(dim))
		}
	}
	base := strings.TrimPrefix(dim.Dim, "opponent_")
	switch {
	case base == "archetype":
		return func(opp *storage.Deck) []string {
			if opp.MacroArchetype == "" {
				return nil
			}
			return []string{opp.MacroArchetype}
		}
	case base == "playgroup":
		return func(opp *storage.Deck) []string { return []string{opp.GetPlayGroup()} }
	case isCompositionDim(base):
		return func(opp *storage.Deck) []string {
			if !hasDecklist(opp) {
				return nil
			}
			return []string{compBucketLabel(base, composition(opp, cubeCards).value(base))}
		}
	}
	return func(*storage.Deck) []string { return nil }
}

// buildDraftBuckets maps each draft ID to a bucket label (the bucket's start
// date), reusing the shared discrete bucketing.
func buildDraftBuckets(allDecks []*storage.Deck, bucketSize int) map[int]string {
	if bucketSize < 1 {
		bucketSize = 1
	}
	out := map[int]string{}
	for _, b := range decks.DeckBuckets(allDecks, bucketSize, true) {
		label := b.Start()
		for _, draft := range b.Drafts {
			out[draft.Info.ID] = label
		}
	}
	return out
}

// isCompositionDim reports whether dim is one of the per-deck count dimensions
// that deckComposition measures.
func isCompositionDim(dim string) bool {
	switch dim {
	case "removal", "interaction", "counterspell", "creatures", "multicolor", "lands", "dna", "avg_cmc":
		return true
	}
	return false
}

// deckComposition holds per-deck counts over the nonland mainboard, plus the
// land count and average mana value.
type deckComposition struct {
	Removal      int
	Interaction  int
	Counterspell int
	Creatures    int
	Multicolor   int
	Lands        int
	DNA          int
	AvgCMC       float64
}

// value is the count (or average mana value) for a composition dimension, 0 for any other.
func (c deckComposition) value(dim string) float64 {
	switch dim {
	case "removal":
		return float64(c.Removal)
	case "interaction":
		return float64(c.Interaction)
	case "counterspell":
		return float64(c.Counterspell)
	case "creatures":
		return float64(c.Creatures)
	case "multicolor":
		return float64(c.Multicolor)
	case "lands":
		return float64(c.Lands)
	case "dna":
		return float64(c.DNA)
	case "avg_cmc":
		return c.AvgCMC
	}
	return 0
}

// composition counts the deck's mainboard by classifier. A card the cube also
// holds is read from the cube's copy, which carries the fuller oracle text and tags.
func composition(d *storage.Deck, cubeCards map[string]types.Card) deckComposition {
	comp := deckComposition{}
	cmcSum, nonland := 0, 0
	for _, deckCard := range d.Mainboard {
		card := deckCard
		if cubeCard, ok := cubeCards[deckCard.Name]; ok {
			card = cubeCard
		}
		if card.IsLand() {
			comp.Lands++
			continue
		}
		nonland++
		cmcSum += card.CMC
		if card.IsRemoval() {
			comp.Removal++
		}
		if card.IsInteraction() {
			comp.Interaction++
		}
		if card.IsCounterspell() {
			comp.Counterspell++
		}
		if card.IsCreature() {
			comp.Creatures++
		}
		if len(card.Colors) >= 2 {
			comp.Multicolor++
		}
		if slices.Contains(card.Tags, dnaTag) {
			comp.DNA++
		}
	}
	if nonland > 0 {
		comp.AvgCMC = float64(cmcSum) / float64(nonland)
	}
	return comp
}

// compBucketLabel buckets a numeric composition value into a range label for use
// as a group/split key. Creatures, lands, and multicolor get their own schemes
// centered on where limited decks actually sit (10-16 creatures, 15-17 lands,
// most decks 0-2 gold); the default 0-2/3-5/6-8/9+ fits spell counts like
// removal and interaction.
func compBucketLabel(dim string, v float64) string {
	whole := int(v)
	switch dim {
	case "avg_cmc":
		lo := math.Floor(v*2) / 2
		return fmt.Sprintf("%.1f-%.1f", lo, lo+0.5)
	case "creatures":
		switch {
		case whole <= 8:
			return "0-8"
		case whole <= 11:
			return "9-11"
		case whole <= 14:
			return "12-14"
		default:
			return "15+"
		}
	case "lands":
		switch {
		case whole <= 14:
			return "0-14"
		case whole <= 16:
			return "15-16"
		default:
			return "17+"
		}
	case "multicolor":
		switch {
		case whole == 0:
			return "0"
		case whole <= 2:
			return "1-2"
		default:
			return "3+"
		}
	}
	switch {
	case whole <= 2:
		return "0-2"
	case whole <= 5:
		return "3-5"
	case whole <= 8:
		return "6-8"
	default:
		return "9+"
	}
}

// deckPasses reports whether a deck satisfies every predicate (implicit AND).
func deckPasses(d *storage.Deck, preds []PivotPredicate, cubeCards map[string]types.Card, pkgs []design.PackageCards) bool {
	for _, p := range preds {
		if !predicatePasses(d, p, cubeCards, pkgs) {
			return false
		}
	}
	return true
}

// predicatePasses reports whether a deck satisfies one predicate. A predicate on
// a dimension the engine doesn't know, or a numeric one with an unparseable
// value, passes every deck rather than emptying the table.
func predicatePasses(d *storage.Deck, p PivotPredicate, cubeCards map[string]types.Card, pkgs []design.PackageCards) bool {
	switch p.Dim {
	case "color":
		return colorPredicatePasses(d.GetColors(), p.Op, strings.ToUpper(p.Value))
	case "archetype":
		return compareString(d.MacroArchetype, p.Op, p.Value)
	case "player":
		return compareString(d.Player, p.Op, p.Value)
	case "playgroup":
		return compareString(d.GetPlayGroup(), p.Op, p.Value)
	case "label":
		has := slices.ContainsFunc(d.Labels, func(l string) bool { return strings.EqualFold(l, p.Value) })
		if p.Op == "neq" {
			return !has
		}
		return has
	case "card_query":
		q, err := search.Compile(p.Value, search.TargetDecks)
		if err != nil {
			return false
		}
		m := q.MatchDeck(d, search.DeckOptions{Packages: pkgs})
		if p.Op == "excludes" {
			return !m
		}
		return m
	}
	if !isCompositionDim(p.Dim) {
		return true
	}
	want, err := strconv.ParseFloat(p.Value, 64)
	if err != nil {
		return true
	}

	// A deck without a list has unknown counts, not zero, so it fails every composition test.
	if !hasDecklist(d) {
		return false
	}
	return compareNumber(composition(d, cubeCards).value(p.Dim), p.Op, want)
}

// colorPredicatePasses reports whether the deck's colors include every letter
// in want, or with op "excludes", none of them.
func colorPredicatePasses(colors types.ColorIdentity, op, want string) bool {
	for _, c := range want {
		if colors[string(c)] == (op == "excludes") {
			return false
		}
	}
	return true
}

// compareString compares case-insensitively: "neq" negates, anything else is equality.
func compareString(got, op, want string) bool {
	if op == "neq" {
		return !strings.EqualFold(got, want)
	}
	return strings.EqualFold(got, want)
}

// compareNumber applies op ("lte", "eq", or anything else for at least) to the value.
func compareNumber(got float64, op string, want float64) bool {
	switch op {
	case "lte":
		return got <= want
	case "eq":
		return got == want

	// gte
	default:
		return got >= want
	}
}

// orderColumns returns the column keys in display order, with the overall ("")
// column always first.
func orderColumns(colsSet map[string]bool, dim PivotDimension) []string {
	keys := make([]string, 0, len(colsSet))
	for k := range colsSet {
		keys = append(keys, k)
	}
	sortKeys(keys, dim.Dim)
	return append([]string{""}, keys...)
}

// orderRows sorts rows by the dimension's natural order (color WUBRG, time/comp
// ascending) and by overall win% descending for unordered dims (archetype,
// player, label).
func orderRows(rows map[string]*PivotRow, dim PivotDimension) []*PivotRow {
	out := make([]*PivotRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, r)
	}
	switch {
	case dim.Dim == "color" || dim.Dim == "time" || isCompositionDim(dim.Dim):
		keys := make([]string, len(out))
		for i, r := range out {
			keys[i] = r.Key
		}
		rank := keyRanks(keys, dim.Dim)
		sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Key] < rank[out[j].Key] })
	default:
		sort.SliceStable(out, func(i, j int) bool {
			return overallWinPct(out[i]) > overallWinPct(out[j])
		})
	}
	return out
}

// overallWinPct is the Bayes win rate of a row's unsplit cell, which ranks
// rows that have no natural order.
func overallWinPct(r *PivotRow) float64 {
	if c, ok := r.Cells[""]; ok {
		return c.BayesianWinPercent
	}
	return 0
}

// pivotPriorGames is the Bayes prior for the cells of a pivot grouped by dim,
// matching the measured prior of the table that dimension mirrors. Time and
// numeric dimensions use the archetype prior, the middle of the measured ones.
func pivotPriorGames(dim PivotDimension) float64 {
	switch dim.Dim {
	case "color":
		return bayesPriorGames(dim.ColorMode)
	case "player":
		return playerBayesPriorGames
	default:
		return archetypeBayesPriorGames
	}
}

// sortKeys orders keys in place by the dimension's natural order.
func sortKeys(keys []string, dim string) {
	rank := keyRanks(keys, dim)
	sort.SliceStable(keys, func(i, j int) bool { return rank[keys[i]] < rank[keys[j]] })
}

// keyRanks assigns each key a sortable rank based on the dimension: color keys
// by WUBRG position, composition/time by their leading number, everything else
// alphabetically. Opponent dims rank the same as their subject counterparts.
func keyRanks(keys []string, dim string) map[string]float64 {
	dim = strings.TrimPrefix(dim, "opponent_")
	rank := map[string]float64{}
	switch {
	case dim == "color":
		for _, k := range keys {
			rank[k] = colorRank(k)
		}
	case isCompositionDim(dim):
		for _, k := range keys {
			rank[k] = leadingNumber(k)
		}

	// time (dates sort lexically) and any alpha dim
	default:
		sorted := append([]string{}, keys...)
		sort.Strings(sorted)
		for i, k := range sorted {
			rank[k] = float64(i)
		}
	}
	return rank
}

// colorRank turns a color key like "WU" into a sortable number: shorter
// identities first, then WUBRG order within a length.
func colorRank(key string) float64 {
	r := float64(len(key)) * 100000
	for _, c := range key {
		r = r*10 + float64(strings.IndexRune("WUBRG", c)+1)
	}
	return r
}

// leadingNumber parses the number a bucket label starts with ("12-14" is 12,
// "15+" is 15, "0.5-1.0" is 0.5). A label with no leading number sorts last.
func leadingNumber(key string) float64 {
	end := 0
	for end < len(key) && (key[end] == '.' || (key[end] >= '0' && key[end] <= '9')) {
		end++
	}
	if end == 0 {
		return math.MaxFloat64
	}
	n, err := strconv.ParseFloat(key[:end], 64)
	if err != nil {
		return math.MaxFloat64
	}
	return n
}

// searchUsesPackages reports whether a deck search has a package: term.
func searchUsesPackages(match string) bool {
	q, err := search.Compile(match, search.TargetDecks)
	return err == nil && q.UsesPackages()
}
