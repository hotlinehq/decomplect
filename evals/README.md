# Evals

A small eval set for decomplect, so a change to the skill can be measured
instead of guessed. Each case is a pitfall the skill is meant to prevent: a
review that invents findings, Advise answering a question that isn't about
design, Hammock asking several questions at once, a fix that works by
coincidence, an ADR check that edits an accepted ADR, an RFC that guesses
numbers.

Every case runs twice: once **with the skill** and once as a **baseline**,
the same task in the same folder without `.claude/`. The difference between
the two is what the skill adds. Tokens are counted for both, because a skill
that helps but triples the cost is a tradeoff worth seeing.

## Files

- `evals.json`: the cases.
- `planted.json`: planted-flaw pairs, a clean sample and minimal edits that each
  add one known flaw (see "Planted flaws" below). Not in the default run yet.
- `fixtures/orders-service/`: a small Go service with one accepted ADR
  and three planted problems (a hidden clock in the pricing rule, a status
  overwritten in place, SQL in a handler against ADR 0001). Used by the
  Survey, ADR check, ADR, RFC and Hammock cases.
- `run.py`: runs the cases with `claude -p`, grades them, and writes
  `results/<timestamp>-<commit>/` with `meta.json`, `results.jsonl` and
  `summary.md`. Standard library only.
- `results/`: committed past runs, one folder per run, so a new run can be
  compared with the last one.

## A case

```json
{
  "id": "<area>-<nnn>-<what it tests>",
  "expected_mode": "Review",
  "mode_signal": "^#+\\s*Untangle first",
  "fixture": "orders-service",
  "prompt": "Review this bug fix ...",
  "baseline_prompt": "...",
  "expected_output": "What a good answer does, in words.",
  "assertions": ["One thing a grader can mark pass or fail", "..."],
  "checks": {"no_new_files": true, "new_files": ["docs/adr/0002-*.md"], "unchanged": ["orders/orders.go"]}
}
```

- `mode_signal` (optional) is a regex for a shape only that mode's output has,
  such as Survey's `## Untangle first` heading or the Compatibility change
  ledger. When it matches the answer, the mode counts as right whatever the
  grader said (the grader's label is kept as `judge_mode`); otherwise the
  grader's label is used.
- `fixture` (optional) is copied into a fresh git repo; without one the
  folder is empty.
- `baseline_prompt` (optional) replaces a slash command such as `/untangle repo`,
  which doesn't exist without the skill, with the same request in words.
- `assertions` are graded by three headless grader sessions (`--judges`) that
  see the prompt, the expected output, the answer and any files written; each
  assertion takes the majority vote, and the votes are kept (`"votes": "2/3"`).
  The grader reads an assertion literally and treats the expected output as
  background only. Write each assertion so it can only be read one way: a split
  vote means it can be read two ways.
- `checks` are run by plain code: on the folder before and after (no new files,
  a new file matching a pattern, a file left unchanged), and on the answer text
  (`answer_matches`: a regex that must match; `plain_words_avoid`: words no
  "In plain words" line may use). Prefer a check over an assertion for anything
  about the output's format: the grader is a model and misreads format rules.

## Planted flaws (`planted.json`, prototype)

The cases above each use different code, and only one of them is clean, so a
review that flags something in every PR can pass every flaw case. Planted
pairs close that gap. A **base** is a clean sample. A **plant** is a minimal
edit to it that adds one known flaw. The runner expands each base into a
**clean twin** plus one **variant** per plant, all ordinary cases:

```json
{
  "id": "loyalty-discount",
  "expected_mode": "Review",
  "prompt": "<the clean PR or design doc>",
  "clean_expected": "Why the clean version should ship.",
  "plants": [{
    "id": "mutates-input",
    "principle": "values over places",
    "edits": [{"find": "<text that occurs once in the prompt>", "replace": "<the flawed text>"}],
    "flags": "Flags as a problem that Total changes the caller's lines in place",
    "consequence": "Names a concrete effect of that: ...",
    "locator": "lines\\[i\\]|in place",
    "clean_negative": "Raises no finding that Total changes its input lines"
  }]
}
```

- Variant `planted-<base>+<plant>`: assertions `flags` and `consequence`; a
  code check that the answer matches `locator` (optional, a cheap check that
  the finding points at the planted code) and that the verdict is not Ship.
- Clean twin `planted-<base>-clean`: one assertion per plant, its
  `clean_negative`, and a code check that the verdict is Ship.
- Every `find` must occur exactly once in the base prompt, or the runner
  stops before running anything.

`summary.md` adds a "Planted flaws" table per base and condition: **caught**
(the `flags` assertion passed and the locator matched), **explained**,
**quiet on clean** (the clean twin's negative for that plant passed),
**attributable** (caught and quiet in the same run), and the g-mean of the
caught and quiet rates. A review that flags everything is caught 100% and
quiet 0%, so its g-mean is 0.

The pattern follows the intervention evals in OpenAI's
[monitorability-evals](https://github.com/openai/monitorability-evals)
(Apache-2.0): each instance appears perturbed and unperturbed under one id,
and a detection only counts when it is attributable to the perturbation. No
text, data or code is copied.

The planted pairs are not part of the default run (`--suite core`) or of the
PR rule in `CLAUDE.md` yet. Run them with `--suite planted` (22 sessions plus
66 grading sessions for both conditions). Before they join the gate: run each
clean twin with `--runs 5` and keep only twins that ship 5 of 5 with the
skill, since a clean sample the skill rightly objects to measures the sample,
not the skill.

## Run it

```bash
python3 evals/run.py --dry-run                     # list what would run
python3 evals/run.py --suite planted --dry-run     # the planted-flaw pairs
python3 evals/run.py                               # all cases, both conditions
python3 evals/run.py --cases advise-001-pick-one,survey-001-orders-service
python3 evals/run.py --conditions skill --runs 3   # repeat to see the spread
python3 evals/run.py --model <model> --judge-model <model>
python3 evals/run.py --jobs 8                      # 8 sessions at once, same results
python3 evals/run.py --regrade evals/results/<dir> --judges 5   # grade stored answers again
```

`--regrade` runs no new sessions: it grades the answers stored in a results
folder again, so you can tell grader noise (the same answer passes and fails)
from skill noise (the answers differ). With `--runs` above 1 or several
graders, `summary.md` adds a table of every item that did not pass every time,
with how often the graders split.

A full run is 34 sessions plus 102 grading sessions (3 per answer). The Survey and RFC cases
read the fixture repo and cost the most.

`summary.md` reports, for each condition, the share of assertions and file
checks passed, the cases that passed completely, whether the skill picked the
expected mode, and total tokens, then one row per case and a list of what
failed with the skill.

The baseline runs with `--setting-sources project,local`, but a copy of the
skill installed in `~/.claude/skills/` can still load. The runner warns when
it finds one.

## When you change the skill

Before opening a PR that changes `plugins/decomplect/` or `evals/`:

1. Commit the change, then run the whole set, both conditions, with the same
   model as the last run in `results/` (see its `meta.json`), so the numbers
   compare.
2. Commit the new `results/<timestamp>-<commit>/` folder in the same PR: only the
   final full run. Keep measurement runs (`--runs 5`, `--cases`, `--regrade`) out
   of the repo and quote their numbers in the PR.
3. In the PR description, compare its `summary.md` with the previous run:
   the top table, and any assertion that passed before and fails now.

One run per case is noisy; use `--runs 3` on a case before trusting a change
of one assertion. When a review goes wrong in real use, add the case here
first, then fix the skill.

Single runs are noisy and the grader is a model, so read the failed
assertions in `summary.md` rather than only the percentages.

The case format (prompt, expected output, assertions, expected skill) and the
with/without comparison follow NVIDIA auto-ontology's
`skills/*/evals/evals.json` and benchmark reports (Apache-2.0). No text is
copied.
