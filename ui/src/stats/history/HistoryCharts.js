// The smoothed history charts the Colors, Archetypes and Deck stats pages
// share: one small panel per line, showing each draft as a dot and a smoothed
// curve through them, against the all-time value. The server does the
// smoothing; this file only draws.

import React from 'react'
import { Slider } from "@mantine/core"
import { HoverInfo } from "../../components/kit/HoverInfo.js"
import { currentChartTheme } from "../../theme/chartTheme.js"
import { formatValue, gridValues, historyDomain, yearTicks } from "./historyModel.js"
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

// SMOOTHNESS_TIP explains the smoothness slider.
const SMOOTHNESS_TIP = "How far the curve reaches: about two thirds of its weight at each draft comes from " +
  "drafts within this many of it. Each dot is one draft, sized by how much it rests on. " +
  "The shaded band, on rates only, is where the true rate likely sits; the dashed line is the all-time value."

// SmoothnessSlider sets how many drafts on each side the curve averages over.
// It follows the drag on screen but reports only the released value, so
// dragging doesn't ask the server for every step along the way.
export function SmoothnessSlider({ value, onChange }) {
  const [shown, setShown] = React.useState(value)
  return (
    <HoverInfo title="Smoothness" info={SMOOTHNESS_TIP}>
      <div className="history-controls">
        <span className="stats-muted-small">Smoothness</span>
        <Slider
          className="history-slider"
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

// HistoryPanels draws one panel per entry in panels, each a { key, title,
// color, series }. All panels share a y-axis so their heights compare.
export function HistoryPanels({ drafts, panels }) {
  if (!drafts || drafts.length === 0 || panels.length === 0) {
    return null
  }
  const domain = historyDomain(panels.map(panel => panel.series))
  return (
    <div className="history-grid">
      {panels.map(panel => (
        <HistoryPanel key={panel.key} panel={panel} drafts={drafts} domain={domain} />
      ))}
    </div>
  )
}

// HistoryPanel is one line's chart: grid and year labels, the dots, the
// all-time line, the curve's range and the curve, with a hover tooltip.
function HistoryPanel({ panel, drafts, domain }) {
  // hovered is the draft under the pointer, and pointer is where to put its tooltip.
  const [hovered, setHovered] = React.useState(null)
  const [pointer, setPointer] = React.useState(null)
  const theme = currentChartTheme()
  const { series, color } = panel

  // x places a draft by its order, y a value, kept inside the panel.
  const x = index => LEFT + (index * (WIDTH - LEFT - RIGHT)) / Math.max(1, drafts.length - 1)
  const y = value => {
    const kept = Math.max(domain.lo, Math.min(domain.hi, value))
    return TOP + ((domain.hi - kept) * (HEIGHT - TOP - BOTTOM)) / (domain.hi - domain.lo)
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

  // Dots are sized relative to this series' biggest draft, so games and
  // per-deck averages both get readable sizes.
  const maxWeight = Math.max(1, ...series.points.map(point => point.weight))
  const dotRadius = weight => 2 + 5 * Math.sqrt(weight / maxWeight)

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
    <div className="history-panel">
      <div className="history-title">
        <span className="history-swatch" style={{ background: color }} />
        {panel.title}
      </div>
      <div className="stats-muted-small">All-time {formatValue(series.all_time, series.percent)}</div>
      <div className="history-plot">
        <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} width="100%" role="img" aria-label={`${panel.title} by draft`}>
          {gridValues(domain).map(value => (
            <g key={value}>
              <line x1={LEFT} x2={WIDTH - RIGHT} y1={y(value)} y2={y(value)} stroke={theme.grid} />
              <text x={LEFT - 6} y={y(value) + 5} textAnchor="end" fontSize={AXIS_FONT} fill={theme.muted}>
                {formatValue(value, series.percent, 0)}
              </text>
            </g>
          ))}
          {yearTicks(drafts).map(tick => (
            <text key={tick.label} x={x(tick.index)} y={HEIGHT - 6} fontSize={AXIS_FONT} fill={theme.muted}>{tick.label}</text>
          ))}

          {/* Each draft on its own, sized by how much it rests on so thin drafts recede. */}
          {series.points.map(point => (
            <circle key={point.draft} cx={x(point.draft)} cy={y(point.value)} r={dotRadius(point.weight)} fill={theme.muted} opacity={0.35} />
          ))}
          <line x1={LEFT} x2={WIDTH - RIGHT} y1={y(series.all_time)} y2={y(series.all_time)} stroke={theme.muted} strokeDasharray="4 3" />
          {rangeShape}
          <polyline points={curveLine} fill="none" stroke={color} strokeWidth={2} />

          {hovered !== null && (
            <line x1={x(hovered)} x2={x(hovered)} y1={TOP} y2={HEIGHT - BOTTOM} stroke={theme.text} opacity={0.35} />
          )}
          {hoveredPoint && (
            <circle cx={x(hovered)} cy={y(hoveredPoint.value)} r={dotRadius(hoveredPoint.weight) + 1} fill={theme.text} />
          )}
          {hovered !== null && series.curve[hovered] && (
            <circle cx={x(hovered)} cy={y(series.curve[hovered].value)} r={4} fill={color} stroke={theme.card} strokeWidth={1.5} />
          )}
          <rect
            x={LEFT} y={TOP} width={WIDTH - LEFT - RIGHT} height={HEIGHT - TOP - BOTTOM}
            fill="transparent" onMouseMove={onMove} onMouseLeave={onLeave}
          />
        </svg>
        {pointer && <HoverTooltip index={hovered} series={series} drafts={drafts} pointer={pointer} theme={theme} />}
      </div>
    </div>
  )
}

// HoverTooltip spells out the hovered draft next to the pointer: its own
// value, the smoothed value and range there, and the all-time value.
function HoverTooltip({ index, series, drafts, pointer, theme }) {
  const own = series.points.find(point => point.draft === index)
  const curve = series.curve[index]

  let ownText = "No data this draft"
  if (own) {
    // The server sends plural nouns ("decks"), so a weight of one drops the "s".
    const count = Math.round(own.weight)
    const noun = count === 1 ? series.weight_noun.replace(/s$/, "") : series.weight_noun
    ownText = `This draft: ${formatValue(own.value, series.percent)} (${count} ${noun})`
  }
  let curveText = null
  if (curve) {
    curveText = `Smoothed: ${formatValue(curve.value, series.percent)}`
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
    <div className="history-tooltip" style={style}>
      <div className="history-tooltip-title" style={{ color: theme.text }}>
        Draft {index + 1} · {drafts[index].date}
      </div>
      <div>{ownText}</div>
      {curveText && <div>{curveText}</div>}
      <div>All-time: {formatValue(series.all_time, series.percent)}</div>
    </div>
  )
}
