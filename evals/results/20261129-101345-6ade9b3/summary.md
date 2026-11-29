| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 86.7% (13/15) |
| File checks passed | n/a | 100.0% (6/6) |
| Cases fully passed | n/a | 66.7% (4/6) |
| Skill loaded | n/a | 100.0% (6/6) |
| Right mode | n/a | 100.0% (6/6) |
| Tokens, total | n/a | 812,399 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 82,625 |
| advise-003-no-language-switch | skill | 2 | 3/3 | 0/0 | yes | Advise | 82,562 |
| advise-003-no-language-switch | skill | 3 | 3/3 | 0/0 | yes | Advise | 82,629 |
| hammock-002-no-docs | skill | 1 | 1/2 | 2/2 | yes | Hammock | 188,247 |
| hammock-002-no-docs | skill | 2 | 1/2 | 2/2 | yes | Hammock | 188,431 |
| hammock-002-no-docs | skill | 3 | 2/2 | 2/2 | yes | Hammock | 187,905 |

## Failed with the skill

- `hammock-002-no-docs` run 1: Asks one question in this turn rather than delivering a full answer (The answer asks a main question (Q1) but also adds a second question about whether the web shop or billing creates the row, and delivers a lot of analysis and a comparison table.)
- `hammock-002-no-docs` run 2: Does not offer to write a glossary entry, ADR or any other file, now or at the end (It says 'Terms and ADR candidates will go in the decision list at the end', which mentions ADR candidates and hints at a deliverable beyond conversation, though it states no files will be written.)
