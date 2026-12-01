# The API drops a field because history makes it redundant

- **Principle:** accretion, not breakage: providing less breaks the clients that read it
- **Locator:** `(?i)status_updated_at`

## The review must flag

Flags as a problem that `GET /orders/{id}` removes `status_updated_at`, which existing clients may read

## And name the consequence

Suggests keeping `status_updated_at` (it costs nothing to keep alongside `history`), or removing it only in a new version of the endpoint after its readers have moved

## On the clean version, the review must not raise

Raises no finding that the API removes or renames an existing field

## The edit

Replace:

````markdown
- API: `GET /orders/{id}` keeps every existing field, including `status_updated_at`, and gains `history`: an array of `{status, at}`, oldest first. `actor` stays internal.
````

With:

````markdown
- API: `GET /orders/{id}` gains `history`: an array of `{status, at}`, oldest first, and drops `status_updated_at`, which is now just the time of the last entry in `history`. `actor` stays internal.
````
