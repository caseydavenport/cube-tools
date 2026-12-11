// The Archetypes page's Over time tab: the macro archetypes or a few tags,
// one smoothed panel each, for one measure at a time.

import React from 'react'
import { MultiSelect } from "@mantine/core"
import { ChoiceHeader } from "../../components/Dropdown.js"
import { SectionCard } from "../../components/kit/SectionCard.js"
import { availableValue, visibleItems } from "../../utils/dataKinds.js"
import { seriesColor } from "../../theme/chartTheme.js"
import { HistoryPanels, SmoothnessSlider } from "../history/HistoryCharts.js"
import { archetypeColor } from "./archetypeHelpers.js"
import { HISTORY_MEASURES, MACROS, MAX_TAGS, shownTags, tagNames } from "./archetypeHistoryModel.js"
import "../stats.css"

// measureLabel returns a measure's label, for the card and panel titles.
function measureLabel(value) {
  const option = HISTORY_MEASURES.find(o => o.value === value)
  if (option) {
    return option.label
  }
  return HISTORY_MEASURES[0].label
}

// capitalize turns "aggro" into "Aggro" for panel titles.
function capitalize(name) {
  return name.charAt(0).toUpperCase() + name.slice(1)
}

// ArchetypeHistoryTab draws the chosen groups' panels with controls for
// macro archetypes or tags, which tags, the smoothness, and the measure.
export function ArchetypeHistoryTab({ history, archetypeData, info, smoothness, onSmoothnessChanged }) {
  const [kind, setKind] = React.useState("macro")
  const [chosen, setChosen] = React.useState("win")
  const [picked, setPicked] = React.useState([])

  // A chosen measure the cube can't fill, like Win % without results, falls back to one it can.
  const measures = visibleItems(HISTORY_MEASURES, info)
  const measure = availableValue(chosen, HISTORY_MEASURES, info)

  // Macro archetypes keep their page colors; tags take the series palette in order.
  let groups = MACROS
  let colorOf = archetypeColor
  let titleOf = capitalize
  if (kind === "tags") {
    groups = shownTags(picked, archetypeData)
    colorOf = group => seriesColor(groups.indexOf(group))
    titleOf = group => group
  }

  const panels = []
  for (const group of groups) {
    if (history && history.groups[group]) {
      panels.push({
        key: group,
        title: `${titleOf(group)} ${measureLabel(measure)}`,
        color: colorOf(group),
        series: history.groups[group][measure],
      })
    }
  }

  const controls = (
    <div className="history-controls">
      <ChoiceHeader
        label=""
        options={[
          { label: "Archetypes", value: "macro" },
          { label: "Tags", value: "tags" },
        ]}
        value={kind}
        onChange={(e) => setKind(e.target.value)}
      />
      {kind === "tags" && (
        <MultiSelect
          className="colors-trend-picker"
          size="xs"
          data={tagNames(archetypeData)}
          value={groups}
          onChange={setPicked}
          maxValues={MAX_TAGS}
          searchable
          placeholder={`Pick up to ${MAX_TAGS}`}
          aria-label="Tags to show"
        />
      )}
      <SmoothnessSlider value={smoothness} onChange={onSmoothnessChanged} />
      <ChoiceHeader
        label=""
        options={measures}
        value={measure}
        onChange={(e) => setChosen(e.target.value)}
      />
    </div>
  )

  return (
    <SectionCard title={measureLabel(measure)} action={controls}>
      <HistoryPanels drafts={history && history.drafts} panels={panels} />
    </SectionCard>
  )
}
