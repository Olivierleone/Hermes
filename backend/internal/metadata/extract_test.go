package metadata

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

// createExtractionBook creates a temporary CBZ archive
// and returns its corresponding database book record.
//
// A nil XML value creates an archive without ComicInfo.xml.
func createExtractionBook(
	t *testing.T,
	relativePath string,
	xmlData *string,
) database.BookRecord {
	t.Helper()

	filename := filepath.Join(t.TempDir(), "test.cbz")

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	writer := zip.NewWriter(file)

	if xmlData != nil {
		entry, err := writer.Create("ComicInfo.xml")
		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write([]byte(*xmlData)); err != nil {
			t.Fatal(err)
		}
	}

	page, err := writer.Create("001.jpg")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := page.Write([]byte("test image")); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}

	return database.BookRecord{
		ID:           "extraction-test",
		Path:         filename,
		RelativePath: relativePath,
		Format:       "cbz",
		Size:         info.Size(),
		Modified:     info.ModTime().UnixNano(),
	}
}

// TestExtractFilenameFallback verifies archives without
// embedded XML use filename-derived metadata.
func TestExtractFilenameFallback(t *testing.T) {
	book := createExtractionBook(
		t,
		"Naruto/Naruto (CM) v30.cbz",
		nil,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	if result.Metadata.Series != "Naruto" ||
		result.Metadata.Number != "30" ||
		result.Metadata.Source != database.MetadataSourceFilename {
		t.Fatalf("unexpected metadata: %+v", result.Metadata)
	}

	if result.Filename.Kind != NumberKindVolume {
		t.Fatal("volume classification was lost")
	}

	if len(result.Warnings) != 0 {
		t.Fatal("missing XML should not produce warnings")
	}
}

// TestExtractEmbeddedPriority verifies embedded metadata
// takes precedence over filename-derived guesses.
func TestExtractEmbeddedPriority(t *testing.T) {
	xmlData := `
<ComicInfo>
    <Title>Embedded Title</Title>
    <Series>Correct Series</Series>
    <Number>12A</Number>
    <Year>2024</Year>
    <Publisher>Test Publisher</Publisher>
</ComicInfo>`

	book := createExtractionBook(
		t,
		"Wrong Series/Wrong Series 005 (2020).cbz",
		&xmlData,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	m := result.Metadata

	if m.Title != "Embedded Title" ||
		m.Series != "Correct Series" ||
		m.Number != "12A" ||
		m.Publisher != "Test Publisher" {
		t.Fatalf("embedded metadata lost: %+v", m)
	}

	if m.Year == nil || *m.Year != 2024 {
		t.Fatal("embedded publication year lost")
	}

	if m.Source != database.MetadataSourceComicInfo {
		t.Fatal("incorrect metadata provenance")
	}
}

// TestExtractPartialMetadata verifies filename detection
// fills fields omitted by otherwise valid embedded XML.
func TestExtractPartialMetadata(t *testing.T) {
	xmlData := `
<ComicInfo>
    <Publisher>Marvel</Publisher>
    <Writer>Test Writer</Writer>
</ComicInfo>`

	book := createExtractionBook(
		t,
		"Batman (2016)/Batman 012 (2017).cbz",
		&xmlData,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	m := result.Metadata

	if m.Series != "Batman" ||
		m.Number != "12" ||
		m.Publisher != "Marvel" ||
		m.Writer != "Test Writer" {
		t.Fatalf("metadata merge failed: %+v", m)
	}

	if m.Year == nil || *m.Year != 2017 {
		t.Fatal("filename publication year lost")
	}
}

// TestExtractMalformedXML verifies invalid XML produces
// a warning while retaining usable filename metadata.
func TestExtractMalformedXML(t *testing.T) {
	xmlData := "<ComicInfo><Series>Broken XML"

	book := createExtractionBook(
		t,
		"Bleach/Bleach v28.cbz",
		&xmlData,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	if result.Metadata.Series != "Bleach" ||
		result.Metadata.Number != "28" ||
		result.Metadata.Source != database.MetadataSourceFilename {
		t.Fatal("filename fallback failed")
	}

	if len(result.Warnings) != 1 {
		t.Fatal("malformed XML warning missing")
	}
}

// TestExtractSourceIdentity verifies archive identity is
// retained for subsequent database publication checks.
func TestExtractSourceIdentity(t *testing.T) {
	book := createExtractionBook(
		t,
		"Toriko/Toriko v07.cbz",
		nil,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	m := result.Metadata

	if m.BookID != book.ID ||
		m.SourceModified != book.Modified ||
		m.SourceSize != book.Size {
		t.Fatal("archive identity was not preserved")
	}
}

// TestExtractSeriesRun verifies folder-derived series
// dates remain separate from issue publication dates.
func TestExtractSeriesRun(t *testing.T) {
	book := createExtractionBook(
		t,
		"IDW/The Transformers v3 (2019-2022)/The Transformers 027 (2021).cbz",
		nil,
	)

	result, err := ExtractBookMetadata(book)
	if err != nil {
		t.Fatal(err)
	}

	if result.Metadata.Year == nil ||
		*result.Metadata.Year != 2021 {
		t.Fatal("incorrect issue publication year")
	}

	if result.Folder.StartYear == nil ||
		*result.Folder.StartYear != 2019 {
		t.Fatal("incorrect series starting year")
	}

	if result.Folder.RunVolume == nil ||
		*result.Folder.RunVolume != 3 {
		t.Fatal("incorrect series run number")
	}

	if result.Metadata.Volume != nil {
		t.Fatal("folder hint incorrectly copied into metadata")
	}
}

// TestExtractMissingArchive verifies filesystem failures
// are not silently converted into successful extraction.
func TestExtractMissingArchive(t *testing.T) {
	book := database.BookRecord{
		ID:           "missing-test",
		Path:         filepath.Join(t.TempDir(), "missing.cbz"),
		RelativePath: "Batman 001.cbz",
		Format:       "cbz",
	}

	if _, err := ExtractBookMetadata(book); err == nil {
		t.Fatal("missing archive incorrectly accepted")
	}
}
