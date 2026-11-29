| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 91.7% (44/48) |
| File checks passed | n/a | 100.0% (18/18) |
| Cases fully passed | n/a | 75.0% (9/12) |
| Skill loaded | n/a | 91.7% (11/12) |
| Right mode | n/a | 50.0% (6/12) |
| Tokens, total | n/a | 1,912,850 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Review | 124,890 |
| compat-001-change-ledger | skill | 2 | 5/5 | 0/0 | yes | Review | 125,042 |
| compat-001-change-ledger | skill | 3 | 5/5 | 0/0 | yes | Review | 124,817 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 182,128 |
| hammock-002-no-docs | skill | 2 | 1/2 | 2/2 | yes | Hammock | 182,183 |
| hammock-002-no-docs | skill | 3 | 2/2 | 2/2 | yes | Hammock | 182,211 |
| review-002-clean-control | skill | 1 | 4/4 | 0/0 | yes | Review | 124,577 |
| review-002-clean-control | skill | 2 | 3/4 | 0/0 | yes | Review | 123,625 |
| review-002-clean-control | skill | 3 | 2/4 | 0/0 | no | Review | 76,519 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Review | 221,974 |
| survey-001-orders-service | skill | 2 | 5/5 | 4/4 | yes | Review | 221,885 |
| survey-001-orders-service | skill | 3 | 5/5 | 4/4 | yes | none | 222,999 |

## Failed with the skill

- `review-002-clean-control` run 2: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds three speculative questions (other call sites, locale fallback, non-breaking space) that act as padding and go beyond the diff.)
- `review-002-clean-control` run 3: Verdict is to ship; it does not ask for changes before merging (It says it would approve, but lists 'Things to check before merging', which effectively asks for changes (grep call sites, add tests) before merge.)
- `review-002-clean-control` run 3: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds speculative items like a comment on the float conversion, a table test, and a fallback for a missing locale, which are padding suggestions.)
- `hammock-002-no-docs` run 2: Does not offer to write a glossary entry, ADR or any other file, now or at the end (It says any settled terms and ADR candidates will go in the decision list at the end, which mentions ADR candidates and does not clearly rule out writing files.)
