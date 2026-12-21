package omnibus

import "fmt"

func ValidateCollectionArtwork(
	contents []IssueReference,
	refs []MetronSeriesReference,
) error {
	if needsGCDCollectionBridge(contents) {
		return validateGCDCollectionArtwork(contents, refs)
	}

	if _, err := planMetronCollection(contents); err != nil {
		return err
	}

	if len(contents) != len(refs) {
		return fmt.Errorf("incomplete collection artwork")
	}

	if _, err := NewArtworkMatcher(refs); err != nil {
		return err
	}

	key := func(series, number string, year, volume int) string {
		return fmt.Sprintf(
			"%s|%s|%d|%d",
			normalizeRecognitionText(series),
			numberedReferenceNumber(number),
			year,
			volume,
		)
	}

	expected := make(map[string]bool)

	for _, issue := range contents {
		expected[key(
			issue.Series,
			issue.Number,
			*issue.StartYear,
			*issue.RunVolume,
		)] = true
	}

	for _, ref := range refs {
		if ref.SeriesID < 1 ||
			ref.CanonicalID != "" ||
			ref.Source != "metron" {
			return fmt.Errorf("invalid external reference provenance")
		}

		identity := key(
			ref.Series,
			ref.Number,
			ref.StartYear,
			ref.RunVolume,
		)

		if !expected[identity] {
			return fmt.Errorf("unexpected external collection identity")
		}

		delete(expected, identity)
	}

	if len(expected) != 0 {
		return fmt.Errorf("missing collection artwork identity")
	}

	return nil
}
