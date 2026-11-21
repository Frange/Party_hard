package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The menu's mode look (menutier.go): the trophy case at the right of the window (one cup with one player, two with
// two, in the colour of the mode: bronze, silver, gold; empty in the normal mode), and the blanket of the bed, which
// takes the colour of the mode too (bedTier, set by the menu around drawBedroom; 0 everywhere else).
// ---------------------------------------------------------------------------

var bedTier int

const (
	caseX, caseY = 728.0, 126.0 // 16 px from the right edge, 14 px under the longest COMPLETADO box (4 lines in English), 32 px right of the window
	caseW, caseH = 216.0, 64.0
)

// The blanket (both players, the same one): in a mode it is the colour of the mode itself (main = the row colour,
// light = the highlighted one, dark = a shade of it); in the normal mode every bed keeps its own colour (blue, red).
func blanketMain(c color.RGBA) color.RGBA {
	if bedTier <= tierNormal {
		return c
	}
	m, _ := menuTierColors(bedTier)
	return shade(m, 0.85)
}

func blanketLight(c color.RGBA) color.RGBA {
	if bedTier <= tierNormal {
		return c
	}
	_, h := menuTierColors(bedTier)
	return h
}

func blanketDark(c color.RGBA) color.RGBA {
	if bedTier <= tierNormal {
		return c
	}
	m, _ := menuTierColors(bedTier)
	return shade(m, 0.6)
}

// menuCaseRect: the outer rectangle of the case (the geometry test uses it).
func menuCaseRect() (x, y, w, h float64) { return caseX, caseY, caseW, caseH }

// drawMenuCase paints the trophy case; cups = how many cups stand in it (0 in the normal mode).
func (g *Game) drawMenuCase(dst *ebiten.Image, tier int, two bool, t float64) {
	x, y, w, h := menuCaseRect()
	wood, woodHi := rgb(0x4a3322), rgb(0x6a4a30)
	fillRect(dst, x, y, w, h, wood)
	fillRect(dst, x, y, w, 2, woodHi)
	gx, gy, gw, gh := x+6, y+6, w-12, h-12
	fillRect(dst, gx, gy, gw, gh, rgb(0x141a2a)) // the inside, dark
	fillRect(dst, gx, gy, gw, gh/2, rgba(0x202a44, 255))
	shelf := gy + gh - 8
	fillRect(dst, gx, shelf, gw, 8, rgb(0x2e2014))
	fillRect(dst, gx, shelf, gw, 1, woodHi)
	if tier > tierNormal {
		n := 1
		if two {
			n = 2
		}
		for i := 0; i < n; i++ {
			cx := gx + gw*float64(2*i+1)/float64(2*n)
			g.drawCup(dst, math.Round(cx), shelf, tier, t+float64(i)*1.3)
		}
	}
	for k := 0; k < 3; k++ { // the glass: a diagonal gleam
		fillRect(dst, gx+30+float64(k)*3, gy, 2, gh-8, rgba(0xffffff, uint8(14-k*3)))
	}
	fillRect(dst, x, y+h-2, w, 2, shade(wood, 0.7))
}

// drawCup: a cup of the mode's metal standing on the shelf (base centred at cx, bottom at y).
func (g *Game) drawCup(dst *ebiten.Image, cx, y float64, tier int, t float64) {
	col, hot := menuTierColors(tier)
	dark := shade(col, 0.6)
	const k = 1.2 // the cup is drawn in a 40x34 grid and enlarged
	r := func(dx, dy, w, h float64, c color.RGBA) {
		fillRect(dst, math.Round(cx+dx*k), math.Round(y-(dy+h)*k), math.Round(w*k), math.Round(h*k), c)
	}
	r(-12, 0, 24, 3, dark) // plinth
	r(-9, 3, 18, 3, col)
	r(-3, 6, 6, 9, col) // stem
	r(-1, 6, 2, 9, hot)
	// the bowl: narrow at the bottom, wide at the rim {x0, w}
	bowl := [][2]float64{{-4, 8}, {-6, 12}, {-8, 16}, {-10, 20}, {-12, 24}, {-13, 26}}
	for i, b := range bowl {
		r(b[0], 12+float64(i)*3, b[1], 3, col)
	}
	r(-14, 30, 28, 2, hot)               // rim
	r(-10, 18, 3, 10, hot)               // the shine
	for _, s := range []float64{-1, 1} { // the handles: a ring on each side
		x := caseSel(s < 0, -19, 14)
		r(x, 18, 5, 2, dark)
		r(x+caseSel(s < 0, 0, 3), 18, 2, 12, dark)
		r(x, 28, 5, 2, dark)
	}
	if int(t*2)%4 == 0 { // a twinkle
		r(10, 33, 2, 2, rgb(0xffffff))
	}
}

func caseSel(b bool, t, f float64) float64 {
	if b {
		return t
	}
	return f
}

// tierText: the colour the small letters of the menu lean towards in a mode (the normal mode keeps them as they were).
func tierText(tier int) color.RGBA {
	if tier <= tierNormal {
		return rgb(0xb8b0d0)
	}
	c, _ := menuTierColors(tier)
	return c
}
