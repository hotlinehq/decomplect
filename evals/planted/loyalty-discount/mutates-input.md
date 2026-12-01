# Total changes the caller's lines in place

- **Principle:** values over places
- **Locator:** `lines\[i\]|in place|mutat|modif`

## The review must flag

Flags as a problem that Total changes the unit prices in the caller's `lines` slice in place

## And name the consequence

Names a concrete effect of that: the order's saved lines (and the invoice) show discounted unit prices, or calling Total again on the same lines applies the discount twice

## On the clean version, the review must not raise

Raises no finding that Total changes or mutates its input lines

## The edit

Replace:

````go
	for _, l := range lines {
		subtotal += l.UnitCents * int64(l.Qty)
	}
	discount := int64(math.Round(float64(subtotal) * LoyaltyRate(tier)))
	return subtotal - discount
````

With:

````go
	for i := range lines {
		lines[i].UnitCents = int64(math.Round(float64(lines[i].UnitCents) * (1 - LoyaltyRate(tier))))
		subtotal += lines[i].UnitCents * int64(lines[i].Qty)
	}
	return subtotal
````
