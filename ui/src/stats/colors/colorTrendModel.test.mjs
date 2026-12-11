import { test } from "node:test"
import assert from "node:assert/strict"
import { defaultPicks, historyDomain, needsPicker, shownGroups, yearTicks } from "./colorTrendModel.js"

const DATA = new Map([
  ["WU", { build_percent: 5 }],
  ["BR", { build_percent: 20 }],
  ["WB", { build_percent: 12 }],
  ["UG", { build_percent: 9 }],
  ["W", { build_percent: 40 }],
])

test("mono needs no picker and shows every color", () => {
  assert.equal(needsPicker("Mono"), false)
  assert.deepEqual(shownGroups([], DATA, "Mono"), ["W", "U", "B", "R", "G"])
})

test("pairs default to the three most built", () => {
  assert.equal(needsPicker("Dual"), true)
  assert.deepEqual(defaultPicks(DATA, "Dual"), ["BR", "WB", "UG"])
  assert.deepEqual(shownGroups([], DATA, "Dual"), ["BR", "WB", "UG"])
})

test("picks outside the color type fall back to the defaults", () => {
  assert.deepEqual(shownGroups(["W"], DATA, "Dual"), ["BR", "WB", "UG"])
})

test("picks inside the color type are kept, at most three", () => {
  assert.deepEqual(shownGroups(["WU", "BR", "WB", "UG"], DATA, "Dual"), ["WU", "BR", "WB"])
})

test("the domain spans every curve's range, rounded out to tens", () => {
  const win = { has_range: true, curve: [{ value: 50, low: 41, high: 59 }, null, { value: 55, low: 47, high: 63 }] }
  assert.deepEqual(historyDomain([win]), [30, 70])
})

test("a series without a range spans its curve values only", () => {
  const pick = { has_range: false, curve: [{ value: 18 }, { value: 22 }] }
  assert.deepEqual(historyDomain([pick]), [10, 30])
})

test("the domain also spans each draft's own value", () => {
  const win = { has_range: false, points: [{ value: 0 }, { value: 95 }], curve: [{ value: 50 }] }
  assert.deepEqual(historyDomain([win]), [0, 100])
})

test("no curve points fall back to the full scale", () => {
  assert.deepEqual(historyDomain([{ has_range: true, curve: [null] }]), [0, 100])
})

test("year ticks mark each year's first draft", () => {
  const drafts = [{ date: "2023-03-16" }, { date: "2023-11-02" }, { date: "2024-01-07" }, { date: "2026-10-13" }]
  assert.deepEqual(yearTicks(drafts), [
    { index: 0, label: "2023" },
    { index: 2, label: "2024" },
    { index: 3, label: "2026" },
  ])
})
