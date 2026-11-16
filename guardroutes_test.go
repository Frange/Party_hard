package main

import (
	"fmt"
	"math/rand"
	"testing"
)

var guardDefsCache []*LevelDef

// guardDefs: the built-in campaign, built once for these tests.
func guardDefs() []*LevelDef {
	if guardDefsCache == nil {
		guardDefsCache = builtinLevels()
	}
	return guardDefsCache
}

// guardLevels: the campaign parties (not retired) whose guards walk varied routes.
func guardLevels() []int {
	var out []int
	defs := guardDefs()
	for i := 0; i < campaignN && i < len(defs); i++ {
		if campaignRetired(i) {
			continue
		}
		if guardVaries(defs[i]) {
			out = append(out, i)
		}
	}
	return out
}

func guardRestore(t *testing.T) {
	sd, r, off, tr := guardSeed, guardRng, guardVaryOff, dbgGuardPath
	t.Cleanup(func() { guardSeed, guardRng, guardVaryOff, dbgGuardPath = sd, r, off, tr })
}

func routeSig(routes [][]Vec) string {
	return fmt.Sprint(routes)
}

// guardPointOK: p is a spot a guard can reach from the start (the layoutReach rule).
func guardPointOK(l *Level, reach []bool, p Vec) bool {
	q := l.NearestFree(p)
	cx, cy := l.cellOf(q)
	return dist(p, q) <= 24 && l.cellFree(cx, cy) && reach[cy*l.cw+cx]
}

// Different seeds give different patrols: at least 3 different ones per party with guards.
func TestGuardRoutesVaryBySeed(t *testing.T) {
	lv := guardLevels()
	if len(lv) < 15 {
		t.Fatalf("only %d parties vary their guards", len(lv))
	}
	for _, i := range lv {
		d := guardDefs()[i]
		l := layoutBuild(d)
		seen := map[string]bool{}
		for s := int64(1); s <= 12; s++ {
			pl := planGuardRoutes(l, d, rand.New(rand.NewSource(s)), false)
			seen[routeSig(pl.routes)] = true
		}
		if len(seen) < 3 {
			t.Errorf("%s: only %d different patrols in 12 seeds", d.Title, len(seen))
		}
	}
}

// Every point of every planned route (original or extra) is reachable from the start, in the original layout and
// in every layout variant; the number of routes never changes; reproducible with the same seed.
func TestGuardRoutesReachableAllVariants(t *testing.T) {
	extras := 0
	for _, i := range guardLevels() {
		base := guardDefs()[i]
		defs := []*LevelDef{base}
		for v := 1; v <= len(layoutPlans[base.Icon]); v++ {
			if vd := layoutApply(base, v); vd != nil {
				defs = append(defs, vd)
			}
		}
		for vi, d := range defs {
			l := layoutBuild(d)
			l.initNav()
			reach := l.reachFrom(l.NearestFree(d.Start))
			origOK := map[Vec]bool{}
			for _, rt := range d.Guards {
				for _, p := range rt {
					origOK[p] = guardPointOK(l, reach, p)
				}
			}
			for s := int64(1); s <= 25; s++ {
				pl := planGuardRoutes(l, d, rand.New(rand.NewSource(s)), false)
				again := planGuardRoutes(l, d, rand.New(rand.NewSource(s)), false)
				if routeSig(pl.routes) != routeSig(again.routes) {
					t.Fatalf("%s v%d seed %d: not reproducible", d.Title, vi, s)
				}
				if len(pl.routes) != len(d.Guards) {
					t.Fatalf("%s: %d routes, want %d", d.Title, len(pl.routes), len(d.Guards))
				}
				if len(pl.extras) > 4 {
					t.Errorf("%s: %d extra points", d.Title, len(pl.extras))
				}
				extras += len(pl.extras)
				for k, rt := range pl.routes {
					if rt[0] != d.Guards[k][0] && !inRoute(d.Guards[k], rt[0]) {
						t.Errorf("%s: route %d starts on a new point %v", d.Title, k, rt[0])
					}
					for _, p := range rt {
						ok, orig := origOK[p]
						if !orig {
							ok = guardPointOK(l, reach, p)
						}
						if !ok && orig {
							continue // an original point the level already had (not ours to judge)
						}
						if !ok {
							t.Errorf("%s v%d seed %d: extra point %v cannot be reached from the start", d.Title, vi, s, p)
						}
						if !orig && (l.InPool(p) || dist(p, d.Start) < 70) {
							t.Errorf("%s: extra point %v in a pool or on the start", d.Title, p)
						}
					}
				}
				for _, p := range pl.rounds {
					if !guardPointOK(l, reach, p) {
						t.Errorf("%s: round spot %v cannot be reached", d.Title, p)
					}
				}
			}
		}
	}
	if extras == 0 {
		t.Fatal("no extra points were ever added")
	}
}

func inRoute(rt []Vec, p Vec) bool {
	for _, q := range rt {
		if q == p {
			return true
		}
	}
	return false
}

// A party with an editor correction keeps its routes exactly; the stealth mode only shuffles; the fixed parties
// (police station) and the switch for tests leave everything as it was.
func TestGuardRoutesEditedStealthFixed(t *testing.T) {
	guardRestore(t)
	for _, i := range guardLevels() {
		d := guardDefs()[i]
		l := layoutBuild(d)
		ed := cloneDef(d)
		ed.edited = true
		if pl := planGuardRoutes(l, ed, rand.New(rand.NewSource(3)), false); routeSig(pl.routes) != routeSig(d.Guards) || pl.roundsOn {
			t.Errorf("%s: an edited party changed its routes", d.Title)
		}
		fx := cloneDef(d)
		fx.Icon = "festival"
		if pl := planGuardRoutes(l, fx, rand.New(rand.NewSource(3)), false); routeSig(pl.routes) != routeSig(d.Guards) {
			t.Errorf("%s: a fixed party changed its routes", d.Title)
		}
		for s := int64(1); s < 8; s++ {
			pl := planGuardRoutes(l, d, rand.New(rand.NewSource(s)), true)
			if len(pl.extras) > 0 || pl.roundsOn {
				t.Errorf("%s: stealth added points or rounds", d.Title)
			}
			for k, rt := range pl.routes {
				for _, p := range rt {
					if !inRoute(d.Guards[k], p) {
						t.Errorf("%s: stealth route has a new point", d.Title)
					}
				}
			}
		}
	}
	d := guardDefs()[guardLevels()[0]]
	guardVaryOff = true
	if pl := planGuardRoutes(layoutBuild(d), d, rand.New(rand.NewSource(3)), false); routeSig(pl.routes) != routeSig(d.Guards) {
		t.Error("guardVaryOff still changes the routes")
	}
}

// The plan and the rounds never throw g.rng (the other dice of the party do not move).
func TestGuardRoutesRngUntouched(t *testing.T) {
	guardRestore(t)
	guardReseed(11)
	g := &Game{rng: rand.New(rand.NewSource(42))}
	ref := rand.New(rand.NewSource(42))
	i := guardLevels()[0]
	d := guardDefs()[i]
	g.lvl = layoutBuild(d)
	pl := planGuardRoutes(g.lvl, d, guardDice(), false)
	for k, rt := range pl.routes {
		gd := &Guard{pos: rt[0], route: rt, home: d.Guards[k][0], state: gdWait}
		g.guardRoundSetup(gd, &pl)
		g.guards = append(g.guards, gd)
	}
	for step := 0; step < 4000; step++ {
		g.time += 0.05
		for _, gd := range g.guards {
			g.guardRoundTick(gd, 0.05)
			if step%20 == 0 {
				g.guardRoundStart(gd)
			}
		}
	}
	if g.rng.Int63() != ref.Int63() {
		t.Fatal("the guard routes threw g.rng")
	}
}

// guardSim: load party i and walk only its guards for secs; returns the share of the reachable floor seen
// within 40 px of a route guard, and the distance walked by each route guard.
func guardSim(g *Game, i int, secs float64) (cover float64, walked []float64, nGuards int) {
	g.loadLevel(i)
	g.guests, g.cops = nil, nil
	g.p.hidden = true
	l := g.lvl
	l.initNav()
	reach := l.reachFrom(l.NearestFree(l.Def.Start))
	total := 0
	for _, r := range reach {
		if r {
			total++
		}
	}
	seen := make([]bool, len(reach))
	var rg []*Guard
	for _, gd := range g.guards {
		if gd.vip == 0 && len(gd.route) >= 2 && !g.guardAsleep(gd) {
			rg = append(rg, gd)
		}
	}
	walked = make([]float64, len(rg))
	last := make([]Vec, len(rg))
	for k, gd := range rg {
		last[k] = gd.pos
	}
	dt := 1.0 / 30
	const rad = 5 // cells (40 px)
	for step := 0; float64(step)*dt < secs; step++ {
		g.time += dt
		for _, gd := range g.guards {
			g.updateGuard(gd, dt)
		}
		for k, gd := range rg {
			walked[k] += dist(last[k], gd.pos)
			last[k] = gd.pos
			if step%8 != 0 {
				continue
			}
			cx, cy := l.cellOf(gd.pos)
			for dy := -rad; dy <= rad; dy++ {
				for dx := -rad; dx <= rad; dx++ {
					x, y := cx+dx, cy+dy
					if dx*dx+dy*dy <= rad*rad && x >= 0 && y >= 0 && x < l.cw && y < l.ch && reach[y*l.cw+x] {
						seen[y*l.cw+x] = true
					}
				}
			}
		}
	}
	n := 0
	for _, s := range seen {
		if s {
			n++
		}
	}
	return float64(n) / float64(maxI(total, 1)), walked, routeGuardCount(g)
}

// routeGuardCount: the guards made from the level's routes (one per route, its first point an original one) plus
// the special guard; the guards of the events (torch, sleeper, VIP staff) come from other dice and do not count.
func routeGuardCount(g *Game) int {
	d := g.lvl.Def
	n := 0
	for k, gd := range g.guards {
		if k < len(d.Guards) && gd.vip == 0 && !gd.special && inRoute(d.Guards[k], gd.route[0]) {
			n++
		}
		if gd.special {
			n++
		}
	}
	return n
}

// No route guard stands stuck in 120 simulated seconds, the number of guards is the same as with the old fixed
// routes, and the coverage of the floor at 90 s goes up (printed: before / after).
func TestGuardPatrolCoverageAndNoStuck(t *testing.T) {
	if testing.Short() {
		t.Skip("long simulation")
	}
	guardRestore(t)
	g := layerGame(t, false)
	mode := g.mode
	t.Cleanup(func() { g.mode = mode })
	var sumB, sumA float64
	n := 0
	rounds0 := guardRoundsN
	for _, i := range guardLevels() {
		guardVaryOff = true
		g.rng = rand.New(rand.NewSource(5))
		before, _, nb := guardSim(g, i, 90)
		guardVaryOff = false
		after := 0.0
		for s := int64(1); s <= 3; s++ {
			guardReseed(s)
			g.rng = rand.New(rand.NewSource(5))
			c, walked, na := guardSim(g, i, 90)
			after += c / 3
			if na != nb {
				t.Errorf("%s: %d guards, %d with fixed routes", g.lvl.Def.Title, na, nb)
			}
			if s == 1 { // 30 s more for the stuck check (120 s in all)
				_, w2, _ := guardSimMore(g, 30)
				for k := range walked {
					if walked[k]+w2[k] < 150 {
						t.Errorf("%s: guard %d walked only %.0f px in 120 s", g.lvl.Def.Title, k, walked[k]+w2[k])
					}
					if w2[k] < 20 {
						gd := guardRouteGuards(g)[k]
						t.Errorf("%s: guard %d stuck in the last 30 s (%.0f px): state %d pos %v path %v route %v round %v smog %.1f timer %.1f blackout %v ice %v", g.lvl.Def.Title, k, w2[k], gd.state, gd.pos, gd.path, gd.route, gd.gr.on, gd.smogT, gd.timer, g.blk, iceLevel != nil)
					}
				}
			}
		}
		t.Logf("%-26s cobertura 90 s: antes %5.1f%%  después %5.1f%%", g.lvl.Def.Title, before*100, after*100)
		sumB += before
		sumA += after
		n++
	}
	t.Logf("MEDIA %d fiestas: antes %.1f%%  después %.1f%%  (x%.2f)", n, sumB/float64(n)*100, sumA/float64(n)*100, sumA/sumB)
	t.Logf("rondas a barra/baño/pista: %d", guardRoundsN-rounds0)
	if guardRoundsN-rounds0 < n {
		t.Errorf("only %d rounds in %d parties", guardRoundsN-rounds0, n)
	}
	if sumA <= sumB*1.1 {
		t.Errorf("the coverage did not go up: %.3f -> %.3f", sumB/float64(n), sumA/float64(n))
	}
}

// guardSimMore: keep walking the guards of the loaded party for secs more; distance walked per route guard.
func guardSimMore(g *Game, secs float64) (float64, []float64, int) {
	var rg []*Guard
	for _, gd := range g.guards {
		if gd.vip == 0 && len(gd.route) >= 2 && !g.guardAsleep(gd) {
			rg = append(rg, gd)
		}
	}
	walked := make([]float64, len(rg))
	last := make([]Vec, len(rg))
	for k, gd := range rg {
		last[k] = gd.pos
	}
	dt := 1.0 / 30
	for step := 0; float64(step)*dt < secs; step++ {
		g.time += dt
		for _, gd := range g.guards {
			g.updateGuard(gd, dt)
		}
		for k, gd := range rg {
			walked[k] += dist(last[k], gd.pos)
			last[k] = gd.pos
		}
	}
	return 0, walked, len(g.guards)
}

func guardRouteGuards(g *Game) []*Guard {
	var rg []*Guard
	for _, gd := range g.guards {
		if gd.vip == 0 && len(gd.route) >= 2 && !g.guardAsleep(gd) {
			rg = append(rg, gd)
		}
	}
	return rg
}
