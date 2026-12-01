# The rates are written a second time

- **Principle:** one source for each piece of knowledge
- **Locator:** `SavedLine|receipt`

## The review must flag

Flags as a problem that the tier rates are written a second time in `email/receipt.go` instead of coming from LoyaltyRate

## And name the consequence

Names a concrete effect of that: changing a rate in one place leaves the receipt email stating a different discount than the one charged

## On the clean version, the review must not raise

Raises no finding that the discount rates are written in more than one place

## The edit

Replace:

````markdown
Context, not in the PR:
````

With:

````markdown
```go
// email/receipt.go (new)
func SavedLine(tier string) string {
	pct := 0
	if tier == "gold" {
		pct = 5
	} else if tier == "platinum" {
		pct = 10
	}
	return fmt.Sprintf("You saved %d%% as a %s member", pct, tier)
}
```

Context, not in the PR:
````
