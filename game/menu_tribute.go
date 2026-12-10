package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The tribute line of the main menu (v1.9.1): small, centred at the bottom, in its own box.
// (v1.9.207: the project-page icon that stood at its right, and its question, left the game: the credits say that nothing is asked,
// so the menu links nowhere; the address of the project page is only in LEEME.txt.)

// the texts of this file (ES -> EN), registered with the other translations of the game
func init() {
	for es, en := range map[string]string{
		creditsFree: "Totally free game: nothing is asked. Parodies are parodies, with no link to their rights holders. The project page (its address is in LEEME.txt) is external and independent of the game and of the parodied brands.",
		tributeText: "This is not the best game in the World, this is just a tribute",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// tributePadY: the paper above and below the ink of the line.
const tributePadY = 5.0

// tributeRowBottom: where the tribute box and the ink of the version line end (the 16 px box of the version text keeps the 16 px margin).
const tributeRowBottom = float64(screenH) - 19

const tributeText = "Este no es el mejor juego del mundo, es solo un tributo"

// tributeRect: its box (centred on the screen, 16 px above the bottom edge); ok = false when Murrey's icon of the 2-player menu
// stands there (then the line is not drawn that frame).
func (g *Game) tributeRect() (x, y, w, h float64, ok bool) {
	w, th := g.bubbleFor(tributeText, 1, 8, 0, true)
	h = th + 2*tributePadY
	x, y = math.Round((screenW-w)/2), tributeRowBottom-h
	ok = true
	if g.murrayIconShown() {
		mx, my, mw, mh := murrayIconRect()
		if x < mx+mw+12 && x+w+12 > mx && y < my+mh+12 && y+h+12 > my {
			ok = false
		}
	}
	return
}

func (g *Game) drawTribute(dst *ebiten.Image) {
	x, y, w, h, ok := g.tributeRect()
	if !ok {
		return
	}
	fillRect(dst, x, y, w, h, rgba(0x05070e, 150))
	g.textInBox(dst, tributeText, x, y, w, h, mixc(rgb(0xb8b0d0), tierText(g.menuTier()), 0.45), 1, true)
}
