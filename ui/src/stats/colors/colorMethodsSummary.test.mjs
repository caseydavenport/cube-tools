import { test } from "node:test"
import assert from "node:assert/strict"
import { methodsSummary } from "./colorMethodsSummary.js"

// result builds one method's rows from color, win % and significance triples.
function result(method, rows) {
  return { method, rows: rows.map(([color, win_percent, significant]) => ({ color, win_percent, significant: !!significant, games: 100 })) }
}

const labelOf = id => ({ inclusive: "Inclusive", cards: "Card win %" })[id]

const inclusive = result("inclusive", [["W", 52.0], ["B", 54.0, true], ["G", 48.5]])
const cards = result("cards", [["W", 53.0], ["B", 53.5, true], ["G", 49.0, true]])

test("one method gives its spread, no method gap, and its clear count", () => {
  const tiles = methodsSummary([inclusive], labelOf)
  assert.deepEqual(tiles.map(t => t.key), ["spread", "clear"])
  assert.equal(tiles[0].value, "5.5 pts")
  assert.equal(tiles[0].detail, "Black 54.0% to Green 48.5% (Inclusive)")
  assert.equal(tiles[1].value, "1 of 3")
})

test("two methods give a spread range, the widest method gap, and a clear range", () => {
  const tiles = methodsSummary([inclusive, cards], labelOf)
  const byKey = Object.fromEntries(tiles.map(t => [t.key, t]))
  assert.equal(byKey.spread.value, "4.5 to 5.5 pts")
  assert.equal(byKey["method-gap"].value, "1.0 pts")
  assert.equal(byKey["method-gap"].detail, "Largest on White")
  assert.equal(byKey.clear.value, "1 to 2 of 3")
})

test("rows without games are left out", () => {
  const sparse = result("inclusive", [["W", 52.0], ["B", 54.0]])
  sparse.rows.push({ color: "G", win_percent: 0, significant: false, games: 0 })
  const tiles = methodsSummary([sparse], labelOf)
  assert.equal(tiles[0].value, "2.0 pts")
  assert.equal(tiles[1].value, "0 of 2")
})

test("no shown methods gives no tiles", () => {
  assert.deepEqual(methodsSummary([], labelOf), [])
})
