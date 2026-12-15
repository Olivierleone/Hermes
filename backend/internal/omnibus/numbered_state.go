package omnibus

const NumberedRecognitionVersion = "numbered-recognition-v1"

type NumberedObservation struct {
	Page       int     `json:"page"`
	Number     string  `json:"number,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	Status     string  `json:"status"`
}

type NumberedRecognitionState struct {
	Version      string                `json:"version"`
	Status       string                `json:"status"`
	Next         int                   `json:"next"`
	Observations []NumberedObservation `json:"observations,omitempty"`
	Gaps         []NumberedGap         `json:"gaps,omitempty"`
	NextGap      int                   `json:"nextGap"`
	NextSearch   int                   `json:"nextSearch"`
	Recoveries   []NumberedRecovery    `json:"recoveries,omitempty"`
	Failed       int                   `json:"failed"`
}

func NewNumberedRecognitionState() *NumberedRecognitionState {
	return &NumberedRecognitionState{
		Version: NumberedRecognitionVersion,
		Status:  "pending",
	}
}

func (s *NumberedRecognitionState) Validate(candidateCount int) error {
	if s == nil ||
		s.Version != NumberedRecognitionVersion ||
		candidateCount < 0 ||
		candidateCount > MaxCandidates ||
		s.Next < 0 ||
		s.Next > candidateCount ||
		len(s.Observations) != s.Next ||
		len(s.Gaps) > MaxCandidates ||
		s.NextGap < 0 ||
		s.NextGap > len(s.Gaps) ||
		s.NextSearch < 0 ||
		s.NextSearch > 32 ||
		len(s.Recoveries) != s.NextGap ||
		s.Failed < 0 ||
		s.Failed > s.Next {
		return ErrLimit
	}

	if s.NextGap == len(s.Gaps) && s.NextSearch != 0 {
		return ErrLimit
	}

	switch s.Status {
	case "pending", "recognizing", "recovering",
		"complete", "partial", "unavailable":
		return nil
	default:
		return ErrLimit
	}
}
