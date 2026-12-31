#!/bin/bash
# Build the exact artifacts consumed by the PAC node installer and updater.
set -euo pipefail
cd "$(dirname "$0")/../.."
tag=${1:?Usage: fork.sh fork-v314.03.1}
version=${tag#fork-v}
case "$tag" in
    fork-v*.*.*) ;;
    *) echo "Expected fork-v<generation>.<build>.<revision>" >&2; exit 1 ;;
esac
case "$version" in
    *[!0-9.]*|*..*|.*|*.|*.*.*.*) echo "Invalid release version" >&2; exit 1 ;;
esac
go test -mod=readonly ./cmd/tsubasa-tun -run '^TestSite$'
out=dist/fork
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp LICENSE NOTICE "$tmp/"
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -mod=readonly -trimpath \
        -ldflags="-s -w -X github.com/AFK-in-RL/tsubasa/version.Version=$version-fork" \
        -o "$tmp/tsubasa-tun" ./cmd/tsubasa-tun
    tar czf "$out/tsubasa-tun-linux-$arch.tar.gz" -C "$tmp" tsubasa-tun LICENSE NOTICE
done
(cd "$out"; shasum -a 256 tsubasa-tun-linux-{amd64,arm64}.tar.gz > hashes.txt)
