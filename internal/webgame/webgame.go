// Package webgame names the game files the browser build of the game
// ships (cmd/web-build's output: index.html, konungfs.js, wasm_exec.js,
// konung.wasm, manifest.txt and assets/Konung/<name>). The page reads
// manifest.txt (the game files there are) and fetches each file as
// assets/Konung/<name> next to itself (internal/gamefs, js.go).
package webgame

import (
	"encoding/json"
	"regexp"
	"strings"
)

// GameFile matches the files the port reads from the game directory
// (case-insensitive, relative slash paths); everything else (DLLs, other
// executables, the original .flm films, 640×480 resources) is left out. The
// LAN client's files are in (LAN_KONG.EXE's tables, its screens, MAPS.RES,
// GAME.RES, the map window's INTO640R.RES, CLANS.CFG); LAN.CFG (the
// player's login, with a saved password) and HISCORES.DAT (other players'
// names) are never served: the browser writes its own (IndexedDB).
var GameFile = regexp.MustCompile(`(?i)^(` +
	`konung\.exe|lan_kong\.exe|clans\.cfg|` +
	`(graph|objects|lights|flames|sounds|musics|intr800r|menu800r|newh800r|save800r|questr)\.res|` +
	`(me800r|play800r|new800r|maps|game|into640r)\.res|` +
	`(konung|lights|game)\.\d+|konung\.(cfg|sav|sa\d)|` +
	`video/[^/]+\.(ivf|ogg)` + // the converted films (web-build remuxes them to .webm when it can)
	`)$`)

// ManifestFile is the page's list of game files (internal/gamefs).
const ManifestFile = "manifest.txt"

// RequiredFiles are the game files the browser needs the player's folder to
// have (the picker names the missing ones): what internal/game loads at
// start-up.
var RequiredFiles = []string{
	"konung.exe", "GRAPH.RES", "OBJECTS.RES", "MENU800R.RES", "Intr800r.res",
	"NEWH800R.RES", "SAVE800R.RES", "KONUNG.1", "GAME.0",
}

// GameFilesJSON is the page's gamefiles.json: the file-name pattern the
// picker keeps (GameFile as a JavaScript regular expression, case-insensitive)
// and the required files.
func GameFilesJSON() []byte {
	b, _ := json.Marshal(struct {
		Pattern  string   `json:"pattern"`
		Required []string `json:"required"`
	}{strings.TrimPrefix(GameFile.String(), "(?i)"), RequiredFiles})
	return b
}
