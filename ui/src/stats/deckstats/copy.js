// All the text the Deck stats page shows, in one place so it can be edited
// without touching component code. One key per component file; text with
// values in it is a function that takes named values and returns the whole
// sentence.

export const DECKSTATS_COPY = {
  // DeckWidget.js: the two chart pickers. The option labels are display text;
  // the option values the code switches on stay in the component.
  widget: {
    chartLabel: "Chart",

    optionPieNumColors: "Pie: # Colors",
    optionDeckAvgMana: "Deck Avg. Mana Value",
    optionTotalBasics: "Avg. Basics per Deck",
    optionInteractionColor: "Interaction by Color",
    optionAvgRemoval: "Avg. Removal per-deck",
    optionAvgCounterspells: "Avg. Counterspells per-deck",
    optionSideboardSize: "Sideboard Size",
    optionRemovalManaCost: "Removal Mana Cost",
    optionAvgColorsTime: "Avg. # Colors over time",
    optionDeckScatter: "Deck Scatter Plot",
  },

  // DeckScatter.js and scatterAxes.js: the axis labels and the chart's labels.
  scatter: {
    axisInteraction: "# interaction",
    axisCreatures: "# creatures",
    axisWinPercent: "win %",
    axisAvgManaValue: "avg. mana value",

    xAxisLabel: "X Axis",
    yAxisLabel: "Y Axis",
    datasetLabel: "All decks",
    title: (yAxis, xAxis) => `${yAxis} vs. ${xAxis} (all drafts)`,
  },

  // DeckShapeCharts.js: the colors pie's title.
  shapeCharts: {
    pieTitle: "# Colors",
  },
}
