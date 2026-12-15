**The original game's files are not included**: you need your own copy of the original game. Both programs are single files: put one into the **original game's folder** (the one with `konung.exe`, `GRAPH.RES` and `GAME.RES`) and start it there.

## The game (`konung-remake`)

| Your computer | Download |
|---|---|
| Windows | `konung-remake-…-windows.exe` |
| Mac with Apple silicon (M1, M2, M3, …) | `konung-remake-…-macos-apple-silicon.tar.gz` |
| Mac with an Intel processor | `konung-remake-…-macos-intel.tar.gz` |
| Linux PC | `konung-remake-…-linux.tar.gz` |
| Linux on ARM (Raspberry Pi 4/5, …) | `konung-remake-…-linux-arm64.tar.gz` |

Start `konung-remake` (`konung-remake.exe`): the game opens fullscreen. It uses the original's files, and your saves and settings are the original's own files (`KONUNG.SAV`, `KONUNG.SA0`…, `KONUNG.CFG`) in that folder. If the folder cannot be written (Windows' Program Files), they are kept in `konung-remake` in your user's settings folder instead.

Network game: «Сетевая игра». The game does not need the network version's files: it takes them from the server you join (the first time it asks which server, found by itself on your network, or type its address and press Enter). The **server** host needs the network version's files in the folder where the server runs.

## The server (to host a network game)

| Your computer | Download |
|---|---|
| Windows | `konung-remake-server-…-windows.exe` |
| Mac with Apple silicon | `konung-remake-server-…-macos-apple-silicon.tar.gz` |
| Mac with an Intel processor | `konung-remake-server-…-macos-intel.tar.gz` |
| Linux PC | `konung-remake-server-…-linux.tar.gz` |
| Linux on ARM | `konung-remake-server-…-linux-arm64.tar.gz` |

Run it in the original game's folder (`./konung-remake-server` on macOS and Linux). It writes `konung-remake-server.conf` (settings) next to itself, keeps accounts in `server-data/konung.db` (delete that file to start from scratch) and prints the address players join at. The browser game is hosted separately.

## The browser game (`konung-remake-web`)

| Your computer | Download |
|---|---|
| Windows | `konung-remake-web-…-windows.exe` |
| Mac with Apple silicon | `konung-remake-web-…-macos-apple-silicon.tar.gz` |
| Mac with an Intel processor | `konung-remake-web-…-macos-intel.tar.gz` |
| Linux PC | `konung-remake-web-…-linux.tar.gz` |
| Linux on ARM | `konung-remake-web-…-linux-arm64.tar.gz` |

Run it anywhere (no game files needed), open the address it prints (`http://<ip>:8080`) in a browser and choose the original game's folder once: the files stay in the browser. `konung-remake-web -server <ip>:7777` sets the network game's default server. Films are skipped in the browser.

## If something does not work

* macOS says the program "cannot be opened": right-click it → Open → Open (first time only). If it says "damaged": `xattr -dr com.apple.quarantine <the folder>`. Unpack the `.tar.gz` first and move the program into the game's folder.
* Linux, "error while loading shared libraries": install the graphics and sound libraries (Fedora: `sudo dnf install mesa-libGL alsa-lib`; Ubuntu: `sudo apt install libgl1 libasound2`).
* «Сетевая игра» says the server has no network-version files: the server's folder must be the network version's (`LAN_KONG.EXE`, `ME800R.RES`, `PLAY800R.RES`, `MAPS.RES`, `GAME.RES`, …).
* The films are skipped until converted once (needs ffmpeg): see the project's README.
