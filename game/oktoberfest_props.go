package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The props of the OKTOBERFEZT beer tent (oktoberfest.go), drawn by code with a small palette and no anti-aliasing:
//   okt_table    a long wooden table with a bench on each side and steins (variant 1: heaped with pretzels); a place to drink
//   okt_beerbar  the beer counter with its brass taps, steins and the blue and white banner (a place to drink)
//   okt_stand    a sausage (variant 0) or pretzel (variant 1) stall with a striped awning (a place to drink)
//   okt_garland  a string of blue and white lozenge pennants (the diamond pattern, no coats of arms)
//   okt_heart    a hanging gingerbread heart with white icing (Lebkuchenherz)
//   okt_arch     the wooden entrance arch of the tent (walkable underneath: only its two posts are solid)
//   okt_tuba     a brass tuba on its stand (the Blaskapelle)
//   okt_bass     the bass drum of the band with a lozenge ring
// ---------------------------------------------------------------------------

const (
	oktBlue   = 0x2a6ac8
	oktWhite  = 0xf4f4f8
	oktWood   = 0x8a5a30
	oktWoodL  = 0xb27a48
	oktWoodD  = 0x5a3818
	oktBeer   = 0xf0b030
	oktFoam   = 0xfff4d0
	oktBrass  = 0xe0b030
	oktBrassD = 0xa87818
)

func init() {
	pk := propKinds
	// the long tables are places to drink too (v1.5.x): two spots in front of the front bench (the medal objective
	// counts the drinkers, and now and then one climbs on the table to dance: oktoberfest.go)
	pk["okt_table"] = &PropKind{W: 100, H: 46, FW: 96, FH: 22, Vars: 2, UseKind: "drink", Use: []Vec{{-28, 10}, {28, 10}}, Draw: drawOktTable}
	pk["okt_beerbar"] = &PropKind{W: 112, H: 50, FW: 108, FH: 16, Vars: 2, UseKind: "drink", Use: []Vec{{-36, 16}, {0, 16}, {36, 16}}, Draw: drawOktBar}
	pk["okt_stand"] = &PropKind{W: 56, H: 52, FW: 52, FH: 14, Vars: 2, UseKind: "drink", Use: []Vec{{0, 14}}, Draw: drawOktStand}
	pk["okt_garland"] = &PropKind{W: 128, H: 18, FW: 4, FH: 4, NoSolid: true, SortOff: -4, Draw: drawOktGarland}
	pk["okt_heart"] = &PropKind{W: 24, H: 28, FW: 4, FH: 4, NoSolid: true, SortOff: -4, Vars: 2, Draw: drawOktHeart}
	pk["okt_arch"] = &PropKind{W: 190, H: 78, FW: 4, FH: 4, NoSolid: true, SortOff: -2,
		Solids: []Rect{{-95, -8, 10, 8}, {85, -8, 10, 8}}, Draw: drawOktArch}
	pk["okt_tuba"] = &PropKind{W: 30, H: 44, FW: 14, FH: 8, Draw: drawOktTuba}
	pk["okt_bass"] = &PropKind{W: 34, H: 36, FW: 26, FH: 8, Draw: drawOktBass}
	for _, n := range []string{"okt_garland", "okt_heart", "okt_arch"} {
		overlayKinds[n] = true
	}
}

// oktLozenge: the blue and white diagonal check of the Bavarian flag (x, y inside the pennant).
func oktLozenge(x, y int) uint32 {
	if ((x+y+100)/4+(x-y+100)/4)%2 == 0 {
		return oktBlue
	}
	return oktWhite
}

func oktShadow(b *pixBuf, cx, cy, rx int) {
	b.ellipse(float64(cx), float64(cy), float64(rx), 3, color.RGBA{0, 0, 0, 60})
}

// oktStein: a big beer mug with a handle, w 7 h 8.
func oktStein(b *pixBuf, x, y int) {
	b.rect(x, y+2, 5, 6, c(oktBeer))
	b.rect(x, y+2, 1, 6, c(0xffd860))
	b.rect(x, y, 5, 2, c(oktFoam))
	b.rect(x+5, y+3, 2, 1, c(0xc8d0d8)) // the handle
	b.rect(x+6, y+4, 1, 2, c(0xc8d0d8))
	b.rect(x+5, y+6, 1, 1, c(0xc8d0d8))
	b.rect(x, y+7, 5, 1, c(0x8a6a20))
}

func oktPretzel(b *pixBuf, x, y int) {
	b.ellipse(float64(x)+4, float64(y)+3, 4.2, 3.2, c(0xc07830))
	b.ellipse(float64(x)+4, float64(y)+3, 1.6, 1.2, c(0x7a4a20))
	b.set(x+2, y+1, c(0xf8f8f0))
	b.set(x+6, y+4, c(0xf8f8f0))
	b.set(x+4, y, c(0xf8f8f0))
}

func drawOktTable(b *pixBuf, v int) {
	oktShadow(b, 50, 42, 47)
	b.rect(3, 38, 94, 4, c(oktWood)) // the front bench
	b.rect(3, 38, 94, 1, c(oktWoodL))
	for _, x := range []int{6, 90} {
		b.rect(x, 42, 3, 4, c(oktWoodD))
	}
	b.rect(3, 4, 94, 4, c(oktWood)) // the bench behind
	b.rect(3, 4, 94, 1, c(oktWoodL))
	b.rect(6, 8, 3, 4, c(oktWoodD))
	b.rect(90, 8, 3, 4, c(oktWoodD))
	b.cube(0, 12, 100, 22, 8, c(0xc89658), c(0x7a4e28)) // the table top and its front
	for x := 10; x < 100; x += 22 {
		b.rect(x, 12, 1, 14, c(0xa87a40)) // the planks
	}
	b.rect(8, 34, 4, 4, c(oktWoodD)) // legs
	b.rect(88, 34, 4, 4, c(oktWoodD))
	if v%2 == 0 {
		for i, x := range []int{12, 34, 58, 80} {
			oktStein(b, x, 14+(i%2)*3)
		}
		oktPretzel(b, 46, 20)
	} else {
		for i, x := range []int{8, 22, 36, 50, 64, 78} {
			oktPretzel(b, x, 14+(i%2)*5)
		}
		oktStein(b, 90, 16)
		oktStein(b, 2, 19)
	}
}

func drawOktBar(b *pixBuf, v int) {
	oktShadow(b, 56, 46, 52)
	b.rect(2, 0, 108, 22, c(oktWoodD)) // the back wall
	b.rect(2, 0, 108, 6, c(oktWhite))  // the blue and white banner
	for x := 2; x < 110; x++ {
		for y := 0; y < 6; y++ {
			b.set(x, y, c(oktLozenge(x, y)))
		}
	}
	b.rect(2, 6, 108, 1, c(0x2a1808))
	b.rect(6, 16, 100, 2, c(oktBrassD)) // the beam of the taps
	for i, x := range []int{26, 56, 86} {
		b.rect(x, 8, 7, 8, c(oktWoodL)) // a small keg behind
		b.rect(x, 11, 7, 1, c(oktWoodD))
		b.rect(x+2, 18, 3, 4, c(oktBrass)) // the brass tap
		b.rect(x+3, 22, 1, 2, c(oktBrassD))
		b.rect(x+5, 16+i%2, 2, 2, c([]uint32{0xc83038, oktBlue, 0x2a8a48}[i]))
	}
	b.rect(0, 26, 112, 20, c(0x7a4e28)) // the counter
	b.rect(0, 26, 112, 3, c(oktWoodL))
	b.rect(0, 29, 112, 1, c(oktWoodD))
	for x := 6; x < 106; x += 20 {
		b.rect(x, 33, 14, 11, c(0x6a4020))
		b.rect(x+1, 34, 12, 9, c(0x8a5a30))
	}
	for i, x := range []int{10, 30, 52, 74, 94} {
		oktStein(b, x, 18-1+(i%2))
	}
}

func drawOktStand(b *pixBuf, v int) {
	oktShadow(b, 28, 49, 25)
	b.rect(4, 22, 48, 26, c(oktWood)) // the stall body
	b.rect(4, 22, 48, 2, c(oktWoodL))
	b.rect(6, 34, 44, 12, c(0x6a4020))
	b.rect(2, 12, 2, 36, c(oktWoodD)) // posts
	b.rect(52, 12, 2, 36, c(oktWoodD))
	for x := 0; x < 56; x++ { // the striped awning with its scalloped edge
		col := uint32(oktWhite)
		if (x/4)%2 == 0 {
			col = oktBlue
			if v%2 == 0 {
				col = 0xc83038
			}
		}
		b.rect(x, 2, 1, 10, c(col))
		if (x/4)%2 == 0 {
			b.rect(x, 12, 1, 2, c(col))
		}
	}
	b.rect(0, 2, 56, 1, c(0x2a1808))
	if v%2 == 0 {
		for i := 0; i < 5; i++ { // sausages on the grill
			b.rect(10+i*8, 26+i%2, 6, 3, c(0xb8502c))
			b.rect(10+i*8, 26+i%2, 6, 1, c(0xd88858))
		}
	} else {
		for i := 0; i < 4; i++ {
			oktPretzel(b, 10+i*10, 24)
		}
	}
}

func drawOktGarland(b *pixBuf, v int) {
	sag := func(x int) int { return 2 + int(4*math.Sin(math.Pi*float64(x)/127)) }
	for x := 0; x < 128; x++ {
		b.set(x, sag(x), c(0x4a3418))
	}
	for fx := 4; fx < 124; fx += 14 { // a pennant every 14 px
		top := sag(fx + 5)
		for y := 0; y < 11; y++ {
			half := 6 - y/2
			for x := -half; x <= half; x++ {
				if 5+x < 0 {
					continue
				}
				b.set(fx+5+x, top+1+y, c(oktLozenge(x+6, y)))
			}
		}
	}
}

func drawOktHeart(b *pixBuf, v int) {
	b.rect(11, 0, 1, 5, c(oktWhite)) // the ribbon
	b.rect(9, 0, 5, 1, c(oktBlue))
	cx, cy := 11.5, 15.0
	for y := 4; y < 28; y++ {
		for x := 0; x < 24; x++ {
			nx, ny := (float64(x)-cx)/10.5, (cy-float64(y))/10
			q := nx*nx + ny*ny - 1
			if q*q*q-nx*nx*ny*ny*ny <= 0 {
				b.set(x, y, c(0x8a4a20))
			}
		}
	}
	for y := 4; y < 28; y++ { // the white icing along the border
		for x := 0; x < 24; x++ {
			if b.get(x, y).A == 0 {
				continue
			}
			if b.get(x-1, y).A == 0 || b.get(x+1, y).A == 0 || b.get(x, y-1).A == 0 || b.get(x, y+1).A == 0 {
				continue
			}
			if b.get(x-2, y).A == 0 || b.get(x+2, y).A == 0 || b.get(x, y-2).A == 0 || b.get(x, y+2).A == 0 {
				b.set(x, y, c(oktWhite))
			}
		}
	}
	b.set(11, 14, c(oktWhite)) // a little icing flower in the middle
	b.set(9, 14, c(0xe05a6a))
	b.set(13, 14, c(0xe05a6a))
	b.set(11, 12, c(0xe05a6a))
	b.set(11, 16, c(0xe05a6a))
}

func drawOktArch(b *pixBuf, v int) {
	for _, x := range []int{0, 180} {
		b.rect(x, 14, 10, 62, c(oktWood))
		b.rect(x, 14, 2, 62, c(oktWoodL))
		b.rect(x+8, 14, 2, 62, c(oktWoodD))
		b.rect(x-1, 72, 12, 6, c(oktWoodD))
	}
	b.rect(0, 14, 190, 14, c(oktWood)) // the beam
	b.rect(0, 14, 190, 2, c(oktWoodL))
	b.rect(0, 26, 190, 2, c(oktWoodD))
	for x := 10; x < 180; x++ { // the lozenge banner under the beam
		for y := 28; y < 36; y++ {
			b.set(x, y, c(oktLozenge(x, y)))
		}
	}
	b.rect(10, 36, 170, 1, c(0x1a3a78))
	for i := 0; i < 11; i++ { // the roof: a gable of planks
		w := 190 - i*14
		if w <= 10 {
			break
		}
		b.rect((190-w)/2, 12-i, w, 1, c([]uint32{0xa83a2a, 0x8a2e20}[i%2]))
	}
	for _, x := range []int{40, 85, 130} { // gingerbread hearts from the beam
		b.rect(x+4, 37, 1, 4, c(oktWhite))
		for y := 0; y < 7; y++ {
			for xx := 0; xx < 9; xx++ {
				dx, dy := float64(xx)-4, float64(y)-2.5
				if math.Abs(dx)+math.Abs(dy)*1.1 < 4.4+boolF(y < 3)*0.8 {
					b.set(x+xx, 41+y, c(0x8a4a20))
				}
			}
		}
		b.set(x+4, 44, c(oktWhite))
	}
}

func drawOktTuba(b *pixBuf, v int) {
	oktShadow(b, 15, 41, 11)
	b.rect(13, 36, 4, 6, c(0x4a4a56)) // the stand
	b.rect(8, 41, 14, 2, c(0x4a4a56))
	b.ellipse(15, 27, 10, 9, c(oktBrass)) // the big coil
	b.ellipse(15, 27, 5.5, 4.5, c(0x2a2030))
	b.ellipse(11, 22, 3, 3, c(0xffe480))
	for y := 2; y < 20; y++ { // the bell flaring upwards
		w := 4 + (20-y)*5/8
		b.rect(21-w/2, y, w, 1, c(oktBrass))
		b.set(21-w/2, y, c(0xffe480))
		b.set(21-w/2+w-1, y, c(oktBrassD))
	}
	b.ellipse(21, 3, 7, 1.6, c(0x3a2830)) // the mouth of the bell
	b.rect(4, 16, 3, 8, c(oktBrassD))     // the mouthpiece pipe
	b.rect(2, 15, 3, 2, c(0xc8c8d0))
}

func drawOktBass(b *pixBuf, v int) {
	oktShadow(b, 17, 33, 14)
	b.rect(5, 26, 2, 8, c(oktWoodD))
	b.rect(27, 26, 2, 8, c(oktWoodD))
	b.ellipse(17, 15, 15, 14, c(oktWoodD))
	b.ellipse(17, 15, 13, 12, c(oktWhite))
	for x := 5; x < 30; x++ {
		for y := 4; y < 27; y++ {
			dx, dy := float64(x)-17, float64(y)-15
			r := math.Hypot(dx, dy*1.05)
			if r > 7.5 && r < 12 {
				b.set(x, y, c(oktLozenge(x, y)))
			}
		}
	}
	b.rect(15, 13, 4, 4, c(oktBrass)) // the boss in the centre
}

// The 14x14 picture of the OKTOBERFEZT in the list of parties (draw.go drawLevelIcon, levelIconArt): a beer stein with
// its foam and handle over the blue and white lozenges. B blue, W white, F foam, Y beer, y beer shade, h handle (brass).
var oktoIconRows = [12]string{
	"BWBWBWBWBWBW",
	"WBFFFFFFWBWB",
	"BFFFFFFFFWBW",
	"WFYYYYYYFBWB",
	"BWYYyYYyhhhW",
	"WBYYyYYyBWhB",
	"BWYYyYYyWBhW",
	"WBYYyYYyBWhB",
	"BWYYyYYyhhhW",
	"WBYYyYYyBWBW",
	"BWYYYYYYWBWB",
	"WBWBWBWBWBWB",
}

var oktoIconCols = map[byte]uint32{
	'B': oktBlue, 'W': oktWhite, 'F': oktFoam, 'Y': oktBeer, 'y': 0xc88a18, 'h': oktBrassD,
}

func init() {
	levelIconArt[oktoIcon] = drawOktoberIcon
}

func drawOktoberIcon(dst *ebiten.Image, x, y float64, dim bool) {
	fillRect(dst, x, y, 14, 14, rgb(0x0a0a10))
	for r, row := range oktoIconRows {
		for i := 0; i < len(row); i++ {
			c := rgb(oktoIconCols[row[i]])
			if dim {
				c = shade(c, 0.4)
			}
			fillRect(dst, x+1+float64(i), y+1+float64(r), 1, 1, c)
		}
	}
}
