package game

import (
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The big clock of the facade of the BANCO (bank_backdrop.go) tells the REAL time of the computer (time.Now, user
// 2026-11-17): the dial is painted once in the backdrop; the hands are drawn every frame over it (drawBankClock, called
// from drawBank). Nothing walks up there (the facade is void), so nothing has to be sorted with it.
// ---------------------------------------------------------------------------

var bankNow = time.Now // tests: a fixed time

// bankClockAngles: the angles of the hour and minute hands (radians, clockwise from twelve).
func bankClockAngles(t time.Time) (hour, min float64) {
	m := float64(t.Minute()) + float64(t.Second())/60
	h := float64(t.Hour()%12) + m/60
	return h / 12 * 2 * math.Pi, m / 60 * 2 * math.Pi
}

// bankHandTip: the end of a hand of length r at angle a, relative to the centre (y grows downwards).
func bankHandTip(a, r float64) Vec { return Vec{r * math.Sin(a), -r * math.Cos(a)} }

// drawBankClock: the two hands and the hub, at whole pixels of the world.
func (g *Game) drawBankClock(dst *ebiten.Image) {
	if g.lvl == nil || !bankLevel(g.lvl.Def) {
		return
	}
	ha, ma := bankClockAngles(bankNow())
	c := bankClock.c
	k := wk
	hand := func(a, r float64, col color.RGBA) {
		steps := int(r * 2)
		for i := 0; i <= steps; i++ {
			p := bankHandTip(a, r*float64(i)/float64(steps))
			x, y := math.Round(c.X+p.X), math.Round(c.Y+p.Y)
			fillRect(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), k, k, col)
		}
	}
	hand(ma, bankClock.r-3, bkInk) // the minute hand, long
	hand(ha, bankClock.r-7, bkInk) // the hour hand, short
	fillRect(dst, math.Round(g.wx(c.X-1)), math.Round(g.wy(c.Y-1)), 3*k, 3*k, bkGoldD)
}
