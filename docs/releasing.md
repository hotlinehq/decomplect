# Releasing

Decomplect ships two ways from this repo: as a Claude Code plugin (the repo is its
own marketplace, `.claude-plugin/marketplace.json` and `.claude-plugin/plugin.json`)
and as a skill zip for claude.ai, attached to each GitHub release.

## Cut a release

1. Bump `version` in `.claude-plugin/plugin.json` (semver) and merge it to main.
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
- `claude plugin validate .` checks the marketplace and plugin manifests. Its one
  expected warning is that the root `CLAUDE.md` isn't loaded in a plugin; that file
  is for people working on this repo.

Run them locally before tagging (needs `yq`, `jq` and Claude Code):

```bash
scripts/check-skill.sh
claude plugin validate .
```

## The skill zip

`scripts/build-skill-zip.sh` writes `dist/decomplect-skill-<version>.zip` (or the path
you pass). It holds one folder, `decomplect/`, with `SKILL.md`, `references/`,
`LICENSE` and `NOTICE`, the layout claude.ai expects under Settings > Capabilities >
Skills. The commands and the agent are Claude Code only and are not in it. Files are
added in sorted order with a fixed date, so the same files give the same zip.
