package main

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

// Tests of the street scenes (streetscenes*.go) with the real Game after loadLevel.

// sscnVehSceneIDs: the scenes of streetscenes_veh.go / _cross.go (other files add scenes of their own to sscnAllIDs).
var sscnVehSceneIDs = map[string]bool{"autoescuela": true, "barrendero": true, "boda": true, "ciclistas": true, "grua": true, "helados": true,
	"limusina": true, "mudanza": true, "patos": true, "pizza": true, "radar": true}

var sscnAllIDs = []string{"autoescuela", "barrendero", "boda", "ciclistas", "grua", "helados", "limusina", "mudanza", "patos", "pizza", "radar"}

// sscnGlobals: every global of the scenes is put back after the test.
func sscnGlobals(t *testing.T) {
	t.Helper()
	pf, pi, po, pr, ps, pst := sscnForce, sscnInTests, sscnOff, sscnRng, sscnSeed, sscnSt
	t.Cleanup(func() { sscnForce, sscnInTests, sscnOff, sscnRng, sscnSeed, sscnSt = pf, pi, po, pr, ps, pst })
}

// sscnStep: one frame of the street: the scene, the guests and the traffic (no party events).
func sscnStep(g *Game, dt float64) {
	g.time += dt
	g.updateStreetScenes(dt)
	for _, gu := range g.guests {
		g.updateGuest(gu, dt)
	}
	g.updateAmbient(dt)
}

// sscnLoad: a party of level idx with the scene id forced 10 s in (no party events, players never run over).
func sscnLoad(t *testing.T, idx int, id string, seed int64) *Game {
	t.Helper()
	sscnForce, sscnSeed, sscnRng, sscnSt = id, seed, nil, nil
	peLoadSeed = seed
	g := peLoad(t, idx, false)
	peLoadSeed = 0
	prevGod := g.god
	t.Cleanup(func() { g.god = prevGod })
	g.god = true
	g.pev = pevState{ready: true}
	g.policeCalled, g.cops = false, nil
	g.rng = rand.New(rand.NewSource(seed*131 + int64(idx)))
	g.time = 0
	return g
}

// The eleven scenes are registered, with their texts in English and short enough for a bubble.
func TestStreetScenesRegistered(t *testing.T) {
	if got := strings.Join(sscnIDs(), ","); got != strings.Join(sscnAllIDs, ",") {
		t.Fatalf("scenes %s, want %s", got, strings.Join(sscnAllIDs, ","))
	}
	for _, d := range sscnRegistry {
		if d.start == nil || d.Name == "" || strings.HasPrefix(d.ID, sscnPrefix) {
			t.Errorf("%s: incomplete", d.ID)
		}
	}
	lists := [][]string{gruaShout, gruaGive, mudFall, mudLift, mudGo, barrSay, pizzaFall, pizzaTook, pizzaGrab, autoStall, autoSorry,
		bodaHonk, heladoCry, heladoBuy, heladoOut, heladoNo, patoCar, patoQuack, cicloSay, cicloUni, radarWave, radarTech, limoSay, limoFull}
	for _, l := range lists {
		for _, s := range l {
			if len(s) > 48 {
				t.Errorf("%q longer than 48 bytes", s)
			}
			if en, ok := langDataEN[s]; !ok || en == "" || len(en) > 48 {
				t.Errorf("no (short) English for %q", s)
			}
		}
	}
}

// "Sometimes": most parties get none, one in four one, a few two, never more; never the same twice; the second one
// well after the first; and the first never right at the start.
func TestStreetScenesFrequency(t *testing.T) {
	r := rand.New(rand.NewSource(77))
	const n = 20000
	sum, none, two := 0, 0, 0
	for i := 0; i < n; i++ {
		plan := sscnPlanFor(r)
		sum += len(plan)
		switch len(plan) {
		case 0:
			none++
		case 2:
			two++
			if plan[0].id == plan[1].id {
				t.Fatal("the same scene twice in a party")
			}
			if plan[1].at-plan[0].at < sscnGapMin {
				t.Fatal("the second scene too soon")
			}
		}
		if len(plan) > 2 {
			t.Fatalf("%d scenes in a party", len(plan))
		}
		if len(plan) > 0 && plan[0].at < sscnFirstMin {
			t.Fatal("a scene right at the start")
		}
	}
	mean := float64(sum) / n
	t.Logf("scenes per party %.2f, none %.1f %%, two %.1f %%", mean, float64(none)*100/n, float64(two)*100/n)
	if mean < 0.4 || mean > 0.8 || float64(none)/n < 0.5 || float64(two)/n > 0.2 {
		t.Errorf("not 'sometimes': mean %.2f none %.2f two %.2f", mean, float64(none)/n, float64(two)/n)
	}
	// every scene gets its turn
	seen := map[string]int{}
	for i := 0; i < 4000; i++ {
		for _, p := range sscnPlanFor(r) {
			seen[p.id]++
		}
	}
	for _, id := range sscnAllIDs {
		if seen[id] < 50 {
			t.Errorf("%s comes %d times in 4000 parties", id, seen[id])
		}
	}
}

// Only the parties with a street; never in stealth, the RETO DE HOY or the island; and nothing under `go test` unless
// a test asks for it (other tests of the traffic see the same street as before).
func TestStreetScenesOnlyOnStreets(t *testing.T) {
	g := partyGame(t)
	sscnGlobals(t)
	var street, other int = -1, -1
	for i := range campaignLevels {
		if i >= len(levelDefs) {
			break
		}
		if sscnFits(levelDefs[i]) && street < 0 {
			street = i
		}
		if !sscnFits(levelDefs[i]) && other < 0 {
			other = i
		}
	}
	if street < 0 || other < 0 {
		t.Fatal("no street level or every level has one")
	}
	n := 0
	for i := range campaignLevels {
		if i < len(levelDefs) && sscnFits(levelDefs[i]) {
			n++
		}
	}
	if n < 8 {
		t.Fatalf("only %d levels for the street scenes", n)
	}
	g = peLoad(t, street, false)
	sscnInTests, sscnSeed = true, 99
	got := 0
	for k := 0; k < 300; k++ {
		sscnRng = nil
		sscnSeed = int64(k + 1)
		if len(g.sscnRoll()) > 0 {
			got++
		}
	}
	if got == 0 || got > 200 {
		t.Errorf("street party: %d of 300 parties with scenes", got)
	}
	sscnInTests = false
	for k := 0; k < 50; k++ {
		if len(g.sscnRoll()) > 0 {
			t.Fatal("a scene under go test without asking")
		}
	}
	sscnInTests = true
	g.stealth = true
	for k := 0; k < 50; k++ {
		if len(g.sscnRoll()) > 0 {
			t.Fatal("a scene in stealth")
		}
	}
	g.stealth = false
	g.dc = &dailyChallenge{}
	for k := 0; k < 50; k++ {
		if len(g.sscnRoll()) > 0 {
			t.Fatal("a scene in the RETO DE HOY")
		}
	}
	g.dc = nil
	g = peLoad(t, other, false)
	for k := 0; k < 50; k++ {
		if len(g.sscnRoll()) > 0 {
			t.Fatalf("a scene in %s (no street)", g.lvl.Def.Title)
		}
	}
	sscnForce = "patos"
	if len(g.sscnRoll()) > 0 {
		t.Fatal("-scene forced a scene where there is no street")
	}
}

// Every scene starts, ends by itself well before its hard limit and leaves nothing behind: no vehicle of the scene on
// the street, no guest held. While a vehicle of a scene stands, no car of its lane drives into it.
func TestStreetScenesEachEndsAndCleans(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	venues := rwVenues()
	for _, id := range sscnAllIDs {
		ok := 0
		for k, idx := range venues {
			if k >= 8 || ok >= 2 {
				break
			}
			g := sscnLoad(t, idx, id, int64(k+3))
			nGuests := len(g.guests)
			started, endT := -1.0, -1.0
			bus := false // the school bus and the taxi of the traffic bring guests of their own
			for f := 0; f < 30*(int(sscnMaxDur)+20); f++ {
				sscnStep(g, 1.0/30)
				for _, a := range g.amb {
					bus = bus || a.name == "schoolbus" || a.name == "taxi"
				}
				g.policeCalled, g.cops = false, nil
				if g.sscnRunning() == id && started < 0 {
					started = g.time
				}
				sscnCheckQueue(t, g, id)
				if started >= 0 && g.sscnRunning() == "" {
					endT = g.time
					break
				}
			}
			if started < 0 {
				continue // it found no place in this level: another one
			}
			ok++
			if endT < 0 {
				t.Fatalf("%s in %s never ended", id, g.lvl.Def.Title)
			}
			if d := endT - started; d >= sscnMaxDur-1 {
				t.Errorf("%s in %s was cut by the hard limit (%.0f s)", id, g.lvl.Def.Title, d)
			}
			if st := sscnSt; len(st.done) != 1 || st.done[0] != id {
				t.Errorf("%s: done %v", id, st.done)
			}
			for _, a := range g.amb {
				if sscnIsVeh(a) {
					t.Errorf("%s: its vehicle %s is still on the street", id, a.name)
				}
			}
			for _, gu := range g.guests {
				if !gu.out() && (gu.state == gIdle || gu.state == gGoto) && gu.timer > 1000 && gu.dur >= 9999 {
					t.Errorf("%s: a guest is still held", id)
				}
			}
			if extra := len(g.guests) - nGuests; sscnVehSceneIDs[id] && !bus && (extra < 0 || extra > 1 || extra == 1 && id != "limusina") {
				t.Errorf("%s: guests %d -> %d", id, nGuests, len(g.guests))
			}
			t.Logf("%s in %s: %.1f s", id, g.lvl.Def.Title, endT-started)
		}
		if ok == 0 {
			t.Errorf("%s never started in %d street levels", id, len(venues))
		}
	}
}

// sscnCheckQueue: a standing vehicle of the scene is never driven into by the traffic of its lane (the tank and the
// monster truck drive through everything, as always).
func sscnCheckQueue(t *testing.T, g *Game, id string) {
	t.Helper()
	p := sscnSt
	if p == nil || p.cur == nil {
		return
	}
	var vs []*sscnVeh
	switch pl := p.cur.play.(type) {
	case *mudPlay:
		vs = append(vs, pl.v)
	case *pizzaPlay:
		vs = append(vs, pl.v)
	case *autoPlay:
		vs = append(vs, pl.v)
	case *heladoPlay:
		vs = append(vs, pl.v)
	case *limoPlay:
		vs = append(vs, pl.v)
	}
	for _, v := range vs {
		if v == nil || !v.standing {
			continue
		}
		for _, o := range g.amb {
			if o.dead || !roadKind(o.kind) || o.kind == ambTank || o.name == "monstertruck" || math.Abs(o.y-v.a.y) > 8 {
				continue
			}
			if gap := math.Abs(o.x-v.a.x) - (o.length+v.a.length)/2; gap < -2 {
				t.Fatalf("%s: a car (%s) drove into the standing vehicle (gap %.0f)", id, o.name, gap)
			}
		}
	}
}

// Never two scenes at a time; the second one waits for the first to end; none starts while a street party event
// (the car out of fuel, the taxi) runs.
func TestStreetScenesNoOverlap(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "boda", 5)
	sscnStep(g, 1.0/30)
	st := sscnSt
	st.plan = []*sscnPlanned{{id: "boda", at: 1}, {id: "ciclistas", at: 1.5}}
	sscnForce = ""
	var firstEnd, secondStart float64 = -1, -1
	for f := 0; f < 30*120 && secondStart < 0; f++ {
		sscnStep(g, 1.0/30)
		if len(st.done) == 1 && firstEnd < 0 {
			firstEnd = g.time
		}
		if g.sscnRunning() == "ciclistas" {
			secondStart = g.time
		}
		if g.sscnRunning() == "ciclistas" && len(st.done) == 0 {
			t.Fatal("the second scene started while the first one ran")
		}
	}
	if firstEnd < 0 || secondStart < firstEnd {
		t.Fatalf("first ended %.1f, second started %.1f", firstEnd, secondStart)
	}
	// with a street party event running nothing starts
	g = sscnLoad(t, idx, "", 6)
	sscnStep(g, 1.0/30)
	st = sscnSt
	st.plan = []*sscnPlanned{{id: "boda", at: 0}}
	g.pev.act = append(g.pev.act, &partyAct{ev: partyByID("averia")})
	for f := 0; f < 30*5; f++ {
		sscnStep(g, 1.0/30)
		if g.sscnRunning() != "" {
			t.Fatal("a scene started during the car out of fuel")
		}
	}
	g.pev.act = nil
	for f := 0; f < 30 && g.sscnRunning() == ""; f++ {
		sscnStep(g, 1.0/30)
	}
	if g.sscnRunning() != "boda" {
		t.Fatal("the scene did not start after the street event")
	}
}

// The ducks: while they are on the road no vehicle of the traffic is on top of them (the cars wait), nobody dies of it,
// and they leave the street.
func TestStreetScenesDucksStopTheTraffic(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	checked := 0
	for k, idx := range rwVenues() {
		if k >= 4 {
			break
		}
		g := sscnLoad(t, idx, "patos", int64(11+k))
		g.ambT = 0.5
		var crossed bool
		for f := 0; f < 30*90; f++ {
			sscnStep(g, 1.0/30)
			if g.ambT > 1.5 {
				g.ambT = 1.5 // plenty of traffic
			}
			p, _ := sscnCurPlay(g).(*patoPlay)
			if p == nil {
				if crossed {
					break
				}
				continue
			}
			if p.phase == 2 {
				crossed = true
				for i, d := range p.ducks {
					if !p.onRoad(i) || p.fled {
						continue
					}
					for _, a := range g.amb {
						if a.dead || !roadKind(a.kind) || a.kind == ambTank || a.name == "monstertruck" || math.Abs(a.y-d.Y) > 11 {
							continue
						}
						if math.Abs(a.x-d.X) < a.length/2+2 {
							t.Fatalf("%s: a vehicle (kind %d %q, x %.0f y %.0f vx %.0f wait %.2f) is on top of a duck at %.0f,%.0f (waited %.1f s)", g.lvl.Def.Title, a.kind, a.name, a.x, a.y, a.vx, a.wait, d.X, d.Y, g.time-p.t0)
						}
					}
				}
			}
		}
		if crossed {
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("the ducks never crossed")
	}
}

func sscnCurPlay(g *Game) sscnPlay {
	if sscnSt == nil || sscnSt.cur == nil {
		return nil
	}
	return sscnSt.cur.play
}
