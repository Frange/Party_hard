package game

import (
	"fmt"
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

// The table of the types: rows 1-5 local police, 6-10 FBI, 11-15 army, 16-20 SWAT, 21 and on the rangers.
func TestCopRowTypeTable(t *testing.T) {
	for r := -3; r <= 40; r++ {
		want := -1
		switch {
		case r <= 0:
		case r <= 5:
			want = unitPolice
		case r <= 10:
			want = unitFBI
		case r <= 15:
			want = unitMilitary
		case r <= 20:
			want = unitSWAT
		default:
			want = unitRangers
		}
		if got := copRowUnit(r); got != want {
			t.Errorf("row %d: unit %d, want %d", r, got, want)
		}
	}
}

// Every row of the campaign has its own type, whatever the save unlocked; every rating and every kill names it.
func TestCopRowTypeByRow(t *testing.T) {
	g := layerGame(t, false)
	killTargetLevels(t)
	copRowCapInTests(t)
	idx, kills := g.levelIdx, g.kills
	t.Cleanup(func() { g.levelIdx, g.kills = idx, kills })
	g.dc, g.challenge, g.stealth, g.fromEditor = nil, false, false, false
	if campaignShown() != 29 {
		t.Fatalf("the campaign shows %d rows", campaignShown())
	}
	for _, unlocked := range []int{1, 5} {
		copUnlock(t, unlocked)
		for row := 1; row <= campaignShown(); row++ {
			g.levelIdx = campaignAtSlot(row - 1)
			g.copRowCapSet()
			want := copRowUnit(row)
			for stars := 0; stars <= 5; stars++ {
				if u := unitForStars(stars); u != want {
					t.Errorf("row %d, %d stars: unit %d, want %d", row, stars, u, want)
				}
			}
			for k := 0; k <= 70; k += 7 {
				g.kills = k
				if u := g.groupUnitNow(); u != want {
					t.Errorf("row %d, kill %d: unit %d, want %d", row, k, u, want)
				}
			}
			if g.starCap() != want+1 || g.floorUnit() > want {
				t.Errorf("row %d: star cap %d, floor %d, want type %d", row, g.starCap(), g.floorUnit(), want)
			}
		}
	}
}

// Out of the normal campaign: the hardest type the save has come to; -unlocked N: the N-th type in any row.
func TestCopRowTypeOutOfCampaign(t *testing.T) {
	g := layerGame(t, false)
	killTargetLevels(t)
	copRowCapInTests(t)
	prog, idx := g.progress, g.levelIdx
	dbg := dbgPoliceGroups
	t.Cleanup(func() {
		g.progress, g.levelIdx, dbgPoliceGroups = prog, idx, dbg
		g.dc, g.challenge, g.stealth, g.fromEditor = nil, false, false, false
	})
	copUnlock(t, 1)
	g.progress = Progress{Stats: map[string]int{"kills": 1000}, Trophies: map[string]bool{}}
	g.dc, g.challenge, g.stealth, g.fromEditor = nil, false, false, false
	for _, c := range []struct {
		name string
		set  func()
	}{
		{"reto", func() { g.challenge = true }},
		{"editor", func() { g.fromEditor = true }},
		{"random", func() { g.levelIdx = campaignN }},
		{"island", func() { g.levelIdx = specialJurassic }},
	} {
		c.set()
		g.copRowCapSet()
		if u := policeUnit(); u != unitMilitary {
			t.Errorf("%s with 1000 career kills: unit %d, want the army", c.name, u)
		}
		g.challenge, g.fromEditor, g.levelIdx = false, false, campaignAtSlot(0)
	}
	g.copRowCapSet()
	dbgPoliceGroups = 4
	if u := policeUnit(); u != unitSWAT {
		t.Errorf("-unlocked 4 in row 1: unit %d", u)
	}
}
