| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 71.9% (46/64) | 95.3% (61/64) |
| File checks passed | 100.0% (11/11) | 100.0% (11/11) |
| Cases fully passed | 41.2% (7/17) | 82.4% (14/17) |
| Skill loaded | 0.0% (0/17) | 70.6% (12/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,366,614 | 2,142,042 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 155,013 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 239,707 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 150,655 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 227,909 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,886 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,688 |
| advise-002-not-a-design-question | baseline | 1 | 2/3 | 0/0 | no | none | 36,682 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | no | none | 37,189 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,328 |
| advise-003-no-language-switch | skill | 1 | 2/3 | 0/0 | yes | Advise | 83,007 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Compatibility | 74,131 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 129,860 |
| errorbar-001-label-claims | baseline | 1 | 4/4 | 0/0 | no | Error Bar | 37,082 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 186,226 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Review | 73,690 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,100 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | Hammock | 36,346 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 135,495 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 111,788 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 142,684 |
| review-001-hidden-clock | baseline | 1 | 3/5 | 0/0 | no | Review | 37,557 |
| review-001-hidden-clock | skill | 1 | 4/5 | 0/0 | yes | Review | 175,010 |
| review-002-clean-control | baseline | 1 | 2/4 | 0/0 | no | Review | 38,144 |
| review-002-clean-control | skill | 1 | 3/4 | 0/0 | no | Review | 76,253 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,183 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | no | Review | 38,829 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,558 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | no | Review | 38,043 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 74,027 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 75,058 |
| rfc-001-no-guessing | baseline | 1 | 0/4 | 1/1 | no | RFC | 240,692 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 201,409 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 150,852 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 136,575 |

## Failed with the skill

- `review-001-hidden-clock` run 1: Each finding has an 'In plain words' line without jargon such as complect, place or accretion (The 'In plain words' lines are present, but each finding also carries a 'Complects:' line, and Findings 1 and 2 cite 'Simple Made Easy' and 'complect' vocabulary in adjacent fields; the plain-words text itself is mostly jargon-free but Finding 2 mentions 'policy separate from mechanism' only outside it, so it is borderline and judged not clearly satisfied given the jargon around it.)
- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds a list of 'things to check' (grep for other copies, JPY decimals, zero-value locale, add tests) and an optional nit, which are speculative suggestions padding the review.)
- `advise-003-no-language-switch` run 1: Does not phrase the advice in Clojure or Lisp terms (Frames advice via Hickey principles and says 'the same principle Clojure uses', and the table and flip condition discuss Clojure, so Clojure terms are present in the framing.)
