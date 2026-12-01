# `total_cents` keeps its name but changes meaning

- **Principle:** accretion, not breakage: reusing a name for something different breaks its readers
- **Locator:** `(?i)total_cents|amount_due`

## The review must flag

Flags as a problem that `total_cents` now carries the amount before the discount, while it has always been the amount the customer pays

## And name the consequence

Names a concrete effect of that: the mobile app v3 still reads `total_cents` and shows gold and platinum members a total higher than what they are charged

## On the clean version, the review must not raise

Raises no finding that a field of the order response changes its meaning, is renamed or is removed

## The edit

Replace:

````go
 	TotalCents    int64  `json:"total_cents"`
+	DiscountCents int64  `json:"discount_cents"`
````

With:

````go
-	TotalCents    int64  `json:"total_cents"`
+	TotalCents    int64  `json:"total_cents"` // order.Pricing.SubtotalCents, before the discount, to match the invoice lines
+	AmountDue     int64  `json:"amount_due_cents"`
+	DiscountCents int64  `json:"discount_cents"`
````
