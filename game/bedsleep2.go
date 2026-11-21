package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Extras of the sleepers (bedsleep.go): the empty bed, sitting up, the pillow over the head, the dream cloud.

func (g *Game) sleeperLayoutOf(who int) sleepLayout {
	if who == 0 {
		return sleepLayout1P()
	}
	return sleepLayout2P(who - 1)
}

// sleeperEmptyBed: nobody in bed; the blanket lies flat (made) or, in the intro, thrown back to the foot.
func (g *Game) sleeperEmptyBed(dst *ebiten.Image, who int, main, light, dark color.RGBA) {
	l := g.sleeperLayoutOf(who)
	r := sleepRasterFor(who, l)
	p := sleepPoses[pBack]
	if g.mode == ModeIntro {
		p.cover = 33 // he threw it off
		p.slope = 0.35
	}
	d := sleepDraw{look: sleepLookOf(nil), main: main, light: light, dark: dark, pillowCol: rgb(0xa2aabb), empty: true, stripeEvery: stripeOf(who)}
	renderSleeper(r, p, d)
	r.draw(dst, l)
}

func stripeOf(who int) float64 {
	if who == 0 {
		return 22
	}
	return 14
}

// sleeperSitBlanket: the blanket over the legs of somebody who sits up (his sprite is drawn first, by the caller).
func (g *Game) sleeperSitBlanket(dst *ebiten.Image, who int, main, light, dark color.RGBA) {
	l := g.sleeperLayoutOf(who)
	r := sleepRasterFor(who, l)
	p := sleepPoses[pBack]
	p.cover = 8
	p.covU = -3
	d := sleepDraw{look: sleepLookOf(nil), main: main, light: light, dark: dark, pillowCol: rgb(0xa2aabb), sitting: true, stripeEvery: stripeOf(who)}
	renderSleeper(r, p, d)
	r.draw(dst, l)
}

// sitterOne: the hero of the one player room sits up against the headboard (his own look, any skin).
func (g *Game) sitterOne(dst *ebiten.Image, cs *CharSet, sit float64) {
	if cs == nil {
		return
	}
	y := 372 + (1-sit)*40
	g.sceneChar(dst, cs, AnimIdle, DirDown, 0, 430, y, 3.6, 1, 0, 0, [3]float32{1, 1, 1})
	g.yawn(dst, 430, y-3.6*34, sit)
}

// yawn: a cartoon yawn over the sitter's head (a wide mouth and the lines of the stretch), only while he sits up.
func (g *Game) yawn(dst *ebiten.Image, x, y, sit float64) {
	if sit < 0.9 {
		return
	}
	k := math.Sin(g.time*5) * 0.5
	c := rgba(0xf8f4e8, 230)
	for i := -1; i <= 1; i++ {
		fillRect(dst, x+float64(i)*14-1, y-12-math.Abs(float64(i))*4+k, 2, 8, c)
	}
}

// pillowOverHead draws the pillow that he pulls over his head (p 0..1), centred on the pillow of the bed.
func pillowOverHead(dst *ebiten.Image, hx, p float64) {
	w, h := 58.0, 70.0
	py := twoBedCenterY - h/2 - 14*(1-p)
	fillRect(dst, hx-w/2, py, w, h, rgb(0xd8dee8))
	fillRect(dst, hx-w/2, py, w, 4, rgb(0xf0f4fa))
	fillRect(dst, hx-w/2, py+h-5, w, 5, rgb(0xa8b0c2))
	fillRect(dst, hx-w/2, py, 4, h, rgb(0xb8c0d0))
}

// dreamCloud: a thought balloon with a little picture (n picks it): sheep, pizza, note, star, heart, cake.
func (g *Game) dreamCloud(dst *ebiten.Image, x, y, t float64, n int) {
	bob := math.Round(math.Sin(t*1.7) * 2)
	y += bob
	white, edge := rgb(0xf6f4fc), rgb(0x2a2440)
	for i, c := range [][3]float64{{-3, 3, 3}, {-9, 11, 4}, {-17, 19, 5}} { // the trail of little bubbles
		_ = i
		filledEllipse(dst, math.Round(x+c[0]-4), math.Round(y+36+c[1]*0.5), c[2]+1, c[2]+1, edge)
		filledEllipse(dst, math.Round(x+c[0]-4), math.Round(y+36+c[1]*0.5), c[2], c[2], white)
	}
	filledEllipse(dst, x, y, 36, 26, edge)
	filledEllipse(dst, x, y, 35, 25, white)
	filledEllipse(dst, x-24, y+4, 17, 16, white)
	filledEllipse(dst, x+24, y+4, 17, 16, white)
	dreamIcon(dst, math.Round(x), math.Round(y), n%6, t)
}

func dreamIcon(dst *ebiten.Image, x, y float64, kind int, t float64) {
	f := func(dx, dy, w, h float64, c uint32) { fillRect(dst, x+dx, y+dy, w, h, rgb(c)) }
	switch kind {
	case 0: // a sheep
		f(-8, -6, 16, 10, 0xe8e8f0)
		f(-10, -3, 4, 6, 0xe8e8f0)
		f(6, -4, 4, 6, 0xe8e8f0)
		f(8, -2, 6, 6, 0x2a2a30)
		f(-7, 4, 2, 5, 0x2a2a30)
		f(4, 4, 2, 5, 0x2a2a30)
	case 1: // pizza
		f(-9, -7, 18, 6, 0xe8b040)
		f(-7, -1, 14, 5, 0xe8b040)
		f(-4, 4, 8, 4, 0xe8b040)
		f(-5, -5, 3, 3, 0xc83020)
		f(2, -4, 3, 3, 0xc83020)
		f(-1, 1, 3, 3, 0xc83020)
	case 2: // a note
		f(-3, -9, 3, 14, 0x2a2440)
		f(-3, -9, 9, 3, 0x2a2440)
		f(-8, 2, 7, 5, 0x2a2440)
	case 3: // a star
		f(-1, -9, 3, 17, 0xf0c030)
		f(-9, -1, 19, 3, 0xf0c030)
		f(-5, -5, 11, 11, 0xf8d860)
	case 4: // a heart
		f(-8, -6, 7, 6, 0xe03a5a)
		f(2, -6, 7, 6, 0xe03a5a)
		f(-8, -2, 17, 5, 0xe03a5a)
		f(-5, 3, 11, 3, 0xe03a5a)
		f(-2, 6, 5, 3, 0xe03a5a)
	default: // a cake with a candle
		f(-9, 0, 18, 9, 0xe8a0b8)
		f(-9, 6, 18, 3, 0xa86878)
		f(-1, -8, 2, 8, 0xf8f0e0)
		f(-1, -11-math.Round(math.Sin(t*9)), 2, 3, 0xf8b020)
	}
}
