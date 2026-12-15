package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Where the server finds things when it is not told. The intended setup is
// the server's file dropped into the original game's folder (the one with
// konung.exe and GAME.RES) and started there, by a double click or in a
// terminal:
//
//	<game folder>/konung-remake-server(.exe)
//	<game folder>/konung-remake-server.conf     the settings (written on the first run)
//	<game folder>/server-data/           accounts and progress (konung.db)
//	<game folder>/GAME.RES, MAPS.RES …   the game's own files
//
// When that folder cannot be written (Windows' Program Files) the data
// folder is konung-remake-server in the user's config folder instead.

// exampleConf is the settings file with every setting and its explanation;
// the first run writes it next to the program with the settings commented out.
//
//go:embed konung-remake-server.conf.example
var exampleConf string

// exeDir is the folder of the running program ("" if unknown).
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Dir(exe)
}

// hasWorld reports whether dir holds the LAN version's GAME.RES, the file
// that marks a game folder for the server (case-insensitive).
func hasWorld(dir string) bool {
	return dir != "" && findFile("GAME.RES", dir) != ""
}

// inGameFolder reports that the program sits in a game folder.
func inGameFolder() bool { return hasWorld(exeDir()) }

// findGameDir is where the game files are when -game is not given: the
// program's own folder, the working folder, or assets/Konung in the working
// folder, next to the program or in a folder above either ("" if none).
func findGameDir() string {
	var roots []string
	if d := exeDir(); hasWorld(d) {
		return d
	}
	cwd, _ := os.Getwd()
	if hasWorld(cwd) {
		return cwd
	}
	if cwd != "" {
		roots = append(roots, cwd)
	}
	if d := exeDir(); d != "" {
		roots = append(roots, d)
	}
	for _, root := range roots {
		for dir := root; ; dir = filepath.Dir(dir) {
			c := filepath.Join(dir, "assets", "Konung")
			if st, err := os.Stat(c); err == nil && st.IsDir() {
				return c
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	return ""
}

// findFile is name in the first of dirs that has it, its case ignored (the
// installed names differ: questr.RES); "" if none.
func findFile(name string, dirs ...string) string {
	for _, d := range dirs {
		if d == "" {
			continue
		}
		p := filepath.Join(d, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), name) {
				return filepath.Join(d, e.Name())
			}
		}
	}
	return ""
}

// writable makes dir if needed and reports whether files can be created in it.
func writable(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".write-test-*")
	if err != nil {
		return err
	}
	f.Close()
	return os.Remove(f.Name())
}

// resolveDataDir is the data folder: the one asked for (-data), else
// server-data next to the program when it sits in a game folder (or the
// user's config folder when that cannot be written), else the working
// folder as before. It exists and is writable when this returns.
func resolveDataDir(asked string) (string, error) {
	if asked != "" {
		return asked, writable(asked)
	}
	if !inGameFolder() {
		return ".", writable(".")
	}
	next := filepath.Join(exeDir(), "server-data")
	err := writable(next)
	if err == nil {
		return next, nil
	}
	cfg, cerr := os.UserConfigDir()
	if cerr != nil {
		return next, err
	}
	fallback := filepath.Join(cfg, "konung-remake-server")
	if ferr := writable(fallback); ferr != nil {
		return fallback, ferr
	}
	log.Printf("%s cannot be written (%v): accounts and settings are in %s", next, err, fallback)
	return fallback, nil
}

var settingLine = regexp.MustCompile(`^\s*[a-z_]+\s*=`)

// commentedExample is exampleConf with every setting line commented out, so
// a fresh file changes nothing (the SERVER file and the defaults still
// apply) until the host removes a "#".
func commentedExample() string {
	var b strings.Builder
	sc := bufio.NewScanner(strings.NewReader(exampleConf))
	for sc.Scan() {
		line := sc.Text()
		if settingLine.MatchString(line) {
			line = "# " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// seedConfig writes the settings file on the first run in a game folder:
// konung-remake-server.conf next to the program, or server.conf in dataDir when
// the program's folder cannot be written. It does nothing when a settings
// file already exists.
func seedConfig(dataDir string) {
	exe := exeDir()
	for _, p := range []string{filepath.Join(dataDir, "server.conf"), filepath.Join(exe, "konung-remake-server.conf")} {
		if _, err := os.Stat(p); err == nil {
			return
		}
	}
	for _, p := range []string{filepath.Join(exe, "konung-remake-server.conf"), filepath.Join(dataDir, "server.conf")} {
		if err := os.WriteFile(p, []byte(commentedExample()), 0o644); err == nil {
			log.Printf("settings file written: %s (edit it and start the server again)", p)
			return
		}
	}
}

// lanAddresses are this machine's IPv4 addresses on its networks (not
// loopback), what the players type to join.
func lanAddresses() []string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && n.IP.To4() != nil {
			out = append(out, n.IP.String())
		}
	}
	return out
}

// fatal prints err and ends the program. A double-clicked Windows program
// would close its window at once, so there it waits for Enter when it runs
// in a console.
func fatal(err error) {
	log.Print(err)
	if runtime.GOOS == "windows" {
		if st, serr := os.Stdin.Stat(); serr == nil && st.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprint(os.Stderr, "\nPress Enter to close this window.")
			bufio.NewReader(os.Stdin).ReadString('\n')
		}
	}
	os.Exit(1)
}
