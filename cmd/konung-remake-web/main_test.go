package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	if _, err := handler("", fstest.MapFS{}); err == nil {
		t.Fatal("a build without konung.wasm was accepted")
	}
	site := fstest.MapFS{"konung.wasm": {Data: []byte("\x00asm")}, "wasm_exec.js": {Data: []byte("//glue")}}
	h, err := handler("192.168.1.20:7777", site)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	get := func(p string) (*http.Response, string) {
		t.Helper()
		resp, err := http.Get(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}
	if resp, body := get("/"); resp.StatusCode != 200 || !strings.Contains(body, "konungFS") {
		t.Errorf("/: %d", resp.StatusCode)
	}
	if resp, _ := get("/konung.wasm"); resp.Header.Get("Content-Type") != "application/wasm" {
		t.Errorf("wasm type %q", resp.Header.Get("Content-Type"))
	}
	if _, body := get("/config.json"); !strings.Contains(body, "192.168.1.20:7777") {
		t.Errorf("config.json: %q", body)
	}
	if resp, body := get("/manifest.txt"); resp.StatusCode != 200 || body != "" {
		t.Errorf("manifest.txt: %d %q", resp.StatusCode, body)
	}
	if _, body := get("/gamefiles.json"); !strings.Contains(body, "GRAPH.RES") {
		t.Errorf("gamefiles.json: %q", body)
	}
	for _, p := range []string{"/assets/Konung/GRAPH.RES", "/main.go", "/site/konung.wasm"} {
		if resp, _ := get(p); resp.StatusCode != 404 {
			t.Errorf("%s: %d, want 404", p, resp.StatusCode)
		}
	}
}
