//go:build !js

package game

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindGameDirWorkingFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "graph.res"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	got, err := FindGameDir()
	if err != nil {
		t.Fatal(err)
	}
	if real, _ := filepath.EvalSymlinks(got); real != func() string { r, _ := filepath.EvalSymlinks(dir); return r }() {
		t.Fatalf("FindGameDir = %s, want %s", got, dir)
	}
	p, err := FindGameResource("assets/Konung/GRAPH.RES")
	if err != nil || filepath.Dir(p) != got {
		t.Fatalf("FindGameResource = %s, %v", p, err)
	}
}
