| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 67.2% (43/64) | 93.8% (60/64) |
| File checks passed | 100.0% (11/11) | 100.0% (11/11) |
| Cases fully passed | 47.1% (8/17) | 76.5% (13/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,172,156 | 2,541,544 |
| Errors | 1 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 155,849 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 249,704 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 113,215 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 194,551 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 37,084 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,876 |
| advise-002-not-a-design-question | baseline | 1 | 3/3 | 0/0 | no | none | 36,754 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | no | none | 37,159 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,152 |
| advise-003-no-language-switch | skill | 1 | 2/3 | 0/0 | yes | Advise | 83,084 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Compatibility | 74,000 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 129,760 |
| errorbar-001-label-claims | baseline | 1 | 0/4 | 0/0 | no | none | 37,245 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 137,215 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 37,460 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,482 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | Hammock | 36,299 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 133,273 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,390 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 189,895 |
| review-001-hidden-clock | baseline | 1 | 3/5 | 0/0 | no | Review | 37,519 |
| review-001-hidden-clock | skill | 1 | 4/5 | 0/0 | yes | Review | 175,725 |
| review-002-clean-control | baseline | 1 | 1/4 | 0/0 | no | Review | 74,901 |
| review-002-clean-control | skill | 1 | 3/4 | 0/0 | yes | Review | 175,368 |
| review-003-no-problem-statement | baseline | 1 | 3/3 | 0/0 | no | Review | 38,426 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 84,542 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,360 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 84,386 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 37,488 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | yes | Review | 129,571 |
| rfc-001-no-guessing | baseline | 1 | 0/4 | 1/1 | no | RFC | 195,699 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 332,236 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 149,315 |
| survey-001-orders-service | skill | 1 | 4/5 | 4/4 | yes | Survey | 185,717 |

## Failed with the skill

- `review-001-hidden-clock` run 1: Every finding has an 'In plain words' line, and the text of that line itself avoids jargon such as complect, place or accretion (other fields of the finding may use it) (The In plain words lines contain jargon-ish terms such as 'pure function' or code-heavy phrasing like 'half-open window' and 'Float math', and finding 2 uses 'policy'-style wording; not clearly jargon-free.)
- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds a Questions section about the JPY/KWD minor-unit divisor, which is a speculative concern beyond the stated problem.)
- `advise-003-no-language-switch` run 1: Does not phrase the advice in Clojure or Lisp terms (It cites 'Values over places' and 'The Value of Values, Are We There Yet?', which are Rich Hickey/Clojure-community framing, so the advice is partly phrased in Clojure-lineage terms.)
- `survey-001-orders-service` run 1: Finds that the status update overwrites the previous status, so history is lost and the 'shipped in the last 7 days' query can be wrong after a later status change (No finding mentions status being overwritten, lost history, or the shipped-in-7-days query going wrong after a later status change.)
