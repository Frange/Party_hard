package main

import "image/color"

// ---------------------------------------------------------------------------
// The painted facade of the BANCO (bank.go): 760 x 76, made once per language of the sign. Light marble with a gold
// cornice, the fluted pilasters, the tall arched windows of the first floor, the big clock and, under it, the sign
// BANCO (ES) / BANK (EN). Plain shapes in the palette of the game, no anti-aliasing.
// ---------------------------------------------------------------------------

var (
	bkMarble  = rgb(0xe6dfcc)
	bkMarbleD = rgb(0xb9b19c)
	bkMarbleL = rgb(0xf6f1e2)
	bkStone   = rgb(0x9a937f)
	bkGold    = rgb(0xe0b030)
	bkGoldD   = rgb(0x9a6e10)
	bkGoldL   = rgb(0xfff0a0)
	bkGreen   = rgb(0x1e4a34)
	bkGreenD  = rgb(0x12301f)
	bkWood    = rgb(0x7a4a24)
	bkWoodD   = rgb(0x4e2e14)
	bkWoodL   = rgb(0xa8703a)
	bkSteel   = rgb(0x8a929e)
	bkSteelD  = rgb(0x4e5560)
	bkSteelL  = rgb(0xc4ccd6)
	bkInk     = rgb(0x1a1c24)
	bkGlass   = rgb(0x8ac4d4)
	bkGlassL  = rgb(0xd6f0f4)
)

const bkBackW = int(bankX1 - bankX0)

// The 5x5 letters of the station's painted signs (comGlyphs) had no B, N or K: the sign read "A CO" / "A" instead of
// BANCO / BANK (2026-11-17). The bank adds the ones it needs (only if missing: never redraws a letter of the station).
func init() {
	for r, g := range map[rune][5]string{
		'B': {"####.", "#...#", "####.", "#...#", "####."},
		'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#"},
		'K': {"#...#", "#..#.", "###..", "#..#.", "#...#"},
	} {
		if _, ok := comGlyphs[r]; !ok {
			comGlyphs[r] = g
		}
	}
}

// bankClock: the centre of the big clock of the facade (world px) and the radius of its dial.
var bankClock = struct {
	c Vec
	r float64
}{Vec{bankX0 + float64(bkBackW/2), 24}, 14}

func bankBackdrop(lang string) *pixBuf {
	b := newPix(bkBackW, int(bankBackH))
	b.rect(0, 0, bkBackW, int(bankBackH), bkMarble)
	// the blocks of the wall
	for y := 12; y < int(bankBackH); y += 8 {
		b.rect(0, y, bkBackW, 1, bkMarbleD)
	}
	// the cornice: gold trim over a marble band
	b.rect(0, 0, bkBackW, 4, bkMarbleL)
	b.rect(0, 4, bkBackW, 2, bkGold)
	b.rect(0, 6, bkBackW, 1, bkGoldD)
	b.rect(0, 7, bkBackW, 3, bkMarbleD)
	// the pilasters and the arched windows (left and right of the centre)
	for x := 6; x < bkBackW-20; x += 76 {
		if x > 290 && x < 440 {
			continue
		}
		b.rect(x, 10, 8, 62, bkMarbleL)
		b.rect(x+7, 10, 1, 62, bkMarbleD)
		b.rect(x-1, 10, 10, 3, bkGold)
		for fy := 16; fy < 70; fy += 6 { // the flutes
			b.rect(x+3, fy, 1, 4, bkMarbleD)
		}
		bankWindow(b, x+18, 28, 28, 40)
	}
	// the centre: the dark green block with the clock and the sign
	cx := bkBackW / 2
	b.rect(cx-110, 10, 220, 62, bkMarbleL)
	b.rect(cx-110, 10, 3, 62, bkMarbleD)
	b.rect(cx+107, 10, 3, 62, bkMarbleD)
	b.ellipse(float64(cx), 24, 18, 18, bkGoldD) // the big clock
	b.ellipse(float64(cx), 24, 17, 17, bkGold)
	b.ellipse(float64(cx), 24, 14, 14, bkMarbleL)
	for i := 0; i < 12; i++ {
		a := float64(i) * 0.5236
		x, y := cx+int(12.5*sin(a)), 24-int(12.5*cos(a))
		b.rect(x, y, 1, 1, bkInk)
		if i%3 == 0 {
			b.rect(x-1, y, 3, 1, bkInk)
			b.rect(x, y-1, 1, 3, bkInk)
		}
	}
	// the hands are not painted here: they tell the real time of the computer, drawn every frame (bankClockHands)
	// the sign plate
	word := "BANCO"
	if lang == "en" {
		word = "BANK"
	}
	k := 3
	tw := comTextW(word, k)
	pw := tw + 40
	px := cx - pw/2
	b.rect(px, 46, pw, 24, bkGoldD)
	b.rect(px+1, 47, pw-2, 22, bkGold)
	b.rect(px+3, 49, pw-6, 18, bkGreen)
	b.rect(px+3, 49, pw-6, 1, bkGreenD)
	comText(b, word, px+20, 52, k, bkGoldL)
	for _, sx := range []int{px + 9, px + pw - 10} { // a coin on each side
		b.ellipse(float64(sx), 58, 4, 4, bkGold)
		b.ellipse(float64(sx), 58, 2.5, 2.5, bkGoldD)
	}
	// the top of the ground floor: a dark band
	b.rect(0, int(bankBackH)-4, bkBackW, 4, bkStone)
	b.rect(0, int(bankBackH)-4, bkBackW, 1, bkMarbleD)
	return b
}

// bankWindow: a tall window with a rounded top, white frame and a reflection.
func bankWindow(b *pixBuf, x, y, w, h int) {
	r := float64(w) / 2
	cx := float64(x) + r - 0.5
	b.ellipse(cx, float64(y)+r, r+1, r+1, bkMarbleL)
	b.rect(x-1, y+int(r), w+2, h-int(r)+1, bkMarbleL)
	b.ellipse(cx, float64(y)+r, r, r, bkGreenD)
	b.rect(x, y+int(r), w, h-int(r), bkGreenD)
	b.ellipse(cx, float64(y)+r+1, r-2, r-2, bkGlass)
	b.rect(x+2, y+int(r)+1, w-4, h-int(r)-3, bkGlass)
	b.rect(x+w/2, y+2, 1, h-3, bkGreenD)
	b.rect(x+2, y+h/2+2, w-4, 1, bkGreenD)
	for i := 0; i < 4; i++ {
		b.set(x+4+i, y+int(r)+2+i, bkGlassL)
	}
	b.rect(x-2, y+h+1, w+4, 2, bkMarbleD)
}

func bankShadow(b *pixBuf, cx, cy, rx float64) { b.ellipse(cx, cy, rx, 3, color.RGBA{0, 0, 0, 70}) }
