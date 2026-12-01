# SWE-PRBench pull requests

Real pull requests from [SWE-PRBench](https://huggingface.co/datasets/foundry-ai/swe-prbench)
(Foundry AI, [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/)), each with
the review comments its own reviewers left. Run them with `go run ./evals --suite swepr`.

Each file is one PR from the benchmark's `eval_100` subset, trimmed to what the
runner uses: the repository, title, description, diff and, as `human_comments`,
the comments the benchmark's annotation marks substantive (its ground truth).
Some come from review bots (`gemini-code-assist`); the benchmark keeps them, and
so do we.

The PRs: every PR (any language) with a diff under 20 KB whose reviewers left at
least one design-level comment. 37 PRs, 175 reviewer comments, 54 of them
design-level.

## Design-level and line-level comments

decomplect reviews components, packages and the overall design, not one-line
nits, and most reviewer comments are nits. So each reviewer comment carries a
`level`, and a review is graded against the design-level comments only. The
line-level ones stay in the files, so you can see what was left out, but neither
the judge nor the summary uses them:

- `design`: about how the change is put together beyond one spot: which
  component owns a responsibility, boundaries and coupling, the data model or
  state over time, an API, schema or contract others rely on, the overall
  approach, or behaviour that spans several parts.
- `line`: about one local spot: a bug in a few lines, a redundant branch,
  naming, message or changelog wording, a suggested one-line replacement, a test
  tweak, a request to revert an unrelated hunk.

The levels were tagged once, before any review was graded, by one
`claude-sonnet-5-5` session per PR with the prompt in `levels-prompt.txt` (the PR's
title, description, changed files and each comment with its diff hunk; "if
unsure, choose line"). Its one-sentence reason is kept as `level_why`. Across all
100 `eval_100` PRs it tagged 78 of 355 comments design-level. A spot check of 16
random tags found them sensible; a few are borderline (a constructor-support
request tagged design, for one). Retag by hand where you disagree; the runner only
reads `level`.

The session gets the diff in the prompt and no repository, like the benchmark's
diff-only context (config A). Our prompt is the plain "Review this PR before I
merge it", not the benchmark's JSON-output reviewer prompt, so both conditions
write the review they normally would.

The judge is the benchmark's judge rubric (`eval_harness/judge.py`, v1.0, MIT
licensed), with one step added in front: the review is prose, so the judge first
splits it into findings. Each finding is then CONFIRMED (the same issue as a
reviewer comment), PLAUSIBLE (sound, but no reviewer raised it) or FABRICATED
(wrong about the code). The summary reports how many design-level comments were
caught, the share of PRs with at least one caught, and the class of each finding.
One judge grades each review, as in the benchmark.

What it does not measure: a finding no reviewer raised scores PLAUSIBLE however
important it is, and a review that also flags nits matching a line-level comment
gets them counted as PLAUSIBLE too. A low catch rate with few fabricated findings can still be a good review.
