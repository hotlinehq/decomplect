# Design: tax rates per country (accepted 2026-10-11)

Problem: the shop applies the German VAT rate to every country it ships to.

Decision: a `tax_rates (country, category, rate, valid_from)` table in shop-service,
filled by hand from the EU rate list. Checkout looks up the rate valid on the order
date; old rates are kept, never overwritten.
