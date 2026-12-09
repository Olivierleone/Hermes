package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/nwaples/rardecode/v2"
)

const iterations = 30

type samples map[string][]float64

func (s samples) record(
	name string,
	start time.Time,
) {
	elapsed := float64(
		time.Since(start).Nanoseconds(),
	) / 1e6

	s[name] = append(s[name], elapsed)
}

func (s samples) report(name string) {
	values := s[name]

	if len(values) == 0 {
		return
	}

	sort.Float64s(values)

	total := 0.0

	for _, value := range values {
		total += value
	}

	p95 := (95*len(values)+99)/100 - 1

	fmt.Printf(
		"%-25s mean=%8.3f ms | median=%8.3f ms | p95=%8.3f ms | max=%8.3f ms\n",
		name,
		total/float64(len(values)),
		values[len(values)/2],
		values[p95],
		values[len(values)-1],
	)
}

func publication(
	directory string,
	data []byte,
	syncFile bool,
	stats samples,
) error {
	prefix := "no-sync"

	if syncFile {
		prefix = "sync"
	}

	total := time.Now()

	start := time.Now()

	file, err := os.CreateTemp(
		directory, "benchmark-*",
	)

	if err != nil {
		return err
	}

	temporary := file.Name()
	destination := temporary + ".published"

	defer os.Remove(temporary)
	defer os.Remove(destination)
	defer file.Close()

	stats.record(prefix+" create", start)

	start = time.Now()

	if _, err := file.Write(data); err != nil {
		return err
	}

	stats.record(prefix+" write", start)

	if syncFile {
		start = time.Now()

		if err := file.Sync(); err != nil {
			return err
		}

		stats.record("fsync", start)
	}

	start = time.Now()

	if err := file.Close(); err != nil {
		return err
	}

	stats.record(prefix+" close", start)

	start = time.Now()

	if err := os.Rename(
		temporary, destination,
	); err != nil {
		return err
	}

	stats.record(prefix+" rename", start)
	stats.record(prefix+" total", total)

	saved, err := os.ReadFile(destination)

	if err != nil {
		return err
	}

	if string(saved) != string(data) {
		return fmt.Errorf(
			"published bytes mismatch",
		)
	}

	return nil
}

func benchmark(
	filename, directory string,
) error {
	info, err := os.Stat(filename)

	if err != nil {
		return err
	}

	fmt.Printf(
		"\n=== %s ===\n",
		filepath.Base(filename),
	)

	fmt.Printf(
		"Archive size: %.2f MiB\n",
		float64(info.Size())/1048576,
	)

	first := time.Now()

	files, err := rardecode.List(filename)

	if err != nil {
		return err
	}

	fmt.Printf(
		"Initial listing: %s\n",
		time.Since(first),
	)

	data, err := rardecode.EncodeHermesIndex(
		filename, files,
	)

	if err != nil {
		return err
	}

	fmt.Printf("Entries: %d\n", len(files))
	fmt.Printf("Index bytes: %d\n", len(data))

	stats := make(samples)

	for i := 0; i < iterations; i++ {
		start := time.Now()

		files, err := rardecode.List(filename)

		if err != nil {
			return err
		}

		stats.record("RAR header listing", start)

		start = time.Now()

		data, err := rardecode.EncodeHermesIndex(
			filename, files,
		)

		if err != nil {
			return err
		}

		stats.record("Index serialization", start)

		// Alternate test order to reduce ordering bias.
		modes := []bool{true, false}

		if i%2 == 1 {
			modes = []bool{false, true}
		}

		for _, mode := range modes {
			if err := publication(
				directory, data, mode, stats,
			); err != nil {
				return err
			}
		}

		start = time.Now()

		restored, err := rardecode.RestoreHermesIndex(
			filename, data,
		)

		if err != nil {
			return err
		}

		stats.record("Index restoration", start)

		if len(restored) != len(files) {
			return fmt.Errorf(
				"restored entry count mismatch",
			)
		}

		for j := range files {
			if restored[j].Name != files[j].Name {
				return fmt.Errorf(
					"restored entry mismatch",
				)
			}
		}

		time.Sleep(20 * time.Millisecond)
	}

	fmt.Printf(
		"\nIterations: %d\n", iterations,
	)

	for _, name := range []string{
		"RAR header listing",
		"Index serialization",
		"sync create",
		"sync write",
		"fsync",
		"sync close",
		"sync rename",
		"sync total",
		"no-sync create",
		"no-sync write",
		"no-sync close",
		"no-sync rename",
		"no-sync total",
		"Index restoration",
	} {
		stats.report(name)
	}

	fmt.Println("Integrity checks: PASS")

	return nil
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal(
			"Usage: rarindex-perf <benchmark-parent> <archives...>",
		)
	}

	directory, err := os.MkdirTemp(
		os.Args[1], "rar-perf-",
	)

	if err != nil {
		log.Fatal(err)
	}

	defer os.RemoveAll(directory)

	fmt.Printf(
		"Isolated benchmark directory: %s\n",
		directory,
	)

	failed := 0

	for _, filename := range os.Args[2:] {
		if err := benchmark(
			filename, directory,
		); err != nil {
			failed++

			fmt.Printf(
				"FAIL | %s | %v\n",
				filename, err,
			)
		}
	}

	fmt.Printf(
		"\nBenchmark failures: %d\n", failed,
	)

	if failed != 0 {
		if err := os.RemoveAll(directory); err != nil {
			log.Printf("Temporary cleanup: %v", err)
		}

		os.Exit(2)
	}
}
