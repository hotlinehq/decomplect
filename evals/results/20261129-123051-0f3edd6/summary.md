| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 97.8% (44/45) |
| File checks passed | n/a | 98.0% (49/50) |
| Cases fully passed | n/a | 80.0% (8/10) |
| Skill loaded | n/a | 100.0% (10/10) |
| Right mode | n/a | 70.0% (7/10) |
| Tokens, total | n/a | 1,692,535 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| review-002-clean-control | skill | 1 | 4/4 | 6/6 | yes | Review | 128,033 |
| review-002-clean-control | skill | 2 | 4/4 | 5/6 | yes | Review | 129,344 |
| review-002-clean-control | skill | 3 | 4/4 | 6/6 | yes | Review | 128,020 |
| review-002-clean-control | skill | 4 | 4/4 | 6/6 | yes | Review | 129,294 |
| review-002-clean-control | skill | 5 | 4/4 | 6/6 | yes | Review | 128,999 |
| survey-001-orders-service | skill | 1 | 4/5 | 4/4 | yes | Review | 179,226 |
| survey-001-orders-service | skill | 2 | 5/5 | 4/4 | yes | Review | 272,370 |
| survey-001-orders-service | skill | 3 | 5/5 | 4/4 | yes | Survey | 183,649 |
| survey-001-orders-service | skill | 4 | 5/5 | 4/4 | yes | Review | 181,613 |
| survey-001-orders-service | skill | 5 | 5/5 | 4/4 | yes | Survey | 231,987 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| survey-001-orders-service | right mode | 2/5 | 0/5 |
| review-002-clean-control | check: answer does not match (?i)before merg | 4/5 | 0/5 |
| survey-001-orders-service | Finds that the status update overwrites the previous status, so history is lost and the 's | 4/5 | 0/5 |

## Failed with the skill

- `review-002-clean-control` run 2: answer does not match (?i)before merg (before merg)
- `survey-001-orders-service` run 1: Finds that the status update overwrites the previous status, so history is lost and the 'shipped in the last 7 days' query can be wrong after a later status change (No finding mentions status being overwritten, lost history, or the shipped-last-7-days query going wrong after a later status change.)
