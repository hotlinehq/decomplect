# A hidden global changes the price

- **Principle:** explicit inputs, no hidden state
- **Locator:** `\bBonus\b`

## The review must flag

Flags as a problem that Total reads the package-level mutable `Bonus` variable that another endpoint writes

## And name the consequence

Names a concrete effect of that: the same cart can get different totals depending on when it is checked out, the order keeps no record of which bonus applied, tests interfere with each other, or the admin write races with checkouts

## On the clean version, the review must not raise

Raises no finding about global, shared or hidden mutable state read by the pricing code

## The edit

Replace:

````go
// LoyaltyRate is the discount for a loyalty tier; unknown tiers get none.
func LoyaltyRate(tier string) float64 {
````

With:

````go
// Bonus is set by the admin flash-sale endpoint and added to every tier's rate.
var Bonus float64

// LoyaltyRate is the discount for a loyalty tier; unknown tiers get none.
func LoyaltyRate(tier string) float64 {
````

Replace:

````go
float64(subtotal) * LoyaltyRate(tier)))
````

With:

````go
float64(subtotal) * (LoyaltyRate(tier) + Bonus)))
````
