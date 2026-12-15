package omnibus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/disintegration/imaging"
)

const (
	OCRVersion          = "ocr-v2-v4c"
	MaxOCRText          = 512
	MaxOCRBoxes         = 64
	MaxOCROutput        = 64 << 10
	MaxOCRPayload       = 2 << 20
	DefaultOCRTimeout   = 1500 * time.Millisecond
	DefaultOCRDimension = 1100
	DefaultOCRIdle      = 30 * time.Second
	MaxOCRRegions       = 2
)

var (
	ErrOCRUnavailable = errors.New("ocr provider unavailable")
	ErrOCROutputLimit = errors.New("ocr output limit exceeded")
	ErrOCRPayload     = errors.New("ocr payload limit exceeded")
)

type OCRBox struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	X          int     `json:"x,omitempty"`
	Y          int     `json:"y,omitempty"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
}

type OCRRequest struct {
	Page    int
	Signals []string
	Image   []byte
}

type OCRResult struct {
	Backend    string
	Text       string
	Confidence float64
	Boxes      []OCRBox
}

type OCRProvider interface {
	Recognize(context.Context, OCRRequest) (OCRResult, error)
}

// OCRRegionProvider is an optional extension used by the preserved V4-C
// configuration. Existing one-shot providers continue to receive one image.
type OCRRegionProvider interface {
	RecognizeRegions(context.Context, []OCRRequest) (OCRResult, error)
}

type OCRState struct {
	Version      string           `json:"version"`
	Status       string           `json:"status"`
	Next         int              `json:"next"`
	Failed       int              `json:"failed"`
	Observations []OCRObservation `json:"observations,omitempty"`
}

type OCRObservation struct {
	Page       int      `json:"page"`
	Backend    string   `json:"backend,omitempty"`
	Text       string   `json:"text,omitempty"`
	Confidence float64  `json:"confidence,omitempty"`
	Boxes      []OCRBox `json:"boxes,omitempty"`
	Error      string   `json:"error,omitempty"`
}

type commandOCR struct {
	Binary  string
	Args    []string
	Timeout time.Duration
}

// persistentOCR keeps one worker/model alive while analysis is active. The
// worker protocol is length-prefixed binary JPEG in and length-prefixed JSON
// out; one-shot workers remain available for compatibility.
type persistentOCR struct {
	Binary  string
	Args    []string
	Timeout time.Duration
	Idle    time.Duration

	mu       sync.Mutex
	gate     chan struct{}
	cmd      *exec.Cmd
	cancel   context.CancelFunc
	stdin    io.WriteCloser
	stdout   io.ReadCloser
	inFlight bool
	idle     *time.Timer
}

type commandOCRResponse struct {
	Backend    string   `json:"backend"`
	Text       string   `json:"text"`
	Confidence float64  `json:"confidence"`
	Boxes      []OCRBox `json:"boxes"`
}

type limitedWriter struct {
	Buffer bytes.Buffer
	Limit  int
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if len(data) > w.Limit-w.Buffer.Len() {
		return 0, ErrOCROutputLimit
	}
	return w.Buffer.Write(data)
}

func NewConfiguredOCR() OCRProvider {
	binary := strings.TrimSpace(os.Getenv("HERMES_OCR_BIN"))
	if binary == "" {
		return nil
	}
	args := strings.Fields(os.Getenv("HERMES_OCR_ARGS"))
	timeout := configuredOCRTimeout()
	if strings.EqualFold(strings.TrimSpace(os.Getenv("HERMES_OCR_MODE")), "persistent") {
		idle := DefaultOCRIdle
		if raw := strings.TrimSpace(os.Getenv("HERMES_OCR_IDLE_MS")); raw != "" {
			if milliseconds, err := strconv.Atoi(raw); err == nil {
				idle = time.Duration(milliseconds) * time.Millisecond
			}
		}
		if idle < time.Second {
			idle = time.Second
		}
		if idle > 5*time.Minute {
			idle = 5 * time.Minute
		}
		return &persistentOCR{Binary: binary, Args: args, Timeout: timeout, Idle: idle, gate: make(chan struct{}, 1)}
	}
	return &commandOCR{Binary: binary, Args: args, Timeout: timeout}
}

func configuredOCRTimeout() time.Duration {
	timeout := DefaultOCRTimeout
	if raw := strings.TrimSpace(os.Getenv("HERMES_OCR_TIMEOUT_MS")); raw != "" {
		if milliseconds, err := strconv.Atoi(raw); err == nil {
			timeout = time.Duration(milliseconds) * time.Millisecond
		}
	}
	if timeout < 100*time.Millisecond {
		return 100 * time.Millisecond
	}
	if timeout > 10*time.Second {
		return 10 * time.Second
	}
	return timeout
}

func (p *commandOCR) Recognize(parent context.Context, request OCRRequest) (OCRResult, error) {
	if p == nil || strings.TrimSpace(p.Binary) == "" {
		return OCRResult{}, ErrOCRUnavailable
	}
	if len(request.Image) == 0 || len(request.Image) > MaxOCRPayload {
		return OCRResult{}, ErrOCRPayload
	}
	timeout := p.Timeout
	if timeout <= 0 || timeout > 10*time.Second {
		timeout = DefaultOCRTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, p.Binary, p.Args...)
	command.Stdin = bytes.NewReader(request.Image)
	var output limitedWriter
	output.Limit = MaxOCROutput
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		if parent.Err() != nil {
			return OCRResult{}, parent.Err()
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return OCRResult{}, fmt.Errorf("ocr timeout")
		}
		return OCRResult{}, fmt.Errorf("ocr worker failed")
	}
	var response commandOCRResponse
	if err := json.Unmarshal(output.Buffer.Bytes(), &response); err != nil {
		return OCRResult{}, fmt.Errorf("ocr response invalid")
	}
	return sanitizeOCRResult(OCRResult{
		Backend:    response.Backend,
		Text:       response.Text,
		Confidence: response.Confidence,
		Boxes:      response.Boxes,
	})
}

func (p *commandOCR) RecognizeRegions(ctx context.Context, requests []OCRRequest) (OCRResult, error) {
	return recognizeRegions(ctx, p.Recognize, requests)
}

func recognizeRegions(ctx context.Context, recognize func(context.Context, OCRRequest) (OCRResult, error), requests []OCRRequest) (OCRResult, error) {
	if len(requests) == 0 || len(requests) > MaxOCRRegions {
		return OCRResult{}, ErrOCRPayload
	}
	var merged OCRResult
	for _, request := range requests {
		result, err := recognize(ctx, request)
		if err != nil {
			return merged, err
		}
		merged = mergeOCRResults(merged, result)
	}
	return merged, nil
}

func mergeOCRResults(left, right OCRResult) OCRResult {
	if left.Backend == "" {
		left.Backend = right.Backend
	}
	if right.Text != "" {
		if left.Text != "" {
			left.Text += " "
		}
		left.Text += right.Text
	}
	if len(left.Boxes) < MaxOCRBoxes {
		remaining := MaxOCRBoxes - len(left.Boxes)
		if len(right.Boxes) > remaining {
			right.Boxes = right.Boxes[:remaining]
		}
		left.Boxes = append(left.Boxes, right.Boxes...)
	}
	if right.Confidence > left.Confidence {
		left.Confidence = right.Confidence
	}
	left, _ = sanitizeOCRResult(left)
	return left
}

func (p *persistentOCR) Recognize(ctx context.Context, request OCRRequest) (OCRResult, error) {
	if p == nil || strings.TrimSpace(p.Binary) == "" {
		return OCRResult{}, ErrOCRUnavailable
	}
	if len(request.Image) == 0 || len(request.Image) > MaxOCRPayload {
		return OCRResult{}, ErrOCRPayload
	}
	select {
	case p.gate <- struct{}{}:
		defer func() { <-p.gate }()
	case <-ctx.Done():
		return OCRResult{}, ctx.Err()
	}
	timeout := p.Timeout
	if timeout <= 0 || timeout > 10*time.Second {
		timeout = DefaultOCRTimeout
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	p.mu.Lock()
	if err := requestCtx.Err(); err != nil {
		p.mu.Unlock()
		return OCRResult{}, err
	}
	if err := p.startLocked(); err != nil {
		p.mu.Unlock()
		return OCRResult{}, err
	}
	stdin, stdout := p.stdin, p.stdout
	p.inFlight = true
	p.mu.Unlock()

	type response struct {
		data []byte
		err  error
	}
	done := make(chan response, 1)
	go func() {
		data, err := exchangeFrame(stdin, stdout, request.Image)
		done <- response{data: data, err: err}
	}()
	var result response
	select {
	case result = <-done:
	case <-requestCtx.Done():
		p.mu.Lock()
		p.inFlight = false
		p.stopLocked()
		p.mu.Unlock()
		return OCRResult{}, requestCtx.Err()
	}

	p.mu.Lock()
	p.inFlight = false
	if result.err != nil {
		p.stopLocked()
	} else {
		p.resetIdleLocked()
	}
	p.mu.Unlock()
	if result.err != nil {
		if ctx.Err() != nil {
			return OCRResult{}, ctx.Err()
		}
		return OCRResult{}, result.err
	}
	var responseBody commandOCRResponse
	if err := json.Unmarshal(result.data, &responseBody); err != nil {
		return OCRResult{}, fmt.Errorf("ocr response invalid")
	}
	return sanitizeOCRResult(OCRResult{Backend: responseBody.Backend, Text: responseBody.Text, Confidence: responseBody.Confidence, Boxes: responseBody.Boxes})
}

func (p *persistentOCR) RecognizeRegions(ctx context.Context, requests []OCRRequest) (OCRResult, error) {
	return recognizeRegions(ctx, p.Recognize, requests)
}

func (p *persistentOCR) startLocked() error {
	if p.cmd != nil {
		return nil
	}
	workerCtx, cancel := context.WithCancel(context.Background())
	command := exec.CommandContext(workerCtx, p.Binary, p.Args...)
	stdin, err := command.StdinPipe()
	if err != nil {
		cancel()
		return err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		cancel()
		return err
	}
	command.Stderr = io.Discard
	if err := command.Start(); err != nil {
		cancel()
		return err
	}
	p.cmd, p.cancel, p.stdin, p.stdout = command, cancel, stdin, stdout
	go func() { _ = command.Wait() }()
	return nil
}

func (p *persistentOCR) resetIdleLocked() {
	if p.idle != nil {
		p.idle.Stop()
	}
	p.idle = time.AfterFunc(p.Idle, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if !p.inFlight {
			p.stopLocked()
		}
	})
}

func (p *persistentOCR) stopLocked() {
	if p.idle != nil {
		p.idle.Stop()
		p.idle = nil
	}
	if p.cancel != nil {
		p.cancel()
	}
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
	if p.stdout != nil {
		_ = p.stdout.Close()
	}
	p.cmd, p.cancel, p.stdin, p.stdout = nil, nil, nil, nil
}

func exchangeFrame(stdin io.Writer, stdout io.Reader, payload []byte) ([]byte, error) {
	if len(payload) == 0 || len(payload) > MaxOCRPayload {
		return nil, ErrOCRPayload
	}
	header := []byte{byte(len(payload) >> 24), byte(len(payload) >> 16), byte(len(payload) >> 8), byte(len(payload))}
	if _, err := stdin.Write(append(header, payload...)); err != nil {
		return nil, fmt.Errorf("ocr worker write failed")
	}
	var responseHeader [4]byte
	if _, err := io.ReadFull(stdout, responseHeader[:]); err != nil {
		return nil, fmt.Errorf("ocr worker read failed")
	}
	length := int(responseHeader[0])<<24 | int(responseHeader[1])<<16 | int(responseHeader[2])<<8 | int(responseHeader[3])
	if length <= 0 || length > MaxOCROutput {
		return nil, ErrOCROutputLimit
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(stdout, data); err != nil {
		return nil, fmt.Errorf("ocr worker response truncated")
	}
	return data, nil
}

func sanitizeOCRResult(result OCRResult) (OCRResult, error) {
	result.Backend = truncate(result.Backend, 64)
	result.Text = truncate(strings.TrimSpace(result.Text), MaxOCRText)
	if result.Confidence < 0 {
		result.Confidence = 0
	}
	if result.Confidence > 1 {
		result.Confidence = 1
	}
	if len(result.Boxes) > MaxOCRBoxes {
		result.Boxes = result.Boxes[:MaxOCRBoxes]
	}
	for i := range result.Boxes {
		result.Boxes[i].Text = truncate(strings.TrimSpace(result.Boxes[i].Text), 128)
		if result.Boxes[i].Confidence < 0 {
			result.Boxes[i].Confidence = 0
		}
		if result.Boxes[i].Confidence > 1 {
			result.Boxes[i].Confidence = 1
		}
	}
	return result, nil
}

func truncate(value string, length int) string {
	runes := []rune(value)
	if len(runes) > length {
		return string(runes[:length])
	}
	return value
}

func prepareOCRPayloads(data []byte, signals []string) ([][]byte, error) {
	// Validate encoded size and decoded dimensions before allocating pixels.
	if len(data) == 0 || len(data) > MaxImageBytes {
		return nil, ErrOCRPayload
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil ||
		config.Width < 1 ||
		config.Height < 1 ||
		int64(config.Width) > int64(MaxImagePixels)/int64(config.Height) {
		return nil, ErrOCRPayload
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := decoded.Bounds()
	if bounds.Empty() {
		return nil, ErrOCRPayload
	}
	footer := false
	divider := false
	for _, signal := range signals {
		if signal == "footer_layout" {
			footer = true
		}
		if signal == "chapter_divider" {
			divider = true
		}
	}
	if footer {
		return encodeFooterOCRRegions(decoded, image.Rectangle{
			Min: image.Point{X: bounds.Min.X, Y: bounds.Min.Y + bounds.Dy()*2/3},
			Max: bounds.Max,
		})
	}
	if divider {
		return encodeOCRRegions(decoded, []image.Rectangle{{
			Min: bounds.Min,
			Max: bounds.Max,
		}})
	}
	return encodeOCRRegions(decoded, []image.Rectangle{
		{Min: bounds.Min, Max: image.Point{X: bounds.Min.X + bounds.Dx()*32/100, Y: bounds.Min.Y + bounds.Dy()*40/100}},
		{Min: image.Point{X: bounds.Min.X + bounds.Dx()*68/100, Y: bounds.Min.Y}, Max: image.Point{X: bounds.Max.X, Y: bounds.Min.Y + bounds.Dy()*40/100}},
	})
}

func encodeFooterOCRRegions(decoded image.Image, region image.Rectangle) ([][]byte, error) {
	regions, err := encodeOCRRegions(decoded, []image.Rectangle{region})
	if err != nil {
		return nil, err
	}
	masked := image.NewRGBA(image.Rect(0, 0, region.Dx(), region.Dy()))
	for y := 0; y < region.Dy(); y++ {
		for x := 0; x < region.Dx(); x++ {
			r, g, b, _ := decoded.At(region.Min.X+x, region.Min.Y+y).RGBA()
			r8, g8, b8 := uint8(r>>8), uint8(g>>8), uint8(b>>8)
			minimum := r8
			if g8 < minimum {
				minimum = g8
			}
			if b8 < minimum {
				minimum = b8
			}
			maximum := r8
			if g8 > maximum {
				maximum = g8
			}
			if b8 > maximum {
				maximum = b8
			}
			// Isolate light, low-chroma footer lettering while removing the
			// coloured strip. This mirrors the preserved footer experiment.
			if minimum >= 170 && maximum-minimum <= 80 {
				masked.SetRGBA(x, y, color.RGBA{A: 255})
			} else {
				masked.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	var output bytes.Buffer
	resized := imaging.Fit(masked, DefaultOCRDimension, DefaultOCRDimension, imaging.Lanczos)
	if err := imaging.Encode(&output, resized, imaging.JPEG, imaging.JPEGQuality(82)); err != nil {
		return nil, err
	}
	if output.Len() > MaxOCRPayload {
		return nil, ErrOCRPayload
	}
	regions = append(regions, output.Bytes())
	return regions, nil
}

func encodeOCRRegions(decoded image.Image, regions []image.Rectangle) ([][]byte, error) {
	if len(regions) == 0 || len(regions) > MaxOCRRegions {
		return nil, ErrOCRPayload
	}
	outputs := make([][]byte, 0, len(regions))
	for _, region := range regions {
		cropped := imaging.Crop(decoded, region)
		resized := imaging.Fit(cropped, DefaultOCRDimension, DefaultOCRDimension, imaging.Lanczos)
		var output bytes.Buffer
		if err := imaging.Encode(&output, resized, imaging.JPEG, imaging.JPEGQuality(82)); err != nil {
			return nil, err
		}
		if output.Len() > MaxOCRPayload {
			return nil, ErrOCRPayload
		}
		outputs = append(outputs, output.Bytes())
	}
	return outputs, nil
}

func readOCRPage(ctx context.Context, book interface {
	OpenPage(int) (io.ReadCloser, error)
}, page int) ([]byte, error) {
	stream, err := book.OpenPage(page - 1)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(stream, MaxImageBytes+1))
	closeErr := stream.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(data) > MaxImageBytes {
		return nil, ErrOCRPayload
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}
