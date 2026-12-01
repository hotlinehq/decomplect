| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 75.8% (47/62) | 98.4% (61/62) |
| File checks passed | 72.7% (16/22) | 100.0% (22/22) |
| Cases fully passed | 35.3% (6/17) | 94.1% (16/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,207,662 | 2,471,176 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 151,846 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 249,892 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 111,880 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 239,770 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,732 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,866 |
| advise-002-not-a-design-question | baseline | 1 | 2/3 | 1/2 | no | none | 36,516 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 81,920 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,115 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 83,327 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Review | 73,828 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 130,321 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Review | 37,115 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 135,657 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Review | 37,125 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,718 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 35,992 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 134,253 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,235 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 190,440 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 37,230 |
| review-001-hidden-clock | skill | 1 | 2/3 | 2/2 | yes | Review | 84,534 |
| review-002-clean-control | baseline | 1 | 3/4 | 4/7 | no | Review | 74,683 |
| review-002-clean-control | skill | 1 | 4/4 | 7/7 | yes | Review | 129,688 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,671 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 85,377 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,431 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 130,574 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 36,957 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,656 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 238,761 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 254,401 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 149,545 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 283,782 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-001-hidden-clock | Suggests passing the date or time in as an argument, with the PDF using the time the order | 0/1 | 1/1 |

## Failed with the skill

- `review-001-hidden-clock` run 1: Suggests passing the date or time in as an argument, with the PDF using the time the order was placed (It suggests passing placedAt as an argument, but for the PDF it proposes storing the total and not recomputing rather than using the order's placed-at time.)
