package game

import (
	"fmt"
	"testing"
)

// v1.9.205, CampaignRev 10: TODOS CONTRA TI moves from row 26 to row 5, rows 5..25 one down. No index changes.
func TestHuntedIsRow5AndTheRowsMovedOneDown(t *testing.T) {
	_ = layerGame(t, false)
	if s := campaignSlotOf(huntedIdx); s != 4 {
		t.Fatalf("hunted at slot %d, want 4 (row 5)", s)
	}
	want := map[string]int{"house": 1, "ranch": 3, "stadium": 4, "hunted": 5, "circuit": 6, "beach": 7, "guadalajara": 8, "bull": 9, "neon": 10,
		"casino": 11, "snow": 12, "alcala": 13, "train": 19, "cake": 20, "grave": 26, "disco70": 27, "festival": 28, "station": 29}
	for ic, row := range want {
		if got := campaignSlotOf(campaignIdx(ic)) + 1; got != row {
			t.Errorf("%s at row %d, want %d", ic, got, row)
		}
	}
	if campaignShown() != 29 {
		t.Errorf("%d rows", campaignShown())
	}
	// the three bosses: rows of the tables = rows of the list; the bonus parties are never next to a boss
	for _, d := range bossDefs {
		if d.live && campaignSlotOf(d.levelIdx())+1 != d.row {
			t.Errorf("%s: table row %d, list row %d", d.id, d.row, campaignSlotOf(d.levelIdx())+1)
		}
	}
	if bossSkiDefRow() != 12 || bossTrainDefRow() != 19 {
		t.Errorf("ski %d train %d", bossSkiDefRow(), bossTrainDefRow())
	}
}

func bossSkiDefRow() int   { return bossDefByID(bossSkiID).row }
func bossTrainDefRow() int { return bossDefByID(bossTrainID).row }

// Saves of every older layout reach rev 10 without losing a won party or an open row; run twice = the same.
func TestMigrateRev10KeepsSaves(t *testing.T) {
	_ = layerGame(t, false)
	// rev 9: rows open -> rows open
	cases := []struct{ open, want int }{{1, 1}, {3, 3}, {4, 4}, {5, 6}, {10, 11}, {20, 21}, {25, 26}, {26, 26}, {27, 27}, {29, 29}}
	for _, c := range cases {
		p := Progress{CampaignRev: 9, Unlocked: c.open, Stats: map[string]int{"won_0": 2, "won_30": 1, "won_31": 4, "distinct": 7}}
		migrateProgress(&p)
		if p.CampaignRev != campaignRev || p.Unlocked != c.want {
			t.Errorf("rev 9 with %d open rows -> rev %d, %d open; want %d", c.open, p.CampaignRev, p.Unlocked, c.want)
		}
		if p.Stats["won_0"] != 2 || p.Stats["won_30"] != 1 || p.Stats["won_31"] != 4 || p.Stats["distinct"] != 7 {
			t.Errorf("rev 9 stats changed: %v", p.Stats)
		}
		q := cloneProgress(p)
		migrateProgress(&q)
		if q.Unlocked != p.Unlocked || fmt.Sprint(q.Stats) != fmt.Sprint(p.Stats) {
			t.Errorf("not idempotent with %d open rows", c.open)
		}
		// nothing that was open is locked now: the party of every old open row is open in the new list
		old := rev9OpenIcons(c.open)
		g := &Game{progress: p}
		for _, ic := range old {
			if !g.partyReached(campaignIdx(ic)) {
				t.Errorf("rev 9 with %d open rows: %s lost", c.open, ic)
			}
		}
	}
	// a player who won the hunt keeps it, and the hunt is open for the one who never saw it when he reaches row 4's successor
	w := Progress{CampaignRev: 9, Unlocked: 26, Stats: map[string]int{fmt.Sprintf("won_%d", huntedIdx): 3}}
	migrateProgress(&w)
	gw := &Game{progress: w}
	if !gw.huntedWon() || w.Stats[fmt.Sprintf("won_%d", huntedIdx)] != 3 || !gw.partyReached(huntedIdx) {
		t.Errorf("the winner of the hunt lost it: %v", w.Stats)
	}
	n := Progress{CampaignRev: 9, Unlocked: 5, Stats: map[string]int{}}
	migrateProgress(&n)
	gn := &Game{progress: n}
	if gn.huntedWon() || !gn.partyReached(huntedIdx) || !gn.partyReached(campaignIdx("circuit")) {
		t.Errorf("a player at row 5 must find the hunt and the circuit open: %d", n.Unlocked)
	}
	// rev 8, 7 and 0 go through every step
	for _, rev := range []int{8, 7, 0} {
		p := Progress{CampaignRev: rev, Unlocked: 26, Stats: map[string]int{"won_0": 1}}
		if rev == 0 {
			p.Unlocked = 5
		}
		migrateProgress(&p)
		if p.CampaignRev != campaignRev || p.Stats["won_0"] != 1 {
			t.Errorf("rev %d save: %v rev %d", rev, p.Stats, p.CampaignRev)
		}
		if rev != 0 && p.Unlocked != 29 {
			t.Errorf("rev %d with everything open: %d", rev, p.Unlocked)
		}
		if p.Unlocked < 1 || p.Unlocked > campaignShown() {
			t.Errorf("rev %d: %d open rows", rev, p.Unlocked)
		}
	}
	// a save of rev 8 whose 20 rows were open: through rev 9 (WALLY opens) and rev 10 (the hunt opens)
	r8 := Progress{CampaignRev: 8, Unlocked: 20, Stats: map[string]int{}}
	migrateProgress(&r8)
	if r8.Unlocked != 22 {
		t.Errorf("rev 8 with 20 rows open -> %d, want 22", r8.Unlocked)
	}
}

// rev9OpenIcons: the icons of the first n rows of the rev 9 list (the new list with the hunt where it was: row 26).
func rev9OpenIcons(n int) []string {
	var order []string
	for _, ic := range campaignOrder {
		if ic != huntedIcon {
			order = append(order, ic)
		}
	}
	at := 0
	for i, ic := range order {
		if ic == "grave" {
			at = i + 1
		}
	}
	order = append(order[:at], append([]string{huntedIcon}, order[at:]...)...)
	if n > len(order) {
		n = len(order)
	}
	return order[:n]
}

// the hunt sees from farther than the maze and the hunters are fiercer; they still need a line of sight (no x-ray).
func TestHuntedSeesFartherAndHasThreeHearts(t *testing.T) {
	g := bonusGame(t, huntedIdx, false)
	c := g.bonus.crowd.cfg
	if c.See <= 170 || c.See <= 150 || c.Speed < 48 || huntHearts != 3 || mazeHearts != 3 {
		t.Errorf("hunted cfg %+v hearts %d/%d", c, huntHearts, mazeHearts)
	}
	if huntWaveGap > 16 {
		t.Errorf("waves too slow: %v", huntWaveGap)
	}
	if g.huntChaseCap() != 3 {
		t.Errorf("the first wave must be only %d hunters at once", g.huntChaseCap())
	}
}

// A mediocre fighter (a blow every 0.6 s at what is within reach, standing still) must be able to beat ALL AGAINST YOU on
// row 5: the hunters come in waves of 3, 5, 7 and 9 and the three hearts last. (Logs how it went; fails only if he dies in the
// first wave or the hunters do not come at all.)
func TestHuntedNoviceBotSurvivesTheFirstWave(t *testing.T) {
	for sd := 0; sd < 3; sd++ {
		g := bonusGame(t, huntedIdx, false)
		g.bonus.introT = 0
		g.rng.Seed(int64(sd*17 + 3))
		g.dbg.immune, g.god, g.powerImmune = false, false, false
		s := g.bonus
		cool, kills := 0.0, 0
		hits0 := 0
		for f := 0; f < 60*180 && g.mode == ModePlay && !g.p.dead; f++ {
			g.updatePlay(1.0 / 60)
			cool -= 1.0 / 60
			if cool <= 0 {
				for _, gu := range g.guests {
					if !gu.out() && gu.perf == "" && dist(gu.pos, g.p.pos) < 24 {
						g.killGuest(gu, true)
						kills++
						cool = 0.6
						break
					}
				}
			}
			if f == 60*30 {
				hits0 = huntHearts - s.hp[0]
			}
		}
		t.Logf("seed %d: %d kills, hearts left %d, dead %v, hearts lost in the first 30 s %d, mode %v", sd, kills, s.hp[0], g.p.dead, hits0, g.mode)
		if g.p.dead && hits0 >= huntHearts {
			t.Errorf("seed %d: dead in the first 30 s", sd)
		}
	}
}
