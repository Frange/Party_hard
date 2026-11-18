package main

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The second half of the rocket interlude: the close-up of the ticket, and the flight through space with a
// loop, barrel rolls and a somersault until the rocket stuffs itself into the docking port of the station.
// Everything is a pure function of the time t (no randomness, no dependence on the load).
// ---------------------------------------------------------------------------

// the rocket as a sprite: it is drawn on its own canvas at its place on the roof and rotated/scaled from there
const (
	rkSprX0, rkSprY0 = 530, 170 // the region of the canvas that holds the rocket (without the flame's end)
	rkSprW, rkSprH   = 220, 430
	rkSprCX, rkSprCY = 110.0, 168.0 // the centre of the barrel inside that region
	rkFlyScale       = 0.6
)

// the loop: a circle, seen from the front, flown counter-clockwise (up, left, down, right)
const (
	rkLoopCX, rkLoopCY = 455.0, 300.0
	rkLoopR            = 90.0
)

// the docking port of the station and the place of the rocket when it hits it
const (
	rkPortX    = 704.0
	rkPortY    = 290.0
	rkHitX     = 626.0 // the centre of the barrel at the moment of the impact
	rkDockFrom = 470.0 // where the approach starts (x)
)

func rkClamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func rkMix(a, b, u float64) float64 { return a + (b-a)*u }

// rocketPose: the centre of the barrel on the screen, its rotation (radians, clockwise), the horizontal squash of the
// barrel roll (1 = normal, -1 = seen from behind) and its scale, at time t >= rkSpace.
func rocketPose(t float64) (x, y, rot, squash, scale float64) {
	squash, scale = 1, rkFlyScale
	switch {
	case t < rkLoop: // out of the atmosphere: it shrinks and swings to the start of the loop
		u := introEase(rkClamp01((t - rkSpace) / (rkLoop - rkSpace)))
		x, y = rkMix(rkX, rkLoopCX+rkLoopR, u), rkMix(168, rkLoopCY, u)
		scale = rkMix(1, rkFlyScale, u)
	case t < rkRoll: // the loop
		u := rkClamp01((t - rkLoop) / (rkRoll - rkLoop))
		a := -2 * math.Pi * u
		x, y, rot = rkLoopCX+rkLoopR*math.Cos(a), rkLoopCY+rkLoopR*math.Sin(a), a
	case t < rkTumble: // two barrel rolls while it climbs to the right
		u := rkClamp01((t - rkRoll) / (rkTumble - rkRoll))
		e := introEase(u)
		x, y = rkMix(rkLoopCX+rkLoopR, 600, e), rkMix(rkLoopCY, 190, e)
		rot = 0.45 * introEase(rkClamp01(u*4))
		squash = math.Cos(4 * math.Pi * u)
	case t < rkDock: // the somersault: a wild spin that ends nose to the station
		u := rkClamp01((t - rkTumble) / (rkDock - rkTumble))
		e := introEase(u)
		x, y = rkMix(600, rkDockFrom, e), rkMix(190, rkPortY, e)
		rot = rkMix(0.45, 2*math.Pi+math.Pi/2, e)
	case t < rkHit: // the approach: it gets quicker and quicker
		u := rkClamp01((t - rkDock) / (rkHit - rkDock))
		x, y, rot = rkMix(rkDockFrom, rkHitX, u*u), rkPortY, math.Pi/2
	default: // the impact: it wobbles in the port
		k := t - rkHit
		x = rkHitX - 10*math.Exp(-k*5)*math.Cos(k*26)
		y = rkPortY + 3*math.Exp(-k*4)*math.Sin(k*21)
		rot = math.Pi/2 + 0.1*math.Exp(-k*3)*math.Sin(k*24)
	}
	return
}

// rocketStationSlide: how far to the right the station still is (it comes in from the right while the rocket loops).
func rocketStationSlide(t float64) float64 {
	return 700 * (1 - introEase(rkClamp01((t-20.0)/(rkDock-20.0))))
}

// rocketFlightScene draws the free flight: space, stars, planet, rocks, the station, the trail and the rocket.
func (g *Game) rocketFlightScene(dst *ebiten.Image, in *interState) {
	t := in.t
	g.rocketDeepSpace(dst, t)
	sl := rocketStationSlide(t)
	// the little shake of the impact
	ox, oy := 0.0, 0.0
	if t >= rkHit && t < rkHit+0.5 {
		k := 1 - (t-rkHit)/0.5
		ox, oy = math.Sin(t*90)*5*k, math.Cos(t*83)*4*k
	}
	g.rocketStation(dst, in, sl, ox, oy)
	// the trail of smoke and fire behind it
	if t < rkHit {
		for k := 14; k >= 1; k-- {
			tt := t - float64(k)*0.04
			if tt < rkSpace {
				continue
			}
			px, py, pr, _, ps := rocketPose(tt)
			age := float64(k) / 14
			// the tail of the barrel, in the direction opposite to its nose
			tx := px - math.Sin(pr)*(ps*118+age*8)
			ty := py + math.Cos(pr)*(ps*118+age*8)
			r := (5 + age*14) * (0.6 + ps)
			col := rkLerp(0xffb040, 0x9a9ab0, age)
			filledEllipse(dst, tx+ox, ty+oy, r, r*0.9, rgba(col, uint8(170*(1-age))))
		}
	}
	// the rocket itself
	if in.sprite == nil {
		in.sprite = ebiten.NewImage(screenW, 640)
	}
	c := in.sprite
	c.Clear()
	in.noSign = true
	in.fireOff = t >= rkHit
	hx, hy, _ := g.rocketHeroPos(t)
	g.drawRocketBody(c, in, rkX, rkBase, func() {
		g.rocketHero(c, in, c, hx, hy)
		if in.two {
			g.rocketHero2(c, in, 0, 0)
		}
	})
	in.noSign = false
	x, y, rot, sq, sc := rocketPose(t)
	sub := c.SubImage(image.Rect(rkSprX0, rkSprY0, rkSprX0+rkSprW, rkSprY0+rkSprH)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-rkSprCX, -rkSprCY)
	op.GeoM.Scale(sq*sc, sc)
	op.GeoM.Rotate(rot)
	op.GeoM.Translate(math.Round(x+ox), math.Round(y+oy))
	dst.DrawImage(sub, op)
	// the soft glow of the engine (never white: the soft light of the game)
	if t < rkHit {
		g.glowAt(dst, Vec{x - math.Sin(rot)*sc*130, y + math.Cos(rot)*sc*130}, 70*sc+20, rgba(0xff8a30, 90))
	}
	g.rocketImpactFX(dst, in, ox, oy)
}

// rocketDeepSpace: black-blue sky, a ringed planet, big shaped stars and a few rocks that fly by (parallax to the left).
func (g *Game) rocketDeepSpace(dst *ebiten.Image, t float64) {
	for y := 0.0; y < screenH; y += 4 {
		fillRect(dst, 0, y, screenW, 4, mixc(rgb(0x04050f), rgb(0x0c0a24), y/screenH))
	}
	d := t - rkSpace // time in space
	// stars: big, few, with shape; they go by to the left at different speeds
	for i := 0; i < 18; i++ {
		par := 0.25 + jpHash(i, 3, 405)*0.75
		x := math.Mod(jpHash(i, 1, 401)*1300-d*55*par+1300*4, 1300) - 170
		y := 24 + jpHash(i, 2, 403)*470
		r := 5 + jpHash(i, 4, 407)*9
		g.drawStar(dst, x, y, r*(1+0.18*math.Sin(t*3+float64(i))), 1, i)
	}
	// a ringed planet far away, low left, and a small moon
	px := 150 - d*6
	filledEllipse(dst, px, 440, 96, 96, rgb(0xd8905a))
	filledEllipse(dst, px+30, 420, 66, 66, rgb(0xe8a870))
	for i := 0; i < 4; i++ {
		filledEllipse(dst, px+float64(i)*3, 452+float64(i)*14, 84, 9, rgba(0xb8683a, 150))
	}
	filledEllipse(dst, px, 440, 140, 20, rgba(0xf0d8a0, 150))
	filledEllipse(dst, px, 442, 114, 12, rgba(0x14102a, 110))
	mx := 330 - d*12
	filledEllipse(dst, mx, 90, 26, 26, rgb(0xa8a8b8))
	filledEllipse(dst, mx-8, 84, 7, 6, rgb(0x8a8a9c))
	filledEllipse(dst, mx+9, 98, 5, 4, rgb(0x8a8a9c))
	// asteroids that go by quickly, one of them close to the loop
	for i := 0; i < 4; i++ {
		x := math.Mod(1100-d*(150+float64(i)*35)+float64(i)*430+4000, 1500) - 220
		y := 70 + float64(i)*118 + jpHash(i, 9, 411)*30
		rx := 16 + jpHash(i, 5, 409)*18
		filledEllipse(dst, x, y, rx, rx*0.78, rgb(0x6a5e58))
		filledEllipse(dst, x-rx*0.2, y-rx*0.2, rx*0.7, rx*0.5, rgb(0x867870))
		filledEllipse(dst, x+rx*0.3, y+rx*0.1, rx*0.22, rx*0.16, rgb(0x4a4040))
		filledEllipse(dst, x-rx*0.4, y+rx*0.25, rx*0.16, rx*0.12, rgb(0x4a4040))
	}
}

// rocketStation: the space station, from the left face of its docking port to the edge of the screen. sl is how far to
// the right it still is.
func (g *Game) rocketStation(dst *ebiten.Image, in *interState, sl, ox, oy float64) {
	t := in.t
	if sl > 640 {
		return
	}
	X := func(x float64) float64 { return x + sl + ox }
	Y := func(y float64) float64 { return y + oy }
	// the solar panels, above and below, on their struts
	panel := func(y0 float64) {
		fillRect(dst, X(862), Y(math.Min(y0, 250)), 8, math.Abs(y0-250)+2, rgb(0x8a8e9c))
		fillRect(dst, X(776), Y(y0), 180, 8, rgb(0x14141a))
		for r := 0.0; r < 120; r += 4 {
			fillRect(dst, X(778), Y(y0+8+r), 176, 4, mixc(rgb(0x2a5ab0), rgb(0x1a3880), r/120))
		}
		for x := 776.0; x <= 956; x += 30 {
			fillRect(dst, X(x), Y(y0+8), 2, 120, rgb(0x0c1a40))
		}
		for r := 0.0; r <= 120; r += 30 {
			fillRect(dst, X(778), Y(y0+8+r), 176, 2, rgb(0x0c1a40))
		}
		fillRect(dst, X(776), Y(y0+128), 180, 6, rgb(0x14141a))
		fillRect(dst, X(780), Y(y0+10), 40, 2, rgba(0x8ab4f0, 160)) // a glint
	}
	panel(84)
	panel(346)
	// the hull: a long tube, shaded like a cylinder
	for r := 0.0; r < 84; r += 2 {
		u := r / 84
		col := mixc(rgb(0xd8dce8), rgb(0x585c70), u)
		fillRect(dst, X(704), Y(248+r), 460, 2, col)
	}
	fillRect(dst, X(704), Y(246), 460, 3, rgb(0x14141a))
	fillRect(dst, X(704), Y(332), 460, 3, rgb(0x14141a))
	for x := 760.0; x < 1160; x += 70 { // seams with rivets
		fillRect(dst, X(x), Y(249), 3, 83, rgba(0x20202c, 150))
	}
	for x := 790.0; x < 1160; x += 70 { // windows with their lights
		fillRect(dst, X(x), Y(258), 20, 12, rgb(0x14141a))
		fillRect(dst, X(x+2), Y(260), 16, 8, rgb(0xf0d070))
	}
	// the module at the end, a sphere with its dish
	filledEllipse(dst, X(1010), Y(290), 74, 74, rgb(0x585c70))
	filledEllipse(dst, X(1002), Y(282), 66, 66, rgb(0xb8bccc))
	filledEllipse(dst, X(990), Y(268), 34, 30, rgb(0xe0e4ee))
	fillRect(dst, X(1004), Y(190), 4, 30, rgb(0x8a8e9c))
	filledEllipse(dst, X(1006), Y(186), 24, 8, rgb(0xd8dce8))
	// the docking port: a hazard ring, a dark mouth and a light
	filledEllipse(dst, X(rkPortX), Y(rkPortY), 20, 46, rgb(0x14141a))
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		col := rgb(0xe8c030)
		if k%2 == 1 {
			col = rgb(0x14141a)
		}
		fillRect(dst, X(rkPortX+math.Cos(a)*17)-3, Y(rkPortY+math.Sin(a)*41)-3, 7, 7, col)
	}
	filledEllipse(dst, X(rkPortX), Y(rkPortY), 13, 36, rgb(0x04040a))
	// the sign: COMPLETO in blinking red (it is full, and the rocket goes in anyway)
	fillRect(dst, X(720), Y(204), 100, 28, rgb(0x14141a))
	fillRect(dst, X(722), Y(206), 96, 24, rgb(0x3a1010))
	lit := int(t*3)%2 == 0 || t >= rkHit
	col := rgb(0x7a2a2a)
	if lit {
		col = rgb(0xff4a3a)
	}
	g.drawTextC(dst, "COMPLETO", X(770), Y(211), col, 1.5)
	// a porthole with an alien who has been watching the whole thing
	filledEllipse(dst, X(905), Y(300), 24, 24, rgb(0x14141a))
	filledEllipse(dst, X(905), Y(300), 20, 20, rgb(0x203050))
	if t >= rkHit+0.45 {
		wob := math.Sin(t*10) * 2
		filledEllipse(dst, X(905), Y(306), 12, 14, rgb(0x6ad060))
		filledEllipse(dst, X(900), Y(303), 4, 6, rgb(0x04040a))
		filledEllipse(dst, X(911), Y(303), 4, 6, rgb(0x04040a))
		fillRect(dst, X(905)-1, Y(288), 2, 8, rgb(0x6ad060))
		fillRect(dst, X(905)-3+wob, Y(284), 6, 5, rgb(0xff6ad0))
	}
}

// rocketImpactFX: the stars and the word of the impact.
func (g *Game) rocketImpactFX(dst *ebiten.Image, in *interState, ox, oy float64) {
	t := in.t
	if t >= rkLoop && t < rkLoop+1.0 {
		k := 1 + 0.35*math.Exp(-(t-rkLoop)*8)
		g.drawTextC(dst, "¡LOOPING!", 480, 92, rgba(0xffe060, uint8(255*(1-(t-rkLoop)/1.0))), 5*k)
	}
	if t >= rkRoll && t < rkRoll+0.9 {
		k := 1 + 0.35*math.Exp(-(t-rkRoll)*8)
		g.drawTextC(dst, "¡VOLTERETA!", 480, 60, rgba(0x80e8ff, uint8(255*(1-(t-rkRoll)/0.9))), 5*k)
	}
	if t >= rkHit && t < rkHit+1.4 {
		u := (t - rkHit) / 1.4
		k := 1 + 0.5*math.Exp(-(t-rkHit)*8)
		g.drawTextC(dst, "¡PAF!", 480, 110, rgba(0xff6a8a, uint8(255*(1-u*u))), 6*k)
		for i := 0; i < 8; i++ { // stars thrown out of the port
			a := float64(i)*math.Pi/4 + 0.2
			d := 20 + 90*introEase(rkClamp01((t-rkHit)/0.7))
			g.drawStar(dst, rkPortX+ox+math.Cos(a)*d, rkPortY+oy+math.Sin(a)*d, 7*(1-u), 1-u, i)
		}
	}
}

// the lines of the bottom bar during the flight (see rocketCaptionLine for the roof)
func rocketFlightLine(t float64) string {
	switch {
	case t < rkRoll:
		return "Primera regla del espacio: no mirar abajo."
	case t < rkDock:
		return "Sin manos y sin cinturón."
	case t < rkHit:
		return "Atención: aparcamiento a la vista."
	case t < rkFade:
		return "Aparcamiento: nivel experto."
	}
	return ""
}

func (g *Game) rocketFlightCaption(dst *ebiten.Image, in *interState) {
	if line := rocketFlightLine(in.t); line != "" {
		w := g.textW(tr(line), 1.5) + 40
		fillRect(dst, 480-w/2, 478, w, 32, rgba(0x000000, 170))
		g.drawTextC(dst, line, 480, 485, rgb(0xf4f0ff), 1.5)
	}
}

// ---- the close-up of the ticket ------------------------------------------------------------------------

const (
	rkCardX, rkCardY = 300.0, 40.0
	rkCardW, rkCardH = 360.0, 190.0
)

// rocketCardOffset: how far above its place the close-up is (it slides in and out), and whether it is shown.
func rocketCardOffset(t float64) (off float64, show bool) {
	switch {
	case t < rkCard || t > rkPass+0.35:
		return 0, false
	case t < rkCard+0.35:
		return -(1 - introEase((t-rkCard)/0.35)) * 230, true
	case t > rkPass:
		return -introEase((t-rkPass)/0.35) * 230, true
	}
	return 0, true
}

// rocketCard: the close-up. A ticket "1987", a stamp that goes down and PUM: it is valid.
func (g *Game) rocketCard(dst *ebiten.Image, in *interState) {
	t := in.t
	off, ok := rocketCardOffset(t)
	if !ok {
		return
	}
	x, y := rkCardX, rkCardY+off
	if t >= rkPum && t < rkPum+0.4 { // it jumps with the PUM
		y += math.Round(math.Cos((t-rkPum)*70) * 4 * (1 - (t-rkPum)/0.4))
	}
	fillRect(dst, x-4, y-4, rkCardW+8, rkCardH+8, rgb(0x14141a))
	fillRect(dst, x, y, rkCardW, rkCardH, rgb(0xf4ecc8))
	fillRect(dst, x, y+rkCardH-30, rkCardW, 12, rgb(0xe0603a)) // the stripe
	for k := 0.0; k < rkCardW; k += 24 {                       // the perforation
		fillRect(dst, x+k+8, y+rkCardH-8, 8, 4, rgb(0x14141a))
	}
	g.drawTextC(dst, "BILLETE", x+rkCardW/2, y+14, rgb(0x6a5a30), 3)
	g.drawTextC(dst, "1987", x+rkCardW/2, y+48, rgb(0x14141a), 6)
	// the stamp: it comes down from above, hits and goes back up
	if t >= rkStamp {
		var sy float64
		switch {
		case t < rkPum:
			sy = 104 - 114*(1-introEase((t-rkStamp)/(rkPum-rkStamp)))
		case t < rkPum+0.25:
			sy = 104
		default:
			sy = 104 - 114*introEase(rkClamp01((t-rkPum-0.25)/0.35))
		}
		if t < rkPum+0.65 { // the handle and the rubber base
			sx := x + rkCardW/2 - 60
			fillRect(dst, sx+44, y+sy-50, 32, 52, rgb(0x6a3a1a))
			fillRect(dst, sx+44, y+sy-50, 6, 52, rgb(0x9a5a2a))
			fillRect(dst, sx, y+sy, 120, 14, rgb(0x14141a))
			fillRect(dst, sx+2, y+sy+2, 116, 10, rgb(0xb02a2a))
		}
	}
	if t >= rkPum { // the mark of the stamp: a red frame
		a := uint8(255)
		mx, my := x+rkCardW/2-110, y+108
		for _, r := range [][4]float64{{0, 0, 220, 4}, {0, 44, 220, 4}, {0, 0, 4, 48}, {216, 0, 4, 48}} {
			fillRect(dst, mx+r[0], my+r[1], r[2], r[3], rgba(0xc02020, a))
		}
		g.drawTextC(dst, "¡VÁLIDO!", mx+110, my+11, rgba(0xc02020, a), 3.5)
	}
}
