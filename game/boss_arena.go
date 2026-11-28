package game

import (
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// THE ARENA of the DJ bosses (boss_core.go). From the instant he jumps until the party is won or left, g.bossArena is true:
//
//   - the floor is CLEAN: every prop (tables, chairs, bar, plants, benches, fountains, lamps, booths, pick-ups...) and every
//     ambient car inside bossDef.arena is gone, so nobody can get stuck between objects; what stays is the outer walls, the
//     platform and booth of the DJ, the floor decoration of bossDef.keep and the fences of bossDef.seals that close the gate;
//   - NOBODY NEW comes: addGuestAt and arrivalsClosed (the routes that add guests) ask g.bossArena, and bossArenaTick every
//     frame removes whatever any other route added (a guest, a guard) and keeps the cops, the cars and the stars away;
//   - the players are put on free floor (the start of the fight when they are outside the arena or stuck);
//   - when HE kills the players only the FIGHT starts again (bossRestartFight): the same clean arena, a fresh boss with all
//     his life, the players at the start; the party is not loaded again, so no guest and no object comes back.
// ---------------------------------------------------------------------------

// bossClearedLvl: the level whose arena was cleaned (a second entry into the same arena does not repeat it).
var bossClearedLvl *Level

// propRects: every solid rectangle of a prop (its foot and the extra solids of its kind).
func (p *Prop) bossRects() []Rect {
	var out []Rect
	if !p.K.NoSolid {
		out = append(out, p.Foot)
	}
	sc := p.sc()
	for _, r := range p.K.Solids {
		out = append(out, Rect{p.X + r.X*sc, p.Y + r.Y*sc, r.W * sc, r.H * sc})
	}
	return out
}

// bossKeeps: does this prop stay in the arena of boss d?
func (d *bossDef) keeps(p *Prop) bool {
	if p.Name == "boss_stage" || p.Name == "boss_booth" || p.Name == "boss_fence" {
		return true
	}
	for _, k := range d.keep {
		if p.Name == k {
			return true
		}
	}
	return false
}

// bossClearArena: nothing but the walls, the platform and the booth stays inside the arena of boss d, and the exits are closed.
func (l *Level) bossClearArena(d *bossDef) {
	zone := d.arena.Grow(8)
	var gone []Rect
	keep := l.Props[:0]
	for _, p := range l.Props {
		if d.keeps(p) {
			keep = append(keep, p)
			continue
		}
		rs := p.bossRects()
		in := zone.Has(p.X, p.Y) || p.Foot.Hits(zone)
		for _, r := range rs {
			if r.Hits(zone) {
				in = true
			}
		}
		if !in {
			keep = append(keep, p)
			continue
		}
		gone = append(gone, rs...)
	}
	l.Props = keep
	drop := func(rs []Rect) []Rect {
		out := rs[:0]
		for _, r := range rs {
			rm := false
			for _, g := range gone {
				if r == g {
					rm = true
					break
				}
			}
			if !rm {
				out = append(out, r)
			}
		}
		return out
	}
	l.solidsP, l.solidsN = drop(l.solidsP), drop(l.solidsN)
	for kind, pts := range l.POIs { // the phones, the toilets and the rest that are used from there
		out := pts[:0]
		for _, q := range pts {
			if !zone.Has(q.X, q.Y) {
				out = append(out, q)
			}
		}
		l.POIs[kind] = out
	}
	lights, srcs := l.Lights[:0], l.LightSrc[:0]
	for i, q := range l.Lights {
		if !zone.Has(q.X, q.Y+44) {
			lights = append(lights, q)
			if i < len(l.LightSrc) {
				srcs = append(srcs, l.LightSrc[i])
			}
		}
	}
	l.Lights, l.LightSrc = lights, srcs
	l.poisonAt = nil
	l.bowls = nil
	for _, s := range d.seals { // the fence that closes the gate
		k := propKinds[s.kind]
		if k == nil {
			continue
		}
		p := &Prop{Name: s.kind, K: k, X: s.x, Y: s.y, Foot: Rect{s.x - k.FW/2, s.y - k.FH, k.FW, k.FH}, Sort: s.y + k.SortOff}
		l.Props = append(l.Props, p)
		if !k.NoSolid {
			l.solidsP = append(l.solidsP, p.Foot)
			l.solidsN = append(l.solidsN, p.Foot)
		}
	}
	l.initNav()
}

// bossStartFor: where player i stands when the fight (re)starts: on free floor, player 2 a few steps to the right.
func (g *Game) bossStartFor(i int) Vec {
	d := g.boss.def
	return g.lvl.NearestFree(Vec{d.start.X + float64(i)*22, d.start.Y})
}

// bossEnterArena: he jumps: the arena is cleaned, nobody new may come, and the players are on free floor.
func (g *Game) bossEnterArena() {
	b := g.boss
	d := b.def
	g.bossArena = true
	for _, pl := range g.players() { // whoever hides in a prop that is about to go comes out first
		if pl.hidden {
			g.hideLeave(pl)
		}
		pl.hideProp = nil
	}
	if bossClearedLvl != g.lvl {
		bossClearedLvl = g.lvl
		g.lvl.bossClearArena(d)
		g.mm.reset()
	}
	g.veh, g.amb, g.wrecks, g.animals, g.ovalCars = nil, nil, nil, nil, nil
	g.fireTruck, g.fireCrew, g.wreckOut = nil, nil, nil
	g.blaze = fireWorld{} // no fires (their props are gone) and the arsonist does not come any more
	g.blaze.pyroDone = true
	for i, pl := range g.players() {
		if !d.arena.Has(pl.pos.X, pl.pos.Y) || g.lvl.SolidP(pl.pos.X, pl.pos.Y) || !g.lvl.Free(pl.pos) {
			pl.pos = g.bossStartFor(i)
		}
	}
	g.bossClearBodies()
	if d.jump != nil {
		d.jump(g) // what is specific of this party: the ice, the trains...
	}
	g.bossArenaTick()
}

// bossClearBodies: no corpse of a guest stays on the floor of the arena (nor their blood): the fight starts on a clean floor,
// at the jump and again at every restart.
func (g *Game) bossClearBodies() {
	for _, bd := range g.bodies {
		delete(g.camStabs, bd)
	}
	g.bodies = nil
	g.decals = nil
}

// bossArenaTick: every frame of the fight: whoever any route added is removed, no cars, no police, no stars.
func (g *Game) bossArenaTick() {
	if !g.bossArena || g.boss == nil {
		return
	}
	b := g.boss
	n := 0
	keepG := g.guests[:0]
	for _, gu := range g.guests {
		if gu == b.dj || gu.out() {
			keepG = append(keepG, gu)
		} else {
			n++
		}
	}
	g.guests = keepG
	keepD := g.guards[:0]
	for _, gd := range g.guards {
		if gd.dead || gd.vip != 0 {
			keepD = append(keepD, gd)
		} else {
			n++
		}
	}
	g.guards = keepD
	if n > 0 {
		g.total = maxI(0, g.total-n)
	}
	if len(g.veh) > 0 {
		g.veh = nil
	}
	if len(g.amb) > 0 {
		g.amb = nil
	}
	g.cops = nil
	g.wanted, g.stars = 0, 0
}

// bossFightRetry: can the fight start again without loading the party? (he is down in the arena and has not fallen)
func (g *Game) bossFightRetry() bool {
	return g.boss != nil && g.bossArena && !g.boss.won && g.boss.phase >= bpJump && g.boss.phase < bpDying
}

// bossRestartFight: HE killed the players: only the fight starts again. The arena is as it was (clean, nobody in it), the boss
// has all his life back and jumps from his booth again, the players stand at the start. The afro and the defeats stay.
func (g *Game) bossRestartFight() {
	old := g.boss
	d := old.def
	r := rand.New(rand.NewSource(int64(2000 + g.bossRun.defeats*7 + g.bossRun.deaths[0])))
	b := g.bossNewState(d, old.dj, r)
	g.boss = b
	if old.dj != nil {
		old.dj.dead = false
		old.dj.pos = d.home
	}
	if g.p1 != nil && g.is2P() {
		g.p = g.p1
	}
	for i, pl := range g.players() {
		pl.dead, pl.knockT, pl.hidden, pl.stunT, pl.immT = false, 0, false, 0, 0
		pl.vel = Vec{}
		pl.carrying = nil
		pl.jail = jailState{}
		pl.dir = DirUp
		pl.pos = g.bossStartFor(i)
		pl.deathWhy = ""
	}
	g.mode = ModePlay
	g.loseReason = ""
	g.shake, g.flash = 0, 0
	g.bossClearBodies() // (the fallen player leaves a body too)
	g.bossLeap()
}

// bossSpotsFree: every table point of the boss that must be free floor (tests and the debug check): the start of each player,
// the landing, the spots of the turning laser.
func (g *Game) bossKeyPoints(d *bossDef) []Vec {
	pts := []Vec{d.start, {d.start.X + 22, d.start.Y}, d.land}
	pts = append(pts, d.spots...)
	return pts
}

// bossFloorFrac: the share of the arena's floor that is free (tests).
func (g *Game) bossFloorFrac(d *bossDef) float64 {
	free, all := 0, 0
	a := d.arena
	for y := a.Y + 4; y < a.Y+a.H; y += 8 {
		for x := a.X + 4; x < a.X+a.W; x += 8 {
			all++
			if g.lvl.Free(Vec{x, y}) && !g.lvl.SolidP(x, y) {
				free++
			}
		}
	}
	return math.Max(0, float64(free)) / math.Max(1, float64(all))
}
