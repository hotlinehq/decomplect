#!/usr/bin/env python3
"""Build the skill zip for claude.ai (Settings > Capabilities > Skills > Upload).

The zip holds one folder, decomplect/, with SKILL.md and references/ inside, the
layout claude.ai expects, with LICENSE and NOTICE beside SKILL.md. The commands
and the agent are Claude Code only, so they are not in it. Entries are sorted and
dated to a fixed time, so the same files always give the same zip.

    python3 scripts/build_skill_zip.py             # dist/decomplect-skill-<version>.zip
    python3 scripts/build_skill_zip.py --out x.zip
"""

from __future__ import annotations

import argparse
import json
import zipfile
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
SKILL = REPO / ".claude/skills/decomplect"
FIXED_TIME = (2020, 1, 1, 0, 0, 0)


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--out", type=Path, help="output path")
    args = ap.parse_args()

    version = json.loads((REPO / ".claude-plugin/plugin.json").read_text())["version"]
    out = args.out or REPO / "dist" / f"decomplect-skill-{version}.zip"
    out.parent.mkdir(parents=True, exist_ok=True)

    files = {p.relative_to(SKILL).as_posix(): p
             for p in SKILL.rglob("*") if p.is_file() and not p.name.startswith(".")}
    files.update({name: REPO / name for name in ("LICENSE", "NOTICE")})
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
        for rel, p in sorted(files.items()):
            info = zipfile.ZipInfo(f"{SKILL.name}/{rel}", FIXED_TIME)
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o644 << 16
            z.writestr(info, p.read_bytes())
    print(f"{out.relative_to(REPO) if out.is_relative_to(REPO) else out}: {len(files)} files")


if __name__ == "__main__":
    main()
