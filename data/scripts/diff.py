"""Compare a Jan Aushadhi catalogue with its committed snapshot."""

import argparse
from html import escape
import json
from pathlib import Path
import re
import subprocess
import sys

from parse_janaushadhi import FIELDS, OUTPUT

ROOT = OUTPUT.parents[2]
SNAPSHOT = OUTPUT.relative_to(ROOT).as_posix()


def catalogue(text):
    rows = json.loads(text)
    if not isinstance(rows, list) or not rows:
        raise ValueError("Expected a non-empty Jan Aushadhi catalogue array")
    by_code = {}
    for index, row in enumerate(rows, 1):
        if not isinstance(row, dict) or any(
            not isinstance(row.get(field), str) or not row[field].strip()
            for field in FIELDS if field != "mrp"
        ):
            raise ValueError(f"Catalogue row {index} has a missing or invalid field")
        code = row["drug_code"]
        if not re.fullmatch(r"[0-9]+", code) or code in by_code:
            raise ValueError(f"Catalogue row {index} has an invalid or duplicate drug code")
        if type(row.get("mrp")) is not int or row["mrp"] <= 0:
            raise ValueError(f"Drug code {code} must have a positive integer MRP in paise")
        by_code[code] = row
    return by_code


def committed_catalogue(ref):
    revision = subprocess.check_output(
        ["git", "rev-parse", "--verify", "--end-of-options", ref + "^{commit}"], cwd=ROOT, text=True
    ).strip()
    paths = subprocess.check_output(
        ["git", "ls-tree", "--name-only", revision, "--", SNAPSHOT], cwd=ROOT, text=True
    )
    if not paths:
        return None
    contents = subprocess.check_output(["git", "show", f"{revision}:{SNAPSHOT}"], cwd=ROOT)
    return catalogue(contents.decode("utf-8"))


def markdown_label(value):
    return re.sub(r"([\\`*_{}\[\]()#+.!|>~\-])", r"\\\1", escape(" ".join(value.split())).replace("@", "&#64;"))


def summary(old, new, limit=None):
    initial = old is None
    old = old or {}
    added = sorted(new.keys() - old.keys())
    removed = sorted(old.keys() - new.keys())
    changed = sorted(code for code in old.keys() & new.keys() if old[code]["mrp"] != new[code]["mrp"])
    lines = ["## Jan Aushadhi catalogue refresh", ""]
    if initial:
        lines.extend(["This run establishes the first committed catalogue baseline.", ""])
    lines.extend([f"Previous catalogue: {len(old)} entries. New catalogue: {len(new)} entries.", ""])
    for title, codes, rows in (
        ("New generics", added, new), ("Removed generics", removed, old), ("MRP changes", changed, new),
    ):
        lines.extend([f"### {title} ({len(codes)})", ""])
        for code in codes[:limit]:
            row = rows[code]
            price = f"{row['mrp']} paise"
            if title == "MRP changes":
                price = f"{old[code]['mrp']} → {row['mrp']} paise"
            lines.append(f"- `{code}` {markdown_label(row['generic_name'])} ({price})")
        if limit is not None and len(codes) > limit:
            lines.append(f"- {len(codes) - limit} more. See the catalogue changes in this PR.")
        if not codes:
            lines.append("None.")
        lines.append("")
    return "\n".join(lines)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--new", type=Path, default=OUTPUT)
    baseline = parser.add_mutually_exclusive_group()
    baseline.add_argument("--base", default="HEAD", help="Commit containing the old catalogue")
    baseline.add_argument("--old", type=Path, help="Compare against an explicit JSON file")
    parser.add_argument("--allow-initial", action="store_true")
    parser.add_argument("--limit", type=int, help="Maximum item details per section")
    args = parser.parse_args()
    if args.limit is not None and args.limit < 0:
        parser.error("--limit must be nonnegative")
    try:
        new = catalogue(args.new.read_text(encoding="utf-8"))
        old = catalogue(args.old.read_text(encoding="utf-8")) if args.old else committed_catalogue(args.base)
        if old is None and not args.allow_initial:
            raise ValueError(f"{SNAPSHOT} is not committed at {args.base}. Use --allow-initial to establish a baseline.")
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"{error}\n")
    sys.stdout.reconfigure(encoding="utf-8")
    print(summary(old, new, args.limit))


if __name__ == "__main__":
    main()
