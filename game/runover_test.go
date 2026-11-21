package game

import (
	"testing"
)

// RUN OVER (runover.go, v1.6.1): the deadly zone is the footprint of the visible vehicle, and everybody dies in it.

// roGame: a party with the player safe from everything but what the test does; the play state put back afterwards.
func roGame(t *testing.T) *Game {
	t.Helper()
	g := peLoad(t, 0, false)
	prevGod, prevImm, prevDbg := g.god, g.powerImmune, g.dbg.immune
	prevMode, prevSl := g.mode, g.slasher
	t.Cleanup(func() {
		g.god, g.powerImmune, g.dbg.immune, g.mode, g.slasher = prevGod, prevImm, prevDbg, prevMode, prevSl
		g.p.dead, g.p.deathWhy = false, ""
	})
	g.god, g.powerImmune, g.dbg.immune = false, false, false
	g.mode = ModePlay
	g.p.dead, g.p.hidden = false, false
	return g
}

// The player 6 to 10 px below a vehicle (its feet below the wheels: he does not touch it on screen) does NOT die; at
// the height of its wheels he does. Cars, motorbikes, the monster truck, a Rocket League car, the F1 footprint and the
// NASHCAR oval cars.
func TestRunOverOnlyUnderTheVisibleCar(t *testing.T) {
	g := roGame(t)
	const x, y = 500.0, 300.0
	vehs := []*Ambient{
		{kind: ambCar, name: "car", x: x, y: y, v0: -100, vx: -100},
		{kind: ambBike, name: "motorbike", x: x, y: y, v0: 120, vx: 120},
		{kind: ambObj, name: "monstertruck", x: x, y: y, v0: 80, vx: 80},
		{kind: ambObj, name: "octane", x: x, y: y, v0: 150, vx: 150},
	}
	for _, a := range vehs {
		for _, d := range []float64{6, 7, 8, 9, 10} {
			g.p.dead, g.mode = false, ModePlay
			g.p.pos = Vec{x + 3, y + d}
			g.runOver(a)
			if g.p.dead {
				t.Errorf("%s: the player %v px below the wheels was run over", a.name, d)
			}
		}
		for _, d := range []float64{0, -4} {
			g.p.dead, g.mode = false, ModePlay
			g.p.pos = Vec{x - 5, y + d}
			g.runOver(a)
			if !g.p.dead {
				t.Errorf("%s: the player at the height of the wheels (%v) was not run over", a.name, d)
			}
		}
		// beside the car (past its bumper) nobody dies either
		g.p.dead, g.mode = false, ModePlay
		foot, _ := vehFootprint(a)
		g.p.pos = Vec{foot.X + foot.W + 8, y - 2}
		g.runOver(a)
		if g.p.dead {
			t.Errorf("%s: run over 4 px past the bumper", a.name)
		}
	}
	// the F1 (events5.go) and the oval of NASHCAR (cars from above, turned)
	f1 := vehBaseFoot(x, y+3, 40, 8)
	if runFootBox(Vec{x, y + 3 + 6}).Hits(f1) || !runFootBox(Vec{x, y + 1}).Hits(f1) {
		t.Error("F1 footprint wrong")
	}
	for _, h := range []Vec{{1, 0}, {-1, 0}} {
		c := &ovalCar{x: x, y: y, hx: h.X, hy: h.Y}
		for _, d := range []float64{10, 12} {
			if ovalCarHits(c, Vec{x, y + d}) {
				t.Errorf("oval car: run over %v px below its middle (the car is 6 px wide each side)", d)
			}
		}
		if !ovalCarHits(c, Vec{x + 4, y + 2}) {
			t.Error("oval car: not run over on the car")
		}
	}
	vert := &ovalCar{x: x, y: y, hx: 0, hy: 1} // going down: long in y
	if !ovalCarHits(vert, Vec{x, y + 10}) || ovalCarHits(vert, Vec{x + 10, y}) {
		t.Error("oval car going down: the footprint is not turned")
	}
}

// Everybody dies under a car, whoever he is: every guest of the party (famous ones, kids, the DJ...), guards, the
// police of every unit (local, FBI, army, SWAT, Pawer Rangers) and the medics, and the special killer. Never the
// player's kill: no points, no kills, no stars, no body of his.
func TestRunOverKillsEverybody(t *testing.T) {
	g := roGame(t)
	const x, y = 480.0, 300.0
	at := Vec{x, y - 2}
	g.p.pos = Vec{x + 300, y + 120}
	prevGuests, prevGuards, prevCops := g.guests, g.guards, g.cops
	t.Cleanup(func() { g.guests, g.guards, g.cops = prevGuests, prevGuards, prevCops })
	var guests []*Guest
	for _, gu := range g.guests {
		if !gu.out() {
			gu.pos, gu.state, gu.path = at, gIdle, nil
			guests = append(guests, gu)
		}
	}
	if len(guests) < 20 {
		t.Fatalf("only %d guests", len(guests))
	}
	var cs *CharSet
	for _, gu := range guests {
		if gu.cs != nil {
			cs = gu.cs
			break
		}
	}
	gd := &Guard{pos: at, cs: cs}
	g.guards = append(append([]*Guard(nil), g.guards...), gd)
	var cops []*Cop
	for _, u := range []int{unitPolice, unitFBI, unitMilitary, unitSWAT, unitRangers} {
		cops = append(cops, &Cop{pos: at, kind: u})
	}
	cops = append(cops, &Cop{pos: at, kind: unitPolice, medic: true})
	g.cops = append(append([]*Cop(nil), g.cops...), cops...)
	sl := &Slasher{pos: at, cs: cs, state: slHunt, hp: 3}
	g.slasher = sl
	kills, points, stars := g.kills, g.points, g.wanted
	nb := len(g.bodies)
	g.runOver(&Ambient{kind: ambCar, name: "car", x: x, y: y, v0: 100, vx: 100})
	for _, gu := range guests {
		if !gu.dead {
			name := ""
			if gu.cs != nil && gu.cs.Spec != nil {
				name = gu.cs.Spec.Name
			}
			t.Errorf("guest %q (perf %q) not run over", name, gu.perf)
		}
	}
	if !gd.dead {
		t.Error("the guard was not run over")
	}
	for _, c := range cops {
		for _, o := range g.cops {
			if o == c {
				t.Errorf("officer of unit %d (medic %v) not run over", c.kind, c.medic)
			}
		}
	}
	if sl.state != slGone {
		t.Error("the killer was not run over")
	}
	if g.p.dead {
		t.Error("the player, far away, died")
	}
	if g.kills != kills || g.points != points || g.wanted != stars {
		t.Errorf("a run over counted for the player: kills %d->%d points %d->%d stars %v->%v", kills, g.kills, points, g.points, stars, g.wanted)
	}
	if want := len(guests) + 1 + len(cops) + 1; len(g.bodies)-nb != want {
		t.Errorf("%d bodies, want %d", len(g.bodies)-nb, want)
	}
	for _, b := range g.bodies[nb:] {
		if b.byPlayer {
			t.Errorf("body %q marked as the player's", b.label)
		}
	}
}
