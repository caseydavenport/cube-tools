import { personLabel } from "../utils/Players.js"

// statsSummary counts what the stats pages are showing: the drafts, decks,
// players, matches and games behind the current date range and deck filter. A
// player counts once however many drafts they played.
export function statsSummary(decks) {
  const drafts = new Set()
  const players = new Set()

  for (const deck of decks) {
    drafts.add(deck.metadata.draft_id)
    players.add(personLabel(deck))
  }

  const played = matchesAndGames(decks)
  return { drafts: drafts.size, decks: decks.length, players: players.size, matches: played.matches, games: played.games }
}

// matchesAndGames counts the matches and games the decks played. Both decks in
// a match record it, so a match against a named opponent counts once per
// draft and pair of players. Old records without an opponent's name can't be
// paired, so those are halved.
function matchesAndGames(decks) {
  const pairs = new Map()
  let unnamedMatches = 0
  let unnamedGames = 0

  for (const deck of decks) {
    // This deck's side of each pairing: how many matches and games it recorded against that opponent.
    const sides = new Map()
    const sideFor = (opponent) => {
      const key = `${deck.metadata.draft_id}|${[deck.player, opponent].sort().join("|")}`
      if (!sides.has(key)) {
        sides.set(key, { matches: 0, games: 0 })
      }
      return sides.get(key)
    }

    for (const match of deck.matches || []) {
      if (match.opponent) {
        sideFor(match.opponent).matches++
      } else {
        unnamedMatches++
      }
    }
    for (const game of deck.games || []) {
      if (game.opponent) {
        sideFor(game.opponent).games++
      } else {
        unnamedGames++
      }
    }

    // When both sides are present, keep the larger count, in case one deck left a game out.
    for (const [key, side] of sides) {
      const seen = pairs.get(key) || { matches: 0, games: 0 }
      pairs.set(key, { matches: Math.max(seen.matches, side.matches), games: Math.max(seen.games, side.games) })
    }
  }

  let matches = Math.round(unnamedMatches / 2)
  let games = Math.round(unnamedGames / 2)
  for (const pair of pairs.values()) {
    matches += pair.matches
    games += pair.games
  }
  return { matches, games }
}

// DECK_FILTERED_VIEWS are the stats pages built from the filtered decks.
const DECK_FILTERED_VIEWS = ["cards", "colors", "types", "deckstats"]

// noDecksMatch reports whether a stats page should say no decks match: it's a
// page built from the decks, they've loaded, and the date range and filters
// leave none.
export function noDecksMatch(view, decksLoaded, decks) {
  if (!DECK_FILTERED_VIEWS.includes(view)) {
    return false
  }
  return decksLoaded && decks.length === 0
}
