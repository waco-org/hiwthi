#!/bin/sh
# Compare the tool versions pinned in internal/fetch/pins.go with the
# vendors' latest releases, before a Hiwthi release (RELEASING.md).
# Exits 1 if a pin is behind, and prints the checksum lines of the latest
# release files to copy into pins.go.
set -eu

cd "$(dirname "$0")/.."
pins=internal/fetch/pins.go
status=0

# pinned VAR: the Version of the Tool declared as var VAR in pins.go.
pinned() {
	sed -n "/^var $1 = Tool{/,/^}/s/.*Version: *\"\([^\"]*\)\".*/\1/p" "$pins"
}

# latest OWNER/REPO: the tag of the latest release, without a leading v.
latest() {
	curl -fsSL ${GITHUB_TOKEN:+-H "Authorization: Bearer $GITHUB_TOKEN"} \
		"https://api.github.com/repos/$1/releases/latest" |
		sed -n 's/.*"tag_name": *"v\{0,1\}\([^"]*\)".*/\1/p'
}

# check NAME VAR OWNER/REPO SUMS_URL GREP_PATTERN
# (%s in SUMS_URL and GREP_PATTERN stands for the latest version)
check() {
	have=$(pinned "$2")
	want=$(latest "$3")
	if [ "$have" = "$want" ]; then
		echo "$1: $have, up to date"
		return
	fi
	echo "$1: pinned $have, latest $want. Checksums of the files Hiwthi uses:"
	# shellcheck disable=SC2059 # $4 and $5 are formats, %s the version
	curl -fsSL "$(printf "$4" "$want")" | grep -E "$(printf "$5" "$want")" | sed 's/^/    /'
	status=1
}

check mise Mise jdx/mise \
	'https://github.com/jdx/mise/releases/download/v%s/SHASUMS256.txt' \
	'mise-v%s-(linux-x64-musl|linux-arm64-musl|macos-arm64)$'

check uv Uv astral-sh/uv \
	'https://github.com/astral-sh/uv/releases/download/%s/sha256.sum' \
	' \*?uv-(x86_64-unknown-linux-gnu|aarch64-unknown-linux-gnu|aarch64-apple-darwin)\.tar\.gz$'

exit $status
