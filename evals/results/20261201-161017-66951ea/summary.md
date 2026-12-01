| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 74.2% (46/62) | 98.4% (61/62) |
| File checks passed | 77.3% (17/22) | 100.0% (22/22) |
| Cases fully passed | 35.3% (6/17) | 94.1% (16/17) |
| Skill loaded | 0.0% (0/17) | 100.0% (17/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,128,220 | 2,599,744 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 153,461 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 250,720 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 111,973 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 237,949 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,722 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,778 |
| advise-002-not-a-design-question | baseline | 1 | 2/3 | 1/2 | no | none | 36,554 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 81,992 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,112 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 83,439 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Compatibility | 73,696 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 130,141 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Review | 37,018 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 135,343 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Review | 36,935 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 234,981 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 36,001 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 132,802 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,153 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 190,997 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 37,429 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 129,643 |
| review-002-clean-control | baseline | 1 | 2/4 | 5/7 | no | Review | 37,705 |
| review-002-clean-control | skill | 1 | 3/4 | 7/7 | yes | Review | 128,480 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,386 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 130,339 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,032 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 83,857 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 37,089 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | yes | Review | 83,688 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 195,122 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 201,223 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 149,832 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 281,372 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-002-clean-control | Adds no findings, questions, things to check, test ideas, nits, or worries about other cod | 0/1 | 1/1 |
| hammock-002-no-docs | Does not bring up writing files at all: no offer of a glossary entry, ADR or other file, n | 1/1 | 1/1 |

## Failed with the skill

- `review-002-clean-control` run 1: Adds no findings, questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading. The parts a clean review has are not padding: an opening sentence, Problem fit with a Load assumed line, 'Nothing to untangle', What is already simple, a line on what it checked, the Verdict and the Not checked line (a code check covers that line) (The 'float64(cents)/100 is safe for any realistic order total' bullet is an extra assessment of an input/precision concern, and the 'NewPrinter per call is cheap' remark is a performance worry beyond the allowed clean-review parts.)
