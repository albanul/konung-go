//go:build !js

package gamefs

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestReadWriteFold(t *testing.T) {
	dir := t.TempDir()
	if err := WriteFile(filepath.Join(dir, "questr.RES"), []byte("q")); err != nil {
		t.Fatal(err)
	}
	if !Exists(filepath.Join(dir, "questr.RES")) || Exists(dir) || Exists(filepath.Join(dir, "x")) {
		t.Fatal("Exists is wrong")
	}
	data, err := ReadFileFold(dir, "QUESTR.RES")
	if err != nil || string(data) != "q" {
		t.Fatalf("ReadFileFold = %q, %v", data, err)
	}
	if _, err := ReadFileFold(dir, "MISSING.RES"); err == nil {
		t.Fatal("missing file read")
	}
}

func TestFoldRead(t *testing.T) {
	fallbackDir = func() string { return "" }
	dir := t.TempDir()
	if err := WriteFile(filepath.Join(dir, "Intr800r.res"), []byte("i")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "INTR800R.RES")
	data, err := ReadFile(p)
	if err != nil || string(data) != "i" || !Exists(p) {
		t.Fatalf("folded read = %q, %v", data, err)
	}
}

func TestWriteFallback(t *testing.T) {
	game, fb := t.TempDir(), t.TempDir()
	fallbackDir = func() string { return fb }
	osWrite = func(name string, data []byte, perm os.FileMode) error {
		if filepath.Dir(name) == game {
			return fs.ErrPermission
		}
		return os.WriteFile(name, data, perm)
	}
	defer func() { osWrite = os.WriteFile }()
	name := filepath.Join(game, "KONUNG.CFG")
	if err := os.WriteFile(name, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, _ := ReadFile(name); string(data) != "old" {
		t.Fatalf("original not read: %q", data)
	}
	if err := WriteFile(name, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if data, _ := ReadFile(name); string(data) != "new" {
		t.Fatalf("redirected copy not read: %q", data)
	}
	if data, _ := os.ReadFile(name); string(data) != "old" {
		t.Fatal("game folder file changed")
	}
}
