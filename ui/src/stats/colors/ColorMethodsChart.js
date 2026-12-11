// The Colors page's method comparison: each single color's win rate under
// several ways of deciding which decks count toward it, side by side, so you
// can see whether the methods agree.

import React from 'react'
import { Bar } from 'react-chartjs-2'
import { Chip, Group } from "@mantine/core"
import { HoverInfo } from "../../components/kit/HoverInfo.js"
import { ControlLabel } from "../../components/Dropdown.js"
import { chartTooltip, currentChartTheme, seriesColor, withAlpha, zeroLineGrid } from "../../theme/chartTheme.js"
import { CUBE_AVG_WIN_PERCENT } from "../../utils/Colors.js"
import { colorName } from "../../utils/colorNames.js"
import { MirrorsSwitch } from "./ColorStatsTable.js"
import { StatTile } from "../../components/kit/StatTile.js"
import { methodsSummary } from "./colorMethodsSummary.js"
import "../stats.css"

// METHODS are the ways of counting a deck toward a color, in the order the
// server sends them. Each has its own bar color and a tip saying how it counts.
const METHODS = [
  {
    id: "inclusive",
    label: "Inclusive",
    tip: "A deck counts fully toward every color it's in, as in the table's Inclusive color mode. A deck is a color once it plays two nonland cards of it, so a one-card splash doesn't count.",
  },
  {
    id: "cards",
    label: "Card win %",
    tip: "Each nonland card adds its deck's games to its color, so a deck with ten green cards counts ten times toward green. This is the win rate of the color's cards.",
  },
  {
    id: "share",
    label: "Weighted by share",
    tip: "A deck counts toward each color by that color's share of its colored nonland cards. A deck with ten green and five red cards counts two thirds toward green and one third toward red.",
  },
]

// methodColor is the bar and chip color for the index-th method.
function methodColor(index) {
  return seriesColor(index)
}

// MethodChips toggles which methods the chart draws. Each chip is colored
// like its bars, so the chips double as the chart's legend.
function MethodChips({ shown, onToggle }) {
  return (
    <Group gap={8} wrap="wrap">
      <ControlLabel>Methods</ControlLabel>
      {METHODS.map((method, index) => (
        <HoverInfo key={method.id} title={method.label} info={method.tip}>
          <div>
            <Chip size="xs" color={methodColor(index)} checked={shown.includes(method.id)} onChange={() => onToggle(method.id)}>
              {method.label}
            </Chip>
          </div>
        </HoverInfo>
      ))}
    </Group>
  )
}

// barsForMethod is one method's bar dataset: each color's win rate minus 50%,
// with its interval carried along for the whisker plugin. Bars that can't be
// told apart from a coin flip are faded.
function barsForMethod(method, index, result) {
  const rows = result.rows
  return {
    label: method.label,
    data: rows.map(r => (r.games > 0 ? r.win_percent - CUBE_AVG_WIN_PERCENT : null)),
    intervals: rows.map(r => [r.win_percent_low - CUBE_AVG_WIN_PERCENT, r.win_percent_high - CUBE_AVG_WIN_PERCENT]),
    rows,
    backgroundColor: rows.map(r => withAlpha(methodColor(index), r.significant ? 0.9 : 0.35)),
    borderColor: methodColor(index),
    borderWidth: 1,
  }
}

// intervalWhiskers draws each bar's interval as a thin vertical line with caps,
// over the bar it belongs to. The shared interval dataset centers on the
// category, which misses the bars once several sit side by side.
const intervalWhiskers = {
  id: "colorMethodWhiskers",
  afterDatasetsDraw(chart) {
    const { ctx, scales, chartArea } = chart
    ctx.save()

    // Keep whiskers inside the plot, off the axis labels and title.
    ctx.beginPath()
    ctx.rect(chartArea.left, chartArea.top, chartArea.right - chartArea.left, chartArea.bottom - chartArea.top)
    ctx.clip()
    ctx.strokeStyle = currentChartTheme().text
    ctx.lineWidth = 1
    chart.data.datasets.forEach((dataset, datasetIndex) => {
      const meta = chart.getDatasetMeta(datasetIndex)

      // A method toggled off in the legend has no bars to mark.
      if (meta.hidden) {
        return
      }
      meta.data.forEach((bar, i) => {
        if (dataset.data[i] === null) {
          return
        }
        const [low, high] = dataset.intervals[i]
        const top = scales.y.getPixelForValue(high)
        const bottom = scales.y.getPixelForValue(low)
        const cap = Math.min(4, bar.width / 4)
        ctx.beginPath()
        ctx.moveTo(bar.x, top)
        ctx.lineTo(bar.x, bottom)
        ctx.moveTo(bar.x - cap, top)
        ctx.lineTo(bar.x + cap, top)
        ctx.moveTo(bar.x - cap, bottom)
        ctx.lineTo(bar.x + cap, bottom)
        ctx.stroke()
      })
    })
    ctx.restore()
  },
}

// tooltipLine reads "Card win %: 54.2% (49 to 59%, 412 games, 61 decks)".
function tooltipLine(ctx) {
  const row = ctx.dataset.rows[ctx.dataIndex]
  return `${ctx.dataset.label}: ${row.win_percent.toFixed(1)}% (${Math.round(row.win_percent_low)} to ${Math.round(row.win_percent_high)}%, ${Math.round(row.games)} games, ${row.decks} decks)`
}

// yRange is the y-axis span, in whole points, that holds every shown whisker,
// so the axis fits the intervals rather than only the bars.
function yRange(datasets) {
  let low = -1
  let high = 1
  for (const dataset of datasets) {
    dataset.intervals.forEach(([l, h], i) => {
      if (dataset.data[i] === null) {
        return
      }
      low = Math.min(low, l)
      high = Math.max(high, h)
    })
  }
  return { suggestedMin: Math.floor(low), suggestedMax: Math.ceil(high) }
}

// ColorMethodsChart shows each single color's win rate minus 50% under every
// method the chips turn on, with the interval as a whisker. Faded bars can't
// be told apart from a coin flip.
export function ColorMethodsChart({ methods, info, mirrors, onMirrorsChange }) {
  const [shown, setShown] = React.useState(METHODS.map(m => m.id))

  // onToggle adds a method to the chart or takes it off.
  function onToggle(id) {
    if (shown.includes(id)) {
      setShown(shown.filter(m => m !== id))
    } else {
      setShown([...shown, id])
    }
  }

  // Each turned-on method the server sent becomes one set of bars, in METHODS order.
  const datasets = []
  const shownResults = []
  METHODS.forEach((method, index) => {
    const result = (methods || []).find(r => r.method === method.id)
    if (result && shown.includes(method.id)) {
      datasets.push(barsForMethod(method, index, result))
      shownResults.push(result)
    }
  })
  const labelOf = id => METHODS.find(m => m.id === id).label
  const tiles = methodsSummary(shownResults, labelOf)
  const labels = ((methods || [])[0]?.rows || []).map(r => colorName(r.color))

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      subtitle: { display: true, text: "Each bar is one method's raw win % minus 50%, with its interval as a whisker. Faded bars can't be told apart from a coin flip." },
      legend: { display: false },
      tooltip: chartTooltip(currentChartTheme(), { callbacks: { label: tooltipLine } }),
    },
    scales: {
      x: { ticks: { font: { size: 14 } }, grid: { display: false } },
      y: {
        ...yRange(datasets),
        title: { display: true, text: "Δ win % vs 50%", font: { size: 14 } },
        ticks: { font: { size: 14 }, callback: (v) => (v > 0 ? "+" : "") + v + "%" },
        grid: { color: (ctx) => zeroLineGrid(ctx) },
      },
    },
  }

  return (
    <>
      <div className="colors-methods-controls">
        <MethodChips shown={shown} onToggle={onToggle} />
        <MirrorsSwitch info={info} value={mirrors} onChange={onMirrorsChange} />
      </div>
      {tiles.length > 0 && (
        <div className="colors-methods-tiles">
          {tiles.map(tile => <StatTile key={tile.key} label={tile.label} value={tile.value} detail={tile.detail} tip={tile.tip} />)}
        </div>
      )}
      <div className="chart-container">
        <div className="colors-rate-chart">
          <Bar options={options} data={{ labels, datasets }} plugins={[intervalWhiskers]} />
        </div>
      </div>
      <p className="stats-muted-small">Only decks with a list are counted, so every method compares the same decks. With mirrors dropped, a game is left out when both decks count toward the color under that method.</p>
    </>
  )
}
