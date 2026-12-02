# Design: stock sync with the warehouse (accepted 2026-08-30)

Problem: the shop sells items the warehouse no longer has, about 30 orders a week.

Decision: warehouse-service publishes `stock.changed`; shop-service keeps a
read-only copy of stock per product and hides items at zero. The warehouse stays
the owner of stock; the shop never writes it.
