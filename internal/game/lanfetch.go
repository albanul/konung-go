package game

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"konung1.5/internal/gamefs"
	"konung1.5/internal/gamestate"
	"konung1.5/internal/netplay"
	"konung1.5/internal/resfmt"
)

// The network version's client files (LAN_KONG.EXE, ME800R.RES …) are not in
// a single-player install, and the original network version is no longer
// sold. A server has them and hands them to the players who join
// (netplay.ClientFileNames, GET /files); the game keeps what it fetched in a
// cache folder and uses it as the LAN files' folder. A game folder that has
// the files itself is used as it is (lanFilesDir).

// lanRequired are the files the LAN screens cannot start without; the others
// (NEW800R.RES for «Новый герой», INTO640R.RES for the map window, CLANS.CFG)
// are optional.
var lanRequired = []string{"LAN_KONG.EXE", "ME800R.RES", "PLAY800R.RES", "MAPS.RES", "GAME.RES"}

// lanCacheDir is where the files fetched from a server are kept: in the
// user's config folder, in the browser a folder of the saves' store.
func lanCacheDir(gameDir string) string {
	if runtime.GOOS == "js" {
		return "konung-lan"
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		return filepath.Join(cfg, "konung-remake", "lan")
	}
	return filepath.Join(gameDir, "lan-files")
}

// hasLANFiles reports whether dir holds the files the LAN screens need.
func hasLANFiles(dir string) bool {
	for _, n := range lanRequired {
		if !gamefs.Exists(filepath.Join(dir, n)) {
			return false
		}
	}
	return true
}

// lanFilesDir is the folder with the LAN files: the game folder when it has
// them, else the cache when it has them; "" if neither.
func lanFilesDir(gameDir string) string {
	if hasLANFiles(gameDir) {
		return gameDir
	}
	if c := lanCacheDir(gameDir); hasLANFiles(c) {
		return c
	}
	return ""
}

const (
	fetchSearching = iota // looking for servers
	fetchList             // servers found (or none), the address field is open
	fetchLoading          // downloading from a server
)

// lanFetch is the «Сетевая игра» screen of a player without the LAN files:
// it finds servers, takes the files from the chosen one and goes on to the
// LAN screens (done).
type lanFetch struct {
	font *gameFont
	bg   *ebiten.Image
	dir  string // the cache folder
	done func() // the files are in dir: build the LAN screens

	results     chan func()
	state       int
	discovering bool
	autoTried   bool // one found server was chosen at once, once per search
	found       []netplay.Found
	addr        gamestate.TextField
	msg         string
	ctx         context.Context
	cancel      context.CancelFunc
}

func newLANFetch(font *gameFont, bg *ebiten.Image, dir string, done func()) *lanFetch {
	return &lanFetch{font: font, bg: bg, dir: dir, done: done,
		results: make(chan func(), 16), addr: gamestate.TextField{Max: gamestate.FieldAddress}}
}

const (
	fetchTitleY = 150
	fetchRowY   = 235
	fetchRowH   = 22
	fetchMaxRow = 8
	fetchX      = 140
	fetchW      = 520
)

// open starts the search for servers.
func (f *lanFetch) open() {
	f.state, f.autoTried, f.found = fetchSearching, false, nil
	f.msg = "Поиск серверов..."
	f.discover("")
}

// discover looks for servers on the network, plus address if one is typed.
func (f *lanFetch) discover(address string) {
	if f.discovering {
		return
	}
	f.discovering = true
	f.state = fetchSearching
	go func() {
		var targets []string
		for _, b := range netplay.BroadcastAddrs() {
			targets = append(targets, net.JoinHostPort(b, strconv.Itoa(netplay.DefaultPort)))
		}
		if address != "" {
			if _, _, err := net.SplitHostPort(address); err != nil {
				address = net.JoinHostPort(address, strconv.Itoa(netplay.DefaultPort))
			}
			targets = append(targets, address)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		found, _ := netplay.Discover(ctx, targets)
		f.results <- func() {
			f.discovering = false
			f.found = found
			f.state = fetchList
			switch {
			case len(found) == 0:
				f.msg = "Серверов не найдено. Введите адрес сервера и нажмите Enter."
			case len(found) == 1 && (address != "" || !f.autoTried):
				f.autoTried = true
				f.download(found[0].Addr)
			default:
				f.msg = "Выберите сервер."
			}
		}
	}()
}

// download takes the files from the server at addr into the cache.
func (f *lanFetch) download(addr string) {
	f.state = fetchLoading
	f.msg = "Загрузка файлов сетевой версии с сервера " + addr + "..."
	f.ctx, f.cancel = context.WithTimeout(context.Background(), 3*time.Minute)
	ctx := f.ctx
	progress := func(n, total int) {
		f.results <- func() {
			if f.state == fetchLoading {
				f.msg = fmt.Sprintf("Загрузка файлов с сервера %s: %d из %d", addr, n, total)
			}
		}
	}
	fail := func(err error) {
		f.results <- func() {
			f.state = fetchList
			f.msg = "Ошибка: " + err.Error()
		}
	}
	go func() {
		idx, err := netplay.FetchClientIndex(ctx, addr)
		if err != nil {
			fail(err)
			return
		}
		have := map[string]netplay.ClientFile{}
		for _, cf := range idx {
			have[cf.Name] = cf
		}
		for _, n := range lanRequired {
			if _, ok := have[n]; !ok {
				fail(fmt.Errorf("на сервере нет файла %s (нужна сетевая версия)", n))
				return
			}
		}
		// Everything is fetched before anything is written: no half set.
		files := map[string][]byte{}
		for i, cf := range idx {
			progress(i, len(idx))
			b, err := netplay.FetchClientFile(ctx, addr, cf)
			if err != nil {
				fail(err)
				return
			}
			files[cf.Name] = b
		}
		for name, b := range files {
			if err := gamefs.WriteFile(filepath.Join(f.dir, name), b); err != nil {
				fail(err)
				return
			}
		}
		f.results <- func() {
			if ctx.Err() == nil { // not left meanwhile
				f.done()
			}
		}
	}()
}

// escape handles Escape and reports that the screen is left; while loading
// it only stops the download.
func (f *lanFetch) escape() bool {
	if f.state == fetchLoading {
		f.cancel()
		f.state = fetchList
		f.msg = "Загрузка отменена."
		return false
	}
	return true
}

// update runs one frame: results, the address field, a click on a server.
func (f *lanFetch) update() {
	for more := true; more; {
		select {
		case fn := <-f.results:
			fn()
		default:
			more = false
		}
	}
	if f.state == fetchLoading {
		return
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		if c, ok := resfmt.RuneToCP866(r); ok {
			f.addr.Type(c, f.font.font.Width, fetchW)
		}
	}
	if repeatKey(ebiten.KeyBackspace) {
		f.addr.Backspace()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		f.discover(string(f.addr.Text))
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		for i := range f.found {
			if i >= fetchMaxRow {
				break
			}
			if mx >= fetchX && mx < fetchX+fetchW && my >= fetchRowY+i*fetchRowH && my < fetchRowY+(i+1)*fetchRowH {
				f.download(f.found[i].Addr)
				return
			}
		}
	}
}

// draw shows the screen on the menu's background.
func (f *lanFetch) draw(screen *ebiten.Image) {
	screen.DrawImage(f.bg, nil)
	f.font.drawLine(screen, cp866("Сетевая игра"), fetchX, fetchTitleY)
	f.font.drawWrapped(screen, cp866("Для сетевой игры нужны файлы сетевой версии. Они берутся с сервера, к которому вы подключаетесь."), fetchX, fetchTitleY+25, fetchW)
	mx, my := ebiten.CursorPosition()
	for i, s := range f.found {
		if i >= fetchMaxRow {
			break
		}
		y := fetchRowY + i*fetchRowH
		line := fmt.Sprintf("%s  %s  (%d/%d)", s.Session.Name, s.Addr, len(s.Session.Players), s.Session.MaxPlayers)
		if f.state != fetchLoading && mx >= fetchX && mx < fetchX+fetchW && my >= y && my < y+fetchRowH {
			line = "> " + line
		}
		f.font.drawLine(screen, cp866(line), fetchX, y)
	}
	y := fetchRowY + fetchMaxRow*fetchRowH + 10
	f.font.drawWrapped(screen, cp866(f.msg), fetchX, y, fetchW)
	if f.state != fetchLoading {
		cursor := ""
		if time.Now().UnixMilli()/500%2 == 0 {
			cursor = "_"
		}
		f.font.drawLine(screen, append(cp866("Адрес: "), append(append([]byte(nil), f.addr.Text...), cursor...)...), fetchX, y+60)
	}
}
