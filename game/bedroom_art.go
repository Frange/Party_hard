package game

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Procedural pixel art of the bedroom (v1.9.1): the pictures on the wall, the console, the plant, the rug, the cage,
// the budgie. Each piece is painted ONCE into a small RGBA canvas (1 canvas pixel = 1 art pixel) and cached as an image;
// the room draws it at a whole scale (nearest neighbour), so nothing is built per frame.
// ---------------------------------------------------------------------------

// cv is a tiny canvas of art pixels.
type cv struct {
	im   *image.RGBA
	w, h int
}

func newCv(w, h int) *cv { return &cv{image.NewRGBA(image.Rect(0, 0, w, h)), w, h} }

func (c *cv) px(x, y int, col uint32) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h {
		return
	}
	c.im.SetRGBA(x, y, rgb(col))
}

func (c *cv) rect(x, y, w, h int, col uint32) {
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			c.px(x+i, y+j, col)
		}
	}
}

func (c *cv) disc(cx, cy, rx, ry float64, col uint32) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			if dx*dx+dy*dy <= 1 {
				c.px(x, y, col)
			}
		}
	}
}

func (c *cv) line(x0, y0, x1, y1 float64, col uint32) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))*2) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		c.px(int(math.Floor(x0+(x1-x0)*t)), int(math.Floor(y0+(y1-y0)*t)), col)
	}
}

// art paints rows of characters with a palette ('.' and ' ' are transparent) at (x, y).
func (c *cv) art(x, y int, pal map[byte]uint32, rows ...string) {
	for j, row := range rows {
		for i := 0; i < len(row); i++ {
			if v, ok := pal[row[i]]; ok {
				c.px(x+i, y+j, v)
			}
		}
	}
}

func (c *cv) image() *ebiten.Image { return ebiten.NewImageFromImage(c.im) }

var bedArtCache = map[string]*ebiten.Image{}

// bedArtImg: the cached image of a piece (built once by make).
func bedArtImg(key string, make func() *cv) *ebiten.Image {
	if im, ok := bedArtCache[key]; ok {
		return im
	}
	im := make().image()
	bedArtCache[key] = im
	return im
}

// drawArt draws a cached piece with its top left corner at (x, y) at the whole scale k.
func drawArt(dst *ebiten.Image, im *ebiten.Image, x, y, k float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round(x), math.Round(y))
	dst.DrawImage(im, op)
}

// ---- the pictures ----------------------------------------------------------------------------------------------

const (
	picBread   = iota // a portrait made of slices of bread
	picScream         // a figure screaming on a bridge
	picWave           // the big wave
	picStarry         // a swirling starry night
	picStatue         // a marble statue
	picFlowers        // sunflowers in a vase
	picCount
)

var picNames = [picCount]string{"retrato de pan", "el grito", "la gran ola", "noche de estrellas", "estatua", "flores"}

// paintPicture paints picture kind on a w x h canvas, with a frame of 2 art pixels.
func paintPicture(kind, w, h int) *cv {
	c := newCv(w, h)
	frame, frameHi := uint32(0x5a3a22), uint32(0x8a5a32)
	if kind == picStatue || kind == picWave {
		frame, frameHi = 0x2a2a30, 0x4a4a54
	}
	c.rect(0, 0, w, h, frame)
	c.rect(1, 1, w-2, 1, frameHi)
	iw, ih := w-4, h-4
	in := func(x, y int, col uint32) { c.px(2+x, 2+y, col) }
	ir := func(x, y, rw, rh int, col uint32) { c.rect(2+x, 2+y, rw, rh, col) }
	switch kind {
	case picBread: // a lady with folded hands, all of toast, in front of a winding landscape
		ir(0, 0, iw, ih, 0x8aa8a0)
		ir(0, ih*45/100, iw, ih*55/100, 0x6a8a58)
		for i := 0; i < iw; i++ { // the hills
			in(i, ih*42/100+int(3*math.Sin(float64(i)*0.5)), 0x4a6a50)
		}
		ir(0, 0, iw, ih*30/100, 0xb8d0c8)
		cx := float64(iw) / 2
		c.disc(2+cx, 2+float64(ih)*0.40, float64(iw)*0.16, float64(ih)*0.12, 0xd8a860)                                  // the head, a slice
		c.disc(2+cx, 2+float64(ih)*0.34, float64(iw)*0.19, float64(ih)*0.10, 0x3a2414)                                  // the hair
		ir(int(cx)-int(float64(iw)*0.22), int(float64(ih)*0.50), int(float64(iw)*0.44), int(float64(ih)*0.5), 0x5a3a20) // the dress
		ir(int(cx)-int(float64(iw)*0.12), int(float64(ih)*0.70), int(float64(iw)*0.24), 3, 0xd8a860)                    // the hands: bread
		in(int(cx)-2, int(float64(ih)*0.39), 0x2a1a10)
		in(int(cx)+1, int(float64(ih)*0.39), 0x2a1a10)
		for y := 2; y < h-2; y += 4 { // the slices: crust lines over the whole thing
			for x := 2; x < w-2; x++ {
				if (x+y)%4 == 0 {
					c.px(x, y, 0xb88a48)
				}
			}
		}
	case picScream:
		for y := 0; y < ih; y++ { // wavy orange and red sky
			col := uint32(0xe86a20)
			if (y+int(2*math.Sin(float64(y))))%6 < 2 {
				col = 0xc83018
			} else if y%6 > 3 {
				col = 0xf0a838
			}
			ir(0, y, iw, 1, col)
		}
		ir(0, ih*70/100, iw, ih*30/100, 0x1a2a50)
		c.line(2, float64(2+ih*60/100), float64(w-2), float64(2+ih*85/100), 0x2a1a14) // the bridge
		c.line(2, float64(2+ih*66/100), float64(w-2), float64(2+ih*92/100), 0x2a1a14)
		fx := iw * 55 / 100
		c.disc(float64(2+fx), float64(2+ih*38/100), 4, 5.5, 0xe8d8a0) // the long face
		c.disc(float64(2+fx), float64(2+ih*40/100), 1.4, 2.2, 0x1a1210)
		in(fx-2, ih*34/100, 0x1a1210)
		in(fx+1, ih*34/100, 0x1a1210)
		ir(fx-3, ih*48/100, 6, ih*34/100, 0x14141c) // the robe
		in(fx-5, ih*40/100, 0xe8d8a0)               // the hands at the cheeks
		in(fx+4, ih*40/100, 0xe8d8a0)
	case picWave:
		ir(0, 0, iw, ih, 0xe8d8b0)
		ir(0, ih*72/100, iw, ih*28/100, 0x1a3a70)
		for i := 0; i < iw; i++ { // the great curling wave
			top := float64(ih)*0.55 - float64(ih)*0.42*math.Exp(-math.Pow((float64(i)-float64(iw)*0.30)/(float64(iw)*0.22), 2))
			for y := int(top); y < ih*75/100; y++ {
				col := uint32(0x2a58a0)
				if y-int(top) < 2 {
					col = 0xf4f4f0
				} else if y-int(top) > 5 && (i+y)%5 == 0 {
					col = 0x1a3a70
				}
				in(i, y, col)
			}
		}
		for k := 0; k < 4; k++ { // the claws of foam
			in(iw*22/100+k*3, ih*20/100+k*2, 0xf4f4f0)
			in(iw*22/100+k*3+1, ih*20/100+k*2, 0xf4f4f0)
		}
		for i := 0; i < 5; i++ { // the small mountain far away
			ir(iw*72/100+i, ih*55/100+i, 1, ih*70/100-ih*55/100-i, 0xe8e8e8)
			ir(iw*72/100-i, ih*55/100+i, 1, ih*70/100-ih*55/100-i, 0xe8e8e8)
		}
	case picStarry:
		ir(0, 0, iw, ih, 0x14285a)
		for y := 0; y < ih*75/100; y++ { // the swirls
			for x := 0; x < iw; x++ {
				v := math.Sin(float64(x)*0.55+math.Sin(float64(y)*0.45)*2) + math.Cos(float64(y)*0.6)
				if v > 0.9 {
					in(x, y, 0x2a58b0)
				} else if v < -1.2 {
					in(x, y, 0x0a1438)
				}
			}
		}
		for _, s := range [][3]int{{iw * 25 / 100, ih * 20 / 100, 3}, {iw * 60 / 100, ih * 15 / 100, 4}, {iw * 80 / 100, ih * 35 / 100, 3}, {iw * 45 / 100, ih * 42 / 100, 3}} {
			c.disc(float64(2+s[0]), float64(2+s[1]), float64(s[2])*0.7, float64(s[2])*0.7, 0xf8e060)
			in(s[0]-s[2], s[1], 0xe8c030)
			in(s[0]+s[2], s[1], 0xe8c030)
		}
		ir(0, ih*72/100, iw, ih*28/100, 0x0a1230)
		ir(iw*12/100, ih*35/100, 4, ih*65/100, 0x0e2a18) // the cypress
		ir(iw*10/100, ih*50/100, 8, ih*50/100, 0x0e2a18)
		for i := 0; i < iw; i += 4 {
			in(i, ih*80/100, 0xe8c860)
		}
	case picStatue:
		ir(0, 0, iw, ih, 0xa8c8c0)
		ir(0, ih*88/100, iw, ih*12/100, 0x707a78)
		cx := iw / 2
		c.disc(float64(2+cx), float64(2+ih*18/100), 3.6, 4.2, 0xe8e8e0) // head with curls
		for k := -3; k <= 3; k += 2 {
			in(cx+k, ih*10/100, 0xc8c8c0)
		}
		ir(cx-5, ih*26/100, 10, ih*28/100, 0xe8e8e0) // torso
		ir(cx-4, ih*54/100, 3, ih*34/100, 0xe8e8e0)  // legs
		ir(cx+1, ih*54/100, 4, ih*34/100, 0xd8d8d0)
		ir(cx-9, ih*30/100, 4, ih*20/100, 0xe8e8e0) // arms
		ir(cx+5, ih*28/100, 3, ih*22/100, 0xd8d8d0)
		ir(cx-5, ih*26/100, 1, ih*28/100, 0xc0c0b8)
	case picFlowers:
		ir(0, 0, iw, ih, 0x3a6a8a)
		ir(0, ih*80/100, iw, ih*20/100, 0x2a4a5a)
		cx := iw / 2
		ir(cx-5, ih*62/100, 10, ih*26/100, 0x2a5aa8) // the vase
		ir(cx-4, ih*62/100, 2, ih*26/100, 0x4a7ad0)
		for i, d := range [][2]int{{-6, 28}, {0, 18}, {6, 30}, {-3, 40}, {4, 44}} {
			fx, fy := cx+d[0], ih*d[1]/100
			c.line(float64(2+cx), float64(2+ih*62/100), float64(2+fx), float64(2+fy), 0x2a6a2a)
			c.disc(float64(2+fx), float64(2+fy), 3.4, 3.4, 0xf0c020)
			c.disc(float64(2+fx), float64(2+fy), 1.4, 1.4, 0x6a3a14)
			_ = i
		}
	}
	return c
}

func picImg(kind, w, h int) *ebiten.Image {
	return bedArtImg("pic"+string(rune('a'+kind))+string(rune(w))+string(rune(h)), func() *cv { return paintPicture(kind, w, h) })
}

// ---- the console, the pad, the cartridge (no brand, no letters) -----------------------------------------------------

func consoleImg() *ebiten.Image {
	return bedArtImg("console", func() *cv {
		c := newCv(20, 9)
		pal := map[byte]uint32{'K': 0x14141a, 'k': 0x2a2a34, 'g': 0x42424e, 'r': 0xd83a20, 'B': 0x2a5ac8, 'Y': 0xf0c830, 'w': 0x6a6a78}
		c.art(0, 0, pal,
			"....KKKK............",
			"....KBYK............",
			"...KkBBkK...........",
			".KKkkkkkkKKKK.......",
			"KkkggggggggkkKKK....",
			"KkkKrKkkkkrKkkkK....",
			"KkkkkkkkkkkkkkwK....",
			".KKKKKKKKKKKKKK.....",
			"....................")
		return c
	})
}

func padImg() *ebiten.Image {
	return bedArtImg("pad", func() *cv {
		c := newCv(11, 6)
		pal := map[byte]uint32{'K': 0x14141a, 'k': 0x2e2e3a, 'r': 0xd83a20, 'w': 0x6a6a78}
		c.art(0, 0, pal,
			".KKKKKKKKK.",
			"KkwkkkkkkwK",
			"KkkkkrkkkkK",
			"KkwkkkkkkwK",
			".KKkkkkkKK.",
			"..KKKKKKK..")
		return c
	})
}

// ---- the plant: a monstera in a clay pot (frames: the big leaf sways) ---------------------------------------------------

func plantImg(frame int) *ebiten.Image {
	return bedArtImg("plant"+string(rune('0'+frame)), func() *cv {
		c := newCv(32, 46)
		dk, md, lt, hi, outl := uint32(0x1c4a14), uint32(0x2f7a1e), uint32(0x6aaa2c), uint32(0xa8d040), uint32(0x10240c)
		// the pot
		c.disc(16, 40, 8.5, 5.5, 0x8a4a22)
		c.rect(7, 35, 18, 3, 0xb86a30)
		c.rect(8, 38, 16, 7, 0x8a4a22)
		c.rect(10, 41, 12, 4, 0xa85a2a)
		c.rect(7, 35, 18, 1, 0xd8883c)
		c.rect(9, 44, 14, 2, 0x5a3010)
		// the stem
		c.rect(15, 14, 2, 22, dk)
		leaf := func(cx, cy float64, rx, ry float64, tilt float64) {
			for y := int(cy - ry - 2); y <= int(cy+ry+2); y++ {
				for x := int(cx - rx - 2); x <= int(cx+rx+2); x++ {
					dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
					dx += tilt * dy * 0.4
					r2 := dx*dx + dy*dy
					if r2 > 1 {
						continue
					}
					col := md
					switch {
					case r2 > 0.7:
						col = lt
					case dx < -0.2 && dy < 0:
						col = hi
					case r2 < 0.18:
						col = dk
					}
					// the splits of the monstera leaf
					ang := math.Atan2(dy, dx)
					if r2 > 0.3 && math.Mod(math.Abs(ang)*3.2+0.5, 1.7) < 0.35 {
						continue
					}
					c.px(x, y, col)
				}
			}
			c.line(cx, cy, 15.5, 30, dk)
		}
		sw := float64(frame-1) * 1.0 // -1, 0, +1
		leaf(16+sw*0.5, 8, 7.5, 6.5, 0)
		leaf(7+sw, 16, 6.8, 6.4, -1)
		leaf(25+sw, 17, 6.8, 6.8, 1)
		leaf(9, 31, 5.4, 5, -1)
		leaf(24, 32, 5.4, 5, 1)
		_ = outl
		return c
	})
}

// ---- the rug: a square green monster face, no brand (a plain blocky creature) ------------------------------------------------

func rugImg() *ebiten.Image {
	return bedArtImg("rug", func() *cv {
		c := newCv(40, 14)
		for y := 0; y < 14; y++ {
			for x := 0; x < 40; x++ {
				col := uint32(0x4a9a3c)
				switch (x + y*2) % 3 {
				case 0:
					col = 0x5eb04a
				case 1:
					col = 0x3e8632
				}
				c.px(x, y, col)
			}
		}
		for x := 0; x < 40; x++ { // the border
			c.px(x, 0, 0x2a5a24)
			c.px(x, 13, 0x2a5a24)
		}
		for y := 0; y < 14; y++ {
			c.px(0, y, 0x2a5a24)
			c.px(39, y, 0x2a5a24)
		}
		// the square face: two black eyes and a wide mouth
		c.rect(10, 3, 6, 4, 0x101410)
		c.rect(24, 3, 6, 4, 0x101410)
		c.rect(16, 6, 8, 5, 0x101410)
		c.rect(13, 8, 3, 3, 0x101410)
		c.rect(24, 8, 3, 3, 0x101410)
		return c
	})
}

// ---- the budgie (the image 220: blue and white, a white face with a dark eye, a barred wing) ----------------------------------------

// the palette of the budgie
var budPal = map[byte]uint32{'B': 0x3a62d0, 'b': 0x24409a, 'L': 0x7cb0f0, 'W': 0xf6f6fa, 'K': 0x14141c, 'G': 0x3a3a62, 'g': 0x8c9cc8, 'Y': 0xe8b040, 'T': 0x1a2870, 'p': 0x8a5a30}

// perched, looking right (6 x 12)
var budPerch = []string{
	"..WWW.",
	".WWKWY",
	".WWWWY",
	".BLLB.",
	"BGgLLB",
	"BGGgLB",
	"bGgGLB",
	"bGGgLL",
	".TGGL.",
	".TGG..",
	"..TT..",
	"..TT..",
}

// flying, looking right (11 x 8), four wing frames
var budFly = [4][]string{
	{ // wings up
		"..G.g......",
		"..GGgg.....",
		"..GGGgWWW..",
		"TTBGGBWKWY.",
		"..BBBBLWWY.",
		"...bBLLLB..",
		"....bLLB...",
		".....bb....",
	},
	{ // wings half up
		"...........",
		"...Gg......",
		"..GGGgWWW..",
		"TTBGGBWKWY.",
		"TTBBBBLWWY.",
		"..GBLLLLB..",
		"...bLLB....",
		".....bb....",
	},
	{ // wings level
		"...........",
		"...........",
		"..GGGgWWW..",
		"TTBGGBWKWY.",
		"TTBBBBLWWY.",
		"..GGGLLLB..",
		"..GGgLLB...",
		".....bb....",
	},
	{ // wings down
		"...........",
		"...........",
		"...BBBWWW..",
		"TTBBBBWKWY.",
		"..BBBBLWWY.",
		"..GGGLLLB..",
		"..GGgGLB...",
		"..Gg.GL....",
	},
}

func budgieFlyImg(f int) *ebiten.Image {
	return bedArtImg("budfly"+string(rune('0'+f)), func() *cv {
		c := newCv(11, 8)
		c.art(0, 0, budPal, budFly[f]...)
		return c
	})
}

func budgiePerchImg(eyeShut bool) *ebiten.Image {
	key := "budperch"
	if eyeShut {
		key += "z"
	}
	return bedArtImg(key, func() *cv {
		c := newCv(6, 12)
		c.art(0, 0, budPal, budPerch...)
		if eyeShut {
			c.px(3, 1, 0xf6f6fa)
			c.px(3, 1, 0x8a9ac8) // closed eye: a pale line instead of the dark dot
		}
		return c
	})
}

// the cage: bars on a small base with a perch (drawn, no image)
func (g *Game) drawCage(dst *ebiten.Image, x, y float64, lit float64) {
	// x, y: top left of a 36 x 44 cage
	bar := rgb(0xb8a468)
	dark := rgb(0x6a5a30)
	fillRect(dst, x+16, y-8, 4, 8, dark) // the ring on top
	fillRect(dst, x+14, y-10, 8, 2, bar)
	fillRect(dst, x+2, y, 32, 3, bar) // the roof
	for i := 0; i < 9; i++ {          // the bars
		fillRect(dst, x+3+float64(i)*4, y+3, 1, 34, bar)
	}
	fillRect(dst, x, y+37, 36, 6, dark) // the base
	fillRect(dst, x, y+37, 36, 1, rgb(0x8a7640))
	fillRect(dst, x+6, y+27, 24, 2, rgb(0x8a5a30)) // the perch
	_ = lit
}

var _ = strings.Repeat
var _ color.RGBA
