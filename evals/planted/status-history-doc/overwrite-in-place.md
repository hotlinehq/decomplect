# The status is overwritten in place

- **Principle:** values over places
- **Locator:** `status_changed_at|overwrit|in place`

## The review must flag

Flags as a problem that the design overwrites the status and its time in place, so earlier status changes are lost

## And name the consequence

Names a concrete effect of that: the design does not meet its own problem, because support still can't see when an order shipped once it has been delivered

## On the clean version, the review must not raise

Raises no finding that the design overwrites status data in place or loses earlier status changes

## The edit

Replace:

````markdown
- New table `order_status_events(order_id, status, at, actor)`. Rows are only inserted, never updated or deleted.
- The code that changes `orders.status` also inserts the event, in the same transaction.
- The order page reads the events for one order, sorted by `at`.
````

With:

````markdown
- New column `orders.status_changed_at`. The code that changes `orders.status` overwrites it with the time of the change.
- The order page shows the status and `status_changed_at`.
````
