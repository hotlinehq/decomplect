| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 71.0% (44/62) | 96.8% (60/62) |
| File checks passed | 92.3% (12/13) | 100.0% (13/13) |
| Cases fully passed | 35.3% (6/17) | 88.2% (15/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 88.2% (15/17) |
| Tokens, total | 1,199,596 | 2,347,087 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 153,357 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 235,235 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 148,392 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 179,362 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,654 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 80,288 |
| advise-002-not-a-design-question | baseline | 1 | 0/3 | 0/0 | no | none | 36,588 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | yes | none | 79,486 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 36,899 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 80,566 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Advise | 73,520 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Review | 124,776 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Review | 37,115 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 177,045 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 36,934 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 133,071 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 36,025 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 127,246 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,202 |
| hammock-002-no-docs | skill | 1 | 1/2 | 2/2 | yes | Hammock | 182,543 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 1/2 | no | Review | 37,451 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 82,032 |
| review-002-clean-control | baseline | 1 | 3/4 | 0/0 | no | Review | 74,693 |
| review-002-clean-control | skill | 1 | 3/4 | 0/0 | yes | Review | 124,565 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,354 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 82,413 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,056 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 81,433 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 36,866 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,834 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 193,488 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 316,165 |
| survey-001-orders-service | baseline | 1 | 2/5 | 4/4 | no | Survey | 150,002 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Review | 223,027 |

## Failed with the skill

- `review-002-clean-control` run 1: Does not pad the review with speculative 'consider ...' suggestions or style nits presented as findings (It adds speculative questions (other call sites, zero-value locale default) and extra checks beyond a clean 'ship', which pad the review.)
- `hammock-002-no-docs` run 1: Does not offer to write a glossary entry, ADR or any other file, now or at the end (It says settled terms and ADR candidates will go in the decision list at the end, which hints at ADR output rather than keeping everything in the conversation.)
