package game

import "image/color"

// ---------------------------------------------------------------------------
// INTERIOR FURNITURE AND DRINK BARS (v1.4.1, from the user's reference sheets: warm pixel-art living rooms and a
// brick-walled bar). One limited warm palette for every piece: a dark contour, 2-3 tones of shading lit from the
// top-left, whole pixels only (no anti-aliasing, nothing thinner than a pixel). Sizes, footprints, use points,
// hiding and the seat rows of seats.go are the ones of the old drawings: only the picture changed.
// ---------------------------------------------------------------------------

// furnTone: contour, shadow, body and light of one material.
type furnTone struct{ out, dk, md, lt color.RGBA }

func ft(out, dk, md, lt uint32) furnTone { return furnTone{c(out), c(dk), c(md), c(lt)} }

var (
	furnWood    = ft(0x2e1a10, 0x5a3220, 0x8a5230, 0xb4743e)
	furnWoodHi  = c(0xd09a5a)
	furnWoodDrk = ft(0x22140c, 0x3e2416, 0x5e3a22, 0x7e5232)
	furnBrass   = c(0xd0a848)
	furnChrome  = ft(0x2a2a30, 0x6a6e78, 0x9ea2ac, 0xd4d8de)
	// sofa and armchair fabrics: red, blue, green, mustard (+ cream for the white sofa)
	furnRed     = ft(0x3a1014, 0x6e2026, 0x9c3436, 0xc85a4e)
	furnBlue    = ft(0x14243a, 0x26446a, 0x3a6898, 0x6094c0)
	furnGreen   = ft(0x10281c, 0x1e4a32, 0x2e6e48, 0x52966a)
	furnMustard = ft(0x3e2a0c, 0x8a6018, 0xbc8a2a, 0xe2b650)
	furnCream   = ft(0x4a4038, 0xb8ac98, 0xdcd2bc, 0xf2ecdc)
	// the colours of the bottles and the books
	furnBottles = []uint32{0x3a8a4a, 0xc88a2a, 0xb03a3a, 0x3a6aa8, 0xd8e0dc, 0x7a4a22, 0x8a4a8a}
	furnBooks   = []uint32{0x9c3436, 0x2e6e48, 0xbc8a2a, 0x3a6898, 0x7a4a7a, 0xdcd2bc, 0xa8582e}
)

// fbox: a box with a one-pixel contour.
func fbox(b *pixBuf, x, y, w, h int, out, fill color.RGBA) {
	b.rect(x, y, w, h, out)
	if w > 2 && h > 2 {
		b.rect(x+1, y+1, w-2, h-2, fill)
	}
}

// couchFabric: the colour of couch variant v (0 red, 1 blue, 2 green, 3 mustard).
func couchFabric(v int) furnTone {
	return []furnTone{furnRed, furnBlue, furnGreen, furnMustard}[v%4]
}

// armchairFabric: variant 0 keeps the old blue, then green, red, mustard.
func armchairFabric(v int) furnTone {
	return []furnTone{furnBlue, furnGreen, furnRed, furnMustard}[v%4]
}

// sofaFabric: 0 the cream sofa, 1 mustard (was beige), 2 green, 3 blue.
func sofaFabric(v int) furnTone {
	return []furnTone{furnCream, furnMustard, furnGreen, furnBlue}[v%4]
}

// furnCushion: a seat cushion seen from above and in front (lit top, darker front face).
func furnCushion(b *pixBuf, x, y, w, h int, f furnTone) {
	fbox(b, x, y, w, h, f.out, f.md)
	top := (h - 2) / 2
	b.rect(x+1, y+1, w-2, top, f.lt)
	b.rect(x+1, y+h-2, w-2, 1, f.dk)
}

// furnArm: a rolled arm of a couch or an armchair. inner is the side that faces the seat (gets the shadow).
func furnArm(b *pixBuf, x, y, w, h int, f furnTone, innerRight bool) {
	fbox(b, x, y, w, h, f.out, f.md)
	b.rect(x+1, y+1, w-2, 2, f.lt)
	if innerRight {
		b.rect(x+w-2, y+3, 1, h-4, f.dk)
	} else {
		b.rect(x+1, y+3, 1, h-4, f.dk)
	}
}

// furnBack: a tufted backrest.
func furnBack(b *pixBuf, x, y, w, h int, f furnTone, tufts []int) {
	fbox(b, x, y, w, h, f.out, f.md)
	b.rect(x+1, y+1, w-2, 1, f.lt)
	b.rect(x+1, y+h-3, w-2, 2, f.dk)
	for i, tx := range tufts {
		ty := y + 4
		if i%2 == 1 {
			ty = y + 7
		}
		b.set(tx, ty, f.dk)
		b.set(tx+1, ty, f.dk)
		b.set(tx, ty+1, f.lt)
	}
}

func drawCouchArt(b *pixBuf, v int) {
	f := couchFabric(v)
	furnBack(b, 3, 0, 42, 13, f, []int{10, 16, 22, 28, 34})
	furnArm(b, 0, 5, 7, 19, f, true)
	furnArm(b, 41, 5, 7, 19, f, false)
	furnCushion(b, 7, 12, 17, 10, f)
	furnCushion(b, 24, 12, 17, 10, f)
	fbox(b, 1, 21, 46, 3, f.out, f.dk)
	for _, x := range []int{3, 13, 33, 43} {
		b.rect(x, 24, 2, 2, furnWood.dk)
		b.set(x, 25, furnWood.out)
	}
}

func drawArmchairArt(b *pixBuf, v int) {
	f := armchairFabric(v)
	furnBack(b, 3, 0, 20, 13, f, []int{9, 15})
	furnArm(b, 0, 5, 6, 19, f, true)
	furnArm(b, 20, 5, 6, 19, f, false)
	furnCushion(b, 6, 12, 14, 10, f)
	fbox(b, 1, 21, 24, 3, f.out, f.dk)
	for _, x := range []int{3, 21} {
		b.rect(x, 24, 2, 2, furnWood.dk)
		b.set(x, 25, furnWood.out)
	}
}

// drawSofaArt: the long sofa seen from above and from its side (back on the right: the seats look left, where the
// use points are).
func drawSofaArt(b *pixBuf, v int) {
	f := sofaFabric(v)
	fbox(b, 0, 0, 28, 62, f.out, f.md)
	// backrest along the right side
	b.rect(19, 1, 8, 60, f.md)
	b.rect(19, 1, 1, 60, f.dk)
	b.rect(20, 1, 6, 1, f.lt)
	b.rect(26, 1, 1, 60, f.dk)
	for y := 10; y < 54; y += 11 {
		b.set(22, y, f.dk)
		b.set(23, y, f.dk)
		b.set(22, y+1, f.lt)
	}
	// arms at both ends
	furnArmH := func(y int) {
		b.rect(1, y, 18, 7, f.md)
		b.rect(1, y, 18, 2, f.lt)
		b.rect(1, y+6, 18, 1, f.out)
	}
	furnArmH(1)
	furnArmH(54)
	b.rect(1, 60, 26, 1, f.dk)
	// two seat cushions
	furnCushionSide := func(y, h int) {
		fbox(b, 1, y, 19, h, f.out, f.lt)
		b.rect(2, y+1, 2, h-2, f.md) // the front edge (left)
		b.rect(17, y+1, 2, h-2, f.md)
		b.rect(5, y+1, 11, 1, shade(f.lt, 1.08))
	}
	furnCushionSide(7, 24)
	furnCushionSide(30, 25)
}

func drawBedArt(b *pixBuf, v int) {
	w := furnWood
	sheetOut, sheet, sheetDk := c(0x6a5e52), c(0xf2ecdc), c(0xcfc4b0)
	quilt := furnBlue
	// headboard
	fbox(b, 2, 1, 42, 11, w.out, w.md)
	b.rect(3, 2, 40, 1, w.lt)
	fbox(b, 7, 4, 32, 6, w.out, w.dk)
	b.rect(8, 5, 30, 1, w.md)
	// mattress and pillows
	fbox(b, 3, 11, 40, 25, sheetOut, sheet)
	for _, px := range []int{6, 25} {
		fbox(b, px, 12, 15, 8, sheetOut, sheet)
		b.rect(px+1, 18, 13, 1, sheetDk)
		b.rect(px+1, 13, 3, 1, c(0xffffff))
	}
	// the quilt, turned down at the top
	b.rect(4, 21, 38, 2, sheet)
	b.rect(4, 22, 38, 1, sheetDk)
	b.rect(4, 23, 38, 12, quilt.md)
	b.rect(4, 23, 38, 1, quilt.lt)
	b.rect(4, 23, 1, 12, quilt.dk)
	b.rect(41, 23, 1, 12, quilt.dk)
	for x := 6; x < 41; x += 3 {
		b.set(x, 29, quilt.dk)
	}
	b.rect(4, 34, 38, 1, quilt.dk)
	// posts and footboard
	for _, px := range []int{0, 42} {
		fbox(b, px, 0, 4, 14, w.out, w.lt)
		b.set(px+1, 1, furnWoodHi)
		b.rect(px+2, 2, 1, 11, w.md)
		fbox(b, px, 32, 4, 8, w.out, w.lt)
		b.rect(px+2, 33, 1, 6, w.md)
	}
	fbox(b, 3, 35, 40, 5, w.out, w.md)
	b.rect(4, 36, 38, 1, w.lt)
}

func drawTVArt(b *pixBuf, v int) {
	w := furnWood
	// the cabinet
	fbox(b, 2, 21, 26, 10, w.out, w.md)
	b.rect(3, 22, 24, 2, w.lt)
	b.rect(3, 22, 24, 1, furnWoodHi)
	fbox(b, 4, 24, 11, 6, w.out, w.dk)
	fbox(b, 15, 24, 11, 6, w.out, w.dk)
	b.set(13, 26, furnBrass)
	b.set(16, 26, furnBrass)
	b.rect(3, 31, 2, 1, w.out)
	b.rect(25, 31, 2, 1, w.out)
	// the set
	b.rect(13, 19, 4, 3, c(0x2a2830))
	fbox(b, 3, 1, 24, 19, c(0x0e0c10), c(0x24222a))
	b.rect(4, 2, 22, 1, c(0x3a3842))
	b.rect(5, 3, 20, 14, c(0x2a5a7a))
	b.rect(5, 3, 20, 5, c(0x3e7ea4))
	b.rect(5, 3, 20, 2, c(0x5a9ec4))
	b.rect(5, 13, 20, 4, c(0x24506c))
	b.line(8, 15, 13, 5, c(0x8ac8e4))
	b.line(10, 15, 15, 5, c(0x5a9ec4))
	b.set(24, 18, c(0xe04a3a))
}

func drawPlantArt(b *pixBuf, v int) {
	leafOut, leafDk, leafMd, leafLt := c(0x10301a), c(0x22602e), c(0x34883e), c(0x5ab060)
	// the pot
	fbox(b, 3, 19, 10, 9, c(0x4a2010), c(0xb05a32))
	b.rect(4, 21, 1, 6, c(0xd07a46))
	b.rect(11, 21, 1, 6, c(0x7a3a1e))
	fbox(b, 2, 18, 12, 3, c(0x4a2010), c(0xd07a46))
	b.rect(3, 18, 10, 1, c(0x3a2214))
	// stem and leaves (contour first, then the fills)
	b.rect(7, 12, 2, 7, leafDk)
	b.ellipse(4.5, 12, 4.5, 6.5, leafOut)
	b.ellipse(11.5, 12, 4.5, 6.5, leafOut)
	b.ellipse(8, 7, 4, 7, leafOut)
	b.ellipse(4.5, 12, 3.5, 5.5, leafDk)
	b.ellipse(11.5, 12, 3.5, 5.5, leafMd)
	b.ellipse(8, 7, 3, 6, leafMd)
	b.ellipse(7, 5, 1.5, 3.5, leafLt)
	b.ellipse(10.5, 10, 1.5, 3, leafLt)
	b.ellipse(3.5, 11, 1.2, 2.5, leafMd)
	b.rect(8, 3, 1, 9, leafDk)
}

func drawLampArt(b *pixBuf, v int) {
	shOut, shDk, sh, shLt := c(0x6a4a24), c(0xc89a5a), c(0xf0d49a), c(0xfff0c0)
	// the shade, wider at the bottom
	for y := 1; y <= 11; y++ {
		hw := 3 + (y-1)*3/10
		b.rect(6-hw-1, y, 2*hw+2, 1, shOut)
		if y > 1 && y < 11 {
			b.rect(6-hw, y, 2*hw, 1, sh)
			b.set(6-hw, y, shLt)
			b.set(6+hw-1, y, shDk)
		}
	}
	b.rect(3, 10, 6, 1, c(0xfff6d0)) // the glow under the shade
	// pole and base
	b.rect(5, 12, 2, 37, c(0x3a2a1a))
	b.rect(5, 12, 1, 37, c(0x9a7630))
	fbox(b, 2, 48, 8, 4, c(0x2a1a10), furnBrass)
	b.rect(3, 49, 6, 1, c(0xe8c870))
}

func drawBookshelfArt(b *pixBuf, v int) {
	w := furnWood
	fbox(b, 0, 0, 38, 50, w.out, w.md)
	b.rect(1, 1, 36, 3, w.lt)
	b.rect(1, 1, 36, 1, furnWoodHi)
	b.rect(1, 3, 36, 1, w.dk)
	b.rect(4, 4, 30, 42, c(0x3a2214)) // the back of the shelves
	b.rect(33, 4, 1, 42, w.dk)
	tops := []int{4, 15, 26, 37}
	for row, top := range tops {
		sy := top + 10 // the board under this row of books
		b.rect(4, sy, 30, 2, w.md)
		b.rect(4, sy, 30, 1, w.lt)
		x, i := 5, row*3
		for x < 32 {
			bw := 2 + (i*7)%2
			h := 6 + (i*5)%4
			if row == 2 && x >= 22 && x < 25 { // a little pot plant on the third shelf
				b.rect(23, sy-3, 5, 3, c(0xb05a32))
				b.rect(23, sy-3, 5, 1, c(0xd07a46))
				b.ellipse(25.5, float64(sy-6), 3, 3, c(0x34883e))
				b.set(24, sy-7, c(0x5ab060))
				x = 29
				continue
			}
			if x+bw > 33 {
				break
			}
			col := c(furnBooks[i%len(furnBooks)])
			b.rect(x, sy-h, bw, h, col)
			b.rect(x, sy-h, 1, h, shade(col, 1.25))
			b.rect(x, sy-h+2, bw, 1, shade(col, 0.6))
			x += bw
			if i%4 == 3 {
				x++ // a gap between books
			}
			i++
		}
	}
	b.rect(1, 48, 3, 2, w.out)
	b.rect(34, 48, 3, 2, w.out)
	b.rect(4, 48, 30, 1, w.dk)
}

func drawFridgeArt(b *pixBuf, v int) {
	out, body, lt, dk := c(0x4a4038), c(0xe4d8bc), c(0xf8f0dc), c(0xbcae90)
	fbox(b, 0, 1, 22, 37, out, body)
	b.rect(1, 0, 20, 1, out) // rounded top
	b.rect(1, 2, 2, 35, lt)
	b.rect(1, 2, 20, 1, lt)
	b.rect(18, 2, 3, 35, dk)
	b.rect(1, 14, 20, 1, out) // the two doors
	b.rect(1, 15, 20, 1, lt)
	b.rect(16, 5, 2, 7, furnChrome.out)
	b.rect(16, 5, 1, 7, furnChrome.lt)
	b.rect(16, 18, 2, 10, furnChrome.out)
	b.rect(16, 18, 1, 10, furnChrome.lt)
	b.rect(5, 20, 2, 2, c(0xc03a36)) // magnets and a note
	b.rect(9, 23, 2, 2, c(0x3a6898))
	b.rect(5, 26, 5, 4, c(0xf8f4e8))
	b.rect(6, 25, 3, 1, c(0xe2b650))
	fbox(b, 0, 37, 22, 3, out, c(0x6a6052))
	b.rect(2, 38, 18, 1, c(0x8a8070))
}

// drawRedStool: a red bar stool at (cx, top), 13 pixels tall.
func drawRedStool(b *pixBuf, cx, top int) {
	red := ft(0x4a1010, 0x7a1a1c, 0xc03a36, 0xe8685a)
	b.rect(cx-3, top, 7, 1, red.out)
	b.rect(cx-4, top+1, 9, 3, red.out)
	b.rect(cx-3, top+1, 7, 1, red.lt)
	b.rect(cx-3, top+2, 7, 1, red.md)
	b.rect(cx-3, top+3, 7, 1, red.dk)
	b.rect(cx-3, top+4, 7, 1, red.out)
	b.rect(cx, top+5, 1, 6, furnChrome.lt)
	b.rect(cx+1, top+5, 1, 6, furnChrome.dk)
	b.rect(cx-2, top+8, 5, 1, furnChrome.md)
	b.rect(cx-2, top+11, 5, 1, furnChrome.dk)
	b.rect(cx-3, top+12, 7, 1, furnChrome.out)
}

func drawStoolArt(b *pixBuf, v int) {
	red := ft(0x4a1010, 0x7a1a1c, 0xc03a36, 0xe8685a)
	b.ellipse(6, 5.5, 5.5, 3, red.out)
	b.ellipse(6, 5, 4.5, 2.2, red.md)
	b.rect(3, 4, 5, 1, red.lt)
	b.rect(2, 7, 8, 1, red.dk)
	b.rect(5, 8, 2, 9, furnChrome.dk)
	b.rect(5, 8, 1, 9, furnChrome.lt)
	b.rect(3, 13, 6, 1, furnChrome.md)
	b.ellipse(6, 18, 4, 1.6, furnChrome.out)
	b.ellipse(6, 17.6, 3, 1, furnChrome.md)
}

func drawClosetArt(b *pixBuf, v int) {
	w := furnWood
	fbox(b, 0, 0, 28, 45, w.out, w.md)
	b.rect(1, 1, 26, 3, w.lt) // the crown
	b.rect(1, 1, 26, 1, furnWoodHi)
	b.rect(1, 4, 26, 1, w.out)
	for _, px := range []int{2, 15} {
		fbox(b, px, 6, 11, 35, w.out, w.dk)
		b.rect(px+2, 8, 7, 31, w.md)
		b.rect(px+2, 8, 1, 31, w.lt)
	}
	b.rect(13, 5, 2, 38, w.out)
	b.set(12, 24, furnBrass)
	b.set(15, 24, furnBrass)
	b.rect(1, 42, 26, 2, w.dk)
	b.rect(1, 45, 3, 1, w.out) // feet
	b.rect(24, 45, 3, 1, w.out)
}

func drawChairArt(b *pixBuf, v int) {
	w := furnWood
	if v%2 == 1 {
		w = furnWoodDrk
	}
	b.ellipse(9, 24, 7, 1.8, color.RGBA{0, 0, 0, 70})
	// back: two posts, a top rail and slats
	fbox(b, 3, 1, 12, 4, w.out, w.lt)
	b.rect(4, 2, 10, 1, shade(w.lt, 1.15))
	b.rect(3, 5, 2, 8, w.out)
	b.rect(13, 5, 2, 8, w.out)
	b.rect(4, 5, 1, 8, w.md)
	b.rect(13, 5, 1, 8, w.md)
	b.rect(7, 5, 1, 8, w.md)
	b.rect(10, 5, 1, 8, w.md)
	b.rect(5, 9, 8, 1, w.dk)
	// seat and legs
	fbox(b, 2, 13, 14, 4, w.out, w.md)
	b.rect(3, 14, 12, 1, w.lt)
	b.rect(3, 17, 2, 7, w.out)
	b.rect(13, 17, 2, 7, w.out)
	b.rect(3, 17, 1, 6, w.dk)
	b.rect(13, 17, 1, 6, w.dk)
}

// drawBarrelTableArt: the barrel used as a table, with drinks on the lid.
func drawBarrelTableArt(b *pixBuf, v int) {
	w := furnWood
	b.ellipse(17, 24, 13, 3, w.out)
	fbox(b, 4, 10, 26, 15, w.out, w.md)
	for x := 8; x < 28; x += 5 {
		b.rect(x, 12, 1, 12, w.dk) // staves
	}
	b.rect(5, 12, 2, 12, w.lt)
	b.rect(27, 12, 2, 12, w.dk)
	b.rect(4, 14, 26, 2, furnChrome.dk)
	b.rect(4, 14, 26, 1, furnChrome.md)
	b.rect(4, 21, 26, 2, furnChrome.dk)
	b.rect(4, 21, 26, 1, furnChrome.md)
	b.ellipse(17, 10, 14, 6.5, w.out)
	b.ellipse(17, 9.5, 12.5, 5.2, w.lt)
	b.ellipse(17, 10.5, 10, 3.5, w.md)
	// a beer, a red drink and a blue cocktail
	b.rect(10, 5, 3, 4, c(0xd89a30))
	b.rect(10, 5, 3, 1, c(0xf8f0dc))
	b.rect(10, 9, 3, 1, c(0x6a4a18))
	b.rect(16, 6, 2, 3, c(0xc03a36))
	b.rect(16, 9, 2, 1, c(0x5a1a1a))
	b.rect(21, 7, 3, 2, c(0x4a9ac8))
	b.rect(22, 9, 1, 1, c(0x9aa4ae))
}

func drawCounterArt(b *pixBuf, v int) {
	w := furnWood
	fbox(b, 0, 6, 38, 24, w.out, w.md)
	// the worktop and the sink
	b.rect(1, 7, 36, 8, c(0xe4dcca))
	b.rect(1, 7, 36, 1, c(0xf8f2e4))
	b.rect(1, 14, 36, 1, c(0xa89c86))
	b.ellipse(19, 10.5, 8, 3, furnChrome.dk)
	b.ellipse(19, 10.5, 6.5, 2, furnChrome.md)
	b.rect(18, 3, 2, 6, furnChrome.dk)
	b.rect(18, 3, 1, 6, furnChrome.lt)
	b.rect(15, 3, 6, 2, furnChrome.dk)
	b.rect(15, 3, 6, 1, furnChrome.lt)
	// two cupboard doors
	b.rect(1, 15, 36, 1, w.lt)
	for _, px := range []int{3, 20} {
		fbox(b, px, 17, 15, 11, w.out, w.dk)
		b.rect(px+1, 18, 13, 9, w.md)
		b.rect(px+1, 18, 13, 1, w.lt)
	}
	b.rect(16, 21, 1, 3, furnBrass)
	b.rect(21, 21, 1, 3, furnBrass)
}

// barGlyphs: the letters B, A and R, 3x5 pixels each (rows top to bottom, bit 2 = left column).
var barGlyphs = [3][5]uint8{
	{6, 5, 6, 5, 6}, // B
	{2, 5, 7, 5, 5}, // A
	{6, 5, 6, 5, 5}, // R
}

// drawBarSign: the lit "BAR" panel at (x, y): 15x9 pixels.
func drawBarSign(b *pixBuf, x, y int, neon, glow color.RGBA) {
	fbox(b, x, y, 15, 9, c(0x14101a), c(0x2a1e2a))
	b.rect(x+1, y+1, 13, 1, glow) // the glow of the tube on the frame
	b.rect(x+1, y+7, 13, 1, glow)
	for i, g := range barGlyphs {
		for row, bits := range g {
			for col := 0; col < 3; col++ {
				if bits&(4>>col) != 0 {
					b.set(x+2+i*4+col, y+2+row, neon)
				}
			}
		}
	}
}

// drawBarArt: the drinks bar. Variant 0 is the pub (brick wall, wooden counter); variant 1 the white club bar
// (dark tiles, marble counter, cyan neon). Both have shelves of bottles, the BAR sign, beer taps, a drinks fridge
// at the right, a string of lights on the counter and two red stools between the three drinking places.
func drawBarArt(b *pixBuf, v int) {
	wall, wall2, mortar := c(0x9a4a34), c(0x84402e), c(0x4a2a22)
	top := ft(0x2e1a10, 0x6a3a20, 0xa8693a, 0xd09a5a)
	front := furnWood
	neon, glow := c(0xffd27a), c(0x8a3a3a)
	if v == 1 {
		wall, wall2, mortar = c(0x2a4a56), c(0x22404c), c(0x14262e)
		top = ft(0x4a5262, 0xa8b0c0, 0xe4e8f0, 0xffffff)
		front = ft(0x4a5262, 0xa8b4c8, 0xd4dcea, 0xf4f8ff)
		neon, glow = c(0x70eeff), c(0x1e5a6a)
	}
	// the back wall: bricks (or tiles) with their mortar
	b.rect(1, 0, 74, 11, mortar)
	for row := 0; row < 4; row++ {
		y := row * 3
		off := (row % 2) * 3
		for x := 1 - off; x < 75; x += 6 {
			col := wall
			if (x/6+row)%3 == 0 {
				col = wall2
			}
			x0, w := x, 5
			if x0 < 1 {
				w -= 1 - x0
				x0 = 1
			}
			if x0+w > 75 {
				w = 75 - x0
			}
			b.rect(x0, y, w, 2, col)
		}
	}
	// two shelves of bottles at each side of the sign
	shelf := func(x0, x1 int) {
		for _, sy := range []int{5, 10} {
			b.rect(x0, sy, x1-x0, 1, top.md)
			for x, i := x0+1, x0/3+sy; x+2 <= x1; x, i = x+3, i+1 {
				col := c(furnBottles[i%len(furnBottles)])
				b.rect(x, sy-3, 2, 3, col)
				b.set(x, sy-3, shade(col, 1.3))
				b.set(x+(i%2), sy-4, shade(col, 0.7)) // the neck
			}
		}
	}
	shelf(2, 29)
	shelf(46, 62)
	drawBarSign(b, 30, 0, neon, glow)
	// the drinks fridge
	fbox(b, 63, 0, 12, 11, c(0x2a2a30), c(0xd8dce0))
	b.rect(65, 2, 8, 7, c(0x9ad8e8))
	for i, y := range []int{2, 5} {
		for x := 65; x < 73; x += 2 {
			b.set(x, y, c(furnBottles[(x+i)%4]))
			b.set(x, y+1, c(furnBottles[(x+i)%4]))
		}
		b.rect(65, y+2, 8, 1, c(0x5a8a9a))
	}
	// the counter top
	fbox(b, 0, 11, 76, 9, top.out, top.md)
	b.rect(1, 12, 74, 1, top.lt)
	b.rect(1, 18, 74, 1, top.dk)
	// beer taps, glasses
	fbox(b, 16, 10, 12, 3, furnChrome.out, furnChrome.lt)
	for i, x := range []int{18, 22, 26} {
		b.rect(x, 8, 1, 2, furnChrome.dk)
		b.rect(x-1, 5, 2, 3, c(0x1a1010))
		b.rect(x-1, 5, 1, 3, c([]uint32{0xc03a36, 0xe2b650, 0x3a8a4a}[i]))
	}
	b.rect(46, 13, 3, 4, c(0xd89a30)) // a beer
	b.rect(46, 13, 3, 1, c(0xf8f0dc))
	b.rect(54, 14, 3, 1, c(0xd8e0e4)) // a cocktail glass
	b.set(55, 15, c(0xd8e0e4))
	b.rect(55, 16, 1, 1, c(0xd8e0e4))
	b.set(54, 14, c(0xe85a8a))
	b.rect(8, 14, 2, 3, c(0xd8e0e4)) // a glass of water
	// the front: panels, a string of lights, the brass foot rail and the kick
	fbox(b, 0, 19, 76, 19, front.out, front.md)
	for x := 3; x+12 <= 74; x += 14 {
		fbox(b, x, 22, 12, 10, front.dk, front.md)
		b.rect(x+1, 23, 10, 1, front.lt)
	}
	for x := 2; x < 75; x += 4 {
		col := c(0xffe08a)
		if (x/4)%2 == 1 {
			col = c(0xff9a4a)
		}
		if v == 1 {
			col = c(0x70eeff)
			if (x/4)%2 == 1 {
				col = c(0xff7ad0)
			}
		}
		b.set(x, 20, col)
	}
	rail := furnBrass
	if v == 1 {
		rail = c(0x40e0ff)
	}
	b.rect(1, 33, 74, 1, rail)
	b.rect(1, 34, 74, 3, shade(front.out, 1.4))
	// two red stools between the drinking places
	drawRedStool(b, 25, 25)
	drawRedStool(b, 51, 25)
}
