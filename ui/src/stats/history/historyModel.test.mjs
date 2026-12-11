import { test } from "node:test"
import assert from "node:assert/strict"
import { formatValue, gridValues, historyDomain, yearTicks } from "./historyModel.js"

test("a percent domain spans every curve's range, rounded out to tens", () => {
  const win = { percent: true, has_range: true, curve: [{ value: 50, low: 41, high: 59 }, null, { value: 55, low: 47, high: 63 }] }
  assert.deepEqual(historyDomain([win]), { lo: 30, hi: 70, step: 10 })
})

test("a percent series without a range spans its curve values only", () => {
  const pick = { percent: true, has_range: false, curve: [{ value: 18 }, { value: 22 }] }
  assert.deepEqual(historyDomain([pick]), { lo: 10, hi: 30, step: 10 })
})

test("the domain also spans each draft's own value", () => {
  const win = { percent: true, has_range: false, points: [{ value: 0 }, { value: 95 }], curve: [{ value: 50 }] }
  assert.deepEqual(historyDomain([win]), { lo: 0, hi: 100, step: 10 })
})

test("a plain average picks a round step", () => {
  const manaValue = { percent: false, has_range: false, points: [{ value: 2.1 }, { value: 2.7 }], curve: [{ value: 2.4 }] }
  const domain = historyDomain([manaValue])
  assert.equal(domain.step, 0.2)
  assert.deepEqual(gridValues(domain), [2, 2.2, 2.4, 2.6, 2.8])
})

test("no curve points fall back to a full percent scale", () => {
  assert.deepEqual(historyDomain([{ percent: true, has_range: true, curve: [null] }]), { lo: 0, hi: 100, step: 10 })
})

test("values format as percents or plain averages", () => {
  assert.equal(formatValue(54.04, true), "54.0%")
  assert.equal(formatValue(7.7234, false), "7.72")
})

test("year ticks mark each year's first draft", () => {
  const drafts = [{ date: "2023-03-16" }, { date: "2023-11-02" }, { date: "2024-01-07" }, { date: "2026-10-13" }]
  assert.deepEqual(yearTicks(drafts), [
    { index: 0, label: "2023" },
    { index: 2, label: "2024" },
    { index: 3, label: "2026" },
  ])
})
