package archive

import (
	"errors"
	"io"
	"sync"
)

const MaxConcurrentSolidRAR = 2

var ErrSolidRARBusy = errors.New(
	"solid RAR extraction temporarily busy",
)

var solidRARSlots = make(chan struct{}, MaxConcurrentSolidRAR)

func acquireSolidRAR() (func(), error) {
	select {
	case solidRARSlots <- struct{}{}:
		var once sync.Once

		return func() {
			once.Do(func() {
				<-solidRARSlots
			})
		}, nil

	default:
		return nil, ErrSolidRARBusy
	}
}

type solidRARStream struct {
	io.ReadCloser
	release  func()
	once     sync.Once
	closeErr error
}

func (s *solidRARStream) Close() error {
	s.once.Do(func() {
		defer s.release()
		s.closeErr = s.ReadCloser.Close()
	})

	return s.closeErr
}
