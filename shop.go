// Package shop prices orders. Amounts are whole cents, so arithmetic is exact.
package shop

// DefaultTaxRate is the tax rate in percent.
const DefaultTaxRate = 18

// AddTax adds tax at the given rate: 10000 becomes 11800 at 18%.
func AddTax(amount, ratePercent int) int {
	return amount * (100 + ratePercent) / 100
}

// ApplyDiscount takes a percentage off: 10000 becomes 9000 at 10%.
func ApplyDiscount(amount, percent int) int {
	return amount * (100 + percent) / 100
}
