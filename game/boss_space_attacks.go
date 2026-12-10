package game

import (
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// The five attacks of DJ SUPERNOVA (boss_space.go), rows of the table bossAttacks (boss_attacks.go). Every one has a WARNING of at
// least 1.3 s (never under 0.5 s), then the attack and then he is dizzy 1.5-2.2 s. Nothing here needs the level of the station: they
// use the arena and the stage (the console) of the boss they run for, so they also run in any other arena.
//
//	baMeteors     round shadows grow on the floor (the first one under you, so you have to move); then the rocks fall one by one.
//	baGravity     gravity pulls everybody to the console while a laser turns round it; the GREEN RING is the one place it misses.
//	baBlackHole   a black hole opens and drags (never faster than you walk): do not touch the core.
//	baClones      three holograms and the real one run at you: the holograms have NO SHADOW; a blow dissolves them (no damage to
//	              him, they do not count); only the real one takes the blow, and only when he is dizzy.
//	baTeleBehind  he vanishes in smoke and falls BEHIND you: the red ring shows where, it stops following before the fall.
// The gravity of the twist of the station (twist_zerog.go) is switched off while he fights.
// ---------------------------------------------------------------------------

const (
	supMeteorR   = 28.0 // the shadow and the reach of the crash
	supMeteorGap = 0.26 // seconds between two crashes
	supMeteorMin = 58.0 // two shadows are at least this far apart
	supMeteorFly = 0.45 // seconds the rock is seen falling
	supGravR     = 100.0
	supGravHW    = 20.0 // the green ring: radius +/- this
	supBeamIn    = 30.0
	supBeamLen   = 180.0
	supBeamHalf  = 6.5
	supGravPull  = 22.0 // px/s: always less than the 46 of the player
	supGravTime  = 2.2  // seconds of pulling at the start of the attack
	supHoleR     = 120.0
	supHoleCore  = 15.0
	supHolePull  = 34.0
	supHoleEdge  = 8.0
	supCloneR    = 67.0 // the four slots: the corners of a square round the console
	supCloneSpd  = 24.0
	supCloneTime = 3.2
	supFakeHurt  = 13.0
	supFakeHit   = 30.0 // the reach of a blow on a hologram
	supBehindK   = 0.58 // share of the warning when the ring stops following (and he starts to fall)
	supFallH     = 150.0
)

// supPhase: the numbers of each phase for the attacks of DJ SUPERNOVA.
type supPhase struct {
	meteors  int     // rocks
	beams    int     // arms of the turning laser
	omega    float64 // radians per second of the laser
	holeTime float64 // seconds the black hole lasts
	holeMove float64 // px/s it drifts towards the nearest player
}

var supPhases = [4]supPhase{
	{5, 1, 0.75, 3.0, 8},
	{7, 1, 0.9, 3.4, 10},
	{9, 2, 0.9, 3.8, 12},
	{11, 2, 1.05, 4.0, 14},
}

func supPh(b *bossState) supPhase { return supPhases[clampI(b.ph, 0, len(supPhases)-1)] }

type supMeteor struct {
	pos  Vec
	at   float64 // second of the attack it crashes
	boom float64 // seconds since it crashed (-1: not yet)
}

type supFake struct {
	pos   Vec
	dir   Dir
	t     float64
	gone  bool
	goneT float64
}

// supFx: what the attacks of DJ SUPERNOVA keep (bossState.sp).
type supFx struct {
	meteors []supMeteor
	// gravity: the centre, the angle of the laser, the way it turns, the time still pulling
	gOn   bool
	gC    Vec
	gA0   float64
	gAng  float64
	gDir  float64
	gPull float64
	// the black hole
	hOn  bool
	hPos Vec
	hT   float64
	// clones: the four slots, which one is the real, the holograms
	slots    []Vec
	realSlot int
	fakes    []*supFake
	// he falls behind you
	lock   Vec
	hidden bool    // the smoke has eaten him: he is not drawn
	lift   float64 // height of his fall (px, screen)
	alpha  float64 // while he dissolves
	landed float64 // flash of the crash
	// the shield of the booth: where its turn is
	turn float64
}

func (b *bossState) supfx() *supFx {
	if b.sp == nil {
		b.sp = &supFx{alpha: 1}
	}
	return b.sp
}

func init() {
	bossAttacks[baMeteors] = &bossAttack{name: "meteors", warn: 1.3, act: 2.0, stun: 1.6, windBegin: meteorsWindBegin, actBegin: meteorsActBegin,
		actTick: meteorsActTick, floor: floorMeteors, windPose: AnimCheer, actPose: AnimPoint}
	bossAttacks[baGravity] = &bossAttack{name: "gravity", warn: 1.6, act: 3.6, stun: 2.0, windBegin: gravityWindBegin, actBegin: gravityActBegin,
		actTick: func(g *Game, dt float64) bool { return g.boss.stT >= bossAttacks[baGravity].act }, floor: floorGravity, windPose: AnimCheer, actPose: AnimCheer}
	bossAttacks[baBlackHole] = &bossAttack{name: "blackhole", warn: 1.5, act: 3.0, stun: 1.8, windBegin: holeWindBegin, actBegin: holeActBegin,
		actTick: holeActTick, floor: floorHole, windPose: AnimPoint, actPose: AnimCheer}
	bossAttacks[baClones] = &bossAttack{name: "clones", warn: 1.4, act: supCloneTime, stun: 2.2, windBegin: clonesWindBegin, actBegin: clonesActBegin,
		actTick: clonesActTick, floor: floorClones, windPose: AnimDJ, actPose: AnimWalk}
	bossAttacks[baTeleBehind] = &bossAttack{name: "behind", warn: 1.4, act: 0.4, stun: 1.8, windBegin: behindWindBegin, windTick: behindWindTick,
		actBegin: behindActBegin, floor: floorBehind, windPose: AnimCrouch, actPose: AnimPunch}
}

// ---- helpers ---------------------------------------------------------------------------------------------------------------

func (g *Game) supFreeSpot(q Vec) bool { return g.lvl.Free(q) && !g.lvl.SolidP(q.X, q.Y) }

// supMove: p one step towards (to) on free floor of the arena (a, tried straight and then sliding along each axis); false when
// it could not move at all.
func (g *Game) supMove(p *Vec, to Vec, step float64, a Rect) bool {
	d := dist(*p, to)
	if d < 0.01 || step <= 0 {
		return false
	}
	step = math.Min(step, d)
	dx, dy := (to.X-p.X)/d*step, (to.Y-p.Y)/d*step
	for _, c := range []Vec{{p.X + dx, p.Y + dy}, {p.X + dx, p.Y}, {p.X, p.Y + dy}} {
		if c != *p && a.Has(c.X, c.Y) && g.supFreeSpot(c) {
			*p = c
			return true
		}
	}
	return false
}

// supPullTo drags player pl towards c (px/s), never into a wall or out of the arena.
func (g *Game) supPullTo(pl *Player, c Vec, speed, dt float64) {
	g.supMove(&pl.pos, c, speed*dt, g.boss.def.arena.Grow(-4))
}

// ---- meteors ---------------------------------------------------------------------------------------------------------------

func meteorsWindBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	n := supPh(b).meteors
	a := b.def.arena.Grow(-32)
	zone := b.def.stage.Grow(supMeteorR + 6)
	fx.meteors = nil
	ok := func(q Vec) bool {
		if !a.Has(q.X, q.Y) || !g.supFreeSpot(q) || zone.Has(q.X, q.Y) {
			return false
		}
		for _, m := range fx.meteors {
			if dist(m.pos, q) < supMeteorMin {
				return false
			}
		}
		return true
	}
	add := func(q Vec) { fx.meteors = append(fx.meteors, supMeteor{pos: q, boom: -1}) }
	for _, pl := range g.bossTargets() { // the first one lands on each player (a few steps off, so he has to move)
		for tries := 0; tries < 40; tries++ {
			ang := b.rng.Float64() * 2 * math.Pi
			off := 6 + b.rng.Float64()*20
			if q := (Vec{pl.pos.X + math.Cos(ang)*off, pl.pos.Y + math.Sin(ang)*off}); ok(q) {
				add(q)
				break
			}
		}
	}
	for tries := 0; tries < 600 && len(fx.meteors) < n; tries++ {
		if q := (Vec{a.X + b.rng.Float64()*a.W, a.Y + b.rng.Float64()*a.H}); ok(q) {
			add(q)
		}
	}
	// they crash in a random order, one every supMeteorGap
	order := b.rng.Perm(len(fx.meteors))
	for i, k := range order {
		fx.meteors[k].at = 0.1 + float64(i)*supMeteorGap/g.bossSpeedK()
	}
	g.snd.Play("whoosh")
}

func meteorsActBegin(g *Game) { g.snd.Play("boom") }

func meteorsActTick(g *Game, dt float64) bool {
	b := g.boss
	fx := b.supfx()
	last := 0.0
	for _, m := range fx.meteors {
		last = math.Max(last, m.at)
	}
	return b.stT >= last+0.5
}

// supMeteorsTick: the rocks crash at their second (every frame of the attack) and hurt whoever stands in the shadow.
func (g *Game) supMeteorsTick(dt float64) {
	b := g.boss
	fx := b.supfx()
	for i := range fx.meteors {
		m := &fx.meteors[i]
		if m.boom >= 0 {
			m.boom += dt
			continue
		}
		if b.st != bsAct || b.stT < m.at {
			continue
		}
		m.boom = 0
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.18)
		g.burst(Vec{m.pos.X, m.pos.Y - 2}, 16, 100, rgb(0xff9a30), 0.5, 2, 40)
		g.burst(Vec{m.pos.X, m.pos.Y - 2}, 10, 80, rgb(0x6a5a88), 0.7, 3, -10)
		for _, pl := range g.bossTargets() {
			if dist(pl.pos, m.pos) < supMeteorR {
				g.bossHurt(pl, m.pos, baMeteors)
			}
		}
	}
}

// ---- gravity ---------------------------------------------------------------------------------------------------------------

func gravityWindBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	fx.gC = b.def.stage.Center()
	fx.gDir = 1
	if b.rng.Intn(2) == 0 {
		fx.gDir = -1
	}
	fx.gA0 = b.rng.Float64() * 2 * math.Pi
	fx.gAng, fx.gOn, fx.gPull = fx.gA0, false, 0
	g.sfxOnce("zerog_alarm", zgAlarmSound) // the alarm of the zero gravity of the station
	g.snd.Play("zerog_alarm")
}

func gravityActBegin(g *Game) {
	fx := g.boss.supfx()
	fx.gOn, fx.gAng, fx.gPull = true, fx.gA0, supGravTime
	g.snd.Play("zap")
}

// supBeamAngle: the angle of arm k of the turning laser.
func (fx *supFx) beamAngle(k, n int) float64 {
	return fx.gAng + float64(k)*2*math.Pi/float64(maxI(1, n))
}

func (g *Game) supGravityTick(dt float64) {
	b := g.boss
	fx := b.supfx()
	if !fx.gOn || b.atk != baGravity || b.st != bsAct {
		return
	}
	k := g.bossSpeedK()
	ph := supPh(b)
	fx.gAng += fx.gDir * ph.omega * k * dt
	pulling := fx.gPull > 0
	if pulling {
		fx.gPull -= dt
	}
	for _, pl := range g.bossTargets() {
		if pulling && dist(pl.pos, fx.gC) > 40 {
			g.supPullTo(pl, fx.gC, supGravPull*k, dt)
		}
		d := dist(pl.pos, fx.gC)
		if d < supBeamIn || d > supBeamLen || math.Abs(d-supGravR) <= supGravHW {
			continue
		}
		th := g.bossAngleTo(fx.gC, pl.pos)
		for i := 0; i < ph.beams; i++ {
			if bossAngDiff(th, fx.beamAngle(i, ph.beams))*d < supBeamHalf {
				g.bossHurt(pl, fx.gC, baGravity)
				break
			}
		}
	}
}

// ---- black hole ------------------------------------------------------------------------------------------------------------

func holeWindBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	a := b.def.arena.Grow(-50)
	zone := b.def.stage.Grow(40)
	near := g.bossNearTarget(b.pos)
	best, bd := Vec{}, -1.0
	fx.hOn, fx.hT = false, 0
	for tries := 0; tries < 300; tries++ {
		q := Vec{a.X + b.rng.Float64()*a.W, a.Y + b.rng.Float64()*a.H}
		if !g.supFreeSpot(q) || zone.Has(q.X, q.Y) {
			continue
		}
		d := dist(q, near.pos)
		if d >= 100 && d <= 190 {
			best, bd = q, d
			break
		}
		if d >= 70 && d > bd {
			best, bd = q, d
		}
	}
	if bd < 0 {
		best = g.lvl.NearestFree(Vec{near.pos.X + 100, near.pos.Y})
	}
	fx.hPos = best
	g.snd.Play("whoosh")
}

func holeActBegin(g *Game) {
	fx := g.boss.supfx()
	fx.hOn, fx.hT = true, 0
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.2)
}

func holeActTick(g *Game, dt float64) bool {
	b := g.boss
	if b.stT >= supPh(b).holeTime {
		b.supfx().hOn = false
		g.burst(Vec{b.supfx().hPos.X, b.supfx().hPos.Y - 4}, 18, 90, rgb(0x9a6aff), 0.6, 2, 0)
		return true
	}
	return false
}

func (g *Game) supHoleTick(dt float64) {
	b := g.boss
	fx := b.supfx()
	if !fx.hOn || b.atk != baBlackHole || b.st != bsAct {
		return
	}
	k := g.bossSpeedK()
	fx.hT += dt
	if near := g.bossNearTarget(fx.hPos); near != nil && !near.dead { // it drifts slowly after the nearest one
		g.supMove(&fx.hPos, near.pos, supPh(b).holeMove*k*dt, b.def.arena.Grow(-30))
	}
	for _, pl := range g.bossTargets() {
		d := dist(pl.pos, fx.hPos)
		if d >= supHoleR {
			continue
		}
		if d < supHoleCore {
			g.bossHurt(pl, fx.hPos, baBlackHole)
			continue
		}
		v := supHoleEdge + (supHolePull-supHoleEdge)*(1-d/supHoleR)
		g.supPullTo(pl, fx.hPos, v*k, dt)
	}
}

// ---- clones ----------------------------------------------------------------------------------------------------------------

func clonesWindBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	c := b.def.stage.Center()
	fx.slots = nil
	for _, sg := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		q := bossLow(Vec{c.X + sg[0]*supCloneR, c.Y + sg[1]*supCloneR})
		if !g.supFreeSpot(q) {
			q = bossLow(g.lvl.NearestFree(q))
		}
		fx.slots = append(fx.slots, q)
	}
	fx.realSlot = b.rng.Intn(len(fx.slots))
	fx.fakes = nil
	g.snd.Play("zap")
}

func clonesActBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	g.snd.Play("whoosh")
	for i, q := range fx.slots {
		if i == fx.realSlot {
			g.burst(Vec{b.pos.X, b.pos.Y - 30}, 12, 70, rgb(0x18d8e8), 0.6, 3, -20) // he leaves where he was
			b.pos = q
			continue
		}
		fx.fakes = append(fx.fakes, &supFake{pos: q, dir: DirDown})
	}
	g.burst(Vec{b.pos.X, b.pos.Y - 30}, 12, 70, rgb(0x18d8e8), 0.6, 3, -20)
}

func clonesActTick(g *Game, dt float64) bool { return g.boss.stT >= supCloneTime }

// supDisperse: a hologram dissolves (a blow, or it touched somebody, or the attack is over).
func (g *Game) supDisperse(f *supFake, spark bool) {
	if f.gone {
		return
	}
	f.gone, f.goneT = true, 0
	if spark {
		g.snd.Play("zap")
	}
	g.burst(Vec{f.pos.X, f.pos.Y - 30}, 14, 80, rgb(0x58e8ff), 0.5, 2, 30)
	g.burst(Vec{f.pos.X, f.pos.Y - 30}, 8, 60, rgb(0xe83aa8), 0.5, 2, 30)
}

// supClonesTick: the real one and the holograms run at the nearest player during the attack; the holograms stay while he is
// dizzy and dissolve when he is not (every frame).
func (g *Game) supClonesTick(dt float64) {
	b := g.boss
	fx := b.supfx()
	if len(fx.fakes) == 0 {
		return
	}
	live := b.phase == bpFight && b.atk == baClones && (b.st == bsAct || b.st == bsStun)
	k := g.bossSpeedK()
	a := b.def.arena.Grow(-8)
	keep := fx.fakes[:0]
	for _, f := range fx.fakes {
		f.t += dt
		if f.gone {
			f.goneT += dt
			if f.goneT < 0.45 {
				keep = append(keep, f)
			}
			continue
		}
		if !live {
			g.supDisperse(f, false)
			keep = append(keep, f)
			continue
		}
		if b.st == bsAct {
			if tgt := g.bossNearTarget(f.pos); tgt != nil && !tgt.dead {
				g.supMove(&f.pos, tgt.pos, supCloneSpd*k*dt, a)
				if tgt.pos.X > f.pos.X {
					f.dir = DirRight
				} else {
					f.dir = DirLeft
				}
				if dist(tgt.pos, f.pos) < supFakeHurt { // it touches him: a blow, and the hologram is gone
					g.bossHurt(tgt, f.pos, baClones)
					g.supDisperse(f, true)
				}
			}
		}
		keep = append(keep, f)
	}
	fx.fakes = keep
	// the real one runs too (he stops short, as he always does)
	if b.phase == bpFight && b.atk == baClones && b.st == bsAct {
		if tgt := g.bossNearTarget(b.pos); tgt != nil && !tgt.dead && dist(b.pos, tgt.pos) > 22 {
			if g.supMove(&b.pos, tgt.pos, supCloneSpd*k*dt, a) {
				b.moving = true
				b.walk += dt * 5
			}
			b.face = 1
			if tgt.pos.X < b.pos.X {
				b.face = -1
			}
		}
	}
}

// supStab: a blow of player p on a hologram (called by bossStab): it dissolves, nothing else happens (no life, no points).
// When the real one is nearer the blow is his (the normal rule: armour or damage).
func supStab(g *Game, p *Player) bool {
	b := g.boss
	if b == nil || b.sp == nil {
		return false
	}
	var best *supFake
	bd := 1e9
	for _, f := range b.sp.fakes {
		if d := dist(p.pos, f.pos); !f.gone && d < supFakeHit && d < bd {
			best, bd = f, d
		}
	}
	if best == nil {
		return false
	}
	if b.phase == bpFight && b.st != bsTele && dist(p.pos, b.pos) < bd {
		return false
	}
	g.supDisperse(best, true)
	return true
}

// ---- he falls behind you ---------------------------------------------------------------------------------------------------

// supBehind: the place behind player pl (the side he does not look at), on free floor of the arena.
func (g *Game) supBehind(pl *Player) Vec {
	b := g.boss
	a := b.def.arena.Grow(-26)
	v := dirVec(pl.dir)
	zone := b.def.stage.Grow(24)
	for _, s := range []float64{1, -1} { // behind; when there is a wall behind, the other side
		q := Vec{clampF(pl.pos.X-v.X*s*40, a.X, a.X+a.W), clampF(pl.pos.Y-v.Y*s*40, a.Y, a.Y+a.H)}
		if g.supFreeSpot(q) && !zone.Has(q.X, q.Y) && dist(q, pl.pos) > 22 {
			return q
		}
	}
	return g.lvl.NearestFree(Vec{clampF(pl.pos.X-v.X*40, a.X, a.X+a.W), clampF(pl.pos.Y-v.Y*40+30, a.Y, a.Y+a.H)})
}

func behindWindBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	b.from = b.pos
	fx.lock = bossLow(g.supBehind(g.bossNearTarget(b.pos)))
	fx.hidden, fx.lift, fx.alpha = false, 0, 1
	g.snd.Play("whoosh")
	g.burst(Vec{b.pos.X, b.pos.Y - 30}, 16, 70, rgb(0x18d8e8), 0.7, 3, -30)
}

// behindWindTick: he dissolves (first 12 %), is gone while the ring follows you, and when the ring stops he falls from above.
func behindWindTick(g *Game, dt float64) {
	b := g.boss
	fx := b.supfx()
	k := b.stT / g.bossWarn(baTeleBehind)
	switch {
	case k < 0.12:
		fx.hidden, fx.alpha = false, 1-k/0.12
	case k < supBehindK:
		fx.hidden, fx.alpha = true, 0
		if p := g.nearestPlayer(b.pos); p != nil && !p.dead {
			fx.lock = bossLow(g.supBehind(p))
		}
	default:
		u := math.Min(1, (k-supBehindK)/(1-supBehindK))
		fx.hidden, fx.alpha = false, 1
		fx.lift = supFallH * (1 - u*u)
		b.pos, b.air = fx.lock, u > 0
	}
}

func behindActBegin(g *Game) {
	b := g.boss
	fx := b.supfx()
	b.air, fx.hidden, fx.lift, fx.alpha = false, false, 0, 1
	b.pos = fx.lock
	fx.landed = 0.4
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.45)
	g.burst(Vec{b.pos.X, b.pos.Y - 2}, 26, 120, rgb(0xf0e6d0), 0.6, 2, 60)
	g.burst(Vec{b.pos.X, b.pos.Y - 2}, 16, 100, rgb(0x18d8e8), 0.6, 2, -20)
	for _, pl := range g.bossTargets() {
		if dist(pl.pos, b.pos) < bossDropR {
			g.bossHurt(pl, b.pos, baTeleBehind)
		}
	}
}

// ---- the frame: every frame of the party of the boss ---------------------------------------------------------------------------------

// supTick: what runs by itself every frame (the def's tick hook): the station's own zero gravity is off while he fights, the
// meteors, the gravity, the black hole and the holograms move and hurt.
func supTick(g *Game, dt float64) {
	b := g.boss
	fx := b.supfx()
	fx.turn += dt
	if fx.landed > 0 {
		fx.landed -= dt
	}
	if g.bossArena && zgLive != nil && zgLive.lvl == g.lvl { // the twist of the station: no floating while the DJ fights
		zgLive.phase = zgWait
		zgLive.i = len(zgLive.at)
	}
	if b.phase != bpFight {
		return
	}
	g.supMeteorsTick(dt)
	g.supGravityTick(dt)
	g.supHoleTick(dt)
	g.supClonesTick(dt)
}

// supClear (the def's clear hook): the effects of the attacks go; the holograms are the attack's own business (they stay while he
// is dizzy), unless all is true.
func supClear(b *bossState, all bool) {
	fx := b.sp
	if fx == nil {
		return
	}
	fx.meteors, fx.gOn, fx.hOn = nil, false, false
	fx.hidden, fx.lift, fx.alpha = false, 0, 1
	if all {
		fx.fakes = nil
	}
}

// supSortedFakes: the holograms from back to front (drawing).
func (fx *supFx) sortedFakes() []*supFake {
	out := append([]*supFake(nil), fx.fakes...)
	sort.Slice(out, func(i, j int) bool { return out[i].pos.Y < out[j].pos.Y })
	return out
}
