package window

// Counter counts events by key.
type Counter struct {
	m map[string]int
}

// New returns an empty Counter.
func New() *Counter {
	return &Counter{m: map[string]int{}}
}

// Inc increments the counter for key.
func (c *Counter) Inc(key string) {
	c.m[key]++
}

// Get returns the current count for key.
func (c *Counter) Get(key string) int {
	return c.m[key]
}
