package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The helicopters, redrawn (v1.4.1): a shaded fuselage (light top, body colour, belly in
// the trim colour), blue glass with a glint, engine cowling, mast, tail boom with fin and
// stabiliser, skids on struts and a dark outline. Same canvas (112x64), anchor and layout
// as the old genHeliPal (props2.go, kept only to recognise the old exported copy), so the
// rotor, the tail rotor, the arrival door and the cabin heads still fall in place.
// Liveries (style): 0 plain civil, 1 FBI, 2 military, 3 SWAT, 4 rangers, 5 medical,
// 6 police (blue and white, checks and POLICE on the tail boom).
// ---------------------------------------------------------------------------

const heliStylePolice = 6

var (
	heliOutline = c(0x14141c)
	heliMetal   = c(0x2e2e38)
	heliMetalHi = c(0x62626e)
)

// genHeliStock: the stock helicopter (the police livery) as the game and the export use it.
func genHeliStock() *pixBuf {
	l := heliLivery[0]
	return genHeliSide(l[0], l[1], int(l[2])).scaled(wk).outlinedSel(0.45)
}

// heliStockSprite reports whether an exported helicopter is one of the built-in pictures:
// the new one or the one an older build exported (genHeli, props2.go). Only a sprite the
// user redrew replaces the liveries.
func heliStockSprite(p *pixBuf) bool {
	return sameSprite(p, genHeliStock()) || sameSprite(p, genHeli().scaled(wk).outlinedSel(0.45))
}

// heliTones: highlight, body, shadow of a colour.
func heliTones(col uint32) (hi, mid, lo color.RGBA) {
	m := c(col)
	return mixc(m, c(0xffffff), 0.35), m, shade(m, 0.72)
}

// heliGlass paints one pixel of glass: dark at the bottom, lighter at the top, a diagonal glint.
func heliGlass(b *pixBuf, x, y, top, bot int) {
	col := c(0x4f86c0)
	switch {
	case y >= bot-1:
		col = c(0x2c4f86)
	case y <= top+1:
		col = c(0x7ab4e0)
	}
	if d := (x + y) % 9; d == 0 || d == 1 {
		if y < bot-1 {
			col = c(0xc8ecff)
		}
	}
	b.set(x, y, col)
}

// heliFuse: the fuselage profile (cabin and boom) at column x; ok false outside.
func heliFuse(x int) (top, bot float64, ok bool) {
	fx := float64(x)
	switch {
	case x < 9 || x > 88:
		return 0, 0, false
	case x < 24: // the nose: the windscreen slopes up, the chin rounds off
		u := (fx - 9) / 15
		top = 36 - 15*math.Sqrt(u)
		bot = 41 + 3*math.Sqrt(u)
	case x <= 56: // the cabin
		top, bot = 21, 44
	case x <= 62: // the rear of the cabin tapers into the boom
		u := (fx - 56) / 6
		top, bot = 21+3*u, 44-6*u
	default: // the tail boom
		u := (fx - 62) / 26
		top, bot = 24+3*u, 38-4.5*u
	}
	return math.Round(top), math.Round(bot), true
}

// genHeliSide: the side view (nose to the left) in a livery.
func genHeliSide(body, trim uint32, style int) *pixBuf {
	b := newPix(112, 64)
	b.ox, b.oy = 1, 1
	hi, mid, lo := heliTones(body)
	thi, tmid, tlo := heliTones(trim)
	// skids and struts first: the fuselage covers their tops
	b.rect(12, 50, 54, 2, heliMetal)
	b.rect(12, 50, 54, 1, heliMetalHi)
	b.rect(10, 48, 2, 2, heliMetal)
	b.set(11, 49, heliMetalHi)
	for _, sx := range []int{22, 52} {
		b.rect(sx, 43, 2, 4, heliMetal)
		b.rect(sx-1, 47, 2, 3, heliMetal)
	}
	// engine cowling, mast and hub
	b.ellipse(43, 21, 14, 5, lo)
	b.ellipse(43, 20, 13, 4, mid)
	b.rect(32, 17, 22, 1, hi)
	b.rect(53, 18, 4, 3, heliMetal) // exhaust
	for i := 0; i < 3; i++ {
		b.rect(35+i*3, 19, 2, 2, lo) // intake grille
	}
	b.rect(39, 10, 3, 7, heliMetal)
	b.rect(35, 8, 11, 3, heliMetal)
	b.rect(36, 8, 9, 1, heliMetalHi)
	// fin and stabiliser
	for y := 12; y <= 32; y++ {
		x0 := 84 + (32-y)/4
		for x := x0; x <= 93; x++ {
			col := mid
			switch {
			case x == x0:
				col = hi
			case x >= 92:
				col = lo
			}
			b.set(x, y, col)
		}
	}
	b.rect(76, 32, 10, 2, lo)
	b.rect(76, 32, 10, 1, mid)
	b.rect(87, 16, 4, 4, heliMetal) // tail rotor hub
	b.rect(88, 17, 2, 2, heliMetalHi)
	// the fuselage, shaded by height: light top, body, belly in the trim colour, darker underside
	for x := 9; x <= 88; x++ {
		top, bot, ok := heliFuse(x)
		if !ok {
			continue
		}
		belly := top + (bot-top)*0.62
		if x < 30 { // the light belly sweeps up towards the nose
			belly -= float64(30-x) * 0.18
		}
		for y := int(top); y <= int(bot); y++ {
			fy := float64(y)
			col := mid
			switch {
			case y == int(top):
				col = hi
			case fy >= bot-1:
				col = tlo
			case fy >= belly:
				col = tmid
				if fy < belly+1 {
					col = thi
				}
			case fy <= top+2:
				col = mixc(hi, mid, 0.5)
			case fy >= belly-2:
				col = lo
			}
			b.set(x, y, col)
		}
	}
	// the cockpit glass under the sloping windscreen, a pillar and the cabin windows
	for x := 11; x <= 30; x++ {
		top, _, _ := heliFuse(x)
		t0, t1 := int(top)+1, 33
		if x < 14 {
			t1 = 33 - (14 - x)
		}
		for y := t0; y <= t1; y++ {
			heliGlass(b, x, y, int(top)+1, 33)
		}
	}
	b.rect(23, 21, 1, 13, lo)
	for _, wx := range []int{35, 43} {
		for x := wx; x < wx+6; x++ {
			for y := 24; y <= 31; y++ {
				if (x == wx || x == wx+5) && (y == 24 || y == 31) {
					continue // round corners
				}
				heliGlass(b, x, y, 24, 31)
			}
		}
	}
	b.rect(51, 24, 3, 5, c(0x4f86c0))
	b.rect(51, 24, 3, 1, c(0x7ab4e0))
	b.rect(32, 22, 1, 21, lo) // door seams
	b.rect(57, 23, 1, 17, lo)
	b.rect(30, 42, 3, 1, heliMetal)   // step
	b.rect(70, 25, 2, 1, c(0xe03030)) // beacon on the boom
	heliLiveryMarks(b, style, trim)
	heliOutlineBuf(b)
	return b
}

// heliLiveryMarks: the stripes, letters and badges of each livery on the side view.
func heliLiveryMarks(b *pixBuf, style int, trim uint32) {
	switch style {
	case 1: // FBI: violet band and three white blocks
		b.rect(34, 33, 24, 2, c(0xb842f5))
		b.rect(58, 30, 26, 2, c(0xb842f5))
		for i := 0; i < 3; i++ {
			b.rect(62+i*7, 26, 5, 3, c(0xf0f0f8))
		}
	case 2: // military: camo and rocket pods
		for _, p := range [][4]int{{18, 36, 6, 3}, {36, 33, 6, 3}, {48, 26, 7, 3}, {66, 28, 7, 2}, {44, 38, 7, 2}} {
			b.rect(p[0], p[1], p[2], p[3], c(0x2c3a1c))
		}
		b.rect(26, 44, 12, 3, c(0x1c2214))
		b.rect(42, 44, 12, 3, c(0x1c2214))
		b.rect(26, 44, 12, 1, c(0x3c4a2c))
		b.rect(42, 44, 12, 1, c(0x3c4a2c))
	case 3: // SWAT: yellow stripes
		b.rect(33, 33, 24, 2, c(0xffca26))
		b.rect(58, 29, 26, 2, c(0xffca26))
		b.rect(88, 22, 5, 2, c(0xffca26))
	case 4: // rangers: rainbow along the boom
		for i, cc := range []uint32{0xe03030, 0x3060e0, 0xf0d020, 0xf070b0, 0x30c050} {
			b.rect(60+i*5, 28, 5, 3, c(cc))
		}
	case 5: // medical: red band and a cross on the boom
		b.rect(58, 30, 26, 2, c(0xd02828))
		b.rect(62, 25, 11, 9, c(0xf8f8fc)) // a white badge with the red cross
		b.rect(66, 26, 3, 7, c(0xd02828))
		b.rect(64, 28, 7, 3, c(0xd02828))
	case heliStylePolice: // police: a band of checks under the windows and POLICE on the boom
		for x := 33; x < 57; x += 2 {
			for row := 0; row < 2; row++ {
				col := c(0xf0f0f6)
				if (x/2+row)%2 == 0 {
					col = c(0x1c2e6a)
				}
				b.rect(x, 32+row*2, 2, 2, col)
			}
		}
		_, bmid, blo := heliTones(heliLivery[0][0])
		for x := 59; x <= 85; x++ { // a blue band behind the letters, edged under them
			b.rect(x, 28, 1, 5, bmid)
			b.set(x, 33, blo)
		}
		heliText(b, "POLICE", 61, 28, c(0xf4f4fa))
		b.rect(88, 23, 5, 2, c(0xf0f0f6)) // a white flash on the fin
		b.rect(12, 41, 3, 2, c(0xfff4b0)) // searchlight under the nose
	default: // civil: a thin stripe along the cabin and the boom
		b.rect(33, 33, 24, 1, c(trim))
		b.rect(58, 30, 26, 1, c(trim))
	}
}

// heliGlyphs: a 3x5 pixel font for the livery letters.
var heliGlyphs = map[rune][5]string{
	'P': {"###", "#.#", "###", "#..", "#.."},
	'O': {"###", "#.#", "#.#", "#.#", "###"},
	'L': {"#..", "#..", "#..", "#..", "###"},
	'I': {"###", ".#.", ".#.", ".#.", "###"},
	'C': {"###", "#..", "#..", "#..", "###"},
	'E': {"###", "#..", "##.", "#..", "###"},
}

// heliText writes s with the 3x5 font, one pixel between letters.
func heliText(b *pixBuf, s string, x, y int, col color.RGBA) {
	for _, r := range s {
		g, ok := heliGlyphs[r]
		if ok {
			for row, line := range g {
				for k, ch := range line {
					if ch == '#' {
						b.set(x+k, y+row, col)
					}
				}
			}
		}
		x += 4
	}
}

// heliOutlineBuf rings the painted pixels with a dark outline (only on empty pixels).
func heliOutlineBuf(b *pixBuf) {
	w, h := b.w, b.h
	solid := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < w && y < h && b.p[(y*w+x)*4+3] > 0
	}
	var ring []int
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if solid(x, y) {
				continue
			}
			if solid(x-1, y) || solid(x+1, y) || solid(x, y-1) || solid(x, y+1) {
				ring = append(ring, y*w+x)
			}
		}
	}
	for _, i := range ring {
		p := i * 4
		b.p[p], b.p[p+1], b.p[p+2], b.p[p+3] = heliOutline.R, heliOutline.G, heliOutline.B, 255
	}
}

// ---- the rotors, drawn every frame -----------------------------------------------------------

// heliRotorTip: the colour of the blade tips (red and white for the police, light grey for the rest).
func heliRotorTip(police bool, k int) color.RGBA {
	if police {
		if k%2 == 0 {
			return rgb(0xe03030)
		}
		return rgb(0xf4f4f4)
	}
	return rgb(0xc8c8d0)
}

// drawHeliRotor paints the main rotor seen from the side or the front: two blades whose length
// in the picture grows and shrinks as they turn (a crisp pixel blade), over a faint wash
// (the blur of the spinning disc). half is the blade length in pixels.
func drawHeliRotor(dst *ebiten.Image, hx, hy, half, rot float64, police bool) {
	hx, hy = math.Round(hx), math.Round(hy)
	fillRect(dst, hx-half, hy, 2*half+1, 1, rgba(0x2a2a34, 70)) // the wash
	fillRect(dst, hx-half*0.7, hy-1, 1.4*half+1, 1, rgba(0x2a2a34, 36))
	for k := 0; k < 2; k++ {
		a := rot + float64(k)*math.Pi
		dx := math.Round(math.Cos(a) * half)
		dy := math.Round(math.Sin(a) * 1.5)
		x0, x1 := math.Min(hx, hx+dx), math.Max(hx, hx+dx)
		w := math.Max(2, x1-x0)
		fillRect(dst, x0, hy+dy-1, w, 2, rgba(0x22222a, 230))
		if math.Abs(dx) > 8 { // the coloured tip, in stripes like the picture of a police blade
			tip := hx + dx - 6
			if dx < 0 {
				tip = hx + dx
			}
			for s := 0.0; s < 6; s += 3 {
				fillRect(dst, tip+s, hy+dy-1, 3, 2, heliRotorTip(police, int(s/3)+k))
			}
		}
	}
	fillRect(dst, hx-3, hy-2, 7, 3, rgb(0x2e2e38))
	fillRect(dst, hx-2, hy-2, 5, 1, rgb(0x62626e))
}

// drawHeliTailRotor paints the tail rotor seen from the side: two crossed blades that swap length.
func drawHeliTailRotor(dst *ebiten.Image, tx, ty, rot float64, police bool) {
	tx, ty = math.Round(tx), math.Round(ty)
	const r = 6.0
	v := math.Round(math.Abs(math.Cos(rot)) * r)
	h := math.Round(math.Abs(math.Sin(rot)) * r)
	fillRect(dst, tx-r, ty-r, 2*r+1, 2*r+1, rgba(0x2a2a34, 22)) // the disc blur
	fillRect(dst, tx, ty-v, 1, 2*v+1, rgba(0x22222a, 220))
	fillRect(dst, tx-h, ty, 2*h+1, 1, rgba(0x22222a, 220))
	if v >= 3 {
		fillRect(dst, tx, ty-v, 1, 2, heliRotorTip(police, 0))
		fillRect(dst, tx, ty+v-1, 1, 2, heliRotorTip(police, 1))
	}
	if h >= 3 {
		fillRect(dst, tx-h, ty, 2, 1, heliRotorTip(police, 1))
		fillRect(dst, tx+h-1, ty, 2, 1, heliRotorTip(police, 0))
	}
}
