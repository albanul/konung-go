//go:build !js

package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"konung1.5/internal/netplay"
)

// A player whose folder has no network version takes the files from a
// server into the cache, and the LAN screens build from the cache.
func TestLANFetchFromServer(t *testing.T) {
	const src = "../../assets/Konung/"
	a, err := loadSceneAssets(src+"GRAPH.RES", src+"OBJECTS.RES", src, src+"konung.exe", src+"Intr800r.res")
	if err != nil || !hasLANFiles(src) {
		t.Skip("assets or LAN files missing")
	}
	srv, err := netplay.Listen("127.0.0.1:0", netplay.ServerConfig{Name: "t", ClientFiles: func(name string) ([]byte, bool) {
		b, err := os.ReadFile(src + name)
		return b, err == nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// A single-player folder: no LAN files in it.
	game := t.TempDir()
	if lanFilesDir(game) != "" && lanFilesDir(game) == game {
		t.Fatal("an empty folder has LAN files")
	}
	cache := t.TempDir()
	done := false
	f := newLANFetch(a.largeFont, nil, cache, func() { done = true })
	f.download(srv.Addr().String())
	for deadline := time.Now().Add(30 * time.Second); !done && time.Now().Before(deadline); {
		select {
		case fn := <-f.results:
			fn()
		case <-time.After(50 * time.Millisecond):
		}
	}
	if !done {
		t.Fatalf("not done: %s", f.msg)
	}
	if !hasLANFiles(cache) {
		t.Fatal("the cache lacks the LAN files")
	}
	for _, n := range []string{"LAN.CFG", "LANUSERS.DAT", "HISCORES.DAT"} {
		if _, err := os.Stat(filepath.Join(cache, n)); err == nil {
			t.Errorf("%s cached", n)
		}
	}
	if _, err := newLANUI(game, cache, a, filepath.Join(cache, "ME800R.RES"), filepath.Join(cache, "PLAY800R.RES"), ""); err != nil {
		t.Fatalf("LAN screens from the cache: %v", err)
	}
}
