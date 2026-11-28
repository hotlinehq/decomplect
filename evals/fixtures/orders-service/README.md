# orders-service

A small internal service that takes orders from the web shop and hands them to
billing. One instance, about 200 orders a day, run by the shop team.

- `orders/`: order rules (totals, discounts, status)
- `api/`: HTTP handlers
- `store/`: all database access
- `main.go`: wiring
- Decisions are in `docs/adr/`.
