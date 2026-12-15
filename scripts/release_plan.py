#!/usr/bin/env python3
"""Plan the next patch release from stable Git tags; never change refs."""
import argparse
import json
import re
import subprocess
from pathlib import Path

STABLE = re.compile(r"^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")

def git(*args):
    return subprocess.check_output(["git", *args], text=True, encoding="utf-8").strip()

def plan(commit):
    tags = []
    for tag in git("tag", "--list").splitlines():
        match = STABLE.fullmatch(tag)
        if match:
            tags.append((tuple(map(int, match.groups())), tag))
    tags.sort()
    matching = [tag for _, tag in tags if git("rev-list", "-n", "1", tag) == commit]
    previous = tags[-1][1] if tags else None
    if matching:
        return matching[-1], previous, True
    major, minor, patch = tags[-1][0] if tags else (0, 1, -1)
    return f"v{major}.{minor}.{patch + 1}", previous, False

def notes(event, tag, previous, repository):
    pr = event.get("pull_request", {})
    # Keep PR content as data, never shell code or workflow expressions.
    title = " ".join(pr.get("title", "Merged changes").split())[:200]
    number = int(pr["number"]) if pr.get("number") else None
    item = f"- {title}" + (f" (#{number})" if number else "")
    text = f"## Changes in {tag}\n\n{item}\n"
    if previous and previous != tag:
        text += f"\n[Full changes](https://github.com/{repository}/compare/{previous}...{tag})\n"
    text += "\nStandalone macOS and Windows executables. Verify SHA256SUMS before running. Binaries are unsigned.\n"
    return text

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--commit", default="HEAD")
    parser.add_argument("--event")
    parser.add_argument("--github-output")
    parser.add_argument("--notes")
    parser.add_argument("--repository", default="wodsonluiz/pqc-check")
    args = parser.parse_args()
    commit = git("rev-parse", args.commit + "^{commit}")
    tag, previous, reused = plan(commit)
    if args.github_output:
        with open(args.github_output, "a", encoding="utf-8", newline="\n") as f:
            f.write(f"tag={tag}\nreused={str(reused).lower()}\n")
    if args.notes:
        event = json.loads(Path(args.event).read_text(encoding="utf-8")) if args.event else {}
        path = Path(args.notes)
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(notes(event, tag, previous, args.repository), encoding="utf-8")
    print(tag)

if __name__ == "__main__":
    main()
