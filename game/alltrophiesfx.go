package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The LAST trophy (v1.8.1): the one that completes the list makes the player's character put the cup on the head like
// a hat, over the game (menu or party), with a congratulation and a hint of the final surprise (the DEBUG secret popup of
// the GOLD mode, debugprize.go, which waits until this ends). It never blocks: it is a timer that is drawn over the screen and takes no input.
// Shown ONCE: Progress.AllTrophiesFx = 2 is set when it starts. A save that already had every trophy never sees it
// (the boot check is quiet and only marks the flag). The popup of the trophy itself (trophies.go) comes as always.
// ---------------------------------------------------------------------------

const (
	allFxLife  = 9.0 // seconds on screen
	allFxDrop  = 1.1 // seconds the cup takes to fall on the head
	allFxBoxX  = 130.0
	allFxBoxY  = 110.0 // under the HUD panel and the trophy pill
	allFxBoxW  = 700.0
	allFxBoxH  = 340.0
	allFxScale = 4.0
)

// allTrophiesFx is the state of the celebration: t < 0 = not running.
type allTrophiesFx struct {
	t  float64
	on bool
}

func (f *allTrophiesFx) start() { f.t, f.on = 0, true }
func (f *allTrophiesFx) update(dt float64) {
	if f.on {
		f.t += dt
		if f.t > allFxLife {
			f.on = false
		}
	}
}

// everyTrophyWon: the whole list is won.
func (g *Game) everyTrophyWon() bool {
	for _, t := range trophyList {
		if !t.optional() && !g.progress.Trophies[t.id] {
			return false
		}
	}
	return true
}

// checkAllTrophiesFx runs at the end of checkTrophies: granted = trophies won in this check.
func (g *Game) checkAllTrophiesFx(granted int, quiet bool) {
	if g.progress.AllTrophiesFx != 0 || !g.everyTrophyWon() {
		return
	}
	g.progress.AllTrophiesFx = 2
	if granted > 0 && !quiet && debugSnap == nil {
		g.allFx.start()
	}
	saveProgress(g.progress)
}

var allFxLines = [2]string{"¡Enhorabuena! Ya tienes todos los trofeos.", "Completa el último nivel para una sorpresa"}

func (g *Game) drawAllTrophiesFx(dst *ebiten.Image) {
	f := &g.allFx
	if !f.on {
		return
	}
	fade := 1.0
	switch {
	case f.t < 0.3:
		fade = f.t / 0.3
	case f.t > allFxLife-0.5:
		fade = (allFxLife - f.t) / 0.5
	}
	fa := func(a float64) uint8 { return uint8(a * fade) }
	x, y, w, h := allFxBoxX, allFxBoxY, allFxBoxW, allFxBoxH
	fillRect(dst, x, y, w, h, rgba(0x0a0812, fa(225)))
	fillRect(dst, x, y, w, 3, rgba(0xffd060, fa(255)))
	fillRect(dst, x, y+h-3, w, 3, rgba(0xffd060, fa(255)))
	g.drawTextC(dst, "¡TROFEOS AL 100%!", 480, y+18, rgba(0xffd060, fa(255)), 2.4)

	// the character, big, feet on the ground line
	feetY := y + 262
	cx := 480.0
	hop := 0.0
	if f.t > allFxDrop+0.2 {
		if p := math.Mod(f.t-allFxDrop-0.2, 1.6); p < 0.5 {
			hop = math.Sin(p/0.5*math.Pi) * 22
		}
	}
	fillRect(dst, cx-36, feetY, 72, 4, rgba(0x000000, fa(90)))
	if g.p != nil && g.p.cs != nil {
		img, flip := g.p.cs.img(AnimIdle, DirDown, 0)
		op := &ebiten.DrawImageOptions{}
		if flip {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(charW, 0)
		}
		op.GeoM.Translate(-charCX, -charBase)
		op.GeoM.Scale(allFxScale, allFxScale)
		op.GeoM.Translate(cx, feetY-hop)
		op.ColorScale.ScaleAlpha(float32(fade))
		dst.DrawImage(img, op)
	}
	// the cup falls from above, bounces once and stays on the head like a hat
	headY := feetY - hop - 35*allFxScale + 15 // top of the head
	off := 0.0
	if f.t < allFxDrop {
		q := f.t / allFxDrop
		off = -(1 - q*q) * 190
	} else if b := f.t - allFxDrop; b < 0.35 {
		off = -math.Sin(b/0.35*math.Pi) * 14
	}
	g.drawFxCup(dst, cx, headY+off, fade)
	// sparkles around the hat once it has landed
	if f.t > allFxDrop {
		for i := 0; i < 10; i++ {
			ph := f.t*1.7 + float64(i)*0.63
			ang := float64(i) * 2.4
			r := 60 + 22*math.Sin(ph)
			sx, sy := cx+math.Cos(ang+f.t*0.6)*r*1.5, headY-26+math.Sin(ang+f.t*0.6)*r*0.8
			a := math.Abs(math.Sin(ph * 1.3))
			sz := 2 + math.Round(a*3)
			fillRect(dst, math.Round(sx)-sz/2, math.Round(sy)-1, sz, 2, rgba(0xfff0a0, fa(255*a)))
			fillRect(dst, math.Round(sx)-1, math.Round(sy)-sz/2, 2, sz, rgba(0xfff0a0, fa(255*a)))
		}
	}
	tf := math.Min(1, math.Max(0, (f.t-allFxDrop)/0.5)) * fade
	for i, s := range allFxLines {
		col := rgba(0xf4f0ff, uint8(255*tf))
		if i == 1 {
			col = rgba(0xffa030, uint8(255*tf))
		}
		g.drawTextC(dst, s, 480, y+h-70+float64(i)*28, col, 1.4)
	}
}

// drawFxCup: the gold cup, pixel art at 3x, standing with its base on the point (cx, baseY).
func (g *Game) drawFxCup(dst *ebiten.Image, cx, baseY, fade float64) {
	const u = 3.0
	gold, dark, light := rgba(0xe8c040, uint8(255*fade)), rgba(0xa87c10, uint8(255*fade)), rgba(0xfff0a0, uint8(255*fade))
	r := func(px, py, pw, ph float64, c color.RGBA) {
		fillRect(dst, math.Round(cx+px*u), math.Round(baseY+py*u), pw*u, ph*u, c)
	}
	r(-5, -3, 10, 3, dark)   // base
	r(-2, -7, 4, 4, gold)    // stem
	r(-6, -17, 12, 10, gold) // bowl
	r(-5, -7, 10, 1, dark)
	r(-9, -16, 3, 6, gold) // handles
	r(6, -16, 3, 6, gold)
	r(-8, -15, 1, 4, dark)
	r(7, -15, 1, 4, dark)
	r(-4, -16, 2, 7, light) // shine
}
