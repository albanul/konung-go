// Command konung is the game. Built as konung-remake: put the program into the
// original game's folder (next to konung.exe) and start it.
//
//	konung-remake [MENU800R.RES]
package main

import (
	"os"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"konung1.5/internal/game"
)

func main() {
	var resourcePath string
	if len(os.Args) > 1 {
		resourcePath = os.Args[1]
	} else {
		var err error
		resourcePath, err = game.FindGameResource("assets/Konung/MENU800R.RES")
		if err != nil {
			fatal(err)
		}
	}
	graphPath, err := game.FindGameResource("assets/Konung/GRAPH.RES")
	if err != nil {
		fatal(err)
	}
	g, err := game.New(resourcePath, graphPath)
	if err != nil {
		fatal(err)
	}

	// In the browser the canvas fills the page; fullscreen needs a user gesture.
	if runtime.GOOS != "js" {
		ebiten.SetFullscreen(true)
	}
	ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight)
	ebiten.SetWindowTitle("Князь: Легенды лесной страны")
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		fatal(err)
	}
}
