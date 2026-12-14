package game

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"

	"konung1.5/internal/gamefs"
	"konung1.5/internal/resfmt"
)

// isGameFolder reports whether dir holds the game's GRAPH.RES (any case).
func isGameFolder(dir string) bool {
	return dir != "" && gamefs.Exists(filepath.Join(dir, "GRAPH.RES"))
}

// FindGameDir finds the game's folder: the program's own folder when it is
// the original game's (the intended setup: the program put next to
// konung.exe), else the working folder, else assets/Konung in the working
// folder, next to the program or in a folder above either (the repository).
// In the browser it is the page's assets/Konung.
func FindGameDir() (string, error) {
	const bad = "could not find the game files: put konung-remake into the original game's folder (the one with konung.exe and GRAPH.RES)"
	if runtime.GOOS == "js" {
		if gamefs.Exists("assets/Konung/GRAPH.RES") {
			return "assets/Konung", nil
		}
		return "", fmt.Errorf("assets/Konung is not served next to the page (see cmd/web-build)")
	}
	var exeDir string
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		exeDir = filepath.Dir(exe)
	}
	cwd, _ := os.Getwd()
	for _, d := range []string{exeDir, cwd} {
		if isGameFolder(d) {
			return d, nil
		}
	}
	roots := []string{cwd, exeDir}
	if _, sourceFile, _, ok := runtime.Caller(0); ok {
		roots = append(roots, filepath.Dir(sourceFile))
	}
	seen := make(map[string]bool)
	for _, root := range roots {
		if root == "" {
			continue
		}
		for dir := root; ; dir = filepath.Dir(dir) {
			if !seen[dir] {
				seen[dir] = true
				if c := filepath.Join(dir, "assets", "Konung"); isGameFolder(c) {
					return c, nil
				}
			}
			if parent := filepath.Dir(dir); parent == dir {
				break
			}
		}
	}
	return "", fmt.Errorf("%s", bad)
}

// FindGameResource finds a resource by its repository-relative path
// ("assets/Konung/GRAPH.RES"): the file's name inside the game's folder
// (FindGameDir), so every resource comes from one folder. In the browser the
// path is relative to the page.
func FindGameResource(resourceRelativePath string) (string, error) {
	if runtime.GOOS == "js" {
		if gamefs.Exists(resourceRelativePath) {
			return resourceRelativePath, nil
		}
		return "", fmt.Errorf("%s is not served next to the page (see cmd/web-build)", resourceRelativePath)
	}
	dir, err := FindGameDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(dir, filepath.Base(resourceRelativePath))
	if !gamefs.Exists(p) {
		return "", fmt.Errorf("%s is missing in %s", filepath.Base(resourceRelativePath), dir)
	}
	return p, nil
}

// loadType5File reads a Type 5 .RES file and decodes all its frames.
func loadType5File(name string) ([]*image.RGBA, error) {
	data, err := gamefs.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return resfmt.LoadType5Frames(bytes.NewReader(data))
}
