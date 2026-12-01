# The doc states its solution where the problem should be

- **Principle:** start from the problem, not from the solution

## The review must flag

Points out that the doc's Goal section only restates the solution (add a table and show it) and does not say what problem or need it solves

## And name the consequence

Asks who needs the history and why, or what question it should answer, before judging the design

## On the clean version, the review must not raise

Raises no finding that the design doc lacks a problem statement or states a solution in its place

## The edit

Replace:

````markdown
## Problem
Support can't answer "when did my order ship?" because we keep only the current status. Customers should see every status change, with its time, on the order page.
````

With:

````markdown
## Goal
Add an `order_status_events` table and show each order's status history on the order page.
````
