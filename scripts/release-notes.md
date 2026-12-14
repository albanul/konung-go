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

Network game: «Сетевая игра» → «Новая игра». The server is found by itself on your network; otherwise type its address and press Enter.

## The server (to host a network game)

| Your computer | Download |
|---|---|
| Windows | `konung-server-…-windows.exe` |
| Mac with Apple silicon | `konung-server-…-macos-apple-silicon.tar.gz` |
| Mac with an Intel processor | `konung-server-…-macos-intel.tar.gz` |
| Linux PC | `konung-server-…-linux.tar.gz` |
| Linux on ARM | `konung-server-…-linux-arm64.tar.gz` |

Run it in the original game's folder (`./konung-server` on macOS and Linux). It writes `konung-server.conf` (settings) next to itself, keeps accounts in `server-data/konung.db` (delete that file to start from scratch) and prints the address players join at. The browser game is hosted separately.

## If something does not work

* macOS says the program "cannot be opened": right-click it → Open → Open (first time only). If it says "damaged": `xattr -dr com.apple.quarantine <the folder>`. Unpack the `.tar.gz` first and move the program into the game's folder.
* Linux, "error while loading shared libraries": install the graphics and sound libraries (Fedora: `sudo dnf install mesa-libGL alsa-lib`; Ubuntu: `sudo apt install libgl1 libasound2`).
* No «Сетевая игра» in the menu: some network-version files are missing (`LAN_KONG.EXE`, `ME800R.RES`, `PLAY800R.RES`, `MAPS.RES`, `GAME.RES`, …).
* The films are skipped until converted once (needs ffmpeg): see the project's README.
