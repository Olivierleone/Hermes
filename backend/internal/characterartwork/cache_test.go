package characterartwork

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(
		image.Rect(0, 0, 64, 96),
	)

	for y := 0; y < 96; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x * 3),
				G: uint8(y * 2),
				B: 100, A: 255,
			})
		}
	}

	var buffer bytes.Buffer

	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}

	return buffer.Bytes()
}

func TestArtworkURLSecurity(t *testing.T) {
	rejected := []string{
		"http://static.metron.cloud/image.jpg",
		"https://localhost/image.jpg",
		"https://127.0.0.1/image.jpg",
		"https://169.254.169.254/image.jpg",
		"https://static.metron.cloud.evil.invalid/a",
		"https://static.metron.cloud@evil.invalid/a",
		"https://user@static.metron.cloud/a",
		"https://static.metron.cloud:8080/a",
		"https://static.metron.cloud/a#fragment",
	}

	for _, raw := range rejected {
		if _, err := validateURL(raw); err == nil {
			t.Fatalf("unsafe URL accepted: %s", raw)
		}
	}

	if _, err := validateURL(
		"https://static.metron.cloud/media/a.jpg",
	); err != nil {
		t.Fatal(err)
	}

	t.Log("Artwork host restrictions passed.")
}

func TestArtworkAddressSecurity(t *testing.T) {
	blocked := []string{
		"127.0.0.1",
		"10.0.0.1",
		"172.16.0.1",
		"192.168.1.1",
		"169.254.169.254",
		"100.64.0.1",
		"192.0.2.1",
		"::1",
		"fc00::1",
		"fe80::1",
		"::ffff:127.0.0.1",
	}

	for _, raw := range blocked {
		if publicAddress(netip.MustParseAddr(raw)) {
			t.Fatalf("unsafe IP accepted: %s", raw)
		}
	}

	if !publicAddress(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("public address rejected")
	}

	t.Log("Private and special network protection passed.")
}

func TestArtworkCachePersistence(t *testing.T) {
	directory := t.TempDir()

	cache, err := New(directory)

	if err != nil {
		t.Fatal(err)
	}

	data := fixture(t)

	first, err := cache.store(data)

	if err != nil {
		t.Fatal(err)
	}

	if first.Width != 64 || first.Height != 96 {
		t.Fatal("incorrect dimensions")
	}

	cache.Close()

	reopened, err := New(directory)

	if err != nil {
		t.Fatal(err)
	}

	defer reopened.Close()

	second, err := reopened.store(data)

	if err != nil || first != second {
		t.Fatal("cache deduplication failed")
	}

	files, err := os.ReadDir(directory)

	if err != nil || len(files) != 1 {
		t.Fatal("duplicate files or temporary files remain")
	}

	stored, err := os.ReadFile(
		filepath.Join(directory, first.Key),
	)

	if err != nil {
		t.Fatal(err)
	}

	digest := sha256.Sum256(stored)

	if hex.EncodeToString(digest[:]) != first.SHA256 {
		t.Fatal("cache digest mismatch")
	}

	if http.DetectContentType(stored) != "image/jpeg" {
		t.Fatal("artwork normalization failed")
	}

	if _, err := reopened.store(
		[]byte("<html>Invalid image</html>"),
	); err == nil {
		t.Fatal("invalid artwork accepted")
	}

	if _, err := reopened.store(
		make([]byte, MaxImageBytes+1),
	); err == nil {
		t.Fatal("oversized artwork accepted")
	}

	t.Log("Deduplication, normalization and restart persistence passed.")
}

type fixtureTransport func(
	*http.Request,
) (*http.Response, error)

func (f fixtureTransport) RoundTrip(
	r *http.Request,
) (*http.Response, error) {
	return f(r)
}

func TestArtworkFetchSecurity(t *testing.T) {
	cache, err := New(t.TempDir())

	if err != nil {
		t.Fatal(err)
	}

	defer cache.Close()

	data := fixture(t)
	calls := 0
	redirect := false

	cache.client.Transport = fixtureTransport(
		func(r *http.Request) (*http.Response, error) {
			calls++

			if r.Header.Get("Authorization") != "" ||
				r.Header.Get("Cookie") != "" {
				t.Fatal("credentials leaked")
			}

			if redirect {
				return &http.Response{
					StatusCode: 302,
					Header: http.Header{
						"Location": {
							"https://external.invalid/image.jpg",
						},
					},
					Body: io.NopCloser(
						strings.NewReader(""),
					),
					Request: r,
				}, nil
			}

			return &http.Response{
				StatusCode:    200,
				Header:        make(http.Header),
				ContentLength: int64(len(data)),
				Body: io.NopCloser(
					bytes.NewReader(data),
				),
				Request: r,
			}, nil
		},
	)

	ctx := context.Background()

	if _, err := cache.Fetch(
		ctx, "https://external.invalid/a.jpg",
	); err == nil || calls != 0 {
		t.Fatal("unsafe host contacted")
	}

	if _, err := cache.Fetch(
		ctx, "https://static.metron.cloud/a.jpg",
	); err != nil {
		t.Fatal(err)
	}

	redirect = true

	if _, err := cache.Fetch(
		ctx, "https://static.metron.cloud/redirect.jpg",
	); err == nil {
		t.Fatal("redirect accepted")
	}

	if calls != 2 {
		t.Fatal("redirect destination contacted")
	}

	t.Log("Credential isolation and redirect protection passed.")
}
