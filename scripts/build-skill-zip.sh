#!/usr/bin/env bash
# Build the skill zip for claude.ai (Settings > Capabilities > Skills > Upload).
#
# The zip holds one folder, decomplect/, with SKILL.md and references/ inside,
# the layout claude.ai expects, with LICENSE and NOTICE beside SKILL.md. The
# commands and the agent are Claude Code only, so they are not in it. Files are
# added in sorted order with a fixed date, so the same files give the same zip.
#
# The zipped SKILL.md gets `metadata: {version: <plugin.json version>}` in its
# frontmatter, so an uploaded copy says which release it is. claude.ai numbers
# uploads itself (v1, v2, ...) and does not read this field; the source SKILL.md
# leaves it out so plugin.json stays the one place the version is written.
#
#   scripts/build-skill-zip.sh             # dist/decomplect-skill-<version>.zip
#   scripts/build-skill-zip.sh x.zip
#
# Needs zip and jq.

set -euo pipefail
cd "$(dirname "$0")/.."
repo=$PWD

version=$(jq -er '.version' plugins/decomplect/.claude-plugin/plugin.json)
out=${1:-dist/decomplect-skill-$version.zip}
[[ $out == /* ]] || out=$repo/$out
mkdir -p "$(dirname "$out")"
rm -f "$out"

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp -R plugins/decomplect/skills/decomplect "$stage/decomplect"
cp LICENSE NOTICE "$stage/decomplect/"
skill=$stage/decomplect/SKILL.md
if grep -q '^metadata:' "$skill"; then
  echo "SKILL.md already has metadata; merge the version into it by hand" >&2
  exit 1
fi
# Insert before the line that closes the frontmatter.
awk -v v="$version" 'NR > 1 && !done && $0 == "---" { print "metadata:"; print "  version: \"" v "\""; done = 1 } { print }' \
  "$skill" >"$skill.tmp" && mv "$skill.tmp" "$skill"
find "$stage/decomplect" -name '.*' -exec rm -rf {} +
find "$stage" -type d -exec chmod 755 {} +
find "$stage" -type f -exec chmod 644 {} +
find "$stage" -exec touch -h -d '2020-01-01 00:00:00' {} +

(
  cd "$stage"
  find decomplect -type f | LC_ALL=C sort | TZ=UTC zip -q -X -D "$out" -@
)
echo "${out#"$repo"/}: $(unzip -Z1 "$out" | wc -l | tr -d ' ') files"
