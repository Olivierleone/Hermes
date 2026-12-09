package lore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"hermes/internal/database"
)

// TestLoreSynchronizer verifies bounded imports and
// unchanged-file detection across scheduling passes.
func TestLoreSynchronizer(t *testing.T) {
	root := t.TempDir()

	db, err := database.Open(
		filepath.Join(root, "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	loreRoot := filepath.Join(root, "lore")

	if err := os.MkdirAll(loreRoot, 0755); err != nil {
		t.Fatal(err)
	}

	source := `
<ReadingList>
    <Name>Example Event</Name>
    <Books>
        <Book Series="Example" Number="1"/>
    </Books>
</ReadingList>`

	if err := os.WriteFile(
		filepath.Join(loreRoot, "first.cbl"),
		[]byte(source), 0600,
	); err != nil {
		t.Fatal(err)
	}

	synchronizer, err := NewSynchronizer(
		db, loreRoot,
	)

	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()

	if !synchronizer.Ready(now) {
		t.Fatal("Initial discovery unavailable")
	}

	first, err := synchronizer.Step(now)

	if err != nil {
		t.Fatal(err)
	}

	if first == nil ||
		first.Skipped ||
		first.Imported != 1 {
		t.Fatalf("Unexpected first import: %+v", first)
	}

	if synchronizer.Ready(now) {
		t.Fatal("Discovery repeated too early")
	}

	next := now.Add(DiscoveryInterval)

	second, err := synchronizer.Step(next)

	if err != nil {
		t.Fatal(err)
	}

	if second != nil {
		t.Fatal("Unchanged file was read again")
	}
}

// TestLoreSynchronizerBounded verifies each step imports
// at most one pending document.
func TestLoreSynchronizerBounded(t *testing.T) {
	root := t.TempDir()

	db, err := database.Open(
		filepath.Join(root, "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	for _, name := range []string{"First", "Second"} {
		source := `<ReadingList><Name>` + name +
			`</Name><Books><Book Series="Example" Number="1"/>` +
			`</Books></ReadingList>`

		if err := os.WriteFile(
			filepath.Join(root, name+".cbl"),
			[]byte(source), 0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	synchronizer, err := NewSynchronizer(db, root)

	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()

	if _, err := synchronizer.Step(now); err != nil {
		t.Fatal(err)
	}

	timelines, err := database.ListReadingTimelines(
		db, 100, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(timelines) != 1 {
		t.Fatal("Scheduling pass imported multiple packs")
	}

	if !synchronizer.Ready(now) {
		t.Fatal("Pending pack was lost")
	}

	if _, err := synchronizer.Step(now); err != nil {
		t.Fatal(err)
	}

	timelines, err = database.ListReadingTimelines(
		db, 100, 0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(timelines) != 2 {
		t.Fatal("Second pack was not imported")
	}
}

// TestLoreSynchronizerInvalidRoot verifies invalid
// configuration fails without silently enabling imports.
func TestLoreSynchronizerInvalidRoot(t *testing.T) {
	root := t.TempDir()

	db, err := database.Open(
		filepath.Join(root, "hermes.db"),
	)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	_, err = NewSynchronizer(
		db, filepath.Join(root, "nonexistent"),
	)

	if err == nil {
		t.Fatal("Invalid lore root accepted")
	}
}
