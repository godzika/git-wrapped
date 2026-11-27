package stats

import "slices"

// HeatLevels buckets each day into 0 (nothing) … 4 (on fire) for a
// heatmap. It uses quartiles of the active days, so one crazy day doesn't
// wash out the rest.
func HeatLevels(daily []int) []int {
	var active []int
	for _, n := range daily {
		if n > 0 {
			active = append(active, n)
		}
	}
	out := make([]int, len(daily))
	if len(active) == 0 {
		return out
	}
	slices.Sort(active)
	q := func(p float64) int { return active[int(p*float64(len(active)-1))] }
	q1, q2, q3, top := q(0.25), q(0.5), q(0.75), active[len(active)-1]
	for i, n := range daily {
		switch {
		case n == 0:
			out[i] = 0
		case top <= 4:
			out[i] = n
		case n <= q1:
			out[i] = 1
		case n <= q2:
			out[i] = 2
		case n <= q3:
			out[i] = 3
		default:
			out[i] = 4
		}
	}
	return out
}
