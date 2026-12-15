// Command web-build builds the browser (WebAssembly) version of the game into
// a static directory and optionally serves it:
//
//	go run ./cmd/web-build                   # -> output/web
//	go run ./cmd/web-build -serve :8080      # build, then serve http://localhost:8080
//	go run ./cmd/web-build -public           # the page only; players pick their game folder
//	web-build -build=false -serve 8080       # serve an earlier build (no Go needed)
//	web-build                                # without Go on PATH: the same, on :8080
//
// The directory holds index.html, konungfs.js, wasm_exec.js, konung.wasm, the
// game files the port reads (copied from -assets to assets/Konung/, hard
// linked when possible) and manifest.txt listing them (internal/gamefs).
// Settings and saves written in the browser live in its IndexedDB.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"konung1.5/internal/webgame"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	out := flag.String("out", "output/web", "output directory")
	assets := flag.String("assets", "assets/Konung", "game directory")
	public := flag.Bool("public", false, "build the page only, with no game files: the player picks the original game's folder in the browser")
	serve := flag.String("serve", "", "after building, serve the output on this address or port (e.g. :8080 or 8080)")
	doBuild := flag.Bool("build", true, "build before serving; -build=false serves an earlier build without the Go toolchain (the default when Go is not on PATH)")
	flag.Parse()

	buildSet := false
	flag.Visit(func(f *flag.Flag) { buildSet = buildSet || f.Name == "build" })
	if _, err := exec.LookPath("go"); err != nil && !buildSet {
		// A host without Go can only serve an earlier build.
		*doBuild = false
		if *serve == "" {
			*serve = ":8080"
		}
		log.Printf("go not found: serving the earlier build in %s", *out)
	}

	if *doBuild {
		if err := build(*out, *assets, *public); err != nil {
			log.Fatal(err)
		}
	} else if _, err := os.Stat(filepath.Join(*out, "konung.wasm")); err != nil {
		log.Fatalf("no earlier build in %s (build it where Go is installed): %v", *out, err)
	}
	if *serve == "" {
		return
	}
	addr := *serve
	if !strings.Contains(addr, ":") {
		addr = ":" + addr
	}
	log.Printf("serving %s on http://localhost%s", *out, addr)
	log.Fatal(http.ListenAndServe(addr, noCache(webHandler(*out))))
}

func build(out, assets string, public bool) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(out, "konung.wasm"), "./cmd/konung")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build: %w", err)
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return fmt.Errorf("go env GOROOT: %w", err)
	}
	if err := copyFile(filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js"), filepath.Join(out, "wasm_exec.js")); err != nil {
		return err
	}
	if err := webgame.WritePage(out); err != nil {
		return err
	}
	if public {
		// No game files: an empty manifest makes the page ask for the folder.
		if err := os.RemoveAll(filepath.Join(out, "assets")); err != nil {
			return err
		}
		log.Printf("built %s: the page only (the player picks the game folder)", out)
		return os.WriteFile(filepath.Join(out, webgame.ManifestFile), nil, 0o644)
	}
	_, lookErr := exec.LookPath("ffmpeg")
	haveFFmpeg := lookErr == nil
	if !haveFFmpeg {
		log.Print("ffmpeg not found: serving the films as .ivf/.ogg, which the browser build decodes in Go (very slowly)")
	}
	// assets/Konung/ under out, as FindGameResource looks it up.
	dst := filepath.Join(out, "assets", "Konung")
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	var manifest []string
	var total int64
	err = filepath.WalkDir(assets, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(assets, p)
		rel = filepath.ToSlash(rel)
		if !webgame.GameFile.MatchString(rel) || (haveFFmpeg && isFilmPart(rel)) {
			return nil
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		info, _ := d.Info()
		os.Remove(target) // a rebuild replaces the old file
		// A hard link shares the original's permissions: link only files
		// everyone may read (the server's container reads them as another
		// user); copy the others readable, leaving the originals as they are.
		if info.Mode().Perm()&0o004 == 0 || os.Link(p, target) != nil {
			if err := copyFile(p, target); err != nil {
				return err
			}
			if err := os.Chmod(target, 0o644); err != nil {
				return err
			}
		}
		total += info.Size()
		manifest = append(manifest, path.Join("assets/Konung", rel))
		return nil
	})
	if err != nil {
		return err
	}
	if len(manifest) == 0 {
		return fmt.Errorf("no game files found in %s", assets)
	}
	films, err := remuxFilms(assets, dst)
	if err != nil {
		return err
	}
	manifest = append(manifest, films...)
	sort.Strings(manifest)
	if err := os.WriteFile(filepath.Join(out, webgame.ManifestFile), []byte(strings.Join(manifest, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	log.Printf("built %s: %d game files (%.0f MB)", out, len(manifest), float64(total)/1e6)
	return nil
}

// webHandler serves out, but the page files from this binary's embedded
// copies: a host binary then serves its own page over an earlier build
// without writing into out (which the container may own).
func webHandler(out string) http.Handler {
	files := http.FileServer(http.Dir(out))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		if name == "index.html" || name == "konungfs.js" {
			data, _ := webgame.Page(name)
			http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
			return
		}
		if name == "gamefiles.json" {
			http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(webgame.GameFilesJSON()))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func isFilmPart(rel string) bool {
	ext := strings.ToLower(path.Ext(rel))
	return strings.HasPrefix(strings.ToLower(rel), "video/") && (ext == ".ivf" || ext == ".ogg")
}

// remuxFilms writes Video/<name>.webm for every converted film (<name>.ivf
// AV1 + <name>.ogg Vorbis from cmd/video-convert) without re-encoding; the
// browser plays it in a <video> element (internal/game/film_js.go). It
// returns the manifest entries; without ffmpeg none.
func remuxFilms(assets, dst string) ([]string, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, nil
	}
	ivfs, _ := filepath.Glob(filepath.Join(assets, "Video", "*.ivf"))
	var out []string
	for _, ivf := range ivfs {
		base := strings.TrimSuffix(filepath.Base(ivf), filepath.Ext(ivf))
		name := strings.ToLower(base) + ".webm"
		args := []string{"-v", "error", "-y", "-i", ivf}
		if ogg := strings.TrimSuffix(ivf, filepath.Ext(ivf)) + ".ogg"; fileExists(ogg) {
			args = append(args, "-i", ogg, "-map", "0:v", "-map", "1:a")
		}
		target := filepath.Join(dst, "Video", name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		cmd := exec.Command("ffmpeg", append(args, "-c", "copy", target)...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("ffmpeg %s: %w", ivf, err)
		}
		out = append(out, "assets/Konung/Video/"+name)
	}
	return out, nil
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(o, in); err != nil {
		o.Close()
		return err
	}
	return o.Close()
}

// noCache makes the browser revalidate, so a rebuilt konung.wasm is picked up.
func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}
