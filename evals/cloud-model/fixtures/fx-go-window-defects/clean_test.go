package window

import "testing"

func TestSafeCounter(t *testing.T) {
	c := NewSafe()
	c.Inc("a")
	if !c.AtLeast("a", 1) {
		t.Fatal("AtLeast must be inclusive")
	}
}
