package game

import "math"

// ---------------------------------------------------------------------------
// BATTLE ROYAL, how the people fight (v1.9.204, v1.9.205): a tiny machine per guest. Walking (towards the NEAREST one, a guest or
// a player, no doubts: no "not now"), winding up a blow (0.12-0.24 s, a different time each: whoever strikes first wins the
// exchange, and a blow that lands cancels the wind-up of the one who gets it), recovering (0.35-0.6 s). No allocation per frame; target decisions go through the budget of royaleState.
// ---------------------------------------------------------------------------

// royaleGuestUpdate: the hook of updateGuest. True = the guest took the frame.
func (g *Game) royaleGuestUpdate(gu *Guest, dt float64) bool {
	s, m := g.royale, gu.roy
	if s == nil || m == nil {
		return false
	}
	if gu.out() || g.mode != ModePlay {
		return true
	}
	gu.moving = false
	gu.state = gIdle
	if gu.stabT > 0 {
		gu.stabT -= dt
	}
	if gu.iconT > 0 { // a shout of the "chicken" rule (royale_hide.go)
		if gu.iconT -= dt; gu.iconT <= 0 {
			gu.icon = ""
		}
	}
	if m.stun > 0 {
		m.busyAt = s.t
		m.stun -= dt
		if m.kv != (Vec{}) {
			g.royStepBy(m, m.kv.X*dt, m.kv.Y*dt)
			m.kv = Vec{m.kv.X * 0.85, m.kv.Y * 0.85}
		}
		return true
	}
	if m.st != 0 {
		m.busyAt = s.t
	}
	switch m.st {
	case 1: // winding up
		m.t += dt
		if m.t >= m.windT {
			g.royStrike(m)
			m.st, m.t = 2, 0
			m.recT = royRecMin + s.rng.Float64()*royRecVar
		}
		return true
	case 2: // recovering
		m.t += dt
		if m.t >= m.recT {
			m.st, m.dec = 0, 0
		}
		return true
	}
	// walking
	m.dec -= dt
	if m.hunt > 0 { // locked on a player (the "chicken" rule)
		if m.hunt -= dt; m.tp == nil || m.tp.dead || m.tp.hidden {
			m.hunt = 0
		}
	}
	if m.wander > 0 {
		m.wander -= dt
	} else if m.hunt <= 0 && m.dec <= 0 && s.budget > 0 {
		s.budget--
		m.dec = 0.2 + s.rng.Float64()*0.25
		g.royPick(m)
	}
	var to Vec
	hasT := false
	if m.wander <= 0 {
		if m.tgt != nil && !m.tgt.gu.out() {
			to, hasT = m.tgt.gu.pos, true
		} else if m.tp != nil && !m.tp.dead && !m.tp.hidden {
			to, hasT = m.tp.pos, true
		}
	}
	if hasT {
		if dist(gu.pos, to) <= royReach {
			m.st, m.t = 1, 0
			m.windT = royWindMin + s.rng.Float64()*royWindVar
			gu.dir = faceTo(gu.pos, to)
			return true
		}
	} else {
		if m.wp == (Vec{}) || dist(gu.pos, m.wp) < 8 {
			m.wp = g.lvl.RandomRoam(s.rng)
		}
		to = m.wp
	}
	before := gu.pos
	d := math.Max(1, dist(gu.pos, to))
	sp := m.spd * dt
	g.royStepBy(m, (to.X-gu.pos.X)/d*sp, (to.Y-gu.pos.Y)/d*sp)
	g.royPush(m, dt)
	gu.dir = faceTo(before, gu.pos)
	if hasT {
		gu.dir = faceTo(gu.pos, to)
	}
	gu.moving = true
	gu.anim += dt * 8
	m.refT += dt
	if m.refT < 0.5 {
		return true
	}
	moved := dist(m.ref, gu.pos)
	m.ref, m.refT = gu.pos, 0
	if moved < 4 { // 0.5 s of walking should cover 15 px: this one is blocked (jitter against a wall or a jam counts too)
		m.still += 0.5
		if m.still > s.maxStill {
			s.maxStill = m.still
		}
		if m.still > 0.3 { // blocked by a fountain, a bench...: sidestep along it a moment, then try again
			m.still, m.wander = 0, 0.9
			m.sideN++
			if m.sideN >= 3 { // boxed in (a corner between tables, the crowd): out to the nearest free spot and across the plaza
				m.sideN, m.wander = 0, 3
				gu.pos = g.lvl.NearestFree(gu.pos)
				m.wp = g.lvl.RandomRoam(s.rng)
				return true
			}
			px, py := -(to.Y-gu.pos.Y)/d, (to.X-gu.pos.X)/d
			if s.rng.Intn(2) == 0 {
				px, py = -px, -py
			}
			m.wp = Vec{gu.pos.X + px*70, gu.pos.Y + py*70}
			if g.lvl.SolidP(m.wp.X, m.wp.Y) || !g.lvl.Free(m.wp) {
				m.wp = Vec{gu.pos.X - px*70, gu.pos.Y - py*70}
			}
			if g.lvl.SolidP(m.wp.X, m.wp.Y) || !g.lvl.Free(m.wp) {
				m.wp = g.lvl.RandomRoam(s.rng)
			}
		}
	} else {
		m.still = 0
		if m.walkOK += 0.5; m.walkOK > 1.5 {
			m.sideN, m.walkOK = 0, 0
		}
	}
	return true
}

// royStepBy: move by (dx,dy) axis by axis where the floor is free.
func (g *Game) royStepBy(m *royMem, dx, dy float64) {
	p := &m.gu.pos
	if !g.lvl.SolidP(p.X+dx, p.Y) {
		p.X += dx
	}
	if !g.lvl.SolidP(p.X, p.Y+dy) {
		p.Y += dy
	}
}

// royPush: a soft push from the neighbours that are too close (so the crowd does not pile up on one spot).
func (g *Game) royPush(m *royMem, dt float64) {
	s, gu := g.royale, m.gu
	cx, cy := int(gu.pos.X/royCell), int(gu.pos.Y/royCell)
	var px, py float64
	for y := maxI(0, cy-1); y <= minI(royRows-1, cy+1); y++ {
		for x := maxI(0, cx-1); x <= minI(royCols-1, cx+1); x++ {
			for i := s.head[y*royCols+x]; i >= 0; i = s.nxt[i] {
				o := &s.mems[i]
				if o == m || o.gu.out() {
					continue
				}
				dx, dy := gu.pos.X-o.gu.pos.X, gu.pos.Y-o.gu.pos.Y
				if d2 := dx*dx + dy*dy; d2 < 49 {
					d := math.Max(0.5, math.Sqrt(d2))
					px += dx / d * (7 - d)
					py += dy / d * (7 - d)
				}
			}
		}
	}
	if px != 0 || py != 0 {
		g.royStepBy(m, px*dt*1.5, py*dt*1.5)
	}
}

// royTestNoTargets: the tests of the crowd alone: nobody goes for the players.
var royTestNoTargets bool

// royPick: choose who to go for: the NEAREST one, a guest or a player (no bias, no "not now"). With few left (royFewLeft)
// everybody knows where everybody is and goes straight for the ones left.
func (g *Game) royPick(m *royMem) {
	s, gu := g.royale, m.gu
	m.tgt, m.tp = nil, nil
	var bm *royMem
	bd := math.MaxFloat64
	if s.alive > royFewLeft {
		bm, bd = s.nearest(gu.pos, royNearR, m)
	}
	if bm == nil {
		bm, bd = s.nearestAll(gu.pos, m)
	}
	var bp *Player
	pd := math.MaxFloat64
	for _, p := range g.players() {
		if p == nil || p.dead || p.hidden || royTestNoTargets {
			continue
		}
		if d := dist(gu.pos, p.pos); d < pd {
			bp, pd = p, d
		}
	}
	if bp != nil && (bm == nil || pd < bd) {
		m.tp = bp
		return
	}
	m.tgt = bm
}

// nearestAll: the nearest guest on his feet anywhere in the arena (few left / nobody close).
func (s *royaleState) nearestAll(pos Vec, self *royMem) (*royMem, float64) {
	var best *royMem
	bd := math.MaxFloat64
	for i := range s.mems {
		o := &s.mems[i]
		if o == self || o.gu.out() {
			continue
		}
		dx, dy := o.gu.pos.X-pos.X, o.gu.pos.Y-pos.Y
		if d := dx*dx + dy*dy; d < bd {
			best, bd = o, d
		}
	}
	return best, math.Sqrt(bd)
}

// royStrike: the blow lands on his target if it is still within reach.
func (g *Game) royStrike(m *royMem) {
	s0 := g.royale
	gu := m.gu
	gu.stabT = 0.25
	if m.tp != nil && !m.tp.dead {
		if dist(gu.pos, m.tp.pos) <= royHitR+3 {
			g.royaleHit(m.tp, gu.pos)
		}
		return
	}
	if o := m.tgt; o != nil && !o.gu.out() && dist(gu.pos, o.gu.pos) <= royHitR && s0.rng.Float64() < royHitChance {
		o.hp--
		if o.hp <= 0 {
			g.royaleKill(o.gu, false)
			return
		}
		o.st, o.t, o.recT = 2, 0, 0.3
		o.stun = 0.25
		d := math.Max(1, dist(gu.pos, o.gu.pos))
		o.kv = Vec{(o.gu.pos.X - gu.pos.X) / d * 90, (o.gu.pos.Y - gu.pos.Y) / d * 90}
		if o.hunt <= 0 {
			o.tgt, o.tp = m, nil // he answers the one who hit him (unless he is on a hunt)
		}
	}
}
