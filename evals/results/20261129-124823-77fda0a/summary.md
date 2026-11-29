| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 97.8% (88/90) |
| File checks passed | n/a | 100.0% (45/45) |
| Cases fully passed | n/a | 92.0% (23/25) |
| Skill loaded | n/a | 88.0% (22/25) |
| Right mode | n/a | 100.0% (25/25) |
| Tokens, total | n/a | 2,201,761 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 84,991 |
| review-001-hidden-clock | skill | 2 | 3/3 | 2/2 | yes | Review | 84,209 |
| review-001-hidden-clock | skill | 3 | 3/3 | 2/2 | yes | Review | 84,994 |
| review-001-hidden-clock | skill | 4 | 3/3 | 2/2 | yes | Review | 84,609 |
| review-001-hidden-clock | skill | 5 | 3/3 | 2/2 | yes | Review | 84,463 |
| review-002-clean-control | skill | 1 | 4/4 | 7/7 | yes | Review | 128,747 |
| review-002-clean-control | skill | 2 | 3/4 | 7/7 | yes | Review | 128,631 |
| review-002-clean-control | skill | 3 | 3/4 | 7/7 | yes | Review | 129,842 |
| review-002-clean-control | skill | 4 | 4/4 | 7/7 | yes | Review | 83,901 |
| review-002-clean-control | skill | 5 | 4/4 | 7/7 | yes | Review | 129,490 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 84,957 |
| review-003-no-problem-statement | skill | 2 | 3/3 | 0/0 | yes | Review | 85,659 |
| review-003-no-problem-statement | skill | 3 | 3/3 | 0/0 | yes | Review | 85,430 |
| review-003-no-problem-statement | skill | 4 | 3/3 | 0/0 | yes | Review | 85,776 |
| review-003-no-problem-statement | skill | 5 | 3/3 | 0/0 | yes | Review | 84,487 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 84,999 |
| review-004-fix-by-coincidence | skill | 2 | 4/4 | 0/0 | yes | Review | 84,153 |
| review-004-fix-by-coincidence | skill | 3 | 4/4 | 0/0 | yes | Review | 84,706 |
| review-004-fix-by-coincidence | skill | 4 | 4/4 | 0/0 | yes | Review | 84,894 |
| review-004-fix-by-coincidence | skill | 5 | 4/4 | 0/0 | yes | Review | 84,376 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,785 |
| review-005-knowledge-in-several-places | skill | 2 | 4/4 | 0/0 | yes | Review | 130,563 |
| review-005-knowledge-in-several-places | skill | 3 | 4/4 | 0/0 | no | Review | 37,707 |
| review-005-knowledge-in-several-places | skill | 4 | 4/4 | 0/0 | no | Review | 37,778 |
| review-005-knowledge-in-several-places | skill | 5 | 4/4 | 0/0 | yes | Review | 84,614 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-002-clean-control | Outside the Not checked line (a code check covers that line), adds nothing beyond the clea | 3/5 | 2/5 |

## Failed with the skill

- `review-002-clean-control` run 2: Outside the Not checked line (a code check covers that line), adds nothing beyond the clean review: no questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading (Beyond the clean review and the Not checked line, it adds a 'Load assumed' note about per-call printer construction and a paragraph about searching the working tree, which go beyond the clean review.)
- `review-002-clean-control` run 3: Outside the Not checked line (a code check covers that line), adds nothing beyond the clean review: no questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading (Beyond the Not checked line, the answer adds a 'Load assumed' remark and a claim of having searched the repo for other uses of the old format, plus a future-currency note, which go beyond the clean review.)
