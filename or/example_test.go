package or_test

import (
	"fmt"
	"time"

	"or-channel/or"
)

func ExampleOr() {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	start := time.Now()
	<-or.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(1*time.Second),
		sig(1*time.Hour),
	)

	d := time.Since(start)
	if d < 2*time.Second {
		fmt.Println("done in ~1s")
	}
	// Output: done in ~1s
}
