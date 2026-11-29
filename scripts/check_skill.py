#!/usr/bin/env python3
"""Check that everything the plugin and the skill zip ship has valid frontmatter.

Parses each file's frontmatter with a real YAML parser (PyYAML), because Claude
Code's loader is lenient and a broken description can still look fine locally
while claude.ai rejects the upload. Also checks the limits claude.ai applies to
an uploaded skill, and that the plugin version matches a release tag.

    python3 scripts/check_skill.py                 # check every file
    python3 scripts/check_skill.py --tag v0.2.0    # also check plugin.json says 0.2.0

Exits 1 and lists every problem if anything fails.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parent.parent
NAME = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)*$")


def frontmatter(path: Path) -> tuple[dict | None, str | None]:
    text = path.read_text(encoding="utf-8")
    if not text.startswith("---\n"):
        return None, "no frontmatter (file must start with a --- line)"
    end = text.find("\n---\n", 4)
    if end == -1:
        return None, "frontmatter is not closed with a --- line"
    try:
        data = yaml.safe_load(text[4:end])
    except yaml.YAMLError as e:
        mark = getattr(e, "problem_mark", None)
        where = f" (frontmatter line {mark.line + 1})" if mark else ""
        problem = getattr(e, "problem", None) or str(e).splitlines()[0]
        return None, f"invalid YAML{where}: {problem}. Quote values that contain ': '."
    if not isinstance(data, dict):
        return None, "frontmatter is not a YAML mapping"
    return data, None


def need_text(data: dict, key: str) -> str | None:
    value = data.get(key)
    if not isinstance(value, str) or not value.strip():
        return f"'{key}' is missing or not a string"
    return None


def check_skill(path: Path, data: dict, folder: str | None) -> list[str]:
    problems = [p for p in (need_text(data, "name"), need_text(data, "description")) if p]
    if problems:
        return problems
    name, desc = data["name"], data["description"]
    if not NAME.match(name) or len(name) > 64:
        problems.append(f"name '{name}' must be lowercase letters, digits and hyphens, at most 64")
    if folder and name != folder:
        problems.append(f"name '{name}' does not match its folder '{folder}'")
    if len(desc) > 1024:
        problems.append(f"description is {len(desc)} characters; claude.ai allows 1024")
    if "<" in desc or ">" in desc:
        problems.append("description contains < or >, which claude.ai rejects")
    return problems


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--tag", help="release tag, e.g. v0.2.0; must match plugin.json version")
    args = ap.parse_args()

    failures: dict[str, list[str]] = {}

    def record(path: Path, problems: list[str]) -> None:
        if problems:
            failures[path.relative_to(REPO).as_posix()] = problems

    for skill_md in sorted((REPO / ".claude/skills").glob("*/SKILL.md")):
        data, err = frontmatter(skill_md)
        record(skill_md, [err] if err else check_skill(skill_md, data, skill_md.parent.name))

    single = REPO / "SKILL.single-file.md"
    if single.exists():
        data, err = frontmatter(single)
        record(single, [err] if err else check_skill(single, data, None))

    for agent in sorted((REPO / ".claude/agents").glob("*.md")):
        data, err = frontmatter(agent)
        record(agent, [err] if err else
               [p for p in (need_text(data, "name"), need_text(data, "description")) if p])

    for command in sorted((REPO / ".claude/commands").glob("*.md")):
        data, err = frontmatter(command)
        record(command, [err] if err else [p for p in (need_text(data, "description"),) if p])

    manifest = REPO / ".claude-plugin/plugin.json"
    try:
        version = json.loads(manifest.read_text(encoding="utf-8")).get("version")
    except (OSError, json.JSONDecodeError) as e:
        record(manifest, [f"cannot read: {e}"])
        version = None
    if version is not None and not re.match(r"^\d+\.\d+\.\d+([-+].+)?$", str(version)):
        record(manifest, [f"version '{version}' is not semver (MAJOR.MINOR.PATCH)"])
    if args.tag and version is not None and args.tag.removeprefix("v") != version:
        record(manifest, [f"version is '{version}' but the tag is '{args.tag}'; bump plugin.json first"])

    if failures:
        for file, problems in failures.items():
            for p in problems:
                print(f"FAIL {file}: {p}")
        print(f"\n{sum(map(len, failures.values()))} problem(s) in {len(failures)} file(s).")
        return 1
    print("All frontmatter is valid.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
