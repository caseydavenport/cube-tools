// The big-picture numbers above the Compare methods chart: how far apart the
// colors are, how far apart the methods are, and how many colors stand clear
// of a coin flip. Each looks only at the methods the chips turn on.

import { colorName } from "../../utils/colorNames.js"

// playedRows are a method's rows that have games, since an empty row has no
// win rate to compare.
function playedRows(result) {
  return result.rows.filter(r => r.games > 0)
}

// spreadOf is one method's best and worst color and the gap between them, or
// null when fewer than two colors have games.
function spreadOf(result) {
  const rows = playedRows(result)
  if (rows.length < 2) {
    return null
  }
  const sorted = [...rows].sort((a, b) => b.win_percent - a.win_percent)
  const best = sorted[0]
  const worst = sorted[sorted.length - 1]
  return { method: result.method, best, worst, gap: best.win_percent - worst.win_percent }
}

// methodGap is the color where the shown methods disagree most, and by how
// many points. It is null with fewer than two methods shown.
function methodGap(results) {
  if (results.length < 2) {
    return null
  }
  let widest = null
  for (const row of results[0].rows) {
    // Each method's win rate for this color, among methods where it has games.
    const rates = results
      .map(result => result.rows.find(r => r.color === row.color))
      .filter(r => r && r.games > 0)
      .map(r => r.win_percent)
    if (rates.length < 2) {
      continue
    }
    const gap = Math.max(...rates) - Math.min(...rates)
    if (!widest || gap > widest.gap) {
      widest = { color: row.color, gap }
    }
  }
  return widest
}

// clearColors counts, per shown method, the colors whose interval leaves out
// 50%. It returns the smallest and largest count across methods.
function clearColors(results) {
  const counts = results.map(result => playedRows(result).filter(r => r.significant).length)
  return { low: Math.min(...counts), high: Math.max(...counts), colors: playedRows(results[0]).length }
}

// points formats a gap in win % points, like "5.0 pts".
function points(gap) {
  return `${gap.toFixed(1)} pts`
}

// span reads "4.6 to 5.0 pts", or just "5.0 pts" when the two ends match.
function span(low, high) {
  if (low.toFixed(1) === high.toFixed(1)) {
    return points(high)
  }
  return `${low.toFixed(1)} to ${points(high)}`
}

// methodsSummary turns the server's results for the shown methods (in display
// order, with labels from labelOf) into the tiles' label, value, detail and
// tip. It returns an empty list when there is nothing to compare.
export function methodsSummary(results, labelOf) {
  if (!results || results.length === 0) {
    return []
  }
  const tiles = []

  // Color spread: the gap between the best and worst color, under each method.
  const spreads = results.map(spreadOf).filter(Boolean)
  if (spreads.length > 0) {
    const gaps = spreads.map(s => s.gap)
    const first = spreads[0]
    tiles.push({
      key: "spread",
      label: "Color spread",
      value: span(Math.min(...gaps), Math.max(...gaps)),
      detail: `${colorName(first.best.color)} ${first.best.win_percent.toFixed(1)}% to ${colorName(first.worst.color)} ${first.worst.win_percent.toFixed(1)}% (${labelOf(first.method)})`,
      tip: "The gap between the best and worst color's raw win %. With several methods shown, the range covers each method's gap.",
    })
  }

  // Method gap: the most any one color moves between methods.
  const gap = methodGap(results)
  if (gap) {
    tiles.push({
      key: "method-gap",
      label: "Method gap",
      value: points(gap.gap),
      detail: `Largest on ${colorName(gap.color)}`,
      tip: "The most any one color's win % changes between the shown methods. A small gap means the counting method barely matters.",
    })
  }

  // Clear of 50%: colors that can be told apart from a coin flip.
  const clear = clearColors(results)
  tiles.push({
    key: "clear",
    label: "Clear of 50%",
    value: clear.low === clear.high ? `${clear.high} of ${clear.colors}` : `${clear.low} to ${clear.high} of ${clear.colors}`,
    detail: "colors, by interval",
    tip: "Colors whose interval leaves out 50%, so their win rate can be told apart from a coin flip. With several methods shown, the range covers each method's count.",
  })
  return tiles
}
