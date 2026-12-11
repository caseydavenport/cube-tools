// The Colors stats page: the color controls and the tabs for the stats table,
// the chart over time, finishes, net performance and matchups. The pieces live
// in the other files here.

import React from 'react'
import { MultiSelect, Slider } from "@mantine/core"
import { ChoiceHeader } from "../../components/Dropdown.js"
import { SectionCard } from "../../components/kit/SectionCard.js"
import { HoverInfo } from "../../components/kit/HoverInfo.js"
import { TabNav } from "../../components/PageSections.js"
import { visibleItems } from "../../utils/dataKinds.js"
import { colorName } from "../../utils/colorNames.js"
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, BarElement, Title, SubTitle, Tooltip, Legend } from 'chart.js'
import { ColorStatsTable, TableHeader } from "./ColorStatsTable.js"
import { ColorPerformanceDeltaChart, selectedColorRows } from "./ColorRateCharts.js"
import { ColorHistoryCharts } from "./ColorHistoryCharts.js"
import { ColorMatchupHeatmap } from "./ColorMatchupHeatmap.js"
import { ColorsPlayedTable } from "./ColorsPlayedTable.js"
import { ColorMethodsChart } from "./ColorMethodsChart.js"
import { FinishesChart } from "../finishes/FinishesChart.js"
import { colorFinishRows } from "./colorFinishes.js"
import { MAX_PICKED, TREND_MEASURES, groupsFor, needsPicker, shownGroups } from "./colorTrendModel.js"
import { COLORS_COPY } from "./copy.js"

// Register chart JS objects that we need to use.
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  SubTitle,
  Tooltip,
  Legend
);

// measureLabel returns a trend measure's label, for its card's title.
function measureLabel(value) {
  for (const option of TREND_MEASURES) {
    if (option.value === value) {
      return option.label
    }
  }
  return TREND_MEASURES[0].label
}

// TYPE_DESCRIPTIONS say which rows each color type shows.
const TYPE_DESCRIPTIONS = {
  Any: "Showing every color group.",
  Mono: "Showing single colors.",
  Dual: "Showing color pairs.",
  Trio: "Showing three-color groups.",
}

// MODE_DESCRIPTIONS say which decks count toward a row under each color mode.
const MODE_DESCRIPTIONS = {
  inclusive: "Any deck that includes a row's colors counts toward it, so a WU deck counts toward W, U and WU.",
  exact: "Only decks whose colors match a row's colors exactly count toward it.",
  primary: "Each deck counts toward its primary pair only: a two-color deck's own colors, or the two colors a bigger deck leans on most. Mono-color decks aren't counted.",
}

// colorControlsDescription explains, in a sentence or two, what the chosen
// color type and color mode put in each row.
function colorControlsDescription(colorType, colorMode) {
  const shown = TYPE_DESCRIPTIONS[colorType] || TYPE_DESCRIPTIONS.Any

  // Primary pair mode only ever makes two-color rows, so say so rather than
  // describing rows that will be empty.
  if (colorMode === "primary" && (colorType === "Mono" || colorType === "Trio")) {
    return `${shown} Primary pair mode counts decks only toward two-color pairs, so it has nothing to show here.`
  }
  return `${shown} ${MODE_DESCRIPTIONS[colorMode] || ""}`.trim()
}

// COLOR_TABS are the Colors page's tabs. The last four are built from match
// results, so cubes without them don't offer them.
const COLOR_TABS = [
  { id: "table", label: COLORS_COPY.widget.tabTable },
  { id: "trend", label: COLORS_COPY.widget.tabTrend },
  { id: "finishes", label: COLORS_COPY.widget.tabFinishes, needs: ["results"] },
  { id: "net", label: COLORS_COPY.widget.tabNet, needs: ["results"] },
  { id: "matchups", label: COLORS_COPY.widget.tabMatchups, needs: ["results"] },
  { id: "played", label: "Colors played", needs: ["results"] },
  { id: "methods", label: "Compare methods", needs: ["results"] },
]

// ColorWidget is the Colors page: the color controls, then one tab at a time,
// the stats table, how often each group is built over time, how their decks
// finished, the win rate against average, the matchup heatmap, win rate by
// number of colors played, or single-color win rates under several methods.
export function ColorWidget(input) {
  const [tab, setTab] = React.useState("table")
  const tabs = React.useMemo(() => visibleItems(COLOR_TABS, input.info), [input.info])

  if (!input.show) {
    return null
  }

  let shown = tabs[0].id
  if (tabs.some(t => t.id === tab)) {
    shown = tab
  }

  // The colors-played table and the method comparison count colors their own
  // way, so none of the color controls apply to them.
  let controls = (
    <div className="controls-panel">
      <TableHeader {...input} />
      <p className="stats-muted-small colors-controls-description">
        {colorControlsDescription(input.colorTypeSelection, input.colorMode)}
      </p>
    </div>
  )
  if (shown === "played" || shown === "methods") {
    controls = null
  }

  return (
    <div className="analyze-page">
      <TabNav tabs={tabs} active={shown} onChange={setTab} />
      {controls}
      <ColorTab tab={shown} input={input} />
    </div>
  );
}

// ColorTab is the content of the shown tab.
function ColorTab({ tab, input }) {
  if (tab === "trend") {
    return <TrendCard {...input} />
  }
  if (tab === "finishes") {
    return <FinishesCard {...input} />
  }
  if (tab === "net") {
    return (
      <ColorPerformanceDeltaChart
        parsed={input.parsed}
        colorData={input.parsed.colorData}
        colorTypeSelection={input.colorTypeSelection}
        selectedBucket={input.selectedBucket}
      />
    )
  }
  if (tab === "matchups") {
    return <ColorMatchupHeatmap matchupData={input.colorMatchupData} colorType={input.colorTypeSelection} colorMode={input.colorMode} />
  }
  if (tab === "played") {
    return (
      <SectionCard title="Win rate by colors played">
        <ColorsPlayedTable thresholds={input.colorsPlayedData} confidence={input.winConfidence} />
      </SectionCard>
    )
  }
  if (tab === "methods") {
    return (
      <SectionCard title="Win % by counting method">
        <ColorMethodsChart
          methods={input.colorMethodsData}
          info={input.info}
          mirrors={input.colorMirrors}
          onMirrorsChange={input.onColorMirrorsChanged}
        />
      </SectionCard>
    )
  }
  return (
    <SectionCard title={input.copy.colorStats}>
      <ColorStatsTable
        parsed={input.parsed}
        colorData={input.parsed.colorData}
        colorTypeSelection={input.colorTypeSelection}
        decks={input.decks}
        onClick={input.onHeaderClick}
        sortBy={input.colorSortBy}
        selectedBucket={input.selectedBucket}
        info={input.info}
        confidence={input.winConfidence}
        colorMode={input.colorMode}
        trophyNav={tableTrophyNav(input)}
      />
    </SectionCard>
  )
}

// tableTrophyNav is the trophy links' nav for the stats table. A single time
// bucket's counts don't match the page's date range, so they get no links.
function tableTrophyNav(input) {
  if (input.selectedBucket !== "ALL") {
    return null
  }
  return input.trophyNav
}

// FinishesCard shows how each color group's decks finished, for the shown
// color type and time bucket, with a note that the differences are mostly
// chance.
function FinishesCard(input) {
  const rows = selectedColorRows(input.parsed.colorData, input.parsed.colorDataBucketed, input.selectedBucket)
  const byColor = new Map(rows.map(row => [row.color, row]))
  return (
    <SectionCard title={COLORS_COPY.widget.finishesTitle}>
      <FinishesChart rows={colorFinishRows(byColor, input.colorTypeSelection)} />
      <p className="stats-muted-small">{COLORS_COPY.widget.finishesNote}</p>
    </SectionCard>
  )
}

// TrendPicker chooses up to MAX_PICKED color groups for the chart over time,
// for color types with too many groups to draw at once.
function TrendPicker({ colorType, picked, onChange }) {
  if (!needsPicker(colorType)) {
    return null
  }
  const data = groupsFor(colorType).map(group => ({ value: group, label: colorName(group) }))
  return (
    <MultiSelect
      size="xs"
      aria-label={COLORS_COPY.widget.trendPickerLabel}
      placeholder={COLORS_COPY.widget.trendPickerPlaceholder}
      data={data}
      value={picked}
      onChange={onChange}
      maxValues={MAX_PICKED}
      searchable
      className="colors-trend-picker"
    />
  )
}

// SMOOTHNESS_TIP explains the smoothness slider.
const SMOOTHNESS_TIP = "How far the curve reaches: about two thirds of its weight at each draft comes from " +
  "drafts within this many of it. Each dot is one draft, sized by how many games, decks or cards it had. " +
  "The shaded band is where the true rate likely sits; the dashed line is the all-time value."

// SmoothnessSlider sets how many drafts on each side the curve averages over.
// It follows the drag on screen but reports only the released value, so
// dragging doesn't ask the server for every step along the way.
function SmoothnessSlider({ value, onChange }) {
  const [shown, setShown] = React.useState(value)
  return (
    <HoverInfo title="Smoothness" info={SMOOTHNESS_TIP}>
      <div className="colors-trend-controls">
        <span className="stats-muted-small">Smoothness</span>
        <Slider
          className="colors-history-slider"
          min={1}
          max={20}
          value={shown}
          onChange={setShown}
          onChangeEnd={onChange}
          label={drafts => `${drafts} draft${drafts === 1 ? "" : "s"}`}
          aria-label="Smoothness in drafts"
        />
        <span className="stats-muted-small">{shown} draft{shown === 1 ? "" : "s"}</span>
      </div>
    </HoverInfo>
  )
}

// TrendCard is the chart over time, titled with its measure, with controls
// for the measure, the smoothness and, when needed, which color groups to draw.
function TrendCard(input) {
  const [measure, setMeasure] = React.useState("win")
  const [picked, setPicked] = React.useState([])
  const groups = shownGroups(picked, input.parsed.colorData, input.colorTypeSelection)

  const controls = (
    <div className="colors-trend-controls">
      <TrendPicker colorType={input.colorTypeSelection} picked={groups} onChange={setPicked} />
      <SmoothnessSlider value={input.colorSmoothness} onChange={input.onColorSmoothnessChanged} />
      <ChoiceHeader
        label=""
        options={TREND_MEASURES}
        value={measure}
        onChange={(e) => setMeasure(e.target.value)}
      />
    </div>
  )

  return (
    <SectionCard title={measureLabel(measure)} action={controls}>
      <ColorHistoryCharts
        history={input.colorHistoryData}
        groups={groups}
        measure={measure}
        measureLabel={measureLabel(measure)}
      />
    </SectionCard>
  )
}

