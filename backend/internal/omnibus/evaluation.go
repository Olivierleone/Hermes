package omnibus

type EvaluationReport struct {
	Expected      int     `json:"expected"`
	Proposed      int     `json:"proposed"`
	TruePositive  int     `json:"truePositive"`
	FalsePositive int     `json:"falsePositive"`
	Missed        int     `json:"missed"`
	Ambiguous     int     `json:"ambiguous"`
	Precision     float64 `json:"precision"`
	Recall        float64 `json:"recall"`
}

// EvaluateSelection compares proposals with an independent page label set.
// It reports abstentions and ambiguous labels separately from precision/recall.
func EvaluateSelection(selection Selection, expected map[int]bool, ambiguous map[int]bool) EvaluationReport {
	report := EvaluationReport{Expected: len(expected), Proposed: len(selection.Candidates)}
	seen := make(map[int]bool, len(selection.Candidates))
	for _, candidate := range selection.Candidates {
		if seen[candidate.Page] {
			continue
		}
		seen[candidate.Page] = true
		if ambiguous[candidate.Page] {
			report.Ambiguous++
		}
		if expected[candidate.Page] {
			report.TruePositive++
		} else {
			report.FalsePositive++
		}
	}
	for page := range expected {
		if !seen[page] {
			report.Missed++
		}
	}
	if report.Proposed > 0 {
		report.Precision = float64(report.TruePositive) / float64(report.Proposed)
	}
	if report.Expected > 0 {
		report.Recall = float64(report.TruePositive) / float64(report.Expected)
	}
	return report
}
