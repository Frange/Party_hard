package game

import (
	"flag"
	"math/rand"
	"testing"
)

func withGroups(t *testing.T, n int) {
	t.Helper()
	old := dbgPoliceGroups
	dbgPoliceGroups = n
	t.Cleanup(func() { dbgPoliceGroups = old })
}

// a fresh save: only the local police, whatever the kills
func TestPoliceGroupsOnlyPolice(t *testing.T) {
	g := freshShopGame()
	withGroups(t, 0)
	if gs := policeGroups(); len(gs) != 1 || gs[0] != unitPolice {
		t.Fatalf("a fresh save has only the police, got %v", gs)
	}
	g.total = 60
	g.policeCalled = true
	g.pendingUnit, g.pendingCar = -1, -1
	g.cops = []*Cop{{kind: unitPolice, state: cSweep}}
	for k := 0; k <= 70; k++ {
		g.kills = k
		if u := g.groupUnitNow(); u != unitPolice {
			t.Fatalf("kill %d: unit %d with only the police unlocked", k, u)
		}
		g.updatePoliceGroup()
		if g.pendingUnit >= 0 || g.respKind != unitPolice {
			t.Fatalf("kill %d: something above the police was sent (pending %d)", k, g.pendingUnit)
		}
	}
}

// the groups come from the kills milestones in the saved progress: 500 FBI, 1000 military, 1500 SWAT, 2000 rangers
func TestPoliceGroupUnlockThresholds(t *testing.T) {
	withGroups(t, 0)
	steps := []struct{ kills, groups int }{{0, 1}, {499, 1}, {500, 2}, {999, 2}, {1000, 3}, {1499, 3}, {1500, 4}, {1999, 4}, {2000, 5}, {5000, 5}}
	for _, s := range steps {
		g := freshShopGame()
		g.progress.Stats["kills"] = s.kills
		g.trophyDirty = true
		g.checkTrophies()
		g.syncShop()
		if got := len(policeGroups()); got != s.groups {
			t.Fatalf("%d kills: %d groups, want %d (%v)", s.kills, got, s.groups, policeGroups())
		}
	}
}

// -unlocked N simulates the groups without touching the progress, and freezes it like any debug flag
func TestPoliceGroupsDebugFlag(t *testing.T) {
	g := freshShopGame()
	withGroups(t, 3)
	if gs := policeGroups(); len(gs) != 3 || gs[1] != unitFBI || gs[2] != unitMilitary {
		t.Fatalf("-unlocked 3: %v", gs)
	}
	if g.hasOwned("police:1") || len(g.progress.Owned) != 0 {
		t.Fatal("the debug flag must not write anything to the progress")
	}
	dbgPoliceGroups = 9
	if len(policeGroups()) != len(groupStat) {
		t.Fatal("more groups than exist are capped")
	}
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	fs.Int("unlocked", 0, "")
	if err := fs.Parse([]string{"-unlocked", "2"}); err != nil {
		t.Fatal(err)
	}
	if !debugFlagsActive(fs) {
		t.Fatal("-unlocked is a debug flag: the progress must be frozen")
	}
}

// every higher group searches a bit harder than the one before
func TestPoliceGroupsSearchHarder(t *testing.T) {
	for u := unitFBI; u < len(groupStat); u++ {
		a, b := groupStat[u-1], groupStat[u]
		if b.crew < a.crew || b.sight <= a.sight || b.pace <= a.pace {
			t.Fatalf("group %d does not search harder than %d: %+v vs %+v", u, u-1, b, a)
		}
		if b.sight > 1.3 || b.pace > 1.3 {
			t.Fatalf("group %d: the boost must stay small: %+v", u, b)
		}
	}
}

// playGame: a real party loaded headless, in play, the player untouchable.
func playGame(t *testing.T, level int, seed int64) *Game {
	t.Helper()
	// plain party: the campaign boss (protected DJ, clean arena) is not what these tests watch; put back at the end
	prevBoss := bossCampaignOn
	bossCampaignOn = false
	t.Cleanup(func() { bossCampaignOn = prevBoss })
	g := layerGame(t, false)
	// the audit game is shared by many tests: give back what this one changes
	god, rng := g.god, g.rng
	t.Cleanup(func() {
		g.god, g.rng = god, rng
		g.cops, g.veh, g.bodies = nil, nil, nil
		g.policeCalled, g.pendingCar, g.pendingUnit, g.pendingAmb = false, -1, -1, -1
		g.ambCalled, g.callerGuest, g.callerGuard = false, nil, nil
		g.mode = ModeMenu
	})
	// seeded BEFORE loadLevel too: the level draws its guests (stars, hippies, kids...) from g.rng, and the shared
	// game's rng carries whatever the previous tests left, so the party (and g.total) changed with the test order
	g.rng = rand.New(rand.NewSource(seed))
	g.loadLevel(level)
	g.rng = rand.New(rand.NewSource(seed))
	g.mode = ModePlay
	g.titleT = 0
	g.god = true
	g.time = 30
	return g
}

// victimInView: a guest with at least three others close by with a clear line to him.
func victimInView(g *Game) *Guest {
	for _, v := range g.guests {
		if v.out() || v.perf != "" {
			continue
		}
		n := 0
		for _, o := range g.guests {
			if o != v && !o.out() && dist(o.pos, v.pos) < 90 && g.lvl.LOS(o.pos, v.pos) {
				n++
			}
		}
		if n >= 3 {
			return v
		}
	}
	return nil
}

func runPlay(g *Game, secs float64, stop func() bool) bool {
	for i := 0; i < int(secs*60); i++ {
		g.updatePlay(1.0 / 60)
		if stop() {
			return true
		}
	}
	return false
}

func containsCop(cs []*Cop, c *Cop) bool {
	for _, o := range cs {
		if o == c {
			return true
		}
	}
	return false
}

// v1.9.212: one type per party: the first car already brings it and nothing else ever comes, whatever the kills
func TestPoliceOneTypeFromTheFirstCall(t *testing.T) {
	for _, n := range []int{1, 2, 5} {
		withGroups(t, n)
		g := playGame(t, 0, 3)
		v := victimInView(g)
		if v == nil {
			t.Fatal("no victim")
		}
		g.killGuest(v, true)
		g.p.pos = g.lvl.Def.Start
		g.raisePolice(v.pos, true)
		if g.respKind != n-1 || g.stars != n {
			t.Fatalf("type %d: first call resp %d, stars %d", n-1, g.respKind, g.stars)
		}
		seen := 0
		for k := 0; k < 60*40; k++ {
			g.kills = k / 40
			g.updatePlay(1.0 / 60)
			for _, c := range g.cops {
				if c.medic {
					continue
				}
				seen++
				if c.kind != n-1 {
					t.Fatalf("type %d: a unit %d came", n-1, c.kind)
				}
			}
			if g.policeCalled && g.stars > n {
				t.Fatalf("type %d: %d stars", n-1, g.stars)
			}
		}
		if seen == 0 {
			t.Fatalf("type %d: nobody came", n-1)
		}
	}
}

// two bodies found -> two officers in the first car; one body -> one
func TestPoliceFirstCrewByBodies(t *testing.T) {
	g := playGame(t, 0, 1)
	g.bodies = nil
	if g.groupCrew(unitPolice) != 1 {
		t.Fatal("no body: one officer")
	}
	g.bodies = []*Body{{reported: true}}
	if g.groupCrew(unitPolice) != 1 {
		t.Fatal("one body: one officer")
	}
	g.bodies = append(g.bodies, &Body{reported: true}, &Body{reported: true})
	if g.groupCrew(unitPolice) != 2 {
		t.Fatal("several bodies: two officers")
	}
	if g.groupCrew(unitMilitary) != 3 || g.groupCrew(unitRangers) != 5 {
		t.Fatal("the higher groups keep their crews")
	}
}
