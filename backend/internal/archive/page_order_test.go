package archive

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

// createOrderFixture creates a synthetic ZIP archive.
// Page bytes need not be decoded for an ordering check.
func createOrderFixture(
	t *testing.T,
	names []string,
) string {
	t.Helper()

	filename := filepath.Join(
		t.TempDir(), "order.cbz",
	)

	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	writer := zip.NewWriter(file)

	for _, name := range names {
		entry, err := writer.Create(name)

		if err != nil {
			t.Fatal(err)
		}

		if _, err := entry.Write([]byte("fixture")); err != nil {
			t.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	return filename
}

func TestArchivePageOrderAgreement(t *testing.T) {
	filename := createOrderFixture(t, []string{
		"page1.jpg",
		"page2.jpg",
		"page10.jpg",
	})

	book, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	result, err := VerifyArchivePageOrder(
		context.Background(), filename, book,
	)

	if err != nil || !result.Matches ||
		result.PageCount != 3 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestArchivePageOrderMismatch(t *testing.T) {
	filename := createOrderFixture(t, []string{
		"page1.jpg",
		"page10.jpg",
		"page2.jpg",
	})

	book, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	result, err := VerifyArchivePageOrder(
		context.Background(), filename, book,
	)

	if err != nil || result.Matches ||
		result.Reason != "different_page_order" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestArchivePageOrderIgnoresMetadata(t *testing.T) {
	filename := createOrderFixture(t, []string{
		"ComicInfo.xml",
		"page1.jpg",
		".hidden.jpg",
		"__MACOSX/preview.jpg",
		"page2.jpg",
		"notes.txt",
		"page3.png",
	})

	book, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	result, err := VerifyArchivePageOrder(
		context.Background(), filename, book,
	)

	if err != nil || !result.Matches ||
		result.PageCount != 3 {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestArchivePageOrderDuplicateNames(t *testing.T) {
	filename := createOrderFixture(t, []string{
		"page1.jpg",
		"page1.jpg",
	})

	book, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	result, err := VerifyArchivePageOrder(
		context.Background(), filename, book,
	)

	if err != nil || result.Matches ||
		result.Reason != "duplicate_image_name" {
		t.Fatalf("unexpected result: %+v, %v", result, err)
	}
}

func TestArchivePageOrderCancelled(t *testing.T) {
	filename := createOrderFixture(t, []string{
		"page1.jpg",
	})

	book, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	defer book.Close()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	_, err = VerifyArchivePageOrder(
		ctx, filename, book,
	)

	if err == nil {
		t.Fatal("expected cancelled inspection")
	}
}

func TestArchivePageOrderCBRFiltering(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{`folder\page1.jpg`, true},
		{`folder\.hidden.jpg`, false},
		{`folder\__MACOSX\page1.jpg`, false},
		{`folder\ComicInfo.xml`, false},
		{`folder\page2.webp`, true},
	}

	for _, item := range cases {
		if eligibleOrderImage(item.name, "cbr") != item.want {
			t.Fatalf("incorrect CBR filtering: %s", item.name)
		}
	}
}
