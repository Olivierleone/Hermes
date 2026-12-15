// Package benchmarkstats contains dependency-free percentile helpers used by
// local validation tools. It is deliberately not part of the request path.
package benchmarkstats

import "sort"

type Summary struct {
	Count int     `json:"count"`
	P50   float64 `json:"p50"`
	P95   float64 `json:"p95"`
	P99   float64 `json:"p99"`
}

func Summarize(values []float64) Summary {
	if len(values) == 0 {
		return Summary{}
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return Summary{Count: len(sorted), P50: quantile(sorted, .50), P95: quantile(sorted, .95), P99: quantile(sorted, .99)}
}

func quantile(sorted []float64, p float64) float64 {
	index := int(float64(len(sorted)-1) * p)
	return sorted[index]
}
