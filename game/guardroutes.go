package game

import (
	"image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// RUTAS VARIADAS DE LOS GUARDIAS (v1.5.0). The patrol routes of def.Guards were the same every party: guard k
// walked route k from its first point, always in the same order. Now, once per party and with dice of their own
// (guardDice, never g.rng, so no other throw of the party moves):
//  1. 2-4 EXTRA points per level are added to the routes: corners of the roam areas, dance floors, bars and
//     toilets that no route passes near today. Each one must be reachable from the start (the same flood fill as
//     layoutReach), off pools, skate bowls, roads, rails and the VIP zone, and it joins the nearest route only.
//  2. the ORDER of the points of every route is shuffled, it starts at one of its original points (so a guard
//     never appears next to the player's start) and some routes go there and back (ida-vuelta).
//  3. every 30-60 s a guard may walk a short ROUND to a bar, toilet or dance floor near his post and then goes
//     back to his route; only one guard at a time and for 20 s at most, so the doors are never left alone long.
// Same number of guards, same speeds. Levels with an editor correction (def.edited) keep their routes as drawn;
// the STEALTH mode only shuffles (no extra points, no rounds); the parties in guardFixedIcons are left alone.

var (
	guardRng     *rand.Rand
	guardSeed    int64 // -guardroute N / tests: non-zero = deterministic
	guardVaryOff bool  // tests: the old fixed routes (the "before" of the coverage measure)
	dbgGuardPath bool  // -guardtrace: every route guard leaves a dotted trail (debug captures)
	guardRoundsN int   // rounds started since the program began (tests)
)

func guardDice() *rand.Rand {
	if guardRng == nil {
		sd := guardSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		guardRng = rand.New(rand.NewSource(sd))
	}
	return guardRng
}

// guardReseed: tests and -guardroute. Starts the dice again with that seed.
func guardReseed(seed int64) { guardSeed, guardRng = seed, nil }

// guardFixedIcons: parties whose guards have rules of their own (the police station's officers, by another
// package) and keep their routes.
var guardFixedIcons = map[string]bool{"festival": true, "comisaria": true, "neon": true, "bank": true}

const (
	guardExtraFar   = 90.0  // an extra point is "new ground" when no route passes this close
	guardExtraJoin  = 260.0 // ...and it joins a route only when one of its points is this close
	guardStartFar   = 200.0 // a guard starts at an original point at least this far from Start when he can (~10 s)
	guardRoundNear  = 300.0 // a round goes to a spot this close to the guard's post
	guardRoundMax   = 20.0  // seconds a round may last before the guard goes back to his route
	guardRoundMin   = 30.0  // seconds between rounds: 30..60
	guardRoundSpan  = 30.0
	guardTrailEvery = 0.5
)

// guardRound: the per-guard state of the varied patrol (zero value = an ordinary fixed guard).
type guardRound struct {
	ok      bool    // this guard may go on rounds
	on      bool    // he is on one now
	until   float64 // g.time when the round ends whatever happens
	next    float64 // g.time of the next possible round
	targets []Vec   // spots of interest near his post
	trail   []Vec   // -guardtrace
	trailT  float64
}

// guardPlan: what planGuardRoutes decided for a party.
type guardPlan struct {
	routes   [][]Vec
	rounds   []Vec // spots of interest for the rounds (validated)
	extras   []Vec // the extra points that joined a route
	roundsOn bool  // rounds allowed in this party
}

// guardVaries: does this party get varied routes at all?
func guardVaries(def *LevelDef) bool {
	return !guardVaryOff && def != nil && !def.edited && !def.Custom && !guardFixedIcons[def.Icon] && len(def.Guards) > 0
}

// guardSpot: p moved to the nearest free spot, if that is a good place for a guard to walk to.
func guardSpot(l *Level, reach []bool, p Vec) (Vec, bool) {
	q := l.NearestFree(p)
	if dist(p, q) > 24 {
		return q, false
	}
	cx, cy := l.cellOf(q)
	if !l.cellFree(cx, cy) || l.SolidP(q.X, q.Y) || !reach[cy*l.cw+cx] {
		return q, false
	}
	d := l.Def
	if l.InPool(q) || dist(q, d.Start) < 70 || q.X < 16 || q.Y < 24 || q.X > d.W-16 || q.Y > d.H-12 {
		return q, false
	}
	for _, b := range l.bowls {
		if b.Grow(10).Has(q.X, q.Y) {
			return q, false
		}
	}
	for _, r := range d.Roads {
		if r.R.Grow(12).Has(q.X, q.Y) {
			return q, false
		}
	}
	if d.Road.W > 0 && d.Road.Grow(12).Has(q.X, q.Y) {
		return q, false
	}
	for _, ty := range d.Tracks {
		if q.Y > ty-26 && q.Y < ty+26 {
			return q, false
		}
	}
	if d.CarFrom.X != d.CarTo.X && q.Y > d.CarFrom.Y-36 && q.Y < d.CarFrom.Y+36 {
		return q, false // the street where the cars drive
	}
	if z := l.vip; z != nil && (z.in.Grow(40).Has(q.X, q.Y) || z.trig.Grow(20).Has(q.X, q.Y)) {
		return q, false
	}
	return q, true
}

// guardInterest: the spots of interest of the level (bars, toilets, dance floors) for the rounds.
func guardInterest(l *Level) []Vec {
	var pts []Vec
	pts = append(pts, l.POIs["drink"]...)
	pts = append(pts, l.POIs["toilet"]...)
	for _, r := range l.Def.Dance {
		pts = append(pts, r.Center())
	}
	return pts
}

// guardCandidates: the places that could become extra route points.
func guardCandidates(l *Level) []Vec {
	pts := guardInterest(l)
	for _, r := range l.Def.Roam {
		pts = append(pts, r.Center())
		if r.W > 80 && r.H > 60 { // the corners of the big areas
			in := 28.0
			pts = append(pts, Vec{r.X + in, r.Y + in}, Vec{r.X + r.W - in, r.Y + in}, Vec{r.X + in, r.Y + r.H - in}, Vec{r.X + r.W - in, r.Y + r.H - in})
		}
	}
	return pts
}

// routeNear: the distance from p to the nearest stretch of any route.
func routeNear(routes [][]Vec, p Vec) float64 {
	best := 1e18
	for _, rt := range routes {
		for i := range rt {
			a, b := rt[i], rt[(i+1)%len(rt)]
			if d := segDist(p, a, b); d < best {
				best = d
			}
		}
	}
	return best
}

// planGuardRoutes: the routes of this party (see the top of the file). It reads only rng and the level.
func planGuardRoutes(l *Level, def *LevelDef, rng *rand.Rand, stealth bool) guardPlan {
	var pl guardPlan
	for _, rt := range def.Guards {
		pl.routes = append(pl.routes, append([]Vec(nil), rt...))
	}
	if !guardVaries(def) {
		return pl
	}
	orig := make([]int, len(pl.routes)) // how many of the first points of each route are original
	for i, rt := range pl.routes {
		orig[i] = len(rt)
	}
	if !stealth {
		l.initNav()
		reach := l.reachFrom(l.NearestFree(def.Start))
		// 1. extra points on new ground
		var cands []Vec
		for _, c := range guardCandidates(l) {
			if q, ok := guardSpot(l, reach, c); ok && routeNear(def.Guards, q) > guardExtraFar {
				cands = append(cands, q)
			}
		}
		rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		want := 2 + rng.Intn(3)
		added := make([]int, len(pl.routes))
		for _, c := range cands {
			if len(pl.extras) >= want {
				break
			}
			apart := true
			for _, e := range pl.extras {
				if dist(e, c) < 110 {
					apart = false
				}
			}
			if !apart {
				continue
			}
			bi, bd := -1, guardExtraJoin
			for i, rt := range def.Guards {
				for _, p := range rt {
					if d := dist(p, c); d < bd && added[i] < 2 {
						bi, bd = i, d
					}
				}
			}
			if bi < 0 {
				continue
			}
			pl.routes[bi] = append(pl.routes[bi], c)
			added[bi]++
			pl.extras = append(pl.extras, c)
		}
		// spots for the rounds
		for _, c := range guardInterest(l) {
			if q, ok := guardSpot(l, reach, c); ok {
				pl.rounds = append(pl.rounds, q)
			}
		}
		pl.roundsOn = true
	}
	// 2. order, start and direction
	for i, rt := range pl.routes {
		if len(rt) < 2 {
			continue
		}
		start := rt[rng.Intn(orig[i])]              // an original point: the guard never appears somewhere new
		if dist(start, def.Start) < guardStartFar { // ...nor a few steps from the player's start, walking at him
			for _, p := range rt[:orig[i]] {
				if dist(p, def.Start) > dist(start, def.Start) {
					start = p
				}
			}
		}
		rng.Shuffle(len(rt), func(a, b int) { rt[a], rt[b] = rt[b], rt[a] })
		for k, p := range rt {
			if p == start {
				rt = append(rt[k:], rt[:k]...)
				break
			}
		}
		if len(rt) >= 3 && rng.Intn(5) < 2 { // there and back: a b c d c b
			for k := len(rt) - 2; k >= 1; k-- {
				rt = append(rt, rt[k])
			}
		}
		pl.routes[i] = rt
	}
	return pl
}

// guardRoundSetup: the rounds of a freshly made route guard.
func (g *Game) guardRoundSetup(gd *Guard, pl *guardPlan) {
	if !pl.roundsOn || gd.vip != 0 {
		return
	}
	for _, p := range pl.rounds {
		if dist(p, gd.home) > guardRoundNear {
			continue
		}
		mine := false
		for _, q := range gd.route {
			if dist(p, q) < 60 {
				mine = true
			}
		}
		if !mine {
			gd.gr.targets = append(gd.gr.targets, p)
		}
	}
	gd.gr.ok = len(gd.gr.targets) > 0
	gd.gr.next = guardRoundMin + guardDice().Float64()*guardRoundSpan
}

// guardRoundTick: before the guard's state machine. Ends a round that took too long or was cut short (a body,
// a chase, the metal detector...) and keeps the debug trail.
func (g *Game) guardRoundTick(gd *Guard, dt float64) {
	if dbgGuardPath && len(gd.route) > 0 && gd.vip == 0 {
		gd.gr.trailT -= dt
		if gd.gr.trailT <= 0 && len(gd.gr.trail) < 4000 {
			gd.gr.trailT = guardTrailEvery
			gd.gr.trail = append(gd.gr.trail, gd.pos)
		}
	}
	if !gd.gr.on {
		return
	}
	switch gd.state {
	case gdPatrol:
		if g.time > gd.gr.until { // too long: back to the route
			gd.path, gd.state, gd.timer = nil, gdWait, 0
		}
	case gdWait:
	default: // something more important came up
		gd.gr.on = false
		gd.gr.next = g.time + guardRoundMin + guardDice().Float64()*guardRoundSpan
	}
}

// guardRoundStart: in gdWait, when the guard is about to walk to his next route point. true = he goes on a
// round instead (his path is set; the route index does not move, so he goes back where he was heading).
func (g *Game) guardRoundStart(gd *Guard) bool {
	if gd.gr.on { // back from the round
		gd.gr.on = false
		gd.gr.next = g.time + guardRoundMin + guardDice().Float64()*guardRoundSpan
		return false
	}
	if !gd.gr.ok || gd.dead || g.time < gd.gr.next || g.stealth {
		return false
	}
	for _, o := range g.guards {
		if o != gd && o.gr.on && !o.dead {
			gd.gr.next = g.time + 5 // somebody else is out: try again a bit later
			return false
		}
	}
	d := guardDice()
	t := gd.gr.targets[d.Intn(len(gd.gr.targets))]
	path := g.lvl.Path(gd.pos, t)
	if len(path) == 0 || dist(path[len(path)-1], t) > 24 {
		gd.gr.next = g.time + guardRoundMin
		return false
	}
	gd.path = path
	gd.gr.on, gd.gr.until = true, g.time+guardRoundMax
	guardRoundsN++
	return true
}

// guardTrailCols: one colour per route guard in the -guardtrace dots.
var guardTrailCols = []color.RGBA{{255, 230, 40, 230}, {40, 230, 255, 230}, {255, 70, 200, 230}, {120, 255, 90, 230}, {255, 140, 40, 230}, {180, 120, 255, 230}}

// drawGuardTrails: -guardtrace. The dots every guard left behind and a cross on each point of his route.
func (g *Game) drawGuardTrails(dst *ebiten.Image) {
	n := 0
	for _, gd := range g.guards {
		if len(gd.route) == 0 || gd.vip != 0 {
			continue
		}
		c := guardTrailCols[n%len(guardTrailCols)]
		n++
		for _, p := range gd.gr.trail {
			fillRect(dst, g.wx(p.X)-1, g.wy(p.Y)-1, 3, 3, c)
		}
		for _, p := range gd.route {
			fillRect(dst, g.wx(p.X)-4, g.wy(p.Y), 9, 1, c)
			fillRect(dst, g.wx(p.X), g.wy(p.Y)-4, 1, 9, c)
		}
	}
}
