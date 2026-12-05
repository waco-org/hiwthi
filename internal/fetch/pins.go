package fetch

// The versions this Hiwthi downloads where the system has none, with the
// checksums of their release files. Move them before each release:
// RELEASING.md, scripts/check-pins.sh.

// Mise is mise's static (musl) executable for Linux, the plain one for macOS.
var Mise = Tool{
	Name:    "mise",
	Version: "2026.12.3",
	Assets: map[string]Asset{
		"linux/amd64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.3/mise-v2026.12.3-linux-x64-musl",
			SHA256: "d5fb8e67b90dcb2554a949e211fd1d875e191d33f8cd3b772e07c18dbd01b9b1",
		},
		"linux/arm64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.3/mise-v2026.12.3-linux-arm64-musl",
			SHA256: "590b46a1cf5df193861be875e047cdc280a9381ee10a2cee5daf67b7c94bebb8",
		},
		"darwin/arm64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.3/mise-v2026.12.3-macos-arm64",
			SHA256: "ab31c418030fe7d384d7bdf78917e6acd63f130eb9129879dea2cbb394481dc2",
		},
	},
}
