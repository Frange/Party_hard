package main

import "math"

// ---------------------------------------------------------------------------
// VIP GUARDS THAT THROW YOU OUT (v1.7.0, user point 5). A warning of the ladder (vipwarn.go) no longer teleports
// the player to the gate:
//   - caught OUTSIDE the zone (chased out, or in front of the gate): he is knocked to the floor (or stunned) right
//     where he is; nobody moves him.
//   - caught INSIDE: the guard grabs him by the collar and drags him out through the gate, then throws him to the
//     floor. The spot changes with where he was caught and the route of the guard (left or right of the gate, a
//     little nearer or farther): never the very same place every time.
// While he is dragged the player cannot move (knockT kept up) and nobody can warn him again (vipImmT kept up).
// No dice of its own: the spot comes from a hash of the positions, so the shared g.rng never moves.
// ---------------------------------------------------------------------------

type vipDragJob struct {
	p    *Player
	gd   *Guard
	to   Vec     // where he will be thrown, outside the gate
	warn int     // 1 = to the floor, 2 = stars
	t    float64 // seconds dragging (vipDragMax ends it anyway)
}

const (
	vipDragSpeed = 46.0 // a guard hauling a grown-up: slower than his chase (57)
	vipDragMax   = 9.0  // a drag that does not get there in this time ends where it is (thrown to the exit spot)
	vipDragGap   = 10.0 // the player trails this far behind the guard
)

func (z *vipZone) dragOf(p *Player) *vipDragJob {
	for _, j := range z.drags {
		if j.p == p {
			return j
		}
	}
	return nil
}

func (z *vipZone) dragBy(gd *Guard) *vipDragJob {
	for _, j := range z.drags {
		if j.gd == gd {
			return j
		}
	}
	return nil
}

// touchesAt: inside the zone or on the gate (the place version of touches).
func (z *vipZone) touchesAt(v Vec) bool { return z.inside(v.X, v.Y) || z.gate.Has(v.X, v.Y) }

// vipDragHash: a small mix of the catch positions (where he was, where the guard came from, which player).
func vipDragHash(a, b Vec, idx int) uint32 {
	h := uint32(2166136261)
	for _, v := range []int{int(a.X), int(a.Y), int(b.X), int(b.Y), idx} {
		h ^= uint32(v)
		h *= 16777619
	}
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return h
}

// vipDragExit: where the guard throws him. Past the gate, on the side the player was caught (he is pulled out the
// short way), shifted by the guard's route; a spot that is walkable, outside the zone and reachable.
func (g *Game) vipDragExit(z *vipZone, p *Player, gd *Guard, idx int) (Vec, bool) {
	h := vipDragHash(p.pos, gd.pos, idx)
	side := clampF((p.pos.X-z.gx)*0.45, -30, 30)
	base := z.in.Y + z.in.H + 34
	for k := 0; k < 8; k++ {
		hk := h>>(uint(k)*3) ^ uint32(k)*0x9e3779b9
		jx := float64(int(hk%25) - 12)
		jy := float64((hk / 25) % 16)
		pt := Vec{math.Round(z.gx + side + jx + float64(idx*16-8)), math.Round(base + jy)}
		if k >= 4 { // the side spots did not fit: closer to the middle of the gate
			pt.X = math.Round(z.gx + jx*0.5 + float64(idx*16-8))
		}
		if g.lvl.vipGroundBad(pt) || z.touchesAt(pt) {
			continue
		}
		if len(g.lvl.Path(p.pos, pt)) == 0 {
			continue
		}
		return pt, true
	}
	pt := z.exitPoint(idx)
	return pt, !g.lvl.vipGroundBad(pt) && len(g.lvl.Path(p.pos, pt)) > 0
}

// vipDragStart: gd grabs p (caught inside) and starts hauling him out. False when there is no way out (the caller
// then throws him to the old exit spot).
func (g *Game) vipDragStart(z *vipZone, p *Player, gd *Guard, warn int) bool {
	to, ok := g.vipDragExit(z, p, gd, g.playerIndex(p))
	if !ok {
		return false
	}
	path := g.lvl.Path(gd.pos, to)
	if len(path) == 0 {
		return false
	}
	z.drags = append(z.drags, &vipDragJob{p: p, gd: gd, to: to, warn: warn})
	gd.path, gd.state, gd.timer = path, gdWait, 0
	p.carrying = nil
	p.moving = false
	p.knockT = math.Max(p.knockT, 0.3)
	p.vipImmT = math.Max(p.vipImmT, vipImmuneTime)
	return true
}

// vipDragStep: the guard of a drag walks to the exit with the player behind him. True while gd is dragging.
func (g *Game) vipDragStep(gd *Guard, z *vipZone, dt float64) bool {
	j := z.dragBy(gd)
	if j == nil {
		return false
	}
	p := j.p
	j.t += dt
	if len(gd.path) == 0 {
		gd.path = g.lvl.Path(gd.pos, j.to)
	}
	arr := g.guardWalk(gd, vipDragSpeed, dt)
	if gd.moving {
		gd.anim += dt * stridePhase(gd.curSpd)
	}
	// held by the collar: he trails behind the guard, along the same way
	if d := dist(gd.pos, p.pos); d > vipDragGap {
		k := (d - vipDragGap) / d
		p.pos = Vec{p.pos.X + (gd.pos.X-p.pos.X)*k, p.pos.Y + (gd.pos.Y-p.pos.Y)*k}
	}
	p.moving = false
	p.knockT = math.Max(p.knockT, 0.25)
	p.vipImmT = math.Max(p.vipImmT, vipImmuneTime)
	if (arr && dist(gd.pos, j.to) < 6) || j.t > vipDragMax {
		g.vipDragEnd(z, j)
	}
	return true
}

// vipDragEnd: the guard throws him to the floor outside and goes back to his post.
func (g *Game) vipDragEnd(z *vipZone, j *vipDragJob) {
	for i, o := range z.drags {
		if o == j {
			z.drags = append(z.drags[:i], z.drags[i+1:]...)
			break
		}
	}
	p := j.p
	if j.gd != nil {
		j.gd.path, j.gd.state, j.gd.timer = nil, gdWait, 0
	}
	if p == nil || p.dead || p.jail.held {
		return
	}
	if z.touchesAt(p.pos) || g.lvl.vipGroundBad(p.pos) { // the drag did not get out (timeout): he lands at the spot
		p.pos = j.to
	}
	p.dir = DirDown
	g.vipThrow(p, j.warn)
	p.vipImmT = vipImmuneTime
}

// vipThrow: the floor (1st warning) or the stars (2nd), right where p is.
func (g *Game) vipThrow(p *Player, warn int) {
	head := Vec{p.pos.X, p.pos.Y - 14}
	if warn <= 1 {
		p.knockT = math.Max(p.knockT, vipKnockTime)
		g.snd.Play("thud")
		g.burst(head, 6, 40, rgb(0xd8d0c0), 0.4, 2, 120)
		return
	}
	p.knockT = 0
	p.stunT = vipStunTime
	g.snd.Play("stab")
	g.shake = 0.25
	g.burst(head, 12, 80, rgb(0xb01818), 0.5, 2, 200)
}

// vipDragWatch: a drag ends at once when the guard falls, the player dies or the police take him.
func (g *Game) vipDragWatch(z *vipZone) {
	for i := len(z.drags) - 1; i >= 0; i-- {
		j := z.drags[i]
		if j.gd == nil || j.gd.dead || j.p == nil || j.p.dead || j.p.jail.held {
			z.drags = append(z.drags[:i], z.drags[i+1:]...)
			if j.p != nil && !j.p.dead {
				j.p.knockT = math.Min(j.p.knockT, 0.3) // let go: he gets up at once where he is
			}
		}
	}
}
