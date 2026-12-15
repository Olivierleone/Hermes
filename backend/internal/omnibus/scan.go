package omnibus

import (
	"bytes"
	"context"
	"errors"
	"hermes/internal/archive"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"time"
)

var ErrDeferred = errors.New("analysis deferred for reader")
var ErrLimit = errors.New("analysis resource limit exceeded")

const MaxImageBytes = 32 << 20
const MaxImagePixels = 16_000_000

type ScanResult struct {
	Version   string     `json:"version"`
	Features  []Features `json:"features"`
	Skipped   []int      `json:"skipped"`
	NextPage  int        `json:"nextPage"`
	Complete  bool       `json:"complete"`
	Selection *Selection `json:"selection,omitempty"`
	OCR       *OCRState  `json:"ocr,omitempty"`
}

// Scan consumes native reader order, holds one decoded page at a time, and
// returns a resumable compact checkpoint when interactive readers need priority.
// Callers must authorize, exclude manga and revalidate before publishing.
func Scan(ctx context.Context, book archive.Book, prior ScanResult, busy func() bool) (ScanResult, error) {
	result := prior
	if result.Version != "" && result.Version != DetectorVersion {
		return result, ErrLimit
	}
	result.Version = DetectorVersion
	if book.PageCount() < 1 || book.PageCount() > MaxPages || len(prior.Features) > MaxPages || len(prior.Skipped) > MaxPages {
		return result, ErrLimit
	}
	if result.NextPage < 1 {
		result.NextPage = 1
	}
	if result.NextPage > book.PageCount()+1 {
		return result, ErrLimit
	}
	previous := 0.0
	if len(result.Features) > 0 && result.Features[len(result.Features)-1].Page == result.NextPage-1 {
		previous = result.Features[len(result.Features)-1].White
	}
	for page := result.NextPage; page <= book.PageCount(); page++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if busy != nil && busy() {
			return result, ErrDeferred
		}
		stream, err := book.OpenPage(page - 1)
		if err != nil {
			return result, err
		}
		data, readErr := io.ReadAll(io.LimitReader(stream, MaxImageBytes+1))
		closeErr := stream.Close()
		if readErr != nil {
			return result, readErr
		}
		if closeErr != nil {
			return result, closeErr
		}
		if len(data) > MaxImageBytes {
			result.Skipped = append(result.Skipped, page)
			result.NextPage = page + 1
			previous = 0
			continue
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > MaxImagePixels {
			result.Skipped = append(result.Skipped, page)
			result.NextPage = page + 1
			previous = 0
			continue
		}
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if busy != nil && busy() {
			return result, ErrDeferred
		}
		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			result.Skipped = append(result.Skipped, page)
			result.NextPage = page + 1
			previous = 0
			continue
		}
		f := Extract(decoded, page, previous)
		result.Features = append(result.Features, f)
		previous = f.White
		result.NextPage = page + 1
	}
	result.Complete = true
	return result, nil
}

// ScanOCR processes only visually selected pages and checkpoints after each
// page. OCR failures are retained as evidence and do not fail the archive scan.
func ScanOCR(ctx context.Context, book archive.Book, state *OCRState, candidates []Candidate, provider OCRProvider, busy func() bool, budget time.Duration) (*OCRState, error) {
	if state == nil {
		state = &OCRState{Version: OCRVersion, Status: "pending"}
	}
	if state.Version == "" {
		state.Version = OCRVersion
	}
	if state.Version != OCRVersion {
		return state, ErrLimit
	}
	if state.Status == "complete" || state.Status == "partial" || state.Status == "unavailable" {
		return state, nil
	}
	if provider == nil {
		state.Status = "unavailable"
		state.Next = len(candidates)
		return state, nil
	}
	if state.Next < 0 || state.Next > len(candidates) || len(state.Observations) > MaxCandidates {
		return state, ErrLimit
	}
	started := time.Now()
	for state.Next < len(candidates) {
		if err := ctx.Err(); err != nil {
			return state, err
		}
		if busy != nil && busy() {
			return state, ErrDeferred
		}
		if budget > 0 && time.Since(started) >= budget {
			return state, ErrDeferred
		}
		candidate := candidates[state.Next]
		observation := OCRObservation{Page: candidate.Page}
		data, err := readOCRPage(ctx, book, candidate.Page)
		if err == nil {
			var payloads [][]byte
			payloads, err = prepareOCRPayloads(data, candidate.Signals)
			if err == nil {
				requests := make([]OCRRequest, 0, len(payloads))
				for _, payload := range payloads {
					requests = append(requests, OCRRequest{Page: candidate.Page, Signals: candidate.Signals, Image: payload})
				}
				if regions, ok := provider.(OCRRegionProvider); ok {
					var result OCRResult
					result, err = recognizeWithPriority(ctx, busy, func(callContext context.Context) (OCRResult, error) {
						return regions.RecognizeRegions(callContext, requests)
					})
					if err == nil {
						observation.Backend = result.Backend
						observation.Text = result.Text
						observation.Confidence = result.Confidence
						observation.Boxes = result.Boxes
					}
				} else {
					var result OCRResult
					result, err = recognizeWithPriority(ctx, busy, func(callContext context.Context) (OCRResult, error) {
						return provider.Recognize(callContext, requests[0])
					})
					if err == nil {
						observation.Backend = result.Backend
						observation.Text = result.Text
						observation.Confidence = result.Confidence
						observation.Boxes = result.Boxes
					}
				}
			}
		}
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return state, err
			}
			observation.Error = ocrErrorName(err)
			state.Failed++
		}
		state.Observations = append(state.Observations, observation)
		state.Next++
	}
	if state.Failed > 0 {
		state.Status = "partial"
	} else {
		state.Status = "complete"
	}
	return state, nil
}

func recognizeWithPriority(ctx context.Context, busy func() bool, recognize func(context.Context) (OCRResult, error)) (OCRResult, error) {
	if busy == nil {
		return recognize(ctx)
	}
	callContext, cancel := context.WithCancel(ctx)
	defer cancel()
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-finished:
				return
			case <-callContext.Done():
				return
			case <-ticker.C:
				if busy() {
					cancel()
					return
				}
			}
		}
	}()
	return recognize(callContext)
}

func ocrErrorName(err error) string {
	switch {
	case errors.Is(err, ErrOCRUnavailable):
		return "unavailable"
	case errors.Is(err, ErrOCRPayload):
		return "payload_limit"
	case errors.Is(err, ErrOCROutputLimit):
		return "output_limit"
	default:
		return "worker_error"
	}
}

// FuseOCR attaches bounded OCR evidence to visual candidates without changing
// their visual score or review_required status.
func FuseOCR(selection Selection, state *OCRState) Selection {
	selection.OCRStatus = "unavailable"
	if state == nil {
		return selection
	}
	selection.OCRStatus = state.Status
	selection.OCRFailed = state.Failed
	byPage := make(map[int]OCRObservation, len(state.Observations))
	for _, observation := range state.Observations {
		byPage[observation.Page] = observation
	}
	for i := range selection.Candidates {
		observation, ok := byPage[selection.Candidates[i].Page]
		if !ok {
			continue
		}
		selection.Candidates[i].OCRText = observation.Text
		selection.Candidates[i].OCRConfidence = observation.Confidence
		selection.Candidates[i].OCRBackend = observation.Backend
		selection.Candidates[i].OCRError = observation.Error
		if observation.Text != "" {
			selection.Candidates[i].Signals = append(selection.Candidates[i].Signals, "ocr_text")
		}
	}
	return selection
}
