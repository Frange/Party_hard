package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Drawing of DJ SUPERNOVA (boss_space.go): the floating console (a prop) and the rings of its shield, the DJ himself at scale 2 (whole
// pixels, nearest filter: astronaut helmet with a neon visor, orbiting lights, a cape of star trail, LEDs on the chest), his
// holograms (the same figure with NO SHADOW), the marks of the warnings on the floor, the rocks, the black hole and the laser.
// Every text goes through g.bubbleFor / g.textInBox (boss_draw.go bossLabel).
// ---------------------------------------------------------------------------

const (
	supConsoleW, supConsoleH = 140, 112
	supDoorVW, supDoorVH     = 14, 64
	supDoorHW, supDoorHH     = 86, 14
)

var (
	supViolet = rgb(0x6a3ad8)
	supIce    = rgb(0xdce8ff)
)

func init() {
	pk := propKinds
	pk["space_console"] = &PropKind{W: supConsoleW, H: supConsoleH, FW: 112, FH: 64, Draw: drawSupConsole}
	pk["space_disc"] = &PropKind{W: supConsoleW, H: supConsoleH, FW: 4, FH: 3, NoSolid: true, SortOff: -300, Draw: drawSupDisc}
	overlayKinds["space_disc"] = true
	pk["space_door_v"] = &PropKind{W: supDoorVW, H: supDoorVH, FW: 10, FH: 60, Draw: drawSupDoorV}
	pk["space_door_h"] = &PropKind{W: supDoorHW, H: supDoorHH, FW: 80, FH: 10, Draw: drawSupDoorH}
}

// drawSupDisc: the floor of the console, under everybody: its shadow, the cushion of light that holds it up and the silver disc
// with a ring of LEDs on the rim and a dark top (the DJ stands on it, behind the desk of the console).
func drawSupDisc(b *pixBuf, v int) {
	pink, cyan := rgb(0xe83aa8), rgb(0x18d8e8)
	cx := 70.0
	b.ellipse(cx, 101, 55, 10.5, rgb(0x0a0c18))
	b.ellipse(cx, 98, 46, 6.5, rgb(0x1a3aa0))
	b.ellipse(cx, 97, 36, 4.5, rgb(0x3a7ae8))
	b.ellipse(cx, 96, 22, 2.8, rgb(0x9ad8ff))
	b.ellipse(cx, 80, 60, 21, rgb(0x3a4254))
	b.ellipse(cx, 78, 59, 20, rgb(0x8a94a8))
	b.ellipse(cx, 77, 57, 18.5, rgb(0xc8d0e0))
	b.ellipse(cx, 76, 52, 15.5, rgb(0x1a2036))
	for i := 0; i < 64; i++ { // the LEDs of the rim
		a := float64(i) * 2 * math.Pi / 64
		x, y := int(cx+math.Cos(a)*55.5), int(77+math.Sin(a)*17.2)
		c := cyan
		if i%2 == 1 {
			c = pink
		}
		b.set(x, y, c)
	}
	for i := 0; i < 5; i++ { // a ring of light on the top
		b.ellipse(cx, 76, 40-float64(i)*0.5, 12-float64(i)*0.2, rgb(0x1a2036))
	}
	for i := 0; i < 48; i++ {
		a := float64(i) * 2 * math.Pi / 48
		b.set(int(cx+math.Cos(a)*38), int(76+math.Sin(a)*11.5), rgb(0x3a60c8))
	}
}

// drawSupConsole: the DJ desk of the floating console: a front panel with a lip of light, two turntables and the mixer on it, and
// three holographic panels over it. Everything else is open: the DJ stands behind the desk (he is drawn between the disc and
// the desk) and the floor under it is the disc.
func drawSupConsole(b *pixBuf, v int) {
	pink, cyan := rgb(0xe83aa8), rgb(0x18d8e8)
	b.rect(20, 66, 100, 4, rgb(0xaab4c8))
	b.rect(20, 66, 100, 1, rgb(0xe8f0ff))
	b.rect(20, 70, 100, 16, rgb(0x262e46))
	b.rect(20, 70, 100, 1, rgb(0x0c1020))
	for x := 22; x < 118; x++ {
		c := cyan
		if (x/4)%2 == 1 {
			c = pink
		}
		b.set(x, 80, c)
	}
	b.rect(20, 86, 100, 1, rgb(0x0c1020))
	for _, tx := range []float64{42, 98} {
		b.ellipse(tx, 68, 11, 3.2, rgb(0x0c1020))
		b.ellipse(tx, 67.8, 8.5, 2.5, rgb(0x2a3250))
		b.ellipse(tx, 67.6, 2, 0.9, rgb(0xf0c030))
	}
	b.rect(62, 65, 16, 5, rgb(0x2a3250))
	for i := 0; i < 5; i++ {
		b.set(63+i*3, 66, []color.RGBA{cyan, pink, rgb(0xf0c030), cyan, pink}[i])
	}
	// the three panels of light over the desk: dark glass with a neon frame and a curve of light inside
	panel := func(x0, y0, w, h int, c color.RGBA, seed int) {
		b.rect(x0, y0, w, h, rgb(0x0a1030))
		for x := x0; x < x0+w; x++ {
			b.set(x, y0, c)
			b.set(x, y0+h-1, c)
		}
		for y := y0; y < y0+h; y++ {
			b.set(x0, y, c)
			b.set(x0+w-1, y, c)
		}
		for x := x0 + 2; x < x0+w-2; x++ {
			y := y0 + h/2 + int(math.Round(math.Sin(float64(x+seed)*0.6)*float64(h)/4))
			b.set(x, y, shade(c, 0.85))
		}
	}
	panel(8, 28, 26, 18, cyan, 0)
	panel(106, 28, 26, 18, pink, 5)
	panel(48, 22, 44, 12, rgb(0x6aa8ff), 9)
	// two landing legs with their thruster glow: they take the sprite down to its last row (the footprint is fitted to the art)
	for _, x0 := range []int{22, 110} {
		b.rect(x0, 88, 8, supConsoleH-88, rgb(0x4a5268))
		b.rect(x0, 88, 8, 2, rgb(0x8a94a8))
		b.rect(x0, 88, 1, supConsoleH-88, rgb(0x2a3040))
		b.rect(x0+1, supConsoleH-3, 6, 2, cyan)
		b.rect(x0+2, supConsoleH-1, 4, 1, rgb(0xdce8ff))
	}
	b.rect(20, 46, 1, 20, rgb(0x5a6482)) // the struts of the side panels
	b.rect(119, 46, 1, 20, rgb(0x5a6482))
}

// drawSupDoorV: a vertical blast door that closes a gate of the hall during the fight (glowing red bars on grey).
func drawSupDoorV(b *pixBuf, v int) {
	b.rect(1, 2, 12, supDoorVH-2, rgb(0x4a5060))
	b.rect(1, 2, 12, 2, rgb(0x8890a0))
	b.rect(5, 4, 4, supDoorVH-8, rgb(0x1a1c26))
	for y := 6; y < supDoorVH-6; y += 6 {
		b.rect(4, y, 6, 2, rgb(0xff3a2a))
	}
}

// drawSupDoorH: the same across (north and south gates).
func drawSupDoorH(b *pixBuf, v int) {
	b.rect(2, 1, supDoorHW-4, 12, rgb(0x4a5060))
	b.rect(2, 1, supDoorHW-4, 2, rgb(0x8890a0))
	b.rect(4, 5, supDoorHW-8, 4, rgb(0x1a1c26))
	for x := 8; x < supDoorHW-8; x += 8 {
		b.rect(x, 4, 2, 6, rgb(0xff3a2a))
	}
}

// ---- the marks of the floor -----------------------------------------------------------------------------------------------

// supDisc: a filled circle of the floor (whole pixels).
func (g *Game) supDisc(dst *ebiten.Image, c Vec, r float64, col color.RGBA) {
	cx, cy := g.wx(c.X), g.wy(c.Y)
	for dy := -math.Floor(r); dy <= math.Floor(r); dy++ {
		w := math.Floor(math.Sqrt(math.Max(0, r*r-dy*dy)))
		fillRect(dst, cx-w, cy+dy, 2*w+1, 1, col)
	}
}

// supCircle: a ring of dots of the floor.
func (g *Game) supCircle(dst *ebiten.Image, c Vec, r float64, col color.RGBA, step float64) {
	for a := 0.0; a < 2*math.Pi; a += math.Max(0.02, step/math.Max(8, r)) {
		g.bossDot(dst, c.X+math.Cos(a)*r, c.Y+math.Sin(a)*r, col)
	}
}

func floorMeteors(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	fx := b.supfx()
	blink := int(g.time*10)%2 == 0
	for _, m := range fx.meteors {
		switch {
		case m.boom >= 0: // the crater: a dark disc with an ember rim that cools down
			g.supDisc(dst, m.pos, supMeteorR*0.8, rgba(0x120c18, 200))
			u := math.Max(0, 1-m.boom/0.8)
			g.supCircle(dst, m.pos, supMeteorR*0.8, rgba(0xff8a30, uint8(60+160*u)), 3)
		default:
			fill := math.Min(1, k)
			if b.st == bsAct {
				fill = 1
			}
			g.supDisc(dst, m.pos, supMeteorR, rgba(0x0a0618, uint8(70+110*fill)))
			g.bossRing(dst, m.pos, supMeteorR, fill, b.st == bsAct && (blink || b.stT > m.at-0.3))
		}
	}
}

// supGravityMarks: the green ring (safe), arrows running towards the middle and, in the warning, the first position of the
// laser and the way it will turn.
func floorGravity(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	fx := b.supfx()
	c := fx.gC
	if b.st != bsWind && b.st != bsAct {
		return
	}
	for _, rr := range []float64{supGravR - supGravHW, supGravR + supGravHW} {
		g.supCircle(dst, c, rr, rgba(0x3aff6a, 220), 5)
	}
	g.supCircle(dst, c, supGravR, rgba(0x3aff6a, 80), 3)
	for i := 0; i < 12; i++ { // the pull: dots running inwards
		a := float64(i) * 2 * math.Pi / 12
		for _, d := range []float64{150, 134, 118} {
			rr := d - math.Mod(g.time*50, 16)
			if rr > supGravR+supGravHW+4 {
				g.bossDot(dst, c.X+math.Cos(a)*rr, c.Y+math.Sin(a)*rr, rgba(0x9ad8ff, uint8(80+120*k)))
			}
		}
	}
	if b.st != bsWind {
		return
	}
	ph := supPh(b)
	for i := 0; i < ph.beams; i++ {
		ang := fx.gA0 + float64(i)*2*math.Pi/float64(ph.beams)
		for d := supBeamIn; d <= supBeamLen; d += 6 {
			if math.Abs(d-supGravR) <= supGravHW {
				continue
			}
			g.bossDot(dst, c.X+math.Cos(ang)*d, c.Y+math.Sin(ang)*d, rgba(0xff3a2a, uint8(110+120*k)))
		}
		ta := ang + fx.gDir*0.3 // the arrow head that shows the way it will turn
		g.bossDot(dst, c.X+math.Cos(ta)*(supBeamLen-8), c.Y+math.Sin(ta)*(supBeamLen-8), rgba(0xffe040, 230))
		g.bossDot(dst, c.X+math.Cos(ta+fx.gDir*0.07)*(supBeamLen-8), c.Y+math.Sin(ta+fx.gDir*0.07)*(supBeamLen-8), rgba(0xffe040, 230))
	}
}

func floorHole(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	fx := b.supfx()
	if b.st == bsWind {
		u := math.Min(1, k)
		g.supDisc(dst, fx.hPos, 4+8*u, rgba(0x000000, 220))
		blink := int(g.time*10)%2 == 0
		c := rgba(0xff3a2a, uint8(100+130*u))
		if blink {
			c = rgba(0xffa090, uint8(100+130*u))
		}
		g.supCircle(dst, fx.hPos, supHoleR*u, c, 6)
		g.supCircle(dst, fx.hPos, supHoleCore+6, rgba(0xff3a2a, 230), 3)
		return
	}
	if !fx.hOn {
		return
	}
	g.supCircle(dst, fx.hPos, supHoleR, rgba(0x9a6aff, 70), 6)
	for arm := 0; arm < 3; arm++ { // the spiral arms that turn into it
		for t := 0.0; t <= 1; t += 0.035 {
			rr := supHoleCore + t*(supHoleR-supHoleCore)
			a := float64(arm)*2*math.Pi/3 + t*3.4 - g.time*3
			g.bossDot(dst, fx.hPos.X+math.Cos(a)*rr, fx.hPos.Y+math.Sin(a)*rr, rgba(0xb08aff, uint8(200*(1-t)+30)))
		}
	}
	g.supDisc(dst, fx.hPos, supHoleCore+2, rgba(0x6a3ad8, 255))
	g.supDisc(dst, fx.hPos, supHoleCore-1, rgba(0x000000, 255))
}

func floorClones(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	fx := b.supfx()
	if b.st != bsWind {
		return
	}
	for _, q := range fx.slots {
		r := 24 - 8*math.Min(1, k)
		g.supCircle(dst, q, r, rgba(0x58e8ff, uint8(100+140*k)), 4)
		g.supCircle(dst, q, r*0.45, rgba(0xe83aa8, uint8(80+120*k)), 4)
	}
}

func floorBehind(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	fx := b.supfx()
	if b.st != bsWind || k < 0.12 {
		return
	}
	g.bossRing(dst, fx.lock, bossDropR, math.Min(1, k/supBehindK), k >= supBehindK)
}

// ---- the things in the air -------------------------------------------------------------------------------------------------------

func supItems(g *Game, dst *ebiten.Image, items []drawItem) []drawItem {
	b := g.boss
	fx := b.supfx()
	if b.phase == bpSeated {
		items = append(items, drawItem{b.def.stage.Y - 2, func() { g.drawSupRings(dst, false) }})
		return items
	}
	if b.phase != bpFight {
		return items
	}
	for _, m := range fx.meteors {
		m := m
		if m.boom < 0 && b.st == bsAct && b.stT >= m.at-supMeteorFly {
			items = append(items, drawItem{9000, func() { g.drawSupRock(dst, m) }})
		}
	}
	if fx.gOn && b.atk == baGravity && b.st == bsAct {
		items = append(items, drawItem{9000, func() { g.drawSupBeams(dst) }})
	}
	for _, f := range fx.sortedFakes() {
		f := f
		items = append(items, drawItem{f.pos.Y + 0.05, func() { g.drawSupFake(dst, f) }})
	}
	return items
}

// drawSupRock: a rock falling (fire trail above it) towards its shadow.
func (g *Game) drawSupRock(dst *ebiten.Image, m supMeteor) {
	b := g.boss
	u := math.Max(0, math.Min(1, 1-(m.at-b.stT)/supMeteorFly))
	x, y := math.Round(g.wx(m.pos.X)), math.Round(g.wy(m.pos.Y)-260*(1-u)*(1-u)-12)
	for i := 1; i <= 6; i++ { // the trail
		fillRect(dst, x-3+float64(i%3), y-float64(i)*7, 7-float64(i)/2, 6, rgba(0xff9a30, uint8(210-i*28)))
	}
	for dy := -9.0; dy <= 9; dy++ {
		w := math.Floor(math.Sqrt(math.Max(0, 81-dy*dy)))
		fillRect(dst, x-w, y+dy, 2*w+1, 1, rgb(0x5a4a50))
	}
	fillRect(dst, x-6, y-5, 5, 3, rgb(0x9a8a90))
	fillRect(dst, x+2, y+2, 4, 3, rgb(0x3a2a30))
	fillRect(dst, x-2, y+4, 3, 2, rgb(0xff6a20))
	g.hudTouch(x-12, y-40, x+12, y+10)
}

// drawSupBeams: the arms of the turning laser (red glow, white core), the green ring left open.
func (g *Game) drawSupBeams(dst *ebiten.Image) {
	b := g.boss
	fx := b.supfx()
	ph := supPh(b)
	for i := 0; i < ph.beams; i++ {
		ang := fx.beamAngle(i, ph.beams)
		for d := supBeamIn; d <= supBeamLen; d += 2 {
			if math.Abs(d-supGravR) <= supGravHW {
				continue
			}
			x, y := g.wx(fx.gC.X+math.Cos(ang)*d), g.wy(fx.gC.Y+math.Sin(ang)*d)
			fillRect(dst, math.Round(x)-3, math.Round(y)-3, 6, 6, rgba(0xff2a3a, 150))
			fillRect(dst, math.Round(x)-1, math.Round(y)-1, 3, 3, rgb(0xffffff))
		}
	}
}

// ---- the shield of the console ---------------------------------------------------------------------------------------------------

// drawSupRings: the rings of light that turn round the console while it is protected; front false: the far half (behind the
// console), true: the near half (over it). The dashes turn with the ring.
func (g *Game) drawSupRings(dst *ebiten.Image, front bool) {
	b := g.boss
	fx := b.supfx()
	c := b.def.stage.Center()
	cx, cy := g.wx(c.X), g.wy(c.Y)-14
	flash := b.shld > 0
	type ring struct{ rx, ry, dy, spd float64 }
	for _, r := range []ring{{76, 31, 0, 0.9}, {58, 23, -28, -1.3}} {
		for a := 0.0; a < 2*math.Pi; a += 0.05 {
			if (math.Sin(a) >= 0) != front {
				continue
			}
			seg := int(math.Floor((a-fx.turn*r.spd)/0.35)+1000) % 1000
			if seg%2 != 0 && !flash {
				continue
			}
			col := rgba(0x58e8ff, 220)
			if seg%3 == 0 {
				col = rgba(0xe83aa8, 220)
			}
			if flash {
				col = rgb(0xffffff)
			}
			px, py := math.Round(cx+math.Cos(a)*r.rx), math.Round(cy+r.dy+math.Sin(a)*r.ry)
			fillRect(dst, px-1, py-1, 2, 2, col)
		}
	}
}

// supDrawShield: the protected console: the rings, a faint dome and no tags, they covered the stage.
func supDrawShield(g *Game, dst *ebiten.Image) {
	b := g.boss
	g.drawSupRings(dst, true)
	c := b.def.stage.Center()
	cx, cy := g.wx(c.X), g.wy(c.Y)
	pulse := 0.5 + 0.5*math.Sin(g.time*4)
	for k := -4; k <= 4; k++ { // the bars of the dome
		h := 70 * math.Sqrt(math.Max(0, 1-math.Pow(float64(k)/4.4, 2)))
		fillRect(dst, math.Round(cx+float64(k)*17), math.Round(cy-14-h*0.9), 1, math.Round(h*1.1), rgba(0x58e8ff, uint8(14+26*pulse)))
	}
}

// ---- DJ SUPERNOVA himself -----------------------------------------------------------------------------------------------------

// supDrawBody (the def's drawBody hook): the real one.
func supDrawBody(g *Game, dst *ebiten.Image) {
	b := g.boss
	fx := b.supfx()
	lift, alpha := 0.0, 1.0
	switch {
	case b.phase == bpJump:
		lift = 70 * math.Sin(math.Pi*math.Min(1, b.t/bossJumpT))
	case b.phase == bpFight && b.atk == baTeleBehind && b.st == bsWind:
		if fx.hidden {
			return
		}
		lift, alpha = fx.lift, fx.alpha
	case b.phase == bpFight && b.st == bsTele: // the smoke eats him, then he comes back out of it
		u := 1.0
		if b.stT < bossTeleDis {
			u = 1 - b.stT/bossTeleDis
		} else if b.stT > bossTeleT-0.15 {
			u = (b.stT - (bossTeleT - 0.15)) / 0.15
		}
		alpha = math.Max(0, math.Min(1, u))
	}
	g.supFigure(dst, b.pos, lift, alpha, false, b.face)
}

// drawSupFake: a hologram: the same figure and the same pose, but no shadow on the floor and a faint flicker.
func (g *Game) drawSupFake(dst *ebiten.Image, f *supFake) {
	alpha := 0.9 + 0.1*math.Sin(g.time*31+f.pos.X)
	if f.gone {
		alpha = math.Max(0, 1-f.goneT/0.45) * 0.8
	}
	face := 1.0
	if f.dir == DirLeft {
		face = -1
	}
	g.supFigure(dst, f.pos, 0, alpha, true, face)
}

// supFigure paints the DJ at pos (feet), scale 2: cape, body, helmet, visor, orbit lights, chest LEDs and the dizzy stars.
// holo: a hologram (no shadow, a bluish touch).
func (g *Game) supFigure(dst *ebiten.Image, pos Vec, lift, alpha float64, holo bool, face float64) {
	b := g.boss
	cs := b.dj.cs
	const sc = 2.0
	x, y := math.Round(g.wx(pos.X)), math.Round(g.wy(pos.Y))
	anim, ph := g.bossPose()
	dir := DirDown
	if anim == AnimWalk {
		dir = DirRight
		if face < 0 {
			dir = DirLeft
		}
	}
	fy := y - math.Round(lift)
	if supCastsShadow(holo) {
		fillShadow(dst, x, y, sc*(1-0.25*math.Min(1, lift/70)))
	}
	g.supCape(dst, x, fy, anim, face, alpha)
	img, flip := cs.img(anim, dir, ph)
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Scale(sc, sc)
	jx := 0.0
	if !holo && b.phase == bpFight && b.st == bsWind { // he trembles while he winds up
		jx = math.Round(math.Sin(g.time*50) * 1.5)
	}
	op.GeoM.Translate(x+jx, fy)
	switch {
	case holo:
		op.ColorScale.Scale(0.92, 1.0, 1.12, 1)
	case b.flash > 0:
		op.ColorScale.Scale(2.2, 1.9, 1.8, 1)
	case b.armor > 0:
		op.ColorScale.Scale(0.7, 1.0, 1.5, 1)
	case b.st == bsPhase && int(g.time*10)%2 == 0:
		op.ColorScale.Scale(1.6, 1.6, 1.6, 1)
	}
	if b.phase == bpDying {
		k := float32(math.Max(0.2, 1-b.t/bossDieT))
		op.ColorScale.Scale(1, k+0.2, k+0.2, k+0.1)
	}
	op.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(img, op)
	if !holo {
		g.hudTouch(x-26, fy-92, x+26, fy)
	}
	hy := math.Round(fy - 2*(charBase-13.8)) // the head of the sprite is about row 14
	g.supHelmet(dst, x+jx, hy, alpha)
	g.supSuit(dst, x+jx, hy, alpha)
	if b.phase == bpFight && b.st == bsStun { // dizzy: stars circle his head
		for i := 0; i < 3; i++ {
			a := g.time*5 + float64(i)*2*math.Pi/3
			fillRect(dst, math.Round(x+math.Cos(a)*16-2), math.Round(fy-86+math.Sin(a)*5), 4, 4, bossGold)
		}
	}
}

// supCape: the cape of star trail behind him: a widening ribbon of violet with a lighter edge and sparkles that sway.
func (g *Game) supCape(dst *ebiten.Image, x, fy float64, anim int, face, alpha float64) {
	top := fy - 2*(charBase-24) // the shoulders
	h := fy - 4 - top
	sway := 0.0
	if anim == AnimWalk {
		sway = -face * 6
	}
	for r := 0.0; r < h; r += 2 {
		t := r / h
		w := 11 + 13*t
		off := math.Round(sway*t + 2.5*math.Sin(g.time*3+t*4)*t)
		a := uint8(255 * alpha)
		col := mixc(rgb(0x2a1470), rgb(0x6a3ad8), 0.4+0.5*t)
		col.A = a
		fillRect(dst, x-w+off, top+r, 2*w, 2, col)
		edge := rgb(0x9a7aff)
		edge.A = a
		fillRect(dst, x-w+off, top+r, 2, 2, edge)
		fillRect(dst, x+w-2+off, top+r, 2, 2, edge)
		if int(r/2+g.time*6)%7 == 0 { // the sparkles of the trail
			st := rgb(0xdce8ff)
			st.A = a
			fillRect(dst, x-w+6+off+math.Mod(r*5, 2*w-12), top+r, 2, 2, st)
		}
	}
}

// supHelmet: the glass of the helmet with its glint, the neon visor across the eyes (cyan to magenta) and the two lights that
// orbit his head like headphones.
func (g *Game) supHelmet(dst *ebiten.Image, x, hy, alpha float64) {
	a := func(c color.RGBA) color.RGBA { c.A = uint8(float64(c.A) * alpha); return c }
	for ang := 0.0; ang < 2*math.Pi; ang += 0.13 { // the glass
		px, py := math.Round(x+math.Cos(ang)*14), math.Round(hy-2+math.Sin(ang)*15)
		fillRect(dst, px-1, py-1, 2, 2, a(rgba(0xdce8ff, 200)))
	}
	fillRect(dst, x-9, hy-14, 3, 2, a(rgb(0xffffff))) // the glint
	fillRect(dst, x-11, hy-11, 2, 3, a(rgb(0xffffff)))
	fillRect(dst, x-12, hy-5, 24, 1, a(rgb(0x0a0c18))) // the visor: dark frame, a strip that goes from cyan to pink
	fillRect(dst, x-12, hy+2, 24, 1, a(rgb(0x0a0c18)))
	for i := -11.0; i <= 11; i++ {
		fillRect(dst, x+i, hy-4, 1, 6, a(mixc(bossCyan, bossPink, (i+11)/22)))
	}
	fillRect(dst, x-8, hy-3, 5, 1, a(rgb(0xffffff)))
	for i, s := range []float64{1, -1} { // the lights that orbit
		ang := g.time*2.2 + float64(i)*math.Pi
		ox, oy := math.Round(x+math.Cos(ang)*21), math.Round(hy-2+math.Sin(ang)*7)
		c := bossPink
		if i == 1 {
			c = bossCyan
		}
		_ = s
		fillRect(dst, ox-2, oy-2, 5, 5, a(rgb(0x0a0c18)))
		fillRect(dst, ox-1, oy-1, 3, 3, a(c))
	}
}

// supSuit: the LEDs on the chest (a row that runs) and a belt of light.
func (g *Game) supSuit(dst *ebiten.Image, x, hy, alpha float64) {
	a := func(c color.RGBA) color.RGBA { c.A = uint8(float64(c.A) * alpha); return c }
	cy := hy + 26
	for i := 0; i < 5; i++ {
		on := (int(g.time*6)+i)%5 < 2
		c := rgb(0x1a2a50)
		if on {
			c = bossCyan
			if i%2 == 1 {
				c = bossPink
			}
		}
		fillRect(dst, x-10+float64(i)*5, cy, 3, 3, a(c))
	}
}

// supCastsShadow: the real DJ casts a shadow on the floor; a hologram does not (Murrey's hint: "the holograms have no shadow").
func supCastsShadow(holo bool) bool { return !holo }
