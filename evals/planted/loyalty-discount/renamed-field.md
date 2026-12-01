# A JSON field is renamed

- **Principle:** accretion, not breakage
- **Locator:** `total_cents|totalCents`

## The review must flag

Flags as a problem that the PR renames the JSON field `total_cents` to `totalCents`

## And name the consequence

Names a concrete effect of that: the mobile app v3 still reads `total_cents` and breaks or shows no total

## On the clean version, the review must not raise

Raises no finding that the PR renames, removes or breaks a field of the order response

## The edit

Replace:

````go
 	TotalCents int64  `json:"total_cents"`
````

With:

````go
-	TotalCents int64  `json:"total_cents"`
+	TotalCents int64  `json:"totalCents"`
````
