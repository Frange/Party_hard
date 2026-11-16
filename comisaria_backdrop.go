package main

// ---------------------------------------------------------------------------
// The painted upper storey of the COMISARÍA (comisaria.go): 660 x 100 (x comBackX0..comBackX1 of the map), made once
// per language of the sign. Seen from the yard, over the hall of the ground floor:
//   x   0-230  the left wing: red brick, white pilasters, the long window band of the first floor and the arched
//              windows of the ground floor
//   x 230-430  the central block: the flat roof with the two big air conditioning fans and the vents (light concrete),
//              the cornice with the navy trim and the big sign POLICÍA (ES) / POLICE (EN) with a badge on each side
//   x 430-660  the right wing, like the left one
// No picture is copied: plain shapes in the palette of the game, no anti-aliasing.
// ---------------------------------------------------------------------------

const (
	comBackW   = int(comBackX1 - comBackX0)
	comBlockX0 = 230
	comBlockX1 = 430
)

func comisariaBackdrop(lang string) *pixBuf {
	b := newPix(comBackW, int(comBackH))
	// brick everywhere, with the courses and the staggered joints
	b.rect(0, 0, comBackW, int(comBackH), comBrick)
	for y := 0; y < int(comBackH); y += 4 {
		b.rect(0, y, comBackW, 1, comMortar)
		off := 0
		if (y/4)%2 == 1 {
			off = 5
		}
		for x := off; x < comBackW; x += 10 {
			b.set(x, y+1, comMortar)
			b.set(x, y+2, comMortar)
		}
	}
	// the parapet of the roof and the navy trim under it
	b.rect(0, 0, comBackW, 8, comStone)
	b.rect(0, 6, comBackW, 2, comStoneD)
	b.rect(0, 8, comBackW, 2, comNavy)
	// the wings: pilasters, the window band of the first floor, the arched windows of the ground floor
	for _, wing := range [][2]int{{0, comBlockX0}, {comBlockX1, comBackW}} {
		for x := wing[0] + 4; x < wing[1]-6; x += 56 {
			b.rect(x, 10, 6, 88, comBrickL) // the pilaster
			b.rect(x+5, 10, 1, 88, comBrickD)
			b.rect(x-1, 10, 8, 3, comWhite) // its white cap
		}
		for x := wing[0] + 14; x+42 < wing[1]; x += 56 {
			comWindowBand(b, x, 18, 38, 22)
			comArchWindow(b, x+4, 54, 12, 30)
			comArchWindow(b, x+22, 54, 12, 30)
		}
	}
	// the cornice between the floors
	b.rect(0, 46, comBackW, 3, comStone)
	b.rect(0, 48, comBackW, 1, comStoneD)
	// the central block: concrete, the roof machines, the sign
	cx0, cx1 := comBlockX0, comBlockX1
	b.rect(cx0, 0, cx1-cx0, 60, rgb(0xc4c8d0))
	b.rect(cx0, 0, 4, 100, comStone)
	b.rect(cx1-4, 0, 4, 100, comStone)
	b.rect(cx0, 0, cx1-cx0, 3, comWhite)
	for _, x := range []int{cx0 + 14, cx0 + 50} { // the air conditioning: two fans in a dark casing
		b.rect(x, 8, 32, 28, rgb(0x3a3e48))
		b.rect(x, 8, 32, 2, rgb(0x5a5e68))
		b.ellipse(float64(x+16), 22, 11, 11, rgb(0x22252c))
		b.ellipse(float64(x+16), 22, 9, 9, rgb(0x4a4e58))
		for k := -8; k <= 8; k += 4 {
			b.rect(x+16+k, 14, 1, 17, rgb(0x2a2d34))
		}
		b.ellipse(float64(x+16), 22, 2.5, 2.5, rgb(0x8a8e98))
	}
	b.rect(cx0+96, 12, 40, 22, rgb(0xa8acb6)) // the vents and the roof hatch
	for y := 15; y < 32; y += 3 {
		b.rect(cx0+99, y, 34, 1, rgb(0x6a6e78))
	}
	b.rect(cx0+146, 10, 38, 30, rgb(0xb4b8c2))
	b.rect(cx0+146, 10, 38, 2, comWhite)
	b.rect(cx0+152, 16, 26, 18, rgb(0x8a8e98))
	b.rect(cx0+152, 16, 26, 2, rgb(0x6a6e78))
	b.rect(cx0, 40, cx1-cx0, 4, rgb(0xa8acb6)) // the edge of the roof
	b.rect(cx0, 44, cx1-cx0, 2, comNavy)
	// the sign plate: navy with a white border, the word in white, a gold badge on each side
	word := "POLICÍA"
	if lang == "en" {
		word = "POLICE"
	}
	k := 3
	tw := comTextW(word, k)
	pw := tw + 56
	px := (cx0+cx1)/2 - pw/2
	b.rect(px, 56, pw, 30, comWhite)
	b.rect(px+2, 58, pw-4, 26, comNavy)
	b.rect(px+2, 58, pw-4, 2, rgb(0x3a4668))
	comText(b, word, px+28, 64, k, comWhite)
	for _, bx := range []int{px + 13, px + pw - 14} {
		b.ellipse(float64(bx), 71, 7, 7, comYellow)
		b.ellipse(float64(bx), 71, 5, 5, rgb(0xc89a18))
		b.rect(bx-1, 66, 2, 10, comYellow) // a little star
		b.rect(bx-4, 70, 8, 2, comYellow)
	}
	// the top of the ground floor (the back wall of the hall): a dark band
	b.rect(0, int(comBackH)-4, comBackW, 4, rgb(0x3a1e1a))
	b.rect(0, int(comBackH)-4, comBackW, 1, comBrickD)
	return b
}

// comWindowBand: a wide window of the first floor (frame, glass with mullions and a reflection).
func comWindowBand(b *pixBuf, x, y, w, h int) {
	b.rect(x-1, y-1, w+2, h+2, comWhite)
	b.rect(x, y, w, h, comNavy)
	b.rect(x+1, y+1, w-2, h-2, comGlass)
	for mx := x + 6; mx < x+w-2; mx += 6 {
		b.rect(mx, y+1, 1, h-2, rgb(0x2a6a78))
	}
	b.rect(x+1, y+h/2, w-2, 1, rgb(0x2a6a78))
	for i := 0; i < 5; i++ { // the reflection
		b.set(x+3+i, y+2+i, comGlassL)
		b.set(x+4+i, y+2+i, comGlassL)
	}
	b.rect(x-2, y+h+1, w+4, 2, comStone) // the sill
}

// comArchWindow: a tall arched window of the ground floor.
func comArchWindow(b *pixBuf, x, y, w, h int) {
	r := float64(w) / 2
	cx := float64(x) + r - 0.5
	b.ellipse(cx, float64(y)+r, r+1, r+1, comWhite)
	b.rect(x-1, y+int(r), w+2, h-int(r)+1, comWhite)
	b.ellipse(cx, float64(y)+r, r, r, comNavy)
	b.rect(x, y+int(r), w, h-int(r), comNavy)
	b.ellipse(cx, float64(y)+r+1, r-1, r-1, comGlass)
	b.rect(x+1, y+int(r)+1, w-2, h-int(r)-2, comGlass)
	b.rect(x+w/2, y+2, 1, h-3, rgb(0x2a6a78))
	b.rect(x+1, y+h/2+3, w-2, 1, rgb(0x2a6a78))
	b.set(x+2, y+int(r)+2, comGlassL)
	b.set(x+2, y+int(r)+3, comGlassL)
}
