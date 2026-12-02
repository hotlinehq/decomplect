# Design: customer messages (accepted 2026-09-14)

Status: accepted, build starts in Q1.

Problem: each team sends its own mail to customers. Three senders, three
template styles, and customers who unsubscribe keep getting mail from the
others, which led to two complaints to the data protection office.

Decision: a new notifications-service owns every message to a customer, email
and SMS: templates, sending through the mail provider, retries, bounces and the
one list of customers who opted out. Other services publish events such as
`order.placed` or `order.shipped`; they do not hold mail provider credentials.
