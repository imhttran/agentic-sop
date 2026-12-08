package window

import "testing"

func TestSingleThreaded(t *testing.T) {
	c := New()
	c.Inc("a")
	c.Inc("a")
	if got := c.Get("a"); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
}
