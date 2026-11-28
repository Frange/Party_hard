package game

import (
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Drawing of the DJ bosses (boss_core.go): the boss at twice the size of a person (whole pixels, nearest filter), the marks
// of the WARNINGS on the floor, the records, the ring of bass, the lasers, the dancers, the shield of the booth, the bar
// of his life at the top and the banners; and the AFRO of the players (6 sizes, in code, over the character).
// Every text goes through g.bubbleFor / g.textInBox: whole scales, whole pixels, centred in its box.
// ---------------------------------------------------------------------------

const (
	bossBarW, bossBarSegW, bossBarSegG = 300.0, 24.0, 4.0
	bossBarY                           = 20.0
)

var (
	bossRed   = rgb(0xff3a2a)
	bossGreen = rgb(0x3aff6a)
	bossPink  = rgb(0xe83aa8)
	bossCyan  = rgb(0x18d8e8)
	bossGold  = rgb(0xf0c030)
)

// bossItems adds what the boss draws among the people (sorted by the feet) and the marks of the floor under them.
func (g *Game) bossItems(screen *ebiten.Image, items []drawItem) []drawItem {
	b := g.boss
	if b == nil || g.lvl == nil {
		return items
	}
	if b.phase == bpSeated {
		items = append(items, drawItem{b.def.stage.Y + b.def.stage.H + 1, func() { g.drawBossShield(screen) }})
	}
	if b.phase >= bpJump && b.phase < bpDone {
		if !b.teleHidden() && !(b.tw != nil && b.phase == bpFight && b.tw.mainDead() && b.tw.deadT > twinFadeT) {
			items = append(items, drawItem{b.pos.Y + 0.05, func() { g.drawBossBody(screen) }})
		}
		items = append(items, drawItem{13, func() { g.drawBossFloor(screen) }}) // (over the platform, under the people)
	}
	for _, m := range b.minions {
		m := m
		if !m.dead {
			items = append(items, drawItem{m.pos.Y, func() { g.drawBossMinion(screen, m) }})
		}
	}
	for _, d := range b.discs {
		d := d
		items = append(items, drawItem{d.pos.Y + 0.1, func() { g.drawBossDisc(screen, d) }})
	}
	if len(b.sweeps) > 0 && b.st == bsAct && b.atk == baLasers {
		items = append(items, drawItem{9000, func() { g.drawBossBeams(screen) }})
	}
	if b.spin.on && b.st == bsAct && b.atk == baSpin {
		items = append(items, drawItem{9000, func() { g.drawBossSpinBeams(screen) }})
	}
	for _, s := range b.spk {
		s := s
		items = append(items, drawItem{s.pos.Y, func() { g.drawBossSpeaker(screen, s) }})
	}
	if b.phase == bpFight && (b.shieldT > 0 || b.st == bsTele) {
		items = append(items, drawItem{b.pos.Y + 0.2, func() { g.drawBossShieldFx(screen) }})
	}
	if b.def.items != nil {
		items = b.def.items(g, screen, items)
	}
	return items
}

// ---- the boss ------------------------------------------------------------------------------------------------------

func (g *Game) bossPose() (anim int, phase float64) {
	b := g.boss
	t := g.time
	switch b.phase {
	case bpJump:
		return AnimCheer, t * 6
	case bpDying:
		return AnimTired, t * 3
	}
	switch b.st {
	case bsMove:
		if b.moving {
			return AnimWalk, b.walk
		}
		return AnimIdle, t * 1.3
	case bsWind:
		if b.atk == baSpin && b.moving { // he runs to his side
			return AnimWalk, b.walk
		}
		if a := bossAttacks[b.atk]; a != nil && a.windPose != 0 {
			return a.windPose, t * 3
		}
		return AnimCheer, t * 6
	case bsAct:
		if a := bossAttacks[b.atk]; a != nil && a.actPose != 0 {
			if a.actPose == AnimPunch {
				return a.actPose, t * 9
			}
			return a.actPose, t * 6
		}
		return AnimPunch, t * 9
	case bsStun:
		return AnimTired, t * 2
	case bsTele:
		return AnimCheer, t * 8
	}
	return AnimCheer, t * 6
}

// drawBossBody: the DJ at scale 2, feet at his position.
func (g *Game) drawBossBody(dst *ebiten.Image) {
	b := g.boss
	if b.def.drawBody != nil {
		b.def.drawBody(g, dst)
		return
	}
	cs := b.dj.cs
	const sc = 2.0
	x, y := g.wx(b.pos.X), g.wy(b.pos.Y)
	lift := 0.0
	switch {
	case b.phase == bpJump:
		lift = 70 * math.Sin(math.Pi*math.Min(1, b.t/bossJumpT))
	case b.air:
		u := math.Min(1, math.Max(0, (b.stT/g.bossWarn(baDrop)-0.55)/0.45))
		lift = 80 * math.Sin(math.Pi*u)
	}
	fillShadow(dst, x, y, sc*(1-0.25*math.Min(1, lift/70)))
	anim, ph := g.bossPose()
	dir := DirDown
	if anim == AnimWalk {
		dir = DirRight
		if b.face < 0 {
			dir = DirLeft
		}
	}
	img, flip := cs.img(anim, dir, ph)
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Scale(sc, sc)
	jx := 0.0
	if b.phase == bpFight && b.st == bsWind { // he trembles while he winds up
		jx = math.Round(math.Sin(g.time*50) * 1.5)
	}
	op.GeoM.Translate(math.Round(x+jx), math.Round(y-lift))
	switch {
	case b.flash > 0:
		op.ColorScale.Scale(2.2, 1.9, 1.8, 1)
	case b.armor > 0:
		op.ColorScale.Scale(0.7, 1.0, 1.5, 1)
	case b.st == bsPhase && int(g.time*10)%2 == 0:
		op.ColorScale.Scale(1.6, 1.6, 1.6, 1)
	}
	if b.phase == bpFight && b.st == bsTele { // the smoke eats him, then he comes back out of it
		u := 1.0
		if b.stT < bossTeleDis {
			u = 1 - b.stT/bossTeleDis
		} else if b.stT > bossTeleT-0.15 {
			u = (b.stT - (bossTeleT - 0.15)) / 0.15
		}
		op.ColorScale.ScaleAlpha(float32(math.Max(0, math.Min(1, u))))
	}
	if b.tw != nil && b.phase == bpFight && b.tw.mainDead() { // the fallen one of phase 2 fades
		op.ColorScale.ScaleAlpha(float32(math.Max(0, 1-b.tw.deadT/twinFadeT)))
	}
	if b.phase == bpDying {
		k := float32(math.Max(0.2, 1-b.t/bossDieT))
		op.ColorScale.Scale(1, k+0.2, k+0.2, k+0.1)
	}
	dst.DrawImage(img, op)
	g.hudTouch(x-26, y-92, x+26, y)
	g.drawBossHeadphones(dst, x, y-lift, anim)
	if b.phase == bpFight && b.st == bsStun { // dizzy: stars circle his head
		for i := 0; i < 3; i++ {
			a := g.time*5 + float64(i)*2*math.Pi/3
			fillRect(dst, math.Round(x+math.Cos(a)*16-2), math.Round(y-lift-86+math.Sin(a)*5), 4, 4, bossGold)
		}
	}
}

// drawBossHeadphones: a big pair of headphones over his head (code, whole pixels at the scale of the boss).
func (g *Game) drawBossHeadphones(dst *ebiten.Image, x, y float64, anim int) {
	hy := y - 2*(charBase-13.8) // the head of the sprite is about row 14
	x = math.Round(x)
	hy = math.Round(hy)
	for i := -9; i <= 9; i++ { // the band over the top
		fillRect(dst, x+float64(i), hy-14-math.Round(math.Sqrt(math.Max(0, 81-float64(i*i)))*0.55), 2, 2, rgb(0x15151b))
	}
	for _, s := range []float64{-1, 1} { // the ear cups
		fillRect(dst, x+s*9-3, hy-4, 6, 9, rgb(0x15151b))
		fillRect(dst, x+s*9-2, hy-3, 4, 7, bossPink)
		fillRect(dst, x+s*9-1, hy-2, 2, 2, bossCyan)
	}
}

// drawBossShield: the protected booth: a dome of light round the DJ, a pulsing hexagon grid and the label.
func (g *Game) drawBossShield(dst *ebiten.Image) {
	b := g.boss
	if b.def.drawShield != nil {
		b.def.drawShield(g, dst)
		return
	}
	cx, cy := g.wx(b.def.home.X), g.wy(b.def.home.Y)-22
	rx := 34.0
	if b.tw != nil { // the pair: a wider dome over both
		cx, rx = cx+13, 52
	}
	pulse := 0.5 + 0.5*math.Sin(g.time*4)
	a := uint8(70 + 50*pulse)
	if b.shld > 0 {
		a = 230
	}
	for ang := 0.0; ang < 2*math.Pi; ang += 0.1 {
		px, py := math.Round(cx+math.Cos(ang)*rx), math.Round(cy+math.Sin(ang)*40)
		fillRect(dst, px-1, py-1, 2, 2, rgba(0x58e8ff, a))
	}
	for k := -2; k <= 2; k++ { // the bars of light
		x := cx + float64(k)*13*rx/34
		h := 40 * math.Sqrt(math.Max(0, 1-math.Pow(float64(k)*13/34, 2)))
		fillRect(dst, math.Round(x), math.Round(cy-h), 1, math.Round(2*h), rgba(0x58e8ff, uint8(24+30*pulse)))
	}
	for r := -3; r <= 3; r++ { // and the rings
		y := cy + float64(r)*11
		w := rx * math.Sqrt(math.Max(0, 1-math.Pow(float64(r)*11/40, 2)))
		fillRect(dst, math.Round(cx-w), math.Round(y), math.Round(2*w), 1, rgba(0x58e8ff, uint8(20+26*pulse)))
	}
}

// bossLabel: a small tag centred on cx whose bottom edge is at y: the box is made for the text.
func (g *Game) bossLabel(dst *ebiten.Image, s string, cx, y float64, col color.RGBA) {
	w, h := g.bubbleFor(s, 1, 6, 4, true)
	x := math.Round(cx - w/2)
	fillRect(dst, x-1, y-h-1, w+2, h+2, rgba(0x000000, 255))
	fillRect(dst, x, y-h, w, h, rgba(0x0a0812, 235))
	g.textInBox(dst, s, x, y-h, w, h, col, 1, true)
	g.hudTouch(x, y-h, x+w, y)
}

// ---- the marks of the floor (under the people) -------------------------------------------------------------------

func (g *Game) bossDot(dst *ebiten.Image, x, y float64, c color.RGBA) {
	fillRect(dst, g.wx(x)-1, g.wy(y)-1, 3, 3, c)
}

// drawBossFloor: the marks of the warning and of the attack (every attack draws its own: bossAttacks[].floor) and the mark of
// the teleport.
func (g *Game) drawBossFloor(dst *ebiten.Image) {
	b := g.boss
	if b.phase != bpFight {
		return
	}
	k := 0.0
	if b.st == bsWind {
		k = math.Min(1, b.stT/g.bossWarn(b.atk))
	} else if b.st == bsAct {
		k = 1
	}
	if b.st == bsWind || b.st == bsAct || b.ring.on {
		if a := bossAttacks[b.atk]; a != nil && a.floor != nil {
			a.floor(g, dst, k)
		}
	}
	if b.st == bsTele && b.stT >= bossTeleDis*0.4 { // the violet mark where he will appear
		u := math.Min(1, (b.stT-bossTeleDis*0.4)/(bossTeleDis+bossTeleMark))
		g.drawBossTeleMark(dst, u)
	}
}

// drawBossTeleMark: a violet ring that closes where he will appear, with the dots of a mosaic.
func (g *Game) drawBossTeleMark(dst *ebiten.Image, u float64) {
	b := g.boss
	r := 34 - 14*u
	col := rgba(0xe83aa8, uint8(120+130*u))
	if int(g.time*14)%2 == 0 {
		col = rgba(0xf0a0e0, uint8(140+110*u))
	}
	for ang := 0.0; ang < 2*math.Pi; ang += 0.12 {
		g.bossDot(dst, b.tpTo.X+math.Cos(ang)*r, b.tpTo.Y+math.Sin(ang)*r*0.8, col)
	}
	for ang := 0.0; ang < 2*math.Pi; ang += 0.5 {
		g.bossDot(dst, b.tpTo.X+math.Cos(ang)*r*0.4, b.tpTo.Y+math.Sin(ang)*r*0.32, rgba(0x18d8e8, uint8(100+120*u)))
	}
}

func floorDiscs(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	if b.st != bsWind {
		return
	}
	blink := int(g.time*10)%2 == 0
	for _, ang := range b.aims { // the lines the records will follow
		for d := 24.0; d < 240; d += 7 {
			c := rgba(0xff3a2a, uint8(110+120*k))
			if blink {
				c = rgba(0xffa090, uint8(110+120*k))
			}
			g.bossDot(dst, b.pos.X+math.Cos(ang)*d, b.pos.Y+math.Sin(ang)*d, c)
		}
	}
}

func floorWoofer(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	if b.st == bsWind { // the gaps of the ring, in green, round him
		g.bossRingMarks(dst, 52, 0.4+0.6*k)
	}
	if b.ring.on { // the ring of bass running out: broken where the gaps are
		for ang := 0.0; ang < 2*math.Pi; ang += math.Max(0.02, 3/math.Max(30, b.ring.r)) {
			gap := false
			for _, ga := range b.ring.gaps {
				if bossAngDiff(ang, ga) < b.ringHalf() {
					gap = true
				}
			}
			if gap {
				continue
			}
			g.bossDot(dst, b.pos.X+math.Cos(ang)*b.ring.r, b.pos.Y+math.Sin(ang)*b.ring.r, rgba(0xf0f0ff, 235))
			g.bossDot(dst, b.pos.X+math.Cos(ang)*(b.ring.r-3), b.pos.Y+math.Sin(ang)*(b.ring.r-3), rgba(0xe83aa8, 200))
			g.bossDot(dst, b.pos.X+math.Cos(ang)*(b.ring.r-6), b.pos.Y+math.Sin(ang)*(b.ring.r-6), rgba(0x18d8e8, 150))
		}
		for _, ga := range b.ring.gaps { // the edges of the gaps stay marked in green
			for _, s := range []float64{-1, 1} {
				ang := ga + s*b.ringHalf()
				g.bossDot(dst, b.pos.X+math.Cos(ang)*b.ring.r, b.pos.Y+math.Sin(ang)*b.ring.r, bossGreen)
			}
		}
	}
}

func floorLasers(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	if b.st != bsWind {
		return
	}
	for _, s := range b.sweeps {
		g.bossSweepMarks(dst, s, b.def.arena, k)
	}
}

func floorDancers(g *Game, dst *ebiten.Image, k float64) { // the "!" where they come out
	b := g.boss
	if b.st != bsWind {
		return
	}
	blink := int(g.time*10)%2 == 0
	for _, p := range b.dancers {
		if blink || k > 0.7 {
			g.drawBossMark(dst, p)
		}
	}
}

func floorDrop(g *Game, dst *ebiten.Image, k float64) { // the red ring that fills up; it stops following in the last part
	b := g.boss
	if b.st != bsWind {
		return
	}
	g.bossRing(dst, b.lock, bossDropR, math.Min(1, k/0.55), k >= 0.55)
}

// floorFan: the lines of the fan in red, the empty lane in green (and the second fan before it flies).
func floorFan(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	blink := int(g.time*10)%2 == 0
	lines := func(aims []float64, gap float64, kk float64) {
		for _, ang := range aims {
			for d := 24.0; d < 230; d += 7 {
				c := rgba(0xff3a2a, uint8(110+120*kk))
				if blink {
					c = rgba(0xffa090, uint8(110+120*kk))
				}
				g.bossDot(dst, b.pos.X+math.Cos(ang)*d, b.pos.Y+math.Sin(ang)*d, c)
			}
		}
		for d := 30.0; d < 230; d += 8 { // the empty lane
			g.bossDot(dst, b.pos.X+math.Cos(gap)*d, b.pos.Y+math.Sin(gap)*d, rgba(0x3aff6a, uint8(120+120*kk)))
		}
	}
	if b.st == bsWind {
		lines(b.aims, b.fanGap, k)
	}
	if b.st == bsAct && b.aims2 != nil {
		lines(b.aims2, b.fanGap, math.Min(1, (b.stT-bossFanPreview)/(bossFanSecond-bossFanPreview)))
	}
}

// floorSpeakers: where the speakers will come up (a circle of their reach) and, once up, the glow before every pulse and the rings.
func floorSpeakers(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	blink := int(g.time*10)%2 == 0
	for _, s := range b.spk {
		if b.st == bsWind {
			for ang := 0.0; ang < 2*math.Pi; ang += 0.2 {
				c := rgba(0xff3a2a, uint8(80+140*k))
				if blink {
					c = rgba(0xffa090, uint8(80+140*k))
				}
				g.bossDot(dst, s.pos.X+math.Cos(ang)*bossSpkR, s.pos.Y+math.Sin(ang)*bossSpkR*0.8, c)
			}
			continue
		}
		t := b.stT - s.delay
		for _, p := range s.pulses {
			if t >= p.at-bossSpkFlash && t < p.at { // it glows: the wave is coming
				u := (t - (p.at - bossSpkFlash)) / bossSpkFlash
				for ang := 0.0; ang < 2*math.Pi; ang += 0.2 {
					g.bossDot(dst, s.pos.X+math.Cos(ang)*bossSpkR, s.pos.Y+math.Sin(ang)*bossSpkR*0.8, rgba(0xffe040, uint8(90+150*u)))
				}
			}
			if p.on {
				for ang := 0.0; ang < 2*math.Pi; ang += math.Max(0.03, 3/math.Max(20, p.r)) {
					g.bossDot(dst, s.pos.X+math.Cos(ang)*p.r, s.pos.Y+math.Sin(ang)*p.r*0.8, rgba(0xf0f0ff, 235))
					g.bossDot(dst, s.pos.X+math.Cos(ang)*(p.r-3), s.pos.Y+math.Sin(ang)*(p.r-3)*0.8, rgba(0xe83aa8, 200))
				}
			}
		}
	}
}

// floorSpin: the safe ring in green, the first position of the beams and the direction they will turn.
func floorSpin(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	s := &b.spin
	if b.st != bsWind && b.st != bsAct {
		return
	}
	for _, rr := range []float64{s.safeR - s.safeHW, s.safeR + s.safeHW} {
		for ang := 0.0; ang < 2*math.Pi; ang += 0.07 {
			g.bossDot(dst, s.c.X+math.Cos(ang)*rr, s.c.Y+math.Sin(ang)*rr*0.8, rgba(0x3aff6a, 220))
		}
	}
	for ang := 0.0; ang < 2*math.Pi; ang += 0.05 { // the safe ring itself
		g.bossDot(dst, s.c.X+math.Cos(ang)*s.safeR, s.c.Y+math.Sin(ang)*s.safeR*0.8, rgba(0x3aff6a, 90))
	}
	if b.st == bsWind {
		for i := 0; i < s.n; i++ {
			ang := s.a0 + float64(i)*2*math.Pi/float64(s.n)
			for d := 14.0; d < bossSpinLen; d += 6 {
				if math.Abs(d-s.safeR) <= s.safeHW {
					continue
				}
				g.bossDot(dst, s.c.X+math.Cos(ang)*d, s.c.Y+math.Sin(ang)*d*0.8, rgba(0xff3a2a, uint8(110+120*k)))
			}
			ta := ang + s.dir*0.35 // an arrow head that shows where they will turn
			g.bossDot(dst, s.c.X+math.Cos(ta)*(bossSpinLen-6), s.c.Y+math.Sin(ta)*(bossSpinLen-6)*0.8, rgba(0xffe040, 230))
		}
	}
}

// floorScream: the white ring that grows round him while he gathers the shout, and the shock wave.
func floorScream(g *Game, dst *ebiten.Image, k float64) {
	b := g.boss
	r := bossScreamR * k
	if b.st == bsAct {
		r = bossScreamR * (1 + 0.15*(1-math.Max(0, b.scream)/0.45))
	}
	if r < 4 {
		return
	}
	a := uint8(110 + 120*k)
	for ang := 0.0; ang < 2*math.Pi; ang += math.Max(0.02, 3/math.Max(30, r)) {
		g.bossDot(dst, b.pos.X+math.Cos(ang)*r, b.pos.Y+math.Sin(ang)*r*0.8, rgba(0xe8f4ff, a))
		g.bossDot(dst, b.pos.X+math.Cos(ang)*(r-3), b.pos.Y+math.Sin(ang)*(r-3)*0.8, rgba(0x18d8e8, a/2))
	}
}

// bossRingMarks: the gaps of the ring of bass in green on a pulsing circle round him.
func (g *Game) bossRingMarks(dst *ebiten.Image, r, k float64) {
	b := g.boss
	for ang := 0.0; ang < 2*math.Pi; ang += 0.06 {
		inGap := false
		for _, ga := range b.ring.gaps {
			if bossAngDiff(ang, ga) < b.ringHalf() {
				inGap = true
			}
		}
		c := rgba(0xff3a2a, uint8(90+110*k))
		rr := r
		if inGap {
			c = rgba(0x3aff6a, uint8(150+100*k))
			rr = r + 3
		}
		g.bossDot(dst, b.pos.X+math.Cos(ang)*rr, b.pos.Y+math.Sin(ang)*rr, c)
	}
	// and a ray to the middle of every gap, so it can be seen from far away
	for _, ga := range b.ring.gaps {
		for d := 60.0; d < 200; d += 8 {
			g.bossDot(dst, b.pos.X+math.Cos(ga)*d, b.pos.Y+math.Sin(ga)*d, rgba(0x3aff6a, uint8(60+100*k)))
		}
	}
}

// bossSweepMarks: the line a laser starts from (red dashes), its gaps (green) and the direction it will take (chevrons).
func (g *Game) bossSweepMarks(dst *ebiten.Image, s bossSweep, a Rect, k float64) {
	lo, hi := a.X, a.X+a.W
	if s.vertical {
		lo, hi = a.Y, a.Y+a.H
	}
	segs := bossGapSegs(lo, hi, s.gaps, s.half)
	at := func(along float64) Vec {
		if s.vertical {
			return Vec{a.X + 6, along}
		}
		return Vec{along, a.Y + 6}
	}
	for d := lo; d <= hi; d += 6 {
		p := at(d)
		inGap := true
		for _, sg := range segs {
			if d >= sg[0] && d <= sg[1] {
				inGap = false
			}
		}
		if inGap {
			g.bossDot(dst, p.X, p.Y, rgba(0x3aff6a, 235))
			if s.vertical {
				g.bossDot(dst, p.X+3, p.Y, rgba(0x3aff6a, 235))
			} else {
				g.bossDot(dst, p.X, p.Y+3, rgba(0x3aff6a, 235))
			}
		} else {
			g.bossDot(dst, p.X, p.Y, rgba(0xff3a2a, uint8(100+130*k)))
		}
	}
	for i := 1; i <= 3; i++ { // the direction: three chevrons running into the square
		off := float64(i)*14 + math.Mod(g.time*40, 14)
		for d := lo + 20; d <= hi-20; d += 90 {
			p := at(d)
			if s.vertical {
				g.bossDot(dst, p.X+off, p.Y, rgba(0xff3a2a, 120))
			} else {
				g.bossDot(dst, p.X, p.Y+off, rgba(0xff3a2a, 120))
			}
		}
	}
}

// bossGapSegs: the stretches of lo..hi that a beam covers once the gaps (centre +/- half) are taken out.
func bossGapSegs(lo, hi float64, gaps []float64, half float64) [][2]float64 {
	gs := append([]float64(nil), gaps...)
	sort.Float64s(gs)
	var out [][2]float64
	at := lo
	for _, c := range gs {
		if c-half > at {
			out = append(out, [2]float64{at, c - half})
		}
		at = math.Max(at, c+half)
	}
	if at < hi {
		out = append(out, [2]float64{at, hi})
	}
	return out
}

// drawBossMark: the "!" of a dancer about to come out.
func (g *Game) drawBossMark(dst *ebiten.Image, p Vec) {
	x, y := g.wx(p.X), g.wy(p.Y)
	fillRect(dst, x-8, y-3, 16, 6, rgba(0xf0c030, 90))
	w, h := g.bubbleFor("!", 2, 5, 3, true)
	bx, by := math.Round(x-w/2), math.Round(y-26-h)
	fillRect(dst, bx-1, by-1, w+2, h+2, rgba(0x000000, 255))
	fillRect(dst, bx, by, w, h, rgb(0xf0c030))
	g.textInBox(dst, "!", bx, by, w, h, rgb(0x15151b), 2, false)
}

// bossRing: a ring on the floor that fills up as the moment comes (the drop). locked: it does not follow any more.
func (g *Game) bossRing(dst *ebiten.Image, at Vec, rad, fill float64, locked bool) {
	a := uint8(110 + 110*fill)
	if locked && int(g.time*14)%2 == 0 {
		a = 255
	}
	col := rgba(0xff3a2a, a)
	for ang := 0.0; ang < 2*math.Pi; ang += 0.1 {
		g.bossDot(dst, at.X+math.Cos(ang)*rad, at.Y+math.Sin(ang)*rad, col)
	}
	fr := rad * fill
	for ang := 0.0; ang < 2*math.Pi; ang += 0.25 {
		for r := 0.0; r < fr; r += 3 {
			g.bossDot(dst, at.X+math.Cos(ang)*r, at.Y+math.Sin(ang)*r, rgba(0xff4a30, uint8(60+70*fill)))
		}
	}
}

// ---- the things in the air --------------------------------------------------------------------------------------

func (g *Game) drawBossDisc(dst *ebiten.Image, d bossDisc) {
	x, y := g.wx(d.pos.X), g.wy(d.pos.Y)
	fillRect(dst, x-5, y-1, 10, 3, rgba(0x000000, 70))
	cy := y - 12
	for dy := -8; dy <= 8; dy++ { // a record: black disc, grooves, a label that spins
		w := math.Floor(math.Sqrt(math.Max(0, 81-float64(dy*dy))))
		fillRect(dst, x-w, cy+float64(dy), 2*w+1, 1, rgb(0x15151b))
	}
	for dy := -6; dy <= 6; dy++ {
		w := math.Floor(math.Sqrt(math.Max(0, 49-float64(dy*dy))))
		fillRect(dst, x-w, cy+float64(dy), 1, 1, rgb(0x34344a))
		fillRect(dst, x+w, cy+float64(dy), 1, 1, rgb(0x34344a))
	}
	lab := bossPink
	if int(d.t*8)%2 == 0 {
		lab = bossCyan
	}
	fillRect(dst, x-2, cy-2, 5, 5, lab)
	fillRect(dst, x, cy, 1, 1, rgb(0x15151b))
	fillRect(dst, x-6, cy-6, 3, 1, rgb(0xd8d8e8)) // a glint
	g.hudTouch(x-9, cy-9, x+9, y+2)
}

// drawBossBeams: the lasers that sweep (red glow, white core), with the gaps left open.
func (g *Game) drawBossBeams(dst *ebiten.Image) {
	b := g.boss
	a := b.def.arena
	for _, s := range b.sweeps {
		if b.stT < s.delay || s.pos > g.bossSweepEnd(s) {
			continue
		}
		lo, hi := a.X, a.X+a.W
		if s.vertical {
			lo, hi = a.Y, a.Y+a.H
		}
		for _, sg := range bossGapSegs(lo, hi, s.gaps, s.half) {
			if s.vertical {
				fillRect(dst, g.wx(s.pos)-4, g.wy(sg[0]), 8, sg[1]-sg[0], rgba(0xff2a3a, 150))
				fillRect(dst, g.wx(s.pos)-1, g.wy(sg[0]), 3, sg[1]-sg[0], rgb(0xffffff))
			} else {
				fillRect(dst, g.wx(sg[0]), g.wy(s.pos)-4, sg[1]-sg[0], 8, rgba(0xff2a3a, 150))
				fillRect(dst, g.wx(sg[0]), g.wy(s.pos)-1, sg[1]-sg[0], 3, rgb(0xffffff))
			}
		}
	}
}

// drawBossMinion: a dancer running at a player.
func (g *Game) drawBossMinion(dst *ebiten.Image, m *bossMinion) {
	b := g.boss
	if m.draw != nil {
		m.draw(g, dst, m)
		return
	}
	cs := b.dancerCS[m.style%len(b.dancerCS)]
	anim, ph := AnimRun, g.time*8+float64(m.style)
	g.drawActor(dst, cs, anim, ph, m.pos, m.dir, 0, false)
	if int(g.time*8)%2 == 0 { // the glitter
		fillRect(dst, g.wx(m.pos.X)+float64(m.style*3-3), g.wy(m.pos.Y)-34, 2, 2, bossGold)
	}
}

// ---- the bar, the banners ---------------------------------------------------------------------------------------

// drawBossUI: the bar of his life at the top, the phase and the banners.
func (g *Game) drawBossUI(dst *ebiten.Image) {
	b := g.boss
	if b == nil || g.mode == ModeMenu {
		return
	}
	if b.phase >= bpJump && b.phase < bpDone {
		if b.tw != nil {
			g.drawTwinBar(dst)
		} else {
			g.drawBossBar(dst)
		}
	}
	if b.bannerT > 0 && b.banner != "" {
		w, h := g.bubbleFor(b.banner, 2, 14, 7, true)
		x, y := math.Round((screenW-w)/2), 92.0
		fillRect(dst, x-2, y-2, w+4, h+4, rgba(0x000000, 255))
		fillRect(dst, x, y, w, h, rgba(0x0a0812, 235))
		fillRect(dst, x, y, w, 2, bossPink)
		g.textInBox(dst, b.banner, x, y, w, h, rgb(0xfff0a0), 2, true)
		if b.banner2 != "" {
			w2, h2 := g.bubbleFor(b.banner2, 1, 8, 4, true)
			x2, y2 := math.Round((screenW-w2)/2), y+h+10
			fillRect(dst, x2-1, y2-1, w2+2, h2+2, rgba(0x000000, 255))
			fillRect(dst, x2, y2, w2, h2, rgba(0x0a0812, 235))
			g.textInBox(dst, b.banner2, x2, y2, w2, h2, rgb(0xf0e0a0), 1, true)
		}
	}
}

func (g *Game) drawBossBar(dst *ebiten.Image) {
	b := g.boss
	n := b.maxHP
	segW := math.Floor((bossBarW - bossBarSegG*float64(n-1)) / float64(n)) // the bar keeps its width: more life, thinner segments
	segW = math.Min(segW, segW)
	w := segW*float64(n) + bossBarSegG*float64(n-1)
	bx := math.Round((screenW - w) / 2)
	fillRect(dst, bx-12, bossBarY, w+24, 52, rgba(0x05070e, 215))
	fillRect(dst, bx-12, bossBarY, w+24, 1, rgba(0xe83aa8, 220))
	g.drawText(dst, b.def.name, bx, bossBarY+6, rgb(0xf8c8f0), 1)
	cnt := itoa(maxI(b.hp, 0)) + "/" + itoa(n)
	g.drawText(dst, cnt, bx+w-g.textW(cnt, 1), bossBarY+6, rgb(0xf0e0a0), 1)
	for i := 0; i < n; i++ {
		x := bx + float64(i)*(segW+bossBarSegG)
		col := rgb(0x2a1238)
		if i < b.hp {
			col = rgb(0xc82a98)
			if b.flash > 0 {
				col = rgb(0xfff0c0)
			}
		}
		fillRect(dst, x, bossBarY+22, segW, 12, col)
		if i < b.hp {
			fillRect(dst, x, bossBarY+22, segW, 3, rgb(0xf06ac8))
		}
	}
	// the phase: three pips under the bar, the current one lit
	for i := 0; i < len(b.def.phases); i++ {
		c := rgb(0x3a2a48)
		if i <= b.ph {
			c = bossGold
		}
		fillRect(dst, math.Round(screenW/2-float64(len(b.def.phases)*16-2)/2)+float64(i)*16, bossBarY+40, 14, 4, c)
	}
}

// ---- the afro --------------------------------------------------------------------------------------------------------

// the ellipse (half width, half height) of each size of afro; size 6 is exaggerated on purpose
var bossAfroDims = [bossAfroMax + 1][2]float64{{0, 0}, {7, 6}, {9, 8}, {12, 10}, {15, 13}, {19, 16}, {24, 20}}

type bossAfroKey struct {
	size  int
	col   color.RGBA
	front bool
}

var bossAfroImgs = map[bossAfroKey]*ebiten.Image{}

// bossAfroColor: the hair of the player (a dark brown when he is bald or his hair is the colour of his skin).
func bossAfroColor(p *Player) color.RGBA {
	c := rgb(0x3a2214)
	if p != nil && p.cs != nil && p.cs.Spec != nil {
		s := p.cs.Spec
		if s.Hair2 != HairBald && s.Hair.A != 0 && s.Hair != s.Skin {
			c = s.Hair
		}
	}
	return c
}

// bossAfroImage: the afro of size n: the whole ball (front=false, drawn behind the head) or its top part (front=true,
// drawn over the head: it covers the hair of the character). Built once per size and colour.
func bossAfroImage(size int, col color.RGBA, front bool) *ebiten.Image {
	k := bossAfroKey{size, col, front}
	if im, ok := bossAfroImgs[k]; ok {
		return im
	}
	rx, ry := bossAfroDims[size][0], bossAfroDims[size][1]
	w, h := int(2*rx)+3, int(2*ry)+3
	b := newPix(w, h)
	cx, cy := float64(w)/2, float64(h)/2
	cut := h
	if front {
		cut = int(float64(h)/2 + ry*0.3 - 3) // the rows above the brow (the ball is centred a little above the head)
	}
	for y := 0; y < cut && y < h; y++ {
		for x := 0; x < w; x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			r := dx*dx + dy*dy
			if r > 1 {
				continue
			}
			c := col
			hh := phHash(x*7+size, y*13)
			switch {
			case r > 0.82 && dx+dy > 0: // the rim away from the light: dark
				c = bossAfroMix(col, rgb(0x000000), 0.35)
			case r > 0.82: // the rim facing the light: a bright line, so the ball reads against a dark floor
				c = bossAfroMix(col, rgb(0xfff0d8), 0.45)
			case hh%6 == 0: // curls that catch the light
				c = bossAfroMix(col, rgb(0xfff0d8), 0.3)
			case hh%5 == 0:
				c = bossAfroMix(col, rgb(0x000000), 0.28)
			}
			b.set(x, y, c)
		}
	}
	im := b.img()
	bossAfroImgs[k] = im
	return im
}

// bossAfroMix: c moved a fraction k towards to.
func bossAfroMix(c, to color.RGBA, k float64) color.RGBA {
	m := func(a, b uint8) uint8 { return uint8(float64(a)*(1-k) + float64(b)*k) }
	return color.RGBA{m(c.R, to.R), m(c.G, to.G), m(c.B, to.B), 255}
}

// bossAfroHead: where the head of the player is on the screen (the middle of the sprite's head).
func (g *Game) bossAfroHead(p *Player, pos Vec) (x, y float64) {
	st := 0
	if p.cs != nil && p.cs.Spec != nil {
		st = p.cs.Spec.Stature
	}
	return g.wx(pos.X), g.wy(pos.Y) - charBase + 14 + float64(st)
}

// bossAfroDraw paints the afro of player p over (front) or behind (back) his character at pos. Whole pixels, nearest.
func (g *Game) bossAfroDraw(dst *ebiten.Image, p *Player, pos Vec, front bool) {
	n := g.bossAfro(p)
	if n <= 0 || p.dead || p.knockT > 0 {
		return
	}
	col := bossAfroColor(p)
	im := bossAfroImage(n, col, front)
	rx, ry := bossAfroDims[n][0], bossAfroDims[n][1]
	hx0, hy0 := g.bossAfroHead(p, pos)
	w, h := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
	cx, cy := hx0, hy0-ry*0.3 // the ball is a little above the head
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(cx-w/2), math.Round(cy-h/2))
	dst.DrawImage(im, op)
	_ = rx
}

// ---- the new things of the fight --------------------------------------------------------------------------------------------

// drawBossSpeaker: a speaker that came up from the floor (a black cabinet, two cones, a light that blinks before every pulse).
func (g *Game) drawBossSpeaker(dst *ebiten.Image, s bossSpeaker) {
	b := g.boss
	x, y := math.Round(g.wx(s.pos.X)), math.Round(g.wy(s.pos.Y))
	fillRect(dst, x-9, y-2, 18, 4, rgba(0x000000, 90))
	fillRect(dst, x-8, y-24, 16, 24, rgb(0x15151b))
	fillRect(dst, x-8, y-24, 16, 1, rgb(0x4a4a5a))
	fillRect(dst, x-8, y-24, 1, 24, rgb(0x2a2a36))
	for _, cy := range []float64{-16, -7} {
		for dy := -4.0; dy <= 4; dy++ {
			w := math.Floor(math.Sqrt(math.Max(0, 20-dy*dy)))
			fillRect(dst, x-w, y+cy+dy, 2*w+1, 1, rgb(0x5a5a68))
		}
		fillRect(dst, x-1, y+cy-1, 3, 3, rgb(0x0a0a10))
	}
	glow := false
	t := b.stT - s.delay
	if b.st == bsAct {
		for _, p := range s.pulses {
			if (t >= p.at-bossSpkFlash && t < p.at) || p.on {
				glow = true
			}
		}
	}
	c := bossCyan
	if glow {
		c = bossGold
		if int(g.time*16)%2 == 0 {
			c = rgb(0xffffff)
		}
	}
	fillRect(dst, x-6, y-22, 12, 2, c)
	g.hudTouch(x-10, y-26, x+10, y+2)
}

// drawBossSpinBeams: the beams of the turning laser, with the safe ring left open (red glow, white core).
func (g *Game) drawBossSpinBeams(dst *ebiten.Image) {
	b := g.boss
	s := &b.spin
	for k := 0; k < s.n; k++ {
		ang := s.angleOf(k)
		for d := 12.0; d <= bossSpinLen; d += 2 {
			if math.Abs(d-s.safeR) <= s.safeHW {
				continue
			}
			x, y := g.wx(s.c.X+math.Cos(ang)*d), g.wy(s.c.Y+math.Sin(ang)*d)
			fillRect(dst, math.Round(x)-3, math.Round(y)-3, 6, 6, rgba(0xff2a3a, 150))
			fillRect(dst, math.Round(x)-1, math.Round(y)-1, 3, 3, rgb(0xffffff))
		}
	}
}

// drawBossShieldFx: the shield of the reaction (a dome of light over him) and the smoke of the teleport.
func (g *Game) drawBossShieldFx(dst *ebiten.Image) {
	b := g.boss
	x, y := g.wx(b.pos.X), g.wy(b.pos.Y)-34
	if b.shieldT > 0 && b.st != bsTele {
		a := uint8(90 + 90*math.Abs(math.Sin(g.time*9)))
		for ang := 0.0; ang < 2*math.Pi; ang += 0.09 {
			fillRect(dst, math.Round(x+math.Cos(ang)*30)-1, math.Round(y+math.Sin(ang)*40)-1, 3, 3, rgba(0x58e8ff, a))
		}
		g.bossLabel(dst, tr("ESCUDO"), x, y-46, bossCyan)
	}
	if b.st == bsTele && b.stT < bossTeleDis { // smoke
		for i := 0; i < 6; i++ {
			a := g.time*3 + float64(i)
			fillRect(dst, math.Round(x+math.Cos(a)*14*float64(i%3+1)/2), math.Round(y+10-b.stT*30-float64(i)*5), 4, 4, rgba(0xe83aa8, 140))
		}
	}
}
