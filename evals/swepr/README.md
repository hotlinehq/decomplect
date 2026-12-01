# SWE-PRBench pull requests

Real pull requests from [SWE-PRBench](https://huggingface.co/datasets/foundry-ai/swe-prbench)
(Foundry AI, [CC-BY-4.0](https://creativecommons.org/licenses/by/4.0/)), each with
the review comments its own reviewers left. Run them with `go run ./evals --suite swepr`.

Each file is one PR from the benchmark's `eval_100` subset, trimmed to what the
runner uses: the repository, title, description, diff and, as `human_comments`,
the comments the benchmark's annotation marks substantive (its ground truth).
These are the ten Go PRs in `eval_100` with a diff under 20 KB. Some ground-truth
comments come from review bots (`gemini-code-assist`); the benchmark keeps them,
and so do we.

The session gets the diff in the prompt and no repository, like the benchmark's
diff-only context (config A). Our prompt is the plain "Review this PR before I
merge it", not the benchmark's JSON-output reviewer prompt, so both conditions
write the review they normally would.

The judge is the benchmark's judge rubric (`eval_harness/judge.py`, v1.0, MIT
licensed), with one step added in front: the review is prose, so the judge first
splits it into findings. Each finding is then CONFIRMED (the same issue as a
reviewer comment), PLAUSIBLE (sound, but no reviewer raised it) or FABRICATED
(wrong about the code). The summary reports how many reviewer comments were
caught, the share of PRs with at least one caught, and the class of each finding.
One judge grades each review, as in the benchmark.

What it does not measure: a reviewer's comment is often a nit or a style
suggestion, and a finding no reviewer raised scores PLAUSIBLE however important it
is. A low catch rate with few fabricated findings can still be a good review.
