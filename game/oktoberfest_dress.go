package game

// ---------------------------------------------------------------------------
// BAVARIAN DRESS of the OKTOBERFEZT (oktoberfest.go): the themed costume system of costume.go with a 100 % share.
//
// HOW IT WORKS: oktoLooks lists two looks, appended to costumeLooks here (so the indexes of the older
// looks never move, like fursuit.go):
//   - "bavhat"  : the full outfit with head piece. Men: green felt Tyrolean hat with a feather, a checked red or plain
//                 white shirt, brown suspenders with a green cross strap, brown short leather trousers and long white
//                 socks (lederhosen). Women: white blouse, a bodice in red / blue / green / purple with cross lacing,
//                 an apron (white or the light colour of the dress), the skirt and two plaits with a flower (dirndl).
//   - "bavbody" : the same without the head piece, for guests who already wear a hat or a big hairdo (no hat on a hat:
//                 costumeFits drops the "hat" looks for them). dressGuest picks the first look of the list, so every
//                 guest gets the head-piece version whenever it fits.
// The colour variant v (0..3) picks the colour of the dirndl / the shirt of the lederhosen. The share is 100 %
// (costumeParty.start): EVERY ordinary guest of the party and every late arrival is dressed. Not dressed (costume.go
// rules, kept on purpose): VIPs, the band and performers, kids, guards, police and
// the players: they keep their own look.
// ---------------------------------------------------------------------------

// oktoIcon: the internal icon of the OKTOBERFEZT. v1.5.x: the party took the place of the FIESTA DE CUMPLEAÑOS in the
// campaign (campaign.go), so it keeps that party's icon "cake": same index, won_N, medal and editor key (no migration).
const oktoIcon = "cake"

// oktoLooks: the looks of the party, in order of preference (NOT in costumeLevels: costume.go handles oktoIcon itself).
// oktoDressFamous: true = the famous faces wear the Bavarian dress too (owner's default); the band on the stage
// (performers), VIPs, kids, guards and players keep their own look.
const oktoDressFamous = true

var oktoLooks = []string{"bavhat", "bavbody"}

var dirndlColors = []uint32{0xc02838, 0x2a58c0, 0x2a8a48, 0x7a38a8}

func init() {
	costumeLooks = append(costumeLooks,
		costumeLook{id: "bavhat", hat: true, paint: func(p *dressPen, d dressGeom, v int) { paintBavarian(p, d, v, true) }},
		costumeLook{id: "bavbody", paint: func(p *dressPen, d dressGeom, v int) { paintBavarian(p, d, v, false) }},
	)
}

// bavRecolor repaints the pixels of the character in the box (only where he is solid).
func bavRecolor(p *dressPen, x0, x1, y0, y1 int, col func(x, y int) uint32) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if p.solid(x, y) {
				p.set(x, y, col(x, y))
			}
		}
	}
}

func paintBavarian(p *dressPen, d dressGeom, v int, hat bool) {
	if d.female {
		paintDirndl(p, d, v, hat)
	} else {
		paintLederhosen(p, d, v, hat)
	}
}

func paintLederhosen(p *dressPen, d dressGeom, v int, hat bool) {
	tx0, tx1 := d.tx, d.tx+d.tw-1
	// the shirt: red checks or plain white
	bavRecolor(p, tx0, tx1, d.ty+1, d.ty+d.th-1, func(x, y int) uint32 {
		if v%2 == 1 && (x+y)%2 == 0 {
			return 0xc83038
		}
		return 0xf4f0e8
	})
	c := d.cx()
	if d.vw == vFront {
		for y := d.ty + 1; y <= d.ty+d.th-1; y++ { // the suspenders
			p.set(c-2, y, 0x6a3c1c)
			p.set(c+2, y, 0x6a3c1c)
		}
		p.rect(c-2, d.ty+3, 5, 1, 0x2a7a3a) // the green cross strap
	} else {
		p.set(c, d.ty+2, 0x6a3c1c)
		p.set(c, d.ty+3, 0x2a7a3a)
	}
	// the short leather trousers, then the long white socks
	y := d.ty + d.th
	bavRecolor(p, tx0-2, tx1+2, y, y+2, func(x, yy int) uint32 {
		if yy == y {
			return 0x9a6a38
		}
		return 0x7a4a24
	})
	bavRecolor(p, tx0-2, tx1+2, y+3, y+4, func(x, yy int) uint32 {
		if yy == y+3 {
			return 0x2a7a3a // the green turn-down of the sock
		}
		return 0xf0f0e8
	})
	if hat {
		by := d.hatBase(1, 7)
		l, w := d.l(), d.hw
		p.rect(l-1, by, w+2, 1, 0x2a4a2a)   // the brim
		p.rect(l, by-3, w, 3, 0x3a6a3a)     // the crown of green felt
		p.rect(l, by-1, w, 1, 0x6a4a28)     // the band
		p.rect(l+1, by-4, w-2, 1, 0x3a6a3a) // a pinched top
		p.set(d.r(), by-5, 0xf4f4f8)        // the feather
		p.set(d.r()+1, by-6, 0xc83038)
		p.set(d.r(), by-4, 0xc83038)
	}
}

func paintDirndl(p *dressPen, d dressGeom, v int, hat bool) {
	col := dirndlColors[v%len(dirndlColors)]
	apron := uint32(0xf4f4f0)
	if v%2 == 1 {
		apron = shadeHex(col, 1.7)
	}
	tx0, tx1 := d.tx, d.tx+d.tw-1
	c := d.cx()
	// the white blouse (neck and sleeves), the bodice below
	bavRecolor(p, tx0-1, tx1+1, d.ty, d.ty+2, func(x, y int) uint32 { return 0xf8f8f4 })
	bavRecolor(p, tx0, tx1, d.ty+3, d.ty+d.th-1, func(x, y int) uint32 {
		if d.vw == vFront && (x < tx0+1 || x > tx1-1) {
			return 0xf8f8f4 // the puffed sleeve
		}
		return col
	})
	if d.vw == vFront {
		for y := d.ty + 3; y <= d.ty+d.th-2; y += 2 { // the cross lacing
			p.set(c, y, 0xe8d8a0)
		}
		p.rect(c-1, d.ty+3, 3, 1, shadeHex(col, 0.7)) // the neckline of the bodice
	}
	// the skirt with the apron
	y := d.ty + d.th
	bavRecolor(p, tx0-2, tx1+2, y, y+3, func(x, yy int) uint32 {
		if d.vw == vFront && x >= c-2 && x <= c+2 {
			return apron
		}
		if yy == y+3 {
			return shadeHex(col, 0.75)
		}
		return col
	})
	if d.vw == vSide {
		p.set(c, y, apron)
		p.set(c, y+1, apron)
	}
	if hat { // the plaits and a flower in the hair
		for k := 0; k < 5; k++ {
			p.set(d.l()-1, d.hy+d.hh-3+k, 0x7a4a24)
			p.set(d.r()+1, d.hy+d.hh-3+k, 0x7a4a24)
		}
		p.set(d.l()-1, d.hy+d.hh+2, 0xc83038)
		p.set(d.r()+1, d.hy+d.hh+2, 0xc83038)
		p.set(d.cx(), maxI(d.hy-1, 0), 0xf8f8f4)
		p.set(d.cx()+1, maxI(d.hy-1, 0), 0xf0c020)
	}
}
