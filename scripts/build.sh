#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:-}
if [[ $# != 1 ]] || ! [[ $version =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  echo 'Usage: scripts/build.sh vX.Y.Z (stable SemVer)' >&2; exit 1
fi
[[ $(go env GOVERSION) == go1.27.5 ]] || { echo 'Go 1.27.5 required' >&2; exit 1; }
mkdir -p dist
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
for os in darwin windows; do
  for arch in arm64 amd64; do
    name="pqc-check_${version}_${os}_${arch}"
    mkdir -p "$stage/$name"
    bin=pqc-check
    [[ $os != windows ]] || bin=pqc-check.exe
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$stage/$name/$bin" .
    cp LICENSE THIRD_PARTY_NOTICES.md README.md README.pt-BR.md "$stage/$name/"
    (cd "$stage/$name" && zip -q "$OLDPWD/dist/$name.zip" ./*)
  done
done
(cd dist && shasum -a 256 "pqc-check_${version}_"*.zip > SHA256SUMS)
echo "Built $version in dist/"
