# Design: one sender (accepted 2026-09-14)

Status: accepted, build starts in Q1.

Problem: three teams each call the mail provider (Postmark) and the SMS provider
themselves. Three template styles, three retry policies, and customers who asked
to stop hearing from us kept hearing from the other two, which led to two
complaints to the data protection office.

Decision: a new notifications-service becomes the only caller of Postmark and the
SMS provider. It owns templates, sending, retries, bounces and the single list of
customers who asked not to be contacted. Other services publish domain events
(`order.placed`, `order.shipped`, ...) and hold no provider credentials.
