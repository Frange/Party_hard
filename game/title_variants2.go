package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Titles 16..30 (v1.9.201): little gags that happen in the free parts of the screen (the two side strips, the band above the
// logo and the floor under the subtitle). Each one is a backdrop (bg) plus actors (fg) that are drawn on a see-through layer;
// the layer is cleared over the logo and over the subtitle + tribute (titleZones) before it is put on the screen, so nothing
// of the actors can cover or touch them. No text of its own: the pictures are made of rectangles, discs and lines on whole pixels.
// Everything depends on the time t alone (a capture at tick N is the same on every run).
// ---------------------------------------------------------------------------

var titleOverlay *ebiten.Image

var titleActorRuns int // how many times a layer of actors was put on the screen (the tests count them)

// titleZones: the rectangles where nothing of the actors may be: the logo (with its bounce) and the subtitle + tribute.
func titleZones() []image.Rectangle {
	x0, y0, x1, y1 := titleSubZone()
	return []image.Rectangle{
		image.Rect(int(screenW/2-176), int(titleY-86), int(screenW/2+176), int(titleY+140)),
		image.Rect(int(x0), int(y0), int(math.Ceil(x1)), int(math.Ceil(y1))),
	}
}

// titleActors: draws fn on the see-through layer, empties the zones of the logo and the subtitle and puts it over dst.
func titleActors(dst *ebiten.Image, fn func(o *ebiten.Image)) {
	if titleOverlay == nil {
		titleOverlay = ebiten.NewImage(screenW, screenH)
	}
	titleActorRuns++
	o := titleOverlay
	o.Clear()
	fn(o)
	for _, r := range titleZones() {
		o.SubImage(r).(*ebiten.Image).Clear()
	}
	dst.DrawImage(o, nil)
}

// ---- small tools -----------------------------------------------------------------------------------------------------

func tkR(o *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	fillRect(o, math.Round(x), math.Round(y), math.Max(1, math.Round(w)), math.Max(1, math.Round(h)), c)
}

func tkD(o *ebiten.Image, x, y, r float64, c color.RGBA) {
	fillDisc(o, math.Round(x), math.Round(y), r, c)
}

func tkL(o *ebiten.Image, x0, y0, x1, y1, th float64, c color.RGBA) {
	titleLine(o, x0, y0, x1, y1, th, c)
}

// tkE: an ellipse on whole pixels.
func tkE(o *ebiten.Image, x, y, rx, ry float64, c color.RGBA) {
	titleEllipse(o, math.Round(x), math.Round(y), rx, ry, c)
}

// tkSub: the part of the layer inside a rectangle (drawing into it is clipped there).
func tkSub(o *ebiten.Image, x0, y0, x1, y1 float64) *ebiten.Image {
	return o.SubImage(image.Rect(int(x0), int(y0), int(x1), int(y1))).(*ebiten.Image)
}

// tkPh: how far t is between a and b, 0..1.
func tkPh(t, a, b float64) float64 { return clampF((t-a)/(b-a), 0, 1) }

// tkKey: linear interpolation between key frames {t, value} (sorted by t).
func tkKey(t float64, k [][2]float64) float64 {
	if t <= k[0][0] {
		return k[0][1]
	}
	for i := 1; i < len(k); i++ {
		if t <= k[i][0] {
			return lerp(k[i-1][1], k[i][1], (t-k[i-1][0])/(k[i][0]-k[i-1][0]))
		}
	}
	return k[len(k)-1][1]
}

var (
	tkSkin  = rgb(0xf0c08a)
	tkHair  = rgb(0x3a2418)
	tkShoe  = rgb(0x201820)
	tkWhite = rgb(0xf4f0ff)
)

// tkFig: a little guest made of a few lines: hip position, lean of the body and the angle of every limb (0 = hanging down,
// +x side positive, in radians, relative to the body).
type tkFig struct {
	x, y           float64
	ang            float64
	aL, aR, lL, lR float64
	shirt, pants   color.RGBA
	hat            uint32 // a party hat of this colour (0: none)
	hair           color.RGBA
}

func tkDir(phi float64) (float64, float64) { return math.Sin(phi), math.Cos(phi) }

// head: where the head is.
func (f tkFig) head() (float64, float64) {
	return f.x + 25*math.Sin(f.ang), f.y - 25*math.Cos(f.ang)
}

func tkDraw(o *ebiten.Image, f tkFig) {
	if f.hair.A == 0 {
		f.hair = tkHair
	}
	sx, sy := f.x+16*math.Sin(f.ang), f.y-16*math.Cos(f.ang)
	for i, a := range []float64{f.lL, f.lR} {
		dx, dy := tkDir(a - f.ang)
		ex, ey := f.x+dx*14, f.y+dy*14
		tkL(o, f.x+float64(i*2-1), f.y, ex, ey, 4, f.pants)
		tkD(o, ex, ey, 3, tkShoe)
	}
	tkL(o, f.x, f.y, sx, sy, 8, f.shirt)
	for _, a := range []float64{f.aL, f.aR} {
		dx, dy := tkDir(a - f.ang)
		ex, ey := sx+dx*13, sy+dy*13
		tkL(o, sx, sy, ex, ey, 3, f.shirt)
		tkD(o, ex, ey, 2, tkSkin)
	}
	hx, hy := f.head()
	tkD(o, hx, hy, 7, f.hair)
	tkD(o, hx, hy+1, 6, tkSkin)
	if f.hat != 0 {
		ux, uy := math.Sin(f.ang), -math.Cos(f.ang)
		for k := 0; k < 10; k++ {
			w := float64(10-k) * 0.7
			tkR(o, hx+ux*(6+float64(k))-w/2, hy+uy*(6+float64(k))-1, w, 2, rgb(f.hat))
		}
	}
}

// tkBgNight: a backdrop: a vertical gradient, optional stars, an optional floor from floorY and optional bunting along the top.
func tkBgNight(top, bot uint32, floorY float64, floorCol uint32, stars, bunting bool) func(*Game, *ebiten.Image, *titleState) {
	return func(g *Game, dst *ebiten.Image, ti *titleState) {
		t := ti.t
		titleGrad(dst, top, bot)
		if stars {
			for i := 0; i < 60; i++ {
				if math.Sin(t*3+float64(i)*1.9) > 0.75 {
					continue
				}
				x, y := math.Round(thf(i, 1)*screenW), math.Round(thf(i, 2)*floorY)
				if !titleKeepOut(x, y, 2) {
					fillRect(dst, x, y, 2, 2, rgb(0xb8b0e0))
				}
			}
		}
		if floorY < screenH {
			fillRect(dst, 0, floorY, screenW, screenH-floorY, rgb(floorCol))
			fillRect(dst, 0, floorY, screenW, 2, shade(rgb(floorCol), 1.6))
		}
		if bunting {
			for i := 0; i < 24; i++ {
				x := float64(i) * 40
				y := math.Round(8 + 6*math.Sin(float64(i)*0.9+t*1.5))
				fillRect(dst, x, y, 40, 1, rgb(0x8a80a8))
				for k := 0; k < 8; k++ {
					fillRect(dst, x+4+float64(k)*3, y+1+float64(k), 24-float64(k)*6, 1, rgb(titleRainbow[(i+k/4)%len(titleRainbow)]))
				}
			}
		}
	}
}

// tkLedge: a wooden ledge at y = 328 along the left and/or the right strip (its feet line is 328, above the subtitle zone):
// the gags of the strips stand on it, so nothing has to cross the zone of the subtitle.
func tkLedge(o *ebiten.Image, left, right bool) {
	for i, on := range []bool{left, right} {
		if !on {
			continue
		}
		x := 0.0
		if i == 1 {
			x = 664
		}
		tkR(o, x, 328, 296, 6, rgb(0x5a3a2a))
		tkR(o, x, 328, 296, 2, rgb(0x8a5a3a))
	}
}

// tkConfetti: bits thrown from (x0,y0) at time t0 that fall until they rest on the floor and fade.
func tkConfetti(o *ebiten.Image, t, t0, x0, y0 float64, n int, speed, floor float64, seed int) {
	dt := t - t0
	if dt < 0 {
		return
	}
	for i := 0; i < n; i++ {
		a := thf(i, seed) * 2 * math.Pi
		v := 40 + thf(i, seed+1)*speed
		x := x0 + math.Cos(a)*v*dt
		y := y0 + math.Sin(a)*v*dt - 90*dt + 0.5*520*dt*dt
		if y > floor-3 {
			y = floor - 3 - thf(i, seed+2)*5
			x = x0 + math.Cos(a)*v*math.Min(dt, 0.9)
		}
		al := clampF(1.6-dt/4.5, 0, 1)
		if al > 0 {
			tkR(o, x, y, 4+float64(i%3), 4, fadeC(titleRainbow[i%len(titleRainbow)], al))
		}
	}
}

// ---- 16: piñata ------------------------------------------------------------------------------------------------------

var titleBgPinata = tkBgNight(0x1a0a30, 0x3a1450, 500, 0x2a1030, false, true)

func titleFgPinata(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		const tb = 2.45
		ax, L := 170.0, 215.0
		a := 0.0
		if t < tb {
			a = (0.30 + 0.12*tkPh(t, 1.9, 2.0)) * math.Sin(t*3.4)
		}
		px, py := ax+L*math.Sin(a), L*math.Cos(a)
		// the batter: wind up, swing, hit twice
		th := tkKey(t, [][2]float64{{0, 1.3}, {0.9, 1.3}, {1.5, 2.0}, {1.9, 1.0}, {2.1, 1.6}, {2.2, 2.1}, {tb, 1.0}, {2.9, 1.7}, {4, 1.4}})
		gx, hipY := 100.0, 314.0
		tkLedge(o, true, false)
		hx, hy := gx+10, hipY-16
		cel := 0.0
		if t > tb+0.5 {
			cel = math.Abs(math.Sin(t * 7))
		}
		tkL(o, hx, hy, hx+math.Cos(th)*88, hy-math.Sin(th)*88, 4, rgb(0xc89040))
		tkDraw(o, tkFig{x: gx, y: hipY, aL: 2.5 + cel*0.8, aR: 1.9 + 0.5*math.Cos(th), lL: -0.1, lR: 0.2, shirt: rgb(0x30a0e0), pants: rgb(0x303060), hat: 0xff5ab4})
		if t < tb {
			tkL(o, ax, 0, px, py-24, 2, rgb(0x9a8060))
			for i := 0; i < 8; i++ { // the body in stripes
				tkR(o, px-28+float64(i)*7, py-14, 7, 28, rgb(titleRainbow[i%6]))
			}
			tkR(o, px+20, py-26, 18, 18, rgb(titleRainbow[1]))
			tkR(o, px+36, py-20, 8, 8, rgb(titleRainbow[0]))
			tkR(o, px+22, py-34, 4, 9, rgb(titleRainbow[2]))
			tkR(o, px+30, py-34, 4, 9, rgb(titleRainbow[2]))
			tkD(o, px+30, py-20, 2, rgb(0x201820))
			for _, lx := range []float64{-24, -12, 8, 20} {
				tkR(o, px+lx, py+14, 5, 10, rgb(0x6a3a8a))
			}
			for k := 0; k < 4; k++ { // the fringe of the tail
				tkR(o, px-34-float64(k)*2, py-12+float64(k)*5, 8, 3, rgb(titleRainbow[(k+3)%6]))
			}
		} else {
			tkL(o, ax, 0, ax+3, 90, 2, rgb(0x9a8060))
			tkConfetti(o, t, tb, px, py, 90, 330, 326, 5)
		}
	})
}

// ---- 17: birthday cake -----------------------------------------------------------------------------------------------

var titleBgCake = tkBgNight(0x200c26, 0x4a1c40, 500, 0x2c1230, false, true)

func titleFgCake(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		cx, base := 800.0, 328.0
		tkLedge(o, false, true)
		tkR(o, cx-90, base-8, 180, 8, rgb(0xe8e0f0)) // the plate
		tkR(o, cx-76, base-52, 152, 44, rgb(0xd04a7a))
		tkR(o, cx-50, base-92, 100, 40, rgb(0xf0d8a8))
		for i := 0; i < 8; i++ { // the cream drips
			tkR(o, cx-76+float64(i)*20, base-52, 12, 10+float64(i%3)*5, tkWhite)
		}
		for i := 0; i < 5; i++ {
			tkR(o, cx-50+float64(i)*20+4, base-92, 12, 8+float64(i%2)*4, tkWhite)
		}
		for i := 0; i < 5; i++ { // five candles, lit one by one, blown out at 3.4 s
			x := cx - 40 + float64(i)*20
			tkR(o, x-2, base-124, 5, 32, rgb(titleRainbow[i]))
			off := 3.4 + 0.06*float64(i)
			if t > 0.6+0.35*float64(i) && t < off {
				lean := 0.0
				if t > 3.1 {
					lean = -4 * math.Min(1, (t-3.1)*3)
				}
				fh := 9 + thf(int(t*20), i)*4
				tkE(o, x+lean/2, base-124-fh/2-1, 3, fh/2, rgb(0xff9030))
				tkE(o, x+lean/2, base-124-fh/2+1, 1, fh/3, rgb(0xffe070))
			} else if t >= off && t < 6.5 {
				u := t - 3.4
				for k := 0; k < 3; k++ { // smoke
					m := math.Mod(u*30+float64(k)*14, 60)
					tkD(o, x+math.Sin(u*3+float64(k+i))*5, base-130-m, 3, fadeC(0xb0a8c8, 0.5*(1-m/60)))
				}
			}
		}
		// the guest blows, then cheers
		arms := 0.3
		if t > 3.8 {
			arms = 2.6 + 0.4*math.Sin(t*8)
		}
		gx := 684.0
		tkDraw(o, tkFig{x: gx, y: 314, ang: 0.12, aL: arms, aR: arms, lL: -0.1, lR: 0.1, shirt: rgb(0x40c870), pants: rgb(0x303060), hat: 0xffd030})
		if t > 2.7 && t < 3.6 {
			for k := 0; k < 3; k++ {
				u := math.Mod(t*3+float64(k)*0.33, 1)
				tkR(o, gx+16+u*40, 282+float64(k)*6, 12, 2, fadeC(0xd0c8f0, 1-u))
			}
		}
	})
}

// ---- 18: UFO ---------------------------------------------------------------------------------------------------------

var titleBgUFO = tkBgNight(0x02040c, 0x0a1830, 500, 0x08140c, true, false)

func titleFgUFO(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		ux := lerp(-80, 150, titleEase((t-0.3)/1.0))
		uy := lerp(30, 120, titleEase((t-0.3)/1.0))
		if t > 4.4 {
			k := (t - 4.4) / 0.5
			uy -= k * k * 300
		}
		ux += 6 * math.Sin(t*2)
		rise := titleEase((t - 2.4) / 1.6)
		if t < 4.6 {
			beam := tkPh(t, 1.9, 2.3) * (1 - tkPh(t, 4.2, 4.5))
			for y := uy + 10; y < 328; y += 2 {
				w := lerp(18, 54, (y-uy)/(328-uy))
				tkR(o, ux-w, y, 2*w, 2, fadeC(0x80ffa0, 0.22*beam))
			}
		}
		if t < 4.9 {
			tkLedge(o, true, false)
			y := 328 - rise*(328-uy-80)
			sp := 0.0
			if t > 2.4 {
				sp = math.Sin(t * 14)
			}
			tkDraw(o, tkFig{x: 150, y: y - 14, aL: 2.4 + 0.4*sp, aR: 2.4 - 0.4*sp, lL: 0.4 * sp, lR: -0.4 * sp, shirt: rgb(0xe05040), pants: rgb(0x303060)})
		}
		if t < 5.2 {
			tkE(o, ux, uy, 48, 11, rgb(0x8a8aa8))
			tkE(o, ux, uy-6, 22, 12, rgb(0x70d0f0))
			tkE(o, ux, uy+4, 48, 5, rgb(0x5a5a78))
			for i := -3; i <= 3; i++ {
				c := rgb(0xffd030)
				if (int(t*6)+i+3)%3 == 0 {
					c = rgb(0xff5ab4)
				}
				tkD(o, ux+float64(i)*14, uy+4, 2, c)
			}
		}
		if t > 4.9 && t < 5.6 { // pop: the guest is gone
			u := (t - 4.9) / 0.7
			for k := 0; k < 8; k++ {
				a := float64(k) * math.Pi / 4
				tkR(o, 150+math.Cos(a)*u*50, 40+math.Sin(a)*u*50, 4, 4, fadeC(0xffd030, 1-u))
			}
		}
	})
}

// ---- 19: slot machine ------------------------------------------------------------------------------------------------

var titleBgSlot = tkBgNight(0x14040a, 0x3a0c1c, 500, 0x1c0a10, false, false)

// tkSymbol draws the symbol k (0 cherry, 1 lemon, 2 bell, 3 seven) centred on cx, cy.
func tkSymbol(o *ebiten.Image, k int, cx, cy float64) {
	switch ((k % 4) + 4) % 4 {
	case 0:
		tkD(o, cx-7, cy+6, 7, rgb(0xe02030))
		tkD(o, cx+8, cy+8, 7, rgb(0xe02030))
		tkL(o, cx-4, cy-2, cx+2, cy-14, 2, rgb(0x30a040))
		tkL(o, cx+8, cy+2, cx+2, cy-14, 2, rgb(0x30a040))
	case 1:
		tkE(o, cx, cy, 15, 10, rgb(0xf0e030))
		tkE(o, cx-4, cy-3, 6, 3, rgb(0xfff890))
	case 2:
		tkE(o, cx, cy-2, 12, 11, rgb(0xf0b030))
		tkR(o, cx-12, cy+6, 24, 5, rgb(0xf0b030))
		tkD(o, cx, cy+13, 3, rgb(0x806010))
	default:
		tkR(o, cx-11, cy-14, 24, 6, rgb(0xff2a3a))
		tkL(o, cx+11, cy-10, cx-4, cy+14, 6, rgb(0xff2a3a))
	}
}

func titleFgSlot(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		x0, y0 := 64.0, 40.0
		blink := t > 2.9 && int(t*8)%2 == 0
		tkLedge(o, true, false)
		tkR(o, x0, y0, 190, 288, rgb(0xb01828))
		tkR(o, x0+6, y0+6, 178, 276, rgb(0xe03040))
		cr := rgb(0xffd030)
		if blink {
			cr = rgb(0xffffff)
		}
		for i := 0; i < 9; i++ { // the bulbs around the sign
			tkD(o, x0+14+float64(i)*20, y0+18, 4, cr)
		}
		tkR(o, x0+14, y0+40, 162, 100, rgb(0x1a0a10))
		for r := 0; r < 3; r++ { // three reels that stop one after another on the sevens
			rx := x0 + 20 + float64(r)*52
			sub := tkSub(o, rx, y0+48, rx+48, y0+132)
			tkR(sub, rx, y0+48, 48, 84, rgb(0xf0ecf8))
			stop := 1.5 + 0.5*float64(r)
			pos := 3.0
			if t < stop {
				pos = 3.0 - (stop-t)*9
			}
			base := math.Floor(pos)
			for k := -1; k <= 2; k++ {
				tkSymbol(sub, int(base)+k, rx+24, y0+90+(float64(k)-(pos-base))*40)
			}
		}
		tkR(o, x0+14, y0+150, 162, 8, rgb(0xffd030))
		tkR(o, x0+30, y0+246, 130, 14, rgb(0x2a0a10)) // the tray
		lv := tkKey(t, [][2]float64{{0, 0}, {0.8, 0}, {1.1, 1}, {1.5, 0}})
		tkL(o, x0+190, y0+90, x0+212, y0+50+lv*70, 5, rgb(0xc0c0d0))
		tkD(o, x0+212, y0+50+lv*70, 8, rgb(0xff2a3a))
		if t > 2.9 { // the jackpot: coins out of the tray
			u := t - 2.9
			for i := 0; i < 46; i++ {
				a := -math.Pi/2 + (thf(i, 1)-0.5)*2.2
				v := 160 + thf(i, 2)*240
				d := u - thf(i, 3)*1.2
				if d < 0 {
					continue
				}
				x := x0 + 95 + math.Cos(a)*v*d
				y := y0 + 236 + math.Sin(a)*v*d + 0.5*560*d*d
				if y > 324 {
					y = 324 - thf(i, 4)*6
				}
				tkD(o, x, y, 5, rgb(0xf0b020))
				tkR(o, x-2, y-3, 3, 2, rgb(0xfff0a0))
			}
		}
	})
}

// ---- 20: juggler -----------------------------------------------------------------------------------------------------

var titleBgJuggler = tkBgNight(0x10183a, 0x2a1a50, 500, 0x1c1a38, false, true)

func titleFgJuggler(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		cx := 810.0
		tkLedge(o, false, true)
		n := 3
		if t > 3.8 {
			n = 5
		}
		for i := 0; i < n; i++ {
			ph := t*0.85 + float64(i)/float64(n)
			s := math.Mod(ph, 1)
			xa, xb := cx-26, cx+26
			if int(math.Floor(ph))%2 == 1 {
				xa, xb = xb, xa
			}
			x := lerp(xa, xb, s)
			y := 298 - 4*120*s*(1-s)
			tkD(o, x, y, 9, rgb(titleRainbow[(i+1)%6]))
			tkD(o, x-3, y-3, 3, fadeC(0xffffff, 0.6))
		}
		sw := math.Sin(t * 5.1)
		f := tkFig{x: cx, y: 314, aL: 2.2 + 0.5*sw, aR: 2.2 - 0.5*sw, lL: -0.2, lR: 0.2, shirt: rgb(0xe03060), pants: rgb(0x40a0e0), hat: 0xffd030, hair: rgb(0xe05020)}
		tkDraw(o, f)
		hx, hy := f.head()
		tkD(o, hx+1, hy+2, 3, rgb(0xff2a3a)) // the red nose
		tkR(o, cx-12, 325, 10, 4, rgb(0xffd030))
		tkR(o, cx+3, 325, 10, 4, rgb(0xffd030))
		if t > 6.3 { // a ball falls on his head
			u := t - 6.3
			y := hy - 120 + 600*u*u
			if y < hy-9 {
				tkD(o, hx, y, 9, rgb(0x40c870))
			} else {
				for k := 0; k < 3; k++ {
					a := u*8 + float64(k)*2.1
					tkD(o, hx+math.Cos(a)*12, hy-12+math.Sin(a)*3, 2, rgb(0xffd030))
				}
			}
		}
	})
}

// ---- 21: DJ ----------------------------------------------------------------------------------------------------------

var titleBgDJ = tkBgNight(0x0a0618, 0x1c0830, 500, 0x120620, false, false)

func titleFgDJ(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		k := titleBeat(t) * smooth01((t-0.3)/0.5)
		for s, sx := range []float64{28, 800} {
			tkR(o, sx, 38, 132, 290, rgb(0x14101e))
			tkR(o, sx+4, 42, 124, 282, rgb(0x241c34))
			tkD(o, sx+66, 80, 15+2*k, rgb(0x0c0814))
			tkD(o, sx+66, 80, 8, rgb(0x5a4a80))
			tkD(o, sx+66, 232, 44+7*k, rgb(0x0c0814))
			tkD(o, sx+66, 232, 30+5*k, rgb(0x30284a))
			tkD(o, sx+66, 232, 12, rgb(0x5a4a80))
			xr := sx
			if s == 0 {
				xr = sx + 132
			}
			for r := 0; r < 3; r++ { // the sound goes out as rings
				u := math.Mod(t*1.6+float64(r)/3, 1)
				cut := tkSub(o, xr-110, 0, xr+110, 326)
				ringAt(cut, xr, 232, 10+u*100, 3, fadeC(titleRainbow[(r+s*2)%6], 0.5*(1-u)))
			}
		}
		// the booth, under the subtitle
		cx := 480.0
		tkR(o, cx-150, 490, 300, 50, rgb(0x2a2040))
		tkR(o, cx-150, 490, 300, 4, rgb(0xff5ab4))
		for d, dx := range []float64{-86, 86} {
			tkD(o, cx+dx, 512, 22, rgb(0x0c0814))
			dir := 1.0
			if d == 1 && int(t*124/60)%2 == 1 {
				dir = -1
			}
			a := t * 5 * dir
			tkL(o, cx+dx, 512, cx+dx+math.Cos(a)*20, 512+math.Sin(a)*20, 2, rgb(0x8a70c0))
			tkD(o, cx+dx, 512, 5, rgb(0xff2a3a))
		}
		bob := math.Round(3 * k)
		tkR(o, cx-13, 470+bob, 26, 20, rgb(0x30a0e0))
		tkD(o, cx, 462+bob, 13, tkSkin) // the DJ, behind the table
		tkR(o, cx-16, 454+bob, 32, 4, rgb(0x201820))
		tkR(o, cx-17, 454+bob, 5, 12, rgb(0xff5ab4))
		tkR(o, cx+12, 454+bob, 5, 12, rgb(0xff5ab4))
		tkR(o, cx-8, 460+bob, 16, 5, rgb(0x101018)) // shades
	})
}

// ---- 22: banana peel -------------------------------------------------------------------------------------------------

var titleBgPeel = tkBgNight(0x1a1030, 0x3a2050, 504, 0x2a1838, false, false)

func titleFgPeel(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		const px, ts = 560.0, 2.9
		if t < ts+0.15 { // the peel
			tkE(o, px, 500, 14, 4, rgb(0xf0d020))
			tkR(o, px-4, 494, 8, 4, rgb(0xb09010))
		}
		f := tkFig{shirt: rgb(0x30c0a0), pants: rgb(0x403080), hat: 0xff5ab4}
		switch {
		case t < ts: // walking, a little drunk
			x := lerp(-40, px, tkPh(t, 0.3, ts))
			sw := math.Sin(t * 9)
			f.x, f.y, f.ang = x, 478, 0.1*math.Sin(t*3)
			f.lL, f.lR, f.aL, f.aR = 0.5*sw, -0.5*sw, -0.4*sw, 0.4*sw
			tkDraw(o, f)
			tkR(o, x+10, 456+2*sw, 7, 9, rgb(0xe8e0f0)) // a cup
		case t < ts+0.55: // up in the air
			u := (t - ts) / 0.55
			f.x = px + u*70
			f.y = 478 - 20*math.Sin(u*math.Pi) + 6*u
			f.ang = -u * 1.45
			f.aL, f.aR, f.lL, f.lR = 2.5, 2.8, 0.9, 0.6
			tkDraw(o, f)
		default: // flat on the back, stars, then up with a thumb
			f.x, f.y, f.ang = px+88, 508, -1.5
			f.aL, f.aR, f.lL, f.lR = 2.4, 0.6, 0.2, 0.0
			if t > 5.6 {
				u := tkPh(t, 5.6, 6.2)
				f.ang = -1.5 * (1 - u)
				f.x, f.y = px+88-6*u, lerp(508, 478, u)
				f.aR = 2.8
				f.lL, f.lR = 0, 0
			}
			tkDraw(o, f)
			if t < 5.8 {
				hx, hy := f.head()
				for k := 0; k < 3; k++ {
					a := t*5 + float64(k)*2.1
					tkR(o, hx+math.Cos(a)*18-2, hy-14+math.Sin(a)*5, 5, 5, rgb(0xffd030))
				}
			}
		}
	})
}

// ---- 23: human cannonball --------------------------------------------------------------------------------------------

var titleBgCannon = tkBgNight(0x180c34, 0x4a2050, 500, 0x241030, false, true)

func titleFgCannon(g *Game, dst *ebiten.Image, ti *titleState) {
	titleActors(dst, func(o *ebiten.Image) {
		t := ti.t
		const tf, tl = 1.2, 3.2
		rec := 0.0
		if t > tf {
			rec = 10 * math.Exp(-(t-tf)*9)
		}
		tkR(o, 770, 470, 170, 50, rgb(0x2a70c0)) // the water tank
		tkR(o, 770, 462, 170, 8, rgb(0x6ab0f0))
		tkR(o, 764, 462, 8, 58, rgb(0xc0c0d0))
		tkR(o, 938, 462, 8, 58, rgb(0xc0c0d0))
		tkD(o, 70, 500, 22, rgb(0x5a3a20)) // the cannon
		tkD(o, 70, 500, 8, rgb(0x8a6a40))
		tkL(o, 58-rec*0.7, 484+rec*0.7, 112-rec*0.7, 440+rec*0.7, 26, rgb(0x383848))
		tkL(o, 112-rec*0.7, 440+rec*0.7, 120-rec*0.7, 434+rec*0.7, 32, rgb(0x505068))
		if t < tf { // the fuse
			tkD(o, 38, 470+4*math.Sin(t*30), 4, rgb(0xffd030))
			tkL(o, 38, 474, 52, 488, 2, rgb(0x8a6a40))
		}
		if t >= tf && t < tl {
			s := (t - tf) / (tl - tf)
			x := lerp(112, 850, s)
			y := lerp(440, 478, s) - 425*(1-math.Pow(math.Abs(2*s-1), 6))
			tkDraw(o, tkFig{x: x, y: y + 12, ang: s * 7, aL: 2.8, aR: 2.8, lL: 0.4, lR: -0.4, shirt: rgb(0xffd030), pants: rgb(0xff2a3a), hat: 0x40e0ff})
		}
		if t >= tf && t < tf+1.2 { // the blast and its smoke
			u := t - tf
			for k := 0; k < 9; k++ {
				a := -0.9 + float64(k)*0.12
				tkD(o, 120+math.Cos(a)*u*60+thf(k, 1)*20, 432+math.Sin(a)*u*60-u*20, 8+u*30, fadeC(0xa098b8, 0.5*(1-u/1.2)))
			}
			tkD(o, 126, 432, 22*(1-u/1.2), rgb(0xffd030))
		}
		if t >= tl { // splash, then the head comes up
			u := t - tl
			for k := 0; k < 22; k++ {
				a := -math.Pi/2 + (thf(k, 5)-0.5)*1.6
				v := 120 + thf(k, 6)*160
				y := 468 + math.Sin(a)*v*u + 0.5*600*u*u
				if y < 520 && u < 1.4 {
					tkR(o, 850+math.Cos(a)*v*u, y, 4, 4, fadeC(0xa0d8ff, 1-u/1.4))
				}
			}
			if u > 0.7 {
				hy := lerp(480, 458, titleEase((u-0.7)/0.4)) + math.Sin(t*5)*2
				tkD(o, 850, hy, 7, tkSkin)
				tkR(o, 840, hy-9, 20, 4, rgb(0x40e0ff))
				tkL(o, 840, hy+4, 828, hy-18+4*math.Sin(t*9), 3, tkSkin)
				tkL(o, 860, hy+4, 872, hy-18-4*math.Sin(t*9), 3, tkSkin)
			}
		}
	})
}
