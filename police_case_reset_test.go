package main

import "testing"

// v1.5.0 (owner's bug): once the police reached the FBI (or 3 stars), every later call of the same party brought the
// FBI straight away. Now, when the police leave (endPoliceCall), the next call is a new case: it starts with the
// local police and escalates again by the deaths and located kills of that new case.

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
	if g.stars != 0 || g.starFloor != 0 || g.respKind != unitPolice || g.policeCalled {
		t.Fatalf("after the escape: stars %d floor %d resp %d called %v", g.stars, g.starFloor, g.respKind, g.policeCalled)
	}
	if g.groupUnitNow() != unitPolice {
		t.Fatalf("after the escape the next case would start with unit %d", g.groupUnitNow())
	}
	// case 2: two more deaths and a new call -> only the local police, 1 star (a witness told them). The base is
	// every death of the party when the case closed (the events of the level may have killed some too)
	base := g.caseKillBase
	if base < 40 {
		t.Fatalf("the case closed with base %d, want at least the 40 kills", base)
	}
	g.kills = base + 2
	g.raisePolice(g.p.pos, true)
	if g.stars != 1 {
		t.Errorf("case 2 starts at %d stars, want 1 (case 1 reached %d)", g.stars, peak)
	}
	g.wanted = 0 // nobody is after the player himself: the test is about who comes
	if !runPlay(g, 40, func() bool { return copsOnScene(g)[unitPolice] > 0 }) {
		t.Fatal("case 2: the police never came")
	}
	runPlay(g, 4, func() bool { return false })
	for k := range copsOnScene(g) {
		if k != unitPolice {
			t.Fatalf("case 2 with two deaths: unit %d on the scene, want only the local police", k)
		}
	}
	if g.pendingUnit > unitPolice || g.respKind != unitPolice {
		t.Fatalf("case 2: pending %d resp %d", g.pendingUnit, g.respKind)
	}
	// the escalation still works inside the new case: half of what is left of the party -> the FBI again
	if !g.policeCalled {
		t.Fatal("case 2 closed before the escalation could be checked")
	}
	// (the deaths of the level's own events may have closed case 1 with a base near the total: keep 20 people for
	// case 2, and go three quarters into them, well past the FBI's half)
	if g.total < base+20 {
		g.total = base + 20
	}
	g.kills = base + (g.total-base)*3/4
	g.updatePoliceGroup()
	if g.pendingUnit != unitFBI {
		t.Fatalf("case 2: the deaths of the case did not send the FBI (deaths %d/%d base %d -> unit %d; resp %d pending %d swat %d, on scene %v)",
			maxI(g.kills, g.partyDeaths()), g.total, base, g.groupUnitNow(), g.respKind, g.pendingUnit, g.swatKills, copsOnScene(g))
	}
	if !runPlay(g, 60, func() bool { return copsOnScene(g)[unitFBI] > 0 }) {
		t.Fatalf("case 2: the FBI never came with the deaths of the case (resp %d pending %d)", g.respKind, g.pendingUnit)
	}
	if g.starPeak < peak {
		t.Errorf("the party peak forgot case 1: %d < %d", g.starPeak, peak)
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
