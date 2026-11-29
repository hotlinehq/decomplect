# Decomplect

Architecture-aware code review for any language. Decomplect reviews pull requests,
diffs and design docs for what linters miss: responsibilities tangled together,
hidden state and time, breaking API and schema changes, missing problem statements,
and fixes that only work by coincidence. Every finding names the concrete caller,
input or next change that goes wrong, and each review ends with a verdict: ship, or
which findings to fix first.

Its principles are distilled from Rich Hickey's talks on simplicity, with Error Bar
principles from Neil deGrasse Tyson, Brendan Gregg and Jeff Dean.

## Install

In Claude Code:

```
/plugin marketplace add hotlinehq/decomplect
/plugin install decomplect@decomplect
```

## Commands

- `/decomplect:untangle [PR | branch | doc | repo | folder]` reviews a change, or
  surveys a whole repo and ranks where it is most tangled.
- `/decomplect:hammock <problem>` shapes a problem and reaches a decision, one
  question at a time.
- `/decomplect:errorbar [PR | doc | claim]` labels each claim behind a design as
  measured, inferred or assumed, and sizes the numbers.
- `/decomplect:rfc <change>` writes an RFC (Request For Change) in a fixed template.
- `/decomplect:adr-check [ADR numbers | folder]` checks the code still follows its
  accepted ADRs, and which decisions are due for a revisit.

The `decomplect` skill also loads on plain requests such as "review this PR" or
"what would decomplect pick: A or B?", and the `decomplect` agent can review a part
of the codebase on its own.

Commands that read git history or a PR ask before running `git` or `gh`, and
`/decomplect:hammock` and `/decomplect:rfc` ask before writing files.

Source, docs and issues: https://github.com/hotlinehq/decomplect
