package game

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// The DISCOTECA and the CINE are retired (campaign_retired.go): kept in the list for the saves, never played.
func TestRetiredPartiesKeptButNotPlayed(t *testing.T) {
	_ = layerGame(t, false) // levelDefs and campaignN built
	club, cine, d70 := campaignIdx("disco"), campaignIdx("cinema"), campaignIdx("disco70")
	if club != 10 || cine != 14 || campaignLevels[club].kind != "club" || campaignLevels[cine].kind != "cinema" {
		t.Fatalf("the retired parties moved: club %d, cinema %d (their index is their save key)", club, cine)
	}
	if !campaignRetired(club) || !campaignRetired(cine) || campaignRetired(d70) || !campaignRetired(campaignIdx("funfair")) {
		t.Fatal("DISCOTECA, CINE and (v1.7.0) PARQUE DE ATRACCIONES must be retired, the DISCO SETENTERA must not")
	}
	if len(campaignLevels) != 32 || campaignN != 32 || campaignShown() != 29 || len(retiredParties()) != 3 {
		t.Fatalf("%d entries, %d built, %d shown", len(campaignLevels), campaignN, campaignShown())
	}
	slots := campaignSlots()
	for s, i := range slots {
		if campaignRetired(i) || campaignAtSlot(s) != i || campaignSlotOf(i) != s || campaignNumber(i) != s+1 {
			t.Errorf("slot %d -> party %d inconsistent", s, i)
		}
	}
	if campaignSlotOf(club) != -1 || campaignSlotOf(cine) != -1 || campaignAtSlot(len(slots)) != -1 {
		t.Error("a retired party has a row")
	}
	if levelDefs[slots[len(slots)-1]].Icon != "station" {
		t.Error("the last row is not the space station")
	}
	for s := 0; s+1 < len(slots); s++ { // v1.7.0: the next party is the next row (campaignOrder), never a retired one
		if n := campaignNext(slots[s]); n != slots[s+1] || campaignRetired(n) {
			t.Errorf("after row %d comes %d, want %d", s+1, n, slots[s+1])
		}
	}
	for _, k := range medalLevels() {
		if k == "disco" || k == "cinema" || k == "funfair" {
			t.Errorf("the retired %s still gives a medal", k)
		}
	}
	// not in the random mode either
	for _, d := range levelDefs[campaignN:] {
		if d.Title == "DISCOTECA" || d.Title == "CINE" || d.Title == "PARQUE DE ATRACCIONES" {
			t.Errorf("%s is still in the random mode", d.Title)
		}
	}
	// nor the RETO DE HOY, whatever the date
	for day := 1; day <= 60; day++ {
		dc := dailyPick(fmt.Sprintf("2026-%02d-%02d", 1+day/29, 1+day%28), 28, nil)
		if campaignRetired(dc.level) {
			t.Fatalf("the challenge of day %d is a retired party", day)
		}
	}
}

// Saves: a frontier on a retired party moves to the next one; wins in them are kept (but no longer counted); nothing
// else of the save changes; the migration is idempotent; an old plain JSON save of v1.0.0 loads.
func TestMigrateRev4RetiredParties(t *testing.T) {
	cases := []struct {
		name       string
		json       string
		unlocked   int
		keep       []string
		gone, wins int
	}{
		// v1.0.0 tester copy (b_some.json): 9 parties won, the DISCOTECA was next
		{"club next (v1.0.0)", `{"unlocked":10,"stats":{"distinct":9,"kills":900,"played":77,"won_0":1,"won_1":1,"won_2":1,"won_3":1,"won_4":1,"won_5":1,"won_6":1,"won_7":1,"won_8":1},"trophies":{"first_blood":true},"wallet":4321,"owned":["hat:pirate"],"album":{"elvis":3},"campaignRev":2,"started":1700000000}`,
			12, []string{"won_0", "won_5", "won_7", "won_9"}, 0, 8}, // (rev 5: won_6..won_8 -> won_7..won_9, ALCALÁ opens; v1.7.0: won_8, the funfair, no longer counts)
		{"cinema next (v1.3.0)", `{"unlocked":14,"stats":{"won_0":1,"won_9":1,"won_12":1},"campaignRev":3}`, 17, []string{"won_10", "won_13"}, 0, 2}, // (rev 6: GUADALAJARA opens too)
		{"both won", `{"unlocked":17,"stats":{"won_9":2,"won_13":1,"won_15":1},"medals":{"disco":3,"cinema":2},"campaignRev":3}`, 19, []string{"won_10", "won_14", "won_17"}, 0, 1},
		{"new game", `{"unlocked":1,"campaignRev":3}`, 1, nil, 0, 0},
		{"no stats, rev 0, festival open", `{"unlocked":11}`, 12, nil, 0, 0},
		{"everything", `{"unlocked":26,"stats":{"won_25":1},"campaignRev":3}`, 28, []string{"won_27"}, 0, 1},
	}
	for _, c := range cases {
		dir := t.TempDir()
		path := filepath.Join(dir, "progress.json")
		if err := os.WriteFile(path, []byte(c.json), 0o644); err != nil {
			t.Fatal(err)
		}
		p, found := readProgressFile(path)
		if !found {
			t.Fatalf("%s: the old save does not load", c.name)
		}
		before := cloneProgress(p)
		migrateProgressTo(&p, 6) // (rev 7, v1.7.0, has its own test: campaign_order_test.go)
		if p.CampaignRev != 6 {
			t.Errorf("%s: rev %d", c.name, p.CampaignRev)
		}
		if p.Unlocked != c.unlocked {
			t.Errorf("%s: unlocked %d, want %d", c.name, p.Unlocked, c.unlocked)
		}
		for _, k := range c.keep {
			if p.Stats[k] == 0 || p.Stats[k] != before.Stats[k] && before.CampaignRev >= 5 {
				t.Errorf("%s: %s lost (%d -> %d)", c.name, k, before.Stats[k], p.Stats[k])
			}
		}
		if before.Wallet != p.Wallet || len(before.Album) != len(p.Album) || len(before.Trophies) != len(p.Trophies) ||
			before.Medals["disco"] != p.Medals["disco"] || before.Medals["cinema"] != p.Medals["cinema"] {
			t.Errorf("%s: the migration touched something else", c.name)
		}
		g := &Game{progress: p}
		if n := g.careerLevelsDone(); campaignN == 28 && n != c.wins {
			t.Errorf("%s: %d parties counted as won, want %d (retired ones do not count)", c.name, n, c.wins)
		}
		again := cloneProgress(p)
		migrateProgressTo(&again, 6)
		if again.Unlocked != p.Unlocked || fmt.Sprint(again.Stats) != fmt.Sprint(p.Stats) {
			t.Errorf("%s: not idempotent", c.name)
		}
	}
}

// Winning the party before a retired one opens the party after it; the interludes go by the row in the list.
func TestRetiredSkippedByUnlockAndInterludes(t *testing.T) {
	g := layerGame(t, false)
	prevP, prevIdx, prevFrozen := g.progress, g.levelIdx, progressFrozen
	t.Cleanup(func() { g.progress, g.levelIdx, progressFrozen = prevP, prevIdx, prevFrozen })
	progressFrozen = true
	// (v1.7.0, CampaignRev 7: Unlocked counts rows of the list; the retired parties have no row)
	g.progress = Progress{Unlocked: 4, Stats: map[string]int{}}
	g.levelIdx = campaignIdx("stadium") // row 4, the frontier
	g.unlockNext()
	if g.progress.Unlocked != 5 || !g.partyReached(campaignIdx(huntedIcon)) { // (v1.9.205: ALL AGAINST YOU is row 5)
		t.Errorf("after the stadium: unlocked %d, want 5 (ALL AGAINST YOU)", g.progress.Unlocked)
	}
	if g.campaignMenuSel() != campaignSlotOf(campaignIdx(huntedIcon)) {
		t.Errorf("CONTINUAR puts the cursor on row %d, want ALL AGAINST YOU's %d", g.campaignMenuSel(), campaignSlotOf(campaignIdx(huntedIcon)))
	}
	g.levelIdx = campaignIdx(huntedIcon)
	g.unlockNext()
	if g.progress.Unlocked != 6 || !g.partyReached(campaignIdx("circuit")) {
		t.Errorf("after ALL AGAINST YOU: unlocked %d, want 6 (the circuit)", g.progress.Unlocked)
	}
	gr := campaignSlotOf(campaignIdx("grave")) + 1 // its row (the 70s disco follows it)
	g.progress.Unlocked, g.levelIdx = gr, campaignIdx("grave")
	g.unlockNext()
	if g.progress.Unlocked != gr+1 || !g.partyReached(campaignIdx("disco70")) {
		t.Errorf("after the graveyard: unlocked %d, want %d (the 70s disco)", g.progress.Unlocked, gr+1)
	}
	for _, i := range retiredParties() {
		if g.partyReached(i) {
			t.Errorf("the retired party %d is open", i)
		}
	}
	g.progress.Stats = map[string]int{} // no interlude seen yet
	// (v1.9.207: one after each boss)
	for slot, want := range map[int]int{interCarRow: interCar, interBoatRow: interBoat, interBalloonRow: interBalloon} {
		if k, ok := g.interludeAfter(campaignAtSlot(slot)); !ok || k != want {
			t.Errorf("no interlude after the party of row %d", slot+1)
		}
	}
	for _, i := range retiredParties() {
		if _, ok := g.interludeAfter(i); ok {
			t.Errorf("an interlude after the retired party %d", i)
		}
	}
}
