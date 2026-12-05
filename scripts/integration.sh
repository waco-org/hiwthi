#!/bin/sh
# Run the integration tests in a clean container, where no mise or uv is
# installed, so that Hiwthi's downloads are exercised.
# Usage: scripts/integration.sh [IMAGE ...]
# Default images: Rocky Linux 9 and 10, Ubuntu 24.04, Fedora 45.
# Needs podman and Go on the host; the container needs no Go: hiwthi and the
# test binary are built here, statically, and mounted.
set -eu

cd "$(dirname "$0")/.."
[ $# -gt 0 ] || set -- \
	quay.io/rockylinux/rockylinux:9 \
	quay.io/rockylinux/rockylinux:10 \
	docker.io/library/ubuntu:24.04 \
	registry.fedoraproject.org/fedora:45

build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT
CGO_ENABLED=0 go build -o "$build/hiwthi" .
CGO_ENABLED=0 go test -c -tags integration -o "$build/hiwthi.test" .

# Ubuntu's image has no CA certificates; the others have what the tests use.
prepare='if command -v apt-get >/dev/null; then
    apt-get -qq update && apt-get -qq install -y ca-certificates >/dev/null
fi'

status=0
for image in "$@"; do
	echo "=== $image"
	podman run --rm -v "$build:/hiwthi:ro,Z" ${GITHUB_TOKEN:+-e GITHUB_TOKEN} \
		-e HIWTHI_BIN=/hiwthi/hiwthi -w /tmp "$image" \
		sh -c "$prepare
exec /hiwthi/hiwthi.test -test.run Integration -test.v" || status=1
done
exit $status
