//go:build !js

package gamefs

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The game writes its saves and settings (KONUNG.SAV, KONUNG.SA0–9,
// KONUNG.CFG, LAN.CFG, HISCORES.DAT) into the original game's folder, in the
// original's own formats. Only when that folder cannot be written (Windows'
// Program Files) they go to konung-remake in the user's config folder, which
// is then read first.

// osWrite is os.WriteFile; tests replace it to simulate a read-only folder.
var osWrite = os.WriteFile

// fallbackDir is the folder for files that cannot be written in place ("" if
// there is no user config folder). Tests replace it.
var fallbackDir = func() string {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cfg, "konung-remake")
}

var warnOnce sync.Once

// fold returns name, or the file in its folder whose name matches
// case-insensitively (installs differ: Intr800r.res, questr.RES; Linux is
// case-sensitive). It returns name when nothing matches.
func fold(name string) string {
	if _, err := os.Stat(name); err == nil {
		return name
	}
	dir, base := filepath.Split(name)
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return name
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), base) {
			return filepath.Join(dir, e.Name())
		}
	}
	return name
}

// redirected is the fallback copy of name, if one exists.
func redirected(name string) (string, bool) {
	fb := fallbackDir()
	if fb == "" {
		return "", false
	}
	p := filepath.Join(fb, filepath.Base(name))
	if info, err := os.Stat(p); err == nil && !info.IsDir() {
		return p, true
	}
	return "", false
}

func readFile(name string) ([]byte, error) {
	if p, ok := redirected(name); ok {
		return os.ReadFile(p)
	}
	return os.ReadFile(fold(name))
}

func writeFile(name string, data []byte) error {
	if p, ok := redirected(name); ok {
		// An earlier write was redirected: keep using that copy.
		return osWrite(p, data, 0o644)
	}
	err := osWrite(fold(name), data, 0o644)
	if errors.Is(err, fs.ErrNotExist) { // a new folder (the LAN files' cache)
		if os.MkdirAll(filepath.Dir(name), 0o755) == nil {
			err = osWrite(name, data, 0o644)
		}
	}
	if err == nil || !errors.Is(err, fs.ErrPermission) {
		return err
	}
	fb := fallbackDir()
	if fb == "" {
		return err
	}
	if merr := os.MkdirAll(fb, 0o755); merr != nil {
		return err
	}
	p := filepath.Join(fb, filepath.Base(name))
	if werr := osWrite(p, data, 0o644); werr != nil {
		return err
	}
	warnOnce.Do(func() {
		log.Printf("%s cannot be written: saves and settings are kept in %s", filepath.Dir(name), fb)
	})
	return nil
}

func exists(name string) bool {
	if _, ok := redirected(name); ok {
		return true
	}
	info, err := os.Stat(fold(name))
	return err == nil && !info.IsDir()
}

func readDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names, nil
}
