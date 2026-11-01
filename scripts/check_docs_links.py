"""Check relative links and anchors in the public Markdown documentation."""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SKIP_PARTS = {".agents", ".git", "catatan", "dist", "node_modules"}
LINK = re.compile(r"!?\[[^\]]*\]\(([^)]+)\)")
HEADING = re.compile(r"^(#{1,6})\s+(.*)$")


def slug(text: str) -> str:
    """Return a GitHub-style anchor for a heading."""
    text = text.strip().lower()
    text = re.sub(r"`([^`]*)`", r"\1", text)
    text = re.sub(r"[^\w\s-]", "", text, flags=re.UNICODE)
    return re.sub(r"\s+", "-", text).strip("-")


def anchors(path: Path) -> set[str]:
    found: set[str] = set()
    if path.suffix.lower() != ".md":
        return found
    for line in path.read_text(encoding="utf-8").splitlines():
        match = HEADING.match(line)
        if match:
            found.add(slug(match.group(2)))
    return found


def markdown_files() -> list[Path]:
    files: list[Path] = []
    for path in ROOT.rglob("*.md"):
        if SKIP_PARTS.intersection(path.relative_to(ROOT).parts):
            continue
        files.append(path)
    return sorted(files)


def main() -> int:
    files = markdown_files()
    errors: list[str] = []
    checked = 0

    for path in files:
        text = path.read_text(encoding="utf-8")
        for match in LINK.finditer(text):
            raw = match.group(1).strip()
            if raw.startswith("<") and raw.endswith(">"):
                raw = raw[1:-1]
            if raw.startswith(("http://", "https://", "mailto:", "#")):
                continue

            target_part, _, anchor = raw.partition("#")
            target_part = target_part.split("?", 1)[0]
            target = path if not target_part else (path.parent / target_part).resolve()
            checked += 1

            if not target.exists():
                errors.append(f"{path.relative_to(ROOT)} -> missing {raw}")
                continue

            if anchor and target.suffix.lower() == ".md":
                if anchor not in anchors(target):
                    errors.append(f"{path.relative_to(ROOT)} -> missing anchor {raw}")

    print(f"checked {checked} relative links in {len(files)} public markdown files")
    if errors:
        for error in errors:
            print(error)
        return 1

    print("all relative links resolve")
    return 0


if __name__ == "__main__":
    sys.exit(main())
