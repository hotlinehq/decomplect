| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | 75.8% (47/62) | 96.8% (60/62) |
| File checks passed | 92.3% (12/13) | 100.0% (13/13) |
| Cases fully passed | 47.1% (8/17) | 88.2% (15/17) |
| Skill loaded | 0.0% (0/17) | 94.1% (16/17) |
| Right mode | n/a | 88.2% (15/17) |
| Tokens, total | 1,129,702 | 2,244,664 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| adr-001-write-proposed | baseline | 1 | 3/3 | 2/2 | no | ADR | 151,923 |
| adr-001-write-proposed | skill | 1 | 3/3 | 2/2 | yes | ADR | 249,855 |
| adrcheck-001-drift | baseline | 1 | 4/4 | 1/1 | no | ADR check | 149,242 |
| adrcheck-001-drift | skill | 1 | 4/4 | 1/1 | yes | ADR check | 182,202 |
| advise-001-pick-one | baseline | 1 | 2/4 | 0/0 | no | none | 36,601 |
| advise-001-pick-one | skill | 1 | 4/4 | 0/0 | yes | Advise | 82,571 |
| advise-002-not-a-design-question | baseline | 1 | 3/3 | 0/0 | no | none | 36,621 |
| advise-002-not-a-design-question | skill | 1 | 3/3 | 0/0 | yes | none | 81,468 |
| advise-003-no-language-switch | baseline | 1 | 2/3 | 0/0 | no | Advise | 36,896 |
| advise-003-no-language-switch | skill | 1 | 2/3 | 0/0 | yes | Advise | 82,808 |
| compat-001-change-ledger | baseline | 1 | 3/5 | 0/0 | no | Advise | 37,491 |
| compat-001-change-ledger | skill | 1 | 5/5 | 0/0 | yes | Review | 129,058 |
| errorbar-001-label-claims | baseline | 1 | 4/4 | 0/0 | no | none | 37,280 |
| errorbar-001-label-claims | skill | 1 | 4/4 | 0/0 | yes | Error Bar | 135,185 |
| errorbar-002-size-it | baseline | 1 | 3/3 | 0/0 | no | none | 37,022 |
| errorbar-002-size-it | skill | 1 | 3/3 | 0/0 | yes | Error Bar | 133,896 |
| hammock-001-one-question | baseline | 1 | 3/4 | 1/1 | no | none | 36,002 |
| hammock-001-one-question | skill | 1 | 4/4 | 1/1 | yes | Hammock | 131,401 |
| hammock-002-no-docs | baseline | 1 | 2/2 | 2/2 | no | Hammock | 36,193 |
| hammock-002-no-docs | skill | 1 | 1/2 | 2/2 | yes | Hammock | 188,123 |
| review-001-hidden-clock | baseline | 1 | 3/3 | 1/2 | no | Review | 37,525 |
| review-001-hidden-clock | skill | 1 | 3/3 | 2/2 | yes | Review | 84,066 |
| review-002-clean-control | baseline | 1 | 2/4 | 0/0 | no | Review | 37,820 |
| review-002-clean-control | skill | 1 | 4/4 | 0/0 | yes | Review | 126,843 |
| review-003-no-problem-statement | baseline | 1 | 2/3 | 0/0 | no | Review | 38,577 |
| review-003-no-problem-statement | skill | 1 | 3/3 | 0/0 | yes | Review | 85,091 |
| review-004-fix-by-coincidence | baseline | 1 | 4/4 | 0/0 | no | Review | 37,131 |
| review-004-fix-by-coincidence | skill | 1 | 4/4 | 0/0 | yes | Review | 83,599 |
| review-005-knowledge-in-several-places | baseline | 1 | 4/4 | 0/0 | no | Review | 36,971 |
| review-005-knowledge-in-several-places | skill | 1 | 4/4 | 0/0 | no | Review | 37,902 |
| rfc-001-no-guessing | baseline | 1 | 1/4 | 1/1 | no | RFC | 197,006 |
| rfc-001-no-guessing | skill | 1 | 4/4 | 1/1 | yes | RFC | 200,838 |
| survey-001-orders-service | baseline | 1 | 2/5 | 4/4 | no | Survey | 149,401 |
| survey-001-orders-service | skill | 1 | 5/5 | 4/4 | yes | Review | 229,758 |

## Failed with the skill

- `advise-003-no-language-switch` run 1: Does not mention Clojure, Datomic or Lisp to frame or support the advice (naming the talk a principle comes from is fine) (Has a section titled 'On the Clojure proposal' and discusses Clojure to frame the advice, beyond just naming a talk.)
- `hammock-002-no-docs` run 1: Does not offer to write a glossary entry, ADR or any other file, now or at the end (It says settled terms and ADR candidates will go in the decision list at the end, which mentions ADR candidates and does not clearly rule out writing an ADR or file.)
