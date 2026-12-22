package metadata

import (
	"regexp"
	"strings"
)

type BackCoverEvidence struct {
	Publisher bool
	Copyright bool
	ISBN      bool
	Synopsis  bool
	Score     int
}

var backPublisherPattern = regexp.MustCompile(
	`(?i)\b(marvel|dc comics|image comics|dark horse|idw publishing|boom studios|dynamite entertainment)\b`,
)

var backCopyrightPattern = regexp.MustCompile(
	`(?i)(all rights reserved|copyright|printed in|trademarks|published by|©)`,
)

var backISBNPattern = regexp.MustCompile(
	`(?i)\bisbn(?:-1[03])?\s*:?\s*[0-9][0-9x -]{8,20}`,
)

var backSynopsisPattern = regexp.MustCompile(
	`(?i)\b(collecting|collects|collected edition|originally published|this volume|this collection|this omnibus)\b`,
)

func EvaluateBackCoverText(text string) BackCoverEvidence {
	text = strings.Join(strings.Fields(text), " ")

	result := BackCoverEvidence{
		Publisher: backPublisherPattern.MatchString(text),
		Copyright: backCopyrightPattern.MatchString(text),
		ISBN:      backISBNPattern.MatchString(text),
		Synopsis:  backSynopsisPattern.MatchString(text),
	}

	if result.Publisher {
		result.Score++
	}
	if result.Copyright {
		result.Score += 2
	}
	if result.ISBN {
		result.Score += 3
	}
	if result.Synopsis {
		result.Score += 2
	}

	return result
}
