// Axis math for the smoothed history charts. Kept free of React so node tests
// can load it.

// historyDomain is the shared y-axis for the given series: it spans every
// draft's dot, curve and range with some room, so panels compare at a glance
// and no dot sits at a false value. Percents step by 10; plain averages pick
// a round step that gives about five gridlines.
export function historyDomain(seriesList) {
  let lo = Infinity
  let hi = -Infinity
  for (const series of seriesList) {
    for (const point of series.points || []) {
      lo = Math.min(lo, point.value)
      hi = Math.max(hi, point.value)
    }
    for (const point of series.curve) {
      if (point === null) {
        continue
      }
      lo = Math.min(lo, series.has_range ? point.low || 0 : point.value)
      hi = Math.max(hi, series.has_range ? point.high || 0 : point.value)
    }
  }

  const percent = seriesList.some(series => series.percent)
  if (lo === Infinity) {
    if (percent) {
      return { lo: 0, hi: 100, step: 10 }
    }
    return { lo: 0, hi: 1, step: 0.2 }
  }
  if (percent) {
    return { lo: Math.max(0, Math.floor((lo - 5) / 10) * 10), hi: Math.min(100, Math.ceil((hi + 5) / 10) * 10), step: 10 }
  }

  const step = niceStep(Math.max(hi - lo, 0.1) / 5)
  return {
    lo: Math.max(0, roundTo(Math.floor((lo - step / 2) / step) * step)),
    hi: roundTo(Math.ceil((hi + step / 2) / step) * step),
    step,
  }
}

// niceStep rounds a raw gridline gap up to 1, 2 or 5 times a power of ten.
function niceStep(raw) {
  const power = Math.pow(10, Math.floor(Math.log10(raw)))
  for (const multiple of [1, 2, 5]) {
    if (multiple * power >= raw) {
      return roundTo(multiple * power)
    }
  }
  return roundTo(10 * power)
}

// roundTo trims floating-point noise, so 0.1 + 0.2 reads as 0.3.
function roundTo(value) {
  return Math.round(value * 1e6) / 1e6
}

// gridValues lists the gridline values from the domain's bottom to its top.
export function gridValues(domain) {
  const values = []
  for (let i = 0; domain.lo + i * domain.step <= domain.hi + 1e-9; i++) {
    values.push(roundTo(domain.lo + i * domain.step))
  }
  return values
}

// formatValue shows a value as a percent with one decimal, or as a plain
// average with up to two.
export function formatValue(value, percent, decimals = 1) {
  if (percent) {
    return `${value.toFixed(decimals)}%`
  }
  return String(Math.round(value * 100) / 100)
}

// yearTicks marks the first draft of each year, as { index, label } pairs.
export function yearTicks(drafts) {
  const ticks = []
  drafts.forEach((draft, index) => {
    const year = draft.date.slice(0, 4)
    if (index === 0 || drafts[index - 1].date.slice(0, 4) !== year) {
      ticks.push({ index, label: year })
    }
  })
  return ticks
}
