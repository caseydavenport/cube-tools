package stats

import (
	"math"

	"gonum.org/v1/gonum/stat/distuv"
)

// defaultConfidence applies when a request sets none. At 0.80, shuffled data
// with no real effects flagged as many cards significant as real data did, so
// the default is 0.95.
const defaultConfidence = 0.95

// resolveConfidence clamps a requested confidence level into (0,1), falling
// back to the default for unset or nonsensical values.
func resolveConfidence(conf float64) float64 {
	if conf <= 0 || conf >= 1 {
		return defaultConfidence
	}
	return conf
}

// zForConfidence returns the two-sided normal critical value for a confidence
// level (e.g. 0.95 -> ~1.96).
func zForConfidence(conf float64) float64 {
	return distuv.UnitNormal.Quantile((1 + resolveConfidence(conf)) / 2)
}

// wilsonInterval returns the Wilson score interval for a win rate at critical
// value z, on the same 0-100 scale as winPctOf and rounded to one decimal.
// Wilson holds up on small samples and rates near 0 or 1 where the plain normal
// approximation doesn't. Draws count as half a win to match winPctOf, so the
// point estimate sits inside the interval. A record with no games returns (0, 0).
func wilsonInterval(wins, losses, draws int, z float64) (float64, float64) {
	n := float64(wins + losses + draws)
	if n == 0 {
		return 0, 0
	}

	// Observed rate, draws as half a win.
	phat := (float64(wins) + float64(draws)/2) / n
	return wilsonBounds(phat, n, z)
}

// wilsonBounds is wilsonInterval for an observed rate phat over n games. The
// game count can be fractional, such as an effective count from weighted games.
func wilsonBounds(phat, n, z float64) (float64, float64) {
	z2 := z * z
	denom := 1 + z2/n
	center := (phat + z2/(2*n)) / denom
	margin := (z / denom) * math.Sqrt(phat*(1-phat)/n+z2/(4*n*n))

	low := max(0, center-margin)
	high := min(1, center+margin)
	return math.Round(1000*low) / 10, math.Round(1000*high) / 10
}
