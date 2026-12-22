package metadata

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"
	"io"
	"testing"

	"hermes/internal/omnibus"
)

type showcaseOCRFixture struct {
	data   []byte
	pages  int
	opened []int
	solid  bool
}

func (f *showcaseOCRFixture) PageCount() int {
	return f.pages
}

func (f *showcaseOCRFixture) PageName(index int) (string, error) {
	return "test-page.jpg", nil
}

func (f *showcaseOCRFixture) OpenPage(index int) (io.ReadCloser, error) {
	f.opened = append(f.opened, index)
	return io.NopCloser(bytes.NewReader(f.data)), nil
}

func (f *showcaseOCRFixture) Close() error {
	return nil
}

func (f *showcaseOCRFixture) IsSolid() bool {
	return f.solid
}

type showcaseOCRTestProvider struct {
	text    string
	calls   int
	request omnibus.OCRRequest
}

func (p *showcaseOCRTestProvider) Recognize(
	ctx context.Context,
	request omnibus.OCRRequest,
) (omnibus.OCRResult, error) {
	p.calls++
	p.request = request

	return omnibus.OCRResult{
		Backend: "test",
		Boxes: []omnibus.OCRBox{
			{
				Text:       p.text,
				Confidence: 0.95,
			},
		},
	}, nil
}

func showcaseTestJPEG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 1300, 2000))
	var buffer bytes.Buffer

	if err := jpeg.Encode(&buffer, img, nil); err != nil {
		t.Fatal(err)
	}

	return buffer.Bytes()
}

func TestDetectShowcaseOCRBack(t *testing.T) {
	fixture := &showcaseOCRFixture{
		data:  showcaseTestJPEG(t),
		pages: 847,
	}

	provider := &showcaseOCRTestProvider{
		text: "MARVEL CollectigABSOLUTECARNAGE#1-5 #1-3 #22 #20 #7 #3",
	}

	candidate, err := DetectShowcaseOCRBack(
		context.Background(), fixture, provider,
	)

	if err != nil {
		t.Fatal(err)
	}

	if candidate == nil {
		t.Fatal("expected back cover candidate")
	}

	if candidate.SourcePage != 847 ||
		candidate.Surface != "back" ||
		candidate.Evidence != "ocr_collection" ||
		!candidate.ReviewRequired {
		t.Fatalf("unexpected candidate: %+v", candidate)
	}

	if len(fixture.opened) != 1 || fixture.opened[0] != 846 {
		t.Fatalf("unexpected archive reads: %v", fixture.opened)
	}

	if provider.calls != 1 || provider.request.Page != 847 {
		t.Fatal("unexpected OCR request")
	}

	config, err := jpeg.DecodeConfig(
		bytes.NewReader(provider.request.Image),
	)

	if err != nil {
		t.Fatal(err)
	}

	if config.Width > 1100 || config.Height > 1100 {
		t.Fatalf("OCR image exceeds limits: %+v", config)
	}

	if len(provider.request.Image) > omnibus.MaxOCRPayload {
		t.Fatal("OCR payload exceeds limit")
	}
}

func TestShowcaseOCRSkipsUnavailableProvider(t *testing.T) {
	fixture := &showcaseOCRFixture{pages: 847}

	candidate, err := DetectShowcaseOCRBack(
		context.Background(), fixture, nil,
	)

	if err != nil || candidate != nil || len(fixture.opened) != 0 {
		t.Fatal("unavailable OCR should not open archive pages")
	}
}

func TestShowcaseOCRSkipsSolidArchive(t *testing.T) {
	fixture := &showcaseOCRFixture{
		pages: 847,
		solid: true,
	}

	provider := &showcaseOCRTestProvider{}

	candidate, err := DetectShowcaseOCRBack(
		context.Background(), fixture, provider,
	)

	if err != nil || candidate != nil ||
		len(fixture.opened) != 0 || provider.calls != 0 {
		t.Fatal("solid archive should be skipped")
	}
}

func TestShowcaseOCRRejectsInterior(t *testing.T) {
	fixture := &showcaseOCRFixture{
		data:  showcaseTestJPEG(t),
		pages: 847,
	}

	provider := &showcaseOCRTestProvider{
		text: "BRAKKA CUSTOMIZINGGEAR AAGH DONEWITH HESITATION",
	}

	candidate, err := DetectShowcaseOCRBack(
		context.Background(), fixture, provider,
	)

	if err != nil || candidate != nil {
		t.Fatal("interior page must not become a candidate")
	}
}

func TestShowcaseOCRRejectsInvalidImage(t *testing.T) {
	fixture := &showcaseOCRFixture{
		data:  []byte("not an image"),
		pages: 847,
	}

	provider := &showcaseOCRTestProvider{}

	candidate, err := DetectShowcaseOCRBack(
		context.Background(), fixture, provider,
	)

	if err != nil || candidate != nil || provider.calls != 0 {
		t.Fatal("invalid image should not reach OCR")
	}
}

func TestShowcaseOCRHonorsCancellation(t *testing.T) {
	fixture := &showcaseOCRFixture{pages: 847}
	provider := &showcaseOCRTestProvider{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	candidate, err := DetectShowcaseOCRBack(
		ctx, fixture, provider,
	)

	if err != context.Canceled || candidate != nil ||
		len(fixture.opened) != 0 || provider.calls != 0 {
		t.Fatal("cancelled request should not open archive pages")
	}
}
