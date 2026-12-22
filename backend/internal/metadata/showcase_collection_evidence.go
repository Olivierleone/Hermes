package metadata

import (
	"regexp"
	"strings"
)

type ShowcaseCollectionEvidence struct {
	Publisher         bool
	CollectionWording bool
	IssueReferences   int
	IssueRanges       int
	StrongEvidence    bool
}

var showcaseIssueReferencePattern = regexp.MustCompile(
	`#[[:space:]]*[0-9]{1,4}(?:[[:space:]]*[-–][[:space:]]*[0-9]{1,4})?`,
)

var showcaseCollectionWordingPattern = regexp.MustCompile(
	`collecting|collectig|colecting|collects|collectededition`,
)

func EvaluateShowcaseCollectionText(text string) ShowcaseCollectionEvidence {
	compact := strings.ToLower(
		strings.Join(strings.Fields(text), ""),
	)

	references := showcaseIssueReferencePattern.FindAllString(text, -1)

	result := ShowcaseCollectionEvidence{
		Publisher:         backPublisherPattern.MatchString(text),
		CollectionWording: showcaseCollectionWordingPattern.MatchString(compact),
		IssueReferences:   len(references),
	}

	for _, reference := range references {
		if strings.ContainsAny(reference, "-–") {
			result.IssueRanges++
		}
	}

	result.StrongEvidence =
		result.Publisher &&
			result.CollectionWording &&
			result.IssueReferences >= 4 &&
			result.IssueRanges >= 1

	return result
}
