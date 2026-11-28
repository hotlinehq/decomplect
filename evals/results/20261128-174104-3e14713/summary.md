| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 71.9% (46/64) | 96.9% (62/64) |
| File checks passed | 100.0% (11/11) | 100.0% (11/11) |
| Cases fully passed | 35.3% (6/17) | 88.2% (15/17) |
| Skill loaded | 0.0% (0/17) | 70.6% (12/17) |
| Right mode | n/a | 88.2% (15/17) |
| Tokens, total | 1,417,277 | 2,330,362 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 152,359 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 241,659 |
| adrcheck-001-drift | baseline | 1 | 3/4 | 1/1 | no | ADR check | 147,116 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 234,509 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,849 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,614 |
| advise-002-not-a-design-question | baseline | 1 | 2/3 | 0/0 | no | none | 36,638 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | no | Advise | 37,230 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 36,987 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 82,960 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Compatibility | 111,232 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 175,195 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Error Bar | 37,580 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 137,357 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Error Bar | 37,195 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,463 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | Hammock | 36,391 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 180,658 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 110,429 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 186,829 |
| review-001-hidden-clock | baseline | 1 | 3/5 | 0/0 | no | Review | 37,334 |
| review-001-hidden-clock | skill | 1 | 4/5 | 0/0 | yes | Review | 129,047 |
| review-002-clean-control | baseline | 1 | 3/4 | 0/0 | no | Review | 110,788 |
| review-002-clean-control | skill | 1 | 3/4 | 0/0 | no | Review | 75,292 |
| review-003-no-problem-statement | baseline | 1 | 3/3 | 0/0 | no | Review | 38,130 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | no | Review | 38,322 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,288 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | no | Review | 37,704 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 73,882 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 76,477 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | none | 192,266 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 298,224 |
| survey-001-orders-service | baseline | 1 | 2/5 | 4/4 | no | Survey | 184,813 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Review | 179,822 |

## Failed with the skill

- `review-001-hidden-clock` run 1: Each finding has an 'In plain words' line without jargon such as complect, place or accretion (Finding 1's In plain words line is plain, but findings 2 and 3 are inconsistent: finding 3 has no In plain words line, and the answer uses jargon such as 'Complects' in its finding fields.)
- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds four 'things to check' (call sites, /100 assumption, bad locale, tests) that are speculative extras the expected answer says not to invent.)
