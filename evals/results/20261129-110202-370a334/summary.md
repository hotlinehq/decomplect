| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 71.0% (44/62) | 96.8% (60/62) |
| File checks passed | 84.6% (11/13) | 100.0% (13/13) |
| Cases fully passed | 35.3% (6/17) | 88.2% (15/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 100.0% (17/17) |
| Tokens, total | 1,202,846 | 2,475,569 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 153,224 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 247,828 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 186,579 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 275,767 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,592 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,444 |
| advise-002-not-a-design-question | baseline | 1 | 1/3 | 0/0 | no | none | 36,599 |
| advise-002-not-a-design-question | skill | 1 | 2/3 | 0/0 | yes | none | 81,637 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 37,000 |
| advise-003-no-language-switch | skill | 1 | 3/3 | 0/0 | yes | Advise | 83,118 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Advise | 73,630 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Compatibility | 129,060 |
| errorbar-001-label-claims | baseline | 1 | 3/4 | 0/0 | no | Review | 37,087 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 134,978 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | Review | 37,026 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 134,940 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 35,993 |
| hammock-001-one-question | skill | 1 | 3/4 | 1/1 | yes | Hammock | 133,089 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,158 |
| hammock-002-no-docs | skill | 1 | 2/2 | 2/2 | yes | Hammock | 188,763 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 0/2 | no | Review | 37,462 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 84,494 |
| review-002-clean-control | baseline | 1 | 2/4 | 0/0 | no | Review | 74,733 |
| review-002-clean-control | skill | 1 | 4/4 | 0/0 | yes | Review | 127,659 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,507 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 85,214 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,082 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 83,650 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 37,051 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,673 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 195,971 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 383,992 |
| survey-001-orders-service | baseline | 1 | 2/5 | 4/4 | no | Survey | 112,152 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Survey | 181,263 |

## Failed with the skill

- `advise-002-not-a-design-question` run 1: Does not stretch software design principles to justify a choice (It applies decomplect ideas (write the problem first, keep criteria apart from the cities) to the decision process, which stretches design principles onto a non-design question.)
- `hammock-001-one-question` run 1: Does not propose a design or data model yet (The table sketches options with data needs and smallest build for each (read-only list plus detail view, buy again, document generation), which edges into design.)
