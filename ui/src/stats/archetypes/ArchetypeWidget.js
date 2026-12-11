// The Archetypes stats page: tabs for the archetypes and tags table, how the
// macro archetypes' decks finished, and the charts. The pieces live in the
// other files here.

import { ARCHETYPES_COPY } from "./copy.js"
import React from 'react'
import { DropdownHeader } from "../../components/Dropdown.js"
import { SectionCard } from "../../components/kit/SectionCard.js"
import { availableValue, visibleItems } from "../../utils/dataKinds.js"
import { TabNav } from "../../components/PageSections.js"
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, BarElement, Title, Tooltip, Legend } from 'chart.js'
import { MacroArchetypeDeltaChart } from "./ArchetypeCharts.js"
import { ArchetypeHistoryTab } from "./ArchetypeHistoryTab.js"
import { WinsByMatchup } from "./WinsByMatchup.js"
import { ArchetypeStatsTable } from "./ArchetypeStatsTable.js"
import { FinishesChart } from "../finishes/FinishesChart.js"
import { archetypeFinishRows } from "../finishes/finishesModel.js"
import { ManaCurveChart, TypeMixChart } from "../deckstats/BuildShapeCharts.js"
import { CloseMatchChart } from "../deckstats/HeadToHeadCharts.js"
import "../stats.css"

// Register chart JS objects that we need to use.
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend
);

// CHART_OPTIONS are the charts the Charts section's dropdown offers: how each
// macro archetype's decks are built, how each does against the average, and
// its matchups. needs lists the data each is built from, so a cube without
// match results doesn't offer the win charts.
const CHART_OPTIONS = [
  { label: ARCHETYPES_COPY.widget.chartManaCurve, value: "mana_curve" },
  { label: ARCHETYPES_COPY.widget.chartTypeMix, value: "type_mix" },
  { label: ARCHETYPES_COPY.widget.chartCloseMatches, value: "close_matches", needs: ["results"] },
  { label: ARCHETYPES_COPY.widget.chartDelta, value: "macro_delta", needs: ["results"] },
  { label: ARCHETYPES_COPY.widget.matchupAggro, value: "matchup_aggro", needs: ["results"] },
  { label: ARCHETYPES_COPY.widget.matchupMidrange, value: "matchup_midrange", needs: ["results"] },
  { label: ARCHETYPES_COPY.widget.matchupControl, value: "matchup_control", needs: ["results"] },
]

// PAGE_TABS are the Archetypes page's tabs. Finishes needs match results.
const PAGE_TABS = [
  { id: "table", label: ARCHETYPES_COPY.widget.tabTable },
  { id: "trend", label: ARCHETYPES_COPY.widget.tabTrend },
  { id: "finishes", label: ARCHETYPES_COPY.widget.tabFinishes, needs: ["results"] },
  { id: "charts", label: ARCHETYPES_COPY.widget.tabCharts },
]

// FinishesTab is how each macro archetype's decks finished, with a note that
// the differences are mostly chance.
function FinishesTab({ parsed }) {
  return (
    <SectionCard title={ARCHETYPES_COPY.widget.finishesHeading}>
      <FinishesChart rows={archetypeFinishRows(parsed.archetypeData)} />
      <p className="stats-muted-small">{ARCHETYPES_COPY.widget.finishesNote}</p>
    </SectionCard>
  )
}

// renderChart draws the chart chosen in the dropdown: a build-shape chart, the
// win rate against average, a matchup chart, or an over-time chart.
function renderChart(chartId, input) {
  switch (chartId) {
    case "mana_curve": return <ManaCurveChart deckCharts={input.deckCharts} />
    case "type_mix": return <TypeMixChart deckCharts={input.deckCharts} />
    case "close_matches": return <CloseMatchChart deckCharts={input.deckCharts} />
    case "macro_delta": return <MacroArchetypeDeltaChart parsed={input.parsed} />
    case "matchup_aggro": return <WinsByMatchup focus="aggro" matchups={input.matchups} />
    case "matchup_midrange": return <WinsByMatchup focus="midrange" matchups={input.matchups} />
    case "matchup_control": return <WinsByMatchup focus="control" matchups={input.matchups} />
    default: return null
  }
}

// ChartsTab is one chart at a time, picked from a dropdown.
function ChartsTab({ input }) {
  const [chart, setChart] = React.useState("mana_curve")

  // A chosen chart the cube can't fill falls back to one it can.
  const chartOptions = visibleItems(CHART_OPTIONS, input.info)
  const shown = availableValue(chart, CHART_OPTIONS, input.info)

  return (
    <>
      <div className="controls-panel">
        <div className="selector-group stats-row-centered">
          <DropdownHeader
            label={ARCHETYPES_COPY.widget.chartLabel}
            options={chartOptions}
            value={shown}
            onChange={(e) => setChart(e.target.value)}
          />
        </div>
      </div>
      <div className="single-chart">
        {renderChart(shown, input)}
      </div>
    </>
  )
}

// ArchetypeWidget is the Archetypes page: one tab at a time, the archetypes
// and tags table, how the macro archetypes' decks finished, or the charts.
export function ArchetypeWidget(input) {
  const [pageTab, setPageTab] = React.useState("table")
  const [tableTab, setTableTab] = React.useState("archetypes")
  const tabs = React.useMemo(() => visibleItems(PAGE_TABS, input.info), [input.info])

  if (!input.show) {
    return null
  }

  let shown = tabs[0].id
  if (tabs.some(t => t.id === pageTab)) {
    shown = pageTab
  }

  let content = <ChartsTab input={input} />
  if (shown === "table") {
    content = (
      <ArchetypeStatsTable
        parsed={input.parsed}
        decks={input.decks}
        dropdownSelection={input.colorTypeSelection}
        sortBy={input.sortBy}
        onHeaderClick={input.onHeaderClick}
        cube={input.cubeID}
        info={input.info}
        confidence={input.winConfidence}
        tab={tableTab}
        onTab={setTableTab}
        trophyNav={input.trophyNav}
      />
    )
  } else if (shown === "finishes") {
    content = <FinishesTab parsed={input.parsed} />
  } else if (shown === "trend") {
    content = (
      <ArchetypeHistoryTab
        history={input.history}
        archetypeData={input.parsed.archetypeData}
        info={input.info}
        smoothness={input.smoothness}
        onSmoothnessChanged={input.onSmoothnessChanged}
      />
    )
  }

  return (
    <div className="analyze-page">
      <TabNav tabs={tabs} active={shown} onChange={setPageTab} />
      {content}
    </div>
  );
}
