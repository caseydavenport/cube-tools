// The archetype chart of each macro archetype's win rate against the average.

import { ARCHETYPES_COPY } from "./copy.js"
import React from 'react'
import { CUBE_AVG_WIN_PERCENT } from "../../utils/Colors.js"
import { Bar } from 'react-chartjs-2'
import { chartTooltip, currentChartTheme, deltaFill, zeroLineGrid } from "../../theme/chartTheme.js"
import { macroArchetypes } from "./archetypeHelpers.js"
import "../stats.css"

// MacroArchetypeDeltaChart shows which macro archetypes are net positive or net
// negative relative to the cube-wide average win rate (50%). Green bars point up
// (overperforming), red bars point down, sorted best-to-worst.
export function MacroArchetypeDeltaChart(input) {
  let archetypes = input.parsed.archetypeData
  if (archetypes == null) {
    return null
  }

  let rows = []
  for (let arch of archetypes.values()) {
    if (!macroArchetypes.has(arch.type)) {
      continue
    }
    // Skip archetypes with no games so an empty bucket doesn't read as a -50% loser.
    if (arch.wins + arch.losses <= 0) {
      continue
    }
    rows.push({ type: arch.type, delta: arch.win_percent - CUBE_AVG_WIN_PERCENT, winPercent: arch.win_percent, count: arch.count })
  }
  rows.sort((a, b) => b.delta - a.delta)

  if (rows.length === 0) {
    return null
  }

  const labels = rows.map(r => r.type.charAt(0).toUpperCase() + r.type.slice(1))
  const deltas = rows.map(r => r.delta)
  // A function, so Chart.js picks the bar colors again when the scheme changes.
  const barColors = ctx => deltaFill(rows[ctx.dataIndex].delta)

  const data = {
    labels,
    datasets: [
      {
        label: ARCHETYPES_COPY.charts.deltaSeries,
        data: deltas,
        backgroundColor: barColors,
        borderColor: barColors,
        borderWidth: 1,
      },
    ],
  }

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      title: {
        display: true,
        text: ARCHETYPES_COPY.charts.deltaTitle,
        font: { size: "16pt" },
      },
      legend: { display: false },
      tooltip: chartTooltip(currentChartTheme(), {
        callbacks: {
          label: function(ctx) {
            let r = rows[ctx.dataIndex]
            let sign = r.delta >= 0 ? "+" : ""
            return ARCHETYPES_COPY.charts.deltaTooltip({ sign: sign, delta: r.delta.toFixed(1), winPercent: r.winPercent.toFixed(0), count: r.count })
          },
        },
      }),
    },
    scales: {
      x: { ticks: { font: { size: 14 } }, grid: { display: false } },
      y: {
        title: { display: true, text: ARCHETYPES_COPY.charts.deltaAxis, font: { size: 14 } },
        ticks: { font: { size: 14 }, callback: (v) => (v > 0 ? "+" : "") + v + "%" },
        grid: { color: (ctx) => zeroLineGrid(ctx) },
      },
    },
  }

  return (
    <div className="stats-main-chart">
      <Bar options={options} data={data} />
    </div>
  )
}
