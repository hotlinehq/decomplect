# Releasing

Decomplect ships two ways from this repo: as a Claude Code plugin and as a skill
zip for claude.ai, attached to each GitHub release.

The repo is its own marketplace (`.claude-plugin/marketplace.json`), which lists
one plugin in `plugins/decomplect/`. That folder is built from `.claude/` by
`scripts/build-plugin.sh`, so edit `.claude/` and rebuild, never the copy. The copy
holds only Markdown, JSON, the icon and the license, cuts each command's
`allowed-tools` to Read, Grep and Glob, and has the agent load the skill by name.
Those are the rules Anthropic's plugin directory applies to unverified publishers.
Its `README.md` and `.claude-plugin/plugin.json` are written by hand.

## Cut a release

1. Bump `version` in `plugins/decomplect/.claude-plugin/plugin.json` (semver) and merge it to main.
   Plugin users get the new version only when this number changes.
2. Push a matching tag from main:

   ```bash
   git tag v0.2.0 && git push origin v0.2.0
   ```

The Plugin workflow (`.github/workflows/plugin.yml`) then runs the checks below,
fails if the tag and `plugin.json` disagree, builds
`decomplect-skill-v0.2.0.zip` and attaches it to the GitHub release for the tag,
creating the release with generated notes if it doesn't exist yet.

## Checks

The same checks run on every pull request and push to main, so a broken file
fails before it can reach a release:

- `scripts/check-skill.sh` parses the frontmatter of the skill, `SKILL.single-file.md`,
  the agent and the commands with `yq`, and checks the fields with `jq`. For the
  skill it also checks claude.ai's upload limits: a kebab-case `name` that matches
  its folder, at most 64 characters, and a `description` of at most 1024 characters
  with no `<` or `>`. Pass `--tag vX.Y.Z` to also check the version.
- `scripts/build-plugin.sh` rebuilds `plugins/decomplect/`; CI fails if that
  changes anything, which means someone edited `.claude/` without rebuilding.
- `claude plugin validate .` checks the marketplace and plugin manifests.

Run them locally before tagging (needs `yq`, `jq` and Claude Code):

```bash
scripts/check-skill.sh
scripts/build-plugin.sh && git status --short plugins/
claude plugin validate .
```

## The skill zip

`scripts/build-skill-zip.sh` writes `dist/decomplect-skill-<version>.zip` (or the path
you pass). It holds one folder, `decomplect/`, with `SKILL.md`, `references/`,
`LICENSE` and `NOTICE`, the layout claude.ai expects under Settings > Capabilities >
Skills. The commands and the agent are Claude Code only and are not in it. Files are
added in sorted order with a fixed date, so the same files give the same zip.

## Anthropic's plugin directory

Submit the `plugins/decomplect` folder, not the repo root, in the developer portal
at https://claude.ai/directory/manage (Submit new > Plugin bundle, repository
`hotlinehq/decomplect`, plugin path `plugins/decomplect`, branch `main`). With the
GitHub push webhook, each merge that raises `version` is picked up and reviewed
again; there is no need to resubmit.
