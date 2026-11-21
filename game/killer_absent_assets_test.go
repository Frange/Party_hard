package game

import (
	"math/rand"
	"testing"
)

// v1.8.2: with an assets folder pickAssetKiller only knew the exported killers; calabaza, bebe_gigante and doctor_pico
// have no folder in the shipped assets, so they never came (and with every exported one got, a got killer came instead).
func TestMissingKillerWithoutAssetFileCanCome(t *testing.T) {
	prevHunt := killerTrophyHuntOn // these pin the base rule; the trophy-killer help has its own test (prio_help_test.go)
	killerTrophyHuntOn = false
	t.Cleanup(func() { killerTrophyHuntOn = prevHunt })
	g := peLoad(t, 0, false)
	prevCS, prevAlb, prevOwned := g.as.killerCS, g.progress.Album, shopOwned
	t.Cleanup(func() { g.as.killerCS, g.progress.Album, shopOwned, killerRng = prevCS, prevAlb, prevOwned, nil })
	killerRng = rand.New(rand.NewSource(3))
	absentSlugs := map[string]bool{"calabaza": true, "bebe_gigante": true, plagueSlug: true}
	g.as.killerCS = nil // the shipped assets: every preset but the three
	for _, e := range killerPresets {
		if !absentSlugs[e.Name] {
			spec := e.F(rand.New(rand.NewSource(1)))
			g.as.killerCS = append(g.as.killerCS, newCharSet(&spec))
		}
	}
	shopOwned = map[string]bool{"skin:": true, "police:0": true} // no old purchase covers a killer
	album := map[string]int{}
	for _, k := range killerCatalog {
		if !absentSlugs[k.slug] {
			album["killer:"+k.slug] = albumKilled
		}
	}
	g.progress.Album = album
	if g.killerMissing() != 3 {
		t.Fatalf("test needs exactly 3 missing killers, got %d", g.killerMissing())
	}
	seen := map[string]int{}
	const n = 300
	for i := 0; i < n; i++ {
		_, _, name := g.pickKiller()
		seen[name]++
	}
	t.Logf("draws of %d with 3 pending killers and no asset file: %v", n, seen)
	for s := range absentSlugs {
		if seen[s] < n/6 {
			t.Fatalf("pending killer %s came only %d/%d times", s, seen[s], n)
		}
	}
	for name := range seen {
		if !absentSlugs[name] {
			t.Fatalf("a got killer (%s) came while 3 were pending", name)
		}
	}
	// every killer got: back to any of the assets (variety)
	for _, k := range killerCatalog {
		album["killer:"+k.slug] = albumKilled
	}
	seen = map[string]int{}
	for i := 0; i < n; i++ {
		_, _, name := g.pickKiller()
		seen[name]++
	}
	if len(seen) < 5 {
		t.Fatalf("full album: only %d different killers", len(seen))
	}
}

// The 4 cards of the owner's "???" (3 catalogue killers + the Skull King trophy killer) count in the 27 of the tab and
// the trophy one is won only through its trophy (killerGot reads the purchase), never by a kill.
func TestKillerCardsCountTo27(t *testing.T) {
	if n := len(killerCards()); n != 27 {
		t.Fatalf("ASESINOS tab has %d cards, want 27", n)
	}
	g := peLoad(t, 0, false)
	prevAlb, prevOwned := g.progress.Album, shopOwned
	t.Cleanup(func() { g.progress.Album, shopOwned = prevAlb, prevOwned })
	g.progress.Album = map[string]int{}
	shopOwned = map[string]bool{"skin:": true, "police:0": true}
	for _, k := range killerCatalog {
		g.progress.Album["killer:"+k.slug] = albumKilled
	}
	for _, k := range killerTrophy {
		shopOwned["killer:"+k.slug] = true
	}
	got := 0
	for _, c := range killerCards() {
		if g.albumUnlocked(c) {
			got++
		}
	}
	if got != 27 || g.killerMissing() != 0 {
		t.Fatalf("with 23 kills + 4 trophy rewards the tab shows %d/27", got)
	}
}
