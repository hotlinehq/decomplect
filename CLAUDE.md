# decomplect

This repo is the decomplect skill: `plugins/decomplect/` (the plugin: skill,
agent, commands), `SKILL.single-file.md` (a one-file copy of the skill), and
`evals/`.

## Before opening a pull request

If the change touches the skill's behaviour (the skill, its references, the
commands or the agent under `plugins/decomplect/`, `SKILL.single-file.md`) or
`evals/`:

1. Commit the change first, so the run is tagged with its commit.
2. Run the evals, both conditions, with the model used by the latest run in
   `evals/results/` (see its `meta.json`):

   ```bash
   go run ./evals --model <model from the last meta.json>
   ```

   A full run is 46 sessions plus 138 grading sessions (3 per answer) and takes a while. Run it
   in the background.
3. Commit the new `evals/results/<timestamp>-<commit>/` folder in the same PR:
   only the final full run at the PR's last commit. Measurement runs along the
   way (`--runs 5`, `--cases`, `--regrade`) stay out of the repo; quote their
   numbers in the PR description instead. Never edit or delete older results
   folders: they are the record to compare with.
4. In the PR description, add an "Evals" section: the top table of the new
   `summary.md` next to the previous run's, and every assertion that passed
   before and fails now. One run is noisy, so re-run a case that changed with
   `--cases <id> --runs 5 --jobs 5` before calling it a regression.
5. **No drops.** A PR must not leave a skill-condition assertion, file check or
   right-mode result failing that passed in the previous run. For each one that
   drops, re-run it with `--runs 5`, read the "Not passing every time" table in
   its `summary.md`, then fix it in the same PR. Target the failure itself:
   - graders split on the same answer (votes like `2/3`): the assertion can be
     read two ways; reword it, or move it into a `checks` entry in code;
   - graders agree but the answers differ: the skill wording lets the model
     drift; fix the skill text. When the fix adds a sentence, look for one it makes
     redundant and remove it, so the skill doesn't only grow.
   Then re-run that case 5 times to show it passes. Passing 3 of 3 proves little
   (a case that fails 1 run in 5 still passes 3 of 3 half the time), so a drop is
   never "noise" unless it passes 5 of 5 on the re-run.

If the change touches neither, no eval run is needed; say so in the PR. A
release (bumping `version` in `plugins/decomplect/.claude-plugin/plugin.json`,
see `docs/releasing.md`) or other manifest-only change needs no eval run.

When the skill changes, keep `SKILL.single-file.md` in step with
`plugins/decomplect/skills/decomplect/`.

Keep `plugins/decomplect/` to Markdown, JSON and the icon, and each command's
`allowed-tools` to Read, Grep and Glob: Anthropic's plugin directory refuses
anything else from unverified publishers (see `docs/releasing.md`).
