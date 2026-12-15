package netplay

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strings"
	"sync"
)

// The network version's client files. A single-player install does not have
// them (the original network version is no longer sold), but every server
// has them, so a server hands them to the players who join: GET /files is
// the index, GET /files/<NAME> a file (both with CORS, like /info). The game
// keeps what it fetched in its cache (internal/game, lanfetch.go).

// ClientFileNames are the files a server serves, in the order the client
// fetches them. Nothing else is ever served: not LAN.CFG (a player's login),
// HISCORES.DAT, LANUSERS.DAT, SAVITEMS.DAT or SERVER.
var ClientFileNames = []string{
	"LAN_KONG.EXE", "ME800R.RES", "PLAY800R.RES", "NEW800R.RES",
	"INTO640R.RES", "MAPS.RES", "GAME.RES", "CLANS.CFG",
}

// ClientFile is an entry of the /files index.
type ClientFile struct {
	Name   string `json:"name"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
}

// isClientFile reports whether name (case-insensitive) is served.
func isClientFile(name string) (string, bool) {
	for _, n := range ClientFileNames {
		if strings.EqualFold(n, name) {
			return n, true
		}
	}
	return "", false
}

// clientFiles caches the served files' index (the files are read once).
type clientFiles struct {
	once  sync.Once
	index []ClientFile
	data  map[string][]byte
}

func (s *Server) loadClientFiles() *clientFiles {
	c := &s.files
	c.once.Do(func() {
		c.data = map[string][]byte{}
		if s.cfg.ClientFiles == nil {
			return
		}
		for _, n := range ClientFileNames {
			b, ok := s.cfg.ClientFiles(n)
			if !ok {
				continue
			}
			sum := sha256.Sum256(b)
			c.data[n] = b
			c.index = append(c.index, ClientFile{Name: n, Size: len(b), SHA256: hex.EncodeToString(sum[:])})
		}
	})
	return c
}

// serveFiles answers GET /files and GET /files/<NAME>; false when r is not
// a files request.
func (s *Server) serveFiles(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != "/files" && !strings.HasPrefix(r.URL.Path, "/files/") {
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	c := s.loadClientFiles()
	if r.URL.Path == "/files" {
		w.Header().Set("Content-Type", "application/json")
		idx := c.index
		if idx == nil {
			idx = []ClientFile{}
		}
		json.NewEncoder(w).Encode(idx)
		return true
	}
	name, ok := isClientFile(path.Base(r.URL.Path))
	data, have := c.data[name]
	if !ok || !have {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
	return true
}

// maxClientFile bounds one downloaded file (MAPS.RES is the largest, 3.9 MB).
const maxClientFile = 64 << 20

// FetchClientIndex asks the server at addr ("host:port", the game port) for
// the files it serves.
func FetchClientIndex(ctx context.Context, addr string) ([]ClientFile, error) {
	body, err := getBytes(ctx, filesURL(addr, ""), 1<<20)
	if err != nil {
		return nil, err
	}
	var idx []ClientFile
	if err := json.Unmarshal(body, &idx); err != nil {
		return nil, fmt.Errorf("%s: %w", addr, err)
	}
	return idx, nil
}

// FetchClientFile downloads one served file and checks it against the
// index entry.
func FetchClientFile(ctx context.Context, addr string, f ClientFile) ([]byte, error) {
	b, err := getBytes(ctx, filesURL(addr, f.Name), maxClientFile)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	if f.SHA256 != "" && hex.EncodeToString(sum[:]) != f.SHA256 {
		return nil, fmt.Errorf("%s: checksum differs", f.Name)
	}
	return b, nil
}

// filesURL is the /files address of name ("" = the index) on target.
func filesURL(target, name string) string {
	u := infoURL(target)
	u = strings.TrimSuffix(u, "/info") + "/files"
	if name != "" {
		u += "/" + name
	}
	return u
}
