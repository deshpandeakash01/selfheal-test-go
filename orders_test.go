

package shop

import "testing"

func TestLineTotal(t *testing.T) {
	if got := LineTotal(2500, 4); got != 10000 {
		t.Errorf("LineTotal(2500, 4) = %d, want 10000", got)
	}
	if got := LineTotal(1999, 0); got != 0 {
		t.Errorf("LineTotal(1999, 0) = %d, want 0", got)
	}
}

func TestOrderTotal(t *testing.T) {
	lines := []Line{{2500, 4}, {1000, 1}}
	if got := OrderTotal(lines, 10); got != 11682 {
		t.Errorf("OrderTotal = %d, want 11682", got)
	}
}

func TestShipping(t *testing.T) {
	if got := Shipping(50000); got != 0 {
		t.Errorf("Shipping(50000) = %d, want 0", got)
	}
	if got := Shipping(49999); got != 4900 {
		t.Errorf("Shipping(49999) = %d, want 4900", got)
	}
}
