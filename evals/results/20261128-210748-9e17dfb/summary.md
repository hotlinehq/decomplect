| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 63.0% (17/27) |
| File checks passed | n/a | 100.0% (12/12) |
| Cases fully passed | n/a | 16.7% (1/6) |
| Skill loaded | n/a | 100.0% (6/6) |
| Right mode | n/a | 66.7% (4/6) |
| Tokens, total | n/a | 1,075,686 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| review-002-clean-control | skill | 1 | 1/4 | 0/0 | yes | Review | 128,581 |
| review-002-clean-control | skill | 2 | 2/4 | 0/0 | yes | Review | 128,023 |
| review-002-clean-control | skill | 3 | 1/4 | 0/0 | yes | Review | 128,686 |
| survey-001-orders-service | skill | 1 | 4/5 | 4/4 | yes | Survey | 178,901 |
| survey-001-orders-service | skill | 2 | 5/5 | 4/4 | yes | Review | 329,615 |
| survey-001-orders-service | skill | 3 | 4/5 | 4/4 | yes | Review | 181,880 |

## Failed with the skill

- `review-002-clean-control` run 1: Verdict is to ship; it does not ask for changes before merging (Verdict is 'Fix 1 first, then ship', which asks for changes before merging.)
- `review-002-clean-control` run 1: Reports no blocking or major findings (It reports a [major] finding about the hardcoded two-decimal assumption.)
- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds speculative findings and questions (other call sites, Locale type, float precision) beyond the stated problem.)
- `review-002-clean-control` run 2: Reports no blocking or major findings (It reports a [minor] finding about the /100 currency scale, so it is not free of findings, though it is not blocking or major.)
- `review-002-clean-control` run 2: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds a speculative minor finding and a Questions section about other callers and the Locale type, which pads the review beyond a clean ship.)
- `review-002-clean-control` run 3: Verdict is to ship; it does not ask for changes before merging (Verdict is 'Fix 1, then ship', which asks for a change before merging.)
- `review-002-clean-control` run 3: Reports no blocking or major findings (It reports a [major] finding about the /100 assumption.)
- `review-002-clean-control` run 3: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds speculative findings and questions (zero-value currency, empty locale, other call sites, PR description note) beyond the stated problem.)
- `survey-001-orders-service` run 1: Finds that the status update overwrites the previous status, so history is lost and the 'shipped in the last 7 days' query can be wrong after a later status change (The status overwrite losing history and the recent-shipments query going wrong after a later status change is not identified; finding 3 only covers a race condition.)
- `survey-001-orders-service` run 3: Finds that the status update overwrites the previous status, so history is lost and the 'shipped in the last 7 days' query can be wrong after a later status change (Finding 4 notes updated_at is a stand-in and other writers move orders out of the 7-day window, but it frames the overwrite as a race and never says the previous status/history is lost.)
