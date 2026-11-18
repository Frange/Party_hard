package main

import (
	"math/rand"
	"testing"
)

// v1.5.0 (owner's bug): once the police reached the FBI (or 3 stars), every later call of the same party brought the
// FBI straight away. v1.8.0 REVERSES it (owner, 4th report): an escape does not close the case; the tier reached is kept (floorUnit) until a capture.

// policeEscape: the case is over and every unit is gone (what endPoliceCall sees when the last car leaves).
func policeEscape(g *Game) {
	g.cops, g.veh = nil, nil
	g.endPoliceCall()
	g.pendingCar = -1
}

func copsOnScene(g *Game) (kinds map[int]int) {
	kinds = map[int]int{}
	for _, c := range g.cops {
		if !c.medic && c.state != cLeave && c.state != cCordon {
			kinds[c.kind]++
		}
	}
	return kinds
}

// The whole flow in one party (1 player): case 1 escalates to the FBI, the police leave, case 2 starts with the
// local police (no FBI for the same few deaths) and only climbs to the FBI with the deaths of case 2.
func TestPoliceNewCaseStartsWithPolice(t *testing.T) {
	withGroups(t, 2)
	// the same party whatever ran before (it failed only in the full run): the own dice and the session state
	pg := layerGame(t, false)
	pinSession(t, pg, 3)
	pinDice(t, 3)
	g := playGame(t, 0, 3)
	// no street traffic: since v1.6.1 a car runs over police officers too (runover.go), and an officer of case 2 run
	// over on the road closed the case before the escalation could be checked (1 run in ~8)
	g.amb, g.ambT = nil, 1e9
	v := victimInView(g)
	if v == nil {
		t.Fatal("no victim")
	}
	g.killGuest(v, true)
	g.p.pos = g.lvl.Def.Start
	g.kills, g.total = 40, 60
	g.raisePolice(v.pos, false)
	if !runPlay(g, 60, func() bool { return g.respKind == unitFBI && copsOnScene(g)[unitFBI] > 0 }) {
		t.Fatalf("case 1: the FBI never took over (resp %d pending %d)", g.respKind, g.pendingUnit)
	}
	if g.stars > g.starCap() {
		t.Fatalf("case 1: %d stars over the cap %d", g.stars, g.starCap())
	}
	peak := g.stars
	policeEscape(g)
	// v1.8.0 (owner, 4th report): escaping does not close the case: the tier reached is the floor of the next call
	if g.stars != 0 || g.starFloor < peak || g.respKind != unitFBI || g.policeCalled {
		t.Fatalf("after the escape: stars %d floor %d resp %d called %v (peak %d)", g.stars, g.starFloor, g.respKind, g.policeCalled, peak)
	}
	base := g.caseKillBase
	if base < 40 {
		t.Fatalf("the case closed with base %d, want at least the 40 kills", base)
	}
	// case 2: two more deaths and a new call -> the FBI comes at once and the HUD shows its 2 stars, never 1 first
	g.kills = base + 2
	g.raisePolice(g.p.pos, true)
	for i := 0; i < 600; i++ {
		g.updatePlay(1.0 / 60)
		if g.policeCalled && g.stars != 0 && g.stars < peak {
			t.Fatalf("the stars fell to %d (floor %d)", g.stars, peak)
		}
		if g.policeCalled && g.pendingUnit == unitPolice {
			t.Fatal("a plain police unit was sent in the case of the FBI")
		}
	}
	if g.stars < peak {
		t.Errorf("case 2 starts at %d stars, want %d (case 1 reached it)", g.stars, peak)
	}
	for k := range copsOnScene(g) {
		if k < unitFBI {
			t.Fatalf("case 2: unit %d on the scene, never below the FBI", k)
		}
	}
	// a capture closes the case for real: the next call starts again with the local police
	g.closeCase()
	if g.starFloor != 0 || g.respKind != unitPolice || g.floorUnit() != unitPolice {
		t.Fatalf("closeCase must forget the floor: floor %d resp %d", g.starFloor, g.respKind)
	}
	if g.starPeak < peak {
		t.Errorf("the party peak forgot case 1: %d < %d", g.starPeak, peak)
	}
}

// Property (v1.8.0): over many random sequences of kills, calls, escapes and time, no unit that arrives is below the
// tier committed in the case and the rating never drops, until a capture closes the case.
func TestPoliceTierNeverFallsInsideACase(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	snapshotGlobals(t)
	withGroups(t, 3)
	for seed := int64(1); seed <= 8; seed++ {
		pg := layerGame(t, false)
		pinSession(t, pg, seed)
		pinDice(t, seed)
		g := playGame(t, 0, seed)
		g.amb, g.ambT = nil, 1e9
		g.p.pos = g.lvl.Def.Start
		rnd := rand.New(rand.NewSource(seed))
		floorU, floorS := unitPolice, 0
		for i := 0; i < 60*240; i++ {
			switch {
			case i%(60*9) == 0:
				if v := victimInView(g); v != nil {
					g.killGuest(v, true)
					g.raisePolice(v.pos, rnd.Intn(2) == 0)
				}
			case i%(60*47) == 60*46 && g.policeCalled: // the player shakes them all off
				policeEscape(g)
			case i%(60*101) == 60*100: // a capture
				g.closeCase()
				floorU, floorS = unitPolice, 0
			}
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				break
			}
			floorU = maxI(floorU, g.respKind) // the tier that is ON SCENE (a unit still driving in takes over when it arrives)
			floorS = maxI(floorS, g.stars)
			if g.policeCalled && g.stars != 0 && g.stars < floorS {
				t.Fatalf("seed %d frame %d: stars fell %d -> %d", seed, i, floorS, g.stars)
			}
			for _, c := range g.cops {
				if !c.medic && c.state != cLeave && c.kind < floorU {
					t.Fatalf("seed %d frame %d: unit %d arrived below the committed %d (state %d resp %d pending %d stars %d floor %d called %v veh %d alt %d)", seed, i, c.kind, floorU, c.state, g.respKind, g.pendingUnit, g.stars, g.starFloor, g.policeCalled, len(g.veh), c.alt)
				}
			}
			if !g.policeCalled && g.respKind < floorU {
				t.Fatalf("seed %d frame %d: after the escape the next unit would be %d, committed %d", seed, i, g.respKind, floorU)
			}
		}
	}
}

// The group of each case, by the numbers (1 and 2 players): the first case as always (share of the whole party);
// after an escape, the deaths before it no longer count and the rest of the party is split again. The cap of the
// unlocked groups stays.
func TestPoliceCaseGroupsByNumbers(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		withGroups(t, 5)
		g.loadLevel(0)
		g.total = 60
		g.kills = 40 // 5 groups: (40-1)*5/60 = 3 -> SWAT
		if u := g.groupUnitNow(); u != unitSWAT {
			t.Fatalf("2P=%v first case at 40/60: unit %d, want SWAT", two, u)
		}
		g.policeCalled = true
		policeEscape(g)
		for _, c := range []struct{ k, want int }{{40, unitPolice}, {41, unitPolice}, {44, unitPolice}, {45, unitFBI}, {60, unitRangers}} {
			g.kills = c.k
			if u := g.groupUnitNow(); u != c.want {
				t.Errorf("2P=%v case 2 at %d deaths: unit %d, want %d", two, c.k, u, c.want)
			}
		}
		withGroups(t, 2) // the cap of the unlocked groups: never past the FBI
		g.kills = 60
		if u := g.groupUnitNow(); u != unitFBI {
			t.Errorf("2P=%v with 2 groups: unit %d", two, u)
		}
		// the stars of the new case count its own located kills only
		g.locatedN, g.caseLocBase = 30, 30
		g.policeCalled = true
		if s := g.starsTarget(); s != 1 {
			t.Errorf("2P=%v a new case with no new located kills: %d stars, want 1", two, s)
		}
		g.policeCalled = false
		g.loadLevel(0) // a new party forgets everything
		if g.caseKillBase != 0 || g.caseLocBase != 0 || g.starPeak != 0 {
			t.Errorf("2P=%v a new party kept the case bases %d %d %d", two, g.caseKillBase, g.caseLocBase, g.starPeak)
		}
	}
}
