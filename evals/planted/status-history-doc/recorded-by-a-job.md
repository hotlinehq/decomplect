# History is recorded by a job, not by the status change

- **Principle:** don't complect when something happened with when someone looked
- **Locator:** `(?i)job|every 5 minutes|poll|miss|interval`

## The review must flag

Flags as a problem that events are inserted by a job that runs every 5 minutes and compares statuses, instead of in the transaction that changes the status

## And name the consequence

Names a concrete effect of that: a status that lasts less than 5 minutes never appears in the history, and every recorded time is when the job ran rather than when the status changed

## On the clean version, the review must not raise

Raises no finding that events are recorded later than, or separately from, the transaction that changes the status (for example by a job or when a page is viewed)

## The edit

Replace:

````markdown
Otherwise it sets `orders.status` and `orders.status_updated_at` to `status` and `at` and inserts the event, in one transaction.
````

With:

````markdown
Otherwise it sets `orders.status` and `orders.status_updated_at` to `status` and `at`. A job runs every 5 minutes, compares each order's status with its latest event, and inserts an event, timed when the job runs, for any order where they differ.
````
