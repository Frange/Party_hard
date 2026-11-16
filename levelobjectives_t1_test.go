package main

import (
	"math"
	"testing"
)

// helpers of the TANDA 1 rows of objCases (levelobjectives_test.go)
func t1KillLifeguards(g *Game, n int) {
	for _, gu := range g.guests {
		if n > 0 && !gu.dead && gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Name == "lifeguard" {
			gu.dead = true
			n--
		}
	}
}

func t1KillFarm(g *Game, n int) {
	for _, a := range g.animals {
		if n > 0 && !a.dead && a.home && a.area == funFarmPen {
			a.dead = true
			n--
		}
	}
}

func t1KillDJ(g *Game) {
	for _, gu := range g.guests {
		if gu.perf == "dj" {
			gu.dead = true
		}
	}
}

func t1Reachable(g *Game, p Vec) bool {
	l := g.lvl
	seen := l.reachFrom(l.NearestFree(g.p.pos))
	q := l.NearestFree(p)
	cx, cy := l.cellOf(q)
	return dist(p, q) < 24 && seen[cy*l.cw+cx]
}

// Every TANDA 1 objective can be done in its campaign level: the actors it needs are there (and reachable), the
// zones it reads are where the level paints them, and the head count stays under the cap (70).
func TestObjT1LevelsHaveWhatTheyNeed(t *testing.T) {
	g := medalGame(t)
	for _, key := range []string{"beach", "neon", "ranch", "alcala", "boat", "funfair", "stadium", "guadalajara", "circuit"} {
		for try := 0; try < 3; try++ { // the parties are random: three loads each
			objArm(t, g, key)
			if g.total > totalCapOne || len(g.guests)+len(g.guards) > totalCapOne+8 {
				t.Errorf("%s: total %d guests %d guards %d", key, g.total, len(g.guests), len(g.guards))
			}
			switch key {
			case "beach":
				n, d := g.objLifeguards()
				if n != objLifeNeed || d != 0 {
					t.Errorf("beach: %d lifeguards (%d dead), want exactly %d", n, d, objLifeNeed)
				}
				for _, gu := range g.guests {
					if gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Name == "lifeguard" && !t1Reachable(g, gu.pos) {
						t.Errorf("beach: lifeguard at %v cannot be reached", gu.pos)
					}
				}
			case "funfair":
				n, d := g.objFarm()
				if n != 6 || d != 0 {
					t.Errorf("funfair: %d petting zoo animals (%d dead), want 6", n, d)
				}
				for _, a := range g.animals {
					if a.area == funFarmPen && (!killableAnimal(a.kind) || !t1Reachable(g, a.pos)) {
						t.Errorf("funfair: farm animal %s at %v not killable or not reachable", animalKinds[a.kind], a.pos)
					}
				}
			case "ranch":
				bottles := 0
				for _, p := range g.lvl.Props {
					if p.K != nil && p.K.Item == "poison" {
						bottles++
					}
				}
				if bottles*poisonDoses < 4 {
					t.Errorf("BARCELONA: %d poison bottles (%d doses), 4 poisonings need more", bottles, bottles*poisonDoses)
				}
			case "alcala":
				r := g.objFloorRect("cobble", Rect{})
				if r != alcTerraceRect {
					t.Errorf("ALCALÁ: terraces %v, want %v", r, alcTerraceRect)
				}
				roam := false
				for _, rr := range g.lvl.Def.Roam {
					roam = roam || rr.Hits(r)
				}
				if !roam || !t1Reachable(g, r.Center()) {
					t.Error("ALCALÁ: the guests never walk on the terraces or they cannot be reached")
				}
			case "stadium":
				if r := g.objFloorRect("pitch", Rect{}); r != stadiumPitch {
					t.Errorf("ESTADIO: pitch %v, want %v", r, stadiumPitch)
				}
			case "guadalajara":
				djs := 0
				for _, gu := range g.guests {
					if gu.perf == "dj" && !gu.out() {
						djs++
					}
				}
				if djs != 1 {
					t.Errorf("GUADALAJARA: %d DJs, want 1", djs)
				}
			}
		}
	}
}

// objDeath: only the players' kills count, and only where / when the objective says.
func TestObjT1DeathHook(t *testing.T) {
	g := medalGame(t)
	objArm(t, g, "neon")
	g.objDeath(Vec{100, 100}, true) // light on
	g.blk.t = 5
	g.objDeath(Vec{100, 100}, false) // not the player's
	g.objDeath(Vec{100, 100}, true)
	if n := g.objCount(objBlackK); n != 1 {
		t.Errorf("neon: %d kills during the blackout, want 1", n)
	}
	g.blk.t = 0

	objArm(t, g, "alcala")
	in := alcTerraceRect.Center()
	g.objDeath(in, true)
	g.objDeath(Vec{700, 400}, true)
	g.objDeath(in, false)
	if n := g.objCount(objTerraceK); n != 1 {
		t.Errorf("alcala: %d terrace kills, want 1", n)
	}
	// through the real killGuest: a guest of the party stabbed on the terraces
	var vic *Guest
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" {
			vic = gu
			break
		}
	}
	vic.pos = in
	g.killGuest(vic, true)
	if n := g.objCount(objTerraceK); n != 2 {
		t.Errorf("alcala: killGuest on the terraces gave %d, want 2", n)
	}

	objArm(t, g, "stadium")
	for i := 0; i < objPitchN; i++ {
		g.objDeath(stadiumPitch.Center(), true)
	}
	g.objDeath(Vec{30, 300}, true) // off the pitch AFTER the 8th: fine
	g.objTick()
	if g.objBroken() || g.obj.state != rsSafe {
		t.Errorf("stadium: state %d broken %v after 8 on the pitch", g.obj.state, g.objBroken())
	}
	objArm(t, g, "stadium")
	g.objDeath(stadiumPitch.Center(), true)
	g.objDeath(Vec{30, 300}, false) // somebody else's kill off the pitch: fine
	if g.objBroken() {
		t.Error("stadium: broken by a kill that was not the player's")
	}
	g.objDeath(Vec{30, 300}, true)
	g.objTick()
	if g.obj.state != rsFailed {
		t.Error("stadium: a kill off the pitch before the 8th does not fail it")
	}

	// GUADALAJARA: the DJ falling last is fine, before anybody else is not
	objArm(t, g, "guadalajara")
	for _, gu := range g.guests {
		if gu.perf != "dj" {
			gu.dead = true
		}
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	g.slasher, g.slot2.s = nil, nil
	t1KillDJ(g)
	if g.aliveCount() != 0 || g.objBroken() || !g.objMet() {
		t.Errorf("guadalajara: DJ last -> alive %d broken %v met %v", g.aliveCount(), g.objBroken(), g.objMet())
	}
}

// GLOW NEON: in its campaign medal party the blackout ALWAYS comes, objBlackN times, without touching g.rng's place
// in the party plan or g.total; with no objective armed (random mode, RETO DE HOY...) nothing is forced.
func TestObjT1NeonBlackoutsAlways(t *testing.T) {
	g := medalGame(t)
	objArm(t, g, "neon")
	total := g.total
	starts, dark := 0, 0.0
	was := false
	for g.time = 0; g.time < 600; g.time += 0.1 {
		g.updateBlackout(0.1)
		if g.blackoutOn() {
			dark += 0.1
			if !was {
				starts++
			}
		}
		was = g.blackoutOn()
	}
	if starts != objBlackN || math.Abs(dark-objBlackN*objBlackDur) > 1 {
		t.Errorf("neon: %d blackouts, %.1f s of darkness; want %d and %.0f s", starts, dark, objBlackN, objBlackN*objBlackDur)
	}
	if g.total != total {
		t.Errorf("g.total moved %d -> %d", total, g.total)
	}
	// the same level with no objective: only the usual dice (1 in 16), never the forced series
	g.obj = nil
	g.loadLevel(campaignIdx("neon"))
	g.mode = ModePlay
	g.blk = blackoutState{}
	for g.time = 0; g.time < 600; g.time += 0.5 {
		g.updateBlackout(0.5)
	}
	if g.blk.obj || g.blk.planned {
		t.Error("blackouts forced without the objective")
	}
}
