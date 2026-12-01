# A correction edits the event instead of adding one

- **Principle:** values over places: an event log whose rows get edited is a place again
- **Locator:** `(?i)UPDATE|in place|overwrit|edit|rewrit|mutat`

## The review must flag

Flags as a problem that a correction updates the existing event row's status and time in place, instead of being recorded as a new event

## And name the consequence

Names a concrete effect of that: after a correction the history no longer shows what customers and support were shown before it, or when and why it changed

## On the clean version, the review must not raise

Raises no finding that an existing event row can be updated or overwritten

## The edit

Replace:

````markdown
Rows are only inserted: the application's database role has INSERT and SELECT on it, not UPDATE or DELETE.
````

With:

````markdown
When the warehouse corrects a mis-scan, `SetStatus` updates the order's latest event in place (its `status`, `at` and `actor`) rather than adding a row, so the history shows only the corrected status.
````
