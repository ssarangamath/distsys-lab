// Package stats summarises response times the way DDIA ch 1 recommends:
// as a distribution (percentiles), not a single average.
package stats

import (
	"sort"
	"time"
)

// Mean is the arithmetic average. Done for you, as a contrast:
// run the experiments and watch how little it tells you about the slow requests.
func Mean(samples []time.Duration) time.Duration {
	if len(samples) == 0 {
		return 0
	}
	var sum time.Duration
	for _, s := range samples {
		sum += s
	}
	return sum / time.Duration(len(samples))
}

// Percentile returns the p-th percentile (0 < p <= 100) of samples
// using the nearest-rank method:
//
//	sort ascending, then take the value at rank = ceil(p/100 * n) (1-based).
//
// Examples for samples 10,20,...,100 ms (n = 10):
//
//	p50 -> rank 5  -> 50 ms
//	p90 -> rank 9  -> 90 ms
//	p99 -> rank 10 -> 100 ms
//
// It must not modify the caller's slice, and returns 0 for an empty slice.
func Percentile(samples []time.Duration, p float64) time.Duration {
	// TODO(you): implement nearest-rank percentile.
	// Hints: copy the slice, sort.Slice it, compute the rank with math.Ceil,
	// clamp the rank to [1, n], and return sorted[rank-1].
	_ = sort.Slice
	return 0
}

// Summary is what the load generator prints.
type Summary struct {
	Count                     int
	Mean, P50, P95, P99, P999 time.Duration
}

// Summarise computes all the numbers at once.
func Summarise(samples []time.Duration) Summary {
	return Summary{
		Count: len(samples),
		Mean:  Mean(samples),
		P50:   Percentile(samples, 50),
		P95:   Percentile(samples, 95),
		P99:   Percentile(samples, 99),
		P999:  Percentile(samples, 99.9),
	}
}
