package game

import "math"

// The authorities against the T-Rex (Isla Nublada, 2026-11-09; v1.9.1: every unit shoots, it falls and gets up).
//
//   - Whatever the T-Rex kills on the island is reported like the player's kills (Body.byRex):
//     a witness calls, the local police come first and then the group of the stretch
//     (police_groups.go, k = every death of the party). It never gives the player stars.
//   - EVERY unit of the police (local police, FBI, army, SWAT, Pawer Rangers) shoots it when it sees it: a little
//     damage per shot (rexShotDamage), at its own pace (rexShotGap). The player cannot hurt it.
//   - With 0 life it falls and stays on the ground rexDownTime seconds (it does not step, eat or kill); then it
//     gets up with all its life and goes on. It can fall again, as many times as it takes.
//   - The Pawer Rangers fight it hand to hand and, when they lose, it turns on them.

const (
	rexMaxHP      = 600.0 // a lot of life: a lone officer would need ~15 minutes, a group of police and FBI a few
	rexDownTime   = 30.0  // seconds on the ground after falling
	rexSlowMin    = 0.75  // its speed at 0 life (x1 at full life)
	rexFightRange = 210.0 // how far the armed groups engage it from
	rexMeleeRange = 40.0  // the Pawer Rangers hit it from this close
)

// rexShotDamage: the life one shot (or blow) of this unit takes from it.
func rexShotDamage(unit int) float64 {
	switch unit {
	case unitPolice:
		return 1
	case unitFBI:
		return 2
	case unitSWAT:
		return 3
	case unitMilitary:
		return 5
	case unitRangers:
		return 8
	}
	return 0
}

// rexShotGap: the base seconds between two shots of this unit (a random extra of up to 40 % is added).
func rexShotGap(unit int) float64 {
	switch unit {
	case unitPolice:
		return 1.7
	case unitFBI:
		return 1.4
	case unitSWAT:
		return 1.2
	case unitMilitary:
		return 1.0
	case unitRangers:
		return 0.5
	}
	return 2
}

// rexDamage: the life the T-Rex is left with after a hit of this unit (never below 0).
func rexDamage(hp float64, unit int) float64 {
	return math.Max(0, hp-rexShotDamage(unit))
}

// rexSlow: how fast it still moves with this much life.
func rexSlow(hp float64) float64 {
	return rexSlowMin + (1-rexSlowMin)*clampF(hp/rexMaxHP, 0, 1)
}

// dbgRexKill: -trexkill (debug) sends the Pawer Rangers to the island and their blows bring it down at once.
var dbgRexKill bool

// copRexHook: the officers that fight the T-Rex this frame (true = the normal behaviour is skipped).
func (g *Game) copRexHook(c *Cop, dt float64) bool {
	r := g.rex
	if r == nil || !g.isIsland() || r.state == jrSleep || r.state == jrDown || c.medic || c.state == cLeave || c.state == cArrest {
		return false
	}
	if rexShotDamage(c.kind) <= 0 {
		return false
	}
	d := dist(c.pos, r.pos)
	if d > rexFightRange || !g.lvl.LOS(c.pos, Vec{r.pos.X, r.pos.Y - 10}) {
		return false
	}
	c.dir = faceTo(c.pos, r.pos)
	c.shootT -= dt
	if c.kind == unitRangers {
		if d > rexMeleeRange {
			c.repath -= dt
			if c.repath <= 0 || len(c.path) == 0 {
				c.repath = 0.4
				c.path = g.lvl.Path(c.pos, r.pos)
			}
			g.copWalk(c, copChaseSpeed, dt)
			return true
		}
		c.moving = false
		if c.shootT <= 0 {
			c.shootT = rexShotGap(c.kind) * (1 + g.rng.Float64()*0.4)
			g.rexHit(c)
		}
		return true
	}
	// police, FBI, military and SWAT: they stop and fire
	c.moving = false
	if c.shootT <= 0 {
		c.shootT = rexShotGap(c.kind) * (1 + g.rng.Float64()*0.4)
		g.rexHit(c)
	}
	return true
}

// rexShot is the tracer of a shot at the T-Rex: a thin bright line that lasts a moment.
type rexShot struct {
	from, to Vec
	t        float64
}

// rexHit: one hit on the T-Rex, with visible damage. The muzzle flash and the tracer are the warning of the shot.
func (g *Game) rexHit(c *Cop) {
	r := g.rex
	before := r.hp
	r.hp = rexDamage(r.hp, c.kind)
	if dbgRexKill && c.kind == unitRangers {
		r.hp = 0
	}
	at := Vec{r.pos.X + (g.rng.Float64()-0.5)*30, r.pos.Y - 24 - g.rng.Float64()*20}
	r.hurtT = 0.25
	if c.kind == unitRangers {
		g.snd.Play("stab")
		g.burst(at, 10, 90, rgb(0xffe040), 0.4, 2, 0) // the sparks of a karate kick
		if c.icon == "" {
			c.icon, c.iconT = "¡HIYAA!", 0.8
		}
	} else {
		g.snd.Play("boom")
		g.burst(Vec{c.pos.X + float64(dirDX(c.dir))*8, c.pos.Y - 14}, 5, 60, rgb(0xffe890), 0.15, 2, 0) // muzzle flash
		g.burst(at, 6, 70, rgb(0xffb040), 0.3, 2, 0)
		g.rexShots = append(g.rexShots, rexShot{from: Vec{c.pos.X, c.pos.Y - 14}, to: at, t: 0.14})
		if len(g.rexShots) > 24 {
			g.rexShots = g.rexShots[len(g.rexShots)-24:]
		}
		if c.icon == "" {
			c.icon, c.iconT = "¡FUEGO!", 1
		}
	}
	if r.hp < before {
		g.burst(at, 8, 60, rgb(0xb01818), 0.5, 2, 200) // it bleeds
	}
	if r.hp <= 0 {
		g.rexFall()
		return
	}
	// the Pawer Rangers fighting hand to hand: now and then it turns on them
	if c.kind == unitRangers && r.state != jrEat && g.rng.Float64() < 0.08 {
		cs := g.copCSFor(c)
		cc := c
		r.cur = rexPrey{id: cc, at: func() Vec { return cc.pos }, cs: cs, alive: func() bool { return g.copInList(cc) },
			kill: func() { g.rexKillCop(cc, cs) }}
		r.state, r.repath = jrChase, 0
	}
}

func dirDX(d Dir) int {
	switch d {
	case DirLeft:
		return -1
	case DirRight:
		return 1
	}
	return 0
}

// rexFall: the T-Rex goes down and stays on the ground rexDownTime seconds. It is not a guest: no stars, no points,
// the party goes on as before.
func (g *Game) rexFall() {
	r := g.rex
	if r == nil || r.state == jrDown {
		return
	}
	r.eatBody, r.eatCS = nil, nil
	r.hp, r.state, r.downT = 0, jrDown, rexDownTime
	r.path, r.cur, r.moving, r.tailT = nil, rexPrey{}, false, 0
	g.snd.Play("rex_roar")
	g.shake = 0.7
	for i := 0; i < 3; i++ {
		g.rexSplat(Vec{r.pos.X + (g.rng.Float64()-0.5)*50, r.pos.Y - 10}, nil)
	}
	g.burst(Vec{r.pos.X, r.pos.Y - 20}, 50, 140, rgba(0xb8a888, 220), 1.2, 3, 40)
	g.say("¡Han tumbado al T-Rex! Se levanta en 30 segundos.")
}

// rexGetUp: after the 30 seconds it recovers ALL its life and goes on trampling and eating.
func (g *Game) rexGetUp() {
	r := g.rex
	r.hp, r.state, r.roarT, r.downT = rexMaxHP, jrRoar, 1.6, 0
	r.roarIn = 14 + g.rng.Float64()*12
	r.repath = 0
	g.snd.Play("rex_roar")
	g.shake = 0.5
	g.burst(Vec{r.pos.X, r.pos.Y - 10}, 36, 110, rgba(0xb8a888, 210), 1.1, 3, 40)
	g.scareAround(r.pos, 300)
}

// partyDeaths: the guests dead in this party, whoever killed them (the police groups count them all).
func (g *Game) partyDeaths() int {
	n := 0
	for _, gu := range g.guests {
		if gu.dead {
			n++
		}
	}
	return n
}

// rexWitnesses: whoever sees the T-Rex eat somebody knows about the body; the nearest runs to call.
func (g *Game) rexWitnesses(b *Body) {
	if !b.byRex {
		return
	}
	var best *Guest
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.state == gZombie || gu.state == gLift {
			continue
		}
		if g.sees(gu.pos, gu.dir, b.pos, guestRange*1.5, -0.2) { // a T-Rex eating is hard to miss
			g.knowBody(gu, b)
			if best == nil || dist(gu.pos, b.pos) < dist(best.pos, b.pos) {
				best = gu
			}
		}
	}
	if best != nil && g.callerAvailable() {
		if g.alertPos == (Vec{}) {
			g.alertPos = b.pos
		}
		g.becomeCaller(best)
	}
}
