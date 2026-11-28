package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// hellFlame: an animated pixel flame standing on (x,y), h pixels tall.
func (g *Game) hellFlame(dst *ebiten.Image, x, y, h, seed float64) {
	for i := -2; i <= 2; i++ {
		k := h * (1 - math.Abs(float64(i))*0.24) * (0.72 + 0.28*math.Sin(g.time*9+seed+float64(i)*1.9))
		k = math.Max(2, math.Round(k))
		fillRect(dst, math.Round(x)+float64(i)*2, math.Round(y-k), 2, k, rgb(0xe8481c))
		fillRect(dst, math.Round(x)+float64(i)*2, math.Round(y-k*0.7), 2, k*0.7, rgb(0xff9a28))
		if i >= -1 && i <= 1 {
			fillRect(dst, math.Round(x)+float64(i)*2, math.Round(y-k*0.4), 2, k*0.4, rgb(0xfff0a0))
		}
	}
}

// hellScene: the animated part of the map: the bubbling lava, the braziers and the torches.
func (g *Game) hellScene(dst *ebiten.Image) {
	for ri, r := range hellLava() {
		for i := 0; i < int(r.W*r.H/420); i++ {
			t := g.time*0.6 + float64(i)*0.37 + float64(ri)
			ph := t - math.Floor(t)
			x := r.X + 4 + math.Mod(float64(i)*47.3+ph*8, r.W-8)
			y := r.Y + 4 + math.Mod(float64(i)*29.7, r.H-8)
			a := uint8(200 * math.Sin(ph*math.Pi))
			fillRect(dst, g.wx(x), g.wy(y), 2, 1, alphaCol(rgb(0xfff0a0), a))
		}
	}
}

func (g *Game) hellFires(screen *ebiten.Image, items []drawItem) []drawItem {
	for i, b := range hellBraziers {
		b, i := b, i
		items = append(items, drawItem{b.Y, func() {
			fillRect(screen, g.wx(b.X)-14, g.wy(b.Y)-4, 28, 8, alphaCol(rgb(0xff5a1c), 30))
			g.hellFlame(screen, g.wx(b.X), g.wy(b.Y)-7, 13, float64(i)*1.3)
		}})
	}
	for i, t := range hellTorches {
		t, i := t, i
		items = append(items, drawItem{t.Y, func() { g.hellFlame(screen, g.wx(t.X), g.wy(t.Y)-3, 8, float64(i)*2.1+5) }})
	}
	// the fire beside the throne, higher while Satan is up
	for _, sg := range []float64{-1, 1} {
		sg := sg
		if sg == 1 && hellTwo() { // the pink throne stands there (hellItems2 lights its own)
			continue
		}
		items = append(items, drawItem{hellSeat.Y - 1, func() { g.hellFlame(screen, g.wx(hellSeatRed().X+sg*52), g.wy(hellSeat.Y-6), 16, sg*3) }})
	}
	items = append(items, drawItem{1, func() { g.hellScene(screen) }})
	return items
}

func (g *Game) hellHidesHUD() bool {
	return g.hell != nil && g.isHell() && g.hell.phase == hpEnd && g.hell.end.stage >= hesTransform
}

// hellListed: does the party list show EL INFIERNO? Only once it was WON (Progress.HellDone, v1.9.1; Progress.HellUnlocked, the
// old "offer accepted" mark, no longer shows the row), and only with one player. Before that the way in is Murrey (menu_murray.go).
func (g *Game) hellListed() bool {
	return g.progress.HellDone || hellForceListed
}

// hellRow: the row of the party list where hell is (after the island when that is listed); -1 when it is not listed.
func (g *Game) hellRow(shown int) int {
	if !g.hellListed() {
		return -1
	}
	return shown + 1 + boolI(g.jpListed())
}

// listRows: how many rows the party list has: the campaign, ALEATORIO, the island and hell.
func (g *Game) listRows(shown int) int {
	n := shown + 1
	if g.jpListed() {
		n++
	}
	if g.hellListed() {
		n++
	}
	return n
}

// ---- the screen over the world ----------------------------------------------------------------------------

const (
	hellBarX, hellBarY = 331.0, 42.0 // 25 segments centred on the 960 px screen
	hellSegW, hellSegG = 10.0, 2.0
)

func (g *Game) drawHellUI(dst *ebiten.Image) {
	h := g.hell
	if h == nil || !g.isHell() || g.mode == ModeMenu {
		return
	}
	if h.phase >= hpRise && h.phase <= hpDying {
		if h.b2 != nil {
			g.drawHell2Bars(dst)
		} else {
			g.drawSatanBar(dst)
		}
	}
	if h.b2 != nil {
		g.drawHell2Hint(dst)
	}
	g.drawHellMurrey(dst) // his cameo in the bottom right corner (hell_murray.go)
	if h.bannerT > 0 && h.banner != "" {
		g.drawHellBanner(dst, h.banner, h.banner2, uint8(255*math.Min(1, h.bannerT/0.5)))
	}
	if g.hellAnySkeleton() && h.phase == hpFight && !g.hellAnyFallen() {
		g.drawTextC(dst, tr("ESQUELETO: otro golpe y caes"), 480, hellBarY+42, rgb(0xe8e2cc), 1)
	}
	if h.phase == hpEnd {
		g.drawHellEndOver(dst)
	}
}

// drawSatanBar: SATÁN and his its 25 blows as 25 segments.
func (g *Game) drawSatanBar(dst *ebiten.Image) {
	h := g.hell
	w := hellSegW*hellSatanHP + hellSegG*(hellSatanHP-1)
	fillRect(dst, hellBarX-8, hellBarY-22, w+16, 52, rgba(0x05070e, 215))
	fillRect(dst, hellBarX-8, hellBarY-22, w+16, 1, rgba(0xc02828, 200))
	g.drawText(dst, tr("SATÁN"), hellBarX, hellBarY-16, rgb(0xff6a4a), 1)
	cnt := itoa(maxI(h.hp, 0)) + "/" + itoa(hellSatanHP)
	g.drawText(dst, cnt, hellBarX+w-g.textW(cnt, 1), hellBarY-16, rgb(0xf0e0a0), 1)
	for i := 0; i < hellSatanHP; i++ {
		x := hellBarX + float64(i)*(hellSegW+hellSegG)
		col := rgb(0x2a1218)
		if i < h.hp {
			col = rgb(0xd02a1c)
			if h.flashT > 0 {
				col = rgb(0xfff0c0)
			}
		}
		fillRect(dst, x, hellBarY, hellSegW, 12, col)
		if i < h.hp {
			fillRect(dst, x, hellBarY, hellSegW, 3, rgb(0xf05a3a))
		}
	}
}

var hellThumbImg *ebiten.Image

// hellThumb: the picture of the party list card (the painted background shrunk to 320x180 by nearest).
func hellThumb() *ebiten.Image {
	if hellThumbImg == nil {
		hellThumbImg = ebiten.NewImageFromImage(thumbShrink(paintHell().toRGBA()))
	}
	return hellThumbImg
}

// hellBannerY: the top of the box of the banner (3.2 s messages of the party of hell): on the floor, 12 px under the feet of
// the thrones and 12 px over the lava of the sides, never over the thrones (v1.9.2: it used to sit on their base).
const hellBannerY, hellBannerPadY, hellBannerGapY = 190.0, 5.0, 3.0

// hellBannerBox: the box of the banner (screen x, y, w, h) and the heights of its two lines (s1 at scale 2, s2 at scale 1).
func (g *Game) hellBannerBox(s1, s2 string) (bx, by, bw, bh, h1, h2 float64) {
	const padX = 14.0
	w1, h1 := g.bubbleFor(s1, 2, 0, 0, true)
	w, h := w1, h1
	if s2 != "" {
		var w2 float64
		w2, h2 = g.bubbleFor(s2, 1, 0, 0, true)
		w, h = math.Max(w1, w2), h1+hellBannerGapY+h2
	}
	bw, bh = w+2*padX, h+2*hellBannerPadY
	return math.Round(screenW/2 - bw/2), hellBannerY, bw, bh, h1, h2
}

// drawHellBanner: the banner in a dark box (paper) centred on the screen, its two lines sized and centred with bubbleFor and
// textInBox (crisp, whole scale, equal margins). a = the fade.
func (g *Game) drawHellBanner(dst *ebiten.Image, s1, s2 string, a uint8) {
	s1 = tr(s1)
	if s2 != "" {
		s2 = tr(s2)
	}
	bx, by, bw, bh, h1, h2 := g.hellBannerBox(s1, s2)
	fillRect(dst, bx, by, bw, bh, alphaCol(rgb(0x1a0404), uint8(float64(a)*0.8)))
	fillRect(dst, bx, by, bw, 1, alphaCol(rgb(0xff6040), a))
	fillRect(dst, bx, by+bh-1, bw, 1, alphaCol(rgb(0xff6040), a))
	g.textInBox(dst, s1, bx, by+hellBannerPadY, bw, h1, color.RGBA{0xff, 0x60, 0x40, a}, 2, true)
	if s2 != "" {
		g.textInBox(dst, s2, bx, by+hellBannerPadY+h1+hellBannerGapY, bw, h2, color.RGBA{0xf0, 0xe0, 0xa0, a}, 1, true)
	}
}
