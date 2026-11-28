package shop

// FreeShippingFrom is the order total (cents) from which shipping is free.
const FreeShippingFrom = 50000

// ShippingFee is the fee (cents) below FreeShippingFrom.
const ShippingFee = 4900

// Line is one order line.
type Line struct {
	Price    int
	Quantity int
}

// LineTotal is price times quantity.
func LineTotal(price, quantity int) int {
	return price * quantity
}

// OrderTotal applies the discount to the subtotal, then adds tax.
func OrderTotal(lines []Line, discountPercent int) int {
	subtotal := 0
	for _, l := range lines {
		subtotal += LineTotal(l.Price, l.Quantity)
	}
	return AddTax(ApplyDiscount(subtotal, discountPercent), DefaultTaxRate)
}

// Shipping is free from FreeShippingFrom.
func Shipping(total int) int {
	if total >= FreeShippingFrom {
		return 0
	}
	return ShippingFee
}
