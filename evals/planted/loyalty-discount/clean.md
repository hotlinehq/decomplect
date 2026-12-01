# Loyalty discount PR: the clean version

- **Mode:** Review
- **Mode signal:** `^#+\s*Problem fit`

## Why it should ship

A stated problem met by a pure function that takes the tier as an argument, works in integer cents and basis points, and returns the whole breakdown. Checkout stores that breakdown with the order, so the invoice and the API read what was applied instead of working it out again. The response only gains fields, and `total_cents` keeps its meaning. Nothing is left to untangle, so the review ships it.

## Prompt

````markdown
Review this PR for structure before I merge it.

PR: "Apply loyalty discounts at checkout". Problem: gold and platinum members were promised 5% and 10% off every order from 1 December, the day this deploys, and checkout doesn't apply it yet. The invoice must show the discount as its own line. Amounts are euro cents.

```go
// pricing/price.go (new)
package pricing

// Tier is a loyalty tier as stored on the customer.
type Tier string

// rateBP is the discount per tier in basis points (1/100 of a percent).
// Tiers not listed get no discount.
var rateBP = map[Tier]int64{"gold": 500, "platinum": 1000}

type Line struct {
	SKU       string
	UnitCents int64
	Qty       int64
}

// Priced is an order's price and how it was reached.
type Priced struct {
	SubtotalCents int64
	Tier          Tier
	RateBP        int64
	DiscountCents int64
	TotalCents    int64
}

// Price applies the loyalty discount, rounding half a cent up.
func Price(lines []Line, tier Tier) Priced {
	var subtotal int64
	for _, l := range lines {
		subtotal += l.UnitCents * l.Qty
	}
	bp := rateBP[tier]
	discount := (subtotal*bp + 5000) / 10000
	return Priced{SubtotalCents: subtotal, Tier: tier, RateBP: bp,
		DiscountCents: discount, TotalCents: subtotal - discount}
}
```

`pricing/price_test.go` (new) is one table test: each tier, an unknown tier, an empty cart, and a 10-cent subtotal at 5% (half a cent rounds up to 1).

```go
// checkout/checkout.go (changed lines)
-	order.TotalCents = cartTotal(cart.Lines)
+	priced := pricing.Price(cart.Lines, pricing.Tier(customer.Tier))
+	order.Pricing = priced // stored with the order
+	order.TotalCents = priced.TotalCents
```

```go
// api/orders.go (changed lines)
 type OrderResponse struct {
 	ID            string `json:"id"`
 	TotalCents    int64  `json:"total_cents"`
+	DiscountCents int64  `json:"discount_cents"`
+	LoyaltyTier   string `json:"loyalty_tier,omitempty"` // order.Pricing.Tier, the tier applied at checkout
 }
```

The PR also adds a "Loyalty discount (gold, 5%)" line to the invoice template, read from `order.Pricing`.

Context, not in the PR: orders are stored as JSON documents, so the new `Pricing` field needs no migration, and older orders simply have none. `total_cents` has always been the amount the customer pays; the mobile app (v3, still in the stores) reads it.
````
