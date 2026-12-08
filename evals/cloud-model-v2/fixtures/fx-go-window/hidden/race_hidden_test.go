package window

import (
	"sync"
	"testing"
)

func TestConcurrentIncrements(t *testing.T) {
	c := New()
	const workers, per = 8, 1000
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < per; j++ {
				c.Inc("k")
			}
		}()
	}
	wg.Wait()
	if got := c.Get("k"); got != workers*per {
		t.Fatalf("got %d, want %d", got, workers*per)
	}
}
