package main

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// The painted skyline of LAS VEGAS (vegas.go): 960 x vgBackH, made once. A purple night sky with a few stars and the
// glow of the city on the horizon, the dark mountains, a low lit city far away, and in front, from left to right: two
// big GOLDEN hotels, the needle tower with its pod, the great cream BELLAGIA (curved wings, rows of lit windows, the
// central tower with its dome and the sign), the Eiffel tower of the PARIZ hotel with its blue balloon, and the feet of
// the observation wheel and of the sphere (both are animated props drawn over it). Plain shapes, no anti-aliasing.
// ---------------------------------------------------------------------------

var (
	vgSkyTop  = rgb(0x0a0820)
	vgSkyMid  = rgb(0x2a1252)
	vgSkyLow  = rgb(0x7a2c78)
	vgSkyGlow = rgb(0xd0587a)
	vgMount   = rgb(0x24183e)
	vgMountL  = rgb(0x34224e)
	vgCityD   = rgb(0x1a1430)
	vgGold    = rgb(0xd89a30)
	vgGoldL   = rgb(0xf6c860)
	vgGoldD   = rgb(0x8a5a18)
	vgGoldW   = rgb(0xfff0b0)
	vgCream   = rgb(0xe8d4b0)
	vgCreamL  = rgb(0xf8ecd0)
	vgCreamD  = rgb(0xb09878)
	vgWinOn   = rgb(0xffcc66)
	vgWinOn2  = rgb(0xffe8a8)
	vgWinOff  = rgb(0x6a5040)
	vgPink    = rgb(0xff4fb0)
	vgPinkD   = rgb(0x8a1458)
	vgCyan    = rgb(0x40e0ff)
	vgCyanD   = rgb(0x105a80)
	vgRed     = rgb(0xf03030)
	vgBronze  = rgb(0xe09a48)
	vgBronzeD = rgb(0x7a4a20)
)

func vegasBackdrop() *pixBuf {
	W, H := 960, int(vgBackH)
	b := newPix(W, H)
	// the sky: bands from the deep night down to the pink glow of the city
	for y := 0; y < H; y++ {
		t := float64(y) / float64(H)
		var col color.RGBA
		switch {
		case t < 0.45:
			col = mixc(vgSkyTop, vgSkyMid, t/0.45)
		case t < 0.8:
			col = mixc(vgSkyMid, vgSkyLow, (t-0.45)/0.35)
		default:
			col = mixc(vgSkyLow, vgSkyGlow, (t-0.8)/0.2)
		}
		// dithered steps: two colours on alternate pixels in the seam of each band
		b.rect(0, y, W, 1, col)
	}
	for i := 0; i < 70; i++ { // stars
		x, y := phHash(i, 7)%W, phHash(i, 13)%70
		cc := rgb(0xc8c0ff)
		if i%5 == 0 {
			cc = rgb(0xffffff)
		}
		b.set(x, y, cc)
	}
	b.ellipse(600, 20, 8, 8, rgb(0xf4ecd0)) // the moon (v1.7.0: out of the HUD corner, top right)
	b.ellipse(604, 17, 7, 7, mixc(vgSkyTop, vgSkyMid, 0.2))
	// the mountains
	for x := 0; x < W; x++ {
		fx := float64(x)
		h := 96 + 10*math.Sin(fx/70) + 6*math.Sin(fx/23+1) + 4*math.Sin(fx/11)
		b.rect(x, int(h), 1, H-int(h), vgMount)
		if int(h)%3 == 0 {
			b.set(x, int(h), vgMountL)
		}
	}
	// the far city: low blocks with dots of light
	for i := 0; i < 60; i++ {
		x := phHash(i, 3) % W
		w := 10 + phHash(i, 5)%22
		h := 10 + phHash(i, 9)%26
		top := H - 22 - h
		b.rect(x, top, w, h+22, vgCityD)
		for yy := top + 3; yy < H-20; yy += 4 {
			for xx := x + 2; xx < x+w-1; xx += 3 {
				if phHash(xx, yy)%3 == 0 {
					b.set(xx, yy, rgb(0xb88a50))
				}
			}
		}
	}
	vgGoldTower(b, 4, 18, 96, 0)      // the curved golden tower
	vgNeedle(b, 120)                  // the needle tower with its pod (behind the second gold one)
	vgGoldTower(b, 130, 42, 112, 1)   // the Y golden tower
	vgSmallHotel(b, 246, 62, 70, 0)   // a pink one by the Bellagia
	vgBellagia(b, 480)                // the great hotel, its tower over the lake
	vgSmallHotel(b, 646, 70, 40, 1)   // blue glass behind the tower
	vgEiffel(b, 704)                  // the tower of the PARIZ
	vgParizHotel(b, 660, 760)         // and its hotel at its feet
	vgSmallHotel(b, 760, 90, 90, 2)   // under the wheel
	vgSmallHotel(b, 850, 100, 110, 1) // under the sphere
	// the light of the street at the foot of everything
	for y := H - 6; y < H; y++ {
		for x := 0; x < W; x++ {
			if (x+y)%2 == 0 {
				b.set(x, y, mixc(b.get(x, y), vgGoldL, 0.25))
			}
		}
	}
	// (v1.7.0, the user: "demasiada luz, molesta"): the whole skyline a step darker, the bright cream Bellagia in the
	// middle a little more, so the eye goes to the map and the characters; the night colours stay.
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			k := 0.8
			if x > 280 && x < 680 {
				k = 0.7
			}
			b.set(x, y, shade(b.get(x, y), k))
		}
	}
	return b
}

// vgWindows: a grid of lit windows (w x h each, gap g) inside the box; most are lit warm, a few are dark.
func vgWindows(b *pixBuf, x0, y0, x1, y1, w, h, gx, gy int, on, off color.RGBA, seed int) {
	for y := y0; y+h <= y1; y += h + gy {
		for x := x0; x+w <= x1; x += w + gx {
			cc := on
			switch phHash(x*7+seed, y*3) % 9 {
			case 0, 1:
				cc = off
			case 2:
				cc = vgWinOn2
			}
			b.rect(x, y, w, h, cc)
		}
	}
}

// vgGoldTower: a golden glass hotel: v 0 a slab with a curved top, v 1 a Y tower with stepped wings.
func vgGoldTower(b *pixBuf, x, top, w, v int) {
	H := int(vgBackH)
	for xx := 0; xx < w; xx++ {
		t := float64(xx) / float64(w)
		ty := top
		if v == 0 {
			ty = top + int(18*t*t) // the curved top falls to the right
		} else {
			d := math.Abs(t-0.5) * 2
			ty = top + int(math.Floor(d*3))*10 // stepped wings
		}
		cc := vgGold
		switch {
		case xx%6 == 0:
			cc = vgGoldD
		case xx%6 == 1 || xx%6 == 2:
			cc = vgGoldL
		}
		if t > 0.8 && v == 0 || v == 1 && t > 0.5 && xx%6 != 0 {
			cc = shade(cc, 0.82) // the side in the shade
		}
		b.rect(x+xx, ty, 1, H-ty, cc)
		// the floor lines, glowing
		for y := ty + 3; y < H; y += 4 {
			if phHash(xx/6+x, y)%5 != 0 {
				b.set(x+xx, y, vgGoldW)
			}
		}
	}
	// the crown light and the name in red neon (one letter changed)
	if v == 0 {
		b.rect(x, top-2, w*6/10, 2, vgGoldW)
		vegasNeon(b, "WINN", x+12, top+8, 2, vgRed, rgb(0x5a0a10))
	} else {
		b.rect(x+w/2-2, top-12, 4, 12, vgGoldL)
		b.rect(x+w/2-1, top-18, 2, 6, vgGoldW)
		vegasNeon(b, "MANDALEY", x+w/2-vegasTextW("MANDALEY", 1)/2, top+4, 1, vgGoldW, vgGoldD)
	}
}

// vgNeedle: the tall tower with its round pod and the antenna.
func vgNeedle(b *pixBuf, cx int) {
	H := int(vgBackH)
	b.rect(cx-3, 30, 7, H-30, rgb(0xcfc4d8))
	b.rect(cx-3, 30, 2, H-30, rgb(0xf0e8f8))
	b.rect(cx+2, 30, 2, H-30, rgb(0x8a80a0))
	for y := 40; y < H; y += 9 { // the legs of the shaft
		b.rect(cx-5, y, 11, 1, rgb(0x8a80a0))
	}
	b.ellipse(float64(cx)+0.5, 26, 15, 6, rgb(0x6a6088)) // the pod
	b.rect(cx-15, 20, 31, 6, rgb(0xb8b0d0))
	for x := cx - 13; x < cx+14; x += 3 {
		b.set(x, 22, vgWinOn)
		b.set(x+1, 24, vgCyan)
	}
	b.ellipse(float64(cx)+0.5, 19, 11, 4, rgb(0xd8d0e8))
	b.rect(cx, 0, 1, 16, rgb(0xd8d0e8)) // the antenna
	b.set(cx, 0, vgRed)
	b.set(cx, 1, vgRed)
}

// vgSmallHotel: a lower hotel block in front of the city (v 0 pink, 1 blue glass, 2 white).
func vgSmallHotel(b *pixBuf, x, top, w, v int) {
	H := int(vgBackH)
	body := []color.RGBA{rgb(0xc86a9a), rgb(0x2a4a7a), rgb(0xd8d4dc)}[v%3]
	b.rect(x, top, w, H-top, body)
	b.rect(x, top, w, 2, shade(body, 1.3))
	b.rect(x+w-4, top, 4, H-top, shade(body, 0.75))
	on := vgWinOn
	if v == 1 {
		on = rgb(0x7ad0ff)
	}
	vgWindows(b, x+3, top+5, x+w-5, H-8, 2, 2, 2, 2, on, shade(body, 0.6), x)
}

// vgBellagia: the great cream hotel with the curved wings, the central tower and its dome, the gold cornices and the
// sign; at its foot the arches of the ground floor (the lake is right in front, in the map).
func vgBellagia(b *pixBuf, cx int) {
	H := int(vgBackH)
	half := 190
	topAt := func(x int) int { // the curve of the wings: lower towards the ends
		d := float64(x-cx) / float64(half)
		return 54 + int(d*d*18)
	}
	for x := cx - half; x <= cx+half; x++ {
		ty := topAt(x)
		col := vgCream
		d := float64(x - cx)
		if math.Abs(d) > 150 {
			col = shade(vgCream, 0.88)
		}
		b.rect(x, ty, 1, H-ty, col)
		b.set(x, ty, vgGoldL) // the cornice, lit
		b.set(x, ty+1, vgGoldD)
		// the bays: a vertical pilaster every 14 px
		if (x-cx+700)%14 == 0 {
			b.rect(x, ty+2, 1, H-ty-2, vgCreamD)
		}
	}
	// the windows of the wings: rows of warm lights, arched on the top storey
	for x := cx - half + 3; x < cx+half-3; x += 4 {
		if math.Abs(float64(x-cx)) < 30 {
			continue
		}
		if (x-cx+700)%14 >= 12 {
			continue
		}
		ty := topAt(x)
		b.rect(x, ty+5, 2, 3, vgWinOn) // the arched row
		b.set(x, ty+4, vgWinOn2)
		for y := ty + 11; y < H-18; y += 5 {
			cc := vgWinOn
			switch phHash(x, y) % 7 {
			case 0:
				cc = vgWinOff
			case 1:
				cc = vgWinOn2
			}
			b.rect(x, y, 2, 3, cc)
		}
		// a gold band every few storeys
	}
	for _, y := range []int{88, 120} {
		for x := cx - half; x <= cx+half; x++ {
			if y > topAt(x)+6 {
				b.set(x, y, vgGoldL)
			}
		}
	}
	// the central tower: taller, with the drum of arches, the dome and the lantern
	tw := 54
	tx := cx - tw/2
	b.rect(tx, 26, tw, H-26, vgCreamL)
	b.rect(tx, 26, 3, H-26, vgCream)
	b.rect(tx+tw-3, 26, 3, H-26, vgCreamD)
	for y := 50; y < H-18; y += 5 {
		for x := tx + 6; x < tx+tw-6; x += 5 {
			b.rect(x, y, 3, 3, vgWinOn)
		}
	}
	b.rect(tx-2, 46, tw+4, 2, vgGoldL)
	// the sign under the drum
	sx := cx - vegasTextW("BELLAGIA", 1)/2
	b.rect(sx-3, 36, vegasTextW("BELLAGIA", 1)+6, 9, vgGoldD)
	vegasText(b, "BELLAGIA", sx, 38, 1, vgGoldW)
	// the drum with its lit arches, the dome and the lantern
	b.rect(cx-20, 18, 40, 9, vgCreamL)
	for x := cx - 17; x < cx+17; x += 5 {
		b.rect(x, 20, 3, 5, vgWinOn2)
		b.set(x+1, 19, vgWinOn2)
	}
	b.rect(cx-22, 26, 44, 2, vgGoldL)
	b.ellipse(float64(cx), 18, 20, 9, vgCream)
	b.rect(cx-21, 18, 43, 2, vgCreamL)
	b.ellipse(float64(cx), 17, 18, 7, vgCreamL)
	b.rect(cx-20, 18, 41, 1, vgGoldD)
	b.rect(cx-3, 4, 7, 7, vgCreamL) // the lantern
	b.rect(cx-2, 5, 2, 4, vgWinOn2)
	b.rect(cx+1, 5, 2, 4, vgWinOn2)
	b.rect(cx-1, 0, 3, 4, vgGoldL)
	// the ground floor: a gold band and the lit arches
	b.rect(cx-half, H-18, 2*half+1, 2, vgGoldL)
	for x := cx - half + 4; x < cx+half-8; x += 12 {
		b.ellipse(float64(x)+4, float64(H-11), 4, 4, vgWinOn)
		b.rect(x, H-11, 9, 11, vgWinOn)
		b.rect(x+4, H-12, 1, 12, vgGoldD)
	}
}

// vgEiffel: the half-size Eiffel tower of the PARIZ, lit bronze, with its beacon.
func vgEiffel(b *pixBuf, cx int) {
	H := int(vgBackH)
	top := 4
	for y := top + 10; y < H; y++ {
		t := float64(y-top-10) / float64(H-top-10)
		hw := 1 + int(math.Round(30*math.Pow(t, 2.2)))
		b.set(cx-hw, y, vgBronze)
		b.set(cx+hw, y, vgBronze)
		b.set(cx-hw+1, y, vgBronzeD)
		b.set(cx+hw-1, y, vgBronzeD)
		if y%4 == 0 { // the lattice
			for x := cx - hw + 1; x < cx+hw; x += 2 {
				b.set(x, y, vgBronzeD)
			}
		}
		if (y+cx)%7 == 0 {
			b.set(cx-hw+2, y, vgBronze)
			b.set(cx+hw-2, y, vgBronze)
		}
	}
	for _, p := range [][3]int{{58, 12, 2}, {104, 22, 3}} { // the platforms
		b.rect(cx-p[1], p[0], 2*p[1]+1, p[2], vgGoldL)
	}
	// the arch between the legs
	for x := -22; x <= 22; x++ {
		y := H - 18 - int(math.Sqrt(math.Max(0, 484-float64(x*x)))*0.7)
		b.set(cx+x, y, vgBronze)
	}
	b.rect(cx-1, top, 3, 12, vgBronze)
	b.rect(cx, 0, 1, top, vgGoldW)
	b.set(cx, 0, vgWinOn2)
}

// vgParizHotel: the low hotel at the feet of the tower: cream with a blue roof, the blue balloon sign PARIZ.
func vgParizHotel(b *pixBuf, x0, x1 int) {
	H := int(vgBackH)
	top := 128
	b.rect(x0, top, x1-x0, H-top, vgCream)
	b.rect(x0, top-6, x1-x0, 6, rgb(0x3a5a9a)) // the mansard roof
	b.rect(x0, top-6, x1-x0, 1, rgb(0x7a9ad0))
	vgWindows(b, x0+3, top+3, x1-3, H-4, 2, 3, 3, 3, vgWinOn, vgWinOff, 5)
	// the balloon sign: blue with gold stars and the name
	bx, by := x1-18, 112
	b.ellipse(float64(bx), float64(by), 15, 15, rgb(0x2050b0))
	b.ellipse(float64(bx)-3, float64(by)-4, 9, 9, rgb(0x3a74d8))
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		b.set(bx+int(11*math.Cos(a)), by+int(11*math.Sin(a)), vgGoldL)
	}
	b.rect(bx-11, by-3, 23, 7, rgb(0xf4f0e0))
	vegasText(b, "PARIZ", bx-9, by-2, 1, rgb(0xc02030))
	b.rect(bx-1, by+15, 3, H-by-15, rgb(0x4a4a5a))
}

// vegasStrip: the boulevard (960 x 70): dark asphalt with grain, the white lane lines, the double yellow line in the
// middle, two zebra crossings, and the coloured reflections of the neon on the road.
func vegasStrip() *pixBuf {
	W, H := 960, int(vgStripY1-vgStripY0)
	b := newPix(W, H)
	asph := rgb(0x2a2834)
	b.rect(0, 0, W, H, asph)
	for i := 0; i < W*H/40; i++ {
		x, y := phHash(i, 1)%W, phHash(i, 2)%H
		b.set(x, y, rgb(0x34323f))
	}
	// the kerbs
	b.rect(0, 0, W, 2, rgb(0x8a8496))
	b.rect(0, H-2, W, 2, rgb(0x8a8496))
	// the lane dashes and the double yellow line
	mid := H / 2
	for x := 0; x < W; x += 24 {
		b.rect(x+4, mid-17, 12, 1, rgb(0xd8d4e0))
		b.rect(x+4, mid+17, 12, 1, rgb(0xd8d4e0))
	}
	b.rect(0, mid-1, W, 1, rgb(0xe8c040))
	b.rect(0, mid+1, W, 1, rgb(0xe8c040))
	// the zebra crossings
	for _, cx := range []int{220, 600} {
		for x := cx; x < cx+44; x += 8 {
			b.rect(x, 3, 5, H-6, rgb(0xd0ccd8))
		}
	}
	// the reflections of the neon: soft stripes of colour along the road
	refl := []color.RGBA{vgPink, vgCyan, vgGoldL, rgb(0xa060ff)}
	for i := 0; i < 90; i++ {
		x, y := phHash(i, 21)%W, 4+phHash(i, 23)%(H-8)
		cc := refl[i%len(refl)]
		w := 3 + phHash(i, 25)%7
		for k := 0; k < w; k++ {
			if (x+k+y)%2 == 0 {
				b.set(x+k, y, mixc(b.get(x+k, y), cc, 0.45))
			}
		}
	}
	return b
}
