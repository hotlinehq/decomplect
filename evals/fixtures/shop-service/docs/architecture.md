# Architecture

The shop is made of these parts. Planned parts are agreed and designed but not
built yet.

| Part | Status | What it owns |
|---|---|---|
| shop-service (this repo) | built | Catalogue, cart, checkout, the orders table. |
| payments-service | built | Charging cards and refunds, through the card provider. |
| notifications-service | planned, build starts in Q1 | Messages to customers: email and SMS, the templates, sending through the mail provider, retries, bounces, and the list of customers who opted out. Other services publish events such as `order.placed`. |
| warehouse-service | built | Stock levels, picking and shipping. |
