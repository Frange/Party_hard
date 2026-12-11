package game

import (
	"math"
)

// ---------------------------------------------------------------------------
// THE REACTIONS of the DJs (v1.9.213, "like the fight of Satan"): a DJ can be hit ALL THE TIME while he is on the floor
// (walking, warning, attacking, dizzy), and every 2 or 3 blows he does something so you have to go after him again:
//   - TELEPORT: smoke and a mark; never twice in a row (so he can always be reached);
//   - SHOVE: a wave pushes whoever is next to him (no damage, and nothing can hurt the player while he slides) and he runs;
//   - RUN: he runs to another place (still open to blows);
//   - SHIELD: a short dome with the word ESCUDO, now and then (one in several reactions).
// In the middle of an attack he does not leave: he shoves and carries on, and runs or vanishes as soon as he is free. Only
// four things stop a blow: the dome (shield, change of phase), the smoke, the air (a leap) and the moment after a blow.
// ---------------------------------------------------------------------------

const (
	bossNeedMin    = 2    // blows before he reacts (one player; one more with two)
	bossNeedMax    = 3    // ...never more than this (one player)
	bossShoveProt  = 1.0  // after a shove in the middle of an attack he is not hit again for this long
	bossShoveR     = 66.0 // the wave reaches this far
	bossShovePush  = 56.0 // ...and pushes this far
	bossShoveSafe  = 0.7  // the pushed player cannot be hurt meanwhile
	bossShoveT     = 0.4  // the wave on show
	bossFleeSpeed  = 70.0 // his run (the player walks 46)
	bossFleeMax    = 1.6  // ...at most this long
	bossShieldGap  = 4    // reactions between two shields, at least
	bossShieldOdds = 0.35
	bossTeleOdds   = 0.45
	bossCornerR    = 90.0 // he does not go to a place this close to a corner of the arena
)

// the kinds of reaction
const (
	rkNone = iota
	rkTele
	rkShove
	rkRun
	rkShield
)

// bossNextNeed: how many blows until the next reaction (not always the same: the player cannot count on it).
func (g *Game) bossNextNeed() int {
	b := g.boss
	n := bossNeedMin
	if b.rng.Float64() < 0.35 {
		n = bossNeedMax
	}
	if g.is2P() {
		n++
	}
	return n
}

// bossAfterHit: a blow landed (and he is still up): count it; when it is enough, he reacts.
func (g *Game) bossAfterHit() {
	b := g.boss
	b.taken++
	if b.st == bsFlee || b.taken < b.need {
		return
	}
	g.bossReact()
}

// bossReact: free, he leaves at once; in the middle of an attack he shoves, carries on and leaves later.
func (g *Game) bossReact() {
	b := g.boss
	b.taken, b.need = 0, g.bossNextNeed()
	if b.st == bsWind || b.st == bsAct {
		g.bossShove(b.pos)
		b.prot, b.owe = bossShoveProt, true
		return
	}
	g.bossLeave()
}

// bossReactKind: what he does now: never two teleports in a row, never the same thing three times.
func (g *Game) bossReactKind(canTele bool) int {
	b := g.boss
	if b.sinceShield >= bossShieldGap && b.rng.Float64() < bossShieldOdds {
		return rkShield
	}
	if canTele && b.lastKind != rkTele && b.rng.Float64() < bossTeleOdds {
		return rkTele
	}
	k := rkRun
	if b.rng.Float64() < 0.55 {
		k = rkShove
	}
	if k == b.lastKind && k == b.prevKind {
		k = rkShove + rkRun - k
	}
	return k
}

// bossLeave: he is free (walking or dizzy) and does his reaction.
func (g *Game) bossLeave() {
	b := g.boss
	b.owe = false
	if b.st == bsStun { // the pause of after the attack still counts
		b.st, b.stT = bsMove, 0
		b.gap = b.phaseDef().idle
		b.path = nil
	}
	// with the twin in the booth, the swap is his teleport (boss_twin.go)
	k := g.bossReactKind(b.tw == nil || b.tw.fase == 2 || b.tw.down[b.tw.other()])
	b.prevKind, b.lastKind = b.lastKind, k
	b.sinceShield++
	b.reacts[k]++
	switch k {
	case rkShield:
		b.sinceShield = 0
		b.shieldT, b.prot = bossShieldT, 0
		g.snd.Play("zap")
		g.burst(Vec{b.pos.X, b.pos.Y - 36}, 12, 80, rgb(0xa8e0ff), 0.5, 2, 0)
	case rkTele:
		g.bossStartTele()
	case rkShove:
		g.bossShove(b.pos)
		g.bossStartRun()
	default:
		g.bossStartRun()
	}
}

// bossShove: the wave round src: whoever is next to it slides away (no damage).
func (g *Game) bossShove(src Vec) {
	b := g.boss
	b.shoveT, b.shoveAt = bossShoveT, src
	g.snd.Play("whoosh")
	g.shake = math.Max(g.shake, 0.15)
	for _, pl := range g.bossTargets() {
		d := dist(pl.pos, src)
		if d >= bossShoveR {
			continue
		}
		dir := Vec{0, 1}
		if d > 1 {
			dir = Vec{(pl.pos.X - src.X) / d, (pl.pos.Y - src.Y) / d}
		}
		// against a wall the wave throws him sideways, not into it
		for _, a := range []float64{0, math.Pi / 2, -math.Pi / 2} {
			q := Vec{dir.X*math.Cos(a) - dir.Y*math.Sin(a), dir.X*math.Sin(a) + dir.Y*math.Cos(a)}
			p := Vec{pl.pos.X + q.X*24, pl.pos.Y + q.Y*24}
			if b.def.arena.Grow(-6).Has(p.X, p.Y) && g.lvl.Free(p) && !g.lvl.SolidP(p.X, p.Y) {
				dir = q
				break
			}
		}
		i := g.playerIndex(pl)
		b.immT[i] = math.Max(b.immT[i], bossShoveSafe)
		b.pushes = append(b.pushes, bossPush{pl: pl, dir: dir, left: bossShovePush})
	}
}

// bossCorner: is q tucked in a corner of the arena?
func bossCorner(a Rect, q Vec) bool {
	top := math.Max(a.Y, bossMinY)
	for _, c := range []Vec{{a.X, top}, {a.X + a.W, top}, {a.X, a.Y + a.H}, {a.X + a.W, a.Y + a.H}} {
		if dist(q, c) < bossCornerR {
			return true
		}
	}
	return false
}

// bossFleeSpot: where to run from `from`: free floor, not a corner, not the booth, farther from the players.
func (g *Game) bossFleeSpot(from Vec) Vec {
	b := g.boss
	a := b.def.arena.Grow(-40)
	zone := b.def.stage.Grow(28)
	near := g.bossNearTarget(from)
	best, score := from, -1e9
	for i := 0; i < 60; i++ {
		q := Vec{a.X + b.rng.Float64()*a.W, a.Y + b.rng.Float64()*a.H}
		if q.Y < bossMinY || !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || zone.Has(q.X, q.Y) || bossCorner(b.def.arena, q) {
			continue
		}
		dh := dist(q, from)
		if dh < 60 || dh > 150 {
			continue
		}
		s := b.rng.Float64() * 40
		if near != nil {
			s += math.Min(dist(near.pos, q), 180)
			if (q.X-from.X)*(from.X-near.pos.X)+(q.Y-from.Y)*(from.Y-near.pos.Y) < 0 { // through the player: no
				s -= 80
			}
		}
		if s > score {
			best, score = q, s
		}
	}
	return best
}

// bossStartRun: he runs to another place.
func (g *Game) bossStartRun() {
	b := g.boss
	b.fleeTo = g.bossFleeSpot(b.pos)
	b.path = g.lvl.Path(b.pos, b.fleeTo)
	for i := range b.path {
		b.path[i] = bossLow(b.path[i])
	}
	b.st, b.stT = bsFlee, 0
}

// bossFleeTick: the run in course.
func (g *Game) bossFleeTick(dt float64) {
	b := g.boss
	moved := false
	if len(b.path) > 0 {
		moved, _ = follow(&b.pos, new(Dir), &b.path, bossFleeSpeed, dt) // plain: on the ski slope he skis away
	}
	if moved {
		b.walk += dt * 9
		b.moving = true
		b.face = 1
		if b.fleeTo.X < b.pos.X {
			b.face = -1
		}
	}
	if !moved || b.stT >= bossFleeMax || dist(b.pos, b.fleeTo) < 6 {
		b.st, b.stT = bsMove, 0
		b.gap = math.Max(b.gap, 0.8)
		b.path = nil
		g.bossFace()
	}
}

// bossGone: he is not on the floor to be hit (the smoke, or fallen behind the player before he shows up).
func (b *bossState) gone() bool {
	return b.st == bsTele || b.sp != nil && b.sp.hidden
}
