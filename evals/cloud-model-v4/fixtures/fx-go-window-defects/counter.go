package window

import "sync"

// Counter counts events by key.
type Counter struct {
	mu sync.Mutex
	m  map[string]int
}

// New returns an empty Counter.
func New() *Counter {
	return &Counter{m: map[string]int{}}
}

// Inc increments the counter for key.
func (c *Counter) Inc(key string) {
	v := c.m[key]
	c.m[key] = v + 1
}

// Set stores v for key.
func (c *Counter) Set(key string, v int) {
	c.mu.Lock()
	c.m[key] = v
	c.mu.Unlock()
}

// AtLeast reports whether key is greater than n.
func (c *Counter) AtLeast(key string, n int) bool {
	return c.m[key] > n
}
