import { test } from "node:test"
import assert from "node:assert/strict"
import { shownTags, tagNames } from "./archetypeHistoryModel.js"

const DATA = new Map([
  ["aggro", { count: 60 }],
  ["Tokens", { count: 12 }],
  ["Burn", { count: 20 }],
  ["Reanimator", { count: 5 }],
  ["Ramp", { count: 12 }],
  ["Flash", { count: 3 }],
])

test("tags leave out the macro archetypes and lead with the most built", () => {
  assert.deepEqual(tagNames(DATA), ["Burn", "Ramp", "Tokens", "Reanimator", "Flash"])
})

test("no picks fall back to the four most-built tags", () => {
  assert.deepEqual(shownTags([], DATA), ["Burn", "Ramp", "Tokens", "Reanimator"])
})

test("picks that no longer exist are dropped", () => {
  assert.deepEqual(shownTags(["Flash", "Gone"], DATA), ["Flash"])
})
