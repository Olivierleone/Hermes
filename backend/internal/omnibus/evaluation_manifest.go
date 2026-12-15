package omnibus

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// EvaluationManifest describes a manually labelled, independent recognition
// set. It contains references and page labels, never archive bytes.
type EvaluationManifest struct {
	Version string           `json:"version"`
	Cases   []EvaluationCase `json:"cases"`
}

type EvaluationCase struct {
	ID                  string `json:"id"`
	Split               string `json:"split"`  // holdout or calibration
	Format              string `json:"format"` // cbz or cbr
	SampleRef           string `json:"sampleRef"`
	ArchiveSHA256       string `json:"archiveSha256"`
	PageCount           int    `json:"pageCount"`
	ExpectedPages       []int  `json:"expectedPages"`
	AmbiguousPages      []int  `json:"ambiguousPages"`
	GroundTruthComplete bool   `json:"groundTruthComplete"`
}

// Validate rejects labels that could silently inflate precision or recall.
// Holdout cases must have complete labels and stable, non-personal references.
func (m EvaluationManifest) Validate() error {
	if strings.TrimSpace(m.Version) == "" || len(m.Cases) == 0 {
		return errors.New("evaluation manifest requires a version and cases")
	}
	seen := make(map[string]bool, len(m.Cases))
	for _, c := range m.Cases {
		if strings.TrimSpace(c.ID) == "" || seen[c.ID] {
			return fmt.Errorf("duplicate or empty case id %q", c.ID)
		}
		seen[c.ID] = true
		if c.Split != "holdout" && c.Split != "calibration" {
			return fmt.Errorf("case %s has invalid split", c.ID)
		}
		if c.Format != "cbz" && c.Format != "cbr" {
			return fmt.Errorf("case %s has invalid format", c.ID)
		}
		if c.PageCount <= 0 || c.PageCount > MaxPages {
			return fmt.Errorf("case %s has invalid page count", c.ID)
		}
		if strings.ContainsAny(c.SampleRef, `\\/:`) || strings.TrimSpace(c.SampleRef) == "" {
			return fmt.Errorf("case %s must use a repository-local sample reference", c.ID)
		}
		if len(c.ArchiveSHA256) != 64 {
			return fmt.Errorf("case %s requires an archive sha256", c.ID)
		}
		if _, err := hex.DecodeString(c.ArchiveSHA256); err != nil {
			return fmt.Errorf("case %s has invalid archive sha256", c.ID)
		}
		if c.Split == "holdout" && !c.GroundTruthComplete {
			return fmt.Errorf("holdout case %s is not completely labelled", c.ID)
		}
		if err := validatePages(c.ID, c.PageCount, c.ExpectedPages); err != nil {
			return err
		}
		if err := validatePages(c.ID, c.PageCount, c.AmbiguousPages); err != nil {
			return err
		}
		labels := make(map[int]bool, len(c.ExpectedPages))
		for _, page := range c.ExpectedPages {
			labels[page] = true
		}
		for _, page := range c.AmbiguousPages {
			if labels[page] {
				return fmt.Errorf("case %s labels page %d both expected and ambiguous", c.ID, page)
			}
		}
	}
	return nil
}

func validatePages(id string, count int, pages []int) error {
	seen := make(map[int]bool, len(pages))
	for _, page := range pages {
		if page < 1 || page > count || seen[page] {
			return fmt.Errorf("case %s has invalid or duplicate page %d", id, page)
		}
		seen[page] = true
	}
	return nil
}

// EvaluateManifest aggregates only validated cases. The selections map is
// supplied by the caller after running the native pipeline on each sample.
func EvaluateManifest(manifest EvaluationManifest, selections map[string]Selection) (EvaluationReport, error) {
	if err := manifest.Validate(); err != nil {
		return EvaluationReport{}, err
	}
	var total EvaluationReport
	for _, c := range manifest.Cases {
		selection, ok := selections[c.ID]
		if !ok {
			return EvaluationReport{}, fmt.Errorf("missing selection for case %s", c.ID)
		}
		expected := make(map[int]bool, len(c.ExpectedPages))
		for _, page := range c.ExpectedPages {
			expected[page] = true
		}
		ambiguous := make(map[int]bool, len(c.AmbiguousPages))
		for _, page := range c.AmbiguousPages {
			ambiguous[page] = true
		}
		report := EvaluateSelection(selection, expected, ambiguous)
		total.Expected += report.Expected
		total.Proposed += report.Proposed
		total.TruePositive += report.TruePositive
		total.FalsePositive += report.FalsePositive
		total.Missed += report.Missed
		total.Ambiguous += report.Ambiguous
	}
	if total.Proposed > 0 {
		total.Precision = float64(total.TruePositive) / float64(total.Proposed)
	}
	if total.Expected > 0 {
		total.Recall = float64(total.TruePositive) / float64(total.Expected)
	}
	return total, nil
}
