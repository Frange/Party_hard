package game

import "testing"

// v1.7.1 (owner's bug): the HUD showed 1 star while the army arrived, and a later case brought plain police with
// the same apparent level. Rule: the stars ARE the tier of the unit that handles the case (on scene or already
// sent): police 1, FBI 2, army 3, SWAT 4, rangers 5 (unitForStars is the inverse). No heat and plain police = 0.

// starUnitMismatch: "" when the HUD and the real response agree, else what differs.
func starUnitMismatch(g *Game) string {
	if !g.policeCalled || g.comisariaNow() {
		return ""
	}
	committed := maxI(g.respKind, g.pendingUnit)
	if committed == unitPolice && g.stars == 0 {
		return "" // nobody is after the player and only the local police: no star shown
	}
	switch {
	case g.stars == 0:
		return "hidden stars, unit above the police"
	case g.stars < committed+1:
		return "fewer stars than the unit"
	case g.stars > committed+1:
		return "more stars than the unit"
	}
	return ""
}

// The reported case: 3 groups, half of the party dead, one located kill -> 1 star while the army is on the way.
func TestPoliceStarsMatchUnit(t *testing.T) {
	snapshotGlobals(t)
	withGroups(t, 3)
	pg := layerGame(t, false)
	pinSession(t, pg, 5)
	pinDice(t, 5)
	g := playGame(t, 0, 5)
	g.amb, g.ambT = nil, 1e9
	v := victimInView(g)
	if v == nil {
		t.Fatal("no victim")
	}
	g.killGuest(v, true)
	g.p.pos = g.lvl.Def.Start
	g.kills, g.total = 50, 60 // 3 groups: (50-1)*3/60 = 2 -> army
	g.raisePolice(v.pos, false)
	bad, sawArmy := 0, false
	first := ""
	runPlay(g, 90, func() bool {
		if g.respKind == unitMilitary || g.pendingUnit == unitMilitary {
			sawArmy = true
		}
		if m := starUnitMismatch(g); m != "" {
			if bad == 0 {
				first = m
			}
			bad++
		}
		return false
	})
	if !sawArmy {
		t.Fatal("the army never came: the test does not exercise the bug")
	}
	if bad > 0 {
		t.Fatalf("%d frames with the HUD out of step (%s); last stars %d resp %d pending %d", bad, first, g.stars, g.respKind, g.pendingUnit)
	}
}

// A closed case forgets everything: no pending unit, no stars, no floor, the response goes back to the local police
// and nothing escalates again by itself.
func TestPoliceCloseCaseResetsAll(t *testing.T) {
	snapshotGlobals(t)
	withGroups(t, 3)
	pg := layerGame(t, false)
	pinSession(t, pg, 6)
	pinDice(t, 6)
	g := playGame(t, 0, 6)
	g.amb, g.ambT = nil, 1e9
	v := victimInView(g)
	if v == nil {
		t.Fatal("no victim")
	}
	g.killGuest(v, true)
	g.p.pos = g.lvl.Def.Start
	g.kills, g.total = 50, 60
	g.raisePolice(v.pos, false)
	if !runPlay(g, 60, func() bool { return g.pendingUnit == unitMilitary || g.respKind == unitMilitary }) {
		t.Fatal("the army never got sent")
	}
	g.pendingUnit, g.respKind, g.stars, g.starFloor = unitMilitary, unitMilitary, 3, 3
	g.closeCase()
	if g.pendingUnit != -1 || g.stars != 0 || g.starFloor != 3 || g.respKind != unitMilitary || g.starsShown() != 3 { // v1.8.1: the floor of the party stays
		t.Fatalf("after closeCase: pending %d stars %d floor %d resp %d", g.pendingUnit, g.stars, g.starFloor, g.respKind)
	}
	runPlay(g, 20, func() bool { return false })
	if g.starsShown() != 3 || g.stars != 0 && g.stars != 3 || g.pendingUnit != -1 && g.pendingUnit < unitMilitary || g.respKind < unitMilitary { // v1.8.1: the floor of the party stays
		t.Fatalf("20 s after closing: stars %d pending %d resp %d", g.stars, g.pendingUnit, g.respKind)
	}
}

// Long simulations: kills, calls and closed cases for several parties; counts the frames where the HUD and the
// response disagree. Must be 0.
func TestPoliceStarsLongSim(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	snapshotGlobals(t)
	withGroups(t, 4)
	frames, bad := 0, 0
	kinds := map[string]int{}
	for seed := int64(1); seed <= 4; seed++ {
		pg := layerGame(t, false)
		pinSession(t, pg, seed)
		pinDice(t, seed)
		g := playGame(t, 0, seed)
		g.amb, g.ambT = nil, 1e9
		g.p.pos = g.lvl.Def.Start
		for i := 0; i < 60*400; i++ {
			if i%(60*12) == 0 {
				if v := victimInView(g); v != nil {
					g.killGuest(v, true)
					if !g.policeCalled {
						g.raisePolice(v.pos, i%(60*24) == 0)
					}
				}
			}
			if i%(60*130) == 60*129 && g.policeCalled {
				g.closeCase()
			}
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				break
			}
			frames++
			if m := starUnitMismatch(g); m != "" {
				bad++
				kinds[m]++
			}
		}
	}
	t.Logf("STARSIM frames=%d mismatches=%d %v", frames, bad, kinds)
	if bad > 0 {
		t.Fatalf("%d of %d frames with stars and unit out of step", bad, frames)
	}
}
