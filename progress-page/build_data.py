#!/usr/bin/env python3
"""Build progress-page/data.json from ROADMAP.md, STATUS.md and the git history.

Run from the repo root (the GitHub Action does this on every push):
    python3 progress-page/build_data.py

"## Phase ..." sections and "## Ongoing" count towards progress, the same
boxes STATUS.md counts. "Up next" is the "**Up next:**" line in STATUS.md.
"""
import json
import re
import subprocess
from datetime import datetime
from pathlib import Path
from zoneinfo import ZoneInfo

ROADMAP = Path("platform-roadmap/ROADMAP.md")
STATUS = Path("platform-roadmap/STATUS.md")
COUNTED = ("Phase", "Ongoing")  # "## ..." sections whose boxes are shown and counted
OUT = Path("progress-page/data.json")
NOTE = Path("progress-page/note.md")  # the "start of the day" note shown on the page
MAX_COMMITS = 300  # enough for "today" counts and streaks
# Commits only count from this day (Toulouse time).
TRACK_FROM = datetime(2026, 11, 16, tzinfo=ZoneInfo("Europe/Paris"))

DATE = re.compile(r"\s*\(?\b\d{4}-\d{2}-\d{2}\b\)?")
WEEK_DIR = re.compile(r"\b(?:week\d+|phase\d+-[a-z0-9-]+)/")  # code folders: old weekNN/, now phaseN-name/


def clean(text):
    """Hide when and in which week something happened; keep what and where.

    "explained 2026-09-30; embedding not covered yet" -> "embedding not covered yet"
    "`week01/todo-cli`" -> "`todo-cli`"
    "`phase3-linux-networking/process-lifecycle`" -> "`process-lifecycle`"
    """
    text = WEEK_DIR.sub("", DATE.sub("", text))
    parts = [p.strip(" ,") for p in text.split(";")]
    parts = [p for p in parts if p and p.lower() not in {"explained", "done"}]
    return re.sub(r"\s{2,}", " ", "; ".join(parts)).strip()


TASK = re.compile(r"^\s*[-*]\s+\[( |x|X)\]\s+(.*)$")
HEADING = re.compile(r"^##\s+(.*)$")
UP_NEXT = re.compile(r"^\*\*Up next:\*\*\s*(.+)$", re.M)


def git(*args):
    return subprocess.run(["git", *args], capture_output=True, text=True, check=True).stdout


def parse_roadmap(text):
    """Phase sections with their checkbox items."""
    sections, current = [], None
    for line in text.splitlines():
        if m := HEADING.match(line):
            title = m.group(1).strip()
            if title.startswith(COUNTED):
                phase, _, name = title.partition(" — ")
                if not name:  # "Ongoing": no phase number
                    phase, name = "", phase
                current = {"phase": phase.strip(), "title": name.strip(), "items": []}
                sections.append(current)
            else:
                current = None
        elif current is not None and (m := TASK.match(line)):
            label, _, note = m.group(2).partition(" — ")
            current["items"].append(
                {"done": m.group(1).lower() == "x", "label": clean(label), "note": clean(note.strip().strip("_"))}
            )
    return [s for s in sections if s["items"]]


def percent(text):
    items = [i for s in parse_roadmap(text) for i in s["items"]]
    if not items:
        return 0.0
    return round(100 * sum(i["done"] for i in items) / len(items), 1)


def commits():
    """Recent commits since TRACK_FROM, leaving out commits that only touch the note."""
    out = git("log", f"-n{MAX_COMMITS}", "--no-merges", "--format=%x1e%h%x1f%cI%x1f%s", "--name-only")
    result = []
    for record in out.split("\x1e")[1:]:
        header, _, files = record.partition("\n")
        h, d, s = header.split("\x1f")
        changed = {f for f in files.splitlines() if f.strip()}
        if changed == {str(NOTE)}:
            continue
        if datetime.fromisoformat(d) >= TRACK_FROM:
            result.append({"hash": h, "date": d, "message": s})
    return result


def note():
    """The note's text and when it was last committed (None if there is no note)."""
    if not NOTE.exists() or not NOTE.read_text(encoding="utf-8").strip():
        return None
    date = git("log", "-1", "--format=%cI", "--", str(NOTE)).strip()
    return {"text": NOTE.read_text(encoding="utf-8").strip(), "date": date or None}


def up_next():
    """The "**Up next:**" line from STATUS.md (None if there isn't one)."""
    if not STATUS.exists():
        return None
    m = UP_NEXT.search(STATUS.read_text(encoding="utf-8"))
    return clean(m.group(1)) if m else None


def main():
    text = ROADMAP.read_text(encoding="utf-8") if ROADMAP.exists() else ""
    data = {
        "percent": percent(text),
        "roadmap": parse_roadmap(text),
        "trackFrom": TRACK_FROM.isoformat(),
        "upNext": up_next(),
        "commits": commits(),
        "note": note(),
    }
    OUT.parent.mkdir(parents=True, exist_ok=True)
    OUT.write_text(json.dumps(data, indent=1), encoding="utf-8")
    print(f"wrote {OUT}: {data['percent']}% done, {len(data['commits'])} commits")


if __name__ == "__main__":
    main()
