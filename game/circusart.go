package game

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// v1.4.1 art: the festival tents are big-top circus tents (red and white stripes, pointed dome with a scalloped
// valance, dark wedge door, pole with a yellow pennant) and the toilets carry a "WC" sign (same in ES and EN).
// Only the drawing changes: size, footprint, hide and use points of the props are the same as before.
// ---------------------------------------------------------------------------

// circusTentCols: [stripe, white, pennant] per variant; red/white is the main one (two of the four variants).
var circusTentCols = [][3]uint32{
	{0xd8283c, 0xf4f0e6, 0xf4d040}, // red
	{0x2a6ad0, 0xf4f0e6, 0xf4d040}, // blue
	{0xd8283c, 0xf4f0e6, 0xf4d040}, // red
	{0xe8b020, 0xf4f0e6, 0xd8283c}, // yellow (red pennant, so it shows)
}

const (
	circusOutline  = 0x2a1a24
	circusDoorDark = 0x1a1626
	circusPole     = 0x2f8a86
)

// drawCircusTent draws the big top in the 66x54 box of the "tent" prop.
func drawCircusTent(b *pixBuf, v int) {
	pal := circusTentCols[((v%4)+4)%4]
	main, white, flag := c(pal[0]), c(pal[1]), c(pal[2])
	stripe := func(i int) color.RGBA {
		if i%2 == 0 {
			return main
		}
		return white
	}
	const cx = 33
	// the wall: vertical stripes, flaring a little towards the ground
	for y := 31; y < 53; y++ {
		l, r := 4-(y-31)/7, 61+(y-31)/7
		hw := float64(r-l+1) / 2
		for x := l; x <= r; x++ {
			u := (float64(x) + 0.5 - cx) / hw
			b.set(x, y, shade(stripe(int(math.Floor((u+1)*6))), 0.86)) // the wall is in the shade of the valance
		}
	}
	b.rect(1, 52, 64, 1, shade(main, 0.6))
	// the door: a dark wedge from under the valance to the ground, with the curtain edges
	for y := 35; y < 52; y++ {
		hw := (y - 35) * 9 / 17
		for x := cx - hw - 1; x <= cx+hw; x++ {
			b.set(x, y, c(circusDoorDark))
		}
		b.set(cx-hw-2, y, shade(main, 0.7))
		b.set(cx+hw+1, y, shade(main, 0.7))
	}
	// the dome: a concave cone from the peak to the eaves, stripes running to the top
	for y := 8; y < 30; y++ {
		t := float64(y-8) / 21
		hw := 1 + 30*math.Pow(t, 1.8)
		for x := int(math.Floor(cx - hw)); x < int(math.Ceil(cx+hw)); x++ {
			u := (float64(x) + 0.5 - cx) / hw
			if u < -1 || u > 1 {
				continue
			}
			b.set(x, y, stripe(int(math.Floor((u+1)*5))))
		}
	}
	// the eave rim and the scalloped valance, each scallop with a dark seam under it
	b.rect(2, 28, 62, 1, c(circusOutline))
	b.rect(1, 29, 64, 2, white)
	for i, x := 0, 1; x < 65; i, x = i+1, x+8 {
		col := main
		if i%2 == 1 {
			col = white
		}
		b.rect(x, 31, 8, 2, col)
		b.rect(x+1, 33, 6, 1, col)
		b.rect(x+2, 34, 4, 1, col)
		seam := c(circusOutline)
		b.set(x, 33, seam)
		b.set(x+7, 33, seam)
		b.set(x+1, 34, seam)
		b.set(x+6, 34, seam)
		b.rect(x+2, 35, 4, 1, seam)
	}
	// the pole and the pennant (swallowtail)
	b.rect(32, 0, 2, 10, c(circusPole))
	b.rect(34, 0, 7, 1, flag)
	b.rect(34, 1, 5, 1, flag)
	b.rect(34, 2, 7, 1, shade(flag, 0.82))
	// a dark outline all round (no antialias: a pixel is either the outline or not)
	o := c(circusOutline)
	var edge [][2]int
	for y := 0; y < 54; y++ {
		for x := 0; x < 66; x++ {
			if b.get(x, y).A == 0 {
				continue
			}
			if b.get(x-1, y).A == 0 || b.get(x+1, y).A == 0 || b.get(x, y-1).A == 0 || b.get(x, y+1).A == 0 {
				edge = append(edge, [2]int{x, y})
			}
		}
	}
	for _, e := range edge {
		if e[0] >= 32 && e[1] <= 7 {
			continue // the thin pole and pennant keep their colour
		}
		b.set(e[0], e[1], o)
	}
}

// wcGlyphW / wcGlyphC: 5x5 W, 4x5 C; wcGlyphC3 is a 3x5 C for the tiny tank of the toilet bowl.
var (
	wcGlyphW  = []string{"X...X", "X...X", "X.X.X", "X.X.X", ".X.X."}
	wcGlyphC  = []string{".XXX", "X...", "X...", "X...", ".XXX"}
	wcGlyphC3 = []string{"XXX", "X..", "X..", "X..", "XXX"}
)

// wcInk / wcPlate: dark letters on a white plate (reads on the blue, green and grey booths).
const (
	wcInk    = 0x1a2030
	wcPlate  = 0xf4f4ee
	wcBorder = 0x2a3040
)

// drawWCLetters writes "WC" with its top-left at (x, y).
func drawWCLetters(b *pixBuf, x, y int, narrow bool, ink color.RGBA) {
	put := func(g []string, x0 int) {
		for j, row := range g {
			for i, ch := range row {
				if ch == 'X' {
					b.set(x0+i, y+j, ink)
				}
			}
		}
	}
	put(wcGlyphW, x)
	if narrow {
		put(wcGlyphC3, x+6)
	} else {
		put(wcGlyphC, x+6)
	}
}

// drawWCSign draws a 14x9 bordered plate with "WC" at (x, y).
func drawWCSign(b *pixBuf, x, y int) {
	b.rect(x, y, 14, 9, c(wcBorder))
	b.rect(x+1, y+1, 12, 7, c(wcPlate))
	drawWCLetters(b, x+2, y+2, false, c(wcInk))
}
