package game

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The third interlude, between the last party before the space station (the COMISARIA) and the space station.
//
// v1.8.x rewrite (about 25 s, one key skips it, fixed times, nothing depends on the load): the hero walks
// along the roof at a constant pace towards the home-made rocket (a barrel with a toilet for a nose), a guard
// asks for a ticket, the hero hands it over (a hand and a ticket are seen), the guard reads "1987", stamps it
// with a PUM that shakes the rocket and lets him through. Countdown 5-4-3-2-1, lift off, and the rocket crosses
// space looping the loop, rolling and tumbling until it stuffs itself into the docking port of the space station
// (interlude_rocket_fly.go). The same rocket as in the credits and the endings (drawRocketBody).
// ---------------------------------------------------------------------------

const interRocket = 3

// the timeline, in seconds (all of them fixed)
const (
	rkScrollEnd = 5.0  // the roof stops going by; the hero keeps walking on his own
	rkGuard     = 5.4  // the guard comes out from behind the rocket
	rkStop      = 6.0  // the hero stops in front of the guard's spot
	rkAsk       = 7.6  // "your ticket, please"
	rkTicket    = 8.6  // he holds the ticket out
	rkLook      = 9.8  // the guard reads it
	rkCard      = 10.0 // the close-up of the ticket
	rkStamp     = 11.5 // the stamp goes up
	rkPum       = 12.0 // PUM
	rkPass      = 12.6 // "have a good trip"
	rkBoard     = 13.4 // he climbs into the toilet
	rkCount0    = 14.6 // 5 4 3 2 1
	rkTick0     = 0.5
	rkLift      = 17.2 // lift off
	rkSpace     = 19.2 // out of the atmosphere: free flight
	rkLoop      = 19.7 // the loop
	rkRoll      = 21.2 // barrel rolls
	rkTumble    = 22.1 // somersault
	rkDock      = 22.9 // the approach to the station
	rkHit       = 23.3 // PAF
	rkFade      = 26.9 // fade to black (the last caption of the flight needs its time)
	rocketLen   = 27.4
)

const (
	rkX    = 640.0 // the rocket, on the roof
	rkBase = interGround + 16
	rkTop  = 150.0 // height of the barrel

	rkWalkV  = 90.0  // px/s of the roof and of the hero's own walk, the same pace all the time
	rkHeroX  = 420.0 // where the hero waits in front of the guard
	rkGuardX = 530.0
)

// rocketDist: how far the hero has walked at time t (constant pace until he stops).
func rocketDist(t float64) float64 { return rkWalkV * math.Min(t, rkStop) }

// rocketScroll: how far the roof has gone by (constant pace, then it stops).
func rocketScroll(t float64) float64 { return rkWalkV * math.Min(t, rkScrollEnd) }

// rocketWorldX: where the rocket is on the screen while the roof scrolls by (it waits at the end of it).
func rocketWorldX(t float64) float64 {
	return rkX + rocketScroll(rkScrollEnd) - rocketScroll(t)
}

// rocketHeight: how far the rocket has risen above its pad, in pixels.
func rocketHeight(t float64) float64 {
	if t < rkLift {
		return 0
	}
	u := t - rkLift
	return 0.5*300*u*u + 20*u
}

// rocketCam: how far the camera has followed it up (the world slides down the screen).
func rocketCam(t float64) float64 { return math.Max(0, rocketHeight(t)-170) }

// ---- music ------------------------------------------------------------------------------------

func rocketFade(t float64) float64 {
	v := math.Min(1, t/2.5)
	if t > rocketLen-3 {
		v *= 1 - introEase((t-(rocketLen-3))/2.6)
	}
	return v
}

func rocketBaseVol(t float64, n int) float64 {
	v := 0.55
	if _, _, a, ok := interMemory(t, n); ok {
		v *= 1 - a
	}
	return v * rocketFade(t)
}

func rocketMemVol(t float64, n int) float64 {
	if _, _, a, ok := interMemory(t, n); ok {
		return 0.6 * a * rocketFade(t)
	}
	return 0
}

// ---- update ------------------------------------------------------------------------------------

func (g *Game) updateRocket(in *interState) {
	if !in.music {
		in.music = true
		g.sceneMusic(sceneRocketN, ambRocket)
		if !g.snd.SceneIsSong("base") {
			g.snd.StartScene("memory", "memory:"+ambMemC, ambientBuilder(ambMemC), "", true)
		}
	}
	g.snd.SetSceneVolume("base", rocketBaseVol(in.t, len(in.bgs)))
	g.snd.SetSceneVolume("memory", rocketMemVol(in.t, len(in.bgs)))
	once := func(key string, at float64, name string) {
		if in.t >= at && !in.did[key] {
			in.did[key] = true
			g.snd.Play(name)
		}
	}
	if in.t < rkStop { // stomps
		if st := int(g.interPhase(in) * 2 / float64(animFrames[AnimWalk])); st != in.step && in.t > 1 {
			in.step = st
			g.snd.Play("thud")
		}
	}
	once("guard", rkAsk, "alert")
	once("ticket", rkTicket+0.6, "ring")
	once("look", rkLook, "spark")
	once("pum", rkPum, "boom")
	once("board", rkBoard, "thud")
	for i := 0; i < 5; i++ {
		once(fmt.Sprint("c0", i), rkCount0+float64(i)*rkTick0, "ring")
	}
	once("lift", rkLift, "boom")
	once("lift2", rkLift+0.25, "boom")
	once("space", rkSpace, "win")
	once("loop", rkLoop, "whoosh")
	once("roll", rkRoll, "whoosh")
	once("tumble", rkTumble, "whoosh")
	once("hit", rkHit, "boom")
	once("hit2", rkHit+0.2, "thud")
	if in.t >= rocketLen {
		g.finishInterlude()
	}
}

// ---- the scene ---------------------------------------------------------------------------------

func (g *Game) drawRocketScene(dst *ebiten.Image, in *interState) {
	if in.canvas == nil {
		in.canvas = ebiten.NewImage(screenW, screenH)
	}
	t := in.t
	if t >= rkSpace { // free flight in space (interlude_rocket_fly.go)
		g.rocketFlightScene(dst, in)
		g.rocketFlightCaption(dst, in)
		g.rocketFadeAndHint(dst, in)
		return
	}
	c := in.canvas
	W := rocketScroll(t)
	cam := rocketCam(t)
	// the space behind everything: it shows when the camera climbs
	if cam > 0 {
		g.rocketSpace(dst, cam, t)
	} else {
		dst.Fill(rgb(0x070a1c))
	}
	c.Fill(rgb(0x070a1c))
	g.interPanel(c, in)
	g.rocketRoof(c, in, W)
	g.interMemoryLabel(c, in) // (over the roof, as over the street of the car one)
	g.rocketActors(c, in)
	// camera: a stomp shake while walking, the PUM, a rumble before the lift off, a hard shake while it takes off
	ox, oy := 0.0, cam
	if t < rkStop && t > 1 {
		k := math.Exp(-math.Mod(g.interPhase(in)*2/float64(animFrames[AnimWalk]), 1) * 7)
		oy += k * 3
		ox = math.Sin(t*50) * k
	}
	if t >= rkPum && t < rkPum+0.45 {
		k := 1 - (t-rkPum)/0.45
		ox += math.Sin(t*90) * 5 * k
		oy += math.Cos(t*80) * 4 * k
	}
	if t > rkCount0+1.5 && t < rkLift+3 {
		k := math.Min(1, (t-rkCount0-1.5)/1.2) * (1 - introEase((t-rkLift-1.5)/1.5))
		ox += math.Sin(t*67) * 2.6 * k
		oy += math.Cos(t*59) * 2.2 * k
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(ox), math.Round(oy))
	dst.DrawImage(c, op)
	if t >= rkLift {
		g.rocketAscend(dst, in, oy)
	}
	g.rocketFlight(dst, in, cam)
	g.rocketCaption(dst, in)
	g.rocketFadeAndHint(dst, in)
}

// rocketFadeAndHint: the fade in at the start, the fade out at the end and the little hint to skip (one key).
func (g *Game) rocketFadeAndHint(dst *ebiten.Image, in *interState) {
	t := in.t
	if t < 1 {
		fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, uint8(255*(1-t))))
	}
	if t > rkFade {
		fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, uint8(255*math.Min(1, (t-rkFade)/(rocketLen-rkFade)))))
	}
	g.murfxInterTip(dst, in) // Murrey's advice about the party this trip goes to (murfx_tips.go)
	g.drawTextC(dst, rocketSkipHint(), 480, 524, rgba(0x8a86a0, 170), 1)
}

// rocketSkipHint: one press skips this interlude (it is long enough to deserve it).
func rocketSkipHint() string {
	return actionHint(actConfirm) + tr(": saltar") + "   " + actionHint(actBack) + tr(": salir")
}

// the roof of the station: the city goes by behind the parapet and the roof scrolls with the walk
func (g *Game) rocketRoof(c *ebiten.Image, in *interState, W float64) {
	fillRect(c, 0, interPanelH, screenW, interGround-interPanelH, rgb(0x0a0e24))
	// water tanks, vents and an aerial of the roof (they move with the roof)
	for k := -1; k < 5; k++ {
		wx := float64(k)*360 - math.Mod(W*0.9, 360) + 60
		switch ((k+int(W*0.9/360))%3 + 3) % 3 {
		case 0: // a water tank on legs
			fillRect(c, wx, interGround-90, 6, 56, rgb(0x2a2a36))
			fillRect(c, wx+54, interGround-90, 6, 56, rgb(0x2a2a36))
			fillRect(c, wx-6, interGround-132, 72, 46, rgb(0x3a3a4c))
			fillRect(c, wx-6, interGround-132, 72, 5, rgb(0x56566c))
			for h := 0; h < 3; h++ {
				fillRect(c, wx-6, interGround-120+float64(h)*14, 72, 2, rgb(0x2a2a3a))
			}
		case 1: // a vent
			fillRect(c, wx+10, interGround-64, 34, 30, rgb(0x4a4a5c))
			fillRect(c, wx+4, interGround-72, 46, 10, rgb(0x5a5a70))
		default: // an aerial
			fillRect(c, wx+26, interGround-150, 4, 116, rgb(0x2a2a36))
			fillRect(c, wx+8, interGround-132, 40, 3, rgb(0x2a2a36))
			fillRect(c, wx+14, interGround-110, 28, 3, rgb(0x2a2a36))
			fillRect(c, wx+23, interGround-156, 10, 6, rgb(0xe03a3a)) // the red light
		}
	}
	// the parapet at the back and the roof
	fillRect(c, 0, interGround-34, screenW, 34, rgb(0x3a3a48))
	fillRect(c, 0, interGround-34, screenW, 5, rgb(0x5a5a6c))
	for x := -math.Mod(W, 110); x < screenW; x += 110 {
		fillRect(c, x, interGround-29, 3, 29, rgb(0x2e2e3a))
	}
	fillRect(c, 0, interGround, screenW, screenH-interGround, rgb(0x26262e))
	fillRect(c, 0, interGround, screenW, 3, rgb(0x3e3e4c))
	for x := -math.Mod(W, 150); x < screenW; x += 150 { // seams of the roofing felt
		fillRect(c, x, interGround+3, 3, screenH-interGround, rgb(0x1c1c24))
	}
	for x := -math.Mod(W, 64); x < screenW; x += 64 { // the safety line along the edge
		fillRect(c, x, interGround+60, 32, 6, rgb(0xe8c030))
		fillRect(c, x+32, interGround+60, 32, 6, rgb(0x14141a))
	}
	// and the leftovers of the parties he has left behind
	for k := 0; k < 30; k++ {
		wx := float64(k)*191 + jpHash(k, 9, 183)*60 - W
		if wx < -20 || wx > screenW+20 {
			continue
		}
		switch k % 3 {
		case 0:
			fillRect(c, wx, interGround+30, 9, 12, rgb(0xd8503a))
		case 1:
			filledEllipse(c, wx, interGround+38, 9, 6, rgb(0xe03a8a))
		default:
			fillRect(c, wx, interGround+28, 4, 14, rgb(0x3aa050))
		}
	}
}

// ---- hero, guard and the rocket ----------------------------------------------------------------------

// rocketHeroPos: where the hero stands, and whether he is already inside the toilet.
func (g *Game) rocketHeroPos(t float64) (x, y float64, inside bool) {
	x, y = interHeroX, interGround+12
	if t > rkScrollEnd { // the roof has stopped: he goes on walking at the same pace on his own
		x = interHeroX + rkWalkV*(math.Min(t, rkStop)-rkScrollEnd)
	}
	if t >= rkBoard {
		u := math.Min(1, (t-rkBoard)/0.9)
		topY := rkBase - 14 - rkTop + 72 // the hero's feet are hidden behind the barrel: he sits in the toilet
		seat := rkX - 4
		if g.inter != nil && g.inter.two {
			seat = rkX - 22 // two seats on the same barrel: the blue one on the left one
		}
		x = rkHeroX + (seat-rkHeroX)*introEase(u)
		y += (topY - (interGround + 12)) * introEase(u)
		y -= math.Sin(math.Pi*u) * 70
		inside = u >= 1
	}
	return
}

func (g *Game) rocketActors(c *ebiten.Image, in *interState) {
	t := in.t
	h := rocketHeight(t)
	rx := rocketWorldX(t) // the roof brings the rocket in from the right; it stops at rkX
	g.rocketPad(c, rx)
	g.rocketSmokeGround(c, t)
	// the guard (behind the rocket when he comes out)
	if t >= rkGuard && t < rkLift+0.5 {
		g.rocketGuard(c, in)
	}
	hx, hy, _ := g.rocketHeroPos(t)
	if t >= rkLift { // see rocketAscend
		return
	}
	heroDraw := func() {
		g.rocketHero(c, in, c, hx, hy-h)
		if in.two {
			g.rocketHero2(c, in, h, 0)
		}
	}
	if t < rkBoard {
		heroDraw()
		g.drawRocketBody(c, in, rx, rkBase-h, nil)
	} else {
		g.drawRocketBody(c, in, rx, rkBase-h, heroDraw)
	}
	if t >= rkTicket-0.2 && t < rkPass+0.5 {
		g.rocketHands(c, in)
	}
}

// rocketAscend draws the rocket once it has left: straight on the screen, rising past the sky.
func (g *Game) rocketAscend(dst *ebiten.Image, in *interState, oy float64) {
	t := in.t
	h := rocketHeight(t)
	hx, hy, _ := g.rocketHeroPos(t)
	by := rkBase - h + oy
	g.drawRocketBody(dst, in, rkX, by, func() {
		g.rocketHero(dst, in, dst, hx, hy-h+oy)
		if in.two {
			g.rocketHero2(dst, in, h, oy)
		}
	})
}

func (g *Game) rocketPad(c *ebiten.Image, rkX float64) {
	by := float64(rkBase)
	fillRect(c, rkX-96, by-6, 192, 14, rgb(0x6a4a2c)) // a pallet
	fillRect(c, rkX-96, by-6, 192, 3, rgb(0x8a6a44))
	for x := rkX - 90; x < rkX+90; x += 30 {
		fillRect(c, x, by-6, 3, 14, rgb(0x3a2a1a))
	}
	fillRect(c, rkX-80, by+8, 28, 12, rgb(0x6a6a74)) // cinder blocks
	fillRect(c, rkX+52, by+8, 28, 12, rgb(0x6a6a74))
	fillRect(c, rkX-80, by+8, 28, 2, rgb(0x8a8a96))
	fillRect(c, rkX+52, by+8, 28, 2, rgb(0x8a8a96))
	// scorch marks, from the earlier attempts
	filledEllipse(c, rkX+10, by-2, 70, 5, rgba(0x14100c, 130))
}

// ---- the rocket itself ---------------------------------------------------------------------------------
// A home-made but properly built rocket: a cylindrical steel-and-red fuselage with a toilet cockpit for a nose,
// rivets, panels, two portholes (a crewman and a pirate flag), copper pipes, a roll of duct tape, gradient fins,
// a nozzle and a layered flame. Every size is an integer; the footprint is rocketBox().

const (
	rkHalfW = 38 // half the width of the fuselage
	rkFinW  = 34 // how far the fins stick out of the fuselage
)

// rocketBox: the bounding box of the rocket body (without flame, sign ropes or sparks) relative to (cx, by).
func rocketBox() (x0, y0, x1, y1 float64) {
	return -(rkHalfW + rkFinW), -(14 + rkTop + 100), rkHalfW + rkFinW + 8, 0
}

// rkShade: the 4 tones of a cylinder, from its left edge (u=0) to its right edge (u=1): light spot on the left.
func rkShade(u float64, tones [4]uint32) uint32 {
	switch {
	case u < 0.08:
		return tones[1]
	case u < 0.26:
		return tones[0] // the highlight
	case u < 0.58:
		return tones[1]
	case u < 0.84:
		return tones[2]
	}
	return tones[3]
}

// rkLerp: mix two colours (t=0 -> a, t=1 -> b).
func rkLerp(a, b uint32, t float64) uint32 {
	f := func(s uint) float64 { return float64((a >> s) & 255) }
	h := func(s uint) float64 { return float64((b >> s) & 255) }
	m := func(s uint) uint32 { return uint32(math.Round(f(s)+(h(s)-f(s))*t)) & 255 }
	return m(16)<<16 | m(8)<<8 | m(0)
}

// rkFlameDrop: a teardrop of flame hanging from (cx, y): width w at the top, length l downwards.
func rkFlameDrop(c *ebiten.Image, cx, y, w, l float64, col color.RGBA) {
	for r := 0.0; r < l; r++ {
		u := r / l
		hw := w * math.Sin(math.Min(1, u*3.2)*math.Pi/2) * (1 - u*u)
		fillRect(c, cx-hw, y+r, 2*hw, 1, col)
	}
}

func (g *Game) drawRocketBody(c *ebiten.Image, in *interState, cx, by float64, hero func()) {
	t := in.t
	x0, y0 := cx-38, by-14-rkTop
	rumble := 0.0
	if t > rkCount0+1.5 && t < rkLift {
		rumble = math.Round(math.Sin(t*70) * 1.5)
	}
	if t >= rkPum && t < rkPum+0.4 { // the PUM of the stamp makes it jump
		rumble = math.Round(math.Sin((t-rkPum)*40) * 3)
	}
	cx += rumble
	x0 += rumble
	ink := rgb(0x14141a)
	// the flame: smoke, outer orange, orange, yellow and a white-hot core, flickering
	fire := 0.0
	switch {
	case t >= rkLift:
		fire = math.Min(1, (t-rkLift)/0.4)
	case t >= rkCount0+2.0: // the fuses are burning
		fire = 0.18 + 0.1*math.Sin(t*40)
	}
	if in.fireOff {
		fire = 0
	}
	if fire > 0 {
		fl := func(k float64) float64 { return math.Sin(t*47+k*1.9)*2.2*fire + math.Sin(t*23+k)*1.5*fire }
		rkFlameDrop(c, cx+fl(0)*0.4, by-8, 40*fire+4, 120*fire, rgba(0xc8c8d8, 70)) // smoky halo
		rkFlameDrop(c, cx+fl(1), by-8, 34*fire+2, 104*fire, rgb(0xe0381a))
		rkFlameDrop(c, cx+fl(2), by-8, 28*fire+2, 88*fire, rgb(0xff6a1c))
		rkFlameDrop(c, cx+fl(3), by-8, 21*fire+1, 70*fire, rgb(0xffa030))
		rkFlameDrop(c, cx+fl(4), by-8, 14*fire+1, 52*fire, rgb(0xffd860))
		rkFlameDrop(c, cx+fl(5)*0.5, by-8, 8*fire+1, 34*fire, rgb(0xffffe8))
		if t >= rkLift { // sparks flying out of the engine
			for i := 0; i < 8; i++ {
				k := float64(i)
				sy := by + 20 + math.Mod(t*140+k*37, 90)
				sx := cx + math.Sin(k*2.4+t*3)*(14+k*2)
				fillRect(c, sx, sy, 3, 3, rgb(0xffc040))
			}
		}
	}
	// the fins: cardboard-and-tin, each row a little darker towards the tip, with a dark outline and a bent edge
	for r := 0.0; r < 54; r++ {
		w := rkFinW * (r / 54)
		col := rkLerp(0xd8b070, 0x8a6236, r/54)
		fillRect(c, x0-w, by-70+r, w+1, 1, rgb(col))
		fillRect(c, x0+76-1, by-70+r, w+2, 1, rgb(col))
		fillRect(c, x0-w, by-70+r, 2, 1, ink)
		fillRect(c, x0+76+w-1, by-70+r, 2, 1, ink)
		if int(r)%9 == 4 { // the folds
			fillRect(c, x0-w+2, by-70+r, w*0.7, 1, rgba(0x000000, 60))
			fillRect(c, x0+78, by-70+r, w*0.7, 1, rgba(0x000000, 60))
		}
	}
	fillRect(c, x0-rkFinW, by-16, rkFinW+1, 2, ink)
	fillRect(c, x0+75, by-16, rkFinW+2, 2, ink)
	// the tank of the toilet, behind the bowl: white porcelain with a shadow side and a shine
	fillRect(c, cx+13, y0-81, 40, 56, ink)
	fillRect(c, cx+14, y0-80, 38, 54, rgb(0xe6e6ee))
	fillRect(c, cx+14, y0-80, 7, 54, rgb(0xfafaff))
	fillRect(c, cx+42, y0-80, 10, 54, rgb(0xb4b4c8))
	fillRect(c, cx+14, y0-80, 38, 6, rgb(0xc8c8d8))
	fillRect(c, cx+14, y0-26, 38, 4, rgb(0xaaaabc))
	fillRect(c, cx+52, y0-72, 8, 4, rgb(0x8a8a9c)) // the flush handle
	fillRect(c, cx+58, y0-74, 3, 8, rgb(0xb4b4c8))
	// the fuselage (drawn again below the bowl after the hero, so that it covers his legs)
	steel := [4]uint32{0xc4c8d4, 0x9094a4, 0x686c7c, 0x464a58}
	red := [4]uint32{0xe2705a, 0xc2432e, 0x9a3020, 0x6a1e14}
	fuselage := func(from float64) {
		row := func(ry, h float64, tones [4]uint32) { // one horizontal band of the cylinder
			if ry+h <= from {
				return
			}
			if ry < from {
				h -= from - ry
				ry = from
			}
			for u := 0.0; u < 76; u += 2 {
				fillRect(c, x0+u, y0+ry, 2, h, rgb(rkShade(u/76, tones)))
			}
		}
		row(0, rkTop, red)
		for _, hy := range []float64{14, 66, 118} { // steel hoops with their rivets
			row(hy, 6, steel)
			if hy+1 > from {
				fillRect(c, x0, y0+hy, 76, 1, rgb(0xdfe2ec))
				fillRect(c, x0, y0+hy+5, 76, 1, rgb(0x2c2e3a))
				for u := 5.0; u < 76; u += 11 {
					fillRect(c, x0+u, y0+hy+2, 2, 2, rgb(0xe8eaf2))
				}
			}
		}
		for _, py := range []float64{34, 88} { // panel seams with rivets
			if py > from {
				fillRect(c, x0, y0+py, 76, 1, rgba(0x2a0c08, 150))
				for u := 8.0; u < 76; u += 20 {
					fillRect(c, x0+u, y0+py+2, 2, 2, rgb(0xf0a090))
				}
			}
		}
		if 20 > from { // the rust streaks and a patch of duct tape
			fillRect(c, x0+16, y0+22, 3, 10, rgb(0x5a1a10))
			fillRect(c, x0+46, y0+40, 2, 14, rgb(0x5a1a10))
			fillRect(c, x0+20, y0+22, 22, 7, rgb(0x8a8e98))
			fillRect(c, x0+20, y0+22, 22, 1, rgb(0xc4c8d4))
			fillRect(c, x0+30, y0+16, 7, 22, rgb(0x7a7e88))
			fillRect(c, x0+30, y0+16, 7, 1, rgb(0xb0b4c0))
		}
		fillRect(c, x0, y0+from, 2, rkTop-from, ink) // the outline
		fillRect(c, x0+74, y0+from, 2, rkTop-from, ink)
		// the copper pipe that goes up the right side, with a valve
		if 60 > from {
			fillRect(c, x0+66, y0+from+0, 3, rkTop-from, rgb(0xb8703a))
			fillRect(c, x0+66, y0+from, 1, rkTop-from, rgb(0xe8a060))
			fillRect(c, x0+64, y0+110, 7, 5, rgb(0xd04a2a))
		}
	}
	fuselage(0)
	// the bowl: the back of the rim, the hole, the hero inside, the front lip
	filledEllipse(c, cx, y0-6, 46, 20, rgb(0xd4d4e0))
	filledEllipse(c, cx, y0-6, 45, 19, rgb(0xf2f2f6))
	filledEllipse(c, cx, y0-8, 33, 12, rgb(0x2a2a3a))
	if hero != nil {
		hero()
	}
	filledEllipse(c, cx, y0+2, 46, 12, rgb(0xb4b4c8))
	filledEllipse(c, cx, y0+1, 46, 11, rgb(0xf2f2f6))
	filledEllipse(c, cx, y0+4, 40, 8, rgb(0xd4d4e0))
	fillRect(c, cx-34, y0-4, 14, 2, rgb(0xffffff)) // shine on the rim
	if hero != nil {
		fuselage(16)
	}
	// the portholes: a crewman looking out, and a pirate flag
	port := func(px, py float64, pirate bool) {
		filledEllipse(c, px, py, 12, 12, ink)
		filledEllipse(c, px, py, 11, 11, rgb(0xc8a040)) // brass frame
		filledEllipse(c, px, py, 8, 8, rgb(0x6a4a14))
		filledEllipse(c, px, py, 7, 7, rgb(0x8ad4f0)) // glass
		if pirate {
			fillRect(c, px-7, py-7, 14, 14, rgb(0x14141a))
			filledEllipse(c, px, py-1, 3, 3, rgb(0xf0f0f0)) // skull and bones
			fillRect(c, px-2, py+2, 4, 2, rgb(0xf0f0f0))
			fillRect(c, px-2, py-2, 1, 1, ink)
			fillRect(c, px+1, py-2, 1, 1, ink)
			fillRect(c, px-6, py+4, 12, 1, rgb(0xf0f0f0))
		} else {
			filledEllipse(c, px, py+1, 4, 4, rgb(0xf0c090)) // a face
			fillRect(c, px-2, py, 1, 2, ink)
			fillRect(c, px+1, py, 1, 2, ink)
		}
		fillRect(c, px-5, py-6, 3, 1, rgba(0xffffff, 200)) // glint
		fillRect(c, px-6, py-5, 1, 2, rgba(0xffffff, 200))
		ringAt(c, px, py, 11, 1, rgb(0xf0d070))
	}
	port(cx-22, by-98, false)
	port(cx+22, by-98, true)
	// the firecrackers of the engine, tied to the fuselage with a string: each one a shaded cylinder
	for i, off := range []float64{-30, -12, 6, 24} {
		for u := 0.0; u < 14; u += 2 {
			fillRect(c, cx+off+u, by-76, 2, 60, rgb(rkShade(u/14, [4]uint32{0xf06a5a, 0xd02a2a, 0xa01c1c, 0x701212})))
		}
		fillRect(c, cx+off, by-76, 14, 5, ink)
		fillRect(c, cx+off, by-52, 14, 8, rgb(0xf0e8d0))
		fillRect(c, cx+off+9, by-52, 5, 8, rgb(0xc8c0a4))
		fillRect(c, cx+off, by-16, 14, 1, ink)
		fillRect(c, cx+off+6, by-84, 2, 9, ink) // the fuse
		if !in.fireOff && t > rkCount0-1 && t < rkLift {
			// the spark on the fuse
			if int(t*20+float64(i))%2 == 0 {
				fillRect(c, cx+off+4, by-90, 6, 6, rgb(0xffd040))
				fillRect(c, cx+off+6, by-92, 2, 10, rgb(0xfff4b0))
			}
		}
	}
	fillRect(c, cx-34, by-60, 66, 4, rgb(0x4a3a20)) // the string
	fillRect(c, cx-34, by-60, 66, 1, rgb(0x8a7a4a))
	// the nozzle: a bell with a rim, below the firecrackers
	for r := 0.0; r < 14; r++ {
		hw := 22 + r*0.9
		fillRect(c, cx-hw, by-18+r, 2*hw, 1, rgb(rkLerp(0x8a8e9c, 0x3c3e4a, r/14)))
		fillRect(c, cx-hw, by-18+r, 2, 1, ink)
		fillRect(c, cx+hw-2, by-18+r, 2, 1, ink)
	}
	fillRect(c, cx-35, by-4, 70, 3, rgb(0x6a6e7c))
	fillRect(c, cx-35, by-4, 70, 1, rgb(0xc4c8d4))
	fillRect(c, cx-35, by-1, 70, 1, ink)
	// the sign, hung from two ropes
	fillRect(c, cx-68, by-142, 136, 34, ink)
	fillRect(c, cx-66, by-140, 132, 30, rgb(0xe8c030))
	fillRect(c, cx-66, by-140, 132, 3, rgb(0xf8e070))
	fillRect(c, cx-66, by-113, 132, 3, rgb(0xb08a1c))
	if in.noSign { // in flight the sign is only drawn (text on a scaled and rotated sprite would blur)
		for i := 0.0; i < 2; i++ {
			fillRect(c, cx-44, by-136+i*11, 88, 5, rgb(0x1c1408))
		}
	} else {
		g.drawTextC(c, "CORREOS", cx, by-137, rgb(0x1c1408), 1.0)
		g.drawTextC(c, "ESPACIALES", cx, by-126, rgb(0x1c1408), 1.0)
	}
	fillRect(c, cx-70, by-130, 4, 4, ink) // the ropes
	fillRect(c, cx+66, by-130, 4, 4, ink)
	if fire > 0.5 && !in.noSign { // steam clouds around the pad at the lift off
		for i := 0; i < 6; i++ {
			k := float64(i)
			px := cx + (k-2.5)*30 + math.Sin(t*5+k)*4
			filledEllipse(c, px, by-2+math.Sin(k*3)*3, 18+math.Mod(k*5, 9), 9, rgba(0xe8e8f4, 150))
		}
	}
}

// rocketStride: the walking phase after a distance d walked at the constant pace (the same law as the other interludes).
func rocketStride(d float64) float64 {
	sp := 30.0
	return d / interScale * stridePhase(sp) / sp
}

// rocketHeroAnim: the pose of the hero at time t (also for the flight, where he is sitting in the toilet).
func rocketHeroAnim(t float64) (anim int, ph float64, dir Dir) {
	anim, ph, dir = AnimIdle, 0, DirRight
	switch {
	case t < rkStop:
		anim, ph = AnimWalk, rocketStride(rocketDist(t))
	case t >= rkTicket-0.35 && t < rkTicket+1.0: // the arm goes out with the ticket
		anim, ph = AnimPoint, (t-rkTicket)*6
	case t >= rkBoard && t < rkBoard+0.9:
		anim, ph = AnimWalk, t*10 // the hop
	case t >= rkBoard+0.9 && t < rkLift:
		anim, ph, dir = AnimIdle, 0, DirDown // sitting in the bowl, facing us
	case t >= rkLift && t < rkLoop:
		anim, ph, dir = AnimCheer, t*8, DirDown
	case t >= rkLoop && t < rkRoll, t >= rkTumble && t < rkHit:
		anim, ph, dir = AnimPanic, t*9, DirDown
	case t >= rkRoll && t < rkTumble:
		anim, ph, dir = AnimCheer, t*8, DirDown
	case t >= rkHit:
		anim, ph, dir = AnimIdle, 0, DirDown
		if t >= rkHit+0.6 {
			anim, ph = AnimWave, t*8
		}
	}
	return
}

// the hero, at 4x, in the pose it needs: his real skin (the one of the wardrobe), without the knife of the other interludes
func (g *Game) rocketHero(c *ebiten.Image, in *interState, _ *ebiten.Image, hx, hy float64) {
	t := in.t
	cs := in.hero
	if cs == nil {
		cs = g.as.playerCS
	}
	if cs == nil {
		return
	}
	anim, ph, dir := rocketHeroAnim(t)
	img, flip := cs.img(anim, dir, ph)
	if img == nil {
		return
	}
	bob := 0.0
	if t < rkStop {
		bob = -math.Abs(math.Sin(ph*math.Pi*2/float64(animFrames[AnimWalk]))) * 5
	}
	if t >= rkLook && t < rkPum-0.2 { // he taps his foot, waiting
		bob = -math.Abs(math.Sin(t*6)) * 1.5
	}
	fillShadow(c, hx, hy)
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Scale(interScale, interScale)
	if t < rkStop {
		op.GeoM.Rotate(0.07)
	}
	op.GeoM.Translate(math.Round(hx), math.Round(hy+bob))
	c.DrawImage(img, op)
	if t < rkScrollEnd-0.8 && t > 0.6 {
		g.interAnger(c, hx, hy+bob, t)
	}
}

// rocketGuardPos: where the guard stands, in what pose, and which way he looks (true: to the left, to the hero).
func rocketGuardPos(t float64) (x float64, anim int, ph float64, left bool) {
	x, anim, ph, left = rkGuardX, AnimIdle, 0, true
	if t < rkGuard+1.4 { // he comes out from behind the rocket
		u := (t - rkGuard) / 1.4
		x = rkX - (rkX-rkGuardX)*u
		anim, ph = AnimWalk, rocketStride(80*(t-rkGuard))
	}
	switch {
	case t >= rkStamp && t < rkPum+0.35: // he stamps
		anim, ph = AnimPunch, (t-rkStamp)*5
	case t >= rkLook && t < rkStamp: // he reads the ticket with his nose
		anim = AnimTalk
		ph = t * 3
	case t >= rkAsk && t < rkTicket:
		anim, ph = AnimTalk, t*5
	case t >= rkPass && t < rkPass+1.2:
		anim, ph = AnimTalk, t*5
	}
	return
}

// the station guard that wants to see a ticket
func (g *Game) rocketGuard(c *ebiten.Image, in *interState) {
	t := in.t
	if in.guard == nil {
		sp := guardSpec(rand.New(rand.NewSource(77)))
		in.guard = newCharSet(&sp)
	}
	x, anim, ph, left := rocketGuardPos(t)
	img, flip := in.guard.img(anim, DirRight, ph)
	if img == nil {
		return
	}
	f := flip
	if left { // he comes from the right and looks at the hero on his left
		f = !flip
	}
	op := &ebiten.DrawImageOptions{}
	if f {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Scale(interScale, interScale)
	y := interGround + 14.0
	fillShadow(c, x, y)
	op.GeoM.Translate(math.Round(x), math.Round(y))
	c.DrawImage(img, op)
	in.guardX = x
}

// rocketHandsAt: the two hands (hero and guard) and where the ticket is, at time t. The hero's hand goes out, the
// guard's hand comes to meet it, they swap the ticket and the guard takes it up to his nose.
func rocketHandsAt(t float64) (hx, hy, gx, gy, tx, ty float64, show bool) {
	hero := rkHeroX
	base := interGround + 12.0
	h0x, h0y := hero+26, base-64
	h1x, h1y := hero+62, base-74
	g0x, g0y := rkGuardX-20, base-60
	g1x, g1y := rkGuardX-52, base-76
	gUpX, gUpY := rkGuardX-34, base-110
	u := (t - rkTicket) / 1.0 // the hand goes out
	switch {
	case t < rkTicket-0.2 || t > rkPass+0.5:
		return
	case u < 0:
		e := introEase((t - (rkTicket - 0.2)) / 0.2)
		hx, hy = h0x, h0y
		tx, ty = h0x+6, h0y-4*e
		gx, gy = g0x, g0y
	case u < 0.5:
		e := introEase(u / 0.5)
		hx, hy = h0x+(h1x-h0x)*e, h0y+(h1y-h0y)*e
		gx, gy = g0x+(g1x-g0x)*e, g0y+(g1y-g0y)*e
		tx, ty = hx+6, hy-4
	case u < 1.0: // the swap and the ticket goes up with the guard
		e := introEase((u - 0.5) / 0.5)
		hx, hy = h1x+(h0x-h1x)*e, h1y+(h0y-h1y)*e
		gx, gy = g1x+(gUpX-g1x)*e, g1y+(gUpY-g1y)*e
		tx, ty = gx-6, gy-4
	default:
		gx, gy = gUpX, gUpY
		hx, hy = h0x-12, h0y+40 // the hero's hand goes back down
		tx, ty = gx-6, gy-4
	}
	if t >= rkStamp-0.3 && t < rkPum { // the guard lifts it for the stamp
		ty -= 4
	}
	show = true
	return
}

// rocketHands draws the hands and the ticket on the roof (the close-up is rocketCardOverlay).
func (g *Game) rocketHands(c *ebiten.Image, in *interState) {
	t := in.t
	hx, hy, gx, gy, tx, ty, ok := rocketHandsAt(t)
	if !ok {
		return
	}
	hand := func(x, y float64) {
		fillRect(c, x-7, y-6, 14, 12, rgb(0x14141a))
		fillRect(c, x-6, y-5, 12, 10, rgb(0xf0c090))
		fillRect(c, x-6, y+2, 12, 3, rgb(0xd8a070))
	}
	if t < rkTicket+1.0 || t > rkPass-0.2 {
		hand(hx, hy)
	}
	hand(gx, gy)
	if t < rkCard+3 { // the ticket: cream with a coloured stripe and a notch
		fillRect(c, tx-15, ty-12, 30, 16, rgb(0x14141a))
		fillRect(c, tx-14, ty-11, 28, 14, rgb(0xf4ecc8))
		fillRect(c, tx-14, ty-6, 28, 4, rgb(0xe0603a))
		fillRect(c, tx-12, ty-10, 8, 2, rgb(0x6a5a30))
	}
}

// the smoke of the failed ignition and of the lift off, along the roof
func (g *Game) rocketSmokeGround(c *ebiten.Image, t float64) {
	by := float64(rkBase)
	add := func(t0, dur float64, n int, big float64) {
		if t < t0 || t > t0+dur {
			return
		}
		u := (t - t0) / dur
		for i := 0; i < n; i++ {
			side := -1.0
			if i%2 == 0 {
				side = 1
			}
			r := (10 + jpHash(i, 3, 301)*16) * (0.5 + u*big)
			px := rkX + side*(20+u*(60+jpHash(i, 5, 303)*90)*big)
			py := by + 4 - u*(10+jpHash(i, 7, 305)*30) - float64(i%3)*3
			filledEllipse(c, px, py, r*1.3, r, rgba(0xb4b4c4, uint8(190*(1-u))))
		}
	}
	add(rkPum, 0.9, 6, 0.6)        // the dust of the stamp
	add(rkLift, 3.5, 20, 2.2)      // the take off
	add(rkCount0+2.0, 0.9, 5, 0.5) // the fuses
}

// the sky above: from the night of the city to the black of space, with a few big stars of real shape
func (g *Game) rocketSpace(dst *ebiten.Image, cam, t float64) {
	for y := 0.0; y < screenH; y += 4 {
		alt := cam + (screenH - y) // how high above the roof this row is
		k := math.Max(0, math.Min(1, (alt-200)/1500))
		fillRect(dst, 0, y, screenW, 4, mixc(rgb(0x070a1c), rgb(0x02030a), k))
	}
	// a planet with a ring, far above
	pa := 1900.0
	py := screenH - (pa - cam*0.55)
	if py > -140 && py < screenH+140 {
		filledEllipse(dst, 760, py, 80, 80, rgb(0xd8905a))
		filledEllipse(dst, 790, py-12, 60, 60, rgb(0xe8a870))
		for i := 0; i < 4; i++ {
			filledEllipse(dst, 760+float64(i)*3, py+10+float64(i)*14, 70, 10, rgba(0xb8683a, 150))
		}
		filledEllipse(dst, 760, py, 118, 18, rgba(0xf0d8a0, 180))
		filledEllipse(dst, 760, py+2, 96, 11, rgba(0x14102a, 120))
	}
	// stars: few, big, with shape and a clear movement downwards (they rise past us)
	for i := 0; i < 16; i++ {
		x := 40 + jpHash(i, 1, 401)*880
		wy := 650 + jpHash(i, 2, 403)*3200
		par := 0.45 + jpHash(i, 3, 405)*0.4
		sy := screenH - (wy - cam*par)
		if sy < -40 || sy > screenH+40 || wy < cam*par+screenH*0.15 && false {
			continue
		}
		alt := cam + (screenH - sy)
		vis := math.Min(1, math.Max(0, (alt-420)/500))
		if vis <= 0 {
			continue
		}
		r := 7 + jpHash(i, 4, 407)*11
		pulse := 1 + 0.18*math.Sin(t*3+float64(i))
		g.drawStar(dst, x, sy, r*pulse, vis, i)
	}
}

// drawStar paints a four pointed star with a soft glow
func (g *Game) drawStar(dst *ebiten.Image, x, y, r, a float64, i int) {
	cols := []uint32{0xfff4b0, 0xbfe0ff, 0xffd0e8, 0xd8ffd0}
	col := cols[i%len(cols)]
	filledEllipse(dst, x, y, r*1.7, r*1.7, rgba(col, uint8(34*a)))
	filledEllipse(dst, x, y, r*1.05, r*1.05, rgba(col, uint8(50*a)))
	for k := 0.0; k <= r; k++ { // the four points: tall narrow diamonds
		w := math.Max(1, (r-k)/r*r*0.28)
		fillRect(dst, x-w, y-k, w*2, 1, rgba(col, uint8(255*a)))
		fillRect(dst, x-w, y+k, w*2, 1, rgba(col, uint8(255*a)))
		fillRect(dst, x-k, y-w, 1, w*2, rgba(col, uint8(255*a)))
		fillRect(dst, x+k, y-w, 1, w*2, rgba(col, uint8(255*a)))
	}
	fillRect(dst, x-r*0.28, y-r*0.28, r*0.56, r*0.56, rgba(0xffffff, uint8(255*a)))
}

// what flies: the rocket itself once the camera follows it, over the space (the world was drawn shifted)
func (g *Game) rocketFlight(dst *ebiten.Image, in *interState, cam float64) {
	t := in.t
	if t < rkLift+0.001 || cam <= 0 {
		return
	}
	// a trail of smoke and sparks behind it, in the sky
	h := rocketHeight(t)
	sy := rkBase - h + cam // where it is on the screen
	for i := 0; i < 16; i++ {
		age := float64(i) / 16
		py := sy + 10 + age*260
		r := 14 + age*22
		a := uint8(150 * (1 - age))
		filledEllipse(dst, rkX+math.Sin(t*30+float64(i)*2)*6*age, py, r, r*0.9, rgba(0xc8c8d8, a))
	}
}

// ---- captions and speech -------------------------------------------------------------------------------

// rocketCaps: the bottom bar of the roof, each until second `to` of the clock (rateInterRkt, readtime.go).
var rocketCaps = []struct {
	to   float64
	text string
}{
	{1.5, ""},
	{rkGuard, "Un cohete casero, todo hay que decirlo."},
	{rkAsk, "Hay cola. Es decir, un guardia."},
	{9.5, "Se necesita billete."},
	{11.1, "Un billete con solera."},
	{12.7, "Sellado con ganas."},
	{14.9, "Combustible: petardos. Piloto: cabreado."},
	{rkLift, "Cuenta atrás..."},
	{rkSpace, "¡¡Todos a sus puestos!!"},
}

// rocketCaptionLine: the line at the bottom for time t ("" when there is none).
func rocketCaptionLine(t float64) string {
	for _, c := range rocketCaps {
		if t < c.to {
			return c.text
		}
	}
	return ""
}

// rocketCaptionShown: the caption of the roof's bar once the balloons are taken out (animCap).
func rocketCaptionShown(t float64, two bool) string {
	if two {
		return animCap(t, rkSpace, rktTwoClock, rocketCaptionLine, func(x float64) bool { return slotOn(rocketTwoSays(), x) })
	}
	return animCap(t, rkSpace, twoClock{base: rateInterRkt}, rocketCaptionLine, func(x float64) bool { return slotOn(rocketSays, x) })
}

func (g *Game) rocketCaption(dst *ebiten.Image, in *interState) {
	t := in.t
	if line := rocketCaptionShown(t, in.two); line != "" {
		animNote("caption", line)
		w := g.textW(tr(line), 1.5) + 40
		fillRect(dst, 480-w/2, 478, w, 32, rgba(0x000000, 170))
		g.drawTextC(dst, line, 480, 485, rgb(0xf4f0ff), 1.5)
	}
	cam := rocketCam(t)
	// the countdown, big, over the sky
	if t >= rkCount0 && t < rkLift {
		i := int((t - rkCount0) / rkTick0)
		if i < 5 {
			g.rocketNumber(dst, fmt.Sprint(5-i), (t-rkCount0)/rkTick0)
		}
	}
	if t >= rkLift && t < rkLift+1.2 {
		g.drawTextC(dst, "¡DESPEGUE!", 480, 110+cam*0, rgba(0xff6a8a, uint8(255*(1-(t-rkLift)/1.2))), 5)
	}
	if t >= rkPum && t < rkPum+0.8 { // the stamp
		k := 1 + 0.4*math.Exp(-(t-rkPum)*9)
		g.drawTextC(dst, "¡PUM!", 480, 150, rgba(0xff5a3a, uint8(255*(1-(t-rkPum)/0.8))), 6*k)
	}
	g.rocketCard(dst, in)
	// the talk
	say := func(x, y float64, s string) { g.speechBubble(dst, x, y, s) }
	if in.two {
		g.rocketTwoSay(dst, in)
		return
	}
	hx, hy, _ := g.rocketHeroPos(t)
	gy := interGround + 14 - 34*interScale - 4
	if sl, ok := rocketSayAt(t); ok {
		if sl.who == 1 {
			say(in.guardX+10, gy, sl.text)
		} else {
			say(hx+10, hy-34*interScale-4, sl.text)
		}
	}
}

// rocketSays: the bubbles of the roof (who 0 = the hero, 1 = the guard), in seconds of the clock (rateInterRkt, readtime.go).
// The hero's mutters come one after the other from second 2 (rocketMutters).
var rocketSays = []saySlot{
	{0, 2.0, 3.55, "Otra fiesta más..."},
	{0, 3.6, 5.4, "¿Dónde dejé el cohete?"},
	{1, rkAsk, 9.2, "Billete, por favor."},
	{1, rkLook, 11.35, "¿1987? Qué antiguo."},
	{0, 11.35, 12.9, "¿Y?"},
	{1, 12.9, 14.5, "¡Buen viaje!"},
}

func rocketSayAt(t float64) (saySlot, bool) { return saySlotAt(rocketSays, t) }

func (g *Game) drawKnifeFlash(dst *ebiten.Image, x, y float64) {
	g.drawText(dst, "*", x, y, rgb(0xffffff), 3)
}

// rocketNumber: a countdown number that pops and fades
func (g *Game) rocketNumber(dst *ebiten.Image, s string, u float64) {
	u = math.Mod(u, 1)
	k := 1 + 0.5*math.Exp(-u*8)
	a := uint8(255 * math.Min(1, 1.6*(1-u)+0.55)) // never faint: it is read on a dark sky
	col := rgba(0xfff0a0, a)
	if s == "1" {
		col = rgba(0xffa0b8, a)
	}
	for _, o := range [][2]float64{{-3, 0}, {3, 0}, {0, -3}, {0, 3}, {-3, -3}, {3, 3}, {-3, 3}, {3, -3}} {
		g.drawTextC(dst, s, 480+o[0], 100+o[1], rgba(0x14102a, a), 8*k) // dark outline
	}
	g.drawTextC(dst, s, 480, 100, col, 8*k)
}

var _ = color.RGBA{}
