#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:-}
if [[ $# != 1 ]] || ! [[ $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo 'Usage: scripts/release.sh vX.Y.Z (stable SemVer)' >&2; exit 1
fi
[[ $(git branch --show-current) == main ]] || { echo 'main required'; exit 1; }
[[ -z $(git status --porcelain) ]] || { echo 'Clean tree required'; exit 1; }
git fetch origin main --tags
[[ $(git rev-parse HEAD) == "$(git rev-parse origin/main)" ]] || { echo 'main must match origin/main'; exit 1; }
if git rev-parse -q --verify "refs/tags/$version" >/dev/null; then echo 'Tag already exists'; exit 1; fi
[[ -z $(git ls-remote --tags origin "refs/tags/$version") ]] || { echo 'Remote tag already exists'; exit 1; }
[[ $(go env GOVERSION) == go1.27.5 ]] || { echo 'Go 1.27.5 required'; exit 1; }
go test ./...
go vet ./...
git tag -a "$version" -m "PQC Check $version"
git push origin "refs/tags/$version"
