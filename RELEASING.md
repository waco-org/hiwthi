# Releasing Hiwthi

1. **Move the pinned tools.** `scripts/check-pins.sh` compares the mise and uv
   versions Hiwthi downloads (`internal/fetch/pins.go`) with the vendors' latest
   releases and prints the new checksums. Where a pin is behind, update its
   version, URLs and checksums, then run the tests below.
2. **Tests.** `go test ./...`, and the integration tests in clean containers:
   `scripts/integration.sh` (needs podman; real downloads).
3. **CI green on `main`**, the integration job included.
4. **Tag and push**: `git tag -a vX.Y.Z -m "hiwthi X.Y.Z: …"`,
   `git push origin vX.Y.Z`. The release workflow tests, builds
   `hiwthi-X.Y.Z-linux-x86_64` and `-linux-aarch64` and `SHA256SUMS`, and
   publishes the GitHub release.
5. **Check the release**: download the files anonymously, `sha256sum -c
   SHA256SUMS`, `--version`. Releases below 0.1.0 are marked as pre-releases
   (`gh release edit vX.Y.Z --prerelease`).
6. **Tell Waco** when it should move its pin (`waco_org.waco.hiwthi`).
