// Command konung-remake-web serves the browser version of the game over http: the
// page and konung.wasm, nothing else. It has no game files and no world:
// each player picks their original game folder in the page (the files stay
// in the browser), and the network game joins a konung-remake-server by its address.
//
//	konung-remake-web [-listen :8080] [-server 192.168.1.20:7777]
//
// The page and the program are embedded (scripts/bundle.sh builds konung.wasm
// into site/ first), so the program is one file. -server (or "server = …" in
// konung-remake-web.conf next to the program) is the network game's default server.
package main

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"konung1.5/internal/webgame"
)

// site holds konung.wasm and wasm_exec.js, put there by the build.
//
//go:embed all:site
var siteFS embed.FS

func main() {
	listen := flag.String("listen", ":8080", "address to serve on")
	server := flag.String("server", "", "the network game's default server, host:port (default: server in konung-remake-web.conf)")
	flag.Parse()
	if *server == "" {
		*server = confServer()
	}
	site, _ := fs.Sub(siteFS, "site")
	h, err := handler(*server, site)
	if err != nil {
		fatal(err)
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		fatal(err)
	}
	logAddresses(ln.Addr())
	if *server != "" {
		log.Printf("the network game's server: %s", *server)
	}
	fatal(http.Serve(ln, h))
}

// handler serves the page: the embedded page files, konung.wasm and
// wasm_exec.js from site/, an empty manifest.txt (no game files here),
// gamefiles.json and /config.json.
func handler(server string, site fs.FS) (http.Handler, error) {
	wasm, err := fs.ReadFile(site, "konung.wasm")
	if err != nil {
		return nil, fmt.Errorf("built without the game: build it with scripts/bundle.sh (konung.wasm is missing)")
	}
	exec, err := fs.ReadFile(site, "wasm_exec.js")
	if err != nil {
		return nil, fmt.Errorf("built without the game: wasm_exec.js is missing")
	}
	config, _ := json.Marshal(struct {
		Server string `json:"server"`
	}{server})
	static := map[string]struct {
		data []byte
		typ  string
	}{
		"konung.wasm":    {wasm, "application/wasm"},
		"wasm_exec.js":   {exec, "text/javascript"},
		"manifest.txt":   {nil, "text/plain"},
		"gamefiles.json": {webgame.GameFilesJSON(), "application/json"},
		"config.json":    {config, "application/json"},
	}
	for _, name := range webgame.PageFiles {
		data, err := webgame.Page(name)
		if err != nil {
			return nil, err
		}
		typ := "text/html; charset=utf-8"
		if strings.HasSuffix(name, ".js") {
			typ = "text/javascript"
		}
		static[name] = struct {
			data []byte
			typ  string
		}{data, typ}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		f, ok := static[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", f.typ)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(f.data))
	}), nil
}

// confServer reads "server = host:port" from konung-remake-web.conf next to the
// program or in the working folder ("" if none).
func confServer() string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, ".")
	for _, d := range dirs {
		f, err := os.Open(filepath.Join(d, "konung-remake-web.conf"))
		if err != nil {
			continue
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if k, v, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") && strings.TrimSpace(k) == "server" {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// logAddresses prints the addresses to open in a browser.
func logAddresses(addr net.Addr) {
	_, port, _ := net.SplitHostPort(addr.String())
	log.Printf("the game is at:")
	log.Printf("  http://localhost:%s", port)
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
				log.Printf("  http://%s:%s   (other computers on the network)", n.IP, port)
			}
		}
	}
}

// fatal prints err and ends the program; a double-clicked Windows program
// would close its window at once, so it waits for Enter there.
func fatal(err error) {
	log.Print(err)
	if st, serr := os.Stdin.Stat(); serr == nil && st.Mode()&os.ModeCharDevice != 0 {
		fmt.Fprint(os.Stderr, "\nPress Enter to close this window.")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
	os.Exit(1)
}
