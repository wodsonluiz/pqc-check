#!/usr/bin/env python3
"""Create an annotated patch tag atomically; retry competing merge releases."""
import argparse
import json
import subprocess
from pathlib import Path
from release_plan import git, notes, plan


def create_tag(commit, event, repository, remote="origin", attempts=8):
    for _ in range(attempts):
        subprocess.run(["git", "fetch", remote, "--tags"], check=True)
        tag, previous, reused = plan(commit)
        if reused:
            if git("cat-file", "-t", tag) != "tag":
                raise RuntimeError("Existing release tag must be annotated")
            # Retain the tag's original description on recovery.
            return tag, git("for-each-ref", "--format=%(contents)", "refs/tags/" + tag) + "\n"
        description = notes(event, tag, previous, repository)
        payload = (f"object {commit}\ntype commit\ntag {tag}\n"
                   f"tagger {git('var', 'GIT_COMMITTER_IDENT')}\n\n{description}")
        obj = subprocess.check_output(["git", "mktag"], input=payload.encode("utf-8")).decode("ascii").strip()
        # Push the object directly: no local tag is created or replaced on failure.
        result = subprocess.run(["git", "push", remote, f"{obj}:refs/tags/{tag}"], capture_output=True, text=True)
        if result.returncode == 0:
            subprocess.run(["git", "fetch", remote, f"refs/tags/{tag}:refs/tags/{tag}"], check=True)
            return tag, description
        if not git("ls-remote", "--tags", remote, "refs/tags/" + tag):
            raise RuntimeError("Tag push failed: " + result.stderr)
        # Another merge claimed this number. Fetch it and allocate the next one.
    raise RuntimeError("Too many concurrent releases; rerun this workflow")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--commit", required=True)
    parser.add_argument("--event", required=True)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--github-output", required=True)
    parser.add_argument("--notes", required=True)
    args = parser.parse_args()
    commit = git("rev-parse", args.commit + "^{commit}")
    tag, description = create_tag(commit, json.loads(Path(args.event).read_text(encoding="utf-8")), args.repository)
    path = Path(args.notes)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(description, encoding="utf-8")
    with open(args.github_output, "a", encoding="utf-8", newline="\n") as f:
        f.write(f"tag={tag}\n")
    print(tag)

if __name__ == "__main__":
    main()
