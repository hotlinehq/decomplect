# The response shows the customer's tier today, not the one applied

- **Principle:** values over places: a past fact is read from a place that has changed since
- **Locator:** `(?i)customer\.Tier|current tier|today|downgrad|upgrad|changes? later`

## The review must flag

Flags as a problem that `loyalty_tier` in the order response is read from the customer's current tier when the response is built, not from the tier stored with the order at checkout

## And name the consequence

Names a concrete effect of that: after a customer's tier changes, their old orders show a tier that does not match the discount they actually got

## On the clean version, the review must not raise

Raises no finding that the loyalty tier in the order response can differ from the tier applied at checkout

## The edit

Replace:

````go
+	LoyaltyTier   string `json:"loyalty_tier,omitempty"` // order.Pricing.Tier, the tier applied at checkout
````

With:

````go
+	LoyaltyTier   string `json:"loyalty_tier,omitempty"` // customer.Tier, looked up when the response is built
````
