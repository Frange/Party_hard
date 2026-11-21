package game

import "image/color"

// ---------------------------------------------------------------------------
// The props of the COMISARÍA (comisaria.go), drawn by code in the palette of the game (no anti-aliasing):
//   com_patrol   a parked patrol car of one unit (variant = unitPolice..unitRangers): the same side views as the cars
//                that bring the police (vaPoliceSide, vehart.go), with the light bar flashing (animated). Solid.
//   com_booth    the guard booth by the main gate (light blue walls, a window, a flat roof with a lamp). Solid.
//   com_barrier  the raised red and white barrier of the gate on its yellow post (only the post is solid).
//   com_stop     STOP and its white line painted on the ground of the gate (flat, never blocks).
//   com_bay      the white lines of one parking bay (flat).
//   com_stain    an oil stain on the asphalt (flat, 3 shapes).
//   com_steps    the three stone steps in front of the main door (flat: people walk on them).
//   com_post     a brick post of the iron fence with its stone cap. Solid (small).
// ---------------------------------------------------------------------------

func init() {
	pk := propKinds
	pk["com_patrol"] = &PropKind{W: 66, H: 36, FW: 62, FH: 16, Vars: 5, Draw: func(b *pixBuf, v int) { vaPoliceSide(b, v%5, 0) }}
	pk["com_booth"] = &PropKind{W: 44, H: 48, FW: 38, FH: 18, Draw: drawComBooth}
	pk["com_barrier"] = &PropKind{W: 64, H: 56, FW: 6, FH: 4, NoSolid: true, Draw: drawComBarrier}
	pk["com_stop"] = &PropKind{W: 56, H: 18, FW: 4, FH: 3, NoSolid: true, SortOff: -600, Draw: drawComStop}
	pk["com_bay"] = &PropKind{W: 80, H: 44, FW: 4, FH: 3, NoSolid: true, SortOff: -600, Draw: drawComBay}
	pk["com_stain"] = &PropKind{W: 30, H: 12, FW: 4, FH: 3, NoSolid: true, SortOff: -600, Vars: 3, Draw: drawComStain}
	pk["com_steps"] = &PropKind{W: 66, H: 16, FW: 4, FH: 3, NoSolid: true, SortOff: -600, Draw: drawComSteps}
	pk["com_post"] = &PropKind{W: 14, H: 26, FW: 10, FH: 6, Draw: drawComPost}
	for _, n := range []string{"com_barrier", "com_stop", "com_bay", "com_stain", "com_steps"} {
		overlayKinds[n] = true
	}
	roadOK["com_patrol"] = true // parked on the asphalt of the car parks
	propAnims["com_patrol"] = &propAnim{n: vaBarFrames, fps: 5, draw: func(b *pixBuf, k *PropKind, v, f int) { vaPoliceSide(b, v%5, f) }}
}

var (
	comBrick  = rgb(0xa84a34)
	comBrickD = rgb(0x7a3024)
	comBrickL = rgb(0xc8644a)
	comMortar = rgb(0x5a2a22)
	comStone  = rgb(0xd8d4cc)
	comStoneD = rgb(0x9a968e)
	comNavy   = rgb(0x26304e)
	comGlass  = rgb(0x4aa8b4)
	comGlassL = rgb(0x8ad8de)
	comWhite  = rgb(0xeef0f2)
	comYellow = rgb(0xf0c020)
	comRed    = rgb(0xd02a2a)
	comInk    = rgb(0x1a1c24)
)

func drawComBooth(b *pixBuf, v int) {
	b.ellipse(22, 46, 21, 3, color.RGBA{0, 0, 0, 70})
	wall, wallD := rgb(0x8ab4d8), rgb(0x5a84a8)
	b.rect(3, 16, 38, 30, wall)   // the front
	b.rect(3, 40, 38, 6, wallD)   // the plinth
	b.rect(2, 8, 40, 8, comStone) // the flat roof
	b.rect(2, 14, 40, 2, comStoneD)
	b.rect(18, 4, 8, 4, comYellow) // the lamp on the roof
	b.rect(19, 5, 6, 1, rgb(0xfff2a0))
	b.rect(6, 19, 20, 14, comNavy) // the window with the guard's desk lamp glow
	b.rect(7, 20, 18, 12, comGlass)
	b.rect(7, 20, 18, 3, comGlassL)
	b.rect(16, 20, 1, 12, comNavy)
	b.rect(29, 19, 9, 21, rgb(0x3a4a66)) // the door
	b.rect(36, 29, 1, 2, comYellow)
	b.rect(6, 34, 20, 2, comStoneD) // the sill
}

// drawComBarrier: the post on the anchor (x 32) and the arm raised up to the left.
func drawComBarrier(b *pixBuf, v int) {
	b.ellipse(32, 54, 6, 2, color.RGBA{0, 0, 0, 70})
	b.rect(28, 36, 8, 18, comYellow) // the post with its motor box
	b.rect(28, 36, 8, 2, rgb(0xfff0a0))
	b.rect(28, 50, 8, 4, rgb(0xa88010))
	b.rect(30, 40, 4, 3, comInk)
	// the arm: from the hinge (31, 38) up and to the left, red and white bands of 6 px
	for i := 0; i <= 44; i++ {
		x := 31 - i*26/44
		y := 38 - i*34/44
		col := comWhite
		if (i/6)%2 == 1 {
			col = comRed
		}
		b.rect(x-1, y-1, 3, 3, col)
	}
	b.rect(30, 36, 4, 4, comInk) // the hinge
}

// comGlyphs: the 5x5 letters of the painted signs of the station.
var comGlyphs = map[rune][5]string{
	'P': {"####.", "#...#", "####.", "#....", "#...."},
	'O': {".###.", "#...#", "#...#", "#...#", ".###."},
	'L': {"#....", "#....", "#....", "#....", "#####"},
	'I': {".###.", "..#..", "..#..", "..#..", ".###."},
	'C': {".####", "#....", "#....", "#....", ".####"},
	'A': {".###.", "#...#", "#####", "#...#", "#...#"},
	'E': {"#####", "#....", "####.", "#....", "#####"},
	'S': {".####", "#....", ".###.", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#.."},
}

// comText paints s with the 5x5 letters at scale k (6k per letter); Í is an I with its accent above. Returns the width.
func comText(b *pixBuf, s string, x, y, k int, col color.RGBA) int {
	cx := x
	for _, r := range s {
		if r == 'Í' {
			r = 'I'
			b.rect(cx+3*k, y-2*k, k, k, col)
			b.rect(cx+2*k+k/2, y-k-k/2, k, k/2+1, col)
		}
		if g, ok := comGlyphs[r]; ok {
			for gy := 0; gy < 5; gy++ {
				for gx := 0; gx < 5; gx++ {
					if g[gy][gx] == '#' {
						b.rect(cx+gx*k, y+gy*k, k, k, col)
					}
				}
			}
		}
		cx += 6 * k
	}
	return cx - x - k
}

// comTextW: the width comText gives.
func comTextW(s string, k int) int {
	n := 0
	for range s {
		n++
	}
	return n*6*k - k
}

func drawComStop(b *pixBuf, v int) {
	b.rect(2, 1, 52, 2, comWhite) // the stop line
	comText(b, "STOP", 5, 6, 2, comYellow)
}

func drawComBay(b *pixBuf, v int) {
	b.rect(2, 1, 76, 1, comWhite)
	b.rect(2, 42, 76, 1, comWhite)
	b.rect(76, 1, 1, 42, comWhite) // the back of the bay
}

func drawComStain(b *pixBuf, v int) {
	dark, darker := color.RGBA{14, 14, 18, 150}, color.RGBA{6, 6, 10, 170}
	switch v % 3 {
	case 0:
		b.ellipse(15, 6, 12, 4, dark)
		b.ellipse(11, 5, 5, 2, darker)
	case 1:
		b.ellipse(10, 6, 8, 4, dark)
		b.ellipse(21, 7, 6, 3, dark)
		b.ellipse(20, 7, 2, 1, darker)
	default:
		b.ellipse(14, 6, 10, 5, dark)
		b.ellipse(25, 4, 3, 2, dark)
		b.ellipse(14, 7, 4, 2, darker)
	}
}

func drawComSteps(b *pixBuf, v int) {
	for i := 0; i < 3; i++ {
		y := i * 5
		b.rect(1, y, 64, 5, shade(comStone, 1-0.08*float64(i)))
		b.rect(1, y+4, 64, 1, comStoneD)
	}
	b.rect(0, 0, 1, 15, comStoneD)
	b.rect(65, 0, 1, 15, comStoneD)
}

func drawComPost(b *pixBuf, v int) {
	b.ellipse(7, 25, 6, 1.5, color.RGBA{0, 0, 0, 70})
	b.rect(2, 6, 10, 19, comBrick)
	for y := 8; y < 25; y += 3 { // the courses of bricks
		b.rect(2, y, 10, 1, comMortar)
		off := 4
		if (y/3)%2 == 0 {
			off = 7
		}
		b.set(2+off, y+1, comMortar)
	}
	b.rect(2, 6, 1, 19, comBrickL)
	b.rect(11, 6, 1, 19, comBrickD)
	b.rect(1, 2, 12, 4, comStone) // the cap
	b.rect(1, 5, 12, 1, comStoneD)
	b.rect(3, 0, 8, 2, comStone)
}
