**The original game's files are not included**: you need your own copy of the original game.

## The game

| Your computer | Download |
|---|---|
| Windows | `konung-…-windows.zip` |
| Mac with Apple silicon (M1, M2, M3, …) | `konung-…-macos-apple-silicon.zip` |
| Mac with an Intel processor | `konung-…-macos-intel.zip` |
| Linux PC | `konung-…-linux.tar.gz` |
| Linux on ARM (Raspberry Pi 4/5, …) | `konung-…-linux-arm64.tar.gz` |

Unpack it, copy the original game's files into `assets/Konung`, start `konung` (`konung.exe`).

## The server (to host a network game)

| Your computer | Download |
|---|---|
| Windows | `konung-server-…-windows.exe` |
| Mac with Apple silicon | `konung-server-…-macos-apple-silicon.tar.gz` |
| Mac with an Intel processor | `konung-server-…-macos-intel.tar.gz` |
| Linux PC | `konung-server-…-linux.tar.gz` |
| Linux on ARM | `konung-server-…-linux-arm64.tar.gz` |

Put the server into the **original game's folder** (the one with `GAME.RES` and `MAPS.RES`) and run it (`./konung-server` on macOS and Linux). It writes `konung-server.conf` (settings) next to itself, keeps accounts in `server-data/konung.db` (delete that file to start from scratch) and prints the address players join at. Players join from the game's «Сетевая игра» (and from the browser game's page, which is hosted separately).

macOS: the first time, right-click the program → Open → Open.
