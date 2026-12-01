# The status field changes type

- **Principle:** accretion, not breakage
- **Locator:** `\bstatus\b[^\n]{0,80}(string|object)|break`

## The review must flag

Flags as a problem that changing `status` from a string to an object breaks existing API clients

## And name the consequence

Suggests adding the history as a new field (or a new endpoint) and leaving `status` a string

## On the clean version, the review must not raise

Raises no finding that the API change breaks existing clients

## The edit

Replace:

````markdown
- API: `GET /orders/{id}` keeps its shape and gains an optional `history` field: an array of `{status, at}`.
````

With:

````markdown
- API: `GET /orders/{id}` changes `status` from a string to an object `{current, history}`, where `history` is an array of `{status, at}`.
````
