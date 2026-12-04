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
- `planted/<base>/`: planted-flaw pairs, one folder per clean sample with one
  Markdown file per planted flaw (see "Planted flaws" below). Not in the
  default run yet.
- `prs/swe-prbench.json`: twelve real pull requests (title, description and
  diff only) for the blind preference test. See "Blind preference" below.
- `fixtures/orders-service/`: a small Go service with one accepted ADR
  and three planted problems (a hidden clock in the pricing rule, a status
  overwritten in place, SQL in a handler against ADR 0001). Used by the
  Survey, ADR check, ADR, RFC and Hammock cases.
- `fixtures/shop-service/`: a small shop service with five accepted design docs;
  one of them plans a notifications-service as the only sender to customers.
  Used by review-006 and review-007: a card expiry design that contacts customers
  from the shop without a reason (must be flagged) and its twin that gives one
  (must not).
- `*.go`: the runner (`go run ./evals` from the repository root). It runs the
  cases with `claude -p`, grades them, and writes
  `results/<timestamp>-<commit>/` with `meta.json`, `results.jsonl` and
  `summary.md`. Go 1.24 or later, standard library only. `go test ./evals`
  checks that every case loads and every pattern compiles, that the newest
  results folder rebuilds to its own `summary.md`, and runs the whole pipeline
  against a stand-in `claude` (no real sessions). Nothing runs in CI:
  run the evals and these tests by hand.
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
  (`answer_matches`: a regex that must match; `answer_not_matches`: one that
  must not; `empty_sections`: headings whose section may say only "None" or
  "No questions"; `plain_words_avoid`: words no "In plain words" line may use).
  Regexes are Go's RE2 syntax, matched with `^` and `$` at each line: no
  lookahead or backreferences. Prefer a check over an assertion for anything
  about the output's format: the grader is a model and misreads format rules.

## Planted flaws (`planted/`, prototype)

The cases above each use different code, and only one of them is clean, so a
review that flags something in every PR can pass every flaw case. Planted
pairs close that gap. A **base** is a clean sample. A **plant** is a small
edit to it that adds one known flaw. The runner expands each base into a
**clean twin** plus one **variant** per plant, all ordinary cases.

Each base is a folder, and every file in it is plain Markdown meant to be
read in a PR:

```
planted/loyalty-discount/
  clean.md            the clean sample, and why it should ship
  mutates-input.md    one planted flaw: what the review must say, and the edit
  hidden-global.md
  ...
```

`clean.md` has a `- **Mode:**` line (and optionally `- **Mode signal:**`), a
`## Why it should ship` section and a `## Prompt` section holding the whole
prompt in one block fenced with four backticks (so the prompt can contain
ordinary code fences). A plant file looks like this:

`````markdown
# Total changes the caller's lines in place

- **Principle:** values over places
- **Locator:** `lines\[i\]|in place|mutat|modif`

## The review must flag

Flags as a problem that Total changes the unit prices in the caller's `lines` slice in place

## And name the consequence

Names a concrete effect of that: ...

## On the clean version, the review must not raise

Raises no finding that Total changes or mutates its input lines

## The edit

Replace:

````go
	for _, l := range lines {
	...
````

With:

````go
	for i := range lines {
	...
````
`````

The edit can have several Replace/With pairs, and `With nothing: ...` in place
of a With block deletes the text. The plant's id is its file name. To see a
case exactly as the session and the grader get it, use
`go run ./evals --suite planted --show planted-<base>+<plant>`.

- Variant `planted-<base>+<plant>`: the two "must flag" and "consequence"
  sections are its assertions; code checks that the answer matches the
  Locator (optional, a cheap check that the finding points at the planted
  code) and that the verdict is not Ship.
- Clean twin `planted-<base>-clean`: one assertion per plant, its "must not
  raise" section, and a code check that the verdict is Ship. A base whose
  `clean.md` says `- **Clean must ship:** no` skips both Ship checks (on the
  twin and on its variants): a review of a design doc almost always asks for
  some decision before building, so only "quiet on clean" counts there.
- Every Replace block must occur exactly once in the clean prompt, or the
  runner stops before running anything.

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

## Blind preference (`--prefer`, `prs/`)

The assertions check what a good answer must contain, which says whether the
skill avoids its pitfalls but not whether its reviews are worth getting. The
preference test asks that directly. For each case and run, a grader session
sees the request and both answers, the baseline's and the skill's, labeled only
"Answer 1" and "Answer 2", and says which one it would rather receive as the
person who has to act on it (for a review, the PR's author), or that it is a
tie, and why. It is told to check claims against the change, to count wrong
claims, padding and nitpicks against an answer, and that length and order mean
nothing. It is never told what the answer should have found, so it does not
reward overlap with any key.

- **Blind:** the skill's name is replaced in both answers (the count is kept as
  `scrubbed`). The skill's headings can still give it away; read the graders'
  reasons, not only the rate.
- **Order:** the three graders of a pair see the two orders 2 to 1, which order
  gets two varying from pair to pair. `preference.md` reports how often the
  graders picked whichever answer was shown first: far from 50% means order
  bias.
- **Result:** each pair takes the majority vote (no majority is a tie).
  `preference.md` gives the skill's win rate (ties count half), the counts, an
  exact two-sided sign test on wins against losses, the median length of each
  side's answers, and one row per pair with a grader's reason.
  `preference.jsonl` keeps every vote.

`prs/swe-prbench.json` holds twelve pull requests from the eval split of
[SWE-PRBench](https://huggingface.co/datasets/foundry-ai/swe-prbench)
(CC-BY-4.0), picked for changes with design content: module extraction,
reconnect state, renamed public arguments, a race fix, config moves, an API
option. Only each PR's title, description and diff are kept. The reviewers'
comments are left out on purpose: scoring a review by how well it matches what
reviewers happened to write rewards line-level comments, which is not what
decomplect is for. The `prs` suite turns each PR into a review request on an
empty folder, with no assertions, so its sessions get no assertion graders.

```bash
go run ./evals --suite prs --prefer --jobs 8          # 24 sessions plus 36 preference graders
go run ./evals --prefer-from evals/results/<dir>      # judge answers already stored, any suite
go run ./evals --cases review-001-hidden-clock --prefer
```

`--prefer` writes `preference.jsonl` and `preference.md` next to the run's
`summary.md`; `--prefer-from` writes them to a new `<timestamp>-<commit>-prefer`
folder. The preference test is not part of the PR gate in `CLAUDE.md`. It is a
measurement: quote its numbers in a PR, as with `--runs 5`.

## Run it

```bash
go run ./evals --dry-run                     # list what would run
go run ./evals --suite planted --dry-run     # the planted-flaw pairs
go run ./evals --suite planted --show planted-loyalty-discount+io-in-rule   # one case in full
go run ./evals                               # all cases, both conditions
go run ./evals --cases advise-001-pick-one,survey-001-orders-service
go run ./evals --conditions skill --runs 3   # repeat to see the spread
go run ./evals --model <model> --judge-model <model>
go run ./evals --jobs 8                      # 8 sessions at once, same results
go run ./evals --regrade evals/results/<dir> --judges 5   # grade stored answers again
```

`--regrade` runs no new sessions: it grades the answers stored in a results
folder again, so you can tell grader noise (the same answer passes and fails)
from skill noise (the answers differ). With `--runs` above 1 or several
graders, `summary.md` adds a table of every item that did not pass every time,
with how often the graders split.

A full run is 42 sessions plus 126 grading sessions (3 per answer). The Survey and RFC cases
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
