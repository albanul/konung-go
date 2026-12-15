package webgame

import (
	"embed"
	"os"
	"path/filepath"
)

// The page of the browser game: index.html (the folder picker and the start)
// and konungfs.js (file access, films, music). konung.wasm and wasm_exec.js
// come from the build.
//
//go:embed page/index.html page/konungfs.js
var pageFiles embed.FS

// PageFiles are the embedded page files' names.
var PageFiles = []string{"index.html", "konungfs.js"}

// Page returns an embedded page file.
func Page(name string) ([]byte, error) { return pageFiles.ReadFile("page/" + name) }

// WritePage writes the page files and gamefiles.json into dir.
func WritePage(dir string) error {
	for _, name := range PageFiles {
		data, err := Page(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "gamefiles.json"), GameFilesJSON(), 0o644)
}
