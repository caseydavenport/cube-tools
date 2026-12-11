// The Colors page's chart over time: one small panel per color group, showing
// each draft as a dot and a smoothed curve through them, against the group's
// all-time value. The server does the smoothing; this file only draws.

import React from 'react'
import { Colors, guildColor } from "../../utils/Colors.js"
import { colorName } from "../../utils/colorNames.js"
import { currentChartTheme } from "../../theme/chartTheme.js"
import { historyDomain, yearTicks } from "./colorTrendModel.js"
import "../stats.css"

// The panel's drawing size in SVG units; it scales to its box's width.
const WIDTH = 640
const HEIGHT = 320
const LEFT = 46
const RIGHT = 12
const TOP = 10
const BOTTOM = 28

// AXIS_FONT is the axis label size in SVG units, close to on-screen pixels at two panels per row.
const AXIS_FONT = 14

// groupColor is a color group's color: its own for one color, its guild or
// shard color for more.
function groupColor(group) {
  if (group.length === 1) {
    return Colors.get(group)
  }
  return guildColor(group)
}

// trialsNoun names what a measure's dot size counts, for the hover text.
function trialsNoun(measure) {
  if (measure === "win") {
    return "games"
  }
  if (measure === "pick") {
    return "cards"
  }
  return "decks"
}

// ColorHistoryCharts draws one panel per group for the chosen measure. All
// panels share a y-axis range so their heights compare.
export function ColorHistoryCharts({ history, groups, measure, measureLabel }) {
  if (!history || !history.drafts || history.drafts.length === 0) {
    return null
  }
  const shown = groups.filter(group => history.groups[group])
  const domain = historyDomain(shown.map(group => history.groups[group][measure]))

  return (
    <div className="colors-history-grid">
      {shown.map(group => (
        <HistoryPanel
          key={group}
          group={group}
          series={history.groups[group][measure]}
          drafts={history.drafts}
          domain={domain}
          measure={measure}
          measureLabel={measureLabel}
        />
      ))}
    </div>
  )
}

// HistoryPanel is one group's chart: grid and year labels, the dots, the
// all-time line, the curve's range and the curve, with a crosshair readout.
function HistoryPanel({ group, series, drafts, domain, measure, measureLabel }) {
  // hovered is the draft under the pointer, and pointer is where to put its tooltip.
  const [hovered, setHovered] = React.useState(null)
  const [pointer, setPointer] = React.useState(null)
  const theme = currentChartTheme()
  const color = groupColor(group)
  const [lo, hi] = domain

  // x places a draft by its order, y a percent value, kept inside the panel.
  const x = index => LEFT + (index * (WIDTH - LEFT - RIGHT)) / Math.max(1, drafts.length - 1)
  const y = value => {
    const clamped = Math.max(lo, Math.min(hi, value))
    return TOP + ((hi - clamped) * (HEIGHT - TOP - BOTTOM)) / (hi - lo)
  }

  // The curve's range as one closed shape: along the top, then back along the bottom.
  let rangeShape = null
  if (series.has_range) {
    const top = []
    const bottom = []
    series.curve.forEach((point, index) => {
      if (point !== null) {
        top.push(`${x(index)},${y(point.high)}`)
        bottom.unshift(`${x(index)},${y(point.low)}`)
      }
    })
    rangeShape = <polygon points={top.concat(bottom).join(" ")} fill={color} opacity={0.15} />
  }
  const curveLine = series.curve
    .map((point, index) => (point === null ? null : `${x(index)},${y(point.value)}`))
    .filter(Boolean)
    .join(" ")

  const gridValues = []
  for (let value = lo; value <= hi; value += 10) {
    gridValues.push(value)
  }

  // Hovering anywhere over the plot picks the nearest draft, and the tooltip
  // follows the pointer, flipping to its left on the panel's right half.
  function onMove(event) {
    const box = event.currentTarget.ownerSVGElement.getBoundingClientRect()
    const svgX = ((event.clientX - box.left) / box.width) * WIDTH
    const index = Math.round(((svgX - LEFT) / (WIDTH - LEFT - RIGHT)) * (drafts.length - 1))
    setHovered(Math.max(0, Math.min(drafts.length - 1, index)))
    setPointer({ x: event.clientX - box.left, y: event.clientY - box.top, flip: event.clientX - box.left > box.width / 2 })
  }

  function onLeave() {
    setHovered(null)
    setPointer(null)
  }

  const hoveredPoint = series.points.find(point => point.draft === hovered)

  return (
    <div className="colors-history-panel">
      <div className="colors-history-title">
        <span className="colors-history-swatch" style={{ background: color }} />
        {colorName(group)} {measureLabel}
      </div>
      <div className="stats-muted-small">All-time {series.all_time.toFixed(1)}%</div>
      <div className="colors-history-plot">
        <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} width="100%" role="img" aria-label={`${colorName(group)} ${measureLabel} by draft`}>
          {gridValues.map(value => (
            <g key={value}>
              <line x1={LEFT} x2={WIDTH - RIGHT} y1={y(value)} y2={y(value)} stroke={theme.grid} />
              <text x={LEFT - 6} y={y(value) + 5} textAnchor="end" fontSize={AXIS_FONT} fill={theme.muted}>{value}%</text>
            </g>
          ))}
          {yearTicks(drafts).map(tick => (
            <text key={tick.label} x={x(tick.index)} y={HEIGHT - 6} fontSize={AXIS_FONT} fill={theme.muted}>{tick.label}</text>
          ))}

          {/* Each draft on its own, sized by how much it rests on so thin drafts recede. */}
          {series.points.map(point => (
            <circle key={point.draft} cx={x(point.draft)} cy={y(point.value)} r={1.5 + Math.sqrt(point.weight) * 0.7} fill={theme.muted} opacity={0.35} />
          ))}
          <line x1={LEFT} x2={WIDTH - RIGHT} y1={y(series.all_time)} y2={y(series.all_time)} stroke={theme.muted} strokeDasharray="4 3" />
          {rangeShape}
          <polyline points={curveLine} fill="none" stroke={color} strokeWidth={2} />

          {hovered !== null && (
            <line x1={x(hovered)} x2={x(hovered)} y1={TOP} y2={HEIGHT - BOTTOM} stroke={theme.text} opacity={0.35} />
          )}
          {hoveredPoint && (
            <circle cx={x(hovered)} cy={y(hoveredPoint.value)} r={2.5 + Math.sqrt(hoveredPoint.weight) * 0.8} fill={theme.text} />
          )}
          {hovered !== null && series.curve[hovered] && (
            <circle cx={x(hovered)} cy={y(series.curve[hovered].value)} r={4} fill={color} stroke={theme.card} strokeWidth={1.5} />
          )}
          <rect
            x={LEFT} y={TOP} width={WIDTH - LEFT - RIGHT} height={HEIGHT - TOP - BOTTOM}
            fill="transparent" onMouseMove={onMove} onMouseLeave={onLeave}
          />
        </svg>
        {pointer && (
          <HoverTooltip index={hovered} series={series} drafts={drafts} measure={measure} pointer={pointer} theme={theme} />
        )}
      </div>
    </div>
  )
}

// HoverTooltip spells out the hovered draft next to the pointer: its own
// value, the smoothed value and range there, and the all-time value.
function HoverTooltip({ index, series, drafts, measure, pointer, theme }) {
  const own = series.points.find(point => point.draft === index)
  const curve = series.curve[index]

  let ownText = "No data this draft"
  if (own) {
    ownText = `This draft: ${own.value.toFixed(1)}% (${Math.round(own.weight)} ${trialsNoun(measure)})`
  }
  let curveText = null
  if (curve) {
    curveText = `Smoothed: ${curve.value.toFixed(1)}%`
    if (series.has_range) {
      curveText += `, likely ${curve.low.toFixed(0)}–${curve.high.toFixed(0)}%`
    }
  }

  // The tooltip sits beside the pointer, on whichever side has room.
  const style = { top: pointer.y + 12, background: theme.card, borderColor: theme.border, color: theme.muted }
  if (pointer.flip) {
    style.right = `calc(100% - ${pointer.x - 12}px)`
  } else {
    style.left = pointer.x + 12
  }

  return (
    <div className="colors-history-tooltip" style={style}>
      <div className="colors-history-tooltip-title" style={{ color: theme.text }}>
        Draft {index + 1} · {drafts[index].date}
      </div>
      <div>{ownText}</div>
      {curveText && <div>{curveText}</div>}
      <div>All-time: {series.all_time.toFixed(1)}%</div>
    </div>
  )
}
