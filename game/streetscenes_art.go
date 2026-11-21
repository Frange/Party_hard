package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Pixel art of the street scenes (streetscenes*.go): a few vehicles of their own painted with the vehicle kit of
// vehart.go (contour, three tones, turquoise glass, wheels with a rim), the cyclists, the sofa of the removal van and
// the small things drawn straight on the screen (ducks, the speed camera, litter, cans). Whole pixels, a short palette,
// no smoothing. The sprites are made once and cached; the anchor of each one is the middle of its base.

var sscnImgCache = map[string]PropImg{}

// sscnSprite: a cached sprite w x h (design pixels) painted by draw; the anchor is the middle of its base.
func sscnSprite(key string, w, h int, draw func(b *pixBuf)) PropImg {
	if pi, ok := sscnImgCache[key]; ok {
		return pi
	}
	b := newPix(w+2, h+2)
	b.ox, b.oy = 1, 1
	draw(b)
	sb := stylizeSprite(b.scaled(wk).outlinedSel(0.45))
	pi := PropImg{img: sb.img(), ox: math.Round((float64(w)/2 + 1) * wk), oy: math.Round(float64(h+1) * wk)}
	sscnImgCache[key] = pi
	return pi
}

// sscnBlit draws a sprite with its anchor on the world point (x, y), mirrored or not.
func (g *Game) sscnBlit(dst *ebiten.Image, pi PropImg, x, y float64, mirror bool) {
	if pi.img == nil {
		return
	}
	sx, sy := g.wx(x), g.wy(y)
	w := float64(pi.img.Bounds().Dx())
	op := &ebiten.DrawImageOptions{}
	if mirror {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(w, 0)
		op.GeoM.Translate(math.Round(sx-(w-pi.ox)), math.Round(sy-pi.oy))
	} else {
		op.GeoM.Translate(math.Round(sx-pi.ox), math.Round(sy-pi.oy))
	}
	dst.DrawImage(pi.img, op)
}

// sscnDrawProp: a vehicle of the props (car, boxtruck, icetruck...) pointing where it drives.
func (g *Game) sscnDrawProp(dst *ebiten.Image, name string, v int, x, y float64, right bool) {
	if g.as == nil {
		return
	}
	imgs := g.as.props[name]
	if len(imgs) == 0 {
		return
	}
	g.sscnBlit(dst, imgs[v%len(imgs)], x, y, vehMirror(name, right))
}

// sscnPx: a rectangle of whole pixels on the screen at a world point.
func (g *Game) sscnPx(dst *ebiten.Image, x, y, w, h float64, col color.RGBA) {
	fillRect(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), w, h, col)
}

// ---- the sprites (nose on the RIGHT unless said otherwise) --------------------------------------------------

// sscnSofaImg: the sofa tied on the roof of the removal van (and the one that falls), 30x13.
func sscnSofaImg() PropImg {
	return sscnSprite("sofa", 30, 13, func(b *pixBuf) {
		cl, cd, ch := c(0x3e8a6a), c(0x2a6a4e), c(0x5aae8a)
		b.rect(1, 1, 28, 6, cl) // back
		b.rect(1, 1, 28, 1, ch)
		b.rect(0, 5, 5, 6, cd) // arms
		b.rect(25, 5, 5, 6, cd)
		b.rect(4, 6, 22, 5, cl) // seat
		b.rect(4, 6, 22, 1, ch)
		b.rect(14, 6, 1, 5, cd)
		b.rect(2, 11, 2, 2, c(0x3a2a1a)) // feet
		b.rect(26, 11, 2, 2, c(0x3a2a1a))
	})
}

// sscnSweeperImg: the municipal street sweeper, 54x34 (the brushes are drawn spinning by the scene).
func sscnSweeperImg() PropImg {
	return sscnSprite("sweeper", 54, 34, func(b *pixBuf) {
		vaBuild(b, 54, func(t *pixBuf) {
			body, stripe := c(0xf4f4f0), c(0x2a9a5a)
			t.rect(2, 10, 30, 18, body) // the hopper
			t.rect(2, 10, 30, 1, shade(body, 1.1))
			t.rect(2, 24, 30, 4, shade(body, 0.86))
			t.rect(2, 19, 30, 3, stripe)
			vaRibs(t, 2, 10, 31, 19, 5, shade(body, 0.86))
			t.rect(32, 4, 18, 24, body) // the cab
			t.rect(32, 4, 18, 1, shade(body, 1.15))
			t.rect(35, 6, 12, 9, vaGlassC)
			t.set(37, 12, vaShineC)
			t.set(38, 11, vaShineC)
			t.set(39, 10, vaShineC)
			t.rect(32, 19, 18, 3, stripe)
			t.rect(49, 20, 2, 2, vaHeadC)
			t.rect(39, 1, 4, 3, vaAmberC) // the beacon
			t.rect(40, 0, 2, 1, c(0xffc860))
			t.rect(2, 21, 2, 3, vaTailC)
			t.rect(14, 28, 26, 2, vaSkirtC)
			vaWheel(t, 10, 29, 4.5, vaRimC)
			vaWheel(t, 42, 29, 4.5, vaRimC)
		}, nil)
	})
}

// sscnPizzaImg: the pizza moped with its rider and the box behind him, 32x30; fallen = lying on its side.
func sscnPizzaImg(fallen bool) PropImg {
	if fallen {
		return sscnSprite("pizzafall", 32, 12, func(b *pixBuf) {
			red := c(0xd83a2a)
			b.rect(4, 4, 22, 5, red)
			b.rect(4, 4, 22, 1, shade(red, 1.3))
			b.rect(24, 2, 6, 3, c(0x3a3a46)) // handlebar
			b.ellipse(5, 9, 3, 2.5, vaTyre)
			b.ellipse(26, 9, 3, 2.5, vaTyre)
			b.rect(10, 9, 8, 2, c(0x5a5e68))
		})
	}
	return sscnSprite("pizza", 32, 30, func(b *pixBuf) {
		vaBuild(b, 0, func(t *pixBuf) {
			red, skin := c(0xd83a2a), c(0xe8b890)
			t.rect(3, 9, 10, 8, c(0xc8a060)) // the box on the back
			t.rect(3, 9, 10, 1, c(0xe8c890))
			t.rect(5, 12, 6, 2, red)
			t.rect(8, 17, 16, 5, red) // body of the moped
			t.rect(8, 17, 16, 1, shade(red, 1.3))
			t.rect(23, 8, 3, 12, red) // front shield
			t.rect(24, 6, 4, 2, c(0x3a3a46))
			t.rect(26, 12, 2, 2, vaHeadC)
			t.rect(13, 15, 8, 2, c(0x2a2a34)) // seat
			// the rider
			t.rect(14, 6, 5, 9, c(0x2a3a8a)) // jacket
			t.rect(18, 8, 6, 2, c(0x2a3a8a)) // arm to the handlebar
			t.rect(15, 1, 5, 5, red)         // helmet
			t.rect(19, 3, 2, 2, skin)
			t.rect(15, 15, 5, 3, c(0x2a2a34)) // leg
			vaWheel(t, 9, 25, 4, vaRimC)
			vaWheel(t, 25, 25, 4, vaRimC)
		}, nil)
	})
}

// sscnWeddingImg: the white wedding car (nose on the LEFT, like the plain car), with a bow and ribbons.
func sscnWeddingImg() PropImg {
	return sscnSprite("wedding", 66, 36, func(b *pixBuf) {
		vaBuild(b, 66, func(t *pixBuf) {
			vaSedanSide(t, vaCar{body: c(0xf2f0ec), rim: c(0xe8d080)})
			t.rect(3, 22, 60, 1, c(0xf0a0c0))
		}, func(t *pixBuf) {
			pink, pinkD := c(0xf27aa8), c(0xc84a7a)
			t.line(4, 18, 16, 17, pink) // ribbons on the bonnet
			t.line(4, 18, 16, 10, pink)
			t.rect(14, 8, 5, 3, pink) // the bow on the windscreen
			t.rect(16, 9, 1, 1, pinkD)
			t.rect(13, 7, 2, 2, pink)
			t.rect(18, 7, 2, 2, pink)
		})
	})
}

// sscnCyclistImg: a cyclist of the peloton (jersey colour k), 2 pedalling frames, 26x26.
func sscnCyclistImg(k, f int) PropImg {
	key := "cyc" + string(rune('0'+k)) + string(rune('0'+f))
	return sscnSprite(key, 26, 26, func(b *pixBuf) {
		jersey := c([]uint32{0xe8c020, 0x2a6ad8, 0xd83a3a, 0x3aa65a, 0xf27aa8, 0xf4f4f0}[k%6])
		frame := c([]uint32{0x3a3a46, 0xd83a3a, 0x2a6ad8}[k%3])
		skin := c([]uint32{0xe8b890, 0xc89870, 0x8a5a3a}[k%3])
		vaWheel(b, 5, 21, 4.5, vaRimC)
		vaWheel(b, 21, 21, 4.5, vaRimC)
		b.line(5, 21, 12, 21, frame)
		b.line(12, 21, 20, 13, frame)
		b.line(9, 13, 20, 13, frame)
		b.line(5, 21, 9, 13, frame)
		b.line(21, 21, 20, 12, frame)
		b.rect(19, 10, 4, 1, c(0x2a2a30)) // handlebar
		b.rect(8, 12, 3, 1, c(0x2a2a30))  // saddle
		// the rider, bent over the bars
		b.rect(9, 6, 8, 5, jersey)
		b.rect(16, 7, 4, 2, jersey)
		b.rect(19, 9, 2, 2, skin)
		b.rect(16, 2, 5, 4, skin)
		b.rect(15, 1, 6, 2, shade(jersey, 0.8)) // helmet
		b.rect(9, 11, 3, 2, c(0x2a2a34))        // shorts
		knee := [2][2]int{{14, 15}, {11, 18}}[f%2]
		foot := [2][2]int{{12, 22}, {14, 18}}[f%2]
		b.line(10, 12, knee[0], knee[1], skin)
		b.line(knee[0], knee[1], foot[0], foot[1], skin)
		b.rect(foot[0], foot[1], 2, 1, c(0x2a2a30))
	})
}

// sscnUnicycleImg: the one on a unicycle at the back, 2 frames, 14x34.
func sscnUnicycleImg(f int) PropImg {
	return sscnSprite("uni"+string(rune('0'+f)), 14, 34, func(b *pixBuf) {
		skin, shirt := c(0xe8b890), c(0x8a3ad0)
		vaWheel(b, 7, 28, 5, vaRimC)
		b.rect(6, 17, 2, 11, c(0x9aa0aa))
		b.rect(4, 16, 6, 2, c(0x2a2a30))
		b.rect(4, 7, 6, 9, shirt)
		b.rect(5, 2, 5, 5, skin)
		b.rect(4, 1, 7, 2, c(0xe8c020)) // a little cap
		b.rect(1, 9, 3, 1, skin)        // arms out for balance
		b.rect(10, 8, 3, 1, skin)
		if f%2 == 0 {
			b.rect(4, 18, 2, 6, c(0x2a2a34))
			b.rect(9, 20, 2, 6, c(0x2a2a34))
		} else {
			b.rect(4, 20, 2, 6, c(0x2a2a34))
			b.rect(9, 18, 2, 6, c(0x2a2a34))
		}
	})
}

// ---- small things drawn straight on the screen ---------------------------------------------------------------

// sscnDrawDuck: the duck (big) or a duckling at a world point, looking right (fx 1) or left (fx -1), seen from the
// front or from behind (down: walking down the screen), waddling.
func (g *Game) sscnDrawDuck(dst *ebiten.Image, p Vec, big bool, down bool, fx float64, step float64) {
	x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y))
	bob := float64(int(step) % 2)
	px := func(dx, dy, w, h float64, col color.RGBA) {
		if fx < 0 {
			dx = -dx - w + 1
		}
		fillRect(dst, x+dx, y+dy, w, h, col)
	}
	body, dark, beak := c(0xf4f0e0), c(0xb8b0a0), c(0xf0a020)
	if !big {
		body, dark = c(0xf8e050), c(0xd0b030)
	}
	px(-4, 0, 8, 2, color.RGBA{0, 0, 0, 60}) // shadow
	if big {
		px(-4, -7-bob, 9, 6, body)
		px(-4, -2-bob, 9, 1, dark)
		px(-5, -6-bob, 1, 2, body) // the tail
		px(3, -11-bob, 4, 4, body)
		px(5, -10-bob, 1, 1, c(0x15151b))
		px(7, -9-bob, 2, 1, beak)
		if !down {
			px(3, -11-bob, 4, 2, c(0x3a8a5a)) // seen from behind: the green head
		}
		px(-2+bob*2, -1, 2, 1, beak)
		px(1-bob*2, -1, 2, 1, beak)
		return
	}
	px(-2, -4-bob, 5, 3, body)
	px(1, -6-bob, 3, 2, body)
	px(2, -6-bob, 1, 1, c(0x15151b))
	px(4, -5-bob, 1, 1, beak)
	px(-2, -1, 4, 1, dark)
}

// sscnDrawRadar: the speed camera on its tripod at a world point (flash: the lamp is lit).
func (g *Game) sscnDrawRadar(dst *ebiten.Image, p Vec, facingRight, flash bool) {
	x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y))
	leg := c(0x3a3a44)
	fillRect(dst, x-5, y-1, 2, 1, leg)
	fillRect(dst, x+4, y-1, 2, 1, leg)
	fillRect(dst, x-4, y-6, 2, 5, leg)
	fillRect(dst, x+3, y-6, 2, 5, leg)
	fillRect(dst, x, y-14, 1, 13, leg)
	fillRect(dst, x-5, y-23, 11, 9, c(0x15151b)) // the box
	fillRect(dst, x-4, y-22, 9, 7, c(0x5a5e68))
	fillRect(dst, x-4, y-22, 9, 1, c(0x8a8e98))
	lx := x + 3
	if !facingRight {
		lx = x - 4
	}
	fillRect(dst, lx, y-20, 2, 3, c(0x2a2a30)) // the lens
	lamp := c(0x8a2020)
	if flash {
		lamp = c(0xfff8e0)
	}
	fillRect(dst, x-2, y-26, 5, 3, lamp)
	if flash {
		for _, d := range [][4]float64{{-10, -22, 4, 1}, {7, -22, 4, 1}, {-1, -32, 1, 4}, {-8, -29, 2, 2}, {7, -29, 2, 2}} {
			fillRect(dst, x+d[0], y+d[1], d[2], d[3], c(0xfff8e0))
		}
	}
}

// sscnDrawLitter: a leaf (k even) or a paper cup on the road.
func (g *Game) sscnDrawLitter(dst *ebiten.Image, p Vec, k int) {
	x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y))
	switch k % 3 {
	case 0:
		fillRect(dst, x-2, y-1, 4, 2, c(0xc87a2a))
		fillRect(dst, x-1, y-2, 2, 1, c(0xe0a040))
	case 1:
		fillRect(dst, x-2, y-1, 4, 2, c(0x9a6a2a))
		fillRect(dst, x+2, y-1, 1, 1, c(0x6a4a1a))
	default:
		fillRect(dst, x-1, y-4, 3, 4, c(0xf4f4f0))
		fillRect(dst, x-1, y-4, 3, 1, c(0xd83a3a))
	}
}

// sscnDrawPizzaBox: the pizza box (flying, lying on the road or carried), 8x3.
func (g *Game) sscnDrawPizzaBox(dst *ebiten.Image, p Vec, up float64) {
	x, y := math.Round(g.wx(p.X)), math.Round(g.wy(p.Y)-up)
	if up < 1 {
		fillRect(dst, x-4, y, 9, 2, color.RGBA{0, 0, 0, 60})
	}
	fillRect(dst, x-4, y-3, 9, 3, c(0xc8a060))
	fillRect(dst, x-4, y-3, 9, 1, c(0xe8c890))
	fillRect(dst, x-1, y-2, 3, 1, c(0xd83a2a))
}

// sscnDrawLSign: the white roof sign of the driving school with its big L.
func (g *Game) sscnDrawLSign(dst *ebiten.Image, x, y float64) {
	sx, sy := math.Round(g.wx(x)), math.Round(g.wy(y))
	fillRect(dst, sx-5, sy-9, 11, 9, c(0x15151b))
	fillRect(dst, sx-4, sy-8, 9, 7, c(0x2a5ad8))
	fillRect(dst, sx-2, sy-7, 2, 5, c(0xf4f4f6))
	fillRect(dst, sx-2, sy-3, 5, 2, c(0xf4f4f6))
}

// sscnDrawCans: the tin cans tied to the back bumper of the wedding car, bouncing on their strings.
func (g *Game) sscnDrawCans(dst *ebiten.Image, x, y, dir, t float64) {
	sx, sy := math.Round(g.wx(x)), math.Round(g.wy(y))
	for i := 0; i < 4; i++ {
		cx := sx - dir*float64(8+i*7)
		bounce := float64(int(t*14+float64(i)*1.7) % 3)
		if bounce == 2 {
			bounce = 0
		}
		cy := sy - 3 - bounce
		// the string, pixel by pixel from the bumper
		n := int(math.Abs(cx - sx))
		for k := 0; k < n; k += 2 {
			fillRect(dst, sx-dir*float64(k), sy-8+float64(k)*(cy-sy+8)/float64(n), 1, 1, c(0xd8d8d0))
		}
		fillRect(dst, cx-2, cy-4, 4, 4, c(0xb8bcc8))
		fillRect(dst, cx-2, cy-4, 4, 1, c(0xe8ecf0))
		fillRect(dst, cx-2, cy-1, 4, 1, c(0x7a7e88))
	}
}
