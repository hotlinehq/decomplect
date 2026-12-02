# shop-service

The web shop's backend: catalogue, cart and checkout. About 3,000 orders a day.
Go 1.24, PostgreSQL.

- `shop/`: placing and paying for orders.
- `docs/design/`: design docs.

Payments go through payments-service and stock through warehouse-service.
