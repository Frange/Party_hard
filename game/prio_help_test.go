package game

import (
	"math/rand"
	"testing"
)

// v1.9.1: the owner's save had "Mina perfecta" won but El Rey Calavera never in Owned (the reward is only handed out when the
// trophy is won): his card stayed "???" for good. A won trophy now makes sure its killer / character reward is owned.
func TestWonTrophyKillerRewardIsRepaired(t *testing.T) {
	g := peLoad(t, 0, false)
	prevP, prevOwned := g.progress, shopOwned
	t.Cleanup(func() { g.progress, shopOwned = prevP, prevOwned })
	g.progress.Trophies = map[string]bool{"s_mine": true}
	g.progress.Owned = nil
	g.syncShop()
	if g.killerGot("tr_k_rey_calavera") {
		t.Fatal("test needs the reward missing")
	}
	g.trophyDirty = true
	g.checkTrophies()
	if !ownedID("killer:tr_k_rey_calavera") || !g.killerGot("tr_k_rey_calavera") {
		t.Fatal("the reward of a won trophy was not repaired")
	}
	n := len(g.progress.Owned)
	g.trophyDirty = true
	g.checkTrophies()
	if len(g.progress.Owned) != n {
		t.Fatal("the repair must not duplicate entries")
	}
}

// With every catalogue killer got and a trophy killer pending (the owner's case), the pending one comes in nearly every
// killer draw (before: he never came, a got killer did) and killing him wins his card.
func TestPendingTrophyKillerComesAndIsWonByKilling(t *testing.T) {
	g := peLoad(t, 0, false)
	prevCS, prevAlb, prevOwned, prevOn := g.as.killerCS, g.progress.Album, shopOwned, killerTrophyHuntOn
	t.Cleanup(func() {
		g.as.killerCS, g.progress.Album, shopOwned, killerTrophyHuntOn, killerRng = prevCS, prevAlb, prevOwned, prevOn, nil
	})
	killerRng = rand.New(rand.NewSource(11))
	g.as.killerCS = nil
	for _, e := range killerPresets {
		spec := e.F(rand.New(rand.NewSource(1)))
		g.as.killerCS = append(g.as.killerCS, newCharSet(&spec))
	}
	spec := killerSpecOf("jason")
	spec.Name = "tr_k_rey_calavera" // the shipped assets hold him as a file, not as a preset
	g.as.killerCS = append(g.as.killerCS, newCharSet(&spec))
	shopOwned = map[string]bool{"skin:": true, "police:0": true, "killer:tr_k_sombra": true, "killer:tr_k_vendedor": true, "killer:tr_k_dios_oscuro": true}
	g.progress.Album = map[string]int{}
	for _, k := range killerCatalog {
		g.progress.Album["killer:"+k.slug] = albumKilled
	}
	if g.killerMissing() != 0 || g.killerGot("tr_k_rey_calavera") {
		t.Fatal("test needs only the Skull King pending")
	}
	const n = 200
	count := func() int {
		c := 0
		for i := 0; i < n; i++ {
			if _, _, name := g.pickKiller1(); name == "tr_k_rey_calavera" {
				c++
			}
		}
		return c
	}
	killerTrophyHuntOn = false
	before := count()
	killerTrophyHuntOn = true
	after := count()
	t.Logf("Skull King in %d killer draws: before %d, after %d", n, before, after)
	if after < n*95/100 || before > n/4 {
		t.Fatalf("pending trophy killer: before %d, after %d of %d", before, after, n)
	}
	g.killerDefeated("tr_k_rey_calavera")
	if !g.killerGot("tr_k_rey_calavera") {
		t.Fatal("killing the pending trophy killer must win his card")
	}
	if _, _, name := g.pickKiller1(); name == "" {
		t.Fatal("no killer")
	}
}

// Many faces pending: the party brings more visitors than the usual 12 (never with few pending, never over the cap).
func TestGoalVisitorsScaleWithPending(t *testing.T) {
	if charVisitorsExtra(5) != 0 || charVisitorsExtra(15) != 4 || charVisitorsExtra(30) != 6 || charVisitorsExtra(49) != 8 {
		t.Fatal("charVisitorsExtra steps changed")
	}
	g := peLoad(t, 0, false)
	prevAlb, prevV, prevF, prevS := g.progress.Album, charVisitors, charVisitorsFocus, charVisitorsScale
	t.Cleanup(func() {
		g.progress.Album, charVisitors, charVisitorsFocus, charVisitorsScale = prevAlb, prevV, prevF, prevS
	})
	g.progress.Album = map[string]int{}
	charVisitors, charVisitorsFocus = 8, 4
	for _, on := range []bool{false, true} {
		charVisitorsScale = on
		g.guests = nil
		g.spawnGoalVisitors()
		want := 12
		if on {
			want = 20
		}
		if len(g.guests) != want {
			t.Fatalf("scale=%v: %d visitors, want %d", on, len(g.guests), want)
		}
	}
	charVisitors, charVisitorsFocus = 4, 0 // the event tests keep the old 4: untouched
	g.guests = nil
	g.spawnGoalVisitors()
	if len(g.guests) != 4 {
		t.Fatalf("with 4+0 visitors %d came", len(g.guests))
	}
}
