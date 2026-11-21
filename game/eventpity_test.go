package game

import (
	"math/rand"
	"testing"
)

func TestStreakerOnlyInHalfOfTheParties(t *testing.T) {
	pinDice(t, 11)
	yes, n := 0, 4000
	for i := 0; i < n; i++ {
		if streakerToday() {
			yes++
		}
	}
	if f := float64(yes) / float64(n); f < 0.45 || f > 0.55 {
		t.Fatalf("streaker in %.0f %% of the parties, want about 50 %%", f*100)
	}
	// the real load: either no streaker (never) or the old window 55-145 s
	g := layerGame(t, false)
	with, without := 0, 0
	for s := int64(1); s <= 40; s++ {
		streakRng = rand.New(rand.NewSource(s))
		g.loadLevel(0)
		switch {
		case g.streakT >= 1e8:
			without++
		case g.streakT >= 55 && g.streakT <= 145:
			with++
		default:
			t.Fatalf("streaker window %.1f s outside 55-145", g.streakT)
		}
	}
	if with == 0 || without == 0 {
		t.Fatalf("with %d without %d: both must happen", with, without)
	}
}

func TestSecretPartiesHaveNoRandomExtras(t *testing.T) {
	g, _, _ := hkScene(t, true)
	old := g.levelIdx
	t.Cleanup(func() { g.levelIdx = old })
	for _, idx := range []int{specialJurassic, hellLevelIndex} {
		g.levelIdx = idx
		g.events, g.eventT, g.forceEv = nil, 0, 0
		n := len(g.guests)
		for i := 0; i < 600; i++ {
			g.updateEvents(1.0 / 60)
		}
		if len(g.events) != 0 {
			t.Errorf("level %d: a rare event started", idx)
		}
		g.streaked, g.streakT = false, 0
		g.updateStreaker()
		if g.streaked || len(g.guests) != n {
			t.Errorf("level %d: a streaker came", idx)
		}
		g.cheerGroups, g.cheerT = 0, 0
		g.updateCheer()
		if g.cheerGroups != 0 || len(g.guests) != n {
			t.Errorf("level %d: cheerleaders came", idx)
		}
	}
	// the forced DEBUG event still starts on the island, and a normal party still gets its events
	g.levelIdx = specialJurassic
	g.forceEv, g.time = evPlane+1, 5
	g.updateEvents(1.0 / 60)
	if len(g.events) == 0 {
		t.Error("the forced debug event did not start on the island")
	}
	g.levelIdx = old
	g.events, g.eventT, g.forceEv = nil, 0, 0
	g.updateEvents(1.0 / 60)
	if g.eventT == 0 {
		t.Error("a normal party lost its random events")
	}
}

// pityRate: how often kind comes out of a rare roll at t = 300 s with no big one yet, with miss parties in a row without it.
func pityRate(kind, miss int) float64 {
	r := rand.New(rand.NewSource(99))
	var m [evKinds]int
	m[kind] = miss
	n, c := 400000, 0
	for i := 0; i < n; i++ {
		if rareKindPity(r, 300, 0, false, false, func(int) bool { return false }, &m) == kind {
			c++
		}
	}
	return float64(c) / float64(n)
}

func TestRarePityRaisesUFOGhostRex(t *testing.T) {
	for _, c := range []struct {
		kind int
		mult float64
		name string
	}{{evUFO, 3, "ufo"}, {evGhost, 3, "ghost"}, {evRex, 4, "t-rex"}} {
		base := pityRate(c.kind, 0)
		fewer := pityRate(c.kind, rarePityAfter-1)
		pity := pityRate(c.kind, rarePityAfter)
		t.Logf("%s: normal %.4f, %d parties without %.4f, pity %.4f (x%.2f)", c.name, base, rarePityAfter-1, fewer, pity, pity/base)
		if fewer < base*0.9 || fewer > base*1.1 {
			t.Errorf("%s: the chance moved before the pity (%.4f vs %.4f)", c.name, fewer, base)
		}
		if pity < base*c.mult*0.85 || pity > base*c.mult*1.15 {
			t.Errorf("%s: pity x%.2f, want about x%.0f", c.name, pity/base, c.mult)
		}
	}
	// the other limits stay: no big one in the first minute, never past rareBigMax
	r := rand.New(rand.NewSource(5))
	m := [evKinds]int{evUFO: 99, evGhost: 99, evRex: 99}
	for i := 0; i < 20000; i++ {
		if rareBigKinds[rareKindPity(r, 30, 0, false, false, func(int) bool { return true }, &m)] {
			t.Fatal("a big one in the first minute under pity")
		}
		if rareBigKinds[rareKindPity(r, 300, rareBigMax, false, false, func(int) bool { return true }, &m)] {
			t.Fatal("more than rareBigMax big ones under pity")
		}
	}
}

// Parties in a row with the session counters: how often each pity kind appears and how many rare events a party has.
func TestRarePitySessionKeepsFrequency(t *testing.T) {
	r := rand.New(rand.NewSource(2024))
	var miss [evKinds]int
	const n = 20000
	events, bigMax := 0, 0
	has := map[int]int{}
	gap := map[int]int{} // longest run of parties without the kind
	cur := map[int]int{}
	for k := 0; k < n; k++ {
		L := 300 + r.Float64()*180
		big, ev := 0, 0
		seen := map[int]bool{}
		for tm := 45 + r.Float64()*45; tm < L; tm += rareGap(r, tm) {
			kd := rareKindPity(r, tm, big, false, false, func(int) bool { return false }, &miss)
			if rareBigKinds[kd] {
				big++
			}
			seen[kd] = true
			ev++
		}
		events += ev
		if big > bigMax {
			bigMax = big
		}
		for _, p := range rarePityKinds {
			if seen[p.kind] {
				miss[p.kind] = 0
				has[p.kind]++
				cur[p.kind] = 0
			} else {
				miss[p.kind]++
				cur[p.kind]++
				if cur[p.kind] > gap[p.kind] {
					gap[p.kind] = cur[p.kind]
				}
			}
		}
	}
	avg := float64(events) / n
	t.Logf("rare events per party %.2f, most big in one party %d; per party: ufo %.3f ghost %.3f rex %.3f; longest dry runs: ufo %d ghost %d rex %d",
		avg, bigMax, float64(has[evUFO])/n, float64(has[evGhost])/n, float64(has[evRex])/n, gap[evUFO], gap[evGhost], gap[evRex])
	if avg < 3 || avg > 6 {
		t.Errorf("%.2f rare events per party, want 3-6", avg)
	}
	if bigMax > rareBigMax {
		t.Errorf("%d big events in one party", bigMax)
	}
}

func TestRarePityCountersFollowTheParties(t *testing.T) {
	g := layerGame(t, false)
	snapshotGlobals(t)
	pinDice(t, 3)
	// the pity memory is session state: restore it afterwards and start from nothing, whatever an earlier test (any
	// shuffle order) left in the game (the party that "ends" in the first loadLevel counted as a dry one)
	rm, rs, rsl := rareMiss, rareSeen, rareSeenLvl
	t.Cleanup(func() { rareMiss, rareSeen, rareSeenLvl = rm, rs, rsl })
	g.time, g.stealth, g.fromEditor = 0, false, false
	g.loadLevel(0)
	rareMiss, rareSeen, rareSeenLvl = [evKinds]int{}, [evKinds]bool{}, nil
	for i := 0; i < rarePityAfter; i++ {
		g.time = 200 // a real party that ended with no UFO, ghost or T-Rex
		g.mode = ModePlay
		g.loadLevel(0)
	}
	if rareMiss[evUFO] != rarePityAfter || rareMiss[evGhost] != rarePityAfter || rareMiss[evRex] != rarePityAfter {
		t.Fatalf("misses after %d dry parties: %v", rarePityAfter, rareMiss)
	}
	g.time = 200
	g.rarePityMark(evUFO) // a UFO flew in this one
	g.loadLevel(0)
	if rareMiss[evUFO] != 0 || rareMiss[evGhost] != rarePityAfter+1 {
		t.Fatalf("after a UFO party: %v", rareMiss)
	}
	g.time = 20 // a restart after 20 s is not a party
	g.loadLevel(0)
	if rareMiss[evGhost] != rarePityAfter+1 {
		t.Fatal("a very short party counted")
	}
}
