package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The attacks of the DJ bosses (boss_core.go) as a TABLE: bossAttacks[id] is a row of functions {windBegin, windTick, actBegin,
// actTick, floor} (the plan of the bosses recommended it, like the attacks of Satan). A new boss reuses the rows it likes in
// its phases (bossPhaseDef.attacks) and adds its own: a new constant before baN (boss_core.go) and a row in an init().
// Every attack has a WARNING (bsWind: marks on the floor, his arms up; never under 0.5 s), then the attack (bsAct) and then he
// is dizzy (bsStun). The numbers of each phase are in bossPhaseDef.
//
//	baDiscs     he throws records along the red lines; they bounce on the edge of the square and on the booth.
//	baWoofer    a ring of bass runs out from him: it hits whoever it crosses, except in the GREEN GAPS shown before.
//	baLasers    beams sweep the floor (across, then along): they hit everybody except in the GREEN GAPS shown before.
//	baDancers   dancers come out of the sides and run at the players: one blow kills them, they do not count for the win.
//	baDrop      he leaps and lands where the red ring is; the ring stops following the player before the landing.
//	baFan       (new) a fan of records with ONE EMPTY LANE, green, towards you; the second fan (phase 3) is shown first.
//	baSpeakers  (new) speakers come up (marked) and pulse rings of bass, each flashing before it; keep out of the rings.
//	baSpin      (new) he runs to a side and turns beams round him; the GREEN RING between his feet and the tips is safe.
//	baScream    (new, the reaction to 3 blows in a row) a white wave that pushes without any damage and leaves him dizzy.
// ---------------------------------------------------------------------------

const (
	bossDiscSpeed   = 112.0
	bossDiscR       = 11.0
	bossRingSpeed   = 190.0
	bossRingMax     = 340.0
	bossSweepSpeed  = 190.0
	bossSweepDelay  = 1.25
	bossSweepHalf   = 7.0  // the beam is 14 px thick
	bossGapHalf     = 48.0 // half the width of a gap in a laser
	bossDancerSpeed = 36.0
	bossDancerLife  = 9.0
	bossDancersMax  = 4
	bossDropR       = 34.0
	bossFanStep     = 0.30 // radians between two lanes of the fan
	bossFanSecond   = 1.8  // second of the attack when the second fan flies (its lines show from 0.7: 1.1 s of warning)
	bossFanPreview  = 0.7
	bossSpkR        = 66.0 // the rings of a speaker grow to this
	bossSpkSpeed    = 150.0
	bossSpkFlash    = 0.8 // a speaker glows this long before every pulse
	bossSpkPulse0   = 1.0 // seconds after it starts for the first pulse, then every bossSpkEvery
	bossSpkEvery    = 1.2
	bossSpinSpeed   = 0.95 // radians per second
	bossSpinLen     = 130.0
	bossSpinHalf    = 6.5
	bossSpinSafeR   = 58.0
	bossSpinSafeHW  = 17.0
	bossScreamR     = 130.0
	bossScreamPush  = 80.0
)

// bossAttack: one row of the table of attacks.
type bossAttack struct {
	name            string
	warn, act, stun float64                                     // the warning, the attack and the stun after it (seconds)
	windBegin       func(g *Game)                               // the warning starts: what will be shown is decided now
	windTick        func(g *Game, dt float64)                   // every frame of the warning (nil: he only looks at the player)
	actBegin        func(g *Game)                               // the attack starts
	actTick         func(g *Game, dt float64) bool              // every frame of the attack; true when it is over (nil: after act seconds)
	floor           func(g *Game, dst *ebiten.Image, k float64) // the marks on the floor of the warning and of the attack (k: 0..1 of the warning)
	windPose        int                                         // the animation of the warning and of the attack
	actPose         int
}

// bossAttacks: indexed by bossAtk; filled in init() (the functions use the table: a var initialiser would be a cycle).
var bossAttacks [baN]*bossAttack

func init() {
	bossAttacks[baDiscs] = &bossAttack{name: "discs", warn: 1.0, act: 3.0, stun: 1.3, windBegin: discsWindBegin, actBegin: discsActBegin,
		actTick: discsActTick, floor: floorDiscs, windPose: AnimDJ, actPose: AnimPunch}
	bossAttacks[baWoofer] = &bossAttack{name: "woofer", warn: 1.3, act: 1.7, stun: 1.8, windBegin: wooferWindBegin, actBegin: wooferActBegin,
		actTick: func(g *Game, dt float64) bool { return !g.boss.ring.on }, floor: floorWoofer, windPose: AnimCrouch, actPose: AnimPunch}
	bossAttacks[baLasers] = &bossAttack{name: "lasers", warn: 1.5, act: 0, stun: 1.6, windBegin: lasersWindBegin, actBegin: lasersActBegin,
		actTick: lasersActTick, floor: floorLasers, windPose: AnimCheer, actPose: AnimCheer}
	bossAttacks[baDancers] = &bossAttack{name: "dancers", warn: 1.0, act: 0.3, stun: 1.2, windBegin: dancersWindBegin, actBegin: dancersActBegin,
		floor: floorDancers, windPose: AnimPoint, actPose: AnimCheer}
	bossAttacks[baDrop] = &bossAttack{name: "drop", warn: 1.3, act: 0.35, stun: 2.0, windBegin: dropWindBegin, windTick: dropWindTick,
		actBegin: dropActBegin, floor: floorDrop, windPose: AnimCrouch, actPose: AnimPunch}
	bossAttacks[baFan] = &bossAttack{name: "fan", warn: 1.3, act: 3.2, stun: 1.5, windBegin: fanWindBegin, actBegin: fanActBegin,
		actTick: fanActTick, floor: floorFan, windPose: AnimDJ, actPose: AnimPunch}
	bossAttacks[baSpeakers] = &bossAttack{name: "speakers", warn: 1.3, act: 4.6, stun: 1.7, windBegin: spkWindBegin, actBegin: spkActBegin,
		floor: floorSpeakers, windPose: AnimPoint, actPose: AnimCheer}
	bossAttacks[baSpin] = &bossAttack{name: "spin", warn: 1.6, act: 3.8, stun: 2.0, windBegin: spinWindBegin, windTick: spinWindTick,
		actBegin: spinActBegin, floor: floorSpin, windPose: AnimCheer, actPose: AnimCheer}
	bossAttacks[baScream] = &bossAttack{name: "scream", warn: 0.9, act: 0.5, stun: 2.0, windBegin: func(g *Game) { g.snd.Play("whoosh") },
		actBegin: screamActBegin, floor: floorScream, windPose: AnimCrouch, actPose: AnimCheer}
}

// players that can be hurt now (alive, not held)
func (g *Game) bossTargets() []*Player {
	var out []*Player
	for _, pl := range g.players() {
		if !pl.dead && !pl.jail.held {
			out = append(out, pl)
		}
	}
	return out
}

func (g *Game) bossAngleTo(from, to Vec) float64 { return math.Atan2(to.Y-from.Y, to.X-from.X) }

func bossAngDiff(a, b float64) float64 {
	d := math.Mod(a-b, 2*math.Pi)
	if d > math.Pi {
		d -= 2 * math.Pi
	} else if d < -math.Pi {
		d += 2 * math.Pi
	}
	return math.Abs(d)
}

// bossNearTarget: the nearest player that can be hurt (the nearest one at all when nobody can).
func (g *Game) bossNearTarget(from Vec) *Player {
	var best *Player
	bd := 1e18
	for _, pl := range g.bossTargets() {
		if d := dist(pl.pos, from); d < bd {
			best, bd = pl, d
		}
	}
	if best == nil {
		return g.nearestPlayer(from)
	}
	return best
}

// ---- the frame: the four steps of every attack -----------------------------------------------------------------------------

// bossWindBegin: the warning of the attack that b.atk names starts.
func (g *Game) bossWindBegin() {
	if a := bossAttacks[g.boss.atk]; a != nil && a.windBegin != nil {
		a.windBegin(g)
	}
}

// bossWindTick: every frame of the warning.
func (g *Game) bossWindTick(dt float64) {
	b := g.boss
	g.bossFace()
	if a := bossAttacks[b.atk]; a != nil && a.windTick != nil {
		a.windTick(g, dt)
	}
}

// bossActBegin: the attack.
func (g *Game) bossActBegin() {
	if a := bossAttacks[g.boss.atk]; a != nil && a.actBegin != nil {
		a.actBegin(g)
	}
}

// bossActTick: the attack goes on; true when it is over.
func (g *Game) bossActTick(dt float64) bool {
	b := g.boss
	a := bossAttacks[b.atk]
	if a == nil {
		return true
	}
	if a.actTick != nil {
		return a.actTick(g, dt)
	}
	return b.stT >= a.act
}

// clearFx: nothing of the attacks stays (the attack is over, the phase changes, he falls). all: the dancers and the pushes too.
func (b *bossState) clearFx(all bool) {
	b.discs, b.ring.on, b.sweeps, b.air = nil, false, nil, false
	b.spk, b.spin.on, b.aims2, b.fanT, b.scream = nil, false, nil, 0, 0
	b.zones = nil
	if all {
		b.minions, b.pushes = nil, nil
	}
	if b.def != nil && b.def.clear != nil {
		b.def.clear(b, all)
	}
}

// ---- discs ----------------------------------------------------------------------------------------------------------------

func discsWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	near := g.bossNearTarget(b.pos)
	b.aims = nil
	base := g.bossAngleTo(b.pos, near.pos)
	for i := 0; i < ph.discs; i++ {
		b.aims = append(b.aims, base+(float64(i)-float64(ph.discs-1)/2)*0.36)
	}
}

func discsActBegin(g *Game) {
	b := g.boss
	k := g.bossSpeedK()
	g.snd.Play("whoosh")
	b.discs = nil
	for _, a := range b.aims {
		b.discs = append(b.discs, bossDisc{pos: b.pos, vel: Vec{math.Cos(a) * bossDiscSpeed * k, math.Sin(a) * bossDiscSpeed * k}})
	}
}

func discsActTick(g *Game, dt float64) bool {
	b := g.boss
	return b.stT >= bossAttacks[baDiscs].act/g.bossSpeedK() || len(b.discs) == 0
}

// ---- the ring of bass --------------------------------------------------------------------------------------------------------

// ringHalf: half the width (radians) of the gaps of the ring of bass of this phase.
func (b *bossState) ringHalf() float64 {
	if b.ph >= 2 {
		return 0.42
	}
	return 0.5
}

func wooferWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	half := b.ringHalf()
	b.ring = bossRing{}
	var gaps []float64
	for _, pl := range g.bossTargets() { // a gap towards every player
		a := g.bossAngleTo(b.pos, pl.pos)
		ok := true
		for _, o := range gaps {
			if bossAngDiff(a, o) < half*1.5 {
				ok = false
			}
		}
		if ok {
			gaps = append(gaps, a)
		}
	}
	if len(gaps) == 0 {
		gaps = append(gaps, g.bossAngleTo(b.pos, g.nearestPlayer(b.pos).pos))
	}
	for k := 1; len(gaps) < ph.gaps; k++ { // and the others spread out
		gaps = append(gaps, gaps[0]+float64(k)*2*math.Pi/float64(ph.gaps))
	}
	b.ring.gaps = gaps
}

func wooferActBegin(g *Game) {
	b := g.boss
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.3)
	b.ring.on, b.ring.r, b.ring.hurt = true, 14, [2]bool{}
}

// ---- the lasers ----------------------------------------------------------------------------------------------------------------

func lasersWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	half := bossGapHalf
	if b.ph >= 2 {
		half = bossGapHalf - 6
	}
	a := b.def.arena
	b.sweeps = nil
	for k := 0; k < ph.sweeps; k++ {
		s := bossSweep{vertical: k%2 == 1, dirSign: 1, delay: float64(k) * bossSweepDelay, half: half}
		if s.vertical {
			s.from = a.X - 10
		} else {
			s.from = a.Y - 10
		}
		s.pos = s.from
		lo, hi := a.X+half, a.X+a.W-half
		if s.vertical {
			lo, hi = a.Y+half, a.Y+a.H-half
		}
		for _, pl := range g.bossTargets() {
			c := pl.pos.X
			if s.vertical {
				c = pl.pos.Y
			}
			off := 50 + b.rng.Float64()*30 // the gap is NOT on top of him: he has to move a little
			if b.rng.Intn(2) == 0 {
				off = -off
			}
			if c+off < lo || c+off > hi {
				off = -off
			}
			c = clampF(c+off, lo, hi)
			s.gaps = append(s.gaps, c)
		}
		b.sweeps = append(b.sweeps, s)
	}
}

func lasersActBegin(g *Game) {
	b := g.boss
	g.snd.Play("zap")
	for i := range b.sweeps {
		b.sweeps[i].pos = b.sweeps[i].from
		b.sweeps[i].hurt = [2]bool{}
	}
}

func lasersActTick(g *Game, dt float64) bool {
	for _, s := range g.boss.sweeps {
		if s.pos < g.bossSweepEnd(s) {
			return false
		}
	}
	return true
}

func (g *Game) bossSweepEnd(s bossSweep) float64 {
	a := g.boss.def.arena
	if s.vertical {
		return a.X + a.W + 10
	}
	return a.Y + a.H + 10
}

// ---- the dancers -------------------------------------------------------------------------------------------------------------

func dancersWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	b.dancers = nil
	a := b.def.arena
	for i := 0; i < ph.dancers; i++ {
		x := a.X + 14
		if (i+b.rng.Intn(2))%2 == 1 {
			x = a.X + a.W - 14
		}
		y := a.Y + 24 + b.rng.Float64()*(a.H-48)
		p := g.lvl.NearestFree(Vec{x, y})
		b.dancers = append(b.dancers, p)
	}
}

func dancersActBegin(g *Game) {
	b := g.boss
	g.snd.Play("whoosh")
	alive := 0
	for _, m := range b.minions {
		if !m.dead {
			alive++
		}
	}
	for i, p := range b.dancers {
		if alive >= bossDancersMax {
			break
		}
		alive++
		b.minions = append(b.minions, &bossMinion{pos: p, life: bossDancerLife, style: i % 3})
	}
}

// ---- the drop ----------------------------------------------------------------------------------------------------------------

func dropWindBegin(g *Game) {
	b := g.boss
	b.from = b.pos
	b.lock = bossLow(g.bossNearTarget(b.pos).pos)
}

// dropWindTick: the drop follows the player, then stops and he leaps towards the ring.
func dropWindTick(g *Game, dt float64) {
	b := g.boss
	warn := g.bossWarn(baDrop)
	k := b.stT / warn
	if k < 0.55 {
		if p := g.nearestPlayer(b.pos); p != nil && !p.dead {
			b.lock = bossLow(g.lvl.NearestFree(p.pos))
		}
		return
	}
	u := (k - 0.55) / 0.45 // he leaps towards the ring
	u = math.Min(1, math.Max(0, u))
	b.air = u > 0
	b.pos = Vec{b.from.X + (b.lock.X-b.from.X)*u, b.from.Y + (b.lock.Y-b.from.Y)*u}
}

func dropActBegin(g *Game) {
	b := g.boss
	b.air = false
	b.pos = b.lock
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.45)
	g.burst(Vec{b.pos.X, b.pos.Y - 2}, 26, 120, rgb(0xf0e6d0), 0.6, 2, 60)
	g.burst(Vec{b.pos.X, b.pos.Y - 2}, 16, 100, rgb(0xe040a0), 0.6, 2, -20)
	for _, pl := range g.bossTargets() {
		if dist(pl.pos, b.pos) < bossDropR {
			g.bossHurt(pl, b.pos, baDrop)
		}
	}
}

// ---- the fan of records (new) -------------------------------------------------------------------------------------------------

// bossFanLines: the lines of a fan centred on base with n lanes; the middle lane (towards the player) stays EMPTY.
func bossFanLines(base float64, n int) []float64 {
	if n < 3 {
		n = 3
	}
	var out []float64
	for i := 0; i < n; i++ {
		if i == n/2 {
			continue
		}
		out = append(out, base+float64(i-n/2)*bossFanStep)
	}
	return out
}

func fanWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	near := g.bossNearTarget(b.pos)
	b.fanGap = g.bossAngleTo(b.pos, near.pos)
	b.aims = bossFanLines(b.fanGap, ph.lanes)
	b.aims2, b.fanT = nil, 0
}

func (g *Game) bossFanFire(aims []float64) {
	b := g.boss
	k := g.bossSpeedK()
	g.snd.Play("whoosh")
	for _, a := range aims {
		b.discs = append(b.discs, bossDisc{pos: b.pos, maxB: 1, vel: Vec{math.Cos(a) * bossDiscSpeed * k, math.Sin(a) * bossDiscSpeed * k}})
	}
}

func fanActBegin(g *Game) {
	b := g.boss
	b.discs = nil
	g.bossFanFire(b.aims)
	if b.phaseDef().waves >= 2 {
		b.fanT = bossFanSecond
	}
}

// bossFanTick: the second fan: its lines show (aimed at the player of that moment) and then it flies.
func (g *Game) bossFanTick() {
	b := g.boss
	if b.atk != baFan || b.st != bsAct || b.fanT <= 0 {
		return
	}
	if b.aims2 == nil && b.stT >= bossFanPreview {
		near := g.bossNearTarget(b.pos)
		b.fanGap = g.bossAngleTo(b.pos, near.pos)
		b.aims2 = bossFanLines(b.fanGap, b.phaseDef().lanes)
	}
	if b.aims2 != nil && b.stT >= b.fanT {
		g.bossFanFire(b.aims2)
		b.aims2, b.fanT = nil, 0
	}
}

func fanActTick(g *Game, dt float64) bool {
	b := g.boss
	if b.fanT > 0 { // the second fan has not flown yet
		return false
	}
	return b.stT >= bossAttacks[baFan].act/g.bossSpeedK() || (len(b.discs) == 0 && b.stT > 0.3)
}

// ---- the speakers (new) --------------------------------------------------------------------------------------------------------

func spkWindBegin(g *Game) {
	b := g.boss
	ph := b.phaseDef()
	a := b.def.arena.Grow(-34)
	b.spk = nil
	zone := b.def.stage.Grow(26)
	for tries := 0; tries < 400 && len(b.spk) < ph.spk; tries++ {
		q := Vec{a.X + b.rng.Float64()*a.W, a.Y + b.rng.Float64()*a.H}
		if !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || zone.Has(q.X, q.Y) {
			continue
		}
		ok := true
		for _, pl := range g.players() {
			if dist(pl.pos, q) < bossSpkR+16 {
				ok = false
			}
		}
		for _, o := range b.spk {
			if dist(o.pos, q) < bossSpkR+10 {
				ok = false
			}
		}
		if ok {
			b.spk = append(b.spk, bossSpeaker{pos: q})
		}
	}
}

func spkActBegin(g *Game) {
	b := g.boss
	g.snd.Play("boom")
	for i := range b.spk {
		b.spk[i].delay = float64(i) * 0.3
		b.spk[i].pulses = nil
		for k := 0; k < 3; k++ {
			b.spk[i].pulses = append(b.spk[i].pulses, bossPulse{at: bossSpkPulse0 + float64(k)*bossSpkEvery})
		}
	}
}

// bossSpeakersTick: the rings of the speakers grow and hurt (every frame of the attack).
func (g *Game) bossSpeakersTick(dt float64) {
	b := g.boss
	if b.atk != baSpeakers || b.st != bsAct {
		return
	}
	k := g.bossSpeedK()
	for si := range b.spk {
		s := &b.spk[si]
		t := b.stT - s.delay
		for pi := range s.pulses {
			p := &s.pulses[pi]
			if !p.on && p.r == 0 && t >= p.at {
				p.on, p.r = true, 6
				g.snd.Play("thud")
				g.shake = math.Max(g.shake, 0.08)
			}
			if !p.on {
				continue
			}
			p.r += bossSpkSpeed * k * dt
			for _, pl := range g.bossTargets() {
				i := g.playerIndex(pl)
				if p.hurt[i] || math.Abs(dist(pl.pos, s.pos)-p.r) > 8 {
					continue
				}
				p.hurt[i] = true
				g.bossHurt(pl, s.pos, baSpeakers)
			}
			if p.r >= bossSpkR {
				p.on = false
			}
		}
	}
}

// ---- the turning laser (new) ----------------------------------------------------------------------------------------------------

func spinWindBegin(g *Game) {
	b := g.boss
	best, bd := b.pos, 1e18
	for _, c := range b.def.spots { // the free centre nearest to him
		if g.lvl.Free(c) && !g.lvl.SolidP(c.X, c.Y) {
			if d := dist(c, b.pos); d < bd {
				best, bd = c, d
			}
		}
	}
	dir := 1.0
	if b.rng.Intn(2) == 0 {
		dir = -1
	}
	best = bossLow(best)
	b.spin = bossSpin{c: best, a0: b.rng.Float64() * 2 * math.Pi, dir: dir, n: maxI(2, b.phaseDef().beams), safeR: bossSpinSafeR, safeHW: bossSpinSafeHW, from: b.pos}
	b.spin.ang = b.spin.a0
}

// spinWindTick: he runs to the centre while the warning shows.
func spinWindTick(g *Game, dt float64) {
	b := g.boss
	u := math.Min(1, b.stT/math.Max(0.4, g.bossWarn(baSpin)-0.4))
	b.pos = Vec{b.spin.from.X + (b.spin.c.X-b.spin.from.X)*u, b.spin.from.Y + (b.spin.c.Y-b.spin.from.Y)*u}
	b.moving = u < 1
	if b.moving {
		b.walk += dt * 5
	}
}

func spinActBegin(g *Game) {
	b := g.boss
	b.pos = b.spin.c
	b.spin.on, b.spin.ang = true, b.spin.a0
	g.snd.Play("zap")
}

// bossSpinAngle: the angle of beam k of the turning laser.
func (s *bossSpin) angleOf(k int) float64 { return s.ang + float64(k)*2*math.Pi/float64(maxI(1, s.n)) }

// bossSpinTick: the beams turn and hurt whoever they cross outside the safe ring.
func (g *Game) bossSpinTick(dt float64) {
	b := g.boss
	if !b.spin.on || b.atk != baSpin || b.st != bsAct {
		return
	}
	s := &b.spin
	s.ang += s.dir * bossSpinSpeed * g.bossSpeedK() * dt
	for _, pl := range g.bossTargets() {
		d := dist(pl.pos, s.c)
		if d < 8 || d > bossSpinLen || math.Abs(d-s.safeR) <= s.safeHW {
			continue
		}
		th := g.bossAngleTo(s.c, pl.pos)
		for k := 0; k < s.n; k++ {
			if bossAngDiff(th, s.angleOf(k))*d < bossSpinHalf {
				g.bossHurt(pl, s.c, baSpin)
				break
			}
		}
	}
}

// ---- the scream (new) ----------------------------------------------------------------------------------------------------------

func screamActBegin(g *Game) {
	b := g.boss
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.3)
	g.flash = math.Max(g.flash, 0.15)
	b.scream = 0.45
	for _, pl := range g.bossTargets() {
		if d := dist(pl.pos, b.pos); d < bossScreamR {
			dir := Vec{1, 0}
			if d > 1 {
				dir = Vec{(pl.pos.X - b.pos.X) / d, (pl.pos.Y - b.pos.Y) / d}
			}
			b.pushes = append(b.pushes, bossPush{pl: pl, dir: dir, left: bossScreamPush})
		}
	}
	for _, m := range b.minions { // the dancers are blown away too
		if !m.dead && dist(m.pos, b.pos) < bossScreamR {
			g.bossKillMinion(m)
		}
	}
}

// bossPushTick: the players the scream pushes slide away, a few pixels at a time, stopping at a wall or the edge of the arena.
func (g *Game) bossPushTick(dt float64) {
	b := g.boss
	if len(b.pushes) == 0 {
		return
	}
	a := b.def.arena.Grow(-6)
	keep := b.pushes[:0]
	for _, ps := range b.pushes {
		pl := ps.pl
		if pl.dead {
			continue
		}
		total := math.Min(ps.left, 230*dt)
		for moved := 0.0; moved < total; {
			s := math.Min(2, total-moved)
			np := Vec{pl.pos.X + ps.dir.X*s, pl.pos.Y + ps.dir.Y*s}
			if !a.Has(np.X, np.Y) || !g.lvl.Free(np) || g.lvl.SolidP(np.X, np.Y) {
				ps.left = 0
				break
			}
			pl.pos = np
			moved += s
			ps.left -= s
		}
		if ps.left > 0 {
			keep = append(keep, ps)
		}
	}
	b.pushes = keep
}

// ---- what flies (every frame of the fight) ---------------------------------------------------------------------------------------

// bossProjectiles: discs, the ring, the beams, the speakers and the pushes move and hurt (every frame of the fight).
func (g *Game) bossProjectiles(dt float64) {
	b := g.boss
	a := b.def.arena
	k := g.bossSpeedK()
	g.bossFanTick()
	g.bossSpeakersTick(dt)
	g.bossSpinTick(dt)
	g.bossPushTick(dt)
	if b.scream > 0 {
		b.scream -= dt
	}
	// the records
	keep := b.discs[:0]
	for _, d := range b.discs {
		d.t += dt
		d.pos.X += d.vel.X * dt
		d.pos.Y += d.vel.Y * dt
		bounced := false
		switch {
		case d.pos.X < a.X:
			d.pos.X, d.vel.X, bounced = a.X, -d.vel.X, true
		case d.pos.X > a.X+a.W:
			d.pos.X, d.vel.X, bounced = a.X+a.W, -d.vel.X, true
		}
		switch {
		case d.pos.Y < a.Y:
			d.pos.Y, d.vel.Y, bounced = a.Y, -d.vel.Y, true
		case d.pos.Y > a.Y+a.H:
			d.pos.Y, d.vel.Y, bounced = a.Y+a.H, -d.vel.Y, true
		}
		if st := b.def.stage; st.Has(d.pos.X, d.pos.Y) { // the booth: they ricochet
			if math.Abs(d.pos.X-st.Center().X)/st.W > math.Abs(d.pos.Y-st.Center().Y)/st.H {
				d.vel.X = -d.vel.X
			} else {
				d.vel.Y = -d.vel.Y
			}
			d.pos.X += d.vel.X * dt * 2
			d.pos.Y += d.vel.Y * dt * 2
			bounced = true
		}
		if bounced {
			d.bounces++
		}
		maxB := d.maxB
		if maxB == 0 {
			maxB = 3
		}
		gone := d.bounces > maxB
		for _, pl := range g.bossTargets() {
			if !gone && dist(Vec{pl.pos.X, pl.pos.Y - 4}, d.pos) < bossDiscR {
				g.bossHurt(pl, d.pos, b.atk)
				gone = true
			}
		}
		if !gone {
			keep = append(keep, d)
		}
	}
	b.discs = keep
	// the ring of bass
	if b.ring.on {
		b.ring.r += bossRingSpeed * k * dt
		for _, pl := range g.bossTargets() {
			i := g.playerIndex(pl)
			r := dist(b.pos, pl.pos)
			if b.ring.hurt[i] || math.Abs(r-b.ring.r) > 9 {
				continue
			}
			ang := g.bossAngleTo(b.pos, pl.pos)
			safe := false
			for _, ga := range b.ring.gaps {
				if bossAngDiff(ang, ga) < b.ringHalf() {
					safe = true
				}
			}
			b.ring.hurt[i] = true
			if !safe {
				g.bossHurt(pl, b.pos, baWoofer)
			}
		}
		if b.ring.r > bossRingMax {
			b.ring.on = false
		}
	}
	// the lasers
	if b.st == bsAct && b.atk == baLasers {
		for si := range b.sweeps {
			s := &b.sweeps[si]
			if b.stT < s.delay {
				continue
			}
			s.pos += bossSweepSpeed * k * dt
			for _, pl := range g.bossTargets() {
				i := g.playerIndex(pl)
				c, along := pl.pos.Y, pl.pos.X
				if s.vertical {
					c, along = pl.pos.X, pl.pos.Y
				}
				if s.hurt[i] || math.Abs(c-s.pos) > bossSweepHalf {
					continue
				}
				safe := false
				for _, ga := range s.gaps {
					if math.Abs(along-ga) < s.half+2 {
						safe = true
					}
				}
				s.hurt[i] = true
				if !safe {
					g.bossHurt(pl, Vec{pl.pos.X, pl.pos.Y}, baLasers)
				}
			}
		}
	}
}

// bossMinionsUpdate: the dancers run at the nearest player.
func (g *Game) bossMinionsUpdate(dt float64) {
	b := g.boss
	if b == nil || len(b.minions) == 0 {
		return
	}
	k := g.bossSpeedK()
	keep := b.minions[:0]
	for _, m := range b.minions {
		if m.dead {
			m.deadT += dt
			if m.deadT < 0.4 {
				keep = append(keep, m)
			}
			continue
		}
		m.t += dt
		if m.t >= m.life {
			continue
		}
		var tgt *Player
		bd := 1e9
		for _, pl := range g.bossTargets() {
			if d := dist(pl.pos, m.pos); d < bd {
				tgt, bd = pl, d
			}
		}
		if tgt != nil {
			dx, dy := tgt.pos.X-m.pos.X, tgt.pos.Y-m.pos.Y
			d := math.Max(1, math.Hypot(dx, dy))
			step := bossDancerSpeed * k * dt
			np := Vec{m.pos.X + dx/d*step, m.pos.Y + dy/d*step}
			switch {
			case !g.lvl.SolidP(np.X, np.Y):
				m.pos = np
			case !g.lvl.SolidP(np.X, m.pos.Y):
				m.pos.X = np.X
			case !g.lvl.SolidP(m.pos.X, np.Y):
				m.pos.Y = np.Y
			}
			if dx > 0 {
				m.dir = DirRight
			} else {
				m.dir = DirLeft
			}
			if bd < 12 { // it grabs him: a blow of the boss; the dancer is done
				as := baDancers
				if m.own {
					as = m.hurtAs
				}
				g.bossHurt(tgt, m.pos, as)
				g.bossKillMinion(m)
			}
		}
		keep = append(keep, m)
	}
	b.minions = keep
}
