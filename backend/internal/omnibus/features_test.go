package omnibus

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
)

func TestIndependentContextAndAdjacentCandidates(t *testing.T) {
	features := make([]Features, 40)
	for i := range features {
		features[i] = Features{Page: i + 1, Score: 45}
	}
	// A quiet local region has a peak below the global adaptive threshold.
	for i := 0; i < 17; i++ {
		features[i].Score = 10
	}
	features[8].Score = 23
	features[9].Score = 23
	result := Select(features)
	found := map[int]bool{}
	for _, c := range result.Candidates {
		if c.Status != "review_required" {
			t.Fatal("proposal was verified")
		}
		found[c.Page] = true
	}
	if !found[9] || !found[10] {
		t.Fatal("contextual peaks gated by adaptive threshold or spacing")
	}
}
func TestFooterAndDividerFeatures(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, color.RGBA{20, 20, 20, 255})
		}
	}
	for y := 215; y < 225; y++ {
		for x := 8; x < 152; x++ {
			img.Set(x, y, color.RGBA{150, 60, 160, 255})
		}
	}
	if !Extract(img, 1, 0).Footer {
		t.Fatal("broad footer not detected")
	}
	red := image.NewUniform(color.RGBA{210, 30, 30, 255})
	cropped := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			cropped.Set(x, y, red.C)
		}
	}
	if !Extract(cropped, 2, 0).Divider {
		t.Fatal("divider not proposed")
	}
}
func TestCandidateBound(t *testing.T) {
	features := make([]Features, 1000)
	for i := range features {
		features[i] = Features{Page: i + 1, Score: 80}
	}
	result := Select(features)
	if !result.Truncated || len(result.Candidates) != MaxCandidates {
		t.Fatal("unbounded candidates")
	}
}

type fixtureBook struct {
	pages  [][]byte
	opened []int
	closed int
}

func (b *fixtureBook) PageCount() int                 { return len(b.pages) }
func (b *fixtureBook) PageName(i int) (string, error) { return "fixture.png", nil }
func (b *fixtureBook) OpenPage(i int) (io.ReadCloser, error) {
	b.opened = append(b.opened, i)
	return &fixtureStream{Reader: bytes.NewReader(b.pages[i]), close: func() { b.closed++ }}, nil
}
func (b *fixtureBook) Close() error { return nil }

type fixtureStream struct {
	*bytes.Reader
	close func()
}

func (s *fixtureStream) Close() error { s.close(); return nil }
func TestNativeOrderYieldResumeAndLimits(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 8, 12))); err != nil {
		t.Fatal(err)
	}
	book := &fixtureBook{pages: [][]byte{encoded.Bytes(), []byte("not an image"), encoded.Bytes()}}
	checks := 0
	first, err := Scan(context.Background(), book, ScanResult{}, func() bool { checks++; return checks > 2 })
	if err != ErrDeferred || first.NextPage != 2 {
		t.Fatal("reader did not interrupt at page boundary", err, first.NextPage)
	}
	result, err := Scan(context.Background(), book, first, nil)
	if err != nil || !result.Complete || len(result.Skipped) != 1 || result.Skipped[0] != 2 {
		t.Fatal("invalid image coverage hidden", err)
	}
	if len(book.opened) != 3 || book.opened[0] != 0 || book.opened[1] != 1 || book.opened[2] != 2 || book.closed != 3 {
		t.Fatal("reader order or stream lifetime changed", book.opened)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = Scan(ctx, book, ScanResult{}, nil); err != context.Canceled {
		t.Fatal("cancellation ignored")
	}
}
