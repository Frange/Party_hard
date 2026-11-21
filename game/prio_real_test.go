package game

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// prioRealLoad: the owner's save COPY (PRIO_SAVE=path) loaded in memory; never the real file.
func prioRealLoad(t *testing.T, g *Game) {
	t.Helper()
	path := os.Getenv("PRIO_SAVE")
	if path == "" {
		t.Skip("PRIO_SAVE not set")
	}
	if strings.HasSuffix(path, "assets/progress.json") {
		t.Fatal("never the real save")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := decodeProgress(data, true)
	if err != nil {
		t.Fatal(err)
	}
	if !progressFrozen {
		t.Fatal("progress must be frozen")
	}
	g.progress = p
	g.syncShop()
}

func TestPrioRealReport(t *testing.T) {
	g := peLoad(t, 0, false)
	prioRealLoad(t, g)
	p := g.progress
	t.Logf("unlocked=%d wallet=%d owned=%d trophies=%d killsmap=%d album=%d", p.Unlocked, p.Wallet, len(p.Owned), len(p.Trophies), len(p.CharKills), len(p.Album))
	for _, c := range killerCards() {
		if !g.albumUnlocked(c) {
			t.Logf("KILLER MISSING %s trophy=%q bits=%d got=%v allowed=%v", c.key, c.trophyID, g.albumBits(c), g.killerGot(strings.TrimPrefix(c.key, "killer:")), killerAllowed(strings.TrimPrefix(c.key, "killer:")))
		}
	}
	t.Logf("killerMissing()=%d", g.killerMissing())
	var miss []string
	cats := map[string]int{}
	for _, c := range charCards() {
		if !g.albumUnlocked(c) {
			miss = append(miss, c.slug)
			cats[c.trophyID]++
		}
	}
	sort.Strings(miss)
	t.Logf("CHARS missing %d of %d; famousMissing=%d", len(miss), len(charCards()), func() int {
		n := 0
		for _, s := range miss {
			if famousMissing(p.Album, s) {
				n++
			}
		}
		return n
	}())
	for _, s := range miss {
		t.Logf("  %s key=%s kills=%d famMissing=%v shop=%v", s, albumKeyOf(s), p.CharKills[albumKeyOf(s)], famousMissing(p.Album, s), false)
	}
	t.Logf("trophy-owned by id: %v", cats)
}

// prioRealGame: the shared game rebuilt over a TEMP copy of assets/ (sprites included, the owner's save copy as its
// progress.json), nothing touches the real folder. Returns the game with the real asset files (as the shipped game runs).
func prioRealGame(t *testing.T) *Game {
	t.Helper()
	src := os.Getenv("PRIO_SAVE")
	if src == "" {
		t.Skip("PRIO_SAVE not set")
	}
	wd, _ := os.Getwd()
	tmp := t.TempDir()
	if out, err := exec.Command("cp", "-R", filepath.Join(wd, "assets"), tmp).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	os.Remove(filepath.Join(tmp, "assets", "progress.json.bak"))
	data, _ := os.ReadFile(src)
	if err := os.WriteFile(filepath.Join(tmp, "assets", "progress.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	oldNo, oldFr := noAssets, progressFrozen
	t.Cleanup(func() { noAssets, progressFrozen = oldNo, oldFr; os.Chdir(wd) })
	os.Chdir(tmp)
	noAssets, progressFrozen = false, true
	snapshotLang(t)
	loadLanguages()
	return newGame(true)
}

func prioN() int {
	n := 300
	if v := os.Getenv("PRIO_N"); v != "" {
		fmt.Sscanf(v, "%d", &n)
	}
	return n
}

// TestPrioRealFamousMeasure: per campaign level (1P), over the owner's save copy and the real asset files, how many of the
// pending famous faces are in the party at its start (before = charVisitorsScale off, after = on).
func TestPrioRealFamousMeasure(t *testing.T) {
	g := prioRealGame(t)
	n := prioN()
	pinDice(t, 1)
	missing := map[string]bool{}
	for _, c := range charCards() {
		if !g.albumUnlocked(c) && !famPrioException(c.slug) {
			missing[c.slug] = true
		}
	}
	t.Logf("pending famous: %d, assets killers: %d, N=%d per level", len(missing), len(g.as.killerCS), n)
	twoPlayerMode, dbgTwoPlayers = false, false
	prev := charVisitorsScale
	t.Cleanup(func() { charVisitorsScale = prev })
	for _, mode := range []bool{false, true} {
		charVisitorsScale = mode
		var tot, totAny float64
		lv, maxG := 0, 0
		for _, idx := range campaignRowsForPrio() {
			any, sum, guests := 0, 0, 0
			for r := 0; r < n; r++ {
				g.rng = rand.New(rand.NewSource(int64(idx)*100003 + int64(r)*7 + 11))
				g.loadLevel(idx)
				c := 0
				for _, gu := range g.guests {
					if gu != nil && gu.cs != nil && gu.cs.Spec != nil && missing[gu.cs.Spec.Name] {
						c++
					}
				}
				guests += len(g.guests)
				maxG = maxI(maxG, len(g.guests))
				sum += c
				if c > 0 {
					any++
				}
			}
			if os.Getenv("PRIO_V") != "" {
				t.Logf("  [scale=%v] level %2d %-12s: %5.1f%% with >=1 pending, mean pending/party %.2f, guests %.1f", mode, idx, g.lvl.Def.Icon, 100*float64(any)/float64(n), float64(sum)/float64(n), float64(guests)/float64(n))
			}
			tot += float64(sum) / float64(n)
			totAny += float64(any) / float64(n)
			lv++
		}
		t.Logf("scale=%v ALL LEVELS: %.1f%% of parties with >=1 pending, mean %.2f pending per party (of %d), max guests at start %d", mode, 100*totAny/float64(lv), tot/float64(lv), len(missing), maxG)
	}
}

func campaignRowsForPrio() []int {
	var out []int
	for s := 0; s < campaignShown(); s++ {
		out = append(out, campaignAtSlot(s))
	}
	return out
}

func TestPrioRealSources(t *testing.T) {
	g := prioRealGame(t)
	in := map[string]string{}
	for _, s := range specialPoolShuffled() {
		in[s] += "pool "
	}
	for _, gr := range starGroups {
		for _, s := range gr {
			in[s] += "group "
		}
	}
	for _, s := range charCatalogSlugs {
		in[s] += "catalog "
	}
	shop := map[string]bool{}
	for _, ca := range g.store.Chars["special_people"] {
		if ca.Meta.ShopOnly {
			shop[ca.Meta.Name] = true
		}
	}
	cnt := map[string]int{}
	for _, c := range charCards() {
		if g.albumUnlocked(c) || famPrioException(c.slug) {
			continue
		}
		k := in[c.slug]
		if shop[c.slug] {
			k += "SHOPONLY"
		}
		cnt[k]++
		t.Logf("%s: [%s]", c.slug, k)
	}
	t.Logf("by source: %v", cnt)
	t.Logf("cap: goalMax=%d totalCap=%d", g.goalMax(), g.totalCap())
}

func TestPrioRealCompleteness(t *testing.T) {
	g := prioRealGame(t)
	g.trophyDirty = false
	for _, p := range g.complParts() {
		t.Logf("PART %-14s %d / %d", p.many, p.got, p.all)
	}
	t.Logf("percent=%d wallet=%d", complPercent(g.complParts()), g.progress.Wallet)
	for _, i := range campaignSlots() {
		if g.progress.Stats["won_"+fmt.Sprint(i)] == 0 {
			t.Logf("LEVEL NOT WON idx=%d icon=%s", i, campaignLevels[i].icon)
		}
	}
	for _, tt := range trophyList {
		if !g.trophyDone(tt) {
			t.Logf("TROPHY MISSING %-12s %-28q secret=%v stat=%s %d/%d  reward=%s | %s", tt.id, tt.name, secretTrophy[tt.id], tt.stat, progressStat(&g.progress, tt.stat), tt.need, tt.reward.id, tt.how)
		}
	}
	for _, c := range albumCards() {
		if (c.kind() == cardVIP || c.kind() == cardCop) && !g.albumUnlocked(c) {
			t.Logf("CARD MISSING kind=%d %s (%s)", c.kind(), c.key, c.lockedHint())
		}
	}
	for tab, list := range shopCatalog {
		for _, it := range list {
			if shopBuyable(it) && !ownedID(it.id) {
				t.Logf("SHOP MISSING tab=%d %s price=%d", tab, it.id, it.price)
			}
		}
	}
}

func TestPrioRealTrophyKillers(t *testing.T) {
	g := prioRealGame(t)
	p := g.progress
	for _, k := range killerTrophy {
		t.Logf("%s trophy=%s done=%v stat=%d owned=%v killerGot=%v album=%d", k.slug, k.trophy, p.Trophies[k.trophy], p.Stats["minex"], ownedID("killer:"+k.slug), g.killerGot(k.slug), p.Album["killer:"+k.slug])
	}
	for _, id := range p.Owned {
		if strings.HasPrefix(id, "killer:tr") {
			t.Logf("owned: %s", id)
		}
	}
	for _, tt := range trophyList {
		if tt.id == "s_mine" {
			t.Logf("s_mine in list; done=%v", g.trophyDone(tt))
		}
	}
	t.Logf("trophies saved=%d list=%d", len(p.Trophies), len(trophyList))
}

// TestPrioRealKillerMeasure: parties in a row over the owner's save (as it was: El Rey Calavera pending, reward not given):
// how often a killer comes and which, with the plan of killerreg.go, the 2:30 guarantee and the extras (killermulti.go).
func TestPrioRealKillerMeasure(t *testing.T) {
	g := prioRealGame(t)
	pinDice(t, 2)
	var keep []string
	for _, id := range g.progress.Owned { // the save as the owner had it: the reward of "Mina perfecta" never given
		if id != "killer:tr_k_rey_calavera" {
			keep = append(keep, id)
		}
	}
	g.progress.Owned = keep
	g.syncShop()
	if g.killerGot("tr_k_rey_calavera") {
		t.Fatal("Skull King should be pending here")
	}
	m := prioN() * 10
	prevOn := killerTrophyHuntOn
	t.Cleanup(func() { killerTrophyHuntOn = prevOn; killerRng, killerXRng = nil, nil })
	for _, on := range []bool{false, true} {
		killerTrophyHuntOn = on
		killerRng = rand.New(rand.NewSource(99))
		killerXRng = rand.New(rand.NewSource(98))
		g.rng = rand.New(rand.NewSource(5))
		g.progress.KillerWait = 0
		killerLastCame = false
		g.kp = killerPlan{}
		withKiller, total, rey := 0, 0, 0
		seen := map[string]int{}
		for p := 0; p < m; p++ {
			g.killerLevelReset()
			var names []string
			pity := !g.kp.planned // the party drags on past 2:30: the guarantee sends one
			if g.kp.planned || pity {
				g.kp.xNames = [6]string{}
				pull := func() {
					_, _, nm := g.pickKiller()
					g.kp.xNames[len(names)] = nm
					names = append(names, nm)
				}
				pull()
				if killerXDice().Float64() < killerTwoChance {
					pull()
					if killerXDice().Float64() < killerThreeChance/killerTwoChance {
						pull()
					}
				}
			}
			g.kp.spawned = len(names)
			g.kp.played = true
			if len(names) > 0 {
				withKiller++
			}
			for _, nm := range names {
				total++
				seen[nm]++
				if nm == "tr_k_rey_calavera" {
					rey++
				}
			}
		}
		t.Logf("huntOn=%v: %d parties, %.1f%% with a killer (pity counted as always reached), %d killers, Rey Calavera came %d times (%.1f%% of killers), %d different killers", on, m, 100*float64(withKiller)/float64(m), total, rey, 100*float64(rey)/float64(maxI(total, 1)), len(seen))
	}
}

// TestPrioRealStartAndSim (v1.9.1, over the save COPY): the repair on load (killers/characters pending), and a simulation of how
// many parties it takes to win every pending character. Each party is a real loadLevel of a random campaign row; the player
// kills every pending face present with probability PRIO_KILLP (default 1 = the best case). Compared with the old need of 5
// (own counting from the same starting kills; the game's weight cap per kill is the only thing that stays at the new value).
func TestPrioRealStartAndSim(t *testing.T) {
	g := prioRealGame(t)
	pinDice(t, 1)
	twoPlayerMode, dbgTwoPlayers = false, false
	// newGame already ran the repair: the pending list of the OLD rule (5 kills) is the pending ones plus the faces with
	// 3 or 4 kills that the repair has just won (a won one has either 5+ kills or a card won without kills)
	var pendOld []string
	oldAlbum := map[string]int{}
	for k, v := range g.progress.Album {
		oldAlbum[k] = v
	}
	for _, c := range charCards() {
		if famPrioException(c.slug) {
			continue
		}
		n := g.progress.CharKills[albumKeyOf(c.slug)]
		if !g.albumUnlocked(c) || (c.trophyID == "" && n >= 3 && n < 5) {
			pendOld = append(pendOld, c.slug)
			if g.albumUnlocked(c) {
				oldAlbum[albumKeyOf(c.slug)] = albumSeen | albumElim
			}
		}
	}
	startAlbum := oldAlbum
	t.Logf("SAVE with the old rule (5 kills): pending characters %d", len(pendOld))
	g.trophyDirty = true
	g.checkTrophies() // what newGame does on start: repairTrophyRewards (+ charKillsPromote)
	got, all := 0, 0
	for _, c := range killerCards() {
		all++
		if g.albumUnlocked(c) {
			got++
		}
	}
	t.Logf("START killers won %d/%d", got, all)
	var pend []string
	for _, c := range charCards() {
		if !g.albumUnlocked(c) && !famPrioException(c.slug) {
			pend = append(pend, c.slug)
		}
	}
	t.Logf("START pending characters: %d of %d", len(pend), len(charCards()))
	pend = pendOld
	base := map[string]int{}
	for _, s := range pend {
		base[albumKeyOf(s)] = g.progress.CharKills[albumKeyOf(s)]
	}
	killP := 1.0
	if v := os.Getenv("PRIO_KILLP"); v != "" {
		fmt.Sscanf(v, "%g", &killP)
	}
	runs := 6
	if v := os.Getenv("PRIO_RUNS"); v != "" {
		fmt.Sscanf(v, "%d", &runs)
	}
	rows := campaignRowsForPrio()
	for _, need := range []int{5, 3} {
		tot, worst := 0, 0
		for run := 0; run < runs; run++ {
			kills := map[string]int{}
			for k, v := range base {
				kills[k] = v
			}
			g.progress.Album = map[string]int{}
			for k, v := range startAlbum {
				g.progress.Album[k] = v
			}
			g.progress.CharKills = map[string]int{}
			left := map[string]bool{}
			for _, s := range pend {
				k := albumKeyOf(s)
				g.progress.Album[k] = startAlbum[k]
				delete(shopOwned, "skin:"+k) // the repair of the load had marked the promoted ones as owned
				if kills[k] >= need {
					g.progress.Album[k] |= albumSeen | albumElim | albumKilled
				} else {
					left[s] = true
				}
				g.progress.CharKills[k] = kills[k]
			}
			dice := rand.New(rand.NewSource(int64(need*1000 + run)))
			parties := 0
			for len(left) > 0 && parties < 400 {
				parties++
				g.rng = rand.New(rand.NewSource(int64(need)*7919 + int64(run)*104729 + int64(parties)))
				g.loadLevel(rows[dice.Intn(len(rows))])
				seen := map[string]bool{}
				for _, gu := range g.guests {
					if gu != nil && gu.cs != nil && gu.cs.Spec != nil && left[gu.cs.Spec.Name] && !seen[gu.cs.Spec.Name] && dice.Float64() < killP {
						seen[gu.cs.Spec.Name] = true
					}
				}
				for s := range seen {
					k := albumKeyOf(s)
					g.progress.CharKills[k]++
					g.progress.Album[k] |= albumSeen | albumElim
					if g.progress.CharKills[k] >= need {
						g.progress.Album[k] |= albumKilled
						shopOwned["skin:"+k] = true
						delete(left, s)
					}
				}
			}
			tot += parties
			worst = maxI(worst, parties)
		}
		t.Logf("SIM need=%d killP=%.2f: parties to win all %d pending: mean %.1f, worst %d (%d runs)", need, killP, len(pend), float64(tot)/float64(runs), worst, runs)
	}
}
