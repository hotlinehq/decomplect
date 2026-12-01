# Order status history design doc: the clean version

- **Mode:** Review
- **Mode signal:** `^#+\s*Problem fit`
- **Clean must ship:** no

## Why it should ship

A stated problem met by an insert-only event table written in the same transaction as every status change, through the only functions that change status, ordered by a database sequence, with a stated, agreed answer for existing orders. The API only gains a field. The review may still ask for decisions to settle before building (five calibration runs always did, each time different ones), so this base doesn't require a Ship verdict. It must not raise any planted flaw.

## Prompt

````markdown
Review this design doc before we start building it.

```md
# Order status history

## Problem
Support can't answer "when did my order ship?" because we keep only the current status. Customers should see every status change, with its time, on the order page.

## Design
- New table `order_status_events(seq bigserial primary key, order_id, status, at timestamptz not null, actor, source_event_id unique)`, indexed on `(order_id, seq)`. Rows are only inserted: the application's database role has INSERT and SELECT on it, not UPDATE or DELETE.
- Two functions in `orders` become the only code that writes `orders.status`, and a test fails the build if anything else writes it:
  - `Create(tx, order)` inserts the order as `placed` and its first event, in one transaction.
  - `SetStatus(tx, orderID, status, at, actor, sourceEventID)` locks the order row. The warehouse webhook also passes the warehouse's event id as `source_event_id`, so a redelivered event hits the unique key and records nothing. If the order already has that status it records nothing. Otherwise it sets `orders.status` and `orders.status_updated_at` to `status` and `at` and inserts the event, in one transaction.
  - The writers that switch to them are all four that exist today: checkout, the payment callback, the refund tool and the warehouse webhook.
- `at` is when the change happened: the warehouse webhook passes its scan time, and the other callers pass the database clock. The warehouse sends each order's events in order on one queue, so the page lists events in `seq` order.
- History starts with this release. Orders placed before it show "Status history starts with this release" above their list. Product agreed to this instead of a backfill.
- Every order status is already shown to customers (placed, paid, shipped, delivered, cancelled, refunded), so there is nothing to hide.
- API: `GET /orders/{id}` keeps every existing field, including `status_updated_at`, and gains `history`: an array of `{status, at}`, oldest first. `actor` stays internal.

## Load
About 40,000 orders a day with around 5 status changes each, so about 200,000 rows a day. A page reads about 5 rows for one order through the index.
```
````
