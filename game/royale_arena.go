package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BATTLE ROYAL, the ARENA (v1.9.207). The party was a flat grey floor with a thin line. Now it is a real arena, painted
// ONCE by code into a picture (LevelDef.PaintBG: the game draws it as one image every frame, exactly what it did with the
// grey floor, so the 600 people cost the same):
//
//   - the COURT: the whole enclosure royArenaX0..X1 x royArenaY0..Y1 (where the feet may be) plus the room of a body
//     around it: a slate floor with grain, scuffs and the seams of its slabs, in two tones by bands;
//   - its DRAWING in off-white paint: the border line all round, the half-way line, the centre circle with its spot,
//     an area in front of each end, the four corner arcs and a wider ring;
//   - the EDGE of the enclosure: a kerb of yellow and black stripes right outside the border line (nobody's feet go
//     past it: royaleClamp);
//   - AMBIENCE around the limits: a grandstand full of people over the top (under the HUD), boards along it, lamp
//     posts on both sides and the heads of a front row at the bottom.
//
// Nothing here is solid or hides anybody: it is paint under the feet (royale_bounds_test.go TestRoyaleOpenPlazaNoCover).
// The numbers and the rules of the mode are untouched.
// ---------------------------------------------------------------------------

// The court: the enclosure plus the room of a body (a guest is about 16 px wide and his feet stop at the limits).
const (
	royCourtX0 = royArenaX0 - 10
	royCourtY0 = royArenaY0 - 8
	royCourtX1 = royArenaX1 + 10
	royCourtY1 = royArenaY1 + 6
	royKerb    = 5 // px of the striped kerb all round the court
	royLineW   = 2 // px of the painted lines
	royCentreR = 58.0
	royRingRX  = 250.0 // the wide ring: an ellipse round the centre
	royRingRY  = 150.0
	royAreaW   = 104.0 // the area in front of each end
	royAreaH   = 196.0
	royCornerR = 26.0
)

var (
	royFloorA = rgb(0x4b6170) // the two tones of the court (bands)
	royFloorB = rgb(0x435866)
	royPaint  = rgb(0xdfe7ea) // the painted lines
	royKerbY  = rgb(0xe6b422)
	royKerbK  = rgb(0x22222a)
	royOuter  = rgb(0x17151e) // the ground outside the court
)

// royHash: a fixed noise by pixel (the picture is the same every time).
func royHash(x, y, s int) uint32 {
	h := uint32(x)*0x9E3779B1 ^ uint32(y)*0x85EBCA77 ^ uint32(s)*0xC2B2AE3D
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}

// royaleBG: the picture of the arena for the game (LevelDef.PaintBG).
func royaleBG() *ebiten.Image { return ebiten.NewImageFromImage(royaleBGImage()) }

// royInCourt: the pixel is floor of the court.
func royInCourt(x, y int) bool {
	return float64(x) >= royCourtX0 && float64(x) < royCourtX1 && float64(y) >= royCourtY0 && float64(y) < royCourtY1
}

// royOnKerb: the pixel is in the striped kerb right outside the court.
func royOnKerb(x, y int) bool {
	fx, fy := float64(x), float64(y)
	if royInCourt(x, y) {
		return false
	}
	return fx >= royCourtX0-royKerb && fx < royCourtX1+royKerb && fy >= royCourtY0-royKerb && fy < royCourtY1+royKerb
}

// royOnLine: the pixel is paint of the drawing of the court.
func royOnLine(x, y int) bool {
	if !royInCourt(x, y) {
		return false
	}
	fx, fy := float64(x)+0.5, float64(y)+0.5
	w := float64(royLineW)
	cx, cy := (royArenaX0+royArenaX1)/2, (royArenaY0+royArenaY1)/2
	// the border line, 3 px inside the court
	bx0, by0, bx1, by1 := royCourtX0+3, royCourtY0+3, royCourtX1-3, royCourtY1-3
	if fx >= bx0 && fx < bx1 && fy >= by0 && fy < by1 && (fx < bx0+w || fx >= bx1-w || fy < by0+w || fy >= by1-w) {
		return true
	}
	if fx < bx0 || fx >= bx1 || fy < by0 || fy >= by1 {
		return false
	}
	// the half-way line
	if math.Abs(fx-cx) < w/2 {
		return true
	}
	// the centre circle and its spot
	d := math.Hypot(fx-cx, fy-cy)
	if math.Abs(d-royCentreR) < w/2 || d < 4 {
		return true
	}
	// the wide ring (an ellipse), dashed
	e := math.Hypot((fx-cx)/royRingRX, (fy-cy)/royRingRY)
	if math.Abs(e-1) < w/2/royRingRY {
		if a := math.Atan2(fy-cy, fx-cx); int(math.Floor((a+math.Pi)/(2*math.Pi)*72))%2 == 0 {
			return true
		}
	}
	// the area in front of each end
	for _, ax := range [2]float64{bx0, bx1 - royAreaW} {
		ay0, ay1 := cy-royAreaH/2, cy+royAreaH/2
		if fx >= ax && fx < ax+royAreaW && fy >= ay0 && fy < ay1 {
			inner := ax + royAreaW - w // the side that looks at the centre
			if ax != bx0 {
				inner = ax
			}
			if fy < ay0+w || fy >= ay1-w || (fx >= inner && fx < inner+w) {
				return true
			}
		}
	}
	// the corner arcs
	for _, c := range [4][2]float64{{bx0, by0}, {bx1, by0}, {bx0, by1}, {bx1, by1}} {
		if math.Abs(math.Hypot(fx-c[0], fy-c[1])-royCornerR) < w/2 {
			return true
		}
	}
	return false
}

// royFloorAt: the colour of the court at a pixel, without the paint: bands of two tones, grain, seams and scuffs.
func royFloorAt(x, y int) color.RGBA {
	c := royFloorA
	if (x-int(royCourtX0))/76%2 == 1 {
		c = royFloorB
	}
	n := royHash(x/2, y/2, 7)
	k := 0.94 + float64(n&15)/15*0.12 // the grain
	if (x-int(royCourtX0))%76 == 0 || (y-int(royCourtY0))%68 == 0 {
		k *= 0.86 // the seams of the slabs
	}
	if royHash(x/3, y/2, 19)%211 == 0 {
		k *= 0.78 // a scuff
	}
	if royHash(x, y, 31)%389 == 0 {
		k *= 1.22 // a bright speck
	}
	if d := float64(y) - royCourtY0; d < 7 {
		k *= 0.78 + 0.22*d/7 // the shadow of the boards over the top of the court
	}
	return shade(c, k)
}

// royaleBGImage: the arena, pixel by pixel (the tests read it).
func royaleBGImage() *image.RGBA {
	const W, H = screenW, screenH
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			var c color.RGBA
			switch {
			case royOnLine(x, y):
				c = mixc(royFloorAt(x, y), royPaint, 0.78)
				if royHash(x, y, 43)%9 == 0 {
					c = mixc(royFloorAt(x, y), royPaint, 0.5) // worn paint
				}
			case royInCourt(x, y):
				c = royFloorAt(x, y)
			case royOnKerb(x, y):
				c = royKerbK
				if (x+y)/5%2 == 0 {
					c = royKerbY
				}
			default:
				c = royOuter
				if royHash(x/2, y/2, 3)%7 == 0 {
					c = shade(royOuter, 1.25)
				}
			}
			img.SetRGBA(x, y, c)
		}
	}
	royPaintStand(img)
	royPaintSides(img)
	return img
}

// royRect fills a rectangle of the picture (clipped).
func royRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := maxI(0, y); yy < minI(screenH, y+h); yy++ {
		for xx := maxI(0, x); xx < minI(screenW, x+w); xx++ {
			img.SetRGBA(xx, yy, c)
		}
	}
}

// royPaintStand: the grandstand over the top of the court: six tiers of people, a rail and a row of boards.
func royPaintStand(img *image.RGBA) {
	top := int(royCourtY0) - royKerb // the first row over the kerb
	const tiers, tierH, boardH = 6, 15, 11
	base := top - boardH - 2 // the feet of the lowest tier
	skins := [4]color.RGBA{rgb(0xe8b890), rgb(0xc88a60), rgb(0x8a5a3a), rgb(0xf0cca8)}
	shirts := [8]color.RGBA{rgb(0xc84a4a), rgb(0x4a78c8), rgb(0xd8b840), rgb(0x4aa868), rgb(0xa858b8), rgb(0xd88040), rgb(0xd8d8e0), rgb(0x40a8b0)}
	for i := 0; i < tiers; i++ {
		y1 := base - i*tierH // the bottom of this tier
		far := 1 - 0.09*float64(i)
		bench := shade(rgb(0x2c2638), far)
		if i%2 == 1 {
			bench = shade(rgb(0x262032), far)
		}
		royRect(img, 0, y1-tierH, screenW, tierH, bench)
		royRect(img, 0, y1-1, screenW, 1, shade(rgb(0x3c3650), far))
		for x := 2 + i%2*4; x < screenW-6; x += 8 {
			n := royHash(x, i, 57)
			if n%11 == 0 {
				continue // an empty seat
			}
			up := int(n >> 4 % 2)                                                          // some stand up
			shirt, skin := shade(shirts[n>>8%8], 0.6*far), shade(skins[n>>12%4], 0.68*far) // in the shade: the court is what shines
			royRect(img, x, y1-7-up, 6, 6+up, shirt)
			royRect(img, x+1, y1-11-up, 4, 4, skin)
			if n>>16%5 == 0 { // arms up
				royRect(img, x-1, y1-12-up, 1, 5, skin)
				royRect(img, x+6, y1-12-up, 1, 5, skin)
			}
		}
	}
	royRect(img, 0, 0, screenW, base-tiers*tierH, rgb(0x100e16)) // the dark over the last tier
	// the rail and the boards along the court
	royRect(img, 0, base, screenW, 2, rgb(0x8a90a4))
	boards := [5]color.RGBA{rgb(0x7a2434), rgb(0x24467a), rgb(0x7a6420), rgb(0x245a3c), rgb(0x54307a)}
	for x, k := 0, 0; x < screenW; x, k = x+64, k+1 {
		c := boards[k%len(boards)]
		royRect(img, x, base+2, 62, boardH, c)
		royRect(img, x, base+2, 62, 1, shade(c, 1.5))
		royRect(img, x+10, base+6, 42, 3, shade(c, 1.35)) // a stripe where the name of a sponsor would go
		royRect(img, x+62, base+2, 2, boardH, rgb(0x14121a))
	}
}

// royPaintSides: lamp posts on both sides of the court and the heads of a front row along the bottom.
func royPaintSides(img *image.RGBA) {
	x0, x1 := int(royCourtX0)-royKerb, int(royCourtX1)+royKerb
	y0, y1 := int(royCourtY0)-royKerb, int(royCourtY1)+royKerb
	for y := y0 + 30; y < y1-10; y += 56 {
		for _, x := range [2]int{x0/2 - 1, x1 + (screenW-x1)/2 - 1} {
			royRect(img, x, y, 3, 16, rgb(0x3a3648))
			royRect(img, x-1, y-3, 5, 4, rgb(0xf4dc78))
			royRect(img, x, y-2, 3, 2, rgb(0xfff6c8))
		}
	}
	// the front row along the bottom: heads and shoulders seen from behind
	hair := [5]color.RGBA{rgb(0x2a2026), rgb(0x5a3a22), rgb(0x8a6a30), rgb(0x3a3a44), rgb(0x7a2a2a)}
	for x := 4; x < screenW-8; x += 11 {
		n := royHash(x, 3, 91)
		if n%9 == 0 {
			continue
		}
		top := y1 + 7 + int(n>>4%3)
		royRect(img, x, top+5, 9, screenH-top-5, shade(rgb(0x3a3448), 0.8+float64(n>>8%4)*0.1))
		royRect(img, x+2, top, 5, 6, hair[n>>12%5])
	}
}
