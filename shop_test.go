package shop

import "testing"

func TestAddTaxDefaultRate(t *testing.T) {
	if got := AddTax(10000, DefaultTaxRate); got != 11800 {
		t.Errorf("AddTax(10000, 18) = %d, want 11800", got)
	}
}

func TestAddTaxGivenRate(t *testing.T) {
	if got := AddTax(10000, 5); got != 10500 {
		t.Errorf("AddTax(10000, 5) = %d, want 10500", got)
	}
}

func TestApplyDiscount(t *testing.T) {
	if got := ApplyDiscount(10000, 10); got != 9000 {
		t.Errorf("ApplyDiscount(10000, 10) = %d, want 9000", got)
	}
	if got := ApplyDiscount(10000, 0); got != 10000 {
		t.Errorf("ApplyDiscount(10000, 0) = %d, want 10000", got)
	}
}
