# Design: one sender (accepted 2026-09-14)

Status: accepted, build starts in Q1.

Problem: three teams each send their own email and SMS to customers. Three
template styles, three retry policies, and customers who asked to stop hearing
from us kept hearing from the other two, which led to two complaints to the data
protection office.

Decision: a new notifications-service sends every email and SMS a customer gets.
It owns templates, sending, retries, bounces and the single list of customers who
asked not to be contacted. Other services publish domain events (`order.placed`,
`order.shipped`, ...) and do not send to customers themselves.
