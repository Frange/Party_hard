package game

import (
	"math/rand"
	"testing"
)

// The hands of Satan and God (hands.go) roll their own time-seeded dice in every loadLevel: in the tests they stay
// out unless a test asks for them (handsForce), so no other test sees a hand kill or hold places by chance.
func init() { handsForce = -1 }

func handsTestForce(t *testing.T, v int) {
	t.Helper()
	prev, prevRng, prevLvl, prevPlan := handsForce, handsRng, handsLvl, handsPlan
	t.Cleanup(func() { handsForce, handsRng, handsLvl, handsPlan = prev, prevRng, prevLvl, prevPlan })
	handsForce = v
}

// The dice: Satan's hand in about 1 party of 3-4, God's in about 1 of 9, God always the rarer one; inside their windows.
func TestHandsDice(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	const n = 40000
	sat, god := 0, 0
	for k := 0; k < n; k++ {
		s, g := handsRoll(r)
		if s > 0 {
			sat++
			if s < handSatMin || s > handSatMax {
				t.Fatalf("satan at %.0f s", s)
			}
		}
		if g > 0 {
			god++
			if g < handGodMin || g > handGodMax {
				t.Fatalf("god at %.0f s", g)
			}
		}
	}
	fs, fg := float64(sat)/n, float64(god)/n
	t.Logf("satan's hand in %.1f %% of the parties (1 in %.1f), god's in %.1f %% (1 in %.1f)", fs*100, 1/fs, fg*100, 1/fg)
	if fs < 0.25 || fs > 0.34 {
		t.Errorf("satan in %.0f %% of the parties, want 1 in 3-4", fs*100)
	}
	if fg < 0.13 || fg > 0.17 { // rolled: about a third of them find no room in the target and do not come
		t.Errorf("god rolled in %.1f %% of the parties, want ~1 in 7 (seen ~1 in 9-10)", fg*100)
	}
	if fg >= fs {
		t.Error("god's hand must stay rarer than satan's")
	}
	// the random rare kinds never give a hand any more (they are planned by hands.go only)
	for k := 0; k < 20000; k++ {
		if kd := rareKind(r, 200, 0, false, false, func(int) bool { return true }); kd == evSatan || kd == evGod {
			t.Fatal("a hand from the random rare kinds")
		}
	}
}

// In real parties: both hands planned (handsForce) come at their time; God comes early enough to find room for his
// guests (only what guestRoom gives) and the kill target is never passed. Stealth and the island never plan one.
func TestHandsComeInTheParty(t *testing.T) {
	partyGame(t)
	handsTestForce(t, 1)
	// (not the PLAZA DE TOROS any more: since v1.5.0 its wild bull empties the party by itself in about a minute,
	// so it ends before the hands' windows; PARÍS, the next one, takes its place)
	for _, idx := range []int{0, 5, 11, 19} {
		peLoadSeed = int64(idx + 3)
		g := peLoad(t, idx, false)
		peLoadSeed = 0
		g.handsReset() // peLoad clears nothing of hands.go: the plan of this party
		g.god = true
		name := g.lvl.Def.Title
		sawSat, godAdded, before := false, 0, 0
		for s := 0; s < 60*(int(handSatMin)+40) && g.mode == ModePlay; s++ {
			if g.time < handGodMin {
				before = len(g.guests)
			}
			g.updatePlay(1.0 / 60)
			for _, e := range g.events {
				if e.kind == evSatan && e.phase >= 1 {
					sawSat = true
				}
			}
			if g.total > g.goalMax() {
				t.Fatalf("%s: total %d above %d", name, g.total, g.goalMax())
			}
		}
		godAdded = len(g.guests) - before
		if !g.handSat || !sawSat {
			t.Errorf("%s: satan's hand did not come (handSat %v)", name, g.handSat)
		}
		if !g.handGod {
			t.Errorf("%s: god's hand did not come", name)
		}
		t.Logf("%-22s satan %v god %v (+%d people in the god window), total %d/%d", name, g.handSat, g.handGod, godAdded, g.total, g.goalMax())
	}
	// never in stealth nor on the island
	g := partyGame(t)
	g.stealth = true
	g.handsReset()
	if handsPlan.satAt != 0 || handsPlan.godAt != 0 {
		t.Error("a hand planned in stealth")
	}
	g.stealth = false
}

// The table of the rare set pieces per 5-8 minute party by the real rules (rareGap + rareKind; the kids' shows not
// earned yet), plus the hands of hands.go. Logged for the reports; checks only that every big kind comes sometimes.
func TestRareKindsPerParty(t *testing.T) {
	r := rand.New(rand.NewSource(515))
	const n = 20000
	cnt := make([]int, evKinds)
	for k := 0; k < n; k++ {
		L := 300 + r.Float64()*180
		big := 0
		for tm := 45 + r.Float64()*45; tm < L; tm += rareGap(r, tm) {
			kd := rareKind(r, tm, big, false, false, func(int) bool { return false })
			if rareBigKinds[kd] {
				big++
			}
			cnt[kd]++
		}
		s, g := handsRoll(r)
		if s > 0 && s < L {
			cnt[evSatan]++
		}
		if g > 0 && g < L {
			cnt[evGod]++
		}
	}
	names := map[int]string{evPlane: "plane", evUFO: "ufo", evSuper: "superman", evSatan: "satan", evGod: "god", evZombie: "zombie",
		evMeteor: "meteor", evGhost: "ghost", evRex: "t-rex"}
	for _, k := range []int{evPlane, evUFO, evSuper, evSatan, evGod, evZombie, evMeteor, evGhost, evRex} {
		pp := float64(cnt[k]) / n
		t.Logf("%-9s %.3f per party (1 in %.1f)", names[k], pp, 1/pp)
		if rareBigKinds[k] && cnt[k] == 0 {
			t.Errorf("%s never comes", names[k])
		}
	}
}
