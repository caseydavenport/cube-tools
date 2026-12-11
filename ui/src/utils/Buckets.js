// Axis styles the stats charts share.

// largeTicks is the tick label style for the big stats charts.
export const largeTicks = {
  font: {
    size: 16,
  },
}

// bucketTicks thins the Charts page's time-bucket dates to about six evenly
// spaced labels. Chart.js's autoSkip shrinks the font instead of dropping
// labels on a category axis, so this blanks the rest itself.
export const bucketTicks = {
  autoSkip: false,
  maxRotation: 0,
  minRotation: 0,
  callback: function (value, index, ticks) {
    const step = Math.max(1, Math.ceil(ticks.length / 6))
    return index % step === 0 ? this.getLabelForValue(value) : ""
  },
}

// Convenience wrapper for charts whose x-axis carries no other config.
export const bucketXScale = { ticks: bucketTicks }
