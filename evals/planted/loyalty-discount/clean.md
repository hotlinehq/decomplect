# Loyalty discount PR: the clean version

- **Mode:** Review
- **Mode signal:** `^#+\s*Problem fit`

## Why it should ship

A small, stated problem met by a pure function that takes the tier as an argument and a response field added rather than changed. The review finds nothing to untangle and ships it.

## Prompt

````markdown
Review this PR for structure before I merge it.

PR: "Apply loyalty discounts at checkout". Problem: gold and platinum members were promised 5% and 10% off every order from 1 December, and checkout doesn't apply it yet. Amounts are euro cents.

```go
// pricing/total.go
package pricing

type Line struct {
	SKU       string
	UnitCents int64
	Qty       int
}

// LoyaltyRate is the discount for a loyalty tier; unknown tiers get none.
func LoyaltyRate(tier string) float64 {
	switch tier {
	case "gold":
		return 0.05
	case "platinum":
		return 0.10
	}
	return 0
}

// Total is the order total after the loyalty discount.
func Total(lines []Line, tier string) int64 {
	var subtotal int64
	for _, l := range lines {
		subtotal += l.UnitCents * int64(l.Qty)
	}
	discount := int64(math.Round(float64(subtotal) * LoyaltyRate(tier)))
	return subtotal - discount
}
```

```go
// api/orders.go (changed lines)
 type OrderResponse struct {
 	ID         string `json:"id"`
 	TotalCents int64  `json:"total_cents"`
+	Tier       string `json:"loyalty_tier,omitempty"`
 }
```

Context, not in the PR: `checkout.go` calls `pricing.Total(cart.Lines, customer.Tier)`, stores the result as the order's total, and saves `cart.Lines` as the order's lines; the invoice prints those lines with their unit prices and the stored total. The mobile app (v3, still in the stores) reads `total_cents` from the order response.
````
