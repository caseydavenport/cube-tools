// Which data each stats page needs, so a page only asks the server for what
// it shows. Kept free of React so node tests can load it.

// ALL_SOURCES names every piece of data the stats pages load.
export const ALL_SOURCES = [
  "decks", "cube", "drafts", "archetypeMatchups",
  "cardStats",
  "colorStats", "colorStatsOverTime", "colorHistory", "colorMatchups", "colorsPlayed", "colorMethods",
  "archetypeStats", "archetypeStatsOverTime", "playerStats", "deckCharts",
]

// VIEW_SOURCES lists the data each page reads. decks feed the toolbar's
// summary, and cube feeds the filter's card suggestions.
export const VIEW_SOURCES = {
  cards: ["decks", "cube", "drafts", "cardStats", "archetypeStats"],
  colors: ["decks", "cube", "colorStats", "colorStatsOverTime", "colorHistory", "colorMatchups", "colorsPlayed", "colorMethods"],
  types: ["decks", "cube", "archetypeMatchups", "archetypeStats", "archetypeStatsOverTime", "deckCharts"],
  deckstats: ["decks", "cube", "drafts", "archetypeStats", "deckCharts"],
  players: ["decks", "cube", "playerStats"],
}

// viewNeeds reports whether a page needs a source. A page the table doesn't
// know loads everything, so a new page never shows empty charts.
export function viewNeeds(view, source) {
  const sources = VIEW_SOURCES[view]
  if (sources === undefined) {
    return true
  }
  return sources.includes(source)
}
