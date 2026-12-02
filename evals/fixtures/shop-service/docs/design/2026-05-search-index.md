# Design: product search index (accepted 2026-05-02)

Problem: catalogue search runs `LIKE` queries on PostgreSQL and takes up to 4 seconds at peak.

Decision: shop-service writes product changes to an outbox table; a small indexer
copies them into OpenSearch. Search reads only from OpenSearch. The catalogue
table stays the source of truth; the index can be rebuilt from it in 20 minutes.
