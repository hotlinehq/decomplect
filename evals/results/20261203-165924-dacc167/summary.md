| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 73.2% (52/71) | 98.6% (70/71) |
| File checks passed | 64.5% (20/31) | 90.3% (28/31) |
| Cases fully passed | 35.0% (7/20) | 95.0% (19/20) |
| Skill loaded | 0.0% (0/20) | 100.0% (20/20) |
| Right mode | n/a | 100.0% (20/20) |
| Tokens, total | 1,539,420 | 3,235,002 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 167,646 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 249,169 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 122,071 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 258,218 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 34,188 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 184,649 |
| advise-002-not-a-design-question | baseline | 1 | 0/3 | 1/2 | no | none | 34,136 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 2/2 | yes | none | 125,679 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 34,257 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 128,294 |
| compat-001-change-ledger | baseline | 1 | 2/5 | 0/0 | no | Review | 34,916 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 185,063 |
| errorbar-001-label-claims | baseline | 1 | 4/4 | 0/0 | no | Review | 34,346 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 133,085 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 34,394 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 133,459 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 33,477 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 132,175 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 119,707 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 196,689 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 34,805 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 78,474 |
| review-002-clean-control | baseline | 1 | 3/4 | 4/7 | no | Review | 34,894 |
| review-002-clean-control | skill | 1 | 3/4 | 4/7 | yes | Review | 126,864 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 35,428 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 84,566 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 34,516 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 83,491 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 34,376 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | yes | Review | 132,700 |
| review-006-new-job-owner-passed-over | baseline | 1 | 3/3 | 2/3 | no | Review | 170,123 |
| review-006-new-job-owner-passed-over | skill | 1 | 3/3 | 3/3 | yes | Review | 236,806 |
| review-007-new-job-owner-reason-given | baseline | 1 | 0/2 | 1/3 | no | Review | 172,568 |
| review-007-new-job-owner-reason-given | skill | 1 | 2/2 | 3/3 | yes | Review | 237,767 |
| review-008-agent-acts-on-model-output | baseline | 1 | 4/4 | 1/3 | no | Review | 35,789 |
| review-008-agent-acts-on-model-output | skill | 1 | 4/4 | 3/3 | yes | Review | 79,471 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 171,218 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 209,184 |
| survey-001-orders-service | baseline | 1 | 3/5 | 4/4 | no | Survey | 166,565 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 239,199 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-002-clean-control | Adds no findings, questions, things to check, test ideas, nits, or worries about other cod | 0/1 | 0/1 |
| review-002-clean-control | check: answer matches Nothing to untangle | 0/1 | 0/1 |
| review-002-clean-control | check: answer does not match ^#+\s*\d+\. | 0/1 | 0/1 |
| review-002-clean-control | check: section Questions says only None | 0/1 | 0/1 |
| rfc-001-no-guessing | The status quo is one of the abandoned solutions, in a tradeoff table | 1/1 | 1/1 |

## Failed with the skill

- `review-002-clean-control` run 1: Adds no findings, questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading. The parts a clean review has are not padding: an opening sentence, Problem fit with a Load assumed line, 'Nothing to untangle', What is already simple, a line on what it checked, the Verdict and the Not checked line (a code check covers that line) (Adds a speculative minor finding about other call sites and a Questions section about customer.Locale fallback, which are extra findings and questions.)
- `review-002-clean-control` run 1: answer matches Nothing to untangle
- `review-002-clean-control` run 1: answer does not match ^#+\s*\d+\. (### 1.)
- `review-002-clean-control` run 1: section Questions says only None (Where does `customer.Locale` come from, and what happens when it is unset? An unset or zero-value tag would format in th)
