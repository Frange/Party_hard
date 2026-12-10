package game

import (
	"strings"
	"testing"
)

// the bonus parties never get a VIP zone, forced or not, and TODAY'S CHALLENGE (always with a VIP) never picks one
func TestFix210NoVIPInBonusParties(t *testing.T) {
	g := bossGame(t, false, 0)
	prevForce, prevOff, prevDC := vipForce, vipOff, g.dc
	t.Cleanup(func() { vipForce, vipOff, g.dc = prevForce, prevOff, prevDC })
	vipOff = false
	for _, i := range []int{mazeIdx, wallyIdx, royaleIdx, huntedIdx} {
		def := levelDefs[i]
		for seed := int64(1); seed <= 150; seed++ {
			vipReseed(seed)
			vipForce, g.dc = seed%3 == 0, nil
			if seed%5 == 0 {
				g.dc = &dailyChallenge{vip: vipRegistry()[0].id}
			}
			if id := g.vipRoll(def); id != "" {
				t.Fatalf("%s seed %d: VIP %q", def.Title, seed, id)
			}
		}
		for seed := int64(1); seed <= 30; seed++ {
			vipReseed(seed)
			vipForce, g.dc = true, nil
			g.loadLevel(i)
			if g.lvl.vip != nil {
				t.Fatalf("%s seed %d: a VIP zone was built", def.Title, seed)
			}
			for _, gd := range g.guards {
				if gd.vip != 0 {
					t.Fatalf("%s seed %d: a VIP guard", def.Title, seed)
				}
			}
		}
	}
	vipReseed(0)
	for d := 0; d < 365; d++ {
		c := dailyPick("2027-"+itoa(d), len(campaignSlots()), nil)
		if vipBanned(levelDefs[c.level]) {
			t.Fatalf("day %d: the challenge is the bonus party %s", d, levelDefs[c.level].Title)
		}
	}
}

// the first card of Murrey names the boss who won, in both languages
func TestFix210MurreyNamesTheBoss(t *testing.T) {
	g := bossGame(t, false, 0)
	snapshotLang(t)
	want := map[string]string{bossBcnID: "TRENCADÍS", bossSkiID: "CELLISCA", bossTrainID: "EXPRESO", bossSpaceID: "SUPERNOVA"}
	for id, name := range want {
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			g.bossRun.id, g.bossRun.murreys, g.bossRun.lastAtk, g.bossRun.defeats = id, 1, -1, 5
			s := g.bossTauntText()
			if !strings.Contains(s, name) || strings.Contains(s, "neón") || strings.Contains(s, "neon glasses") {
				t.Errorf("%s %s: %q", id, lang, s)
			}
		}
	}
	for _, d := range bossDefs {
		if bossFirstTaunt[d.id][0] == "" || bossFirstTaunt[d.id][1] == "" {
			t.Errorf("boss %s without its card", d.id)
		}
	}
}
