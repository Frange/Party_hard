package main

import (
	"math"
	"sort"
)

// Zombies in a PLATOON (owner: "ahora van todos juntos"): every zombie used to head for the nearest guest by the same
// path, so a bite chain became one blob. Now each zombie has his own taste and course (zombieSpread):
//   - a freshly turned zombie shuffles off at random for a few seconds before hunting (dispersal);
//   - the target is picked among several nearby guests with a penalty for guests another zombie already follows,
//     held for a few seconds, then reconsidered;
//   - he aims at a personal spot next to the target, repaths on his own clock, walks a bit faster or slower;
//   - boids-like separation keeps zombies from stacking on each other.
//
// They stay slow (speed 8 +-25 %) and one stab still puts one down. zombieSpreadOff restores the old blob (tests only).
var zombieSpreadOff bool

const (
	zombieSepR    = 20.0 // closer than this two zombies push each other apart
	zombieSepV    = 16.0 // px/s of the push (a zombie walks at about 8)
	zombieTgtPen  = 55.0 // distance penalty per zombie already following the same guest
	zombieDisperT = 3.0  // seconds of free shuffling after turning (+ up to zombieDisperX)
	zombieDisperX = 4.0
)

type zombieSpread struct {
	tgt     *Guest
	tgtT    float64 // seconds before he reconsiders his target
	roamT   float64 // dispersal: shuffles randomly until then
	speedK  float64
	repathK float64
	ang, r  float64 // personal spot around the target
}

func (g *Game) zSpread(gu *Guest) *zombieSpread {
	if gu.zsp == nil {
		gu.zsp = &zombieSpread{
			roamT:   zombieDisperT + g.rng.Float64()*zombieDisperX,
			speedK:  0.8 + g.rng.Float64()*0.45,
			repathK: 0.6 + g.rng.Float64()*0.9,
			ang:     g.rng.Float64() * 2 * math.Pi,
			r:       10 + g.rng.Float64()*16,
		}
	}
	return gu.zsp
}

// zombieFollowers: zombies (other than me) that have this guest as their target.
func (g *Game) zombieFollowers(me *Guest, c *Guest) int {
	n := 0
	for _, o := range g.guests {
		if o != me && o.state == gZombie && o.zsp != nil && o.zsp.tgt == c {
			n++
		}
	}
	return n
}

// zombiePickTarget: one of the guests within the smell radius, with a penalty for crowded ones and some luck.
func (g *Game) zombiePickTarget(gu *Guest, zs *zombieSpread, reach float64) *Guest {
	type cand struct {
		c *Guest
		s float64
	}
	var cs []cand
	for _, o := range g.guests {
		if o.out() || o.state == gZombie || o.state == gLift {
			continue
		}
		d := dist(gu.pos, o.pos)
		if d >= reach {
			continue
		}
		cs = append(cs, cand{o, d + zombieTgtPen*float64(g.zombieFollowers(gu, o)) + g.rng.Float64()*70})
	}
	if len(cs) == 0 {
		return nil
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].s < cs[j].s })
	return cs[0].c
}

// zombieSeparate: boids separation, a small push away from the zombies that are too close (never into a wall).
func (g *Game) zombieSeparate(gu *Guest, dt float64) {
	var push Vec
	for _, o := range g.guests {
		if o == gu || o.state != gZombie || o.out() {
			continue
		}
		dx, dy := gu.pos.X-o.pos.X, gu.pos.Y-o.pos.Y
		d := math.Hypot(dx, dy)
		if d >= zombieSepR {
			continue
		}
		if d < 0.01 { // exactly on top of each other: a stable personal direction
			a := float64(len(gu.name)%7) + gu.pos.X
			dx, dy, d = math.Cos(a), math.Sin(a), 1
		}
		w := (zombieSepR - d) / zombieSepR
		push.X += dx / d * w
		push.Y += dy / d * w
	}
	if push.X == 0 && push.Y == 0 {
		return
	}
	np := Vec{gu.pos.X + push.X*zombieSepV*dt, gu.pos.Y + push.Y*zombieSepV*dt}
	if g.lvl.Free(np) && !g.lvl.SolidP(np.X, np.Y) {
		gu.pos = np
	}
}

// zombieCourse: where this zombie heads when he has not got the player in sight: (spot, true) or (_, false) = wander.
func (g *Game) zombieCourse(gu *Guest, dt float64) (Vec, bool) {
	zs := g.zSpread(gu)
	if zs.roamT > 0 {
		zs.roamT -= dt
		zs.tgt = nil
		return Vec{}, false
	}
	zs.tgtT -= dt
	reach := g.twistSight(zombieSmellR)
	if zs.tgt != nil && (zs.tgt.out() || zs.tgt.state == gZombie || zs.tgt.state == gLift || dist(gu.pos, zs.tgt.pos) > reach*1.3) {
		zs.tgt = nil
	}
	if zs.tgt == nil || zs.tgtT <= 0 {
		zs.tgt = g.zombiePickTarget(gu, zs, reach)
		zs.tgtT = 4 + g.rng.Float64()*4
	}
	if zs.tgt == nil {
		return Vec{}, false
	}
	tp := zs.tgt.pos
	if dist(gu.pos, tp) > 40 { // far away: head for a personal spot beside him, not for his feet (keeps the paths apart)
		np := Vec{tp.X + math.Cos(zs.ang)*zs.r, tp.Y + math.Sin(zs.ang)*zs.r}
		if g.lvl.Free(np) && !g.lvl.SolidP(np.X, np.Y) {
			tp = np
		}
	}
	return tp, true
}
