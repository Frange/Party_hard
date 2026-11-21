package game

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// The galleon's own pieces (v1.7.0, BARCO PIRATA rebuilt): the captain's cabin on the quarterdeck (the stern castle),
// an iron cage with a skeleton (the brig), the plank to walk out over the north rail (bodies thrown from it sink:
// pirate_acts.go), a cargo net with the catch, the open hold full of rum barrels (guests go down for a drink) and the
// treasure wheel (it spins: pirate_acts.go). Pixel art in the style of pirate_props.go.
// ---------------------------------------------------------------------------

const (
	pwheelFrames = 8 // one frame per slice: frame f brings slice (2+f)%8 under the pointer
	pirPlankName = "pplank"
	pirWheelName = "pwheelfort"
)

func init() {
	pk := propKinds
	pk["pcabin"] = &PropKind{W: 56, H: 80, FW: 48, FH: 44, Draw: drawPirateCabin}
	pk["pcage"] = &PropKind{W: 28, H: 42, FW: 26, FH: 12, Draw: drawPirateCage}
	pk[pirPlankName] = &PropKind{W: 18, H: 66, FW: 14, FH: 8, Draw: drawPiratePlank}
	pk["pnet"] = &PropKind{W: 36, H: 16, FW: 28, FH: 6, NoSolid: true, Draw: drawPirateNet}
	pk["phold"] = &PropKind{W: 68, H: 40, FW: 64, FH: 30, UseKind: "drink", Use: []Vec{{-22, 10}, {22, 10}}, Draw: drawPirateHold}
	pk[pirWheelName] = &PropKind{W: 42, H: 58, FW: 24, FH: 10, Vars: pwheelFrames, Draw: drawPirateWheel}
	overlayKinds["pnet"] = true
}

// drawPirateCabin: the cabin of the captain on the poop deck: a planked roof with a lit skylight and a gold rail, and
// its front (south) wall with the door under a skull plaque, two lit windows and a hanging lantern.
func drawPirateCabin(b *pixBuf, v int) {
	wood, woodD, woodL := rgb(0x7a2e24), rgb(0x22140e), rgb(0x9a4434) // a red-painted cabin, dark planked roof
	gold := pirGoldTrim
	b.ellipse(28, 78, 26, 2, color.RGBA{0, 0, 0, 80})
	// the roof, seen from above (y 4..54)
	for y := 4; y < 54; y++ {
		for x := 2; x < 54; x++ {
			c := rgb(0x3a2a22)
			if (y-4)%6 == 5 {
				c = woodD
			} else if (x+(y/6)*13)%30 == 0 {
				c = woodD
			}
			b.set(x, y, c)
		}
	}
	b.rect(2, 4, 52, 1, rgb(0x5a4434))
	b.rect(2, 4, 1, 50, rgb(0x5a4434))
	b.rect(53, 4, 1, 50, woodD)
	for x := 2; x < 54; x += 3 { // the gilt railing round the roof
		b.rect(x, 2, 1, 3, gold)
	}
	b.rect(2, 2, 52, 1, gold)
	b.rect(18, 18, 20, 14, woodD) // the skylight, lit from inside
	b.rect(19, 19, 18, 12, rgb(0xc89050))
	b.rect(19, 24, 18, 1, woodD)
	b.rect(27, 19, 1, 12, woodD)
	b.rect(19, 19, 18, 2, rgb(0xf0c880))
	b.rect(44, 8, 4, 10, rgb(0x2a2a30)) // the stove pipe
	b.rect(44, 8, 4, 1, rgb(0x5a5a66))
	// the front wall (y 54..78)
	b.rect(2, 54, 52, 24, wood)
	for y := 56; y < 78; y += 4 {
		b.rect(2, y, 52, 1, shade(wood, 0.7))
	}
	b.rect(2, 54, 52, 2, gold) // the gilt cornice
	b.rect(2, 54, 1, 24, woodL)
	b.rect(53, 54, 1, 24, woodD)
	b.rect(22, 60, 12, 18, rgb(0x1a100c)) // the door
	b.rect(23, 61, 10, 17, rgb(0x3a2418))
	b.rect(27, 61, 1, 17, rgb(0x1a100c))
	b.set(31, 70, gold)
	b.rect(24, 56, 8, 4, rgb(0xe8e4dc)) // the skull plaque
	b.set(26, 57, rgb(0x14101a))
	b.set(29, 57, rgb(0x14101a))
	b.rect(26, 59, 4, 1, rgb(0x14101a))
	for _, x := range []int{6, 40} { // the windows
		b.rect(x, 61, 10, 9, gold)
		b.rect(x+1, 62, 8, 7, rgb(0xd09a58))
		b.rect(x+1, 65, 8, 1, rgb(0x2a1a14))
		b.rect(x+4, 62, 1, 7, rgb(0x2a1a14))
		b.rect(x+1, 62, 8, 1, rgb(0xf0c880))
	}
	b.rect(18, 58, 1, 4, rgb(0x2a2a30)) // the lantern by the door
	b.rect(16, 62, 5, 6, rgb(0x2a2a30))
	b.rect(17, 63, 3, 4, rgb(0xf8d088))
}

// drawPirateCage: the brig on deck: an iron cage with a skeleton sitting in it and a padlock.
func drawPirateCage(b *pixBuf, v int) {
	iron, ironL, ironD := rgb(0x3a3a44), rgb(0x7a7a88), rgb(0x1a1a22)
	b.ellipse(14, 40, 13, 2, color.RGBA{0, 0, 0, 80})
	b.rect(1, 34, 26, 6, rgb(0x4a3020)) // the wooden floor of the cage
	b.rect(1, 34, 26, 1, rgb(0x6a4a30))
	// the skeleton sitting inside, behind the bars
	bone, boneD := rgb(0xe0dccc), rgb(0xa8a494)
	b.rect(9, 14, 8, 7, bone) // the skull
	b.rect(10, 16, 2, 2, rgb(0x14101a))
	b.rect(14, 16, 2, 2, rgb(0x14101a))
	b.rect(11, 20, 4, 1, boneD)
	b.rect(12, 21, 2, 7, bone) // the spine and the ribs
	for y := 22; y < 28; y += 2 {
		b.rect(9, y, 8, 1, boneD)
	}
	b.rect(6, 22, 3, 1, bone) // an arm raised to the bars
	b.rect(5, 18, 1, 5, bone)
	b.rect(9, 30, 10, 2, bone) // the legs
	b.rect(18, 30, 2, 4, bone)
	// the bars, the rings and the top
	for x := 1; x < 28; x += 4 {
		b.rect(x, 6, 2, 29, iron)
		b.set(x, 6, ironL)
	}
	for _, y := range []int{6, 20, 33} {
		b.rect(1, y, 26, 2, iron)
		b.rect(1, y, 26, 1, ironL)
	}
	for y := 0; y < 6; y++ { // the dome and the ring to hang it
		w := 13 - (6-y)*2
		if w > 0 {
			b.rect(14-w, y, 2*w, 1, iron)
		}
	}
	b.rect(12, 0, 4, 2, ironD)
	b.rect(21, 22, 5, 5, rgb(0xb08a30)) // the padlock
	b.rect(22, 20, 3, 2, ironL)
}

// drawPiratePlank: the plank to walk: a narrow board lashed to the rail and running out over the water (north, up the
// screen), its far end a little bent and splintered.
func drawPiratePlank(b *pixBuf, v int) {
	wood, woodL, woodD := rgb(0x9a7650), rgb(0xc09a6a), rgb(0x4a3424)
	for y := 0; y < 62; y++ {
		sag := 0
		if y < 10 {
			sag = (10 - y) / 4 // the far end droops
		}
		x0 := 3 + sag/2
		b.rect(x0, y, 12, 1, wood)
		b.set(x0, y, woodL)
		b.set(x0+11, y, woodD)
		if y%5 == 2 {
			b.set(x0+4+(y/5)%4, y, shade(wood, 0.85)) // the grain
		}
		if y%14 == 6 {
			b.rect(x0+1, y, 10, 1, woodD) // the joints
		}
	}
	b.rect(5, 0, 2, 2, color.RGBA{0, 0, 0, 0}) // the splintered end
	b.set(12, 1, color.RGBA{0, 0, 0, 0})
	for _, y := range []int{44, 50} { // the lashings to the rail
		b.rect(3, y, 12, 2, rgb(0xc8b088))
		b.rect(3, y+1, 12, 1, rgb(0x8a7458))
	}
	b.ellipse(9, 64, 7, 1.5, color.RGBA{0, 0, 0, 70})
	b.rect(1, 58, 16, 6, rgb(0x5a3e2a)) // the block that holds it on deck
	b.rect(1, 58, 16, 1, rgb(0x8a6a4a))
}

// drawPirateNet: a cargo net heaped on the deck with the night's catch: fish, a crab, a boot.
func drawPirateNet(b *pixBuf, v int) {
	rope, ropeD := rgb(0xa89070), rgb(0x6a5a44)
	b.ellipse(18, 13, 16, 3, color.RGBA{0, 0, 0, 60})
	for y := 3; y < 15; y++ {
		w := int(16 * math.Sqrt(1-math.Pow(float64(y-9)/7, 2)))
		for x := 18 - w; x < 18+w; x++ {
			if (x+y)%4 == 0 || (x-y+40)%4 == 0 {
				b.set(x, y, rope)
			} else if (x+y)%4 == 2 {
				b.set(x, y, ropeD)
			}
		}
	}
	b.rect(8, 7, 7, 3, rgb(0x8aa0b8)) // a fish
	b.rect(6, 8, 2, 1, rgb(0x8aa0b8))
	b.set(14, 8, rgb(0x14101a))
	b.rect(20, 9, 6, 3, rgb(0xc04a30)) // a crab
	b.set(19, 8, rgb(0xc04a30))
	b.set(26, 8, rgb(0xc04a30))
	b.rect(13, 11, 4, 4, rgb(0x3a2a20)) // an old boot
	b.rect(13, 13, 6, 2, rgb(0x3a2a20))
}

// drawPirateHold: the open hold: a coaming of heavy timber, the dark inside lit by a lamp below, rum barrels stacked
// down there and the ladder going down.
func drawPirateHold(b *pixBuf, v int) {
	b.ellipse(34, 39, 32, 2, color.RGBA{0, 0, 0, 70})
	b.cube(1, 8, 66, 32, 4, rgb(0x7a5a40), rgb(0x4a3424)) // the coaming
	b.rect(5, 12, 58, 24, rgb(0x0e0806))                  // the opening
	for y := 12; y < 36; y++ {                            // the lamp light below
		for x := 5; x < 63; x++ {
			d := math.Hypot(float64(x-44), float64(y-30)) / 30
			if d < 1 {
				b.set(x, y, mixc(rgb(0x0e0806), rgb(0x8a5a30), 0.55*(1-d)))
			}
		}
	}
	for i, x := range []int{12, 24, 36} { // the barrels down below, smaller and darker
		pirateBarrel(b, x, 20+(i%2)*2, 10, 12, rgb(0x5a3a26))
		b.rect(x+2, 25+(i%2)*2, 6, 2, rgb(0xd8c8a0))
	}
	pirateBarrel(b, 48, 24, 10, 10, rgb(0x6a4a30))
	for y := 12; y < 36; y++ { // the ladder
		b.set(54, y, rgb(0x8a6a4a))
		b.set(60, y, rgb(0x8a6a4a))
		if y%4 == 0 {
			b.rect(54, y, 7, 1, rgb(0x8a6a4a))
		}
	}
	b.rect(5, 12, 58, 1, rgb(0x2a1a10))
	b.rect(1, 8, 66, 1, rgb(0x9a7a56))
}

// pirWheelSlice: the prize of each of the eight slices (pirWheelPrizes: 0 doubloons, 1 a chest, 2 the jackpot, 3 the
// skull) and the colour it is painted.
var (
	pirWheelSlice = [8]int{0, 1, 0, 3, 0, 1, 2, 3}
	pirWheelCols  = [4]color.RGBA{rgb(0xb02a24), rgb(0x2a4a8a), rgb(0xd8b048), rgb(0xe8e4dc)}
)

// pirWheelTop: the prize under the pointer (on top) in frame f.
func pirWheelTop(f int) int { return pirWheelSlice[(2+f)%8] }

// drawPirateWheel: the treasure wheel on its post: eight painted slices (red, black, a gold jackpot, a skull) and the
// pointer on top. v is the frame of the spin (the slices turned by v slices).
func drawPirateWheel(b *pixBuf, v int) {
	post, postD := rgb(0x5a3a26), rgb(0x34221a)
	b.ellipse(21, 56, 12, 2, color.RGBA{0, 0, 0, 80})
	b.rect(18, 30, 6, 26, post) // the post and its feet
	b.rect(18, 30, 2, 26, rgb(0x7a5438))
	b.rect(10, 52, 22, 4, postD)
	cx, cy, r := 21.0, 20.0, 17.0
	off := float64(v%pwheelFrames) * (2 * math.Pi / 8)
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Hypot(dx, dy)
			if d > r {
				continue
			}
			if d > r-2 {
				b.set(x, y, pirGoldTrim) // the gilt rim
				continue
			}
			a := math.Atan2(dy, dx) + math.Pi + off
			c := pirWheelCols[pirWheelSlice[int(a/(2*math.Pi/8))%8]]
			if d > r-4 && (x+y)%3 == 0 {
				c = shade(c, 1.2)
			}
			b.set(x, y, c)
		}
	}
	for a := 0.0; a < 2*math.Pi; a += math.Pi / 4 { // the studs round the rim
		b.set(int(math.Round(cx+math.Cos(a+off)*(r-1))), int(math.Round(cy+math.Sin(a+off)*(r-1))), rgb(0xf4e090))
	}
	b.ellipse(cx, cy, 3, 3, pirGoldTrim) // the hub
	b.set(int(cx), int(cy), rgb(0x34221a))
	b.rect(19, 0, 5, 2, rgb(0xd8d8e0)) // the pointer
	b.rect(20, 2, 3, 2, rgb(0xd8d8e0))
	b.set(21, 4, rgb(0xd8d8e0))
}
