// Party Rock!: the whole game lives in the game/ package; this file only starts it.
// The Windows icon comes from rsrc_windows_amd64.syso (next to this file), the window icon is embedded here.
package main

import (
	_ "embed"

	"partyhardy/game"
)

//go:embed dev/icon/icon_256.png
var iconPNG []byte

func main() {
	game.IconPNG = iconPNG
	game.Main()
}
