Konung 1.5 - a remake of «Князь: Легенды лесной страны» (1999)
================================================================

This folder has the game. The original game's files (pictures, maps,
sounds) are not included: you need your own copy of the original game.


1. PUT THE GAME FILES IN
------------------------

Copy everything from the original game's folder (the one with konung.exe,
GRAPH.RES, KONUNG.1 ...) into the folder assets/Konung here:

    this folder/
      konung            (the game; konung.exe on Windows)
      assets/Konung/    <- the game's files go here
      README.txt


2. PLAY
-------

Start "konung" (Windows: konung.exe). The game opens fullscreen.
Your saves and settings are kept in assets/Konung.

To play together on a network: menu «Сетевая игра» -> «Новая игра». The
server is found by itself on your network; otherwise type its address and
press Enter. Log in with a name and a password (the first time creates your
account), click a hero's portrait (it decides your team) and press Ok.

To host a game, download the server (konung-server-... on the same page) and
put it into the ORIGINAL game's folder, the one with GAME.RES, then run it.


IF SOMETHING DOES NOT WORK
--------------------------

* macOS says the program "cannot be opened": right-click it -> Open -> Open
  (only the first time). If it says "damaged", run in Terminal:
      xattr -dr com.apple.quarantine <this folder>
* Linux, "error while loading shared libraries": install the graphics and
  sound libraries (Fedora: sudo dnf install mesa-libGL alsa-lib;
  Ubuntu: sudo apt install libgl1 libasound2).
* No «Сетевая игра» in the menu: some game files are missing in
  assets/Konung (the network game needs LAN_KONG.EXE, ME800R.RES,
  PLAY800R.RES, MAPS.RES, GAME.RES ... from the original's network version).
* The films are skipped: they need a one-time conversion; see the
  project's README on GitHub.

More: https://github.com/albanul/konung-go
