package main

import (
	"math/rand"
	"sort"
	"testing"
)

// killerSim plays the campaign in order (non-retired parties from the 1st) for several seeds, like
// TestKillerCampaignFrequencyFromParty3, and counts which killer steps out in each party. A killer that comes is
// "killed" (card unlocked through killerDefeated) with probability killP, otherwise he is just caught (no unlock).
// Returns parties played, parties with a killer, appearances per killer, and per seed how many cards were unlocked.
func killerSim(t *testing.T, seeds int, killP float64) (parties, came int, perKiller map[string]int, unlocked []int) {
	g := killerGame(t, false)
	snapshotGlobals(t)
	pinDice(t, 11)
	pinSession(t, g, 11)
	oldAlbum, oldWait, oldRng := g.progress.Album, g.progress.KillerWait, killerRng
	t.Cleanup(func() { g.progress.Album, g.progress.KillerWait, killerRng = oldAlbum, oldWait, oldRng })
	perKiller = map[string]int{}
	for seed := int64(1); seed <= int64(seeds); seed++ {
		killerRng = rand.New(rand.NewSource(seed * 977))
		kill := rand.New(rand.NewSource(seed*31 + 5))
		g.progress.Album, g.progress.KillerWait = map[string]int{}, 0
		g.kp, killerLastCame = killerPlan{}, false
		for i := 0; i < campaignN; i++ {
			if campaignLevels[i].retired {
				continue
			}
			g.loadLevel(i)
			g.mode, g.titleT = ModePlay, 0
			g.slasher, g.slot2 = nil, slasherSlot{}
			g.testVictim = nil
			got := false
			for g.time = 0; g.time < 200; g.time += 0.25 {
				g.updateSlashers(0.25)
				g.updateVehicles(0.25)
				if s := g.slasher; s != nil && s.state == slHunt {
					got = true
					perKiller[s.name]++
					if kill.Float64() < killP {
						g.killerDefeated(s.name)
					}
					s.state = slGone
				}
			}
			parties++
			if got {
				came++
			}
		}
		n := 0
		for _, k := range killerCatalog {
			if g.killerGot(k.slug) {
				n++
			}
		}
		unlocked = append(unlocked, n)
	}
	return
}

// TestKillerRateReport measures (and logs) how often each killer comes and how many cards a full campaign unlocks.
func TestKillerRateReport(t *testing.T) {
	seeds := 12
	parties, came, per, unl := killerSim(t, seeds, 0.5)
	rate := float64(came) / float64(parties)
	var names []string
	for n := range per {
		names = append(names, n)
	}
	sort.Strings(names)
	sum := 0
	for _, n := range unl {
		sum += n
	}
	t.Logf("parties=%d with killer=%d (%.1f%%), per party-set of %d seeds", parties, came, rate*100, seeds)
	t.Logf("distinct killers seen=%d of %d; mean cards unlocked after one campaign (kill 50%%) = %.2f", len(per), len(killerCatalog), float64(sum)/float64(len(unl)))
	for _, n := range names {
		t.Logf("  %-22s %d", n, per[n])
	}
	if len(per) < 3 {
		t.Errorf("too few different killers seen: %d", len(per))
	}
}

// A killer who is caught by the police (cuffed), run over, or crushed in his hearse by the tank unlocks his card too
// (before, only a kill by the player or a trap did).
func TestKillerCardUnlocksWhenCuffedOrCrushed(t *testing.T) {
	g := goalsGame(t)
	card := func(slug string) bool {
		return g.albumUnlocked(albumCard{key: "killer:" + slug, slug: slug, killer: true})
	}
	mk := func(name string, st int) *Slasher {
		sp := killerSpecOf(name)
		return &Slasher{cs: newCharSet(&sp), name: name, state: st, hp: 3, timer: 0.01}
	}
	// cuffed: the countdown ends
	g.slasher = mk("mimo", slCuffed)
	g.updateSlasher(0.1)
	if g.slasher.state != slGone || !card("mimo") {
		t.Fatalf("cuffed: state=%d card=%v", g.slasher.state, card("mimo"))
	}
	// run over by a vehicle
	g.slasher = mk("vampiro", slHunt)
	g.runOverSlasher(g.slasher)
	if !card("vampiro") {
		t.Fatal("run over: card not unlocked")
	}
	// the tank crushes the hearse while he is still inside
	g.slasher = mk("jason", slArrive)
	g.vehicleDestroyed(&Vehicle{kind: 4})
	if g.slasher.state != slGone || !card("jason") {
		t.Fatalf("crushed in the hearse: state=%d card=%v", g.slasher.state, card("jason"))
	}
	if card("muerte") {
		t.Fatal("an unrelated card is unlocked")
	}
}
