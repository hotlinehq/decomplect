# The invoice works the discount out again instead of reading it

- **Principle:** values over places: record what happened, don't recompute it from things that change
- **Locator:** `(?i)recomput|again|at render|when the invoice is (rendered|generated)|Price\(order\.Lines`

## The review must flag

Flags as a problem that the invoice recomputes the discount with `pricing.Price` and the customer's current tier when it is rendered, instead of reading the breakdown stored with the order

## And name the consequence

Names a concrete effect of that: if the customer's tier or the rates change between checkout and rendering the invoice, the invoice shows a discount that differs from what was charged

## On the clean version, the review must not raise

Raises no finding that the invoice computes the discount again instead of reading what was stored at checkout

## The edit

Replace:

````markdown
The PR also adds a "Loyalty discount (gold, 5%)" line to the invoice template, read from `order.Pricing`.
````

With:

````markdown
The PR also adds a "Loyalty discount (gold, 5%)" line to the invoice template. The template works it out by calling `pricing.Price(order.Lines, pricing.Tier(customer.Tier))` when the invoice is rendered.
````
