package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCharacterPortraitFallback(t *testing.T) {
	directory := t.TempDir()
	ctx := context.Background()

	var encoded bytes.Buffer

	if err := jpeg.Encode(
		&encoded,
		image.NewRGBA(image.Rect(0, 0, 32, 48)),
		nil,
	); err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(encoded.Bytes())
	digest := hex.EncodeToString(hash[:])

	valid := portraitCandidate{
		key:    digest + ".jpg",
		digest: digest,
	}

	if err := os.WriteFile(
		filepath.Join(directory, valid.key),
		encoded.Bytes(), 0600,
	); err != nil {
		t.Fatal(err)
	}

	missingDigest := strings.Repeat("a", 64)
	missing := portraitCandidate{
		key:    missingDigest + ".jpg",
		digest: missingDigest,
	}

	corruptDigest := strings.Repeat("b", 64)
	corrupt := portraitCandidate{
		key:    corruptDigest + ".jpg",
		digest: corruptDigest,
	}

	if err := os.WriteFile(
		filepath.Join(directory, corrupt.key),
		[]byte("corrupted portrait"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	unsafe := portraitCandidate{
		key:    "../" + valid.key,
		digest: valid.digest,
	}

	tests := []struct {
		name       string
		candidates []portraitCandidate
		expected   bool
	}{
		{
			"valid primary",
			[]portraitCandidate{valid},
			true,
		},
		{
			"missing primary",
			[]portraitCandidate{missing, valid},
			true,
		},
		{
			"corrupted primary",
			[]portraitCandidate{corrupt, valid},
			true,
		},
		{
			"unsafe path skipped",
			[]portraitCandidate{unsafe, valid},
			true,
		},
		{
			"all candidates unavailable",
			[]portraitCandidate{missing, corrupt, unsafe},
			false,
		},
		{
			"empty candidates",
			nil,
			false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := selectCharacterPortrait(
				ctx, directory, test.candidates,
			)

			if test.expected {
				if !bytes.Equal(data, encoded.Bytes()) {
					t.Fatal("valid portrait not returned")
				}
			} else if len(data) != 0 {
				t.Fatal("invalid portrait returned")
			}
		})
	}

	t.Run("cancelled request", func(t *testing.T) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		data := selectCharacterPortrait(
			cancelled, directory,
			[]portraitCandidate{valid},
		)

		if len(data) != 0 {
			t.Fatal("cancelled request returned portrait")
		}
	})

	t.Run("bounded candidate limit", func(t *testing.T) {
		candidates := make([]portraitCandidate, 8)

		for i := range candidates {
			candidates[i] = missing
		}

		candidates = append(candidates, valid)

		if data := selectCharacterPortrait(
			ctx, directory, candidates,
		); len(data) != 0 {
			t.Fatal("candidate limit exceeded")
		}

		candidates[7] = valid

		if data := selectCharacterPortrait(
			ctx, directory, candidates,
		); !bytes.Equal(data, encoded.Bytes()) {
			t.Fatal("eighth candidate incorrectly skipped")
		}
	})
}
