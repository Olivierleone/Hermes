package benchmarkstats

import "testing"

func TestSummarizePercentiles(t *testing.T) {
	result := Summarize([]float64{5, 1, 4, 2, 3})
	if result.Count != 5 || result.P50 != 3 || result.P95 != 4 || result.P99 != 4 {
		t.Fatalf("unexpected summary: %#v", result)
	}
}
