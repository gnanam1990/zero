package acp

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Fork-only diagnostic: retain the existing test's generation-zero assertion,
// but hold the reader after its readiness notification until cancellation wins.
func TestReviewReadySignalDoesNotFenceCompletion(t *testing.T) {
	ready := make(chan struct{})
	releaseRead := make(chan struct{})
	interrupted := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseRead) }) }
	defer release()
	wantErr := errors.New("read failed")
	reader := testReadCloser{
		read: func(p []byte) (int, error) {
			defer func() {
				close(ready)
				<-releaseRead
			}()
			return copy(p, "x"), wantErr
		},
		close: func() error {
			close(interrupted)
			return nil
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newInterruptibleReader(ctx, reader, reader)
	done := make(chan interruptibleReadResult, 1)
	go func() {
		n, err := r.Read(make([]byte, 8))
		done <- interruptibleReadResult{n, err}
	}()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("reader did not signal readiness")
	}
	cancel()
	select {
	case <-interrupted:
	case <-time.After(5 * time.Second):
		t.Fatal("cancellation did not claim the unfinished read")
	}
	release()
	res := <-done
	if res.n != 1 || !errors.Is(res.err, wantErr) {
		t.Fatalf("read result = (%d, %v)", res.n, res.err)
	}
	if got := r.generation(); got != 0 {
		t.Fatalf("generation = %d, want 0: readiness fired before the inner wrapper recorded completion", got)
	}
}
