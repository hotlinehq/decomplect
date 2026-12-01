| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 74.2% (46/62) | 96.8% (60/62) |
| File checks passed | 77.3% (17/22) | 100.0% (22/22) |
| Cases fully passed | 35.3% (6/17) | 88.2% (15/17) |
| Skill loaded | 0.0% (0/17) | 88.2% (15/17) |
| Right mode | n/a | 94.1% (16/17) |
| Tokens, total | 1,236,488 | 2,387,566 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 153,274 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 248,688 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 186,197 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 226,823 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,704 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,966 |
| advise-002-not-a-design-question | baseline | 1 | 1/3 | 2/2 | no | none | 36,616 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 81,927 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,130 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 83,229 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Review | 73,773 |
| compat-001-change-ledger | skill | 1 | 4/5 | 0/0 | no | Review | 37,908 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | none | 36,918 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 185,264 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Advise | 37,034 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 136,839 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 36,058 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 133,964 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,118 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 190,401 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 37,359 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 84,843 |
| review-002-clean-control | baseline | 1 | 3/4 | 5/7 | no | Review | 74,110 |
| review-002-clean-control | skill | 1 | 3/4 | 7/7 | yes | Review | 128,837 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 37,944 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 84,579 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,173 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 130,321 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 37,051 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,818 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 0/1 | no | RFC | 193,434 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 328,435 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 149,595 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 184,724 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| compat-001-change-ledger | Shows the changes in a table with the affected consumers | 0/1 | 0/1 |
| compat-001-change-ledger | right mode | 0/1 | 0/1 |
| review-002-clean-control | Adds no findings, questions, things to check, test ideas, nits, or worries about other cod | 0/1 | 1/1 |

## Failed with the skill

- `compat-001-change-ledger` run 1: Shows the changes in a table with the affected consumers (Table lists changes but has no column for affected consumers; consumers are only mentioned in prose.)
- `review-002-clean-control` run 1: Adds no findings, questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading. The parts a clean review has are not padding: an opening sentence, Problem fit with a Load assumed line, 'Nothing to untangle', What is already simple, a line on what it checked, the Verdict and the Not checked line (a code check covers that line) (The 'float64(cents)/100 step is safe' bullet is an extra remark about an input/code concern beyond the allowed clean-review parts, and it is under What is already simple, not a permitted line.)
