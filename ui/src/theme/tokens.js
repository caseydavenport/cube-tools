// Design tokens shared by the Mantine theme. Kept free of imports so node
// tests can load it directly.

// FONT_STYLESHEET is the Google Fonts stylesheet that loads the app's typeface.
// src/index.js links it into the page.
export const FONT_STYLESHEET = "https://fonts.googleapis.com/css2?family=Alegreya+Sans:ital,wght@0,400;0,500;0,700;0,800;1,400&display=swap"

// FONT is the typeface for the whole app, with system fonts as the fallback.
export const FONT = "'Alegreya Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif"

// PRIMARY_SHADES is the "sylvan" spruce-green scale Mantine needs, lightest first.
export const PRIMARY_SHADES = [
  "#eef5f2", "#d6e8e1", "#b0d3c6", "#84b9a7", "#5a9c88",
  "#3d816d", "#2c6a58", "#235647", "#1b4438", "#13322a",
]

// LIGHT is the light-mode palette: page and card backgrounds, text and muted
// text, borders, the sidebar's flat background, and the good/bad/warn result
// colors. shadow is the color other shadows are mixed from. shadowPop is the
// soft shadow under popovers and card image previews.
export const LIGHT = {
  page: "#f5f6f3",
  card: "#ffffff",
  text: "#1f2a26",
  muted: "#66736d",
  border: "#e1e6e2",
  sidebar: "#edf1ed",
  good: "#16a34a",
  bad: "#e11d48",
  warn: "#b45309",
  shadow: "#1f2a26",
  shadowPop: "0 14px 34px -10px rgb(31 42 38 / 0.22), 0 2px 6px rgb(31 42 38 / 0.06)",
}

// DARK is the dark-mode palette, with the same keys as LIGHT. Its popover
// shadow is deeper, so a popover still lifts off a dark page.
export const DARK = {
  page: "#141a18",
  card: "#1b2320",
  text: "#eef2ef",
  muted: "#9aa8a1",
  border: "#2a3531",
  sidebar: "#18201d",
  good: "#4ade80",
  bad: "#fb7185",
  warn: "#fbbf24",
  shadow: "#000000",
  shadowPop: "0 18px 44px -10px rgb(0 0 0 / 0.7), 0 2px 8px rgb(0 0 0 / 0.35)",
}

// MANA colors match the land icons in public/img, so they don't change by scheme.
export const MANA = {
  W: "#f3e29d",
  U: "#80c1e7",
  B: "#9c91c9",
  R: "#f08676",
  G: "#93c775",
}

// COLORLESS and LAND sit beside the mana colors in color bars and card dots,
// for colorless spells and lands. Like MANA, they don't change by scheme.
export const COLORLESS = "#b9b4c7"
export const LAND = "#c9b48f"

// MULTICOLOR marks multicolor cards in charts, the way gold card frames do.
export const MULTICOLOR = "#c9a227"

// SERIES colors chart lines and bars that don't stand for a Magic color. Each
// reads on both the light and dark page, and none matches a MANA color.
export const SERIES = [
  "#3d816d", "#8b5cf6", "#f59e0b", "#f43f5e",
  "#0ea5e9", "#84cc16", "#d946ef", "#64748b",
]
