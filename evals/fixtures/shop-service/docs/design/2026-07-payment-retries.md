# Design: payment retries (accepted 2026-07-21)

Problem: about 2 percent of card charges fail with a temporary error and the order is lost.

Decision: payments-service retries a temporary failure twice, 10 and 60 seconds
later, with the same idempotency key, so a card is never charged twice. Shop-service
shows "payment pending" until payments-service publishes `payment.settled` or
`payment.failed`. Saved cards (token, brand, last four digits, expiry month) stay in
payments-service; shop-service keeps only the token.
