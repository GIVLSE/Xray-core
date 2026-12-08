package splithttp

import (
	"bytes"
	"errors"
	"testing"
)

type testCloseBuffer struct {
	bytes.Buffer
	err    error
	closed bool
}

func (b *testCloseBuffer) Close() error {
	b.closed = true
	return b.err
}

func TestSplitConnCloseErrors(t *testing.T) {
	writerErr := errors.New("writer close")
	readerErr := errors.New("reader close")
	for _, tc := range []struct {
		name                       string
		writerErr, readerErr, want error
	}{
		{"success", nil, nil, nil},
		{"writer", writerErr, nil, writerErr},
		{"reader", nil, readerErr, readerErr},
		{"both", writerErr, readerErr, writerErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &testCloseBuffer{err: tc.writerErr}
			r := &testCloseBuffer{err: tc.readerErr}
			called := false
			c := &splitConn{writer: w, reader: r, onClose: func() { called = true }}
			if got := c.Close(); !errors.Is(got, tc.want) {
				t.Errorf("Close() = %v, want %v", got, tc.want)
			}
			if !w.closed || !r.closed || !called {
				t.Fatal("Close did not close both streams and invoke callback")
			}
		})
	}
}
