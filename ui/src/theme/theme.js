import { createTheme } from "@mantine/core"
import { FONT, PRIMARY_SHADES, LIGHT, DARK, MANA, COLORLESS, LAND } from "./tokens.js"

// theme is the Mantine theme: the "sylvan" scale as the primary color
// (a lighter shade in dark mode so it stays readable), the font, and corner radius.
export const theme = createTheme({
  primaryColor: "sylvan",
  primaryShade: { light: 6, dark: 4 },
  colors: { sylvan: PRIMARY_SHADES },
  fontFamily: FONT,
  headings: { fontFamily: FONT },
  defaultRadius: "md",
})

// schemeVars turns one palette (LIGHT or DARK) into CSS variables. It also
// overrides Mantine's own body background and text colors so Mantine components
// and plain CSS pages use the same palette.
function schemeVars(palette) {
  return {
    "--se-page": palette.page,
    "--se-card": palette.card,
    "--se-text": palette.text,
    "--se-muted": palette.muted,
    "--se-border": palette.border,
    "--se-sidebar": palette.sidebar,
    "--se-good": palette.good,
    "--se-bad": palette.bad,
    "--se-warn": palette.warn,
    "--se-shadow": palette.shadow,
    "--se-shadow-pop": palette.shadowPop,
    "--mantine-color-body": palette.page,
    "--mantine-color-text": palette.text,
  }
}

// cssVariablesResolver publishes the tokens as --se-* variables so plain CSS
// can follow the active color scheme.
export function cssVariablesResolver() {
  return {
    variables: {
      "--se-mana-w": MANA.W,
      "--se-mana-u": MANA.U,
      "--se-mana-b": MANA.B,
      "--se-mana-r": MANA.R,
      "--se-mana-g": MANA.G,
      "--se-mana-c": COLORLESS,
      "--se-mana-l": LAND,
    },
    light: schemeVars(LIGHT),
    dark: schemeVars(DARK),
  }
}
