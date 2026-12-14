#!/usr/bin/env bash
# Build ready-to-run downloads for every system into dist/ (the GitHub
# release workflow runs this; it works locally too where Go is installed).
#
#   scripts/bundle.sh            all downloads
#   VERSION=v1.2 scripts/bundle.sh   names them ...-v1.2-<system>...
#
# Both are single files, put into the ORIGINAL game's folder (next to its
# konung.exe) and started there:
#   * the game: konung-remake-<version>-<system>.exe (Windows) or .tar.gz;
#   * the server: konung-server-<version>-<system>.exe (Windows) or .tar.gz.
# The .tar.gz holds the program alone, which keeps its execute permission.
# The original game's files are never included (they belong to its
# rights holders): the player already has them.
#
# Everything cross-compiles without a C compiler: Ebitengine and its sound
# library load the system's graphics and sound libraries at run time.
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$repo"
version=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}
dist=$repo/dist
work=$dist/work
rm -rf "$dist"
mkdir -p "$work"

say() { printf '%s\n' "$*"; }

# game <system> <goos> <goarch>: the game program alone.
game() {
	local name=$1 goos=$2 goarch=$3
	say "Game for $name ..."
	local ld="-s -w"
	[[ $goos == windows ]] && ld="-s -w -H=windowsgui" # no console window
	if [[ $goos == windows ]]; then
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="$ld" -o "$dist/konung-remake-$version-$name.exe" ./cmd/konung
	else
		local dir=$work/game-$name
		mkdir -p "$dir"
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="$ld" -o "$dir/konung-remake" ./cmd/konung
		tar -czf "$dist/konung-remake-$version-$name.tar.gz" -C "$dir" konung-remake
	fi
}

# server <system> <goos> <goarch>: the server program alone.
server() {
	local name=$1 goos=$2 goarch=$3
	say "Server for $name ..."
	if [[ $goos == windows ]]; then
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dist/konung-server-$version-$name.exe" ./cmd/konung-server
	else
		local dir=$work/server-$name
		mkdir -p "$dir"
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dir/konung-server" ./cmd/konung-server
		tar -czf "$dist/konung-server-$version-$name.tar.gz" -C "$dir" konung-server
	fi
}

server windows windows amd64
server macos-apple-silicon darwin arm64
server macos-intel darwin amd64
server linux linux amd64
server linux-arm64 linux arm64
game windows windows amd64
game macos-apple-silicon darwin arm64
game macos-intel darwin amd64
game linux linux amd64
game linux-arm64 linux arm64
rm -rf "$work"
say "Bundles in dist/:"
ls -la "$dist"
