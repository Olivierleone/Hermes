package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

const maxArtworkManifestBytes = 1 << 20

type analysisArtworkManifest struct {
	BookID         string                          `json:"bookId"`
	SourceSize     int64                           `json:"sourceSize"`
	SourceModified int64                           `json:"sourceModified"`
	References     []omnibus.MetronSeriesReference `json:"references"`
}

func artworkRecognitionEnabled() bool {
	return os.Getenv("HERMES_OMNIBUS_ARTWORK") == "1"
}

func loadAnalysisArtworkManifest(
	book database.BookRecord,
) ([]omnibus.MetronSeriesReference, string, error) {
	if !artworkRecognitionEnabled() {
		return nil, "disabled", nil
	}

	path := os.Getenv("HERMES_ARTWORK_MANIFEST")

	if path == "" {
		return nil, "unavailable", nil
	}

	file, err := os.Open(path)

	if err != nil {
		return nil, "unavailable", fmt.Errorf(
			"artwork manifest unavailable",
		)
	}

	defer file.Close()

	info, err := file.Stat()

	if err != nil || !info.Mode().IsRegular() {
		return nil, "invalid", fmt.Errorf(
			"invalid artwork manifest file",
		)
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxArtworkManifestBytes+1),
	)

	if err != nil || len(data) > maxArtworkManifestBytes {
		return nil, "invalid", fmt.Errorf(
			"artwork manifest exceeds limit",
		)
	}

	var manifest analysisArtworkManifest

	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, "invalid", fmt.Errorf(
			"invalid artwork manifest",
		)
	}

	if manifest.BookID != book.ID {
		return nil, "not_applicable", nil
	}

	if manifest.SourceSize != book.Size ||
		manifest.SourceModified != book.Modified {
		return nil, "stale", fmt.Errorf(
			"artwork manifest source mismatch",
		)
	}

	// External evidence must never introduce canonical IDs.
	for i := range manifest.References {
		manifest.References[i].CanonicalID = ""
	}

	fingerprint, err := omnibus.ArtworkReferenceFingerprint(
		manifest.References,
	)

	if err != nil {
		return nil, "invalid", err
	}

	digest := sha256.Sum256([]byte(
		omnibus.ArtworkRecognitionVersion + ":" +
			omnibus.NativeArtworkHashVersion + ":" +
			omnibus.ArtworkMatcherVersion + ":" +
			omnibus.ArtworkFusionVersion + ":" +
			fingerprint,
	))

	return manifest.References,
		hex.EncodeToString(digest[:]), nil
}

func (a *API) runtimeArtworkEnabled() bool {
	ctx, cancel := context.WithTimeout(
		context.Background(), time.Second,
	)
	defer cancel()

	settings, _, err := a.metronRuntime.snapshot(ctx, a.db)

	return err == nil && settings.ArtworkEnabled
}

func (a *API) analysisArtworkReferences(
	book database.BookRecord,
) ([]omnibus.MetronSeriesReference, string, error) {
	if !a.runtimeArtworkEnabled() {
		return nil, "disabled", nil
	}

	if artworkRecognitionEnabled() &&
		os.Getenv("HERMES_ARTWORK_MANIFEST") != "" {
		return loadAnalysisArtworkManifest(book)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), time.Second,
	)

	defer cancel()

	source, err := a.readArtworkCollection(ctx, book)

	if err != nil {
		return nil, "collection_unavailable", err
	}

	refs, err := a.cachedCollectionArtwork(
		ctx, book.ID, source,
	)

	if err != nil {
		return nil, "not_resolved:" + source.Fingerprint, err
	}

	fingerprint, err := omnibus.ArtworkReferenceFingerprint(refs)

	if err != nil {
		return nil, "invalid", err
	}

	digest := sha256.Sum256([]byte(
		source.Fingerprint + ":" +
			fingerprint + ":" +
			omnibus.ArtworkRecognitionVersion + ":" +
			omnibus.NativeArtworkHashVersion + ":" +
			omnibus.ArtworkMatcherVersion + ":" +
			omnibus.ArtworkFusionVersion,
	))

	return refs, hex.EncodeToString(digest[:]), nil
}
