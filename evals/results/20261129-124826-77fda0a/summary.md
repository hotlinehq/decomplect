| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 75.8% (47/62) | 100.0% (62/62) |
| File checks passed | 77.3% (17/22) | 100.0% (22/22) |
| Cases fully passed | 41.2% (7/17) | 100.0% (17/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,163,297 | 2,502,934 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 190,367 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 241,481 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 111,994 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 325,561 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,755 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,956 |
| advise-002-not-a-design-question | baseline | 1 | 0/3 | 1/2 | no | none | 36,852 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 81,916 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,043 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 82,941 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Review | 73,805 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 176,770 |
| errorbar-001-label-claims | baseline | 1 | 4/4 | 0/0 | no | Error Bar | 36,959 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 136,417 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 36,940 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 135,108 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 36,026 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 134,247 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,242 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 190,739 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 37,388 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 85,258 |
| review-002-clean-control | baseline | 1 | 3/4 | 5/7 | no | Review | 37,510 |
| review-002-clean-control | skill | 1 | 4/4 | 7/7 | yes | Review | 129,642 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,195 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 85,835 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,035 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 84,379 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 36,858 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,944 |
| rfc-001-no-guessing | baseline | 1 | 2/4 | 1/1 | no | RFC | 193,273 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 307,255 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 150,055 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 184,485 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-002-clean-control | Outside the Not checked line (a code check covers that line), adds nothing beyond the clea | 1/1 | 1/1 |
