# decomplect

This repo is the decomplect skill: `plugins/decomplect/` (the plugin: skill,
agent, commands), `SKILL.single-file.md` (a one-file copy of the skill), and
`evals/`.

## Before opening a pull request

If the change touches `plugins/decomplect/`, `SKILL.single-file.md` or `evals/`:

1. Commit the change first, so the run is tagged with its commit.
2. Run the evals, both conditions, with the model used by the latest run in
   `evals/results/` (see its `meta.json`):

   ```bash
   python3 evals/run.py --model <model from the last meta.json>
   ```

   A full run is 34 sessions plus 34 grading sessions and takes a while. Run it
   in the background.
3. Commit the new `evals/results/<timestamp>-<commit>/` folder in the same PR.
   Never edit or delete older results folders: they are the record to compare with.
4. In the PR description, add an "Evals" section: the top table of the new
   `summary.md` next to the previous run's, and every assertion that passed
   before and fails now. One run is noisy, so re-run a case that changed with
   `--cases <id> --runs 3` before calling it a regression.
5. **No drops.** A PR must not leave a skill-condition assertion, file check or
   right-mode result failing that passed in the previous run. For each one that
   drops, re-run it with `--runs 3`, then fix it in the same PR. Target the
   failure itself: change the skill text, the case or the runner where that
   failure comes from, then re-run that case 3 times to show it passes. Do not
   ship a drop as "noise" unless it passes 3 of 3 on the re-run; a case that
   fails even 1 of 3 is a weakness to fix, not noise.

If the change touches neither, no eval run is needed; say so in the PR.

When the skill changes, keep `SKILL.single-file.md` in step with
`plugins/decomplect/skills/decomplect/`.

Keep `plugins/decomplect/` to Markdown, JSON and the icon, and each command's
`allowed-tools` to Read, Grep and Glob: Anthropic's plugin directory refuses
anything else from unverified publishers (see `docs/releasing.md`).
