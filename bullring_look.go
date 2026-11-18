package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PLAZA DE TOROS, THE LOOK (v1.6.1, rebuilt: the old picture was paint over a level whose stands were walkable and
// whose props sat on the painted stands). The geometry is bullring_geo.go: everything painted as stands or barrier IS
// solid there, and everything painted as sand, callejón or passage is walkable. renderBG (draw.go) lays this picture,
// made once by code, over the floors and walls. Seen in 3/4:
//   - the ruedo: yellow raked sand, the two circles of the tercios, the shadow of the barrier on its north side
//   - the barrera: ochre cap, red boards with seams and a dark foot; 4 burladeros (red shields) in front of it
//   - the callejón: grey-brown passage
//   - the stands, back and sides: the red contrabarrera with its white cap, the stone steps (risers facing us) with
//     the stairs of the aisles, the gallery of white arches on top and the red tiled roof
//   - the stands at the front (towards the street): the outer facade, whitewashed with ochre arches, its roof above
//   - the 4 gates: albero floor between stone kerbs, pillars at the barrier, a framed arch through the stands:
//     cuadrillas (north, ochre), puerta grande (south, white), arrastre (east, ochre), toriles (west, red with bars
//     and the two red leaves folded back)
//   - the palco (president's box) on the back stands, right of the north gate
// Limited palette, no antialias. Outside the outer ellipse nothing is painted (the esplanade keeps its floor).
// ---------------------------------------------------------------------------

var (
	brSand    = rgb(0xdcaa50)
	brSandL   = rgb(0xe8bc64)
	brSandD   = rgb(0xc6923e)
	brRake    = rgb(0xbd8a38)
	brSandSh  = rgb(0xa8783a)
	brTercio  = rgb(0xf0dcb0)
	brRed     = rgb(0xa8281e)
	brRedD    = rgb(0x84201a)
	brRedL    = rgb(0xc43a2a)
	brOchre   = rgb(0xd8b048)
	brOchreD  = rgb(0xa88430)
	brWhite   = rgb(0xf0e8d6)
	brWhiteD  = rgb(0xc8c0ae)
	brAlley   = rgb(0x968670)
	brAlleyD  = rgb(0x807260)
	brStone   = rgb(0xd6cab2)
	brRiser   = rgb(0x9a8e78)
	brStair   = rgb(0xece2cc)
	brGalF    = rgb(0x4e3e34)
	brRoof    = rgb(0xb0583a)
	brRoofD   = rgb(0x8c422c)
	brAlbero  = rgb(0xcc9c4c)
	brAlberoD = rgb(0xb88a40)
	brTunnel  = rgb(0x8a6838)
	brDark    = rgb(0x2e2420)
)

var (
	bullLookBuf *pixBuf
	bullLookImg *ebiten.Image
)

// isBullring: the level gets the look (the campaign PLAZA DE TOROS and the bullrings of the random mode: same generator).
func isBullring(def *LevelDef) bool { return def != nil && def.Title == bullTitle }

// drawBullringLook lays the painted bullring over the baked background (renderBG, draw.go), after the walls.
func drawBullringLook(bg *ebiten.Image, def *LevelDef) {
	if !isBullring(def) {
		return
	}
	if bullLookImg == nil {
		bullLookImg = bullringLook().img()
	}
	bg.DrawImage(bullLookImg, nil)
}

// bullStandT: how deep into the stands a point is, 0 at the callejón, 1 at the outer edge (the ellipses in between
// are blended, so the rows of steps follow the ring all round).
func bullStandT(x, y float64) float64 {
	lo, hi := 0.0, 1.0
	for i := 0; i < 18; i++ {
		t := (lo + hi) / 2
		cy := bullCY + (bullOutCY-bullCY)*t
		rx := bullCalRX + (bullOutRX-bullCalRX)*t
		ry := bullCalRY + (bullOutRY-bullCalRY)*t
		if bullEll(x, y, bullCX, cy, rx, ry) {
			hi = t
		} else {
			lo = t
		}
	}
	return (lo + hi) / 2
}

// bullFront: the point belongs to the front stands (towards the street), where the outer facade is seen.
func bullFront(x, y float64) bool {
	th := math.Atan2((y-bullCY)/bullCalRY, (x-bullCX)/bullCalRX)
	return math.Sin(th) > 0.55
}

// bullringLook paints the picture (960 x 540, transparent outside the plaza), once.
func bullringLook() *pixBuf {
	if bullLookBuf != nil {
		return bullLookBuf
	}
	b := newPix(960, 540)
	zone := func(x, y int) int { return bullZone(float64(x)+0.5, float64(y)+0.5) }
	for y := int(bullOutTop) - 1; y <= int(bullOutBot)+1; y++ {
		for x := 0; x < 960; x++ {
			z := zone(x, y)
			if z == bzOut {
				continue
			}
			if c, ok := bullPixel(x, y, z, zone); ok {
				b.set(x, y, c)
			}
		}
	}
	for _, r := range bullBurladeros() {
		bullBurladero(b, r)
	}
	bullPalco(b, int(bullCX)+78)
	// the plaza casts a short shadow on the esplanade below its facade
	for x := 0; x < 960; x++ {
		for y := int(bullOutBot) - 2; y < int(bullOutBot)+6; y++ {
			if zone(x, y) == bzOut && zone(x, y-3) != bzOut && zone(x, y-3) != bzPass {
				b.set(x, y, color.RGBA{0, 0, 0, 70})
			}
		}
	}
	bullLookBuf = b
	return b
}

// bullPixel: the colour of one point of the plaza.
func bullPixel(x, y, z int, zone func(x, y int) int) (color.RGBA, bool) {
	fx, fy := float64(x)+0.5, float64(y)+0.5
	h := phHash(x*7+y*13, x^y)
	switch z {
	case bzSand:
		return bullSand(x, y, fx, fy, h, zone), true
	case bzBarrier:
		// 3/4: the ochre cap on its upper edge, red boards with seams, a dark foot
		if zone(x, y-2) != bzBarrier {
			return brOchre, true
		}
		if zone(x, y+1) != bzBarrier {
			return brRedD, true
		}
		if x%9 == 0 {
			return brRedD, true
		}
		return brRed, true
	case bzCallejon:
		if zone(x, y+2) == bzBarrier || zone(x, y-2) == bzStands {
			return brAlleyD, true // the shade along the foot of the barrier and of the stands
		}
		if h%19 == 0 {
			return brAlleyD, true
		}
		return brAlley, true
	case bzPass:
		return bullPassage(x, y, fx, fy, h), true
	}
	return bullStands(x, y, fx, fy, zone), true
}

// bullSand: the raked yellow sand of the ruedo.
func bullSand(x, y int, fx, fy float64, h int, zone func(x, y int) int) color.RGBA {
	c := brSand
	dx, dy := (fx-bullCX)/bullSandRX, (fy-bullCY)/bullSandRY
	rn := math.Hypot(dx, dy) // 0 at the centre, 1 at the barrier
	a := math.Atan2(dy, dx)
	w := rn*120 + 3*math.Sin(3*a+1.3) + 1.6*math.Sin(5*a+0.4)
	if rn > 0.14 && rn < 0.95 {
		m := math.Mod(w, 17)
		if m < 1 {
			c = brRake
		} else if m < 2 {
			c = brSandL
		}
	}
	if (math.Abs(rn-0.62) < 0.006 || math.Abs(rn-0.72) < 0.006) && int(a*40)%3 != 0 {
		c = brTercio // the two circles of the tercios (dotted)
	}
	if rn < 0.03 {
		c = brTercio // the mark in the middle
	}
	if h%29 == 0 {
		c = brSandL
	} else if h%31 == 0 {
		c = brSandD
	}
	// the barrier throws its shadow on the north side (the light comes from the front), a darker rim elsewhere
	if dy < 0 && zone(x, y-4) == bzBarrier {
		return brSandSh
	}
	if zone(x, y-2) == bzBarrier || zone(x, y+2) == bzBarrier || zone(x-2, y) == bzBarrier || zone(x+2, y) == bzBarrier {
		return brSandD
	}
	return c
}

// bullPassage: a gate passage. Albero between stone kerbs; darker where it runs through the stands (the tunnel).
func bullPassage(x, y int, fx, fy float64, h int) color.RGBA {
	gate := bullInGate(fx, fy)
	across := math.Abs(fx - bullCX)
	if gate == 0 || gate == 2 {
		across = math.Abs(fy - bullCY)
	}
	inStands := !bullEll(fx, fy, bullCX, bullCY, bullCalRX, bullCalRY)
	inBarrier := bullEll(fx, fy, bullCX, bullCY, bullBarRX, bullBarRY)
	half := bullGateHalf
	if inBarrier {
		if across > half-3 {
			return brRedD // the gate pillar of the barrier
		}
		return brSandD
	}
	if across > half-2 {
		if across > half-1 {
			return brRiser
		}
		return brStone
	}
	if inStands {
		c := brTunnel
		if gate == 2 && int(across)%8 == 0 {
			c = shade(brTunnel, 0.85) // the toriles: the floor of the pens, the boards
		}
		if h%17 == 0 {
			c = shade(c, 0.9)
		}
		return c
	}
	if h%23 == 0 {
		return brAlberoD
	}
	return brAlbero
}

// bullStands: the stands (solid). Back and sides: contrabarrera, steps, gallery of arches, roof. Front: the facade.
func bullStands(x, y int, fx, fy float64, zone func(x, y int) int) color.RGBA {
	t := bullStandT(fx, fy)
	// the frame of each gate where its passage cuts the stands
	gate, across := -1, 0.0
	switch {
	case math.Abs(fx-bullCX) < bullGateHalf+6:
		gate, across = 3, math.Abs(fx-bullCX)
		if fy > bullCY {
			gate = 1
		}
	case math.Abs(fy-bullCY) < bullGateHalf+6:
		gate, across = 0, math.Abs(fy-bullCY)
		if fx < bullCX {
			gate = 2
		}
	}
	if gate >= 0 {
		frame := []color.RGBA{brOchre, brWhite, brRed, brOchre}[gate]
		dark := []color.RGBA{brOchreD, brWhiteD, brRedD, brOchreD}[gate]
		if across < bullGateHalf+2 {
			return dark
		}
		if gate == 2 && t < 0.5 && int(fy)%3 == 0 {
			return brDark // the toriles: the bars of the red leaves folded back
		}
		return frame
	}
	if bullFront(fx, fy) {
		// the front: the top of the contrabarrera, the roof seen from above, then the whitewashed outer facade
		switch {
		case t < 0.2:
			if t > 0.12 {
				return brWhite
			}
			return brRed
		case t < 0.42:
			if (x+y/3)%4 == 0 {
				return brRoofD
			}
			return brRoof
		case t < 0.5:
			return brRoofD // the eave
		}
		// the facade: ochre arches (doors and windows) every 22 px, a plinth at the foot
		if zone(x, y+2) == bzOut {
			return brOchreD
		}
		k := (x + 11) % 22
		if k >= 7 && k < 15 && t > 0.6 {
			if t < 0.66 && (k == 7 || k == 14) {
				return brWhite // the springing of the arch
			}
			if k == 7 || k == 14 {
				return brOchre
			}
			return brOchreD
		}
		return brWhite
	}
	switch {
	case t < 0.12: // the contrabarrera: red, white cap
		if t > 0.08 {
			return brWhite
		}
		return brRed
	case t < 0.62: // the tendidos: 4 rows of steps, risers facing us, the stairs of the aisles
		th := math.Atan2((fy-bullCY)/bullCalRY, (fx-bullCX)/bullCalRX) * 180 / math.Pi
		if math.Mod(th+360, 15) < 1.1 {
			if int((t-0.12)/0.5*16)%2 == 0 {
				return brRiser
			}
			return brStair
		}
		s := math.Mod((t-0.12)/0.5*4, 1)
		if s < 0.32 {
			return brRiser
		}
		if s > 0.9 {
			return brStair
		}
		return brStone
	case t < 0.88: // the gallery: white columns and arches over dark bays
		th := math.Atan2(fy-bullOutCY, fx-bullCX)
		arc := th * bullOutRX // px along the ring
		k := math.Mod(arc+9000, 10)
		if t < 0.66 || t > 0.85 {
			return brWhite
		}
		if k < 2.5 {
			return brWhite
		}
		if t > 0.79 && (k < 4 || k > 8.5) {
			return brWhite // the round of the arch
		}
		return brGalF
	}
	if t > 0.96 || (x+y)%4 == 0 {
		return brRoofD
	}
	return brRoof
}

// bullBurladero: a red shield in front of the barrier, ochre cap, dark foot.
func bullBurladero(b *pixBuf, r Rect) {
	x0, y0, w, h := int(r.X), int(r.Y), int(r.W), int(r.H)
	b.rect(x0, y0, w, h, brRed)
	b.rect(x0, y0, w, 1, brOchre)
	b.rect(x0, y0+h-1, w, 1, brRedD)
	for i := 4; i < w; i += 6 {
		b.rect(x0+i, y0+1, 1, h-2, brRedD)
	}
	b.rect(x0, y0+h, w, 1, brSandSh)
}

// bullPalco: the president's box on the back stands (centred on x): white frame, red and white awning, ochre rail.
func bullPalco(b *pixBuf, cx int) {
	// from the callejón up to the gallery at that x
	fx := float64(cx)
	in := bullCY - bullCalRY*math.Sqrt(1-math.Pow((fx-bullCX)/bullCalRX, 2))
	out := bullOutCY - bullOutRY*math.Sqrt(1-math.Pow((fx-bullCX)/bullOutRX, 2))
	w := 30
	y0, y1 := int(math.Ceil(out))+3, int(math.Floor(in))-4
	hh := y1 - y0
	x0 := cx - w/2
	b.rect(x0-1, y0-1, w+2, hh+2, brRiser)
	b.rect(x0, y0, w, hh, brWhite)
	b.rect(x0+3, y0+7, w-6, hh-11, brDark) // the inside of the box
	for i := 0; i < w; i += 4 {
		c := brRed
		if (i/4)%2 == 1 {
			c = brWhite
		}
		b.rect(x0+i, y0, 4, 6, c) // the striped awning
	}
	b.rect(x0, y0+6, w, 1, brRedD)
	b.rect(x0+2, y0+hh-5, w-4, 2, brOchre)  // the rail
	b.rect(x0+w/2-4, y0+hh-3, 8, 3, brRedL) // the drape with the crest
	b.rect(x0+w/2-1, y0+hh-3, 2, 2, brOchre)
}
