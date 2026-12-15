//go:build !js

package netplay

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// The server hands out the network version's client files and nothing else.
func TestServeClientFiles(t *testing.T) {
	disk := map[string][]byte{
		"MAPS.RES": []byte("maps"), "CLANS.CFG": []byte("clans"),
		"LAN.CFG": []byte("secret login"), "LANUSERS.DAT": []byte("accounts"),
	}
	s := startServer(t, ServerConfig{Name: "t", ClientFiles: func(name string) ([]byte, bool) {
		b, ok := disk[name]
		return b, ok
	}})
	addr := s.Addr().String()
	ctx := context.Background()

	idx, err := FetchClientIndex(ctx, addr)
	if err != nil || len(idx) != 2 {
		t.Fatalf("index = %v, %v; want MAPS.RES and CLANS.CFG", idx, err)
	}
	for _, f := range idx {
		b, err := FetchClientFile(ctx, addr, f)
		if err != nil || !bytes.Equal(b, disk[f.Name]) {
			t.Errorf("%s = %q, %v", f.Name, b, err)
		}
	}
	for _, name := range []string{"LAN.CFG", "LANUSERS.DAT", "HISCORES.DAT", "SERVER", "GAME.RES", "../LAN.CFG"} {
		resp, err := http.Get("http://" + addr + "/files/" + name)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK || strings.Contains(string(body), "secret") {
			t.Errorf("/files/%s served (%d)", name, resp.StatusCode)
		}
	}
	resp, _ := http.Get("http://" + addr + "/files")
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("no CORS header on /files")
	}
	resp.Body.Close()
	if _, err := FetchClientFile(ctx, addr, ClientFile{Name: "MAPS.RES", SHA256: "00"}); err == nil {
		t.Error("a wrong checksum was accepted")
	}
}
