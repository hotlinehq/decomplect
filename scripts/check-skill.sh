#!/usr/bin/env bash
# Check that everything the plugin and the skill zip ship has valid frontmatter,
# and that plugins/decomplect keeps to the plugin directory's rules.
#
# Parses each file's frontmatter with a real YAML parser (yq), because Claude
# Code's loader is lenient: a broken description can look fine locally while
# claude.ai rejects the upload. Also checks the limits claude.ai applies to an
# uploaded skill, and that the plugin version matches a release tag.
#
#   scripts/check-skill.sh                 # check every file
#   scripts/check-skill.sh --tag v0.2.0    # also check plugin.json says 0.2.0
#
# Needs yq (mikefarah's, as on GitHub's runners, or the jq wrapper) and jq.
# Exits 1 and lists every problem if anything fails.

set -uo pipefail
cd "$(dirname "$0")/.."

tag=""
if [[ "${1:-}" == "--tag" ]]; then
  tag="${2:?--tag needs a value, e.g. v0.2.0}"
fi

problems=0
fail() {
  echo "FAIL $1: $2"
  problems=$((problems + 1))
}

# YAML on stdin, JSON on stdout. mikefarah's yq and the jq wrapper differ.
to_json() {
  if yq --version 2>&1 | grep -q mikefarah; then
    yq -o=json '.' -
  else
    yq '.'
  fi
}

# check FILE KEY... : the frontmatter must parse and hold each KEY as a string.
# Leaves the parsed frontmatter in $json for extra checks; returns 1 on failure.
check() {
  local file=$1 fm key
  shift
  json=""
  if ! fm=$(awk 'NR == 1 { if ($0 != "---") exit 1; next }
                 $0 == "---" { ok = 1; exit }
                 { print }
                 END { exit !ok }' "$file"); then
    fail "$file" "no frontmatter: the file must start with a --- line and close it with another"
    return 1
  fi
  if ! json=$(printf '%s\n' "$fm" | to_json 2>&1); then
    fail "$file" "invalid YAML: $(head -n 1 <<<"$json"). Quote values that contain ': '."
    return 1
  fi
  if [[ $(jq -r 'type' <<<"$json") != "object" ]]; then
    fail "$file" "frontmatter is not a YAML mapping"
    return 1
  fi
  local ok=0
  for key in "$@"; do
    if ! jq -e --arg k "$key" '.[$k] | type == "string" and (gsub("\\s"; "") | length > 0)' \
        >/dev/null <<<"$json"; then
      fail "$file" "'$key' is missing or not a string"
      ok=1
    fi
  done
  return $ok
}

# The limits claude.ai checks on upload. FOLDER is empty for the single file.
check_skill() {
  local file=$1 folder=$2 name desc
  check "$file" name description || return
  name=$(jq -r '.name' <<<"$json")
  desc=$(jq -r '.description' <<<"$json")
  if [[ ! $name =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]] || (( ${#name} > 64 )); then
    fail "$file" "name '$name' must be lowercase letters, digits and hyphens, at most 64"
  fi
  if [[ -n $folder && $name != "$folder" ]]; then
    fail "$file" "name '$name' does not match its folder '$folder'"
  fi
  if (( ${#desc} > 1024 )); then
    fail "$file" "description is ${#desc} characters; claude.ai allows 1024"
  fi
  if [[ $desc == *[\<\>]* ]]; then
    fail "$file" "description contains < or >, which claude.ai rejects"
  fi
}

for skill in plugins/decomplect/skills/*/SKILL.md; do
  check_skill "$skill" "$(basename "$(dirname "$skill")")"
done
[[ -f SKILL.single-file.md ]] && check_skill SKILL.single-file.md ""
for agent in plugins/decomplect/agents/*.md; do
  check "$agent" name description
done
for command in plugins/decomplect/commands/*.md; do
  check "$command" description || continue
  # Anthropic's directory accepts only these from unverified publishers.
  tools=$(jq -r '."allowed-tools" // "" | if type == "array" then join(",") else . end' <<<"$json")
  IFS=',' read -ra list <<<"$tools"
  for tool in "${list[@]}"; do
    tool=${tool// /}
    case $tool in
      ""|Read|Grep|Glob|LS) ;;
      *) fail "$command" "allowed-tools has '$tool'; the plugin directory accepts only Read, Grep, Glob and LS" ;;
    esac
  done
done

# The plugin directory refuses other files (scripts, configs, SVGs) from
# unverified publishers.
while IFS= read -r file; do
  case $file in
    *.md|*.json|*.png) ;;
    *) fail "$file" "only Markdown, JSON and PNG files may be in plugins/decomplect" ;;
  esac
  if [[ -L $file ]]; then
    fail "$file" "symlinks are not accepted by the plugin directory"
  fi
done < <(find plugins/decomplect \( -type f -o -type l \) | LC_ALL=C sort)

manifest=plugins/decomplect/.claude-plugin/plugin.json
if ! version=$(jq -er '.version' "$manifest" 2>/dev/null); then
  fail "$manifest" "cannot read a version from it"
elif [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+([-+].+)?$ ]]; then
  fail "$manifest" "version '$version' is not semver (MAJOR.MINOR.PATCH)"
elif [[ -n $tag && ${tag#v} != "$version" ]]; then
  fail "$manifest" "version is '$version' but the tag is '$tag'; bump plugin.json first"
fi

if (( problems > 0 )); then
  echo
  echo "$problems problem(s)."
  exit 1
fi
echo "All frontmatter is valid."
