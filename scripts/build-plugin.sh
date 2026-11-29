#!/usr/bin/env bash
# Build plugins/decomplect, the plugin people install and the folder submitted to
# Anthropic's plugin directory, from the skill, commands and agent in .claude/.
#
# .claude/ stays the one source to edit (the evals and the copy-the-files install
# use it). This copies it into the plugin's default layout and makes the copy
# pass the directory's rules for unverified publishers:
#   - each command's allowed-tools is cut to Read, Grep, Glob (git, gh, Edit and
#     Write then ask for permission when used instead of being pre-approved);
#   - the agent loads the skill by name, since .claude/skills/ isn't there in a
#     plugin install.
# It also copies the icon, LICENSE and NOTICE. The plugin's README.md and
# .claude-plugin/plugin.json are written by hand and left alone.
#
#   scripts/build-plugin.sh     # CI runs this and fails if plugins/ changes

set -euo pipefail
cd "$(dirname "$0")/.."
out=plugins/decomplect

rm -rf "$out/skills" "$out/commands" "$out/agents"
mkdir -p "$out/skills" "$out/commands" "$out/agents"

cp -R .claude/skills/decomplect "$out/skills/decomplect"

for command in .claude/commands/*.md; do
  sed '1,/^---$/!b; /^---$/,/^---$/ s/^allowed-tools:.*/allowed-tools: Read, Grep, Glob/' \
    "$command" > "$out/commands/$(basename "$command")"
done

sed 's#^(`\.claude/skills/decomplect/SKILL\.md`) and its references#and its references#' \
  .claude/agents/decomplect.md > "$out/agents/decomplect.md"

cp assets/decomplect-icon-512.png "$out/icon.png"
cp LICENSE "$out/"
cp NOTICE "$out/NOTICE.md"
echo "Built $out"
