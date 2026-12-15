package rardecode

import (
	"errors"
	"io"
	"time"
)

const HermesSolidByteBudget int64 = 8 << 30
const HermesSolidTimeBudget = 30 * time.Second

var ErrHermesSolidBudget = errors.New(
	"rardecode: solid decompression budget exceeded",
)

var ErrHermesSolidTimeout = errors.New(
	"rardecode: solid decompression deadline exceeded",
)

func discardHermesSolid(
	reader io.Reader,
	remaining *int64,
	deadline time.Time,
) error {
	var buffer [64 * 1024]byte

	for {
		if !time.Now().Before(deadline) {
			return ErrHermesSolidTimeout
		}

		if *remaining < 0 {
			return ErrHermesSolidBudget
		}

		size := int64(len(buffer))

		if *remaining < size {
			size = *remaining + 1
		}

		n, err := reader.Read(buffer[:int(size)])

		*remaining -= int64(n)

		if *remaining < 0 {
			return ErrHermesSolidBudget
		}

		if !time.Now().Before(deadline) {
			return ErrHermesSolidTimeout
		}

		if err == io.EOF {
			return nil
		}

		if err != nil {
			return err
		}

		if n == 0 {
			return io.ErrNoProgress
		}
	}
}
