package main

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// LAS VEGAS (v1.5.x): the old CASINO (icon "casino", key c20_casino: nothing is renamed inside) is now the strip of
// Las Vegas at night. The inside keeps every room, prop and footprint; what is new is mostly decoration in the two
// yards of the building: a big neon SIGN with bulbs, a lit FOUNTAIN, golden HOTEL fronts with windows that light up,
// a small EIFFEL-like tower and a BALLOON. All of them are NoSolid decoration (nobody walks into them), drawn through
// the same pipeline as every prop and animated by propanim.go (frames drawn once). The tables and the slot machines
// (props6.go / propanim.go) are drawn with the look of the references: a round table with a red and cream striped
// rim, green felt, cards and chips; gold slot machines with 777 and a red lever.
// No real hotel, brand or registered phrase is named: the sign says LAS VEGAS and FABULOZO (one letter changed).
// ---------------------------------------------------------------------------

const vegasTitle = "LAS VEGAS"

// vegasGlyph: a 3x5 pixel font with only the letters of the sign.
var vegasGlyph = map[rune][5]string{
	'A': {".#.", "#.#", "###", "#.#", "#.#"}, 'B': {"##.", "#.#", "##.", "#.#", "##."},
	'C': {".##", "#..", "#..", "#..", ".##"}, 'D': {"##.", "#.#", "#.#", "#.#", "##."},
	'E': {"###", "#..", "##.", "#..", "###"}, 'F': {"###", "#..", "##.", "#..", "#.."},
	'G': {".##", "#..", "#.#", "#.#", ".##"}, 'I': {"###", ".#.", ".#.", ".#.", "###"},
	'L': {"#..", "#..", "#..", "#..", "###"}, 'M': {"#.#", "###", "###", "#.#", "#.#"},
	'N': {"##.", "#.#", "#.#", "#.#", "#.#"}, 'O': {".#.", "#.#", "#.#", "#.#", ".#."},
	'S': {".##", "#..", ".#.", "..#", "##."}, 'U': {"#.#", "#.#", "#.#", "#.#", "###"},
	'V': {"#.#", "#.#", "#.#", "#.#", ".#."}, 'W': {"#.#", "#.#", "###", "###", "#.#"},
	'Z': {"###", "..#", ".#.", "#..", "###"}, 'T': {"###", ".#.", ".#.", ".#.", ".#."},
}

// vegasText draws s with the 3x5 font at scale k from (x, y); returns the width drawn.
func vegasText(b *pixBuf, s string, x, y, k int, col color.RGBA) int {
	x0 := x
	for _, r := range s {
		if g, ok := vegasGlyph[r]; ok {
			for gy, row := range g {
				for gx, ch := range row {
					if ch == '#' {
						b.rect(x+gx*k, y+gy*k, k, k, col)
					}
				}
			}
		}
		x += 4 * k
	}
	return x - x0 - k
}

func vegasTextW(s string, k int) int { return len([]rune(s))*4*k - k }

// vegasSevens: the red "777" of the marquee of a slot machine (3 sevens of 3x3 from (x, y)).
func vegasSevens(b *pixBuf, x, y int) {
	red := c(0xd01818)
	for i := 0; i < 3; i++ {
		ox := x + i*4
		b.rect(ox, y, 3, 1, red)
		b.set(ox+2, y+1, red)
		b.set(ox+1, y+2, red)
		b.set(ox+1, y+3, red)
	}
}

// vegasTableRim: the round table: a red and cream striped rim all round and a green felt (the same 70x44 footprint).
func vegasTableRim(b *pixBuf) {
	red, cream := c(0xc83030), c(0xf2e6c4)
	for x := 4; x < 66; x++ { // the front of the rim, in stripes
		cc := red
		if (x/4)%2 == 1 {
			cc = cream
		}
		b.rect(x, 30, 1, 10, cc)
	}
	b.rect(4, 39, 62, 1, c(0x7a2020))
	for y := 14; y <= 42; y++ { // the top ring: stripes by angle
		for x := 2; x <= 68; x++ {
			dx, dy := (float64(x)+0.5-35)/33, (float64(y)+0.5-28)/14
			d := dx*dx + dy*dy
			if d > 1 || d < 0.88 {
				continue
			}
			cc := red
			if int(math.Floor((math.Atan2(dy, dx)+math.Pi)/(2*math.Pi)*28))%2 == 1 {
				cc = cream
			}
			b.set(x, y, cc)
		}
	}
	b.ellipse(35, 26, 31, 12, c(0x1e7a3e)) // green felt
	b.ellipse(35, 26, 28, 10, c(0x258a48))
}

// vegasTableCards: two cards and a stack of chips on the felt (on the free corner of the table, off the wheel).
func vegasTableCards(b *pixBuf) {
	b.rect(30, 30, 4, 5, c(0xf8f8f0))
	b.set(31, 31, c(0xd02020))
	b.rect(35, 31, 4, 5, c(0xf8f8f0))
	b.set(36, 32, c(0x181818))
	for i := 0; i < 3; i++ {
		b.rect(60, 29-i, 4, 1, c([]uint32{0xe03030, 0x2050d0, 0xf0f0f0}[i]))
	}
}

func vegasBulbs(b *pixBuf, f, n int, cx, cy, rx, ry float64) {
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		cc := c(0x8a6a18)
		if (i+f)%2 == 0 {
			cc = c(0xffe840)
		}
		x, y := int(math.Round(cx+math.Cos(a)*rx)), int(math.Round(cy+math.Sin(a)*ry))
		b.rect(x-1, y-1, 2, 2, cc)
	}
}

// drawVegasSign: the big neon sign: a red star over a white oval ringed with flashing yellow bulbs.
func drawVegasSign(b *pixBuf, v, f int) {
	b.ellipse(44, 114, 30, 3, color.RGBA{0, 0, 0, 80})
	b.rect(40, 84, 8, 30, c(0x6a6a78))
	b.rect(40, 84, 2, 30, c(0x9a9aa8))
	b.rect(34, 108, 20, 6, c(0x4a4a58))
	for _, p := range [][2]int{{-2, 0}, {2, 0}} { // the star (red, pointed)
		_ = p
	}
	star := c(0xe02020)
	for y := 0; y < 14; y++ {
		w := 1 + y/2
		if y > 8 {
			w = 7 - (y-8)/1
			if w < 2 {
				w = 2
			}
		}
		b.rect(44-w, 2+y, 2*w, 1, star)
	}
	b.rect(30, 8, 28, 3, star)
	b.ellipse(44, 52, 43, 36, c(0xd8c060))
	b.ellipse(44, 52, 41, 34, c(0xf6f2e2))
	vegasBulbs(b, f, 36, 44, 52, 40, 33)
	ink, red := c(0x203080), c(0xc02828)
	l1, l3 := "BIENVENIDOS", "FABULOZO"
	if tr("BIENVENIDOS") != "BIENVENIDOS" {
		l1 = "WELCOME"
	}
	vegasText(b, l1, 44-vegasTextW(l1, 1)/2, 31, 1, ink)
	vegasText(b, "LAS VEGAS", 44-vegasTextW("LAS VEGAS", 2)/2, 42, 2, red)
	vegasText(b, l3, 44-vegasTextW(l3, 1)/2, 63, 1, ink)
	b.rect(24, 72, 40, 1, c(0xe0b030))
}

// drawVegasFountain: a lit fountain: jets that rise and fall, coloured lights in the basin.
func drawVegasFountain(b *pixBuf, v, f int) {
	stone, stoneD, stoneL := c(0xb8b4aa), c(0x7a766e), c(0xdcd8cc)
	b.ellipse(48, 52, 47, 11, stoneD)
	b.ellipse(48, 49, 47, 11, stone)
	b.ellipse(48, 48, 43, 9, stoneL)
	b.ellipse(48, 49, 40, 8, c(0x3a78b8))
	b.ellipse(48, 49, 34, 6, c(0x58a0d8))
	lights := []uint32{0xff4060, 0xffe040, 0x40ff90, 0x40c0ff, 0xc060ff}
	for i := 0; i < 5; i++ { // the lights under the water, running round
		x := 14 + i*17
		cc := c(lights[(i+f/2)%5])
		b.rect(x, 49, 3, 2, cc)
	}
	for j := 0; j < 5; j++ { // five jets, each with its own height going up and down
		x := 20 + j*14
		ph := float64(f)/8*2*math.Pi + float64(j)*1.3
		h := 14 + int(math.Round((math.Sin(ph)+1)*8)) // 14..30
		top := 47 - h
		cc := c(0xcfeeff)
		for y := 47; y > top; y-- {
			b.set(x, y, cc)
			if (47-y)%3 == 0 {
				b.set(x+1, y, c(0x9ad0f0))
			}
		}
		b.set(x-1, top+1, c(0xf4fcff))
		b.set(x+1, top+1, c(0xf4fcff))
		b.set(x-2, top+3, c(0xcfeeff))
		b.set(x+2, top+3, c(0xcfeeff))
		b.set(x, top-1, c(lights[(j+f/2)%5])) // the light on the top of the jet
	}
}

// drawVegasHotel: a golden hotel front (a skyline silhouette) with windows that light up here and there.
func drawVegasHotel(b *pixBuf, v, f int) {
	gold, goldL, goldD := c(0xd8a838), c(0xf0cc60), c(0x8a6418)
	b.ellipse(46, 108, 42, 3, color.RGBA{0, 0, 0, 80})
	top := 14
	if v%2 == 1 {
		top = 26
	}
	b.rect(14, top, 64, 106-top, gold)
	b.rect(14, top, 4, 106-top, goldL)
	b.rect(74, top, 4, 106-top, goldD)
	b.rect(8, top+30, 76, 76-top-30+0, gold) // the wings
	b.rect(8, top+30, 4, 76-top-30, goldL)
	b.rect(80, top+30, 4, 76-top-30, goldD)
	b.rect(8, 106, 76, 2, goldD)
	if v%2 == 0 { // spire
		b.rect(45, 0, 2, 14, c(0xe8e0c0))
		b.rect(38, 8, 16, 6, goldL)
	} else {
		b.rect(26, top-8, 40, 8, goldL)
		b.rect(36, top-14, 20, 6, gold)
	}
	for r := 0; r < 9; r++ {
		for k := 0; k < 8; k++ {
			x, y := 21+k*7, top+4+r*8
			if y > 98 {
				continue
			}
			if k >= 8 {
				continue
			}
			// a base pattern, and each frame a different twelfth of the windows switches (7 is coprime with 12,
			// so every frame picks another set: consecutive frames always differ)
			lit := (k*5+r*11+v*3)%4 != 0
			if ((r*8+k)*7+f*13)%12 == 0 {
				lit = !lit
			}
			cc := c(0x403818)
			if lit {
				cc = c(0xfff2a0)
			}
			b.rect(x, y, 4, 5, cc)
		}
	}
	for r := 0; r < 2; r++ { // the lit lobby at the foot
		b.rect(34, 96+r, 24, 1, goldL)
	}
	b.rect(40, 92, 12, 14, c(0xfff2a0))
	b.rect(46, 92, 1, 14, goldD)
}

// drawVegasTower: a small lattice tower in the shape of an Eiffel tower, with its lights.
func drawVegasTower(b *pixBuf, v, f int) {
	iron := c(0x5a5448)
	b.ellipse(18, 96, 15, 2.5, color.RGBA{0, 0, 0, 80})
	for y := 6; y < 94; y++ {
		t := float64(y-6) / 88
		hw := 2 + int(math.Round(14*math.Pow(t, 1.6)))
		b.set(18-hw, y, iron)
		b.set(18+hw, y, iron)
		b.set(18-hw+1, y, shade(iron, 1.4))
		if y%6 == 0 {
			b.rect(18-hw, y, 2*hw+1, 1, iron)
		}
	}
	b.rect(6, 52, 24, 2, c(0x8a8070)) // the platform
	b.rect(10, 78, 16, 2, c(0x8a8070))
	b.rect(17, 0, 2, 8, c(0x8a8070))
	b.set(17, 0, c(0xff3030))
	for i := 0; i < 4; i++ {
		b.set(8+i*7, 52, c(0xffe040))
	}
}

// drawVegasBalloon: a hot-air balloon with stripes and a basket.
func drawVegasBalloon(b *pixBuf, v, f int) {
	cols := [][2]uint32{{0xe03030, 0xf4ecd0}, {0x2a70d0, 0xf0c030}}[v%2]
	for y := 0; y < 42; y++ {
		dy := (float64(y) - 21) / 21
		w := 18 * math.Sqrt(1-dy*dy)
		if y > 30 {
			w = 18*math.Sqrt(1-dy*dy)*0.9 - float64(y-30)*0.2
		}
		for x := 20 - int(w); x <= 20+int(w); x++ {
			cc := c(cols[0])
			if ((x-20+40)/5)%2 == 1 {
				cc = c(cols[1])
			}
			b.set(x, y, cc)
		}
	}
	b.line(14, 40, 17, 56, c(0x6a4a2a))
	b.line(26, 40, 23, 56, c(0x6a4a2a))
	b.rect(15, 56, 10, 7, c(0x8a5a30))
	b.rect(15, 56, 10, 1, c(0xb88050))
	b.rect(18, 36, 4, 3, c(0xffb030)) // the burner flame
}

func init() {
	pk := propKinds
	pk["vegassign"] = &PropKind{W: 88, H: 118, FW: 12, FH: 6, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVegasSign(b, v, 0) }}
	pk["vegasfount"] = &PropKind{W: 96, H: 64, FW: 84, FH: 18, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVegasFountain(b, v, 0) }}
	pk["vegashotel"] = &PropKind{W: 92, H: 110, FW: 70, FH: 8, Vars: 2, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVegasHotel(b, v, 0) }}
	pk["vegastower"] = &PropKind{W: 36, H: 100, FW: 20, FH: 6, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVegasTower(b, v, 0) }}
	pk["vegasballoon"] = &PropKind{W: 40, H: 64, FW: 12, FH: 6, Vars: 2, NoSolid: true, Draw: func(b *pixBuf, v int) { drawVegasBalloon(b, v, 0) }}
	propAnims["vegassign"] = &propAnim{n: 4, fps: 3, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVegasSign(b, v, f) }}
	propAnims["vegasfount"] = &propAnim{n: 8, fps: 6, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVegasFountain(b, v, f) }}
	propAnims["vegashotel"] = &propAnim{n: 12, fps: 1.5, draw: func(b *pixBuf, k *PropKind, v, f int) { drawVegasHotel(b, v, f) }}
}

// vegasYard: the decoration of the two yards of the building (called by genBuilding for the casino style): the left
// yard gets two hotel fronts and the fountain, the right one the sign, the balloon and the tower; the palms and lamps
// of the old yard are scattered after it. Yards too narrow or too short get only what fits.
func vegasYard(pl *genPlacer, left, right Rect) {
	cx := func(r Rect) float64 { return r.X + r.W/2 }
	if left.W >= 90 {
		pl.at("vegashotel", cx(left), left.Y+130, 0)
		pl.at("vegasfount", cx(left), left.Y+210, 0)
		pl.at("vegashotel", cx(left), left.Y+332, 1)
	}
	if right.W >= 80 {
		pl.at("vegassign", cx(right), right.Y+160, 0)
		pl.at("vegasballoon", cx(right), right.Y+228, 0)
		pl.at("vegastower", cx(right), right.Y+336, 0)
	}
}
