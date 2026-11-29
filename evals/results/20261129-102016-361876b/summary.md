| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 83.3% (10/12) |
| File checks passed | n/a | n/a |
| Cases fully passed | n/a | 33.3% (1/3) |
| Skill loaded | n/a | 100.0% (3/3) |
| Right mode | n/a | 100.0% (3/3) |
| Tokens, total | n/a | 429,175 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| review-002-clean-control | skill | 1 | 3/4 | 0/0 | yes | Review | 172,558 |
| review-002-clean-control | skill | 2 | 3/4 | 0/0 | yes | Review | 127,807 |
| review-002-clean-control | skill | 3 | 4/4 | 0/0 | yes | Review | 128,810 |

## Failed with the skill

- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds a 'Not checked' list (other Sprintf callers, empty or unset locale handling) that works as speculative concerns beyond a plain ship verdict.)
- `review-002-clean-control` run 2: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds a 'Not checked' grep-for-other-call-sites caveat before merging, which is a speculative extra item beyond the PR's scope.)
