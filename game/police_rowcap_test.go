package game

import (
	"fmt"
	"math/rand"
	"testing"
)

// copUnlock: the save has the first n police groups (1 = only the local police ... 5 = up to the rangers), as their
// kills trophies leave it in the shop (police:N owned); put back when the test ends. No debug override.
func copUnlock(t *testing.T, n int) {
	t.Helper()
	prev := make(map[string]bool, len(shopOwned))
	for k, v := range shopOwned {
		prev[k] = v
	}
	prevDbg := dbgPoliceGroups
	t.Cleanup(func() { shopOwned, dbgPoliceGroups = prev, prevDbg })
	dbgPoliceGroups = 0
	next := make(map[string]bool, len(prev)+5)
	for k, v := range prev {
		next[k] = v
	}
	for u := unitFBI; u < len(groupStat); u++ {
		id := fmt.Sprintf("police:%d", u)
		delete(next, id)
		if u < n {
			next[id] = true
		}
	}
	shopOwned = next
}

// The table of the brief: rows 1-4 only the local police, 5-10 up to the FBI, 11-17 up to the army, 18-24 up to SWAT,
// 25 and on every group (no ceiling); a party that is not of the campaign has no ceiling either.
func TestCopRowCapTable(t *testing.T) {
	for r := -3; r <= 40; r++ {
		want := 0
		switch {
		case r <= 0:
		case r <= 4:
			want = 1
		case r <= 10:
			want = 2
		case r <= 17:
			want = 3
		case r <= 24:
			want = 4
		}
		if got := copRowCapFor(r); got != want {
			t.Errorf("row %d: ceiling %d, want %d", r, got, want)
		}
	}
}

// Every row of the campaign, with every number of groups the save may have: the party gets the unlocked groups cut to
// the ceiling of its row (never a group the save lacks), the stars stop there, a five-star rating names the top
// group allowed and the last kill of the party falls in its stretch. The collectible (OBJETIVOS > POLICÍAS) does
// not move: the save still has every type it unlocked.
func TestCopRowCapByRow(t *testing.T) {
	g := layerGame(t, false)
	killTargetLevels(t)
	copRowCapInTests(t)
	prev := struct {
		idx, total, kills, base int
		dc                      *dailyChallenge
		ch, st, ed              bool
		guests                  []*Guest
	}{g.levelIdx, g.total, g.kills, g.caseKillBase, g.dc, g.challenge, g.stealth, g.fromEditor, g.guests}
	t.Cleanup(func() {
		g.levelIdx, g.total, g.kills, g.caseKillBase = prev.idx, prev.total, prev.kills, prev.base
		g.dc, g.challenge, g.stealth, g.fromEditor = prev.dc, prev.ch, prev.st, prev.ed
		g.guests = prev.guests
	})
	g.dc, g.challenge, g.stealth, g.fromEditor = nil, false, false, false
	g.guests = nil // whoever an earlier test killed in the shared party counts as a death of the case (partyDeaths)
	rows := campaignShown()
	if rows < 25 {
		t.Fatalf("the campaign shows %d rows", rows)
	}
	for unlocked := 1; unlocked <= len(groupStat); unlocked++ {
		copUnlock(t, unlocked)
		for row := 1; row <= rows; row++ {
			g.levelIdx = campaignAtSlot(row - 1)
			g.copRowCapSet()
			ceiling := len(groupStat)
			switch {
			case row <= 4:
				ceiling = 1
			case row <= 10:
				ceiling = 2
			case row <= 17:
				ceiling = 3
			case row <= 24:
				ceiling = 4
			}
			want := minI(unlocked, ceiling)
			gs := policeGroups()
			what := fmt.Sprintf("row %d (%s), %d groups unlocked", row, levelDefs[g.levelIdx].Title, unlocked)
			if len(gs) != want {
				t.Errorf("%s: %d groups come (%v), want %d", what, len(gs), gs, want)
				continue
			}
			for i, u := range gs {
				if u != i {
					t.Errorf("%s: groups out of order %v", what, gs)
				}
			}
			if g.starCap() != want {
				t.Errorf("%s: star cap %d, want %d", what, g.starCap(), want)
			}
			if u := unitForStars(5); u != want-1 {
				t.Errorf("%s: five stars call unit %d, want %d", what, u, want-1)
			}
			g.total, g.kills, g.caseKillBase = 60, 60, 0
			if u := g.groupUnitNow(); u != want-1 {
				t.Errorf("%s: the last kill of the party belongs to unit %d, want %d", what, u, want-1)
			}
			g.kills = 1
			if u := g.groupUnitNow(); u != unitPolice {
				t.Errorf("%s: the first kill belongs to unit %d, want the local police", what, u)
			}
			// the collectible reads the save, not the party
			for u := unitPolice; u < len(groupStat); u++ {
				if open := policeTierOpen(u); open != (u < unlocked) {
					t.Errorf("%s: policeTierOpen(%d) = %v: the unlock of the save changed", what, u, open)
				}
			}
		}
	}
}

// Out of the normal campaign nothing changes: the RETO DE HOY, the stealth mode, a test party of the editor, a roll of
// the random mode, the island and hell get every unlocked group in whatever party; the debug switch -unlocked N plays
// with exactly N groups in any row; and loadLevel itself sets the ceiling of the party it loads.
func TestCopRowCapOnlyInTheNormalCampaign(t *testing.T) {
	g := playGame(t, 0, 3) // the house: row 1
	killTargetLevels(t)
	copRowCapInTests(t)
	copUnlock(t, len(groupStat))
	prev := struct {
		idx        int
		dc         *dailyChallenge
		ch, st, ed bool
	}{g.levelIdx, g.dc, g.challenge, g.stealth, g.fromEditor}
	t.Cleanup(func() {
		g.levelIdx, g.dc, g.challenge, g.stealth, g.fromEditor = prev.idx, prev.dc, prev.ch, prev.st, prev.ed
		g.stealthNext, g.dcArm = false, nil
		g.loadLevel(0)
	})
	house := campaignAtSlot(0)
	load := func(i int) {
		g.rng = rand.New(rand.NewSource(3))
		g.loadLevel(i)
	}
	// real loads of the campaign: the first row of each ceiling
	for _, c := range []struct{ row, want int }{{1, 1}, {4, 1}, {5, 2}, {11, 3}, {18, 4}, {25, 5}, {campaignShown(), 5}} {
		load(campaignAtSlot(c.row - 1))
		if got := len(policeGroups()); got != c.want {
			t.Errorf("row %d (%s) loaded: %d groups, want %d", c.row, g.lvl.Def.Title, got, c.want)
		}
	}
	all := len(groupStat)
	// RETO DE HOY in the house
	g.dcArm = &dailyChallenge{}
	load(house)
	if g.dc == nil || len(policeGroups()) != all {
		t.Errorf("RETO DE HOY in the house: dc=%v, %d groups, want %d", g.dc != nil, len(policeGroups()), all)
	}
	g.dc, g.challenge = nil, false
	// the modes that do not need a real load: the same question loadLevel asks
	g.levelIdx = house
	g.copRowCapSet()
	if len(policeGroups()) != 1 {
		t.Fatalf("the house in the campaign: %d groups, want 1", len(policeGroups()))
	}
	for _, c := range []struct {
		name string
		set  func()
	}{
		{"stealth", func() { g.stealth = true }},
		{"editor", func() { g.fromEditor = true }},
		{"random-mode roll", func() { g.levelIdx = campaignN }},
		{"island", func() { g.levelIdx = specialJurassic }},
		{"hell", func() { g.levelIdx = hellLevelIndex }},
		{"custom campaign", func() { campaignCustom = true }},
	} {
		prevCustom := campaignCustom
		c.set()
		g.copRowCapSet()
		if got := len(policeGroups()); got != all {
			t.Errorf("%s: %d groups, want every unlocked one (%d)", c.name, got, all)
		}
		g.stealth, g.fromEditor, g.levelIdx, campaignCustom = false, false, house, prevCustom
	}
	// -unlocked N: exactly N groups, whatever the row
	g.copRowCapSet()
	dbgPoliceGroups = 4
	if got := len(policeGroups()); got != 4 {
		t.Errorf("-unlocked 4 in row 1: %d groups, want 4", got)
	}
	dbgPoliceGroups = 0
	// the switch of the tests: off = as before v1.9.207
	copRowCapTestsOff = true
	g.copRowCapSet()
	if got := len(policeGroups()); got != all {
		t.Errorf("ceiling switched off: %d groups in row 1, want %d", got, all)
	}
	copRowCapTestsOff = false
}

// In play: a save with every group, a call with officers on the case and the party in its last stretch. Row 1 sends
// nobody above the local police and shows one star at most; row 5 stops at the FBI; row 25 still gets the rangers.
func TestCopRowCapInPlay(t *testing.T) {
	g := playGame(t, 0, 5)
	killTargetLevels(t)
	copRowCapInTests(t)
	copUnlock(t, len(groupStat))
	prevIdx := g.levelIdx
	t.Cleanup(func() {
		g.levelIdx = prevIdx
		g.stars, g.starFloor, g.respKind, g.swatKills, g.kills, g.caseKillBase = 0, 0, unitPolice, 0, 0, 0
		g.loadLevel(0)
	})
	for _, c := range []struct{ row, top int }{{1, unitPolice}, {5, unitFBI}, {11, unitMilitary}, {18, unitSWAT}, {25, unitRangers}} {
		g.rng = rand.New(rand.NewSource(5))
		g.loadLevel(campaignAtSlot(c.row - 1))
		g.mode, g.titleT, g.god = ModePlay, 0, true
		g.policeCalled = true
		g.pendingUnit, g.pendingCar, g.respKind, g.swatKills = -1, -1, unitPolice, 0
		g.cops = []*Cop{{kind: unitPolice, state: cSweep}}
		top := unitPolice
		for k := 0; k <= g.total+5; k++ {
			g.kills = k
			g.updatePoliceGroup()
			top = maxI(top, maxI(g.respKind, g.pendingUnit))
			if g.pendingUnit > c.top {
				t.Fatalf("row %d (%s), kill %d of %d: unit %d was sent, the row stops at %d", c.row, g.lvl.Def.Title, k, g.total, g.pendingUnit, c.top)
			}
			if g.pendingUnit >= 0 { // it arrives: the next stretch can send the next one
				g.respKind, g.pendingUnit = g.pendingUnit, -1
			}
		}
		if top != c.top {
			t.Errorf("row %d (%s): the highest unit sent was %d, want %d", c.row, g.lvl.Def.Title, top, c.top)
		}
		g.stars, g.starFloor = 5, 5
		g.clampStars()
		if g.stars != c.top+1 || g.starsShown() != c.top+1 {
			t.Errorf("row %d: %d stars (%d shown) after asking for 5, want %d", c.row, g.stars, g.starsShown(), c.top+1)
		}
		g.stars, g.starFloor, g.cops = 0, 0, nil
	}
}
