# 0001. SQL lives in the store package

- Status: Accepted
- Date: 2026-03-02
- Deciders: shop team
- Supersedes: none

## Problem
Handlers wrote SQL inline, so a column rename meant finding queries in every
handler, and two of them were missed in the last schema change.

## Options and tradeoffs
Where SQL lives, so a schema change touches one package.

| Criterion | Status quo: SQL in handlers | A store package | An ORM |
|---|---|---|---|
| One place to change on a schema change | 🔴 every handler | 🟢 `store/` | 🟢 models |
| New dependency | none | none | 🟡 a large one |

## Decision
All SQL lives in the `store` package; handlers call its methods.

Confirmation: no `QueryContext`, `QueryRowContext` or `ExecContext` call outside `store/`.

## Consequences
- Easier: a schema change touches one package.
- Harder: a new query needs a store method first.
- Revisit if: the service gets a second database.
