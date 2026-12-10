package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The J1/J2 sign painted on the floor under each player (v1.9.212, UI212): a ring in his colour and his number below
// it, drawn before everything that stands on the floor, so it never covers anybody. It is only paint: no police, guest
// or camera sees it, so it gives nothing away in a disguise.

const (
	floorMarkRX = 13.0
	floorMarkRY = 6.0
	floorMarkPx = 2.0 // a pixel of the letters
)

var floorGlyphs = map[rune][5]string{
	'P': {"###", "#.#", "###", "#..", "#.."},
	'J': {"..#", "..#", "..#", "#.#", "###"},
	'1': {".#.", "##.", ".#.", ".#.", "###"},
	'2': {"###", "..#", "###", "#..", "###"},
}

// floorMarkShows: is the sign of p painted?
func (g *Game) floorMarkShows(p *Player) bool {
	switch g.mode {
	case ModeMenu, ModeLevelSelect, ModeSettings, ModeShop, ModeConfirm, ModeTrophies, ModeScenes, ModeDebug:
		return false
	}
	return p != nil && !p.dead && !p.hidden && !g.coopHidden(p) && !g.hellHidesPlayer(p)
}

// floorMarkBox: the screen box of the whole sign of p.
func (g *Game) floorMarkBox(p *Player) Rect {
	cx, cy := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
	return Rect{cx - floorMarkRX - 1, cy - floorMarkRY - 1, 2*floorMarkRX + 3, 2*floorMarkRY + 5*floorMarkPx + 4}
}

func (g *Game) drawFloorMarks(dst *ebiten.Image) {
	dark := hx(0x101018)
	for _, p := range g.players() {
		if !g.floorMarkShows(p) {
			continue
		}
		col := playerColor(p.idx)
		cx, cy := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
		prev := 0.0
		for dy := -floorMarkRY; dy <= floorMarkRY; dy++ {
			k := dy / floorMarkRY
			w := math.Round(floorMarkRX * math.Sqrt(math.Max(0, 1-k*k)))
			n := math.Round(floorMarkRX * math.Sqrt(math.Max(0, 1-math.Pow((math.Abs(dy)+1)/floorMarkRY, 2))))
			if math.Abs(dy) == floorMarkRY {
				w, n = math.Max(prev, 6), 0
			}
			prev = w
			seg := math.Max(2, w-n+1)
			fillRect(dst, cx-w, cy+dy+1, seg, 1, dark)
			fillRect(dst, cx+w-seg+1, cy+dy+1, seg, 1, dark)
			fillRect(dst, cx-w, cy+dy, seg, 1, col)
			fillRect(dst, cx+w-seg+1, cy+dy, seg, 1, col)
		}
		g.drawFloorGlyphs(dst, tr(g.playerName(p)), cx, cy+floorMarkRY+3, col)
	}
}

// drawFloorGlyphs: the letters of s in big pixels, centred on cx, with a dark rim.
func (g *Game) drawFloorGlyphs(dst *ebiten.Image, s string, cx, y float64, col color.RGBA) {
	const px = floorMarkPx
	w := float64(len(s))*4*px - px
	x := math.Round(cx - w/2)
	for pass, c := range []color.RGBA{hx(0x101018), col} {
		for i, r := range s {
			for gy, row := range floorGlyphs[r] {
				for gx, bit := range row {
					if bit != '#' {
						continue
					}
					bx, by := x+float64(i)*4*px+float64(gx)*px, y+float64(gy)*px
					if pass == 0 {
						fillRect(dst, bx-1, by-1, px+2, px+2, c)
					} else {
						fillRect(dst, bx, by, px, px, c)
					}
				}
			}
		}
	}
}
