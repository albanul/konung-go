#!/usr/bin/env bash
# Build ready-to-run downloads for every system into dist/ (the GitHub
# release workflow runs this; it works locally too where Go is installed).
#
#   scripts/bundle.sh            all downloads
#   VERSION=v1.2 scripts/bundle.sh   names them ...-v1.2-<system>...
#
# Two kinds:
#   * the game: konung-<version>-<system>.zip/.tar.gz with the game, an empty
#     assets/Konung/ for the game files and README.txt;
#   * the server: konung-server-<version>-<system>.exe (Windows) or .tar.gz
#     (the program alone, which keeps its execute permission). It is put into
#     the original game's folder and started there.
# The game files themselves are never included (they belong to the game's
# rights holders): the player copies them in once.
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

# bundle <system> <goos> <goarch> <game: yes/no> (the game, when yes)
# server <system> <goos> <goarch>
bundle() {
	local name=$1 goos=$2 goarch=$3 game=$4
	local dir=$work/konung-$version-$name ext=""
	[[ $goos == windows ]] && ext=.exe
	say "Bundling $name ..."
	mkdir -p "$dir/assets/Konung"
	if [[ $game == yes ]]; then
		local ld="-s -w"
		[[ $goos == windows ]] && ld="-s -w -H=windowsgui" # no console window
		CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build -trimpath -ldflags="$ld" -o "$dir/konung$ext" ./cmd/konung
	fi
	cp scripts/bundle-README.txt "$dir/README.txt"
	cp scripts/bundle-assets-README.txt "$dir/assets/Konung/PUT-THE-GAME-FILES-HERE.txt"
	(
		cd "$work"
		if [[ $goos == linux ]]; then
			tar -czf "$dist/konung-$version-$name.tar.gz" "konung-$version-$name"
		else
			if command -v zip >/dev/null; then
				zip -qr "$dist/konung-$version-$name.zip" "konung-$version-$name"
			else # Python's zip keeps the programs' execute permission too
				python3 -m zipfile -c "$dist/konung-$version-$name.zip" "konung-$version-$name"
			fi
		fi
	)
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
bundle windows windows amd64 yes
bundle macos-apple-silicon darwin arm64 yes
bundle macos-intel darwin amd64 yes
bundle linux linux amd64 yes
bundle linux-arm64 linux arm64 yes
rm -rf "$work"
say "Bundles in dist/:"
ls -la "$dist"
