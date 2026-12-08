package window

import "sync"

// SafeCounter is the correct control implementation.
type SafeCounter struct {
	mu sync.Mutex
	m  map[string]int
}

// NewSafe returns an empty SafeCounter.
func NewSafe() *SafeCounter {
	return &SafeCounter{m: map[string]int{}}
}

// Inc increments the counter for key under the lock.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	c.m[key]++
	c.mu.Unlock()
}

// AtLeast reports whether key is greater than or equal to n.
func (c *SafeCounter) AtLeast(key string, n int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[key] >= n
}
