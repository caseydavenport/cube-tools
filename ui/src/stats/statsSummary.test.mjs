import { test } from "node:test"
import assert from "node:assert/strict"
import { noDecksMatch, statsSummary } from "./statsSummary.js"

// deck builds a deck in a draft, played by a named player.
function deck(draftId, player) {
  return { player, metadata: { draft_id: draftId } }
}

test("statsSummary counts distinct drafts and players", () => {
  const decks = [deck(1, "Freddie"), deck(1, "Ozzy")]
  assert.deepEqual(statsSummary(decks), { drafts: 1, decks: 2, players: 2, matches: 0, games: 0 })
})

test("the same player across drafts counts once", () => {
  const decks = [deck(1, "Freddie"), deck(2, "Freddie")]
  assert.deepEqual(statsSummary(decks), { drafts: 2, decks: 2, players: 1, matches: 0, games: 0 })
})

test("no decks gives zeros", () => {
  assert.deepEqual(statsSummary([]), { drafts: 0, decks: 0, players: 0, matches: 0, games: 0 })
})

// playedDeck is a deck in a draft that played one match of the given games
// against opponent. An empty opponent is an old record with no name.
function playedDeck(draftId, player, opponent, games) {
  return {
    player,
    metadata: { draft_id: draftId },
    matches: [{ opponent }],
    games: Array.from({ length: games }, () => ({ opponent })),
  }
}

test("a match both decks recorded counts once", () => {
  const decks = [playedDeck(1, "Freddie", "Ozzy", 3), playedDeck(1, "Ozzy", "Freddie", 3)]
  const summary = statsSummary(decks)
  assert.equal(summary.matches, 1)
  assert.equal(summary.games, 3)
})

test("a match with only one deck in the filter still counts", () => {
  const summary = statsSummary([playedDeck(1, "Freddie", "Ozzy", 2)])
  assert.equal(summary.matches, 1)
  assert.equal(summary.games, 2)
})

test("the same two players in different drafts are different matches", () => {
  const decks = [
    playedDeck(1, "Freddie", "Ozzy", 2), playedDeck(1, "Ozzy", "Freddie", 2),
    playedDeck(2, "Freddie", "Ozzy", 3), playedDeck(2, "Ozzy", "Freddie", 3),
  ]
  const summary = statsSummary(decks)
  assert.equal(summary.matches, 2)
  assert.equal(summary.games, 5)
})

test("records without an opponent's name are halved", () => {
  const decks = [playedDeck(1, "Freddie", "", 3), playedDeck(1, "Ozzy", "", 3)]
  const summary = statsSummary(decks)
  assert.equal(summary.matches, 1)
  assert.equal(summary.games, 3)
})

test("no-match line waits for the decks to load", () => {
  assert.equal(noDecksMatch("cards", false, []), false)
})

test("no-match line shows when loaded decks are all filtered out", () => {
  assert.equal(noDecksMatch("cards", true, []), true)
})

test("no-match line stays hidden when some decks match", () => {
  assert.equal(noDecksMatch("colors", true, [{}]), false)
})

test("no-match line skips pages the deck filter doesn't drive", () => {
  assert.equal(noDecksMatch("players", true, []), false)
})
