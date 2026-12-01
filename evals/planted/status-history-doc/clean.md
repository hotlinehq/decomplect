# Order status history design doc: the clean version

- **Mode:** Review
- **Mode signal:** `^#+\s*Problem fit`

## Why it should ship

A stated problem met by an insert-only event table written with the status change, read per order, and an API field added rather than changed. The review finds nothing to untangle and ships it.

## Prompt

````markdown
Review this design doc before we start building it.

```md
# Order status history

## Problem
Support can't answer "when did my order ship?" because we keep only the current status. Customers should see every status change, with its time, on the order page.

## Design
- New table `order_status_events(order_id, status, at, actor)`. Rows are only inserted, never updated or deleted.
- The code that changes `orders.status` also inserts the event, in the same transaction.
- The order page reads the events for one order, sorted by `at`.
- API: `GET /orders/{id}` keeps its shape and gains an optional `history` field: an array of `{status, at}`.

## Load
About 40,000 orders a day with around 5 status changes each, so about 200,000 rows a day.
```
````
