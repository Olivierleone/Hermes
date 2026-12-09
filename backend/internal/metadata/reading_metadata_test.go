package metadata

import "testing"

// TestComicInfoReadingMetadata verifies explicit embedded
// reading-order information is preserved during extraction.
func TestComicInfoReadingMetadata(t *testing.T) {
	data := []byte(`
<ComicInfo>
    <Series>Amazing Spider-Man</Series>
    <Number>532</Number>
    <AlternateSeries>Example Reading Order</AlternateSeries>
    <AlternateNumber>12</AlternateNumber>
    <AlternateCount>40</AlternateCount>
    <StoryArc>Example Crossover</StoryArc>
    <StoryArcNumber>8</StoryArcNumber>
    <SeriesGroup>Example Universe</SeriesGroup>
    <Web>https://example.com/comic/532</Web>
</ComicInfo>
`)

	result, err := ParseComicInfo(data)
	if err != nil {
		t.Fatal(err)
	}

	if result.AlternateSeries != "Example Reading Order" ||
		result.AlternateNumber != "12" ||
		result.AlternateCount == nil ||
		*result.AlternateCount != 40 ||
		result.StoryArcNumber != "8" ||
		result.SeriesGroup != "Example Universe" ||
		result.WebReference != "https://example.com/comic/532" {
		t.Fatalf("unexpected reading metadata: %+v", result)
	}
}

// TestComicInfoInvalidAlternateCount verifies malformed
// counts cannot invalidate otherwise useful metadata.
func TestComicInfoInvalidAlternateCount(t *testing.T) {
	for _, value := range []string{
		"-1", "0", "invalid", "100001",
	} {
		t.Run(value, func(t *testing.T) {
			result, err := ParseComicInfo([]byte(
				"<ComicInfo>" +
					"<Title>Example</Title>" +
					"<AlternateCount>" + value +
					"</AlternateCount>" +
					"</ComicInfo>",
			))

			if err != nil {
				t.Fatal(err)
			}

			if result.AlternateCount != nil ||
				result.Title != "Example" {
				t.Fatalf("unexpected metadata: %+v", result)
			}
		})
	}
}
