import { test } from "node:test"
import assert from "node:assert/strict"
import { ALL_SOURCES, VIEW_SOURCES, viewNeeds } from "./viewSources.js"

test("cards needs card stats but not color matchups", () => {
  assert.equal(viewNeeds("cards", "cardStats"), true)
  assert.equal(viewNeeds("cards", "colorMatchups"), false)
})

test("every view's sources are known sources", () => {
  for (const sources of Object.values(VIEW_SOURCES)) {
    for (const source of sources) {
      assert.ok(ALL_SOURCES.includes(source), source)
    }
  }
})

test("an unknown view needs every source", () => {
  assert.equal(viewNeeds("whatever", "colorMatchups"), true)
})

test("the archetypes and deck stats pages load their smoothed history from the server", () => {
  assert.equal(viewNeeds("types", "archetypeHistory"), true)
  assert.equal(viewNeeds("deckstats", "deckHistory"), true)
  assert.equal(viewNeeds("colors", "colorHistory"), true)
})

test("the players page loads its rows but no over-time rows", () => {
  assert.equal(viewNeeds("players", "playerStats"), true)
  assert.equal(viewNeeds("players", "playerStatsOverTime"), false)
})

test("pages that don't show players don't load player stats", () => {
  assert.equal(viewNeeds("cards", "playerStats"), false)
  assert.equal(viewNeeds("deckstats", "playerStats"), false)
})
