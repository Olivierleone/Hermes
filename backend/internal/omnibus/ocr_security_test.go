package omnibus

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"testing"
)

func TestOCRSecurityImageLimits(t *testing.T) {
	var encoded bytes.Buffer

	if err := png.Encode(
		&encoded,
		image.NewRGBA(image.Rect(0, 0, 128, 128)),
	); err != nil {
		t.Fatal(err)
	}

	valid := encoded.Bytes()

	if _, err := prepareOCRPayloads(valid, nil); err != nil {
		t.Fatalf("Valid image rejected: %v", err)
	}

	oversized := append([]byte(nil), valid...)

	binary.BigEndian.PutUint32(oversized[16:20], 50000)
	binary.BigEndian.PutUint32(oversized[20:24], 50000)

	binary.BigEndian.PutUint32(
		oversized[29:33],
		crc32.ChecksumIEEE(oversized[12:29]),
	)

	config, _, err := image.DecodeConfig(bytes.NewReader(oversized))

	if err != nil || config.Width != 50000 ||
		config.Height != 50000 {
		t.Fatalf("Invalid security fixture: %v", err)
	}

	if _, err := prepareOCRPayloads(oversized, nil); !errors.Is(err, ErrOCRPayload) {
		t.Fatalf("Oversized image not safely rejected: %v", err)
	}

	if _, err := prepareOCRPayloads(nil, nil); !errors.Is(err, ErrOCRPayload) {
		t.Fatal("Empty input accepted")
	}

	if _, err := prepareOCRPayloads([]byte("invalid"), nil); !errors.Is(err, ErrOCRPayload) {
		t.Fatal("Invalid image accepted")
	}

	if _, err := prepareOCRPayloads(
		make([]byte, MaxImageBytes+1), nil,
	); !errors.Is(err, ErrOCRPayload) {
		t.Fatal("Oversized encoded input accepted")
	}

	t.Log("Valid image processing preserved.")
	t.Log("Oversized image dimensions rejected.")
	t.Log("Invalid and oversized encoded inputs rejected.")
	t.Log("OCR IMAGE SECURITY PASSED")
}
