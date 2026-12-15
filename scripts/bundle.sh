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
#   * the server: konung-remake-server-<version>-<system>.exe (Windows) or .tar.gz;
#   * the browser game's web host: konung-remake-web-<version>-<system>(.exe/.tar.gz),
#     which serves the page and konung.wasm over http (no game files: each
#     player picks their original folder in the page).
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
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dist/konung-remake-server-$version-$name.exe" ./cmd/konung-remake-server
	else
		local dir=$work/server-$name
		mkdir -p "$dir"
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dir/konung-remake-server" ./cmd/konung-remake-server
		tar -czf "$dist/konung-remake-server-$version-$name.tar.gz" -C "$dir" konung-remake-server
	fi
}

# web <system> <goos> <goarch>: the web host with the page's wasm embedded.
web() {
	local name=$1 goos=$2 goarch=$3
	say "Web host for $name ..."
	if [[ $goos == windows ]]; then
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dist/konung-remake-web-$version-$name.exe" ./cmd/konung-remake-web
	else
		local dir=$work/web-$name
		mkdir -p "$dir"
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="-s -w" -o "$dir/konung-remake-web" ./cmd/konung-remake-web
		tar -czf "$dist/konung-remake-web-$version-$name.tar.gz" -C "$dir" konung-remake-web
	fi
}

# The page's program and glue go into cmd/konung-remake-web/site/ (embedded).
say "Building konung.wasm ..."
site=$repo/cmd/konung-remake-web/site
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$site/konung.wasm" ./cmd/konung
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$site/wasm_exec.js" 2>/dev/null ||
	cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" "$site/wasm_exec.js"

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
web windows windows amd64
web macos-apple-silicon darwin arm64
web macos-intel darwin amd64
web linux linux amd64
web linux-arm64 linux arm64
rm -f "$site/konung.wasm" "$site/wasm_exec.js"
rm -rf "$work"
say "Bundles in dist/:"
ls -la "$dist"
