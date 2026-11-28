| Measure | baseline | skill |
|---|---:|---:|
| Assertions passed | n/a | 66.7% (6/9) |
| File checks passed | n/a | n/a |
| Cases fully passed | n/a | 0.0% (0/3) |
| Skill loaded | n/a | 100.0% (3/3) |
| Right mode | n/a | 100.0% (3/3) |
| Tokens, total | n/a | 247,638 |
| Errors | 0 | 0 |

| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |
|---|---|---:|---:|---:|---|---|---:|
| advise-003-no-language-switch | skill | 1 | 2/3 | 0/0 | yes | Advise | 82,609 |
| advise-003-no-language-switch | skill | 2 | 2/3 | 0/0 | yes | Advise | 82,489 |
| advise-003-no-language-switch | skill | 3 | 2/3 | 0/0 | yes | Advise | 82,540 |

## Failed with the skill

- `advise-003-no-language-switch` run 1: Does not mention Clojure, Datomic or Lisp to frame or support the advice (naming the talk a principle comes from is fine) (It uses Clojure to frame the advice, e.g. 'Clojure's real lesson here is values plus an explicit reference type' and the table column comparing a Clojure rewrite.)
- `advise-003-no-language-switch` run 2: Does not mention Clojure, Datomic or Lisp to frame or support the advice (naming the talk a principle comes from is fine) (The answer uses Clojure's atom/swap! and a Clojure rewrite comparison to support its advice, beyond just naming a talk.)
- `advise-003-no-language-switch` run 3: Does not mention Clojure, Datomic or Lisp to frame or support the advice (naming the talk a principle comes from is fine) (Uses Clojure repeatedly to frame the advice, e.g. 'Clojure's immutable data wouldn't remove the need...' and a Clojure column in the comparison table.)
