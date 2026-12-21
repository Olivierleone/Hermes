package api

import "hermes/internal/omnibus"

// Rebuild derived recognition evidence from stored observations.
// Never writes verified issue locations or modifies the saved job.
func refreshCheckpointEvidence(checkpoint *analysisCheckpoint) error {
	if checkpoint.Catalog == nil ||
		len(checkpoint.Catalog.References) == 0 ||
		checkpoint.Selection == nil ||
		checkpoint.OCR == nil ||
		checkpoint.Artwork == nil ||
		checkpoint.Artwork.Status != "complete" ||
		len(checkpoint.ArtworkReferences) == 0 {
		return nil
	}

	proposals := omnibus.FuseOCR(
		*checkpoint.Selection, checkpoint.OCR,
	)

	proposals = omnibus.FuseIssueEvidence(
		proposals, checkpoint.Catalog.References,
	)

	if checkpoint.Numbered != nil && numberedRecognitionEnabled() {
		numbered := omnibus.NumberedIssueProposals(
			checkpoint.Numbered,
			checkpoint.Catalog.References,
		)

		proposals = omnibus.MergeNumberedEvidence(
			proposals, numbered,
		)
	}

	pages := make([]int, 0, len(proposals.Candidates))

	for _, candidate := range proposals.Candidates {
		pages = append(pages, candidate.Page)
	}

	fusion, err := omnibus.FuseArtworkAndOCR(
		pages,
		checkpoint.Artwork.Observations,
		proposals.IssueProposals,
		checkpoint.ArtworkReferences,
	)

	if err != nil {
		return err
	}

	checkpoint.ArtworkFusion = fusion
	checkpoint.Selection = &proposals

	return nil
}
