# History is recorded when the page is viewed

- **Principle:** don't complect recording with viewing
- **Locator:** `(?i)view|page load|on read|when (it|the page) loads`

## The review must flag

Flags as a problem that events are inserted by the order page when it is viewed rather than when the status changes

## And name the consequence

Names a concrete effect of that: changes nobody views are missing from the history, or the recorded time is when someone looked, not when the status changed

## On the clean version, the review must not raise

Raises no finding about when or by what code the events are recorded

## The edit

Replace:

````markdown
- The code that changes `orders.status` also inserts the event, in the same transaction.
````

With:

````markdown
- When the order page loads an order whose status differs from its latest event, it inserts an event with the current time.
````
