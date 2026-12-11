// The Deck stats charts over time: how decks were built, draft by draft, as
// smoothed panels from the server's deck history.

import React from 'react'
import { Red, Green, Black, White, Blue } from "../../utils/Colors.js"
import { seriesColor } from "../../theme/chartTheme.js"
import { hasData } from "../../utils/dataKinds.js"
import { SectionCard } from "../../components/kit/SectionCard.js"
import { HistoryPanels, SmoothnessSlider } from "../history/HistoryCharts.js"
import { inDeckColor, inSideboardColor } from "./deckChartHelpers.js"
import "../stats.css"

// MANA_LINES are the five colors, for charts with one line per color.
const MANA_LINES = [
  { line: "W", label: "White", color: White },
  { line: "U", label: "Blue", color: Blue },
  { line: "B", label: "Black", color: Black },
  { line: "R", label: "Red", color: Red },
  { line: "G", label: "Green", color: Green },
]

// DECK_AND_SIDEBOARD are the main deck and sideboard lines; the sideboard one
// shows only for cubes that record sideboards.
const DECK_AND_SIDEBOARD = [
  { line: "deck", label: "Main deck", color: inDeckColor },
  { line: "sideboard", label: "Sideboard", color: inSideboardColor, needs: ["sideboards"] },
]

// DECK_HISTORY_CHARTS maps each over-time picker entry to the server chart it
// reads, its title, and its lines.
export const DECK_HISTORY_CHARTS = {
  deck_avg_mana: { chart: "mana_value", title: "Average mana value", lines: [{ line: "all", label: "Decks", color: seriesColor(0) }] },
  total_basics: {
    chart: "basics",
    title: "Basic lands per deck",
    lines: [
      { line: "Plains", label: "Plains", color: White },
      { line: "Island", label: "Islands", color: Blue },
      { line: "Swamp", label: "Swamps", color: Black },
      { line: "Mountain", label: "Mountains", color: Red },
      { line: "Forest", label: "Forests", color: Green },
    ],
  },
  interaction_color: { chart: "interaction", title: "Interaction cards per deck", lines: MANA_LINES },
  avg_removal: { chart: "removal", title: "Removal per deck", lines: DECK_AND_SIDEBOARD },
  avg_counterspells: { chart: "counterspells", title: "Counterspells per deck", lines: DECK_AND_SIDEBOARD },
  removal_mana_cost: { chart: "removal_cost", title: "Removal mana value", lines: DECK_AND_SIDEBOARD },
  sideboard_size: { chart: "sideboard_size", title: "Sideboard size", lines: [{ line: "all", label: "Sideboards", color: inSideboardColor }] },
  avg_colors_time: { chart: "colors", title: "Colors per deck", lines: [{ line: "all", label: "Decks", color: seriesColor(0) }] },
}

// DeckHistoryCard draws one over-time chart's lines as panels, with the
// smoothness slider. chartId is a DECK_HISTORY_CHARTS key.
export function DeckHistoryCard({ chartId, history, info, smoothness, onSmoothnessChanged }) {
  const spec = DECK_HISTORY_CHARTS[chartId]
  const panels = []
  if (history && history.charts[spec.chart]) {
    for (const line of spec.lines) {
      // Lines that need data the cube doesn't record, like sideboards, are left out.
      if (line.needs && !line.needs.every(kind => hasData(info, kind))) {
        continue
      }
      panels.push({
        key: line.line,
        title: line.label,
        color: line.color,
        series: history.charts[spec.chart][line.line],
      })
    }
  }

  return (
    <SectionCard title={spec.title} action={<SmoothnessSlider value={smoothness} onChange={onSmoothnessChanged} />}>
      <HistoryPanels drafts={history && history.drafts} panels={panels} />
    </SectionCard>
  )
}
