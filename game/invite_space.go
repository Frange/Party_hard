package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The first part of the invitation: the cabin of the space station (v1.9.1, redone).
//
// A hatch opens and the envelope floats in; in zero gravity it spins gently and bounces off the walls of the cabin,
// leaving a short trail of sparkles. Two astronauts float about and react (they point, look, move away). Behind them a
// big window shows twinkling stars, the Earth and a solar panel. When the player opens it the envelope drifts to the
// middle, the flap opens, golden light comes out, the letter rises and unfolds into the paper of invite.go.
// Everything is drawn with rectangles and ellipses (no images); the picture is a pure function of the clocks.
// ---------------------------------------------------------------------------

// the room, in screen pixels: where the centre of the floating envelope can go
const (
	invRoomX0, invRoomX1 = 140.0, 820.0
	invRoomY0, invRoomY1 = 96.0, 330.0
	invWinX, invWinY     = 300.0, 74.0 // the big window of the cabin
	invWinW, invWinH     = 360, 190
	invEnvW, invEnvH     = 260.0, 160.0 // the envelope at full size
	invFloatScale        = 0.55         // ...and floating
	invHatchX, invHatchY = 22.0, 214.0  // the hatch the envelope comes in through
)

// timeline of the texts and the end of the letter (seconds of each phase): see inviteReadCues
const (
	invCapAt       = 0.5 // "Sin sello...": the second of the arrival at which it shows up...
	invCapFade     = 0.25
	invBoomTextAt  = 0.9 // "¡BUM! Y ahora, a la isla...": it shows up here (fade in invBoomFade)...
	invBoomFade    = 0.4
	invBlackAt     = 4.4 // ...and stays until the picture goes dark
	invOpenFly     = 0.9 // opening: the envelope drifts to the middle (0 .. here)
	invOpenFlap    = 1.8 // ...the flap opens (here ..) and the light comes out
	invOpenLetter  = 2.1 // ...the letter rises and unfolds (here .. invOpenLen)
	invFloatSpeedX = 92.0
	invFloatSpeedY = 57.0
)

// tri is a triangle wave: it goes 0..l..0 as u grows (the bounce).
func tri(u, l float64) float64 {
	m := math.Mod(u, 2*l)
	if m < 0 {
		m += 2 * l
	}
	if m > l {
		return 2*l - m
	}
	return m
}

// invFloatPos: where the envelope floats at flight time f, and how it is turned (radians).
func invFloatPos(f float64) (x, y, rot float64) {
	x = invRoomX0 + tri(330+invFloatSpeedX*f, invRoomX1-invRoomX0)
	y = invRoomY0 + tri(70+invFloatSpeedY*f, invRoomY1-invRoomY0)
	rot = 0.5*f + 0.4*math.Sin(f*1.7)
	return
}

// invEnvelopeAt: centre, turn and scale of the envelope for the phase and times it is in.
func invEnvelopeAt(iv *inviteState) (x, y, rot, sc float64) {
	switch iv.phase {
	case invArrive:
		fx, fy, fr := invFloatPos(iv.fly)
		u := easeOut(clampF(iv.fly/1.5, 0, 1)) // it slides out of the hatch into the free flight
		x, y, rot = mixf(invHatchX+40, fx, u), mixf(invHatchY+40, fy, u), fr
		sc = mixf(0.25, invFloatScale, u)
		return
	case invWait:
		x, y, rot = invFloatPos(iv.fly)
		return x, y, rot, invFloatScale
	}
	// opening: it stops, turns upright and comes to the middle
	fx, fy, fr := invFloatPos(iv.openFly)
	end := math.Round(fr/(2*math.Pi)) * 2 * math.Pi
	u := easeOut(clampF(iv.t/invOpenFly, 0, 1))
	return mixf(fx, 480, u), mixf(fy, 250, u), mixf(fr, end, u), mixf(invFloatScale, 1, u)
}

// ---- the cabin ------------------------------------------------------------------------------------

// astronauts: the two floating ones, built once.
func (g *Game) invAstronauts(iv *inviteState) {
	if iv.astroBuilt {
		return
	}
	iv.astroBuilt = true
	iv.astro[0] = castSet("astronauta", 5)
	iv.astro[1] = castSet("astronauta", 9)
}

// drawCabin paints the room (only station things): steel wall with rivets and vents, pipes with valves and steam, cable
// bundles, emergency lights, energy capsules, wall screens, consoles, the airlock hatch, the grating floor and the big window.
func (g *Game) drawCabin(dst *ebiten.Image, e *endState, iv *inviteState) {
	tt := e.total
	dst.Fill(rgb(0x141a2c))
	// the back wall: steel panels with rivets and a seam of dark blue
	for gy := 0.0; gy < 400; gy += 100 {
		for gx := 0.0; gx < screenW; gx += 120 {
			fillRect(dst, gx+2, gy+30, 116, 66, rgb(0x1e2a44))
			fillRect(dst, gx+2, gy+30, 116, 2, rgb(0x34476e))
			fillRect(dst, gx+2, gy+94, 116, 2, rgb(0x0e1424))
			for _, o := range [][2]float64{{8, 36}, {108, 36}, {8, 88}, {108, 88}} {
				fillRect(dst, gx+o[0], gy+o[1], 3, 3, rgb(0x4a5f8a))
			}
		}
	}
	// the ceiling: a girder with light bars and orange emergency bulbs that blink
	fillRect(dst, 0, 0, screenW, 28, rgb(0x2a3552))
	fillRect(dst, 0, 26, screenW, 3, rgb(0x0e1424))
	for x := 90.0; x < screenW; x += 150 {
		flick := 0.8 + 0.2*math.Sin(tt*3+x)
		fillRect(dst, x, 8, 90, 10, rgba(0xcfe0ff, uint8(230*flick)))
		fillRect(dst, x, 18, 90, 6, rgba(0xcfe0ff, uint8(40*flick)))
	}
	for i, x := range []float64{30, 250, 470, 690, 910} {
		on := math.Sin(tt*3.2+float64(i)*1.9) > -0.1
		c := rgba(0xff8a20, 70)
		if on {
			c = rgb(0xff8a20)
			filledEllipse(dst, x, 40, 22, 9, rgba(0xff8a20, 36))
		}
		fillRect(dst, x-5, 32, 10, 6, c)
	}
	// the big pipe along the top (with its collars, valves and wheel) and the cable bundles that hang from it
	fillRect(dst, 0, 46, screenW, 12, rgb(0x5a7090))
	fillRect(dst, 0, 46, screenW, 3, rgb(0x8aa4c4))
	fillRect(dst, 0, 55, screenW, 3, rgb(0x2a3a58))
	for x := 40.0; x < screenW; x += 130 {
		fillRect(dst, x, 43, 8, 18, rgb(0x34476e))
		fillRect(dst, x+1, 43, 2, 18, rgb(0x8aa4c4))
	}
	for _, x := range []float64{205, 745} { // valve with a round wheel
		fillRect(dst, x-2, 36, 4, 10, rgb(0x34476e))
		filledEllipse(dst, x, 34, 9, 4, rgb(0xd04030))
		filledEllipse(dst, x, 34, 6, 2, rgb(0xff7060))
	}
	for k, x := range []float64{96, 212, 700, 850} { // cables: bundles of fibres that sway
		sw := math.Sin(tt*0.9+float64(k)*1.7) * 3
		for f := 0; f < 4; f++ {
			col := []uint32{0xe05030, 0x30a0ff, 0xf0c030, 0xd040c0}[(f+k)%4]
			ln := 40 + 16*float64(k%3)
			for y := 0.0; y < ln; y += 2 {
				fillRect(dst, math.Round(x+float64(f)*3+sw*(y/ln)), 58+y, 2, 2, rgb(col))
			}
		}
	}
	// the wall on both sides of the window: stacked screens and switch panels (parallax: far plane)
	for _, px := range []float64{206, 674} {
		fillRect(dst, px, 72, 80, 190, rgb(0x0e1830))
		fillRect(dst, px, 72, 80, 2, rgb(0x4a5f8a))
		for r := 0; r < 3; r++ { // three little screens that scroll
			y := 80 + float64(r)*38
			fillRect(dst, px+6, y, 68, 32, rgb(0x050a14))
			for k := 0; k < 7; k++ {
				v := 0.5 + 0.5*math.Sin(tt*(1+0.4*float64(r))+float64(k)*0.9+px)
				col := []uint32{0x40ffb0, 0x40c0ff, 0xff9030}[r]
				fillRect(dst, px+9, y+4+float64(k)*4, 6+v*50, 2, rgba(col, uint8(120+120*v)))
			}
		}
		for k := 0; k < 8; k++ { // switches and buttons
			on := math.Sin(tt*(1.5+0.3*float64(k))+px) > 0
			c := rgb(0x2a3a58)
			if on {
				c = rgb([]uint32{0x40ff80, 0xff4040, 0xffc030, 0x40c0ff}[k%4])
			}
			fillRect(dst, px+8+float64(k%4)*16, 196+float64(k/4)*16, 8, 8, c)
		}
	}
	// the energy capsules, one blue and one orange, with bubbles that rise (as in the reference of the energy pods)
	for i, cx := range []float64{148, 812} {
		base, glow := uint32(0x3ab0ff), uint32(0x9ae0ff)
		if i == 1 {
			base, glow = 0xff8a20, 0xffd080
		}
		fillRect(dst, cx-30, 96, 60, 8, rgb(0x5a7090))   // cap
		fillRect(dst, cx-30, 316, 60, 14, rgb(0x5a7090)) // foot
		fillRect(dst, cx-30, 316, 60, 3, rgb(0x8aa4c4))
		fillRect(dst, cx-24, 104, 48, 212, rgb(0x08101e))
		fillRect(dst, cx-20, 108, 40, 204, rgba(base, 190))
		filledEllipse(dst, cx, 210, 30, 80, rgba(glow, uint8(20+10*math.Sin(tt*2+float64(i)))))
		fillRect(dst, cx-14, 108, 6, 204, rgba(glow, 60)) // the glint on the glass
		for k := 0; k < 9; k++ {
			age := math.Mod(tt*0.35+jpHash(k, i, 33), 1)
			bx := cx - 14 + jpHash(k, i, 34)*28 + math.Sin(age*9+float64(k))*2
			by := 306 - age*190
			r := 1.5 + 2.5*jpHash(k, i, 35)
			filledEllipse(dst, bx, by, r, r, rgba(0xffffff, uint8(150*(1-age))))
		}
		for _, y := range []float64{150, 220, 280} { // clamps
			fillRect(dst, cx-26, y, 52, 4, rgb(0x34476e))
		}
		// the jets of vapour at the foot
		for k := 0; k < 3; k++ {
			age := math.Mod(tt*0.7+float64(k)/3+float64(i)*0.3, 1)
			filledEllipse(dst, cx+(float64(k)-1)*16, 314-age*28, 4+age*7, 3+age*4, rgba(0xdfe8ff, uint8(90*(1-age))))
		}
	}
	// the airlock hatch the envelope comes through: a round wheel, hazard marks and a warning sign
	fillRect(dst, invHatchX-6, invHatchY-8, 64, 100, rgb(0x34476e))
	fillRect(dst, invHatchX, invHatchY, 52, 84, rgb(0x050912))
	slide := 0.0
	if iv.phase == invArrive {
		slide = clampF(iv.fly/0.5, 0, 1) * (1 - clampF((iv.fly-1.6)/0.5, 0, 1))
	}
	hh := 84 * (1 - slide)
	fillRect(dst, invHatchX, invHatchY, 52, hh, rgb(0x6a7e9c))
	if hh > 40 {
		filledEllipse(dst, invHatchX+26, invHatchY+34, 15, 15, rgb(0x34476e))
		filledEllipse(dst, invHatchX+26, invHatchY+34, 11, 11, rgb(0x8aa4c4))
		a := tt * 0.4
		for k := 0; k < 4; k++ { // the spokes of the wheel
			hfLine(dst, invHatchX+26, invHatchY+34, invHatchX+26+math.Cos(a+float64(k)*math.Pi/2)*14, invHatchY+34+math.Sin(a+float64(k)*math.Pi/2)*14, 2, rgb(0x2a3a58))
		}
	}
	fillRect(dst, invHatchX, invHatchY+hh-4, 52, 4, rgb(0xd8b020))
	// warning sign (a triangle with a bolt, no words) above the hatch
	for r := 0.0; r < 16; r++ {
		fillRect(dst, invHatchX+26-r*0.9, invHatchY-52+r, r*1.8+1, 1, rgb(0xf0c020))
	}
	fillRect(dst, invHatchX+25, invHatchY-46, 3, 8, rgb(0x1a1a22))
	fillRect(dst, invHatchX+25, invHatchY-36, 3, 3, rgb(0x1a1a22))
	// the vent grille (round, like the ones of the reference) and a second warning on the right wall
	filledEllipse(dst, 900, 130, 30, 30, rgb(0x5a7090))
	filledEllipse(dst, 900, 130, 25, 25, rgb(0x08101e))
	for y := -20.0; y <= 20; y += 8 {
		fillRect(dst, 884, 130+y, 32, 3, rgb(0x34476e))
	}
	fan := math.Mod(tt*6, 1) // dust drifting out of the vent
	fillRect(dst, 880+fan*30, 150+fan*4, 3, 2, rgba(0xcfe0ff, uint8(120*(1-fan))))
	for r := 0.0; r < 16; r++ {
		fillRect(dst, 900-r*0.9, 214+r, r*1.8+1, 1, rgb(0xe05030))
	}
	fillRect(dst, 899, 220, 3, 7, rgb(0xfff0e0))
	fillRect(dst, 899, 229, 3, 3, rgb(0xfff0e0))
	// the big window
	fillRect(dst, invWinX-10, invWinY-10, invWinW+20, invWinH+20, rgb(0x6a7e9c))
	fillRect(dst, invWinX-10, invWinY-10, invWinW+20, 3, rgb(0xa8bcd8))
	fillRect(dst, invWinX-6, invWinY-6, invWinW+12, invWinH+12, rgb(0x050912))
	if iv.view == nil {
		iv.view = ebiten.NewImage(invWinW, invWinH)
	}
	g.drawSpaceView(iv.view, tt)
	dst.DrawImage(iv.view, &ebiten.DrawImageOptions{GeoM: geoMTranslate(invWinX, invWinY)})
	fillRect(dst, invWinX+invWinW/2-3, invWinY, 6, invWinH, rgb(0x6a7e9c)) // the window bars
	fillRect(dst, invWinX, invWinY+invWinH/2-3, invWinW, 6, rgb(0x6a7e9c))
	for _, o := range [][2]float64{{-8, -8}, {invWinW + 4, -8}, {-8, invWinH + 4}, {invWinW + 4, invWinH + 4}} {
		fillRect(dst, invWinX+o[0], invWinY+o[1], 4, 4, rgb(0xa8bcd8))
	}
	// the long control console under the window: a long panel of lights, and the two side consoles
	fillRect(dst, 190, 330, 580, 66, rgb(0x1e2a44))
	fillRect(dst, 190, 330, 580, 3, rgb(0x5a7090))
	for k := 0; k < 38; k++ {
		on := math.Sin(tt*(1.5+jpHash(k, 1, 3)*3)+float64(k)) > -0.1
		col := []uint32{0xff5040, 0x40c0ff, 0xffa030, 0xd040c0}[k%4]
		c := rgba(col, 60)
		if on {
			c = rgb(col)
		}
		fillRect(dst, 200+float64(k%19)*30, 342+float64(k/19)*18, 6, 4, c)
	}
	for _, x := range []float64{214, 670} { // screens on the console
		fillRect(dst, x, 352, 76, 36, rgb(0x050a14))
		for k := 0; k < 6; k++ {
			v := 0.5 + 0.5*math.Sin(tt*1.7+float64(k)+x)
			fillRect(dst, x+4, 356+float64(k)*5, 6+v*60, 2, rgba(0x40ffb0, uint8(90+150*v)))
		}
	}
	// the floor: metal grating with red lights along the edge and the hazard stripe
	fillRect(dst, 0, 400, screenW, screenH-400, rgb(0x0c1220))
	for x := 0.0; x < screenW; x += 12 {
		fillRect(dst, x, 412, 1, screenH-412, rgb(0x1e2a44))
	}
	for y := 412.0; y < screenH; y += 12 {
		fillRect(dst, 0, y, screenW, 1, rgb(0x1e2a44))
	}
	fillRect(dst, 0, 400, screenW, 3, rgb(0x5a7090))
	for x := 0.0; x < screenW; x += 32 {
		fillRect(dst, x, 404, 16, 6, rgb(0xd8b020))
		fillRect(dst, x+16, 404, 16, 6, rgb(0x1a1a22))
	}
	for i, x := range []float64{20, 140, 260, 380, 500, 620, 740, 860, 940} {
		on := math.Mod(tt*1.2+float64(i)*0.15, 1.8) < 1.2
		c := rgba(0xff3030, 90)
		if on {
			c = rgb(0xff3030)
			filledEllipse(dst, x, 416, 12, 4, rgba(0xff3030, 36))
		}
		fillRect(dst, x-3, 414, 6, 4, c)
	}
	// cargo: toolboxes, crates with yellow and black stripes and a tank, on the floor at the sides
	for _, c := range [][3]float64{{104, 372, 0}, {850, 366, 1}} {
		x, y := c[0], c[1]
		fillRect(dst, x, y, 36, 28, rgb(0x6a7e9c))
		fillRect(dst, x, y, 36, 3, rgb(0xa8bcd8))
		for k := 0.0; k < 36; k += 12 {
			fillRect(dst, x+k, y+22, 6, 6, rgb(0xd8b020))
			fillRect(dst, x+k+6, y+22, 6, 6, rgb(0x1a1a22))
		}
		fillRect(dst, x+12, y-5, 12, 5, rgb(0x34476e))
		if c[2] == 1 { // a gas tank next to it
			fillRect(dst, x+40, y-12, 18, 40, rgb(0x8aa4c4))
			filledEllipse(dst, x+49, y-12, 9, 5, rgb(0xa8bcd8))
			fillRect(dst, x+40, y+6, 18, 5, rgb(0xd04030))
		}
	}
	// zero-gravity litter: a pen, a food pouch and a spanner drifting and turning slowly (middle plane)
	for k := 0; k < 3; k++ {
		x := 330 + 40*float64(k)*3 + 14*math.Sin(tt*0.5+float64(k)*2)
		y := 292 + 6*float64(k) + 10*math.Cos(tt*0.6+float64(k)*1.3)
		a := tt*0.8 + float64(k)*2.1
		ca, sa := math.Cos(a), math.Sin(a)
		switch k {
		case 0: // pen
			hfLine(dst, x-8*ca, y-8*sa, x+8*ca, y+8*sa, 2, rgb(0xe8e8f0))
			fillRect(dst, math.Round(x+8*ca), math.Round(y+8*sa), 2, 2, rgb(0x3060d0))
		case 1: // pouch of space food
			fillRect(dst, math.Round(x-5), math.Round(y-7), 10, 14, rgb(0xe08030))
			fillRect(dst, math.Round(x-5), math.Round(y-7), 10, 3, rgb(0xa8bcd8))
			fillRect(dst, math.Round(x-3), math.Round(y), 6, 3, rgb(0xfff0c0))
		default: // spanner
			hfLine(dst, x-9*ca, y-9*sa, x+9*ca, y+9*sa, 3, rgb(0xa8bcd8))
			filledEllipse(dst, x+9*ca, y+9*sa, 4, 4, rgb(0xa8bcd8))
		}
	}
	// steam from the big pipe: puffs that rise from the valves
	for k, x := range []float64{205, 745} {
		for j := 0; j < 3; j++ {
			age := math.Mod(tt*0.6+float64(j)/3+float64(k)*0.4, 1)
			filledEllipse(dst, x+math.Sin(age*5+float64(j))*5, 30-age*20, 3+age*6, 2+age*4, rgba(0xdfe8ff, uint8(80*(1-age))))
		}
	}
}

// drawCabinFront: the near plane (parallax), drawn after the envelope and the astronauts, only at the edges so it never
// hides them: the thick pipes at the left and right edge with their bolted collars, and the cables that hang down.
func (g *Game) drawCabinFront(dst *ebiten.Image, e *endState) {
	tt := e.total
	for _, x := range []float64{0, 944} {
		fillRect(dst, x, 28, 16, 372, rgb(0x5a7498))
		fillRect(dst, x+2, 28, 3, 372, rgb(0xb8d0ec))
		fillRect(dst, x+12, 28, 4, 372, rgb(0x1a2640))
		for y := 90.0; y < 400; y += 110 {
			fillRect(dst, x-2*(1-math.Min(1, x/944)), y, 18, 10, rgb(0x2a3a58))
			fillRect(dst, x+(6), y+3, 4, 4, rgb(0xa8bcd8))
		}
	}
	for k, x := range []float64{26, 928} {
		sw := math.Sin(tt*0.8+float64(k)*2) * 3
		for f := 0; f < 3; f++ {
			col := []uint32{0xd040c0, 0x30a0ff, 0xe05030}[(f+k)%3]
			for y := 0.0; y < 120; y += 2 {
				fillRect(dst, math.Round(x+float64(f)*3+sw*(y/120)), 58+y, 2, 2, rgb(col))
			}
		}
	}
}

// drawSpaceView paints what the window shows: stars that twinkle, the Earth, a solar panel and a shooting star.
func (g *Game) drawSpaceView(v *ebiten.Image, tt float64) {
	for y := 0.0; y < invWinH; y += 5 {
		fillRect(v, 0, y, invWinW, 5, mixc(rgb(0x010208), rgb(0x0a1030), y/invWinH))
	}
	for k := 0; k < 70; k++ {
		x, y := math.Floor(jpHash(k, 1, 91)*invWinW), math.Floor(jpHash(k, 2, 91)*invWinH)
		a := 0.45 + 0.55*math.Sin(tt*(1.2+3*jpHash(k, 3, 91))+float64(k)*1.7)
		if a < 0.05 {
			continue
		}
		c := rgba(0xe8f0ff, uint8(255*a))
		if k%5 == 0 {
			c = rgba(0xffe8b0, uint8(255*a))
		}
		fillRect(v, x, y, 2, 2, c)
		if k%9 == 0 { // the bigger ones sparkle in a cross
			fillRect(v, x-3, y, 8, 1, rgba(0xffffff, uint8(160*a)))
			fillRect(v, x, y-3, 1, 8, rgba(0xffffff, uint8(160*a)))
		}
	}
	// the Earth: a big disk rising from the bottom, with continents and clouds that drift
	cx, cy, r := 110.0, 330.0, 215.0
	filledEllipse(v, cx, cy, r+7, r+7, rgba(0x60b0ff, 50)) // the thin air
	filledEllipse(v, cx, cy, r+3, r+3, rgba(0x80c8ff, 90))
	filledEllipse(v, cx, cy, r, r, rgb(0x1c4a9a))
	filledEllipse(v, cx-30, cy-30, r-30, r-30, rgb(0x2460b8))
	for k := 0; k < 9; k++ { // continents and clouds slide across the disk
		u := math.Mod(jpHash(k, 4, 92)*2+tt*0.012+float64(k)*0.19, 2) - 0.5 // -0.5 .. 1.5 across
		bx := cx - r*0.9 + u*r*1.5
		by := cy - r*0.25 - jpHash(k, 5, 92)*r*0.65
		if (bx-cx)*(bx-cx)+(by-cy)*(by-cy) > (r*0.86)*(r*0.86) {
			continue
		}
		w := 14 + 22*jpHash(k, 6, 92)
		col := rgb(0x3a9a50)
		if k%3 == 0 {
			col = rgba(0xf4f8ff, 200)
			w *= 1.4
		}
		filledEllipse(v, bx, by, w, w*0.45, col)
	}
	// the solar panel of the station, with the glint of the sun going over its cells
	px, py := 232.0, 28.0
	fillRect(v, px-2, py+34, 14, 4, rgb(0x8a94aa)) // the arm
	for i := 0; i < 4; i++ {
		fillRect(v, px+10+float64(i)*28, py, 26, 70, rgb(0x14306a))
		for j := 0; j < 5; j++ {
			fillRect(v, px+10+float64(i)*28, py+float64(j)*14, 26, 1, rgb(0x3a60b0))
		}
		fillRect(v, px+10+float64(i)*28, py, 1, 70, rgb(0x3a60b0))
	}
	g2 := math.Mod(tt*0.5, 2.5) // the glint
	fillRect(v, px+10+g2*44, py, 8, 70, rgba(0xffffff, 60))
	// a small ship that crosses the window now and then, and the dish of an antenna at the foot of the window
	if m := math.Mod(tt+5, 15); m < 7 {
		sx, sy := -40+m/7*(invWinW+80), 36+8*math.Sin(m)
		fillRect(v, sx, sy, 34, 8, rgb(0x8aa4c4))
		fillRect(v, sx+8, sy-5, 16, 5, rgb(0xa8bcd8))
		fillRect(v, sx+30, sy+2, 8, 4, rgb(0x6a7e9c))
		fillRect(v, sx+10, sy-3, 4, 2, rgb(0x40c0ff))
		on := math.Mod(tt*2, 1) < 0.5
		if on {
			fillRect(v, sx, sy+3, 2, 2, rgb(0xff8a20))
		}
		fillRect(v, sx-18, sy+2, 16, 4, rgba(0xff8a20, 110)) // the exhaust
	}
	fillRect(v, 300, invWinH-36, 3, 36, rgb(0x6a7e9c)) // antenna mast
	filledEllipse(v, 301, invWinH-38, 18, 8, rgb(0xa8bcd8))
	filledEllipse(v, 301, invWinH-36, 16, 6, rgb(0x34476e))
	fillRect(v, 300, invWinH-52, 3, 14, rgb(0xa8bcd8))
	if math.Mod(tt, 1.2) < 0.6 {
		fillRect(v, 299, invWinH-55, 5, 4, rgb(0xff4040))
	}
	// a shooting star now and then
	if m := math.Mod(tt, 6.5); m < 0.6 {
		u := m / 0.6
		for k := 0; k < 8; k++ {
			a := (1 - float64(k)/8) * (1 - u)
			fillRect(v, 330-u*170+float64(k)*5, 20+u*60-float64(k)*1.5, 3, 2, rgba(0xffffff, uint8(220*a)))
		}
	}
}

// ---- the envelope floating -------------------------------------------------------------------------

// invEnvSprite: the closed envelope (flap down, seal), painted once at full size.
func (g *Game) invEnvSprite(iv *inviteState) *ebiten.Image {
	if iv.env != nil {
		return iv.env
	}
	im := ebiten.NewImage(int(invEnvW), int(invEnvH))
	fillRect(im, 0, 0, invEnvW, invEnvH, rgb(0xe8dcb8))
	fillRect(im, 0, 0, invEnvW, 3, rgb(0xfff6d8))
	fillRect(im, 0, invEnvH-3, invEnvW, 3, rgb(0xb8a878))
	fillRect(im, 0, 0, 3, invEnvH, rgb(0xd8ccA8))
	fillRect(im, invEnvW-3, 0, 3, invEnvH, rgb(0xb8a878))
	g.drawFlap(im, invEnvW/2, 0, invEnvW, invEnvH*0.62, 1, 255)
	g.drawSeal(im, invEnvW/2, invEnvH*0.58, 1)
	iv.env = im
	return im
}

// drawFloatingEnvelope: the envelope, turned and scaled, with its trail, its glints and the sparks of a bounce.
func (g *Game) drawFloatingEnvelope(dst *ebiten.Image, e *endState, iv *inviteState) {
	x, y, rot, sc := invEnvelopeAt(iv)
	f := iv.fly
	if iv.phase == invArrive || iv.phase == invWait {
		// the trail: the places it was at a moment ago
		for k := 10; k >= 1; k-- {
			px, py, _ := invFloatPos(f - float64(k)*0.06)
			if iv.phase == invArrive && f < 1.5 {
				continue
			}
			a := uint8(130 * (1 - float64(k)/11))
			s := 3 + 2*float64(k%2)
			fillRect(dst, math.Round(px), math.Round(py), s, s, rgba(0xfff0b0, a))
		}
		// a spark where it has just hit a wall
		for axis := 0; axis < 2; axis++ {
			spd, l, base := invFloatSpeedX, invRoomX1-invRoomX0, 330.0
			if axis == 1 {
				spd, l, base = invFloatSpeedY, invRoomY1-invRoomY0, 70.0
			}
			u := base + spd*f
			age := math.Mod(u, l) / spd // seconds since the turn
			if f < 1.5 || age > 0.35 {
				continue
			}
			k := age / 0.35
			for i := 0; i < 6; i++ {
				ang := float64(i)*1.05 + float64(axis)
				d := 8 + 26*k
				fillRect(dst, math.Round(x+math.Cos(ang)*d), math.Round(y+math.Sin(ang)*d), 3, 3, rgba(0xfff6c0, uint8(230*(1-k))))
			}
		}
	}
	// the envelope itself
	im := g.invEnvSprite(iv)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-invEnvW/2, -invEnvH/2)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Rotate(rot)
	op.GeoM.Translate(math.Round(x), math.Round(y))
	// a soft glow behind it
	filledEllipse(dst, x, y, 120*sc, 90*sc, rgba(0xfff0b0, uint8(26+14*math.Sin(e.total*3))))
	dst.DrawImage(im, op)
	// glints that circle it
	for k := 0; k < 4; k++ {
		a := e.total*1.6 + float64(k)*math.Pi/2
		gx, gy := x+math.Cos(a)*150*sc, y+math.Sin(a)*105*sc
		pulse := 0.5 + 0.5*math.Sin(e.total*7+float64(k)*2)
		c := rgba(0xffffff, uint8(120+135*pulse))
		fillRect(dst, math.Round(gx)-4, math.Round(gy), 9, 1, c)
		fillRect(dst, math.Round(gx), math.Round(gy)-4, 1, 9, c)
	}
}

// ---- the astronauts --------------------------------------------------------------------------------

// drawAstronauts: two floaters. They look at the envelope, point at it, and get out of its way (or back off when it opens).
func (g *Game) drawAstronauts(dst *ebiten.Image, e *endState, iv *inviteState) {
	g.invAstronauts(iv)
	ex, ey, _, _ := invEnvelopeAt(iv)
	tt := e.total
	base := [2]float64{200, 760}
	for i := 0; i < 2; i++ {
		cs := iv.astro[i]
		if cs == nil {
			continue
		}
		bx := base[i]
		by := 280 + 10*math.Sin(tt*1.1+float64(i)*2.4)
		side := float64(1 - 2*i) // +1 the left one, -1 the right one
		d := math.Hypot(ex-bx, ey-by)
		away := 0.0
		if iv.phase == invOpen { // they back off from the light
			away = 40 * easeOut(iv.t/0.8)
		} else {
			away = 34 * clampF(1-d/300, 0, 1) // the envelope comes close: they drift out of its way
		}
		bx -= side * away
		by += 14 * math.Sin(tt*0.7+float64(i))
		dir := DirRight
		if ex < bx {
			dir = DirLeft
		}
		anim, ph := AnimIdle, 0.0
		switch {
		case iv.phase == invOpen && iv.t > invOpenFly:
			anim, ph = AnimPanic, tt*9 // the light surprises them
		case iv.phase == invOpen:
			anim, ph = AnimPoint, tt*5
		case d < 250:
			anim, ph = AnimPoint, tt*5 // it is right there: look at that
		case i == 1:
			anim, ph = AnimTalk, tt*5
		}
		lean := 0.18*math.Sin(tt*0.9+float64(i)*1.3) + side*0.08
		img, flip := cs.img(anim, dir, ph)
		if img == nil {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		if flip {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(charW, 0)
		}
		op.GeoM.Translate(-charCX, -charH/2)
		op.GeoM.Scale(3, 3)
		op.GeoM.Rotate(lean)
		op.GeoM.Translate(math.Round(bx), math.Round(by))
		dst.DrawImage(img, op)
		// a little puff of air from the suit
		for k := 0; k < 2; k++ {
			age := math.Mod(tt*0.8+float64(k)/2+float64(i)*0.3, 1)
			filledEllipse(dst, bx-side*30-side*age*10, by+30-age*26, 2+age*3, 2+age*3, rgba(0xe8f0ff, uint8(90*(1-age))))
		}
	}
}

// ---- the opening ceremony --------------------------------------------------------------------------

// drawEnvelopeOpening: the envelope in the middle opens: the flap goes up, golden light pours out, the letter
// rises and unfolds into the paper of the letter (k 0..1 at the end, when invRead takes over).
func (g *Game) drawEnvelopeOpening(dst *ebiten.Image, e *endState, iv *inviteState) {
	t := iv.t
	if t < invOpenFly {
		g.drawFloatingEnvelope(dst, e, iv)
		return
	}
	cx, cy := 480.0, 250.0
	w, h := invEnvW, invEnvH
	flap := clampF((t-invOpenFly)/(invOpenFlap-invOpenFly), 0, 1) // 0 shut .. 1 open
	lt := clampF((t-invOpenLetter)/(invOpenLen-invOpenLetter), 0, 1)
	// the light: a glow and rays that turn, from the mouth of the envelope
	lk := easeOut(clampF((t-invOpenFly)/0.9, 0, 1))
	if lt > 0.6 { // it fades as the paper takes the screen
		lk *= 1 - clampF((lt-0.6)/0.4, 0, 1)
	}
	mx, my := cx, cy-h/2+10
	for r := 5; r >= 1; r-- {
		filledEllipse(dst, mx, my, 70*float64(r)*lk, 46*float64(r)*lk, rgba(0xffd860, uint8(22*lk)))
	}
	for i := 0; i < 14; i++ {
		a := -math.Pi/2 + (float64(i)/13-0.5)*2.6 + math.Sin(e.total*0.8)*0.1
		ln := (150 + 120*jpHash(i, 1, 55)) * lk
		hfLine(dst, mx, my, mx+math.Cos(a)*ln, my+math.Sin(a)*ln, 3, rgba(0xfff0a0, uint8(80*lk*(0.5+0.5*math.Sin(e.total*6+float64(i))))))
	}
	// the body of the envelope
	fillRect(dst, cx-w/2+6, cy-h/2+8, w, h, rgba(0x000000, 90))
	fillRect(dst, cx-w/2, cy-h/2, w, h, rgb(0xe8dcb8))
	fillRect(dst, cx-w/2, cy-h/2, w, 3, rgb(0xfff6d8))
	fillRect(dst, cx-w/2, cy+h/2-3, w, 3, rgb(0xb8a878))
	// the letter: first it peeks out, then it rises and grows into the paper
	if lt > 0 || flap >= 1 {
		k := easeOut(lt)
		px := mixf(cx-110, invPX, k)
		py := mixf(cy-40-30*math.Min(1, (t-invOpenFlap)/0.3), invPY, k)
		pw := mixf(220, invPW, k)
		ph := mixf(120, invPH, k)
		dst.DrawImage(iv.paper, scaledTo(iv.paper, px, py, pw, ph))
		a := uint8(255 * (1 - k)) // the front of the envelope hides the foot of the letter while it is small
		fillRect(dst, cx-w/2, cy-h/2+h*0.45, w, h*0.55, rgba(0xdccfa4, a))
	} else {
		fillRect(dst, cx-w/2, cy-h/2+h*0.45, w, h*0.55, rgb(0xdccfa4))
	}
	// the flap goes from shut (pointing down) to open (pointing up)
	g.drawFlap(dst, cx, cy-h/2, w, h*0.62, 1-flap*2, 255-uint8(255*easeOut(lt)))
	if flap < 0.5 { // the seal cracks and flies
		g.drawSeal(dst, cx, cy-h/2+h*0.58, 1)
	}
	// sparkles that rise with the letter
	for i := 0; i < 22; i++ {
		age := math.Mod(e.total*0.9+jpHash(i, 2, 56), 1)
		sx := cx + (jpHash(i, 3, 56)-0.5)*w*0.9
		sy := cy - h/2 - age*190*lk
		c := rgba(0xfff0a0, uint8(220*(1-age)*lk))
		fillRect(dst, math.Round(sx), math.Round(sy), 3, 3, c)
		if i%4 == 0 {
			fillRect(dst, math.Round(sx)-3, math.Round(sy)+1, 9, 1, c)
		}
	}
}

// drawInviteSpace: the picture of the arrival, the wait and the opening.
func (g *Game) drawInviteSpace(dst *ebiten.Image, e *endState, iv *inviteState) {
	g.drawCabin(dst, e, iv)
	switch iv.phase {
	case invArrive, invWait:
		g.drawAstronauts(dst, e, iv)
		g.drawFloatingEnvelope(dst, e, iv)
		a := 0.0
		if iv.phase == invWait || iv.t > invCapAt {
			a = 1
			if iv.phase == invArrive {
				a = clampF((iv.t-invCapAt)/invCapFade, 0, 1)
			}
		}
		if a > 0 { // the line under the picture, on the floor of the cabin
			by, bh, ty := 414.0, 34.0, 8.0
			if g.scene2P() { // the hint of the two players sits right under it (invite.go): a slimmer strip, still below the hazard stripe
				by, ty = 412, 2
			}
			fillRect(dst, 110, by, 740, bh, rgba(0x000000, uint8(170*a)))
			g.drawTextC(dst, invCapTxt[0], 480, by+ty, rgba(0xe8c870, uint8(255*a)), 2)
		}
	case invOpen:
		g.drawAstronauts(dst, e, iv)
		g.drawEnvelopeOpening(dst, e, iv)
		g.drawCabinFront(dst, e)
	}
}

// inviteReadCues: the phrases of the invitation that stay for a fixed time (readtime_test.go): the line of the
// cabin (from the moment it is whole until the envelope can be opened), the line of the end and the balloons of the
// two players. The letter itself stays for ever.
func inviteReadCues() []struct {
	text string
	dur  float64
} {
	out := []struct {
		text string
		dur  float64
	}{
		{invCapTxt[0], invArriveLen - invCapAt - invCapFade},
		{invBoomTxt[0], invBlackAt - invBoomTextAt - invBoomFade},
	}
	for _, d := range invTalks {
		for _, l := range d.l {
			out = append(out, struct {
				text string
				dur  float64
			}{l.s, l.to - l.from})
		}
	}
	return out
}
