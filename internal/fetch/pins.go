package fetch

// The versions this Hiwthi downloads where the system has none, with the
// checksums of their release files. Move them before each release:
// RELEASING.md, scripts/check-pins.sh.

// Mise is mise's static (musl) executable for Linux, the plain one for macOS.
var Mise = Tool{
	Name:    "mise",
	Version: "2026.12.4",
	Assets: map[string]Asset{
		"linux/amd64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.4/mise-v2026.12.4-linux-x64-musl",
			SHA256: "52016c621e637018a57a2c04c8a750f889710fee81071f8ba196c2923bd5dad3",
		},
		"linux/arm64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.4/mise-v2026.12.4-linux-arm64-musl",
			SHA256: "e68f4fab0148fc8b9ac8dd8be91bd1a448b09baf8ce18b26817cd6d317376e4e",
		},
		"darwin/arm64": {
			URL:    "https://github.com/jdx/mise/releases/download/v2026.12.4/mise-v2026.12.4-macos-arm64",
			SHA256: "a59205557d94a9d43f334e5a336a69462df0e965ded1ee3bc9330f42fd92d54d",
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
