package game

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// The props of MIAMI BEACH (v1.7.0, miami.go), drawn by code with a small palette and no anti-aliasing:
//   mia_hotel    an art deco hotel in 3/4 (flat roof, eyebrow ledges, a central fin, neon tubes on the corners and
//                the neon name on the parapet; variant 0 the pink FLAMINGO, variant 1 the turquoise CORAL). Solid all
//                over: nobody walks behind it, so it never hides anybody.
//   mia_shell    the white band shell of the DJ, with its rings of pink and turquoise neon
//   mia_palmlit  a palm wrapped in coloured fairy lights (a light of the level)
//   mia_tiki     the tiki bar: thatched roof, bamboo counter, masks and two torches (a place to drink)
//   mia_shack    the chiringuito of the sand: palm-leaf roof and a neon BAR sign (a place to drink)
//   mia_tower    the pastel lifeguard hut on stilts with its red flag
//   mia_car      a classic convertible with tail fins and whitewall tyres, parked on Ocean Drive (4 colours)
//   mia_table    a patio table with two chairs and a striped parasol (pink or turquoise)
//   mia_coral    a stretch of the low coral stone wall of the promenade
// ---------------------------------------------------------------------------

const (
	miaPink     = 0xff4fa8
	miaPinkD    = 0xc0306e
	miaTurq     = 0x2ee6d6
	miaTurqD    = 0x14958e
	miaBlue     = 0x3aa0ff
	miaCream    = 0xf4ead8
	miaWhite    = 0xf8f4ee
	miaPastelP  = 0xf6b8cc
	miaPastelM  = 0xa8e8d4
	miaPastelY  = 0xf6e08a
	miaWinWarm  = 0xffd68a
	miaWinCool  = 0x8ad8ff
	miaHotelW   = 220
	miaHotelH   = 104
	miaShellW   = 140
	miaShellH   = 80
	miaCarW     = 76
	miaCarH     = 34
	miaCoralW   = 64
	miaTikiW    = 104
	miaShackW   = 78
	miaTowerW   = 48
	miaTableW   = 50
	miaPalmLitH = 72
)

// miaHotelNames: the neon names of the two hotels (invented names, nothing real).
var miaHotelNames = [2]string{"FLAMINGO", "CORAL"}

func init() {
	pk := propKinds
	pk["mia_hotel"] = &PropKind{W: miaHotelW, H: miaHotelH, FW: miaHotelW, FH: miaHotelH - 4, Vars: 2, Draw: drawMiaHotel}
	// the shell: solid at the back only, the DJ booth stands in front of it
	pk["mia_shell"] = &PropKind{W: miaShellW, H: miaShellH, FW: 128, FH: 24, Draw: drawMiaShell}
	pk["mia_palmlit"] = &PropKind{W: 48, H: miaPalmLitH, FW: 8, FH: 6, Vars: 4, Light: true, LightR: 46,
		LightC: color.RGBA{160, 55, 120, 45}, Draw: drawMiaPalmLit}
	pk["mia_tiki"] = &PropKind{W: miaTikiW, H: 66, FW: 98, FH: 18, UseKind: "drink", Use: []Vec{{-30, 14}, {0, 14}, {30, 14}}, Draw: drawMiaTiki}
	pk["mia_shack"] = &PropKind{W: miaShackW, H: 64, FW: 72, FH: 18, Vars: 2, UseKind: "drink", Use: []Vec{{-18, 14}, {18, 14}}, Draw: drawMiaShack}
	pk["mia_tower"] = &PropKind{W: miaTowerW, H: 68, FW: 36, FH: 14, Draw: drawMiaTower}
	pk["mia_car"] = &PropKind{W: miaCarW, H: miaCarH, FW: 70, FH: 16, Vars: 4, Draw: drawMiaCar}
	pk["mia_table"] = &PropKind{W: miaTableW, H: 58, FW: 34, FH: 12, Vars: 2, Draw: drawMiaTable}
	pk["mia_coral"] = &PropKind{W: miaCoralW, H: 18, FW: miaCoralW, FH: 8, Draw: drawMiaCoral}
}

func miaHash(a, b int) int {
	h := uint32(a)*2654435761 ^ uint32(b)*40503 ^ 0x9e3779b9
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return int(h & 0x7fffffff)
}

func miaShadow(b *pixBuf, cx, cy, rx int) {
	b.ellipse(float64(cx), float64(cy), float64(rx), 3, color.RGBA{0, 0, 0, 70})
}

// ---- the hotels ----------------------------------------------------------------------------------------------

func drawMiaHotel(b *pixBuf, v int) {
	W, H := miaHotelW, miaHotelH
	wall, wallD, neon, neonD, trim := c(miaWhite), c(0xd8d0c8), c(miaPink), c(miaPinkD), c(miaPastelP)
	if v%2 == 1 {
		wall, wallD, neon, neonD, trim = c(0xeef6f4), c(0xc8dcd8), c(miaTurq), c(miaTurqD), c(miaPastelM)
	}
	const roof = 16 // the flat roof seen from above
	// the roof: a parapet all round, the cream deck, a water tank and the vents
	b.rect(0, 0, W, roof, c(0xe6dccc))
	b.rect(0, 0, W, 2, c(0xfff8ec))
	b.rect(0, 0, 2, roof, c(0xfff8ec))
	b.rect(W-2, 0, 2, roof, shade(c(0xe6dccc), 0.8))
	b.rect(18, 4, 10, 8, c(0xb8b0a4))
	b.rect(18, 4, 10, 2, c(0xd0c8bc))
	b.rect(W-30, 5, 8, 6, c(0xa8a098))
	// the facade
	fy := roof
	b.rect(0, fy, W, H-fy, wall)
	b.rect(W-6, fy, 6, H-fy, wallD) // the side in shadow
	b.rect(0, fy, W, 1, c(0xfffcf6))
	// the central fin: a stepped tower in the trim colour, above the entrance
	cx := W / 2
	b.rect(cx-14, fy, 28, H-fy-26, trim)
	b.rect(cx-8, fy, 16, H-fy-26, shade(trim, 1.08))
	for i := 0; i < 3; i++ { // the steps of the fin, up into the roof
		w := 22 - i*6
		b.rect(cx-w/2, roof-4-i*4, w, 4, shade(trim, 1.1-float64(i)*0.05))
	}
	b.rect(cx-1, fy+4, 2, H-fy-34, neon) // the neon tube down the fin
	// three floors of windows with the "eyebrows" (thin ledges) over them
	floors := []int{fy + 8, fy + 30, fy + 52}
	for fi, wy := range floors {
		b.rect(4, wy-3, cx-20, 2, wallD) // the eyebrow ledges, a shadow under each
		b.rect(cx+16, wy-3, W-cx-22, 2, wallD)
		b.rect(4, wy-1, cx-20, 1, shade(wallD, 0.85))
		b.rect(cx+16, wy-1, W-cx-22, 1, shade(wallD, 0.85))
		for x := 10; x < W-10; x += 18 {
			if x > cx-26 && x < cx+16 {
				continue
			}
			lit := miaHash(x+v*7, fi) % 5
			col := c(miaWinWarm)
			switch lit {
			case 0:
				col = c(0x3a3048) // dark
			case 1:
				col = c(miaWinCool)
			}
			b.rect(x, wy+2, 10, 12, c(0x6a6070))
			b.rect(x+1, wy+3, 8, 10, col)
			b.rect(x+1, wy+3, 8, 1, shade(col, 1.15))
			b.rect(x+5, wy+3, 1, 10, shade(col, 0.7)) // the mullion
		}
	}
	// the ground floor: a striped awning over the porch and the lit lobby
	gy := H - 26
	b.rect(0, gy, W, 26, shade(wall, 0.92))
	for x := 0; x < W; x++ {
		col := trim
		if (x/6)%2 == 1 {
			col = c(miaWhite)
		}
		b.rect(x, gy, 1, 7, col)
		if x%6 == 3 {
			b.set(x, gy+7, col)
		}
	}
	b.rect(0, gy+7, W, 1, shade(trim, 0.7))
	b.rect(cx-16, gy+10, 32, 16, c(0x4a3a30)) // the doors
	b.rect(cx-14, gy+12, 28, 14, c(0xffe0a0))
	b.rect(cx, gy+12, 1, 14, c(0xb08850))
	for _, x := range []int{12, 44, W - 64, W - 32} { // the shop windows of the bar on the porch
		b.rect(x, gy+11, 22, 11, c(0x5a4a40))
		b.rect(x+1, gy+12, 20, 9, c(miaWinWarm))
		b.rect(x+1, gy+18, 20, 3, shade(c(miaWinWarm), 0.8))
	}
	b.rect(0, H-4, W, 4, c(0xa89c90)) // the step
	b.rect(0, H-4, W, 1, c(0xd0c4b8))
	// the neon: tubes up both corners, along the roofline, and the name on the parapet
	b.rect(1, fy+1, 2, H-fy-30, neon)
	b.rect(W-8, fy+1, 2, H-fy-30, neon)
	b.rect(1, fy+1, W-8, 1, neonD)
	name := miaHotelNames[v%2]
	k := 2
	tw := vegasTextW(name, k)
	vegasNeon(b, name, cx-tw/2, 3, k, c(0xfff0fa), neon)
}

// ---- the band shell of the DJ ---------------------------------------------------------------------------------

func drawMiaShell(b *pixBuf, v int) {
	W, H := miaShellW, miaShellH
	cx := float64(W) / 2
	base := H - 14
	// the half dome: concentric rings from the outside in, white plaster with neon between them
	rings := []struct {
		r   float64
		col uint32
	}{{66, 0xf2ece4}, {62, miaPink}, {60, 0xe8e0d8}, {50, miaTurq}, {48, 0xded6ce}, {38, miaPink}, {36, 0xd2cac2}, {26, 0x2a2238}}
	for _, rg := range rings {
		for y := 0; y <= base; y++ {
			dy := float64(base-y) / (rg.r * 0.95)
			if dy > 1 {
				continue
			}
			w := rg.r * math.Sqrt(1-dy*dy)
			b.rect(int(math.Round(cx-w)), y, int(math.Round(2*w)), 1, c(rg.col))
		}
	}
	// lights in the dark heart of the shell
	for i := 0; i < 9; i++ {
		a := math.Pi * (0.1 + 0.8*float64(i)/8)
		x := cx - math.Cos(a)*20
		y := float64(base) - math.Sin(a)*18
		b.set(int(x), int(y), c([]uint32{miaPink, miaTurq, miaPastelY}[i%3]))
	}
	// the stage: a white platform with a neon edge
	b.rect(4, base, W-8, 10, c(0xe8e2da))
	b.rect(4, base, W-8, 2, c(0xfffaf2))
	b.rect(4, base+8, W-8, 2, c(miaPink))
	b.rect(4, base+10, W-8, 4, c(0x8a8090))
	b.rect(4, base+10, W-8, 1, c(0xb0a8b8))
}

// ---- the palm with fairy lights -------------------------------------------------------------------------------

func drawMiaPalmLit(b *pixBuf, v int) {
	drawPalm(b, v)
	cols := []uint32{miaPink, miaTurq, miaPastelY, 0xffffff, miaBlue}
	ps := palmShapes[((v%4)+4)%4]
	// the trunk: a spiral of bulbs, one row in three, on the left or right edge of the trunk
	k := 0
	for y := ps.crownY + 8; y < 68; y += 3 {
		l, r := -1, -1
		for x := 8; x < 40; x++ {
			if b.get(x, y).A > 0 {
				if l < 0 {
					l = x
				}
				r = x
			}
		}
		if l < 0 || r-l > 14 {
			continue
		}
		x := l
		if k%2 == 1 {
			x = r
		}
		b.set(x, y, c(cols[k%len(cols)]))
		k++
	}
	// the crown: bulbs dotted along the fronds
	for y := 0; y < ps.crownY+8; y++ {
		for x := 0; x < 48; x++ {
			if b.get(x, y).A == 0 || miaHash(x*31+v, y)%23 != 0 {
				continue
			}
			b.set(x, y, c(cols[miaHash(x, y+v)%len(cols)]))
		}
	}
}

// ---- the tiki bar --------------------------------------------------------------------------------------------

func drawMiaTiki(b *pixBuf, v int) {
	W := miaTikiW
	miaShadow(b, W/2, 63, 50)
	// the torches at both ends
	for _, x := range []int{3, W - 6} {
		b.rect(x, 22, 3, 42, c(0x7a5228))
		b.rect(x-1, 20, 5, 4, c(0x4a3418))
		b.ellipse(float64(x)+1.5, 16, 3, 5, c(0xff9a20))
		b.ellipse(float64(x)+1.5, 17, 1.6, 3, c(0xfff07a))
	}
	// the posts and the back shelf with the bottles
	for _, x := range []int{12, W - 16} {
		b.rect(x, 20, 4, 30, c(0xb89458))
		for y := 22; y < 50; y += 5 {
			b.rect(x, y, 4, 1, c(0x8a6a38))
		}
	}
	b.rect(16, 26, W-32, 14, c(0x3a2a20))
	for i, x := 0, 20; x < W-22; x, i = x+6, i+1 {
		col := []uint32{0x40c060, 0xd04040, 0xf0c040, 0x60a0e0, 0xe070c0}[i%5]
		b.rect(x, 29, 3, 8, c(col))
		b.rect(x+1, 27, 1, 2, c(col))
	}
	// the thatched roof: straw in strands with a darker fringe
	for y := 0; y < 22; y++ {
		inset := 22 - y
		if inset < 0 {
			inset = 0
		}
		inset = inset * 2 / 3
		for x := inset; x < W-inset; x++ {
			col := c(0xd8b060)
			switch miaHash(x, y/3) % 4 {
			case 0:
				col = c(0xb89040)
			case 1:
				col = c(0xe8c878)
			}
			b.set(x, y, col)
		}
	}
	for x := 0; x < W; x += 2 {
		b.rect(x, 20, 1, 3+miaHash(x, 9)%3, c(0x9a7430))
	}
	// the bamboo counter with the tiki masks
	b.rect(6, 40, W-12, 22, c(0xc8a060))
	b.rect(6, 40, W-12, 4, c(0xe8c890))
	for x := 8; x < W-8; x += 7 {
		b.rect(x, 44, 1, 18, c(0x8a6a38))
	}
	for i, x := range []int{W/2 - 30, W/2 - 4, W/2 + 22} {
		col := []uint32{0x8a5a2a, 0x6a8a3a, 0xa04a2a}[i]
		b.rect(x, 46, 10, 14, c(col))
		b.rect(x+2, 49, 2, 2, c(0xf8f0d0))
		b.rect(x+6, 49, 2, 2, c(0xf8f0d0))
		b.rect(x+3, 54, 4, 2, c(0x2a1a10))
		b.rect(x, 46, 10, 1, shade(c(col), 1.3))
	}
	b.rect(6, 62, W-12, 2, c(0x6a4a20))
	// a pink neon "TIKI" over the counter
	vegasNeon(b, "TIKI", W/2-7, 9, 1, c(0xfff0fa), c(miaPink))
}

// ---- the chiringuito of the sand ------------------------------------------------------------------------------

func drawMiaShack(b *pixBuf, v int) {
	W := miaShackW
	miaShadow(b, W/2, 61, 38)
	wood, woodD := c(0x9a6a3a), c(0x6a4420)
	if v%2 == 1 {
		wood, woodD = c(0x5aa8b8), c(0x3a7888) // painted turquoise
	}
	// the hut
	b.rect(6, 18, W-12, 44, wood)
	for y := 20; y < 62; y += 5 {
		b.rect(6, y, W-12, 1, woodD)
	}
	b.rect(W-10, 18, 4, 44, shade(wood, 0.8))
	// the hatch with the counter
	b.rect(14, 28, W-28, 14, c(0x2a1e1a))
	b.rect(16, 30, W-32, 10, c(0xffcf80))
	for i, x := 0, 18; x < W-20; x, i = x+7, i+1 {
		b.rect(x, 33, 3, 6, c([]uint32{0x50c070, 0xe05050, 0x60b0f0}[i%3]))
	}
	b.rect(10, 42, W-20, 4, c(0xe8d0a0))
	b.rect(10, 42, W-20, 1, c(0xfff0d0))
	// stools in front
	for _, x := range []int{20, W/2 - 2, W - 24} {
		b.rect(x, 52, 6, 2, c(miaPink))
		b.rect(x+2, 54, 2, 8, c(0x8a8a98))
	}
	// the palm-leaf roof
	for y := 0; y < 20; y++ {
		in := (20 - y) / 2
		for x := in; x < W-in; x++ {
			col := c(0x5aa040)
			switch miaHash(x/2, y) % 5 {
			case 0:
				col = c(0x3a7a2a)
			case 1:
				col = c(0x8ac050)
			}
			b.set(x, y, col)
		}
	}
	for x := 0; x < W; x += 3 {
		b.rect(x, 19, 2, 2+miaHash(x, 3)%3, c(0x3a6a22))
	}
	// the neon sign on the roof
	b.rect(W/2-11, 4, 22, 10, c(0x1a1220))
	vegasNeon(b, "BAR", W/2-5, 6, 1, c(0xfff0fa), c(miaPink))
}

// ---- the pastel lifeguard hut ----------------------------------------------------------------------------------

func drawMiaTower(b *pixBuf, v int) {
	W := miaTowerW
	miaShadow(b, W/2, 66, 18)
	// the stilts and the ramp
	for _, x := range []int{8, W - 11} {
		b.rect(x, 34, 3, 32, c(0xe8e0d0))
		b.rect(x+2, 34, 1, 32, c(0xb8b0a0))
	}
	b.line(8, 64, 2, 66, c(0xd0c8b8))
	for i := 0; i < 8; i++ { // the ramp down to the sand
		b.rect(W/2-4, 36+i*4, 8, 2, c(0xd8c8a8))
	}
	// the hut: pastel stripes, a window to the sea, the roof
	bands := []uint32{miaPastelP, miaPastelY, miaPastelM, 0x9ad0f8}
	for y := 14; y < 36; y++ {
		b.rect(4, y, W-8, 1, c(bands[(y-14)/6%len(bands)]))
	}
	b.rect(W-8, 14, 4, 22, color.RGBA{0, 0, 0, 40})
	b.rect(12, 18, W-24, 9, c(0x2a3a58))
	b.rect(13, 19, W-26, 7, c(0x6ac8f0))
	b.rect(2, 36, W-4, 3, c(0xe8e0d0)) // the deck
	b.rect(2, 10, W-4, 5, c(0xf06a8a))
	b.rect(4, 8, W-8, 2, c(0xff9ab0))
	// the red flag on its pole
	b.rect(W-6, 0, 1, 12, c(0xd8d8e0))
	b.rect(W-5, 0, 6, 4, c(0xe02020))
}

// ---- the classic convertible --------------------------------------------------------------------------------

func drawMiaCar(b *pixBuf, v int) {
	W := miaCarW
	cols := []uint32{0xff7ab8, 0x46d8d0, 0xf4f0e6, 0xe8483c}
	body := c(cols[v%4])
	bodyD, bodyL := shade(body, 0.72), shade(body, 1.15)
	flip := v%2 == 1
	set := func(x, y, w, h int, col color.RGBA) {
		if flip {
			x = W - x - w
		}
		b.rect(x, y, w, h, col)
	}
	miaShadow(b, W/2, 32, 36)
	// the long low body with the tail fin at the back (left) and the rounded nose (right)
	set(4, 14, W-8, 12, body)
	set(2, 17, 4, 8, body)
	set(W-6, 16, 4, 9, body)
	set(4, 14, W-8, 2, bodyL)
	set(2, 9, 10, 6, body) // the tail fin
	set(2, 9, 10, 1, bodyL)
	set(4, 24, W-8, 2, bodyD)
	// the open top: seats, the windscreen, the steering wheel
	set(16, 10, 40, 5, c(0xf4ece0))
	set(18, 11, 14, 3, c(0xc84050))
	set(36, 11, 14, 3, c(0xc84050))
	set(52, 6, 2, 6, c(0x9ad8f0))
	set(53, 6, 1, 6, c(0xe0f4ff))
	set(46, 8, 3, 3, c(0x2a2a30))
	// chrome: the side stripe, the bumpers, the lights
	set(6, 19, W-12, 1, c(0xe8eef4))
	set(0, 22, 4, 3, c(0xd0d8e0))
	set(W-4, 21, 4, 4, c(0xd0d8e0))
	set(W-6, 17, 2, 2, c(0xfff6c0))
	set(3, 18, 2, 2, c(0xff3030))
	// the whitewall tyres
	for _, x := range []int{14, W - 22} {
		set(x, 22, 10, 10, c(0x1a1a1e))
		set(x+2, 24, 6, 6, c(0xf4f4f0))
		set(x+3, 25, 4, 4, c(0xb0b8c0))
	}
}

// ---- the patio table with its parasol ------------------------------------------------------------------------

func drawMiaTable(b *pixBuf, v int) {
	W := miaTableW
	col := c(miaPink)
	if v%2 == 1 {
		col = c(miaTurq)
	}
	miaShadow(b, W/2, 56, 18)
	// two chairs at the sides
	for _, x := range []int{4, W - 12} {
		b.rect(x, 44, 8, 3, c(0xf4f0ea))
		b.rect(x, 38, 8, 6, c(0xe8e2da))
		b.rect(x+1, 47, 1, 8, c(0xb0aab0))
		b.rect(x+6, 47, 1, 8, c(0xb0aab0))
	}
	// the round table, a cocktail on it
	b.ellipse(float64(W)/2, 45, 11, 4, c(0xf8f4ee))
	b.rect(W/2-1, 48, 2, 8, c(0xb0aab0))
	b.rect(W/2-6, 41, 3, 3, c(0xff8a40))
	b.rect(W/2+4, 41, 3, 3, c(0x60d0ff))
	// the parasol: a pole and a striped canopy
	b.rect(W/2, 14, 1, 30, c(0xe8e8ee))
	for y := 0; y < 16; y++ {
		w := float64(y) * 1.5
		if w > 23 {
			w = 23
		}
		for x := int(float64(W)/2 - w); x <= int(float64(W)/2+w); x++ {
			cc := col
			if ((x-W/2+40)/5)%2 == 1 {
				cc = c(miaWhite)
			}
			if y > 12 {
				cc = shade(cc, 0.82)
			}
			b.set(x, y+2, cc)
		}
	}
	b.rect(W/2-1, 0, 2, 3, c(0xe8e8ee))
}

// ---- the coral stone wall ------------------------------------------------------------------------------------

func drawMiaCoral(b *pixBuf, v int) {
	W := miaCoralW
	b.rect(0, 2, W, 16, c(0xb8a68a))
	for y := 2; y < 18; y += 4 {
		off := (y / 4 % 2) * 5
		for x := -off; x < W; x += 10 {
			col := c([]uint32{0xd8c8a8, 0xccbb98, 0xe4d6b8, 0xc4b290}[miaHash(x+40, y)%4])
			b.rect(x+1, y+1, 8, 3, col)
			b.set(x+3, y+2, shade(col, 0.82)) // the holes of the coral stone
			b.set(x+6, y+1, shade(col, 0.86))
		}
	}
	b.rect(0, 0, W, 3, c(0xeee2c8)) // the cap stones
	b.rect(0, 2, W, 1, c(0xc8b898))
	b.rect(0, 16, W, 2, c(0x8a7a60))
}
