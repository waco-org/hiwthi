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

// Uv is uv's archive for glibc Linux and for macOS, from which Hiwthi takes
// the uv executable (not uvx: uv tool run does the same).
var Uv = Tool{
	Name:    "uv",
	Version: "0.13.13",
	Assets: map[string]Asset{
		"linux/amd64": {
			URL:    "https://github.com/astral-sh/uv/releases/download/0.13.13/uv-x86_64-unknown-linux-gnu.tar.gz",
			SHA256: "f5721ccf97321af0b405ca7d615a830a332848e3dfb293bcd93e95c829ab37a9",
			Member: "uv-x86_64-unknown-linux-gnu/uv",
		},
		"linux/arm64": {
			URL:    "https://github.com/astral-sh/uv/releases/download/0.13.13/uv-aarch64-unknown-linux-gnu.tar.gz",
			SHA256: "0fde2c32458c8679c6abfd391a99a3c313527d777859ac2331aa9882bff0aa9e",
			Member: "uv-aarch64-unknown-linux-gnu/uv",
		},
		"darwin/arm64": {
			URL:    "https://github.com/astral-sh/uv/releases/download/0.13.13/uv-aarch64-apple-darwin.tar.gz",
			SHA256: "9e859ab62a9ad9a37ad8f33bb6982fd1529f1d6cd166355b77eb30fec703a5e5",
			Member: "uv-aarch64-apple-darwin/uv",
		},
	},
}
