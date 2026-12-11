package game

import (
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
	for _, key := range []string{"beach", "neon", "ranch", "alcala", "boat", "stadium", "guadalajara", "circuit"} {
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
				want := lowRect(g.lvl.Def, stadiumPitch)
				if r := g.objFloorRect("pitch", Rect{}); r != want {
					t.Errorf("ESTADIO: pitch %v, want %v", r, want)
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
	g.objDeath(Vec{30, 300}, true) // off the pitch AFTER the 5th: fine
	g.objTick()
	if g.objBroken() || g.obj.state != rsSafe {
		t.Errorf("stadium: state %d broken %v after 5 on the pitch", g.obj.state, g.objBroken())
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
		t.Error("stadium: a kill off the pitch before the 5th does not fail it")
	}

	// v1.8.0: the DJ among the last 3 is fine (2 left alive); with 3 left alive it breaks
	objArm(t, g, "guadalajara")
	var left []*Guest
	for _, gu := range g.guests {
		if gu.perf != "dj" && !gu.out() && gu.py == nil {
			left = append(left, gu)
		}
	}
	if len(left) < 4 {
		t.Fatalf("guadalajara: only %d guests besides the DJ", len(left))
	}
	for _, gu := range left[objDJLastN+1:] {
		gu.dead = true
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	g.slasher, g.slot2.s = nil, nil
	t1KillDJ(g)
	if !g.objBroken() {
		t.Errorf("guadalajara: DJ with %d left alive should break it", g.aliveCount())
	}
	left[0].dead = true
	if g.objBroken() {
		t.Errorf("guadalajara: DJ among the last 3 (%d alive) should be fine", g.aliveCount())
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

// lowRect: r as the top band lowered it (bandlower.go).
func lowRect(d *LevelDef, r Rect) Rect {
	if d.lowY == nil {
		return r
	}
	y0, y1 := d.lowY(r.Y), d.lowY(r.Y+r.H)
	return Rect{r.X, y0, r.W, y1 - y0}
}
