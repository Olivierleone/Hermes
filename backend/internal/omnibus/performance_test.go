package omnibus

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func benchmarkPage(t testing.TB) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 160, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, color.RGBA{R: uint8((x + y) % 180), G: 30, B: 70, A: 255})
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func BenchmarkNativeVisualScan100Pages(b *testing.B) {
	page := benchmarkPage(b)
	for i := 0; i < b.N; i++ {
		pages := make([][]byte, 100)
		for pageIndex := range pages {
			pages[pageIndex] = page
		}
		book := &fixtureBook{pages: pages}
		if _, err := Scan(context.Background(), book, ScanResult{}, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNativeSelect1000Pages(b *testing.B) {
	features := make([]Features, 1000)
	for i := range features {
		features[i] = Features{Page: i + 1, Score: 42 + float64(i%17)}
		for j := range features[i].LayoutFingerprint {
			features[i].LayoutFingerprint[j] = uint8((i + j) % 256)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Select(features)
	}
}

func BenchmarkNativeOCRCandidatePass20Pages(b *testing.B) {
	page := benchmarkPage(b)
	candidates := make([]Candidate, 20)
	for i := range candidates {
		candidates[i] = Candidate{Page: i + 1, Signals: []string{"footer_layout"}}
	}
	for i := 0; i < b.N; i++ {
		pages := make([][]byte, 20)
		for pageIndex := range pages {
			pages[pageIndex] = page
		}
		book := &fixtureBook{pages: pages}
		provider := &fixtureOCRProvider{}
		state, err := ScanOCR(context.Background(), book, nil, candidates, provider, nil, 0)
		if err != nil || state.Status != "complete" {
			b.Fatal(err, state.Status)
		}
	}
}
