# Browser (WebAssembly) build

The game runs in a browser as `GOOS=js GOARCH=wasm`. The game code is the same as the desktop build; only file access differs.

## Two ways to host it

**`konung-remake-web` (the normal way).** One file, like the server: it serves the page and `konung.wasm` over http and nothing else. It has no game files and no world.

```bash
konung-remake-web [-listen :8080] [-server 192.168.1.20:7777]
```

* It logs the addresses to open (`http://<ip>:8080`). Players open one in a browser.
* The page asks the player to **pick the original game's folder** once (`<input type="file" webkitdirectory>`). The allowed files are copied into the browser (IndexedDB store `game`, as Blobs under `assets/Konung/<name>`) and nothing is uploaded. «Сменить папку» forgets them. `navigator.storage.persist()` asks the browser not to evict them.
* The folder's `KONUNG.CFG`, `KONUNG.SAV` and `KONUNG.SA0–9` are imported into the saves store (`files`) only when the browser has none yet, so the player continues from the original's saves.
* `-server` (or `server = host:port` in `konung-remake-web.conf` next to the program) is the network game's default server: `/config.json` gives it to the page (`globalThis.konungConfig`), and `netplay.defaultTargets` adds it to the browser's server search. The page's own host on the game port is tried too.
* The program embeds the page (`internal/webgame/page/`), `konung.wasm` and `wasm_exec.js` (`cmd/konung-remake-web/site/`, filled by `scripts/bundle.sh`; a build without them says so). Test: `cmd/konung-remake-web` `TestHandler` (the page, `application/wasm`, `/config.json`, an empty `manifest.txt`, no game files).
* The page is `http://`, so it may open the server's `ws://`. A public `https://` page would need a server with TLS (not done).

**`cmd/web-build` (development).** Builds a folder with the page, `konung.wasm` and, unless `-public`, the game files copied from `-assets`:

```bash
$C go run ./cmd/web-build                  # -> output/web, with assets/Konung copied in
$C go run ./cmd/web-build -public          # the page only, as konung-remake-web serves it
$C go run ./cmd/web-build -serve :8080     # build, then serve http://localhost:8080
./web-build -build=false -serve 8080       # host without Go: serve an earlier build
```

A non-empty `manifest.txt` (the copied files) makes the page skip the folder picker.

| File | Content |
|---|---|
| `index.html`, `konungfs.js`, `gamefiles.json` | Page, file shim and the picker's allowlist (`webgame.GameFilesJSON`: `GameFile` as a regular expression, and `RequiredFiles`); embedded from `internal/webgame` |
| `wasm_exec.js` | Go's JS runtime glue, copied from `$GOROOT/lib/wasm` |
| `konung.wasm` | `./cmd/konung` (~25 MB, `-ldflags=-s -w`) |
| `assets/Konung/…` | Game files (not with `-public`), hard-linked or copied from `-assets`. The allowlist is `webgame.GameFile`. About 125 MB. |
| `manifest.txt` | The served game files, one path per line (empty with `-public`) |

## File access (`internal/gamefs`)

All game-file I/O in `internal/game` goes through `gamefs` (`ReadFile`, `WriteFile`, `Exists`, `ReadDir`, `ReadFileFold`).

* **Native** (`os.go`): the OS file system.
* **Browser** (`js.go`):
  * On first use it fetches `manifest.txt`, lists the picked game files (`konungFS.gameNames`) and loads the stored files from IndexedDB (`konungFS.load`).
  * Reads return a stored (written) file first, then a picked game file (`konungFS.readGame`, matched case-insensitively), then a file listed in the manifest fetched relative to the page (`konungFS.fetch`). Anything else is `fs.ErrNotExist` and costs no request.
  * Writes (`KONUNG.CFG`, `KONUNG.SAV`, `KONUNG.SA<i>`) go to IndexedDB (database `konung`, store `files`, key = path). They therefore persist per browser and origin.
  * Without IndexedDB (some private modes), writes last only for the session.
* Fetches block the calling goroutine on a promise. This is safe because Ebitengine runs `Update` in a goroutine, not in a JS callback. On a map change the game waits for `KONUNG.N` and `LIGHTS.N`; a film waits for its `.ivf`/`.ogg`.
* `FindGameResource` returns the page-relative path when the manifest lists it.

## Network game

The LAN client works in the browser; the dedicated server (`cmd/konung-remake-server`, [LAN version](konung_lan.md)) takes browsers (WebSocket) and desktop games (TCP) on the same port.

* **Transport.** A browser cannot open TCP or UDP, so `netplay` connects over **WebSocket** (`github.com/coder/websocket`, which uses the browser's `WebSocket` in WASM). The JSON lines are the same, one per text message (`websocket.NetConn`).
  * Client: `dialServer` in `internal/netplay/dial_js.go` dials `ws://host:port/`, or `wss://` when the page came over HTTPS (browsers refuse `ws://` there). The desktop build keeps TCP (`dial.go`; a `ws://` address works there too, for tests).
  * Server (`internal/netplay/websocket.go`): the game port's listener reads each new connection's first bytes (`sniff`). An HTTP request (`GET`, `HEAD`, `OPTIONS`) goes to a small web server; anything else is the JSON-line protocol as before. A connection silent for the join timeout is the JSON protocol too, so its own timeout answers it. The web server answers **`GET /info`** with the `SessionInfo` (with `Access-Control-Allow-Origin: *`) and upgrades any other request to the WebSocket session. Any origin may connect (a LAN game has no origin to trust).
* **The server does not serve the page.** `konung-remake-server` answers `/info`, the WebSocket session and the desktop game's TCP; any other web request is `404` (test: `netplay` `TestWebOnlyInfoAndSocket`). The page comes from `konung-remake-web` (or `cmd/web-build`), hosted wherever the players can reach it. The server only has to be reachable on its port (`/info` and the WebSocket allow any origin).
* **Release downloads.** `scripts/bundle.sh` makes the desktop game bundles and, separately, the single-file server for Windows, macOS (arm64, amd64) and Linux (amd64, arm64), all pure Go (`CGO_ENABLED=0`: Ebitengine 2.10's X11 code and oto's ALSA/PulseAudio drivers load the system libraries at run time); `.github/workflows/release.yml` builds them on every push and publishes them (main → the pre-release «latest», a tag `v*` → its release). Test: `webgame` `TestGameFileLAN`; the Linux server was run from another working folder inside a game folder (config and `server-data` written next to it, the world from the game files beside it, `/` refused).
* **Server list.** UDP discovery is impossible in the browser. `Discover` there asks the page's host and any typed address for `/info` (`DiscoverHTTP`; in the browser through `fetch` directly, `getInfo` in `dial_js.go`). The page asks its own host, so the server shows up by itself only when the page is served from the server's host and port; with the page elsewhere (the normal case now) the player types the server's address (`host:7777`) in the address field.
* **Files.** The LAN screens read and write through `gamefs` like the rest. A single-player folder has no network-version files, so the game takes them from the server it joins ([LAN files from the server](konung_lan.md#client-files-from-the-server)): in the browser they are cached in the saves store under `konung-lan/`. `web-build` (without `-public`) serves them too when `-assets` has them. It never serves `LAN.CFG` (the player's login, with a saved password) or `HISCORES.DAT` (other players' names); the browser writes its own into IndexedDB (`TestGameFileLAN`).
* **Limits.**
  * A page served over HTTPS needs the server behind TLS (`wss://`), for example a reverse proxy.
  * Protocol version 19 as the desktop game: browser and desktop players meet on one server.
* **Verified** under Node, which has the browser's `WebSocket` and `fetch`. `netplay`'s `TestBrowserTransport` (`browser_js_test.go`, run with `GOOS=js` against a running server, `KONUNG_TEST_SERVER`) discovers the server, joins and gets its chat line back. The native `TestWebSocketAndInfo` checks `/info`, a WebSocket player with a TCP player on one port, and `DiscoverHTTP`; `TestWebSocketServerClose` checks that `Close` ends WebSocket players. The game itself has not been run in a browser from the container.

## Behaviour differences

* There is no fullscreen at start (the browser requires a user gesture). The canvas fills the page and Ebitengine scales the 800×600 screen.
* The page waits for a click or key press before starting the game ("Click to start"; the download continues meanwhile): browsers block sound until the page gets one, and the start-up film plays before any game input.
* Music is played by the browser.
  * `newWebMusic` (`internal/game/audio_js.go`, `konungMusic` in `konungfs.js`) puts the `MUSICS.RES` track's Ogg into an `<audio>` element.
  * The game's rules stay the same (`soundSystem.playTrack`/`update`/`setMusic`): a random track, the next one when it ends, and «Музыка» off only setting the volume.
  * Decoding Vorbis and resampling 22050 → 44100 Hz in Go ran without a break on the only WASM thread, because the music never stops.
  * Sound effects are still mixed in Go.
* With a served folder (`web-build` without `-public`) start-up downloads about 105 MB (`OBJECTS`, `SOUNDS`, `GRAPH`, `MUSICS`); with the picked folder nothing is downloaded but `konung.wasm`. `-serve` does no compression; a production host should gzip/brotli the files.
* Films are skipped in the browser unless a `.webm` is served (`web-build` remuxes converted films with ffmpeg): the Go AV1 decoder is far too slow in WASM (`openFilm` returns nil on js).
* Films are played by the browser, not decoded in Go.
  * The pure-Go AV1 decoder (`gav1d`) uses SIMD natively, but in WASM it is scalar and single-threaded, which is far too slow.
  * `openWebFilm` (`internal/game/film_js.go`) shows `Video/<name>.webm` in a `<video>` element over `resfmt.FilmRect`, placed like Ebitengine's centred, scaled screen (`konungFilm` in `konungfs.js`). The frozen screen is drawn around it.
  * Any key still ends the film (`filmPlayer.update`).
  * Should the browser still block sound (no gesture yet), the film plays muted rather than not at all.

## Verification

* `GOOS=js GOARCH=wasm go vet ./cmd/konung ./internal/game ./internal/gamefs`.
* The folder picker, the picked-file reads and `konung-remake-web` have not been run in a browser from the container (no browser there); `node --check` passes on `konungfs.js` and `GOOS=js go build ./cmd/konung` compiles.
* `gamefs` was run under Node with a stub `konungFS`: reads, case-insensitive lookup, a missing file, write and read back, directory listing.
* The full game was not run in a browser from the container, because there is no browser there.

## Measuring performance

* **F3** (on every screen, a port addition, `internal/game/perf.go`) shows:
  * FPS and TPS.
  * The CPU time of `Update` and `Draw`, averaged over the last second.
  * The scene's draw calls in the last frame (`drawAt` plus the tinted `drawTinted`).
* Compare the browser numbers with the native build.
* The CPU time of Draw does not include Ebitengine's flush to WebGL, which runs after `Draw`. A low FPS with a small Draw time therefore points at the GPU or WebGL side.
* `konung.wasm` keeps its name section even with `-ldflags=-s -w`, so a browser profile shows Go function names. Use the Firefox profiler (`about:profiling`) or Chrome DevTools → Performance.
* In the browser the menu showed 33 FPS / 53 TPS with Update 0.00 ms and Draw 0.88 ms, so the time went outside the game's code. That led to moving the music out of Go (TPS 50 → 60). The Zen browser (a Firefox fork) on Linux stayed below the display rate (about 46 FPS even on testufo), while Firefox itself ran acceptably on the same machine, Chromium reached about 60 FPS and Zen on a Mac 120: a slow Zen on Linux is that browser's problem, not the game's.
* One native game tick (`startScene.step` on `KONUNG.1`) took about 0.1 ms (2026-11, measured with a temporary benchmark). The world simulation is not the browser bottleneck.
