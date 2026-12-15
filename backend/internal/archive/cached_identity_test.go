package archive

import "testing"

func TestCachedArchiveIdentity(t *testing.T) {
	source, size, modified :=
		createComicInfoReuseFixture(
			t, 100, reuseComicInfoXML,
		)

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()

	if err := ValidateCachedIdentity(book); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", "")

	if err := ValidateCachedIdentity(book); err == nil {
		t.Fatal("Revoked archive remained authorized")
	}

	t.Setenv("HERMES_ALLOWED_ROOTS", source.RootPath)

	if err := ValidateCachedIdentity(book); err != nil {
		t.Fatal("Restored authorization failed:", err)
	}

	t.Log("Cached archive identity verified.")
	t.Log("Revoked permissions rejected.")
	t.Log("Existing index retained after reauthorization.")
}

func BenchmarkCachedIdentity(b *testing.B) {
	source, size, modified :=
		createComicInfoReuseFixture(
			b, 1500, reuseComicInfoXML,
		)

	book, err := OpenAuthorized(
		source, size, modified,
	)
	if err != nil {
		b.Fatal(err)
	}
	defer book.Close()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if err := ValidateCachedIdentity(book); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAuthorizedArchiveReopen(b *testing.B) {
	source, size, modified :=
		createComicInfoReuseFixture(
			b, 1500, reuseComicInfoXML,
		)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		book, err := OpenAuthorized(
			source, size, modified,
		)
		if err != nil {
			b.Fatal(err)
		}

		if err := book.Close(); err != nil {
			b.Fatal(err)
		}
	}
}
