package game

import (
	"fmt"
	"math"
	"testing"
)

// wakeRex: an island party with the T-Rex out of its tunnel and quiet (no roars of its own).
func wakeRex(t *testing.T, seed int64) *Game {
	t.Helper()
	pinDice(t, seed) // every own dice of the package fixed: the run does not depend on the order of the tests
	g := islandGame(t, seed)
	r := g.rex
	r.state, r.timer, r.roarIn = jrWander, 0, 1e9
	return g
}

// rexBoxHitsSolid: does the rex's feet box at its position touch any solid of the level?
func rexBoxHitsSolid(g *Game, p Vec) bool {
	box := Rect{p.X - rexHalfW, p.Y - 4, 2 * rexHalfW, rexFootH}
	for _, r := range g.lvl.solidsP {
		if box.Hits(r) {
			return true
		}
	}
	return false
}

// damage per unit: police 1, FBI 2, SWAT 3, army 5; a lone officer would need many minutes
func TestRexDamageByUnit(t *testing.T) {
	want := map[int]float64{unitPolice: 1, unitFBI: 2, unitSWAT: 3, unitMilitary: 5}
	for u, d := range want {
		if got := rexShotDamage(u); got != d {
			t.Errorf("unit %d does %v, want %v", u, got, d)
		}
		if rexDamage(rexMaxHP, u) != rexMaxHP-d {
			t.Errorf("unit %d: one shot must take %v", u, d)
		}
	}
	if !(rexShotDamage(unitPolice) < rexShotDamage(unitFBI) && rexShotDamage(unitFBI) < rexShotDamage(unitSWAT) && rexShotDamage(unitSWAT) < rexShotDamage(unitMilitary)) {
		t.Fatal("the damage must grow with the unit")
	}
	if rexDamage(2, unitMilitary) != 0 {
		t.Fatal("life never goes below 0")
	}
	// a lone local officer: minutes (the gap has up to +40 % of random on top)
	if secs := rexMaxHP / rexShotDamage(unitPolice) * rexShotGap(unitPolice); secs < 600 {
		t.Fatalf("a lone officer takes it down in %.0f s: it must be minutes", secs)
	}
	// four police and two FBI: still minutes, not seconds
	dps := 4*rexShotDamage(unitPolice)/rexShotGap(unitPolice)*1/1.2 + 2*rexShotDamage(unitFBI)/rexShotGap(unitFBI)/1.2
	if secs := rexMaxHP / dps; secs < 90 || secs > 600 {
		t.Fatalf("a group of 4 police + 2 FBI takes %.0f s", secs)
	}
	if rexMaxHP < 300 {
		t.Fatal("it needs a lot of life")
	}
}

// each kind of unit really shoots, at its own pace: more damage in 30 s the higher the rank
func TestRexUnitsShootAtOwnPace(t *testing.T) {
	loss := map[int]float64{}
	for _, u := range []int{unitPolice, unitFBI, unitSWAT, unitMilitary} {
		g := wakeRex(t, 4)
		r := g.rex
		r.state, r.roarT = jrRoar, 1e9 // it stands roaring: it neither walks nor eats
		g.guests, g.guards = nil, nil
		at := Vec{}
		for _, off := range []Vec{{-100, 20}, {100, 20}, {-80, 60}, {80, -10}, {0, 90}, {-120, 0}} {
			p := Vec{r.pos.X + off.X, r.pos.Y + off.Y}
			if g.lvl.Free(p) && !g.lvl.SolidP(p.X, p.Y) && g.lvl.LOS(p, Vec{r.pos.X, r.pos.Y - 10}) {
				at = p
				break
			}
		}
		if at == (Vec{}) {
			t.Fatal("no spot with a line of sight to the T-Rex")
		}
		g.cops = []*Cop{{pos: at, kind: u, state: cSweep, maxSearch: 1e9, onSceneT: 1e9}}
		hp0 := r.hp
		runPlay(g, 30, func() bool { return g.rex.state == jrDown })
		loss[u] = hp0 - g.rex.hp
		if loss[u] <= 0 {
			t.Fatalf("unit %d never hurt the T-Rex", u)
		}
		if g.stars != 0 {
			t.Fatalf("shooting the T-Rex gave stars: %d", g.stars)
		}
	}
	if !(loss[unitPolice] < loss[unitFBI] && loss[unitFBI] < loss[unitSWAT] && loss[unitSWAT] < loss[unitMilitary]) {
		t.Fatalf("damage in 30 s must grow with the unit: %v", loss)
	}
	if loss[unitPolice] > 30 {
		t.Fatalf("a police officer took %.0f in 30 s: too much", loss[unitPolice])
	}
}

// 0 life: it falls for 30 s (no stepping, no eating, no killing), gets up with ALL its life, and can fall again
func TestRexFallsAndGetsUp(t *testing.T) {
	g := wakeRex(t, 3)
	r := g.rex
	g.p.pos = g.lvl.Def.Start
	kills, stars := g.kills, g.stars
	for round := 0; round < 2; round++ {
		r.state, r.hp, r.roarIn = jrWander, 1, 1e9
		cop := &Cop{pos: Vec{r.pos.X - 60, r.pos.Y + 10}, kind: unitMilitary, state: cSweep, maxSearch: 1e9}
		g.cops = []*Cop{cop}
		g.rexHit(cop)
		if r.state != jrDown || r.hp != 0 || math.Abs(r.downT-rexDownTime) > 0.01 {
			t.Fatalf("round %d: state %d hp %.0f downT %.1f: it must be down for %v s", round, r.state, r.hp, r.downT, rexDownTime)
		}
		// somebody right in front of the mouth, and the player nearby: nothing happens while it is down
		v := victimInView(g)
		pos0 := r.pos
		if v != nil {
			v.pos = Vec{r.pos.X + r.face*40, r.pos.Y + 16}
		}
		g.guests = append([]*Guest(nil), g.guests...)
		g.cops = nil
		byRex := func() int {
			n := 0
			for _, b := range g.bodies {
				if b.byRex {
					n++
				}
			}
			return n
		}
		bodies := byRex()
		runPlay(g, 29, func() bool { return false })
		if r.state != jrDown {
			t.Fatalf("round %d: it got up too early (%.1f s)", round, r.downT)
		}
		if r.pos != pos0 || r.moving {
			t.Fatal("it moved while it was down")
		}
		if byRex() != bodies || g.mode != ModePlay {
			t.Fatal("it killed somebody while it was down")
		}
		runPlay(g, 2, func() bool { return r.state != jrDown })
		if r.state == jrDown || r.hp != rexMaxHP {
			t.Fatalf("round %d: after 30 s it must be up with all its life (state %d hp %.0f)", round, r.state, r.hp)
		}
	}
	if g.kills != kills || g.stars != stars {
		t.Fatal("falling counts as a kill or gives stars")
	}
}

// the rex never has its feet inside a fence, a wall, a prop or the lake, with several seeds and prey around
func TestRexNeverInsideSolids(t *testing.T) {
	for _, seed := range []int64{1, 2, 5} {
		g := wakeRex(t, seed)
		r := g.rex
		if rexBoxHitsSolid(g, r.pos) || !g.rexClear(r.pos) {
			t.Logf("seed %d: the cave mouth %v is not clear: it is moved", seed, r.pos)
			cx, cy, ok := g.rexNearCell(r, r.pos)
			if !ok {
				t.Fatal("nowhere to stand")
			}
			r.pos = cellCenter(cx, cy)
		}
		bad, tick := 0, 0
		var first string
		// only the STATIC solids count (walls, fences, rocks, props): a car or an item that arrives later may
		// be put over a standing T-Rex by the party, and that is not the T-Rex walking into something
		static := append([]Rect(nil), g.lvl.solidsP...)
		runPlay(g, 150, func() bool {
			tick++
			p := g.rex.pos
			box := Rect{p.X - rexHalfW, p.Y - 4, 2 * rexHalfW, rexFootH}
			hit := ""
			for i, r := range static {
				if box.Hits(r) {
					hit = fmt.Sprintf("static solid #%d %v", i, r)
					break
				}
			}
			if hit == "" && g.lvl.InPool(p) {
				hit = "the lake"
			}
			if hit != "" {
				if bad == 0 {
					first = fmt.Sprintf("tick %d pos %v state %d moving %v path %d: %s", tick, p, g.rex.state, g.rex.moving, len(g.rex.path), hit)
				}
				bad++
			}
			return false
		})
		if bad > 0 {
			t.Fatalf("seed %d: the T-Rex was inside a solid or the lake in %d ticks (first: %s)", seed, bad, first)
		}
	}
}

// it chases across the island too, never through the fences of the pens
func TestRexChaseKeepsOutOfFences(t *testing.T) {
	g := wakeRex(t, 2)
	r := g.rex
	// somebody inside the closed pen: the fence is between them
	in := Vec{jpPenR.X + jpPenR.W/2, jpPenR.Y + jpPenR.H/2}
	if len(g.guests) == 0 {
		t.Fatal("no guests")
	}
	g.guests[0].pos, g.guests[0].state, g.guests[0].path = in, gGoto, nil
	r.pos = Vec{jpPenR.X - 40, jpPenR.Y + jpPenR.H/2}
	if cx, cy, ok := g.rexNearCell(r, r.pos); ok {
		r.pos = cellCenter(cx, cy)
	}
	bad := 0
	runPlay(g, 60, func() bool {
		if rexBoxHitsSolid(g, g.rex.pos) {
			bad++
		}
		return false
	})
	if bad > 0 {
		t.Fatalf("inside a solid in %d ticks", bad)
	}
	mouth := Vec{jpPenR.X - 6, jpPenR.Y + 30}
	inside := Vec{jpPenR.X + 14, jpPenR.Y + 30}
	if !g.rexWallBetween(mouth, inside) {
		t.Fatal("it must not bite through a fence")
	}
}

// it walks over the whole island, not only the right side
func TestRexRoamsWholeIsland(t *testing.T) {
	for _, seed := range []int64{1, 3, 7} {
		g := wakeRex(t, seed)
		r := g.rex
		r.skip[g.p] = 1e12 // nobody to chase (the player is the only one around): pure wandering
		g.guests, g.guards, g.cops = nil, nil, nil
		reach := g.rexReach(r.pos)
		l := g.lvl
		reachZones := map[int]bool{}
		for i, ok := range reach {
			if ok {
				reachZones[g.rexZoneOf(cellCenter(i%l.cw, i/l.cw))] = true
			}
		}
		seen := map[int]bool{}
		minX, maxX := math.MaxFloat64, 0.0
		runPlay(g, 120, func() bool {
			p := g.rex.pos
			seen[g.rexZoneOf(p)] = true
			minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
			return false
		})
		// the width of the walkable island
		lo, hi := math.MaxFloat64, 0.0
		for i, ok := range reach {
			if ok {
				x := cellCenter(i%l.cw, 0).X
				lo, hi = math.Min(lo, x), math.Max(hi, x)
			}
		}
		span := (maxX - minX) / (hi - lo)
		t.Logf("seed %d: zones %d/%d, x %.0f..%.0f of %.0f..%.0f (%.0f%%)", seed, len(seen), len(reachZones), minX, maxX, lo, hi, span*100)
		if span < 0.6 {
			t.Errorf("seed %d: in 120 s it covered only %.0f%% of the width of the island", seed, span*100)
		}
		if float64(len(seen)) < 0.5*float64(len(reachZones)) {
			t.Errorf("seed %d: it visited %d of %d zones", seed, len(seen), len(reachZones))
		}
		if minX > l.W*0.5 {
			t.Errorf("seed %d: it stays on the right (min x %.0f)", seed, minX)
		}
	}
}

// the tail: somebody right behind it is warned and then killed, without stars and without counting as the player's kill
func TestRexTailKills(t *testing.T) {
	g := wakeRex(t, 3)
	r := g.rex
	g.p.pos = g.lvl.Def.Start
	g.cops, g.guards = nil, nil
	// a spot with room behind it
	var spot Vec
	for _, c := range []Vec{{480, 440}, {330, 420}, {600, 430}, {300, 330}} {
		if g.rexClear(c) && g.rexClear(Vec{c.X + rexTailBack, c.Y}) {
			spot = c
			break
		}
	}
	if spot == (Vec{}) {
		t.Fatal("no spot for the test")
	}
	r.pos, r.face = spot, -1 // looks left: the tail is on the right
	var victim *Guest
	for _, o := range g.guests {
		if victim == nil && !o.out() && o.perf == "" && o.state != gSwim {
			victim = o
		} else {
			o.pos = Vec{20, 20} // everybody else far away
		}
	}
	if victim == nil {
		t.Fatal("no guest for the test")
	}
	behind := Vec{spot.X + rexTailBack, spot.Y}
	if !r.inTail(behind) || r.inTail(Vec{spot.X - rexTailBack, spot.Y}) {
		t.Fatal("the swipe zone must be behind it, not in front")
	}
	kills, stars := g.kills, g.stars
	warned := false
	r.restT, r.pickT = 1e9, 1e9 // it stands still and picks nobody: only the tail acts
	for i := 0; i < 90 && !victim.out(); i++ {
		victim.pos, victim.state, victim.path = behind, gIdle, nil
		r.state, r.roarIn, r.pickT = jrWander, 1e9, 1e9
		g.updatePlay(1.0 / 60)
		if r.tailT > 0 && !victim.out() {
			warned = true
		}
	}
	if !warned {
		t.Logf("victim out %v state %d dead %v pos %v rex %v face %v st %d cd %.2f scan %.2f", victim.out(), victim.state, victim.dead, victim.pos, r.pos, r.face, r.state, r.tailCD, r.tailScan)
		t.Error("no warning before the swipe")
	}
	if !victim.out() {
		t.Fatal("the tail did not kill the guest behind the T-Rex")
	}
	if g.kills != kills || g.stars != stars {
		t.Fatalf("the tail counted as the player's kill: kills %d->%d stars %d->%d", kills, g.kills, stars, g.stars)
	}
}

// only the police hurt it: no line of the player's code touches its life
func TestRexLifeOnlyFromPolice(t *testing.T) {
	files, _ := globSrc("*.go")
	for _, f := range files {
		if f == "rexfight.go" || f == "rex.go" || f == "rexlife_test.go" || f == "rexfight_test.go" {
			continue
		}
		b, _ := readSrcOrDie(f)
		for _, bad := range []string{"rex.hp =", "rex.hp -=", "r.hp -="} {
			if containsStr(string(b), bad) {
				t.Errorf("%s changes the T-Rex's life (%q)", f, bad)
			}
		}
	}
	g := wakeRex(t, 3)
	g.rex.state, g.rex.roarT = jrRoar, 1e9
	g.cops = nil
	g.p.pos = Vec{g.rex.pos.X - 40, g.rex.pos.Y + 12}
	runPlay(g, 20, func() bool { return false })
	if g.rex.hp != rexMaxHP {
		t.Fatal("the player hurt the T-Rex")
	}
}
