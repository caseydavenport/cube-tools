package decks

import (
	"slices"
	"sort"

	"github.com/caseydavenport/cube-tools/pkg/storage"
)

// Bucket is a run of drafts, in date order, that the stats pages summarize as
// one data point.
type Bucket struct {
	Drafts []*Draft
}

// AllDecks returns the decks of every draft in the bucket.
func (b *Bucket) AllDecks() []*storage.Deck {
	decks := []*storage.Deck{}
	for _, draft := range b.Drafts {
		decks = append(decks, draft.Decks...)
	}
	return decks
}

// Start returns the bucket's starting date, which labels time-series charts.
func (b *Bucket) Start() string {
	if len(b.Drafts) == 0 {
		return ""
	}
	return b.Drafts[0].Info.Date
}

// Draft is the decks from a single draft event, with the event's details.
type Draft struct {
	Info  storage.DraftLabel
	Decks []*storage.Deck
}

// groupDrafts groups decks by draft ID, ordered by date and then ID.
func groupDrafts(decks []*storage.Deck) []*Draft {
	byID := make(map[int]*Draft)
	var out []*Draft
	for _, deck := range decks {
		id := deck.Metadata.DraftID
		d, ok := byID[id]
		if !ok {
			info := deck.Draft
			info.ID = id
			if info.Date == "" {
				info.Date = deck.Date
			}
			d = &Draft{Info: info}
			byID[id] = d
			out = append(out, d)
		}
		d.Decks = append(d.Decks, deck)
	}
	sort.Slice(out, func(i, j int) bool { return lessDraft(out[i], out[j]) })
	return out
}

// lessDraft orders drafts by date, then by numeric ID, so same-day drafts keep
// the order they were played in.
func lessDraft(a, b *Draft) bool {
	if a.Info.Date != b.Info.Date {
		return a.Info.Date < b.Info.Date
	}
	return a.Info.ID < b.Info.ID
}

// DeckBuckets splits the given decks into non-overlapping buckets of
// bucketSize drafts, cut from the newest draft back, so the oldest drafts that
// don't fill a bucket form one shorter bucket at the start. Fewer drafts than
// bucketSize come back as one bucket. A bucketSize under 1 is treated as 1,
// since a split by zero would never advance.
func DeckBuckets(decks []*storage.Deck, bucketSize int) []Bucket {
	bucketSize = max(bucketSize, 1)
	drafts := groupDrafts(decks)

	// If the bucket size is larger than the number of drafts, return a single bucket.
	if bucketSize >= len(drafts) {
		return []Bucket{{Drafts: drafts}}
	}

	// Take bucketSize drafts at a time from the end; drafts is already in date order.
	buckets := []Bucket{}
	end := len(drafts)
	for ; end >= bucketSize; end -= bucketSize {
		buckets = append(buckets, Bucket{Drafts: slices.Clone(drafts[end-bucketSize : end])})
	}

	// Drafts left over at the old end still count, in a shorter bucket.
	if end > 0 {
		buckets = append(buckets, Bucket{Drafts: slices.Clone(drafts[:end])})
	}

	// Buckets were cut newest first, so flip them to chronological order.
	slices.Reverse(buckets)
	return buckets
}
