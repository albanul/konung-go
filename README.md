# Konung 1.5

A remake of the 1999 game «Князь: Легенды лесной страны» (Konung: Legends of the North). It runs on Windows, macOS and Linux, and in a web browser, and adds a network game: you can play together on a home or office network, as in the original's network version («Князь 1.5»).

The game's own files (pictures, maps, sounds) are **not** included. You need your own copy of the original game.

**Contents**

* [The easy way: download a ready build](#the-easy-way-download-a-ready-build)
* [What do you want to do?](#what-do-you-want-to-do)
* [Step 1: the game files](#step-1-the-game-files)
* [Step 2: the tools](#step-2-the-tools)
* [Play alone on your computer](#play-alone-on-your-computer)
* [Host a network game](#host-a-network-game)
* [Join a network game](#join-a-network-game)
* [Films](#films)
* [Controls](#controls)
* [When something does not work](#when-something-does-not-work)
* [For developers](#for-developers)
* [Legal](#legal)

## The easy way: download a ready build

Ready-to-run downloads for every system are on the project's [Releases page](https://github.com/albanul/konung-go/releases): **«Latest build (main)»** is always the newest, numbered versions (`v1.0`, …) are the stable ones. Nothing to install, no terminal.

1. Download the **game** for your computer (one file):

   | Your computer | Game |
   |---|---|
   | Windows | `konung-remake-…-windows.exe` |
   | Mac with Apple silicon (M1, M2, M3, …) | `konung-remake-…-macos-apple-silicon.tar.gz` |
   | Mac with an Intel processor | `konung-remake-…-macos-intel.tar.gz` |
   | Linux PC | `konung-remake-…-linux.tar.gz` |
   | Linux on ARM (Raspberry Pi 4/5, …) | `konung-remake-…-linux-arm64.tar.gz` |

2. Put it into the **original game's folder** (the one with `konung.exe`, `GRAPH.RES`, `KONUNG.1`, …). On macOS and Linux unpack the `.tar.gz` first. It is called `konung-remake` so it does not replace the original's `konung.exe`.
3. **Play alone:** double-click `konung-remake` (`konung-remake.exe` on Windows). It uses the original's own saves and settings files in that folder (if the folder cannot be written, e.g. Program Files, they go to `konung-remake` in your user's settings folder).
4. Optional: [convert the films](#films).
5. **Play in a browser:** one computer runs `konung-remake-web` (a single file, like the server), the others open `http://<its address>:8080` and pick the original game's folder once (the files stay in the browser; films are skipped). See [Play in the browser](#play-in-the-browser).

   | Your computer | Web host |
   |---|---|
   | Windows | `konung-remake-web-…-windows.exe` |
   | Mac with Apple silicon | `konung-remake-web-…-macos-apple-silicon.tar.gz` |
   | Mac with an Intel processor | `konung-remake-web-…-macos-intel.tar.gz` |
   | Linux PC | `konung-remake-web-…-linux.tar.gz` |
   | Linux on ARM | `konung-remake-web-…-linux-arm64.tar.gz` |

6. **Play together on your network:** one computer hosts the **server**, a separate single-file download:

   | Your computer | Server |
   |---|---|
   | Windows | `konung-remake-server-…-windows.exe` |
   | Mac with Apple silicon | `konung-remake-server-…-macos-apple-silicon.tar.gz` |
   | Mac with an Intel processor | `konung-remake-server-…-macos-intel.tar.gz` |
   | Linux PC | `konung-remake-server-…-linux.tar.gz` |
   | Linux on ARM | `konung-remake-server-…-linux-arm64.tar.gz` |

   Put it into the **original game's folder** (the one with `GAME.RES`) and run it: a window shows what it does and the addresses players join at; keep it open while you play. Then everyone joins from the game's menu «Сетевая игра». See [Host a network game](#host-a-network-game).

* **macOS**, the first time: right-click the program → **Open** → **Open** (it is not from the App Store). If macOS says it is «damaged», run `xattr -dr com.apple.quarantine <the game folder>` in Terminal.
* The films need a one-time conversion ([Films](#films)); without it the game skips them.

These downloads are all you need to play and to host. The steps from [Step 1](#step-1-the-game-files) on are for building the desktop game (or the browser version) yourself from this project; the server needs no building.

## What do you want to do?

| I want to… | You need | Go to |
|---|---|---|
| play alone on my computer | the game files, Podman or Docker (once, to build the game) | [Step 1](#step-1-the-game-files), [Step 2](#step-2-the-tools), [Play alone](#play-alone-on-your-computer) |
| host a game for friends on our network | the original game's folder and the server download (no tools), a computer that stays on while you play | [Host](#host-a-network-game) |
| join a game someone else hosts | the desktop game, or the browser game's page if someone hosts it | [Join](#join-a-network-game) |

The steps below (Step 1 to «Play alone») are only for building the desktop game yourself. Hosting and joining need no tools.

## Step 1: the game files

1. Install the original game (for example the GOG version), or find its folder on your disk. It contains files such as `konung.exe`, `GRAPH.RES`, `KONUNG.1` and a `Video` folder.
2. Get this project: on its GitHub page click **Code → Download ZIP** and unpack it, or, if you use git, `git clone https://github.com/albanul/konung-go.git`.
3. In the project folder, create the folder `assets/Konung` and copy **everything** from the game's folder into it:

   ```
   konung-go/                  ← the project folder
     assets/
       Konung/                 ← the game's files go here
         konung.exe
         GRAPH.RES  OBJECTS.RES  MENU800R.RES  …
         KONUNG.1  KONUNG.2  …  GAME.0  GAME.1  GAME.2
         LAN_KONG.EXE  MAPS.RES  GAME.RES  …   (the network version's files)
         Video/
     scripts/
     README.md                 ← this file
   ```

4. Check that everything is in place. Open a terminal in the project folder (see [Step 2](#step-2-the-tools)) and run:

   ```bash
   scripts/check-files.sh
   ```

   It lists what is there and what is missing, and what each missing file costs. For example, without `LAN_KONG.EXE` and its companions the menu item «Сетевая игра» stays hidden. «All set.» means you can go on.

## Step 2: the tools

Everything is built and run in **containers**, so you do not have to install a programming language. You need one of these programs:

| System | Install | Then |
|---|---|---|
| Linux (Fedora) | `sudo dnf install podman` | ready |
| Linux (Ubuntu, Debian) | `sudo apt install podman` | ready |
| macOS | [Podman Desktop](https://podman-desktop.io) or [Docker Desktop](https://www.docker.com/products/docker-desktop/) | start it once, so its engine runs |
| Windows | [Docker Desktop](https://www.docker.com/products/docker-desktop/) with WSL 2 (it offers to set it up) | run the commands in a **WSL** terminal (Ubuntu from the Start menu), in the project folder |

**How to open a terminal in the project folder:**

* **Linux:** right-click the project folder → «Open in Terminal».
* **macOS:** open Terminal, type `cd ` (with a space), drag the project folder onto the window, press Enter.
* **Windows:** in the WSL (Ubuntu) terminal type `cd /mnt/c/Users/<you>/Downloads/konung-go` (the path where you unpacked it; drive `C:` is `/mnt/c`).

Every command in this guide is typed in that terminal, followed by Enter. The first run of each command downloads what it needs (a few hundred megabytes) and takes a few minutes; later runs are quick.

## Play alone on your computer

1. Build the game for your system:

   ```bash
   scripts/build-game.sh
   ```

   It builds for the system you are on. You can also build for another one: `scripts/build-game.sh windows`, `mac`, `linux`, or `all`.

2. Start it:

   | System | The program | How |
   |---|---|---|
   | Windows | `output/game/windows/konung-remake.exe` | double-click |
   | macOS (M1/M2/M3…) | `output/game/mac/konung-remake-apple-silicon` | the first time: right-click → **Open** → **Open** (macOS warns about programs from outside the App Store); later: double-click |
   | macOS (Intel) | `output/game/mac/konung-remake-intel` | as above |
   | Linux | `output/game/linux/konung-remake` | double-click, or run it in the terminal |

The game opens fullscreen at 800×600. It looks for the game files in its own folder, then in the working folder, then in `assets/Konung` next to the program or in a folder above it (so it runs from `output/game/...` here). Your saves and settings (`KONUNG.SAV`, `KONUNG.SA0`…`SA9`, `KONUNG.CFG`) are the original's own files in the game folder.

**Playing on another computer:** copy the program (`konung-remake.exe`, `konung-remake-apple-silicon`, `konung-remake-intel` or `konung-remake`) into the original game's folder there, next to `konung.exe`, and start it.

**Playing in the browser:** see [Play in the browser](#play-in-the-browser).

## Play in the browser

1. On one computer run `konung-remake-web` (the single file from the downloads; `./konung-remake-web` on macOS and Linux). It prints the addresses to open, for example `http://192.168.1.20:8080`. It needs no game files.
2. On any computer open that address in a browser. The first time the page asks you to **choose the original game's folder** (the one with `konung.exe` and `GRAPH.RES`). The files are copied into the browser and stay there; nothing is uploaded. «Change folder» (bottom right) forgets them.
3. Click to start. Your saves and settings live in the browser; if the folder you chose has the original's saves and the browser has none yet, they are imported.
4. For the network game, `konung-remake-web -server 192.168.1.20:7777` (or `server = 192.168.1.20:7777` in `konung-remake-web.conf` next to it) tells the page which server to use; otherwise type the server's address in «Сетевая игра».

Limits: films are skipped in the browser; the page is plain `http://`, which can reach servers without encryption (a public `https://` page would need a server with TLS, not done yet). Developers can still serve the page with the game files copied in: `go run ./cmd/web-build -serve :8080`.

## Host a network game

One computer runs the **server**: the shared world everyone plays in. It is a single program that you put into the **original game's folder** and run. Players join from the desktop game (or the browser game) with its address.

### Start the server

1. Download the server for your system from the [Releases page](https://github.com/albanul/konung-go/releases) (`konung-remake-server-…-windows.exe`, or `….tar.gz` for macOS and Linux: unpack it).
2. Put it into the original game's folder, next to `GAME.RES`, `MAPS.RES` and `konung.exe`. The world needs these files there: `GAME.RES`, `MAPS.RES`, `GRAPH.RES`, `OBJECTS.RES`, `konung.exe`, `GAME.0`–`GAME.2` (and `questr.RES` for dialogues and trade); `scripts/check-files.sh` names what is missing. Without them players can log in but not enter, and the server's window says why.
3. Run it: double-click it (Windows), or `./konung-remake-server` in a terminal (macOS, Linux). macOS, the first time: right-click → **Open** → **Open**.

It prints something like:

```
«Home Server»: TCP and WebSocket (browsers) [::]:7777, 16 players, 180-minute sessions, …
players join at 192.168.1.20:7777 (the game: «Сетевая игра»; a browser game: the server's address)
world: 20 maps running on the server clock
```

* Keep the window open while you play; closing it (or Ctrl+C) stops the server.
* On the first run it writes `konung-remake-server.conf` (the settings) next to itself and makes the folder `server-data` there.
* If the game's folder cannot be written (for example under `C:\Program Files`), the settings and accounts go to `konung-remake-server` in your user's config folder; the server says so.
* The server finds the game's files in its own folder; elsewhere it looks in `assets/Konung` near it. `-game FOLDER` names another.

### Let the others in: the firewall

Other computers reach the server on **port 7777** (TCP, and UDP for the desktop game's server search). If they cannot reach it, open the port:

* **Windows, macOS:** allow the program when the system asks; otherwise in the firewall settings.
* **Fedora:** `sudo firewall-cmd --permanent --add-port=7777/tcp --add-port=7777/udp && sudo firewall-cmd --reload`
* **Ubuntu:** `sudo ufw allow 7777`

Playing over the internet (not just your network) needs port 7777 forwarded on your router to this computer. Look up "port forwarding" for your router.

### Server settings

Open `konung-remake-server.conf` next to the server in any text editor. Every setting is explained and commented out (the default applies); remove the `#` of a setting to change it: the server's name, the number of players, the session length, the world speed, whether teammates can hurt each other, how many amulets win a session. Save, stop the server and start it again.

### Starting from scratch

Accounts, heroes and the rating live in one file, `server-data/konung.db`. Stop the server, delete that file and start it again: it makes a new empty one. Delete it also to reset everyone's progress. The settings file stays.

## Join a network game

**In the desktop game:**

1. In the menu choose **«Сетевая игра»**, then **«Новая игра»**.
2. Type a name and a password. The first time, this creates your account on that server; remember the password.
3. The desktop game finds servers on your network by itself. A server elsewhere: type its address (for example `192.168.1.20`) in the address field and press Enter.
4. Choose the server, pick your hero by clicking one of the three portraits (Волк, Драгомир or Михаил: the hero decides your team) and press **Ok**.

**In the browser:** the same, on the browser game's page: open the address of whoever serves it (`web-build -serve`; the network server does not host it). Click the page to start (browsers allow sound only after a click), then type the server's address (for example `192.168.1.20:7777`) in the address field.

**Your own new hero:** «Новый герой» in the network menu creates a hero with your choice of class, skills, looks and clan.

## Films

The game's films (intro, endings) are in an old Windows video format. Convert them once, and the game plays them (also in the browser):

```bash
scripts/convert-films.sh
```

It takes a while (about 19 films). Without converted films the game simply skips them. After converting, rebuild the browser version (`go run ./cmd/web-build`, needs Go) so it gets them too.

## Controls

| Input | Action |
|---|---|
| Left click | walk |
| Right click | pick up, talk, attack (in the combat stance) |
| Space; 1 / 2 / 3 | combat stance; blade / axe / bow |
| A | attack the nearest enemy |
| I, Q, M | character window, quest log (in a network game also the players and the teams' score), map |
| ~ | the bag strip |
| F | «Все ко мне»: the party follows you again |
| Ctrl+S | the camera follows the hero |
| Numpad + / − | game speed (alone only; in a network game the server sets it) |
| F1 | key help |
| Escape | menu |

In a **network game** also:

| Input | Action |
|---|---|
| Enter | chat to everyone; Enter again sends, Escape cancels |
| Shift+Enter | chat to your team only |
| Right click on a villager (out of the combat stance) | talk: trade, or hire them |
| Ctrl + right click on your hireling (or their portrait) | talk to your hireling: let them go |

The goal of the network game: three parts of the dragon's amulet lie in the world. Join them into the amulet and bring it to your team's spot. Kills and amulets earn rating points; «Рейтинг» in the network menu shows the best players and clans.

## When something does not work

| Problem | What to do |
|---|---|
| A script says «Need podman or docker» | install one of them ([Step 2](#step-2-the-tools)); on macOS/Windows start Podman Desktop / Docker Desktop first |
| The game does not start, or `check-files.sh` reports MISSING | put the program into the original game's folder, or (when building from source) copy the whole game folder into `assets/Konung` ([Step 1](#step-1-the-game-files)) |
| «Сетевая игра» finds no server or says the files are missing | the game takes the network version's files from the server you join, so the **server's** folder must hold them (`scripts/check-files.sh` names them); type the server's address if it is not found by itself |
| The browser asks for the game folder again | the browser dropped its stored files (private window, cleared site data): choose the folder again |
| The browser does not show the server in the list | type the server's address (`host:7777`) in the address field; the page's own host is the only one it asks by itself. Open `http://<server address>:7777/info` to check: it should show a short text with the server's name. If it does not load, the server is not reachable (firewall, wrong address) |
| The desktop game does not find a server on another computer | type the server's address in the address field and press Enter; the automatic search may not pass every network |
| The server says «world not running» | game files are missing in its folder (see [Start the server](#start-the-server)); the line names the file |
| Players cannot reach the server | the firewall ([Let the others in](#let-the-others-in-the-firewall)), or a wrong address: use one of those the server printed at start (`players join at …`) |
| After an update the browser still shows the old game | reload the page with Ctrl+Shift+R (Cmd+Shift+R on macOS) |
| macOS: «cannot be opened because the developer cannot be verified» | right-click the program → Open → Open (only the first time) |
| Linux: «error while loading shared libraries» | install the graphics and sound libraries: `sudo dnf install mesa-libGL alsa-lib` (Fedora) or `sudo apt install libgl1 libasound2` (Ubuntu) |
| Films do not play | convert them ([Films](#films)) |
| The page is on `https://…` and finds no server | browsers block unencrypted game connections from secure pages: use `http://` on your network |

The server's window (its log) usually tells what went wrong.

## For developers

### Requirements

* Go 1.26.4 or newer (see `go.mod`). Nothing else: every system's build is pure Go (`CGO_ENABLED=0`) and cross-compiles from any system; on Linux, Ebitengine and its sound library load the system's X11/OpenGL/ALSA libraries when the game starts.

### Run from source

```bash
go run ./cmd/konung                              # desktop game (run from the repository root)
go run ./cmd/konung-remake-server -data /tmp/konung-data   # server (from the repository root it finds assets/Konung)
go run ./cmd/web-build -serve :8080              # browser build into output/web, served on :8080
go run ./cmd/video-convert assets/Konung/Video   # convert the films (needs ffmpeg with WMV3, libsvtav1, libvorbis)
```

Server files: it reads the world files from its data folder, else from the game folder (`-game`; by default the program's own folder when it has `GAME.RES`, else the working folder, else `assets/Konung` near it). The template of the settings file it writes is `cmd/konung-remake-server/konung-remake-server.conf.example`. It does not host the browser page: build and serve that with `web-build` (without Go on the host: `go build -o konung-remake-web ./cmd/web-build`, then `./konung-remake-web -build=false -serve :8080`); details in [docs/konung_web.md](docs/konung_web.md).

### The scripts

| Script | What it does |
|---|---|
| `scripts/check-files.sh [folder]` | checks the game files |
| `scripts/build-game.sh [windows\|mac\|linux\|all]` | builds the desktop game in a Go container → `output/game/` |
| `scripts/convert-films.sh [-force]` | converts the films in a container with ffmpeg |
| `scripts/bundle.sh` | builds the release downloads for every system into `dist/` (the game bundles and the single-file servers) (needs Go; the GitHub workflow `.github/workflows/release.yml` runs it on every push: a push to `main` replaces the pre-release «latest», a tag `v*` makes a release) |

`build-game.sh` and `convert-films.sh` use Podman or Docker (`KONUNG_ENGINE=docker` to choose); `check-files.sh` needs nothing; `bundle.sh` needs Go.

### Tools

| Command | What it does |
|---|---|
| `go run ./cmd/map-render assets/Konung/KONUNG.1 output/maps/konung1.png` | render a map to PNG (`-all output/site/maps` for every map) |
| `go run ./cmd/sprite-catalog` | gallery of all sprites in `output/site/sprites/` |
| `go run ./cmd/res-parser <file.RES> <dir>` | extract Type 5 frames to PNG |
| `go run ./cmd/res-gallery` | gallery of the network version's images in `output/site/lan/` |

### Tests

```bash
go build ./... && go vet ./... && go test ./...
```

Tests that need the game files skip when `assets/Konung/` is missing.

### Documentation

[AGENTS.md](AGENTS.md) is the index: the project layout, the reverse-engineering workflow and a task map into [docs/](docs/), one document per file format or subsystem. The network game: [docs/konung_lan.md](docs/konung_lan.md); the browser build: [docs/konung_web.md](docs/konung_web.md). What is not ported: [docs/konung_not_ported.md](docs/konung_not_ported.md).

## Legal

This project contains no code or data from the original game. «Князь» and its assets belong to their rights holders. Use the port only with a copy you own, and check the licensing before putting the game files on a public website (the browser version built by `web-build` sends them to every player).
