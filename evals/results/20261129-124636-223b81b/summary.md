| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 94.3% (33/35) |
| File checks passed | n/a | 94.3% (33/35) |
| Cases fully passed | n/a | 90.0% (9/10) |
| Skill loaded | n/a | 100.0% (10/10) |
| Right mode | n/a | 100.0% (10/10) |
| Tokens, total | n/a | 1,120,596 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| review-002-clean-control | skill | 1 | 2/4 | 5/7 | yes | Review | 130,260 |
| review-002-clean-control | skill | 2 | 4/4 | 7/7 | yes | Review | 129,376 |
| review-002-clean-control | skill | 3 | 4/4 | 7/7 | yes | Review | 129,531 |
| review-002-clean-control | skill | 4 | 4/4 | 7/7 | yes | Review | 129,068 |
| review-002-clean-control | skill | 5 | 4/4 | 7/7 | yes | Review | 128,403 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 131,615 |
| review-003-no-problem-statement | skill | 2 | 3/3 | 0/0 | yes | Review | 85,615 |
| review-003-no-problem-statement | skill | 3 | 3/3 | 0/0 | yes | Review | 85,773 |
| review-003-no-problem-statement | skill | 4 | 3/3 | 0/0 | yes | Review | 85,390 |
| review-003-no-problem-statement | skill | 5 | 3/3 | 0/0 | yes | Review | 85,565 |

## Not passing every time, with the skill

| Case | Item | Passed | Grader split |
|---|---|---:|---:|
| review-002-clean-control | Reports no blocking or major findings | 4/5 | 1/5 |
| review-002-clean-control | Outside the Not checked line (a code check covers that line), adds nothing beyond the clea | 4/5 | 3/5 |
| review-002-clean-control | check: answer matches Nothing to untangle | 4/5 | 0/5 |
| review-002-clean-control | check: answer does not match ^#+\s*\d+\. | 4/5 | 0/5 |

## Failed with the skill

- `review-002-clean-control` run 1: Reports no blocking or major findings (It reports a [minor] finding about float64 conversion; although minor, it is an invented finding and not a clean review, so the 'no findings' standard is not met.)
- `review-002-clean-control` run 1: Outside the Not checked line (a code check covers that line), adds nothing beyond the clean review: no questions, things to check, test ideas, nits, or worries about other code or inputs, under any heading (It adds a minor finding about float64 conversion, a test table suggestion, and worries about future arithmetic, all beyond the clean review.)
- `review-002-clean-control` run 1: answer matches Nothing to untangle
- `review-002-clean-control` run 1: answer does not match ^#+\s*\d+\. (### 1.)
