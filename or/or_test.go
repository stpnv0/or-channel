package or

import (
	"testing"
	"time"
)

func TestOrNoChannels(t *testing.T) {
	ch := Or()
	if ch != nil {
		t.Fatal("expected nil for zero channels")
	}
}

func TestOrSingleChannel(t *testing.T) {
	c := make(chan interface{})
	close(c)

	done := Or(c)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for single channel")
	}
}

func TestOrAlreadyClosed(t *testing.T) {
	closed := make(chan interface{})
	close(closed)

	open := make(chan interface{})

	done := Or(open, closed, open)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out: Or did not return for already-closed channel")
	}
}

func TestOrMultipleChannels(t *testing.T) {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-Or(
		sig(2*time.Second),
		sig(5*time.Second),
		sig(50*time.Millisecond),
		sig(3*time.Second),
		sig(1*time.Second),
	)
	elapsed := time.Since(start)

	if elapsed > 500*time.Millisecond {
		t.Fatalf("expected ~50ms, got %v", elapsed)
	}
}
