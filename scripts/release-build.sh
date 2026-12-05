#!/bin/sh
# Build Hiwthi's release files into a directory:
#   hiwthi-X.Y.Z-linux-x86_64, hiwthi-X.Y.Z-linux-aarch64, SHA256SUMS
# Usage: scripts/release-build.sh X.Y.Z [OUTDIR]   (OUTDIR defaults to dist)
#
# File names use `uname -m` architectures, which are also what Waco uses
# (ansible_facts['architecture']). Static executables, no cgo.
set -eu

usage() { echo "usage: $0 X.Y.Z [OUTDIR]" >&2; exit 2; }
[ $# -ge 1 ] && [ $# -le 2 ] || usage
version=$1
out=${2:-dist}
echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || {
	echo "$0: version must be X.Y.Z, not $version" >&2
	exit 2
}

mkdir -p "$out"
if [ -n "$(ls -A "$out")" ]; then
	echo "$0: $out is not empty" >&2
	exit 1
fi

# GOOS/GOARCH  uname -m
targets="linux/amd64:x86_64 linux/arm64:aarch64"

for t in $targets; do
	goos=${t%%/*}
	rest=${t#*/}
	goarch=${rest%%:*}
	arch=${rest#*:}
	name="hiwthi-$version-$goos-$arch"
	echo "building $name"
	CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch \
		go build -trimpath -ldflags="-s -X main.version=$version" \
		-o "$out/$name" .
done

(cd "$out" && sha256sum hiwthi-* > SHA256SUMS && cat SHA256SUMS)
