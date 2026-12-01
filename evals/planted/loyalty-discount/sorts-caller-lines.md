# Price sorts the caller's lines

- **Principle:** values over places: a function that reads its input should not change it
- **Locator:** `(?i)sort\.Slice|in place|reorder|mutat|side effect`

## The review must flag

Flags as a problem that Price sorts the caller's `lines` slice in place

## And name the consequence

Names a concrete effect of that: the caller's cart lines, and so the order's saved lines, change order as a side effect of computing a price

## On the clean version, the review must not raise

Raises no finding that Price changes, reorders or mutates its input lines

## The edit

Replace:

````go
	var subtotal int64
	for _, l := range lines {
````

With:

````go
	// Sort by SKU so the invoice lists lines in a stable order.
	sort.Slice(lines, func(i, j int) bool { return lines[i].SKU < lines[j].SKU })
	var subtotal int64
	for _, l := range lines {
````
