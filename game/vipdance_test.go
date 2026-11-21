package game

import "testing"

// Dancing with the VIPs (vipdance.go): needs 2.5 s of dancing next to each, inside the zone; two different VIPs give
// the trophy stat "vipfriend" (same save key as before); the tip with E no longer counts; a far or non-dancing player
// gets nothing; every VIP counts once.
func TestVIPDanceFriendTrophy(t *testing.T) {
	snapshotGlobals(t)
	snapshotLang(t)
	g := vipGame(t, parisTitle, false)
	pinSession(t, g, 3)
	pinDice(t, 3)
	bosses := vipStaff(g, vipBoss)
	if len(bosses) < 1 {
		t.Fatal("no VIP boss in the zone")
	}
	stat := func() int { return g.progress.Stats["vipfriend"] }
	p := g.p
	a := bosses[0]
	// the E tip alone never gives the trophy
	p.pos = Vec{a.pos.X + 10, a.pos.Y}
	g.vipInteract(p)
	if stat() != 0 {
		t.Fatal("the tip with E must not count for the trophy")
	}
	// not dancing: nothing
	p.danceT = 0
	for i := 0; i < 100; i++ {
		g.vipDanceTick(0.1)
	}
	if a.vipDanceT != 0 {
		t.Error("standing still next to a VIP is not dancing")
	}
	// dancing far away: nothing
	p.danceT, p.pos = 4.5, Vec{a.pos.X + 200, a.pos.Y}
	g.vipDanceTick(1)
	if a.vipDanceT != 0 {
		t.Error("too far")
	}
	// the first VIP: 2.5 s next to him
	p.pos = Vec{a.pos.X + 20, a.pos.Y}
	if !g.vipInZone(p.pos) {
		t.Skip("the spot next to the VIP is outside the zone in this layout")
	}
	pts := g.points
	for i := 0; i < 26; i++ {
		g.vipDanceTick(0.1)
	}
	if a.vipDanceT >= 0 || g.points-pts != vipDancePay {
		t.Errorf("first VIP: danceT %.2f, points +%d", a.vipDanceT, g.points-pts)
	}
	if stat() != 1 {
		t.Errorf("a VIP won over: stat vipfriend = %d, want 1", stat())
	}
	for i := 0; i < 50; i++ { // he never pays twice
		g.vipDanceTick(0.1)
	}
	if g.points-pts != vipDancePay {
		t.Errorf("paid again: +%d", g.points-pts)
	}
	// a dead VIP does not dance
	if !vipDanceable(&Guard{vipGuard: vipGuard{vip: vipBoss}}) {
		t.Error("a live VIP who has not danced is danceable")
	}
	if vipDanceable(&Guard{vipGuard: vipGuard{vip: vipBoss, vipDanceT: -1}}) {
		t.Error("one who danced is not")
	}
}

// the trophy keeps its save key and its texts say dance, in both languages; the hint is vague then sharp.
func TestVIPFriendTrophyTexts(t *testing.T) {
	snapshotLang(t)
	found := false
	for _, a := range trophyList {
		if a.id == "s_vipfriend" {
			found = true
			if a.stat != "vipfriend" || a.need != 1 || a.how != "Baila en la zona VIP junto a un VIP hasta ganártelo." {
				t.Errorf("stat %q need %d how %q", a.stat, a.need, a.how)
			}
		}
	}
	if !found {
		t.Fatal("s_vipfriend is gone")
	}
	h := secretHints["s_vipfriend"]
	for i, s := range h {
		if s == "" {
			t.Errorf("hint %d empty", i)
		}
	}
	uiLang = "en"
	if tr("Baila en la zona VIP junto a un VIP hasta ganártelo.") == "Baila en la zona VIP junto a un VIP hasta ganártelo." {
		t.Error("the description has no English")
	}
}

// Regression: the player danced with the only VIP of a zone (counter 1/9..9/9, "Has bailado con un VIP") and the trophy
// never came because it wanted 2 different VIPs while many zones hold a single one. The trophy must be reachable in
// every VIP level: dancing with every VIP the zone has (up to vipDanceWant) gives vipfriend exactly once.
func TestVIPDanceFriendEveryZone(t *testing.T) {
	snapshotGlobals(t)
	snapshotLang(t)
	n := 0
	for _, e := range campaignLevels {
		title := e.title
		if e.kind == "" || e.retired {
			continue
		}
		d := genNamed(e.kind, e.seed, e.title)
		if d == nil {
			continue
		}
		if pd, _ := vipPlace(d, "king"); pd == nil {
			continue // no room for a zone in this level
		}
		if bankLevel(d) {
			continue
		}
		if _, ok := vipPlan[title]; !ok {
			vipPlan[title] = "king"
			defer delete(vipPlan, title)
		}
		func() {
			g := vipGame(t, title, false)
			pinSession(t, g, 3)
			pinDice(t, 3)
			bosses := vipStaff(g, vipBoss)
			if len(bosses) == 0 {
				return
			}
			n++
			p := g.p
			for _, b := range bosses {
				p.pos = Vec{b.pos.X + 10, b.pos.Y}
				if !g.vipInZone(p.pos) {
					p.pos = b.pos
				}
				p.danceT = 4.5
				for i := 0; i < 30; i++ {
					p.danceT = 4.5
					g.vipDanceTick(0.1)
				}
			}
			if got := g.progress.Stats["vipfriend"]; got != 1 {
				t.Errorf("%s: %d VIP(s) in the zone, all danced, stat vipfriend = %d, want 1", title, len(bosses), got)
			}
		}()
	}
	if n == 0 {
		t.Fatal("no VIP levels checked")
	}
}
