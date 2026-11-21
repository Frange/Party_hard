package game

import (
	"math/rand"
	"os"
	"testing"
)

// Measurement (not a gate): with PH_SAVE=<copy of a progress.json> it loads every campaign level several times with
// that save's album and prints how many distinct famous faces come per party and how many of them are still missing.
func TestFamousMeasureNewPerParty(t *testing.T) {
	path := os.Getenv("PH_SAVE")
	if path == "" {
		t.Skip("PH_SAVE not set")
	}
	p, found := readProgressFile(path)
	if !found {
		t.Fatal("no save")
	}
	g := peLoad(t, 0, false)
	prevProg, prevOwned, prevCast := g.progress, shopOwned, castSlugs
	t.Cleanup(func() { g.progress, shopOwned, castSlugs = prevProg, prevOwned, prevCast })
	g.progress = p
	g.syncShop()
	if os.Getenv("PH_ASSETS") != "" { // the real guest route of the game: guests drawn from assets/sprites (people, special_people)
		prevStore := g.store
		t.Cleanup(func() { g.store = prevStore })
		st := loadAssetStore()
		st.Objs, st.Levels = nil, nil
		g.store = st
		t.Logf("assets: people %d special %d", len(st.Chars["people"]), len(st.Chars["special_people"]))
	}
	prevW, prevK, prevF, prevS, prevV := famPrioW, famPrioK, charVisitorsFocus, charVisitorsByKills, charVisitors
	t.Cleanup(func() {
		famPrioW, famPrioK, charVisitorsFocus, charVisitorsByKills, charVisitors = prevW, prevK, prevF, prevS, prevV
	})
	if os.Getenv("PH_OLD") != "" { // the v1.8.2 first pass: weight 3, 4 random visitors
		famPrioW, famPrioK, charVisitorsFocus, charVisitorsByKills, charVisitors = 3, 0, 0, false, 4
	}
	runs := 6
	totMissing := 0
	for _, c := range charCards() {
		if c.kind() == cardChar && !charUnlocked(p.Album, c.slug) && c.trophyID == "" && !isKidSlug(c.slug) {
			totMissing++
		}
	}
	t.Logf("missing cards (non-kid, non-trophy): %d", totMissing)
	sumF, sumN, sumNP, n := 0, 0, 0, 0 // sumNP: new faces with 3-4 kills already (one or two from winning)
	for idx := 0; idx < campaignN; idx++ {
		lf, ln := 0, 0
		for r := 0; r < runs; r++ {
			g.rng = rand.New(rand.NewSource(int64(idx*100 + r + 1)))
			g.loadLevel(idx)
			seen, news, seenNP := map[string]bool{}, map[string]bool{}, map[string]bool{}
			for _, gu := range g.guests {
				if gu == nil || gu.cs == nil || gu.cs.Spec == nil || gu.gone {
					continue
				}
				s := gu.cs.Spec.Name
				if s == "" || albumKeyOf(s) == "" || famPrioException(s) {
					continue
				}
				seen[s] = true
				if !charUnlocked(g.progress.Album, s) {
					news[s] = true
					if g.progress.CharKills[albumKeyOf(s)] >= 3 && !seenNP[s] {
						seenNP[s] = true
						sumNP++
					}
				}
			}
			lf += len(seen)
			ln += len(news)
			sumF += len(seen)
			sumN += len(news)
			n++
			if g.guestLive() > g.guestCap() {
				t.Errorf("level %d over the cap: %d > %d", idx, g.guestLive(), g.guestCap())
			}
		}
		t.Logf("level %2d %-22s famous/party %.1f  new/party %.1f  guests %d (cap %d)", idx, g.lvl.Def.Name, float64(lf)/float64(runs), float64(ln)/float64(runs), g.guestLive(), g.guestCap())
	}
	t.Logf("TOTAL: %.1f famous per party, %.1f NEW per party (%.0f%%), %.1f of them with 3-4 kills", float64(sumF)/float64(n), float64(sumN)/float64(n), 100*float64(sumN)/float64(sumF), float64(sumNP)/float64(n))
}
