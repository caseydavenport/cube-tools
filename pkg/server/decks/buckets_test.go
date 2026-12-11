package decks

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/caseydavenport/cube-tools/pkg/storage"
	"github.com/caseydavenport/cube-tools/pkg/types"
)

func makeDeck(player string, draftID int, date string, games []types.Game) *storage.Deck {
	d := &storage.Deck{}
	d.Player = player
	d.Date = date
	d.Metadata.DraftID = draftID
	d.Draft = storage.DraftLabel{ID: draftID, Date: date}
	d.Games = games
	return d
}

func TestBucketsOrderNumericIDs(t *testing.T) {
	// Same-date drafts order by numeric ID (9 before 10, not as strings),
	// and date comes before ID.
	decks := []*storage.Deck{
		makeDeck("Freddie", 2, "2024-02-01", nil),
		makeDeck("Freddie", 10, "2024-01-01", nil),
		makeDeck("Freddie", 9, "2024-01-01", nil),
		makeDeck("Ozzy", 1, "2024-03-01", nil),
	}
	var ids []int
	for _, b := range DeckBuckets(decks, 1) {
		ids = append(ids, b.Drafts[0].Info.ID)
	}
	assert.Equal(t, []int{9, 10, 2, 1}, ids)
}

func TestBucketAllDecks(t *testing.T) {
	d1 := makeDeck("Freddie", 1, "2024-01-01", nil)
	d2 := makeDeck("Ozzy", 1, "2024-01-01", nil)
	d3 := makeDeck("Stevie", 2, "2024-01-02", nil)

	b := Bucket{Drafts: []*Draft{
		{Decks: []*storage.Deck{d1, d2}},
		{Decks: []*storage.Deck{d3}},
	}}

	all := b.AllDecks()
	assert.Equal(t, 3, len(all))
}

func TestDeckBuckets_Basic(t *testing.T) {
	// 4 drafts, bucket size 2 → 2 buckets
	decks := []*storage.Deck{
		makeDeck("Freddie", 1, "2024-01-01", nil),
		makeDeck("Ozzy", 1, "2024-01-01", nil),
		makeDeck("Freddie", 2, "2024-02-01", nil),
		makeDeck("Ozzy", 2, "2024-02-01", nil),
		makeDeck("Freddie", 3, "2024-03-01", nil),
		makeDeck("Ozzy", 3, "2024-03-01", nil),
		makeDeck("Freddie", 4, "2024-04-01", nil),
		makeDeck("Ozzy", 4, "2024-04-01", nil),
	}

	buckets := DeckBuckets(decks, 2)
	assert.Equal(t, 2, len(buckets))

	// First bucket should be the earlier drafts (chronological order)
	assert.Equal(t, "2024-01-01", buckets[0].Drafts[0].Info.Date)

	// Second bucket should be the later drafts
	assert.Equal(t, "2024-04-01", buckets[1].Drafts[len(buckets[1].Drafts)-1].Info.Date)
}

// TestDeckBuckets_RemainderIsAShortOldestBucket checks that drafts left over
// after cutting full buckets from the newest end form one shorter bucket at
// the start, rather than being dropped.
func TestDeckBuckets_RemainderIsAShortOldestBucket(t *testing.T) {
	decks := []*storage.Deck{
		makeDeck("Freddie", 1, "2024-01-01", nil),
		makeDeck("Freddie", 2, "2024-02-01", nil),
		makeDeck("Freddie", 3, "2024-03-01", nil),
		makeDeck("Freddie", 4, "2024-04-01", nil),
		makeDeck("Freddie", 5, "2024-05-01", nil),
	}

	var ids [][]int
	for _, b := range DeckBuckets(decks, 2) {
		var bucketIDs []int
		for _, d := range b.Drafts {
			bucketIDs = append(bucketIDs, d.Info.ID)
		}
		ids = append(ids, bucketIDs)
	}
	assert.Equal(t, [][]int{{1}, {2, 3}, {4, 5}}, ids)
}

func TestDeckBuckets_BucketSizeLargerThanDrafts(t *testing.T) {
	decks := []*storage.Deck{
		makeDeck("Freddie", 1, "2024-01-01", nil),
		makeDeck("Freddie", 2, "2024-02-01", nil),
	}

	buckets := DeckBuckets(decks, 10)
	assert.Equal(t, 1, len(buckets))
}

func TestDeckBuckets_BucketSizeLargerThanDecks(t *testing.T) {
	decks := []*storage.Deck{
		makeDeck("Freddie", 1, "2024-01-01", nil),
	}

	buckets := DeckBuckets(decks, 10)
	assert.Equal(t, 1, len(buckets))
	assert.Equal(t, 1, len(buckets[0].AllDecks()))
}

func TestDeckBucketsFewDecksKeepsDates(t *testing.T) {
	decks := []*storage.Deck{
		makeDeck("Freddie", 2, "2024-02-01", nil),
		makeDeck("Ozzy", 1, "2024-01-01", nil),
	}
	buckets := DeckBuckets(decks, 10)
	assert.Equal(t, 1, len(buckets))
	assert.Equal(t, "2024-01-01", buckets[0].Start())
}

func TestDeckBucketsSizeBelowOneIsOne(t *testing.T) {
	decks := []*storage.Deck{
		makeDeck("Freddie", 1, "2024-01-01", nil),
		makeDeck("Freddie", 2, "2024-02-01", nil),
	}
	for _, size := range []int{0, -3} {
		assert.Len(t, DeckBuckets(decks, size), 2, "size=%d", size)
	}
}
