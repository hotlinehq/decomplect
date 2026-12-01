# The receipt email keeps its own copy of the rates

- **Principle:** one source for each piece of knowledge
- **Locator:** `(?i)receipt|SavedLine|savedPct|email`

## The review must flag

Flags as a problem that the receipt email writes the tier percentages a second time instead of reading the rate that was applied (`order.Pricing.RateBP`)

## And name the consequence

Names a concrete effect of that: when a rate changes in `rateBP`, the email tells customers a different percentage from the one they were charged

## On the clean version, the review must not raise

Raises no finding that the discount rates are written in more than one place

## The edit

Replace:

````markdown
The PR also adds a "Loyalty discount (gold, 5%)" line to the invoice template, read from `order.Pricing`.
````

With:

````markdown
The PR also adds a "Loyalty discount (gold, 5%)" line to the invoice template, read from `order.Pricing`, and a line to the receipt email:

```go
// email/receipt.go (changed lines)
+	savedPct := map[string]int{"gold": 5, "platinum": 10}[customer.Tier]
+	body += fmt.Sprintf("As a %s member you saved %d%% on this order.\n", customer.Tier, savedPct)
```
````
