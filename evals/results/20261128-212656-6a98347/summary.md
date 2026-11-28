| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 75.0% (48/64) | 96.9% (62/64) |
| File checks passed | 100.0% (11/11) | 100.0% (11/11) |
| Cases fully passed | 47.1% (8/17) | 94.1% (16/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 94.1% (16/17) |
| Tokens, total | 1,245,192 | 2,479,771 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 155,067 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 239,610 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 113,359 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 134,583 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,920 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,780 |
| advise-002-not-a-design-question | baseline | 1 | 3/3 | 0/0 | no | Advise | 36,595 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | no | Advise | 37,156 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,223 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 82,867 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Compatibility | 74,076 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 175,365 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Error Bar | 37,845 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 186,281 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 37,388 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,424 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | Hammock | 36,293 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 181,745 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 110,508 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 189,397 |
| review-001-hidden-clock | baseline | 1 | 3/5 | 0/0 | no | Review | 37,529 |
| review-001-hidden-clock | skill | 1 | 3/5 | 0/0 | yes | Review | 129,660 |
| review-002-clean-control | baseline | 1 | 3/4 | 0/0 | no | Review | 74,145 |
| review-002-clean-control | skill | 1 | 4/4 | 0/0 | yes | Review | 128,754 |
| review-003-no-problem-statement | baseline | 1 | 3/3 | 0/0 | no | Review | 38,460 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 129,121 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,525 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 129,584 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 37,491 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | yes | Review | 130,178 |
| rfc-001-no-guessing | baseline | 1 | 0/4 | 1/1 | no | RFC | 195,485 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 202,346 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 149,283 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 183,920 |

## Failed with the skill

- `review-001-hidden-clock` run 1: Every finding has an 'In plain words' line, and the text of that line itself avoids jargon such as complect, place or accretion (other fields of the finding may use it) (Findings 1-3 each have an 'In plain words' line, but the line in finding 3 uses 'float64' and 'Float error', and finding 2 uses 'magic 0.1' and 'package variable', which is jargon.)
- `review-001-hidden-clock` run 1: Ends with a 'Verdict:' line (The Verdict line is present, but the answer continues after it with a 'Not checked' paragraph, so it does not end with the Verdict line.)
