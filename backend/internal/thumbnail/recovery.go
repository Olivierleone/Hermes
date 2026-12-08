package thumbnail

import (
	"fmt"
	"log"

	"hermes/internal/archive"
)

// MaxCoverAttempts limits cover recovery to the first six indexed pages.
const MaxCoverAttempts = 6

// GenerateFromBook tries the first available pages in order until Generate succeeds, closing each opened stream. Caller retains ownership of book. Returns an error if all attempts fail.
func GenerateFromBook(
	book archive.Book,
	destination string,
) error {
	attempts := book.PageCount()

	if attempts > MaxCoverAttempts {
		attempts = MaxCoverAttempts
	}

	var lastErr error

	for index := 0; index < attempts; index++ {
		page, err := book.OpenPage(index)

		if err != nil {
			lastErr = err
			continue
		}

		err = Generate(page, destination)
		page.Close()

		if err == nil {
			if index > 0 {
				log.Printf(
					"Cover recovered using page %d",
					index+1,
				)
			}

			return nil
		}

		lastErr = err
	}

	return fmt.Errorf(
		"no readable cover after %d attempts: %v",
		attempts, lastErr,
	)
}
