// The Deck stats page: two chart pickers and the deck scatter plot. The
// charts live in the other files here.

import React from 'react'
import { DropdownHeader } from "../../components/Dropdown.js"
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, Title, Tooltip, Legend, ArcElement, BarElement } from 'chart.js'
import { availableValue, visibleItems } from "../../utils/dataKinds.js"
import { HeadToHeadChart } from "./HeadToHeadCharts.js"
import { ForestPlot } from "./ForestPlot.js"
import { SplashSizeChart } from "./BuildShapeCharts.js"
import { NumColorsPieChart } from "./DeckShapeCharts.js"
import { DECK_HISTORY_CHARTS, DeckHistoryCard } from "./DeckHistoryCharts.js"
import { DeckGraph } from "./DeckScatter.js"
import { DECKSTATS_COPY } from "./copy.js"
import "../stats.css"

// Register chart JS objects that we need to use.
ChartJS.register(
  ArcElement,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  BarElement,
  Title,
  Tooltip,
  Legend
);

// DECK_CHART_OPTIONS are the charts the two pickers offer. needs lists the data
// a chart is built from: the head-to-head charts need match results, and the
// sideboard size chart needs sideboards.
const DECK_CHART_OPTIONS = [
  { label: "Forest plot: what moves win rate", value: "forest_plot" },
  { label: "Head to head", value: "head_to_head", needs: ["results"] },
  { label: "Splash size", value: "splash_size" },
  { label: DECKSTATS_COPY.widget.optionPieNumColors, value: "pie_num_colors" },
  { label: DECKSTATS_COPY.widget.optionDeckAvgMana, value: "deck_avg_mana" },
  { label: DECKSTATS_COPY.widget.optionTotalBasics, value: "total_basics" },
  { label: DECKSTATS_COPY.widget.optionInteractionColor, value: "interaction_color" },
  { label: DECKSTATS_COPY.widget.optionAvgRemoval, value: "avg_removal" },
  { label: DECKSTATS_COPY.widget.optionAvgCounterspells, value: "avg_counterspells" },
  { label: DECKSTATS_COPY.widget.optionSideboardSize, value: "sideboard_size", needs: ["sideboards"] },
  { label: DECKSTATS_COPY.widget.optionRemovalManaCost, value: "removal_mana_cost" },
  { label: DECKSTATS_COPY.widget.optionAvgColorsTime, value: "avg_colors_time" },
  { label: DECKSTATS_COPY.widget.optionDeckScatter, value: "deck_scatter" },
]

export function DeckWidget(input) {
  const [chart, setChart] = React.useState("forest_plot")

  if (!input.show) {
    return null
  }

  // A chosen chart the cube can't fill falls back to one it can.
  const chartOptions = visibleItems(DECK_CHART_OPTIONS, input.info)
  const shown = availableValue(chart, DECK_CHART_OPTIONS, input.info)

  const renderChart = (chartId) => {
    // The over-time charts all draw from the server's deck history.
    if (DECK_HISTORY_CHARTS[chartId]) {
      return (
        <DeckHistoryCard
          chartId={chartId}
          history={input.history}
          info={input.info}
          smoothness={input.smoothness}
          onSmoothnessChanged={input.onSmoothnessChanged}
        />
      )
    }
    switch (chartId) {
      case "forest_plot": return <ForestPlot deckCharts={input.deckCharts} />;
      case "head_to_head": return <HeadToHeadChart deckCharts={input.deckCharts} />;
      case "splash_size": return <SplashSizeChart deckCharts={input.deckCharts} />;
      case "pie_num_colors": return <NumColorsPieChart decks={input.decks} parsed={input.parsed} />;
      case "deck_scatter": return <DeckGraph {...input} />;
      default: return null;
    }
  }

  return (
    <div className="analyze-page">
      <div className="controls-panel">
        <div className="selector-group stats-row-centered">
          <DropdownHeader
            label={DECKSTATS_COPY.widget.chartLabel}
            options={chartOptions}
            value={shown}
            onChange={(e) => setChart(e.target.value)}
          />
        </div>
      </div>
      <div className="single-chart">
        {renderChart(shown)}
      </div>
    </div>
  )
}
