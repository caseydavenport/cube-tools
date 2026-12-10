// The Colors page's "Colors played" table: win rate by how many colors a deck
// plays, side by side for each card count that makes a deck play a color.

import React from 'react'
import { HoverInfo } from "../../components/kit/HoverInfo.js"
import { WinRateCell } from "../../components/kit/WinRateCell.js"

const COLORS_TIP = "How many colors the deck plays, by the rule in the column group above."

// thresholdTip explains one column group's rule for when a deck plays a color.
function thresholdTip(minCards) {
  if (minCards === 1) {
    return "A deck plays a color once it has 1 nonland card of it, so a one-card splash counts. " +
      "Gold cards count for each of their colors; hybrid cards count for none."
  }
  return `A deck plays a color once it has ${minCards} nonland cards of it, so a light splash doesn't count. ` +
    "Gold cards count for each of their colors; hybrid cards count for none."
}

// rowFor returns the threshold's row for decks playing numColors colors, or
// null when no deck plays that many.
function rowFor(threshold, numColors) {
  for (const row of threshold.rows || []) {
    if (row.num_colors === numColors) {
      return row
    }
  }
  return null
}

// shownColorCounts lists the color counts at least one threshold has decks for,
// from one color up.
function shownColorCounts(thresholds) {
  const counts = []
  for (let n = 1; n <= 5; n++) {
    if (thresholds.some(threshold => rowFor(threshold, n) !== null)) {
      counts.push(n)
    }
  }
  return counts
}

// ColorsPlayedTable shows win rate by number of colors played. Each column
// group counts colors by a different rule, since the rule changes the answer.
export function ColorsPlayedTable({ thresholds, confidence }) {
  if (!thresholds || thresholds.length === 0) {
    return null
  }

  return (
    <div className="stats-table-wrap">
      <table className="widget-table">
        <thead className="table-header">
          <tr>
            <td className="stats-narrow-cell"></td>
            {thresholds.map(threshold => (
              <HoverInfo key={threshold.min_cards} title={`${threshold.min_cards}+ cards`} info={thresholdTip(threshold.min_cards)}>
                <td colSpan={2} className="header-cell stats-narrow-cell">{threshold.min_cards}+ cards</td>
              </HoverInfo>
            ))}
          </tr>
          <tr>
            <HoverInfo title="Colors" info={COLORS_TIP}>
              <td className="header-cell stats-narrow-cell">Colors</td>
            </HoverInfo>
            {thresholds.map(threshold => (
              <React.Fragment key={threshold.min_cards}>
                <td className="stats-narrow-cell">Win %</td>
                <td className="stats-narrow-cell">Decks</td>
              </React.Fragment>
            ))}
          </tr>
        </thead>
        <tbody>
          {shownColorCounts(thresholds).map(numColors => (
            <tr key={numColors} className="widget-table-row">
              <td className="stats-narrow-cell">{numColors}</td>
              {thresholds.map(threshold => (
                <ColorsPlayedCells
                  key={threshold.min_cards}
                  row={rowFor(threshold, numColors)}
                  confidence={confidence}
                />
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

// ColorsPlayedCells is one threshold's two cells in a row: the win rate and
// how many decks it covers, or dashes when no deck plays that many colors.
function ColorsPlayedCells({ row, confidence }) {
  if (row === null) {
    return (
      <>
        <td className="kit-win-muted">-</td>
        <td className="kit-win-muted">-</td>
      </>
    )
  }
  return (
    <>
      <WinRateCell record={row} confidence={confidence} />
      <td>{row.decks}</td>
    </>
  )
}
