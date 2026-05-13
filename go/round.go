package tec

import "math"

// round2 rounds x to 2 decimal places using half-away-from-zero rule.
// Matches the JS implementation's Math.round((x * 100)) / 100 behaviour.
func round2(x float64) float64 {
	if x >= 0 {
		return math.Floor(x*100+0.5) / 100
	}
	return math.Ceil(x*100-0.5) / 100
}
