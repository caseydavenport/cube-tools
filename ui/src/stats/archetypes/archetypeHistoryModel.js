// Which archetypes and tags the Archetypes page's Over time tab draws. Kept
// free of React so node tests can load it.

// MACROS are the three macro archetypes, in the order their panels show.
export const MACROS = ["aggro", "midrange", "control"]

// MAX_TAGS is how many tag panels the tab draws at once.
export const MAX_TAGS = 4

// HISTORY_MEASURES are what the tab can show over time. Each names a series in
// the archetype history response; needs hides results-based ones on cubes
// without match results.
export const HISTORY_MEASURES = [
  { value: "win", label: "Win %", needs: ["results"] },
  { value: "build", label: "Build %" },
  { value: "winning", label: "Winning records", needs: ["results"] },
  { value: "trophy", label: "Trophies", needs: ["results"] },
  { value: "last_place", label: "Last places", needs: ["results"] },
  { value: "mana_value", label: "Avg mana value" },
]

// tagNames lists the tags in archetypeData, most-built first.
export function tagNames(archetypeData) {
  const tags = []
  for (const [name, row] of archetypeData) {
    if (!MACROS.includes(name)) {
      tags.push({ name, count: row.count || 0 })
    }
  }
  tags.sort((a, b) => b.count - a.count || a.name.localeCompare(b.name))
  return tags.map(tag => tag.name)
}

// shownTags keeps the picked tags that still exist, at most MAX_TAGS of them,
// or falls back to the most-built tags when none are picked.
export function shownTags(picked, archetypeData) {
  const names = tagNames(archetypeData)
  const kept = picked.filter(name => names.includes(name)).slice(0, MAX_TAGS)
  if (kept.length > 0) {
    return kept
  }
  return names.slice(0, MAX_TAGS)
}
