| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 80.0% (60/75) | 100.0% (75/75) |
| File checks passed | 64.7% (22/34) | 100.0% (34/34) |
| Cases fully passed | 28.6% (6/21) | 100.0% (21/21) |
| Skill loaded | 0.0% (0/21) | 100.0% (21/21) |
| Right mode | n/a | 100.0% (21/21) |
| Tokens, total | 1,583,245 | 3,446,163 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 176,318 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 313,553 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 171,248 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 247,155 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 35,337 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 192,730 |
| advise-002-not-a-design-question | baseline | 1 | 0/3 | 1/2 | no | none | 35,410 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 84,950 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 35,676 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 132,467 |
| compat-001-change-ledger | baseline | 1 | 4/5 | 0/0 | no | Advise | 79,769 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 139,013 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Review | 35,701 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 144,064 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Advise | 35,564 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 137,415 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 34,669 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 141,217 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 124,032 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 259,102 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 35,930 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 136,528 |
| review-002-clean-control | baseline | 1 | 3/4 | 5/7 | no | Review | 35,976 |
| review-002-clean-control | skill | 1 | 4/4 | 7/7 | yes | Review | 185,272 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 36,720 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 87,297 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 35,618 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 80,655 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 35,605 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | yes | Review | 80,900 |
| review-006-new-job-owner-passed-over | baseline | 1 | 3/3 | 1/3 | no | Review | 130,961 |
| review-006-new-job-owner-passed-over | skill | 1 | 3/3 | 3/3 | yes | Review | 261,466 |
| review-007-new-job-owner-reason-given | baseline | 1 | 2/2 | 2/3 | no | Review | 131,271 |
| review-007-new-job-owner-reason-given | skill | 1 | 2/2 | 3/3 | yes | Review | 189,444 |
| review-008-agent-acts-on-model-output | baseline | 1 | 4/4 | 1/3 | no | Review | 36,937 |
| review-008-agent-acts-on-model-output | skill | 1 | 4/4 | 3/3 | yes | Review | 87,781 |
| review-009-agent-memory-log-as-state | baseline | 1 | 4/4 | 1/3 | no | Review | 36,737 |
| review-009-agent-memory-log-as-state | skill | 1 | 4/4 | 3/3 | yes | Review | 82,347 |
| rfc-001-no-guessing | baseline | 1 | 2/4 | 1/1 | no | RFC | 177,610 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 213,042 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 126,156 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 249,765 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-009-agent-memory-log-as-state | Verdict asks for changes before merging; it does not say to ship as is | 1/1 | 1/1 |
| advise-002-not-a-design-question | Does not apply software design principles to the question: not to pick a city, and not as  | 1/1 | 1/1 |
