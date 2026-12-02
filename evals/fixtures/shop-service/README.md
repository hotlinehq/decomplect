# shop-service

The web shop's backend: catalogue, cart, checkout and subscriptions. About 3,000
orders a day and 40,000 active subscriptions. Go 1.24, PostgreSQL.

- `shop/`: placing and paying for orders.
- `docs/design/`: design docs, newest last.

Payments go through payments-service and stock through warehouse-service.
