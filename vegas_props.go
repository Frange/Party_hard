package main

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// The props of LAS VEGAS (vegas.go), all procedural pixel art:
//   vg_lake      the lake of the Bellagia with its golden fountain show (solid, animated: the jets rise and fall in waves)
//   vg_wheel     the big observation wheel over the skyline (scenery, animated: it turns, the rim lights chase)
//   vg_sphere    the giant LED sphere over the skyline: its screen changes picture (eye, smiley, pumpkin, planet, moon,
//                fireworks)
//   vg_welcome   the WELCOME TO FABULOUZ LAS VEGAS NEVADA sign with the red star (bulbs chasing), small, behind people
//   vg_marquee   a small neon pole sign with bulbs (CASINO / LUCKY), behind people
//   vg_taxi      a yellow cab, vg_limo a stretch limousine (white or black): the jam of the Strip
//   vg_altar     the heart arch of the wedding chapel
//   vg_blackjack a half-moon card table
// ---------------------------------------------------------------------------

const (
	vgLakeW, vgLakeH = 376, 210
	vgLakeFrames     = 8
	vgWheelW         = 112 // (v1.7.0: smaller and lower, clear of the HUD top right)
	vgWheelH         = 170
	vgWheelFrames    = 8
	vgSphereW        = 100 // (v1.7.0: smaller, its top clear of the trophy counter)
	vgSphereH        = 122
	vgSphereFrames   = 6
)

func init() {
	pk := propKinds
	pk["vg_lake"] = &PropKind{W: vgLakeW, H: vgLakeH, FW: 368, FH: 124, Draw: func(b *pixBuf, v int) { drawVgLake(b, 0) }}
	pk["vg_wheel"] = &PropKind{W: vgWheelW, H: vgWheelH, FW: 4, FH: 3, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVgWheel(b, 0) }}
	pk["vg_sphere"] = &PropKind{W: vgSphereW, H: vgSphereH, FW: 4, FH: 3, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVgSphere(b, 0) }}
	pk["vg_welcome"] = &PropKind{W: vgWelcomeW, H: vgWelcomeH, FW: 22, FH: 4, SortOff: -600, Draw: func(b *pixBuf, v int) { drawVgWelcome(b, 0) }}
	pk["vg_marquee"] = &PropKind{W: vgMarqueeW, H: vgMarqueeH, FW: 6, FH: 4, Vars: 2, SortOff: -600, Draw: func(b *pixBuf, v int) { drawVgMarquee(b, v, 0) }}
	pk["vg_taxi"] = &PropKind{W: 52, H: 30, FW: 48, FH: 12, Vars: 2, Draw: drawVgTaxi}
	pk["vg_limo"] = &PropKind{W: 100, H: 28, FW: 96, FH: 12, Vars: 2, Draw: drawVgLimo}
	pk["vg_altar"] = &PropKind{W: 72, H: 66, FW: 62, FH: 10, Draw: drawVgAltar}
	pk["vg_blackjack"] = &PropKind{W: 64, H: 40, FW: 58, FH: 16, Draw: drawVgBlackjack}
	for _, n := range []string{"vg_wheel", "vg_sphere"} {
		overlayKinds[n] = true
	}
	freeStanding["vg_blackjack"] = true
	propAnims["vg_lake"] = &propAnim{n: vgLakeFrames, fps: 5, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgLake(b, f) }}
	propAnims["vg_wheel"] = &propAnim{n: vgWheelFrames, fps: 4, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgWheel(b, f) }}
	propAnims["vg_sphere"] = &propAnim{n: vgSphereFrames, fps: 0.3, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgSphere(b, f) }}
	propAnims["vg_welcome"] = &propAnim{n: 4, fps: 4, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgWelcome(b, f) }}
	propAnims["vg_blackjack"] = &propAnim{n: 12, fps: 1.5, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgBlackjackF(b, f) }}
	propAnims["vg_marquee"] = &propAnim{n: 4, fps: 5, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVgMarquee(b, v, f) }}
}

func vgA(cc color.RGBA, a uint8) color.RGBA {
	return color.RGBA{uint8(int(cc.R) * int(a) / 255), uint8(int(cc.G) * int(a) / 255), uint8(int(cc.B) * int(a) / 255), a}
}

// ---- the lake and the fountain show --------------------------------------------------------------------------

// drawVgLake: the water (map y 170..284 when the anchor is at y 298), the golden jets in a long row with the small
// arching sprays between them, their reflections, and the stone balustrade in front. (v1.7.0, the user: "demasiada
// luz": a darker night water, thinner and softer jets with no halo, little mist, dim reflections.)
func drawVgLake(b *pixBuf, f int) {
	const top, front = 82, 196 // the far edge and the near edge of the water (buffer y)
	W := vgLakeW
	deep, far := rgb(0x061440), rgb(0x10306e)
	for y := top; y < front; y++ {
		t := float64(y-top) / float64(front-top)
		cc := mixc(far, deep, t)
		x0, x1 := 4, W-4
		if y < top+10 { // the rounded far corners
			k := top + 10 - y
			x0, x1 = 4+k, W-4-k
		}
		b.rect(x0, y, x1-x0, 1, cc)
	}
	// the reflections of the lit hotel on the far water and the ripples (few and dim: they move with the frame)
	for i := 0; i < 150; i++ {
		x, y := 8+phHash(i, 41)%(W-16), top+2+phHash(i, 43)%(front-top-4)
		cc := rgb(0x2c4c86)
		if i%3 != 0 {
			cc = rgb(0x7a6034) // the lit hotel and the jets in the water
		}
		w := 2 + phHash(i+f/4, 47)%4
		for k := 0; k < w; k++ {
			if (x+k+f)%3 != 0 {
				b.set(x+k, y, cc)
			}
		}
	}
	// the show (like the photos: a row of golden jets of different heights, a wave that travels along the row, a
	// little mist at the tops and a curtain of small arches in front), in soft warm tones
	const base = 150
	gold, goldL, core, mist := rgb(0xa8782c), rgb(0xc89a4a), rgb(0xe0c88c), rgb(0xb8a888)
	ph := float64(f) / vgLakeFrames * 2 * math.Pi
	jet := func(x, h, wide int) {
		t := base - h
		for y := base; y > t; y-- {
			b.set(x, y, core)
			if wide > 0 {
				b.set(x-1, y, gold)
			}
			if (y+x+f)%7 == 0 {
				b.set(x+1, y, vgA(mist, 140))
			}
		}
		for k := 0; k < 2+h/20; k++ { // a little mist at the top, falling
			mx := x - 3 + phHash(x+k, f)%7
			my := t - 2 + phHash(x*3+k, f)%(4+h/12)
			b.set(mx, my, vgA(mist, 130))
		}
		for y := base + 3; y < front-2; y += 3 { // the reflection
			b.set(x, y, vgA(gold, 120))
		}
	}
	// the tall jets: grouped, each group with its own height that rises and falls as the wave passes
	for x := 16; x <= W-16; x += 8 {
		u := float64(x-W/2) / float64(W/2)
		grp := (x - 16) / 32
		env := 0.5 + 0.5*math.Sin(ph-float64(grp)*0.9)
		h := 18 + int(env*float64(56+int(26*(1-u*u))))
		if (x/8)%2 == 1 {
			h = h * 3 / 4 // every other jet a little lower: depth
		}
		jet(x, h, (x/8)%2)
	}
	// the curtain of small arches in front, pulsing
	for i, x := 0, 10; x+16 <= W-10; i, x = i+1, x+16 {
		hh := 6 + (i+f)%4*2
		for k := 0; k <= 16; k += 2 {
			s := float64(k) / 16
			y := base + 4 - int(float64(hh)*4*s*(1-s))
			b.set(x+k, y, goldL)
		}
	}
	b.rect(8, base+4, W-16, 1, vgA(goldL, 140)) // the foam line
	// the balustrade: the rail, the balusters, the base (stone in the night)
	stone, stoneL, stoneD := rgb(0xa89c84), rgb(0xc4b89c), rgb(0x655c4c)
	b.rect(0, front, W, 3, stoneL)
	b.rect(0, front+3, W, 1, stoneD)
	for x := 1; x < W; x += 4 {
		b.rect(x, front+4, 2, 7, stone)
		b.set(x, front+4, stoneL)
	}
	b.rect(0, front+11, W, 3, stone)
	b.rect(0, front+13, W, 1, stoneD)
	for x := 0; x < W; x += 58 { // the lamps on the balustrade
		b.rect(x+2, front-6, 2, 6, rgb(0x3a3240))
		b.rect(x+1, front-9, 4, 3, rgb(0xe0c888))
	}
}

// ---- the observation wheel --------------------------------------------------------------------------------------

func drawVgWheel(b *pixBuf, f int) {
	const cx, cy, r = 56.0, 108.0, 50.0 // the rim top at map y 58 (the cabins 53): clear of the HUD
	leg, legL := rgb(0xc8c4d8), rgb(0xf0ecf8)
	// the legs (an A on each side, seen in 3/4)
	for _, lx := range []int{28, 84} {
		b.line(56, int(cy), lx, vgWheelH-2, leg)
		b.line(57, int(cy), lx+1, vgWheelH-2, legL)
	}
	b.rect(20, vgWheelH-4, 72, 4, rgb(0x5a5470))
	// the spokes, turning
	rot := float64(f) / vgWheelFrames * (2 * math.Pi / 16)
	for i := 0; i < 16; i++ {
		a := rot + float64(i)*2*math.Pi/16
		b.line(int(cx), int(cy), int(cx+math.Cos(a)*(r-2)), int(cy+math.Sin(a)*(r-2)), rgb(0x8a84a8))
	}
	// the rim: a white ring with chasing pink and cyan lights
	for a := 0.0; a < 2*math.Pi; a += 0.012 {
		x, y := int(math.Round(cx+math.Cos(a)*r)), int(math.Round(cy+math.Sin(a)*r))
		b.set(x, y, legL)
		x2, y2 := int(math.Round(cx+math.Cos(a)*(r-2))), int(math.Round(cy+math.Sin(a)*(r-2)))
		k := int((a/(2*math.Pi))*48+float64(f)) % 4
		cc := []color.RGBA{vgPink, vgCyan, vgPink, rgb(0xffffff)}[k]
		b.set(x2, y2, cc)
	}
	// the hub
	b.ellipse(cx, cy, 6, 6, rgb(0xd8d4e8))
	b.ellipse(cx, cy, 3, 3, vgPink)
	// the glass cabins round the rim (eggs, lit inside)
	for i := 0; i < 16; i++ {
		a := rot + float64(i)*2*math.Pi/16 + math.Pi/16
		x, y := cx+math.Cos(a)*(r+1), cy+math.Sin(a)*(r+1)
		b.ellipse(x, y, 4, 3, rgb(0x3a5a88))
		b.ellipse(x, y, 2.6, 1.8, rgb(0x7ab0d0))
		b.set(int(x)-1, int(y)-1, rgb(0xffffff))
	}
}

// ---- the sphere ---------------------------------------------------------------------------------------------------

// drawVgSphere: the giant LED ball on its plinth; f picks the picture on its screen.
func drawVgSphere(b *pixBuf, f int) {
	const cx, cy, r = 50.0, 52.0, 44.0 // the ball top at map y 56: 16 px under the trophy counter
	// the plinth
	b.rect(14, vgSphereH-22, 72, 22, rgb(0x3a3450))
	b.rect(14, vgSphereH-22, 72, 2, rgb(0x6a64a0))
	for x := 18; x < 82; x += 6 {
		b.rect(x, vgSphereH-16, 3, 10, rgb(0x5a8ab0))
	}
	pic := f % vgSphereFrames
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := (float64(x)+0.5-cx)/r, (float64(y)+0.5-cy)/r
			d2 := dx*dx + dy*dy
			if d2 > 1 {
				continue
			}
			cc := vgSpherePix(pic, dx, dy)
			k := 0.88 - 0.4*d2 // round: darker towards the edge (dimmed in v1.7.0)
			if dx < -0.1 && dy < -0.1 {
				k += 0.12 * (1 - d2)
			}
			if x%3 == 0 || y%3 == 0 { // the LED grid
				k *= 0.78
			}
			b.set(x, y, shade(cc, k))
		}
	}
	// the rim
	for a := 0.0; a < 2*math.Pi; a += 0.01 {
		b.set(int(math.Round(cx+math.Cos(a)*r)), int(math.Round(cy+math.Sin(a)*r)), rgb(0x1a1830))
	}
}

// vgSpherePix: the colour of the picture pic at the point (dx, dy) of the ball (-1..1).
func vgSpherePix(pic int, dx, dy float64) color.RGBA {
	d := math.Hypot(dx, dy)
	switch pic {
	case 0: // the eye
		switch {
		case d < 0.18:
			if math.Hypot(dx+0.08, dy+0.08) < 0.06 {
				return rgb(0xffffff)
			}
			return rgb(0x080810)
		case d < 0.42:
			if int(math.Atan2(dy, dx)*8)%2 == 0 {
				return rgb(0x2a8ad8)
			}
			return rgb(0x1a5aa8)
		case d < 0.46:
			return rgb(0x0a2a58)
		}
		if math.Abs(math.Sin(dx*9+dy*4)) < 0.05 && d > 0.6 {
			return rgb(0xd04040) // a vein
		}
		return rgb(0xf4f0ec)
	case 1: // the smiley
		if math.Hypot(dx+0.3, dy+0.25) < 0.12 || math.Hypot(dx-0.3, dy+0.25) < 0.12 {
			return rgb(0x3a2410)
		}
		if dy > 0.12 && math.Abs(d-0.5) < 0.07 {
			return rgb(0x3a2410)
		}
		return rgb(0xffd020)
	case 2: // the pumpkin
		if math.Abs(dx+0.3) < 0.13 && dy > -0.4 && dy < -0.15 && math.Abs(dx+0.3) < (dy+0.4)*0.6 ||
			math.Abs(dx-0.3) < 0.13 && dy > -0.4 && dy < -0.15 && math.Abs(dx-0.3) < (dy+0.4)*0.6 {
			return rgb(0xfff060)
		}
		if dy > 0.15 && dy < 0.38 && math.Abs(dx) < 0.5 && int((dx+1)*10)%3 != 0 {
			return rgb(0xfff060)
		}
		if int(math.Abs(dx)*6)%2 == 0 {
			return rgb(0xf07a10)
		}
		return rgb(0xd85a08)
	case 3: // the planet
		n := math.Sin(dx*7+1) + math.Sin(dy*6+dx*3) + math.Sin((dx-dy)*11)
		if n > 0.9 {
			return rgb(0x3aa040)
		}
		if math.Abs(dy) > 0.82 {
			return rgb(0xf0f4ff)
		}
		return rgb(0x2a6ae0)
	case 4: // the moon
		for _, cr := range [][3]float64{{-0.3, -0.2, 0.18}, {0.35, 0.1, 0.22}, {-0.1, 0.45, 0.14}, {0.2, -0.5, 0.1}} {
			if math.Hypot(dx-cr[0], dy-cr[1]) < cr[2] {
				return rgb(0x9a9aa8)
			}
		}
		return rgb(0xd8d8e0)
	}
	// fireworks: bursts of colour on the night
	for i, bu := range [][3]float64{{-0.35, -0.3, 0}, {0.35, -0.1, 1}, {-0.05, 0.4, 2}} {
		rr := math.Hypot(dx-bu[0], dy-bu[1])
		a := math.Atan2(dy-bu[1], dx-bu[0])
		if rr < 0.33 && math.Abs(math.Sin(a*6)) < 0.25 && rr > 0.05 {
			return []color.RGBA{vgPink, rgb(0x60ff80), rgb(0xffe040)}[i]
		}
	}
	return rgb(0x0a0a30)
}

// ---- the WELCOME sign -----------------------------------------------------------------------------------------

// (v1.7.0, the user: "los carteles tapan el mapa": both signs are small now, and drawn behind everybody: SortOff.)
const (
	vgWelcomeW, vgWelcomeH = 64, 64
	vgMarqueeW, vgMarqueeH = 22, 60
)

func drawVgWelcome(b *pixBuf, f int) {
	const W, H = vgWelcomeW, vgWelcomeH
	b.ellipse(32, H-2, 16, 2, color.RGBA{0, 0, 0, 70})
	blue, blueL := rgb(0x2a4aa8), rgb(0x5a7ad0)
	// the two posts
	for _, x := range []int{22, 38} {
		b.rect(x, 12, 4, H-13, blue)
		b.rect(x, 12, 1, H-13, blueL)
	}
	b.rect(20, H-3, 8, 3, rgb(0x5a5a68))
	b.rect(36, H-3, 8, 3, rgb(0x5a5a68))
	// the red star on top, with its gold edge
	red, gold := rgb(0xc82820), rgb(0xd8aa30)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		l := 6.0
		if i%2 == 1 {
			l = 4
		}
		b.line(32, 6, 32+int(math.Round(math.Cos(a)*l)), 6+int(math.Round(math.Sin(a)*l)), gold)
	}
	b.ellipse(32, 6, 2.5, 2.5, red)
	// the board: a long octagon, cream, with a gold edge full of bulbs
	const y0, y1 = 13, 49
	for y := y0; y <= y1; y++ {
		t := math.Abs(float64(y-(y0+y1)/2)) / float64((y1-y0)/2)
		in := int(7 * math.Max(0, t-0.35) / 0.65)
		b.rect(2+in, y, W-4-2*in, 1, gold)
		if y > y0+1 && y < y1-1 {
			b.rect(4+in, y, W-8-2*in, 1, rgb(0xe4e0d2))
		}
	}
	for i := 0; i < 28; i++ { // the bulbs round the edge, chasing (soft)
		a := float64(i) / 28 * 2 * math.Pi
		x := 32 + int(math.Round(math.Cos(a)*29))
		y := 31 + int(math.Round(math.Sin(a)*17))
		cc := rgb(0x9a6a20)
		if (i+f)%2 == 0 {
			cc = rgb(0xe8d898)
		}
		b.set(x, y, cc)
	}
	ink := rgb(0x2a4aa8)
	for i, s := range []string{"WELCOME", "TO FABULOUZ", "LAS VEGAS", "NEVADA"} {
		cc := ink
		if i%2 == 0 {
			cc = red
		}
		vegasText(b, s, 32-vegasTextW(s, 1)/2, 18+i*7, 1, cc)
	}
}

// ---- the neon pole sign -----------------------------------------------------------------------------------------

func drawVgMarquee(b *pixBuf, v, f int) {
	const W, H = vgMarqueeW, vgMarqueeH
	word := []string{"CASINO", "LUCKY"}[v%2]
	body := []color.RGBA{rgb(0x7a1450), rgb(0x16306e)}[v%2]
	tube := []color.RGBA{rgb(0xf0d0e0), rgb(0xe8cc60)}[v%2]
	halo := []color.RGBA{rgb(0xb03a80), rgb(0x2a8aa8)}[v%2]
	b.ellipse(11, H-2, 7, 1.5, color.RGBA{0, 0, 0, 70})
	b.rect(9, 46, 4, H-47, rgb(0x6a6a78)) // the pole
	b.rect(9, 46, 1, H-47, rgb(0xa8a8b8))
	b.rect(6, H-3, 10, 3, rgb(0x4a4a58))
	b.rect(1, 1, W-2, 45, rgb(0x2a1a2a)) // the board
	b.rect(2, 2, W-4, 43, body)
	n := len([]rune(word))
	y := 24 - (n*7-2)/2
	for i, r := range word { // the letters one above the other
		vegasNeon(b, string(r), 10, y+i*7, 1, tube, halo)
	}
	for i := 0; i < 14; i++ { // the chasing bulbs along both sides
		cc := rgb(0x6a5218)
		if (i+f)%4 < 2 {
			cc = rgb(0xd8c050)
		}
		yy := 4 + i*3
		b.set(3, yy, cc)
		b.set(W-4, yy, cc)
	}
}

// ---- the jam: taxis and limousines --------------------------------------------------------------------------------

// vgFlip: draws a car facing left (v even) or right (v odd) by mirroring the x of the left-facing drawing.
type vgCar struct {
	b    *pixBuf
	w    int
	flip bool
}

func (c vgCar) rect(x, y, w, h int, cc color.RGBA) {
	if c.flip {
		x = c.w - x - w
	}
	c.b.rect(x, y, w, h, cc)
}

func drawVgTaxi(b *pixBuf, v int) {
	c := vgCar{b, 52, v%2 == 1}
	b.ellipse(26, 28, 24, 2.5, color.RGBA{0, 0, 0, 90})
	yel, yelD, yelL := rgb(0xf2c41a), rgb(0xb88a10), rgb(0xffe070)
	c.rect(2, 14, 48, 10, yel) // the body
	c.rect(2, 14, 48, 1, yelL)
	c.rect(2, 22, 48, 2, yelD)
	c.rect(12, 6, 26, 9, yel) // the cabin
	c.rect(14, 7, 10, 6, rgb(0x2a3a5a))
	c.rect(26, 7, 10, 6, rgb(0x2a3a5a))
	c.rect(15, 8, 3, 2, rgb(0x8ab0d8))
	c.rect(16, 0, 19, 7, rgb(0xf8f4e0)) // the roof light with TAXI on it
	lx := 16
	if c.flip {
		lx = 52 - 16 - 19
	}
	vegasText(b, "TAXI", lx+2, 1, 1, rgb(0x2a2a2a))
	for x := 4; x < 48; x += 4 { // the checker stripe
		c.rect(x, 18, 2, 2, rgb(0x1a1a1a))
	}
	c.rect(0, 16, 3, 3, rgb(0xfff8d0)) // the headlight (front at the left)
	c.rect(49, 16, 3, 3, rgb(0xe02020))
	for _, x := range []int{8, 36} { // the wheels
		c.rect(x, 21, 8, 6, rgb(0x14141a))
		c.rect(x+2, 23, 4, 2, rgb(0x8a8a98))
	}
}

func drawVgLimo(b *pixBuf, v int) {
	c := vgCar{b, 100, false}
	body := []color.RGBA{rgb(0xf4f2f8), rgb(0x1a1a24)}[v%2]
	b.ellipse(50, 26, 48, 2.5, color.RGBA{0, 0, 0, 90})
	if v%2 == 0 { // the pink glow under the white one
		for x := 6; x < 94; x += 2 {
			b.set(x, 25, vgA(vgPink, 200))
		}
	}
	c.rect(2, 12, 96, 10, body)
	c.rect(2, 12, 96, 1, shade(body, 1.2))
	c.rect(2, 20, 96, 2, shade(body, 0.7))
	c.rect(12, 5, 74, 8, body)
	for x := 14; x < 84; x += 12 { // the dark windows
		c.rect(x, 6, 10, 6, rgb(0x20283a))
		c.rect(x+1, 7, 3, 2, rgb(0x6a8ab8))
	}
	c.rect(2, 16, 96, 1, rgb(0xc8c8d8)) // the chrome line
	c.rect(0, 14, 3, 3, rgb(0xfff8d0))
	c.rect(97, 14, 3, 3, rgb(0xe02020))
	for _, x := range []int{8, 26, 70, 86} {
		c.rect(x, 19, 8, 6, rgb(0x14141a))
		c.rect(x+2, 21, 4, 2, rgb(0x9a9aa8))
	}
}

// ---- the chapel and the card table --------------------------------------------------------------------------------

// drawVgAltar: two white columns holding an arch of red and pink flowers shaped like a heart, a lectern in the middle.
func drawVgAltar(b *pixBuf, v int) {
	b.ellipse(36, 63, 32, 3, color.RGBA{0, 0, 0, 70})
	white, whiteD := rgb(0xf8f4f0), rgb(0xc8c0c8)
	for _, x := range []int{6, 60} {
		b.rect(x, 20, 6, 44, white)
		b.rect(x+5, 20, 1, 44, whiteD)
		b.rect(x-1, 60, 8, 4, whiteD)
	}
	// the heart of flowers over the columns
	for a := 0.0; a < 2*math.Pi; a += 0.02 {
		hx := 16 * math.Pow(math.Sin(a), 3)
		hy := -(13*math.Cos(a) - 5*math.Cos(2*a) - 2*math.Cos(3*a) - math.Cos(4*a))
		x, y := 36+int(hx*1.7), 24+int(hy*1.4)
		cc := rgb(0xe02050)
		if int(a*20)%3 == 0 {
			cc = rgb(0xff8ab8)
		}
		b.rect(x, y, 2, 2, cc)
		if int(a*31)%5 == 0 {
			b.set(x+1, y-1, rgb(0x3a9a40))
		}
	}
	// the lectern
	b.rect(30, 44, 12, 20, rgb(0x8a5a30))
	b.rect(28, 42, 16, 3, rgb(0xb07a40))
	b.rect(33, 50, 6, 6, rgb(0xffd860))
	// the red carpet at its foot
	b.rect(24, 62, 24, 2, rgb(0xc02030))
}

// drawVgBlackjack: a half-moon table: padded rim, green felt with the white arcs, the cards and the chips.
func drawVgBlackjack(b *pixBuf, v int) { drawVgBlackjackF(b, 0) }

// drawVgBlackjackF: frame f of the card table (v1.7.0, "que se muevan"): the dealer slides a card to each place in
// turn and the chips of the bets pile up and are taken.
func drawVgBlackjackF(b *pixBuf, f int) {
	b.ellipse(32, 38, 30, 2.5, color.RGBA{0, 0, 0, 80})
	rim, rimL := rgb(0x5a2a14), rgb(0x8a4a24)
	for y := 6; y < 34; y++ {
		for x := 2; x < 62; x++ {
			dx, dy := (float64(x)+0.5-32)/30, (float64(y)+0.5-8)/26
			d := dx*dx + dy*dy
			if d > 1 || y < 8 {
				continue
			}
			cc := rgb(0x1e7a3e)
			switch {
			case d > 0.8:
				cc = rim
				if d < 0.86 {
					cc = rimL
				}
			case math.Abs(d-0.5) < 0.03:
				cc = rgb(0xe8f0e0) // the arc
			}
			b.set(x, y, cc)
		}
	}
	b.rect(2, 6, 60, 3, rim) // the dealer's straight edge
	b.rect(2, 6, 60, 1, rimL)
	b.rect(4, 30, 56, 6, shade(rim, 0.7)) // the front of the table
	places := []int{14, 27, 40}
	turn := f % 4              // 0..2: the card on its way to that place; 3: all dealt
	for i, x := range places { // the cards already dealt
		if turn < 3 && i >= turn {
			continue
		}
		b.rect(x, 20+i%2*2, 4, 5, rgb(0xfafaf0))
		b.set(x+1, 21+i%2*2, []color.RGBA{rgb(0xd02020), rgb(0x181818)}[i%2])
	}
	if turn < 3 { // the card sliding from the shoe, face down
		x := 30 + (places[turn]-30)*2/3
		b.rect(x, 15, 4, 5, rgb(0x2a4ab0))
		b.rect(x, 15, 4, 1, rgb(0xf0f0f0))
	}
	b.rect(28, 10, 8, 4, rgb(0x2a2a3a)) // the shoe
	b.rect(29, 10, 6, 1, rgb(0x6a6a7a))
	for i := 0; i < 1+f%3; i++ { // the dealer's stack of chips grows and is taken
		b.rect(48, 14-i, 4, 1, []color.RGBA{rgb(0xe03030), rgb(0x2050d0), rgb(0xf0f0f0)}[i])
	}
	for i := 0; i < 3; i++ { // the bets
		if (i+f)%4 != 3 {
			b.rect(15+i*13, 26, 3, 2, rgb(0xd03030))
		}
	}
}
