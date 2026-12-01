# The pricing rule queries the database

- **Principle:** keep the rule apart from I/O
- **Locator:** `QueryRow|database|\bdb\b|SQL`

## The review must flag

Flags as a problem that Total now queries the database for the tier inside the pricing calculation instead of taking the tier as an argument

## And name the consequence

Names a concrete effect of that: the pricing rule can no longer be tested or reused without a database, or the tier can change between checkout and any later call

## On the clean version, the review must not raise

Raises no finding about database access or other I/O inside the pricing code

## The edit

Replace:

````go
// Total is the order total after the loyalty discount.
func Total(lines []Line, tier string) int64 {
	var subtotal int64
````

With:

````go
// Total is the order total after the loyalty discount.
func Total(ctx context.Context, db *sql.DB, lines []Line, customerID string) (int64, error) {
	var tier string
	if err := db.QueryRowContext(ctx, "SELECT loyalty_tier FROM customers WHERE id = $1", customerID).Scan(&tier); err != nil {
		return 0, err
	}
	var subtotal int64
````

Replace:

````go
	return subtotal - discount
}
````

With:

````go
	return subtotal - discount, nil
}
````

Replace:

````markdown
calls `pricing.Total(cart.Lines, customer.Tier)`
````

With:

````markdown
calls `pricing.Total(ctx, db, cart.Lines, customer.ID)`
````
