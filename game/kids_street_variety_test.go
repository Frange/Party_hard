package game

import (
	"fmt"
	"math/rand"
	"testing"
)

// v1.4.1 (owner): the street kids always came the same way (the left pavement) and to every party of the rule.
// Now each kid rolls his own dice: whether he comes, already riding at the start or by one of several ways in.

func kidStreetSeed(t *testing.T, seed int64) {
	old, own := kidStreetDice, kidStreetDiceOwn
	kidStreetDice, kidStreetDiceOwn = rand.New(rand.NewSource(seed)), true // pinDice (testiso_test.go) leaves it
	t.Cleanup(func() { kidStreetDice, kidStreetDiceOwn = old, own })
}

// arrivalKey: the "point" a kid turned up at (a way in, or the cell bucket of the spot where he already was).
func arrivalKey(a kidArrival) string {
	if a.start {
		return fmt.Sprintf("spot:%d,%d", int(a.way.pos.X)/64, int(a.way.pos.Y)/64)
	}
	return a.way.key
}

func TestKidStreetArrivalsVariedAndNotAlways(t *testing.T) {
	const seeds = 600
	parties := 0
	for idx := range campaignLevels {
		g := peLoad(t, idx, false)
		if !g.kidStreetActive() {
			continue
		}
		parties++
		ways := kidStreetWays(g.lvl, kidStreet.comp, kidStreetRide(g.lvl.Def))
		if len(ways) < 2 {
			t.Errorf("party %d: only %d ways in", idx+1, len(ways))
		}
		// every way in (not the boat / lift) is a cell of the kids' area: reachable from the start, open ground
		for _, w := range ways {
			if w.key != "ride" && !kidStreetInCell(g.lvl, w.pos) {
				t.Errorf("party %d: way %s at %.0f,%.0f is off the area", idx+1, w.key, w.pos.X, w.pos.Y)
			}
		}
		count := map[string]int{}
		shown := map[string]int{}
		all3, none, total := 0, 0, 0
		for s := int64(0); s < seeds; s++ {
			plan := kidStreetRoll(rand.New(rand.NewSource(s*7919+int64(idx))), g.lvl, kidStreet.comp, ways, g.lvl.Def.Start)
			switch len(plan) {
			case 3:
				all3++
			case 0:
				none++
			}
			for slug, a := range plan {
				shown[slug]++
				count[arrivalKey(a)]++
				total++
				if a.way.key != "ride" && !kidStreetInCell(g.lvl, a.way.pos) {
					t.Fatalf("party %d: %s turns up off his area (%s)", idx+1, slug, a.way.key)
				}
				if a.start && dist(a.way.pos, g.lvl.Def.Start) < kidStreetSpotGap && len(kidStreet.comp) > 400 {
					t.Errorf("party %d: %s starts on top of the player", idx+1, slug)
				}
			}
		}
		maxKey, maxN := "", 0
		for k, n := range count {
			if n > maxN {
				maxKey, maxN = k, n
			}
		}
		share := float64(maxN) / float64(total)
		t.Logf("party %2d %-9s ways %v; most used %q %.0f %%; all three %.0f %%, none %.0f %%", idx+1, campaignLevels[idx].icon,
			waysKeys(ways), maxKey, share*100, 100*float64(all3)/seeds, 100*float64(none)/seeds)
		if share > 0.40 {
			t.Errorf("party %d: %.0f %% of the kids turn up at %q (max 40 %%)", idx+1, share*100, maxKey)
		}
		for _, slug := range kidSlugs {
			f := float64(shown[slug]) / seeds
			if f < 0.45 || f > 0.65 {
				t.Errorf("party %d: %s comes to %.0f %% of the parties (want ~55 %%)", idx+1, slug, f*100)
			}
		}
		if all3 == seeds {
			t.Errorf("party %d: the three come every time", idx+1)
		}
	}
	if parties < 10 {
		t.Fatalf("only %d parties with street kids", parties)
	}
}

func waysKeys(ws []kidWay) []string {
	var out []string
	for _, w := range ws {
		out = append(out, w.key)
	}
	return out
}

// With the real game, whatever way they take, the kids end up riding on their ground, never stuck nor indoors, and a
// kid that did not roll does not come.
func TestKidStreetVariedWaysNeverTrapped(t *testing.T) {
	for _, seed := range []int64{3, 11} {
		for idx := range campaignLevels {
			if !kidStreetWant[campaignSlotOf(idx)+1] { // (kidStreetWant goes by row of the list, v1.7.0)
				continue
			}
			kidStreetSeed(t, seed*131+int64(idx))
			g := peLoad(t, idx, false)
			want := len(kidStreet.arrive)
			for _, k := range g.kidPlan {
				if a, ok := kidStreet.arrive[k.slug]; !ok {
					t.Errorf("party %d: %s planned without rolling", idx+1, k.slug)
				} else if a.start != (k.at == 0) {
					t.Errorf("party %d: %s start %v at %.1f", idx+1, k.slug, a.start, k.at)
				}
			}
			stuck, outside := kidStreetRun(g, 25)
			kids := kidStreetAlive(g)
			t.Logf("seed %d party %2d: rolled %d, riding %d, still %.1f s, indoors %d", seed, idx+1, want, len(kids), stuck, outside)
			if len(kids) > want {
				t.Errorf("party %d: %d kids, only %d rolled", idx+1, len(kids), want)
			}
			if stuck > kidStreetStuckT+1.5 || outside > 0 {
				t.Errorf("party %d seed %d: stuck %.1f s, %d frames indoors", idx+1, seed, stuck, outside)
			}
		}
	}
}
