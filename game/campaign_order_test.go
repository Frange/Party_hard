package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v1.7.0 (user, point 16): the PARQUE DE ATRACCIONES leaves the campaign and the list follows a new order: 25 parties,
// the space station the last one, the secret island after it. No party changes its index (its save key).
var wantCampaignOrder = []struct{ icon, title string }{
	{"house", ""}, {"boat", "CRUCERO NOCTURNO"}, {"ranch", barcelonaTitle}, {"stadium", "ESTADIO"},
	{"hunted", huntedTitle}, {"circuit", "CIRCUITO DE NASHCAR"}, {"beach", "MIAMI BEACH"}, {"guadalajara", guadalajaraTitle},
	{"bull", "PLAZA DE TOROS"}, {"neon", bankTitle}, {"casino", vegasTitle}, {"snow", "ESTACIÓN DE ESQUÍ"},
	{"alcala", alcalaTitle}, {"highway", "AUTOPISTA"}, {"italy", "ITALIA"}, {"skate", "SKATE PARK"},
	{"hockey", "PISTA DE HOCKEY"}, {"eiffel", parisTitle}, {"train", "ESTACIÓN DE TREN"}, {"cake", oktoberTitle},
	{"wally", wallyTitle}, {"roof", ""}, {"maze", mazeTitle}, {"pirate", "BARCO PIRATA"}, {"royale", royaleTitle}, {"grave", "CEMENTERIO"}, {"disco70", "DISCO SETENTERA"},
	{"festival", comisariaTitle}, {"station", "ESTACIÓN ESPACIAL"},
}

func TestCampaignOrderExact(t *testing.T) {
	_ = layerGame(t, false)
	slots := campaignSlots()
	if len(slots) != 29 || campaignShown() != 29 || len(wantCampaignOrder) != 29 {
		t.Fatalf("%d rows (shown %d), want 29", len(slots), campaignShown())
	}
	for s, w := range wantCampaignOrder {
		i := campaignAtSlot(s)
		if i < 0 || campaignLevels[i].icon != w.icon {
			t.Fatalf("row %d: party %d, want icon %s", s+1, i, w.icon)
		}
		if w.title != "" && levelDefs[i].Title != w.title {
			t.Errorf("row %d: %q, want %q", s+1, levelDefs[i].Title, w.title)
		}
		if campaignSlotOf(i) != s || campaignNumber(i) != s+1 {
			t.Errorf("row %d: slotOf %d number %d", s+1, campaignSlotOf(i), campaignNumber(i))
		}
		if s+1 < len(slots) && campaignNext(i) != slots[s+1] {
			t.Errorf("after row %d comes party %d, want %d", s+1, campaignNext(i), slots[s+1])
		}
	}
	if !strings.Contains(strings.ToUpper(levelDefs[slots[0]].Title), "HOUSE") {
		t.Errorf("row 1 is %q", levelDefs[slots[0]].Title)
	}
	st := slots[len(slots)-1]
	if campaignLevels[st].icon != "station" || st != len(campaignLevels)-1 || campaignNext(st) != campaignLen() {
		t.Error("the space station is not the last row / the last index")
	}
	// the indices (save keys: won_N, cNN_icon, the numbered mp3, -level N) of rev 6 did not move
	for i, ic := range rev6Icons {
		if i >= mazeIdx { // (rev 8: the LABERINTONTO took index 27, the station is 28 now: its won_N moved with migrateRev8)
			continue
		}
		if campaignLevels[i].icon != ic {
			t.Errorf("index %d is %s, it was %s (a save key moved)", i, campaignLevels[i].icon, ic)
		}
		if campaignKey(i) == "" || !strings.HasSuffix(campaignKey(i), "_"+ic) {
			t.Errorf("editor key of %d: %q", i, campaignKey(i))
		}
	}
	// the list of rev 7 is the current one without the LABERINTONTO (rev 8 inserted it: migrateRev8)
	var without []string
	for _, ic := range campaignOrder {
		if !isBonusIcon(ic) {
			without = append(without, ic)
		}
	}
	if len(without) != len(rev7Order) {
		t.Fatal("campaignOrder and rev7Order differ")
	}
	for k := range without {
		if without[k] != rev7Order[k] {
			t.Fatalf("campaignOrder[%d] %s, rev7Order %s: a new order needs its own migration step", k, without[k], rev7Order[k])
		}
	}
}

// Nothing of the PARQUE DE ATRACCIONES is played: not a row, not a medal, not the random mode, not the challenge.
func TestCampaignHasNoFunfair(t *testing.T) {
	g := layerGame(t, false)
	ff := campaignIdx("funfair")
	if ff != 8 || !campaignRetired(ff) || campaignSlotOf(ff) != -1 {
		t.Fatalf("funfair index %d retired %v slot %d", ff, campaignRetired(ff), campaignSlotOf(ff))
	}
	for _, i := range campaignSlots() {
		if campaignLevels[i].icon == "funfair" || levelDefs[i].Title == "PARQUE DE ATRACCIONES" {
			t.Fatal("the funfair has a row")
		}
	}
	for _, k := range medalLevels() {
		if k == "funfair" {
			t.Error("the funfair still gives a medal")
		}
		if objectiveFor(k) == nil {
			t.Errorf("party %s has no objective: the all-medals trophy would be impossible", k)
		}
	}
	for _, d := range levelDefs[campaignN:] {
		if d.Title == "PARQUE DE ATRACCIONES" || d.Icon == "funfair" {
			t.Error("the funfair is still in the random mode")
		}
	}
	prev := g.progress
	t.Cleanup(func() { g.progress = prev })
	g.progress = Progress{Unlocked: 99}
	if g.partyReached(ff) {
		t.Error("the funfair can be reached")
	}
	for _, j := range g.randomPool() {
		if levelDefs[j].Title == "PARQUE DE ATRACCIONES" {
			t.Error("the random pool plays the funfair")
		}
	}
	for day := 1; day <= 40; day++ {
		if dc := dailyPick("2026-03-"+itoa(10+day%18), 25, nil); campaignRetired(dc.level) {
			t.Fatal("a retired party is the challenge")
		}
	}
	// a medal won in the funfair stays in the save, is ignored and breaks nothing
	g.progress = Progress{Unlocked: 25, Medals: map[string]int{"funfair": medalGold}, Stats: map[string]int{"won_8": 1}}
	if n := g.careerLevelsDone(); n != 0 {
		t.Errorf("the funfair's win counts: %d", n)
	}
}

// CampaignRev 7: the old index frontier becomes the open rows of the new list; nobody loses a party that was open,
// nothing else of the save changes, idempotent.
func TestMigrateRev7NewOrder(t *testing.T) {
	cases := []struct {
		name     string
		json     string
		unlocked int
		open     []string // icons that must be open afterwards
	}{
		{"new game", `{"unlocked":1,"campaignRev":6}`, 1, []string{"house"}},
		{"miami next", `{"unlocked":2,"stats":{"won_0":1},"campaignRev":6}`, 6, []string{"house", "beach"}},
		{"paris open", `{"unlocked":6,"stats":{"won_0":1,"won_1":1,"won_2":1,"won_3":1,"won_4":1},"campaignRev":6}`, 17,
			[]string{"house", "beach", "neon", "ranch", "bull", "eiffel"}},
		{"funfair next", `{"unlocked":9,"stats":{"won_7":1},"campaignRev":6}`, 17, []string{"boat", "eiffel", "alcala"}},
		{"stadium next (funfair beaten)", `{"unlocked":10,"stats":{"won_8":1},"medals":{"funfair":1},"campaignRev":6}`, 17, []string{"stadium"}},
		{"pirate next", `{"unlocked":27,"campaignRev":6}`, 24, []string{"pirate", "festival", "disco70"}},
		{"everything", `{"unlocked":28,"stats":{"won_27":1},"campaignRev":6}`, 25, []string{"station"}},
		// a v1.0.0 plain JSON save (rev 0, 21 parties) goes through every step
		{"v1.0.0 station open", `{"unlocked":21,"stats":{"won_20":1},"campaignRev":0}`, 25, []string{"station", "pirate"}},
	}
	for _, c := range cases {
		path := filepath.Join(t.TempDir(), "progress.json")
		if err := os.WriteFile(path, []byte(c.json), 0o644); err != nil {
			t.Fatal(err)
		}
		p, found := readProgressFile(path)
		if !found {
			t.Fatalf("%s: does not load", c.name)
		}
		before := cloneProgress(p)
		migrateProgressTo(&p, 7) // this test is the rev-7 step (rev 8 has its own: maze_test.go)
		if p.CampaignRev != 7 || p.Unlocked != c.unlocked {
			t.Errorf("%s: rev %d unlocked %d, want 7 and %d", c.name, p.CampaignRev, p.Unlocked, c.unlocked)
		}
		for _, ic := range c.open { // (the list of this step is rev7Order, without the LABERINTONTO)
			row := -1
			for s, x := range rev7Order {
				if x == ic {
					row = s
				}
			}
			if row < 0 || row >= p.Unlocked {
				t.Errorf("%s: %s is closed", c.name, ic)
			}
		}
		if before.Wallet != p.Wallet || len(before.Medals) != len(p.Medals) || before.Medals["funfair"] != p.Medals["funfair"] {
			t.Errorf("%s: the migration touched something else", c.name)
		}
		if before.CampaignRev == 6 && len(before.Stats)+len(p.Stats) > 0 {
			b1, _ := json.Marshal(before.Stats)
			b2, _ := json.Marshal(p.Stats)
			if string(b1) != string(b2) {
				t.Errorf("%s: the stats changed %s -> %s", c.name, b1, b2)
			}
		}
		again := cloneProgress(p)
		migrateProgressTo(&again, 7)
		if again.Unlocked != p.Unlocked {
			t.Errorf("%s: not idempotent", c.name)
		}
	}
}

// Winning the frontier opens the next ROW of the list; the rocket comes after the COMISARÍA (row 24), right before the
// space station, and only there.
func TestUnlockFollowsNewOrderAndRocket(t *testing.T) {
	g := layerGame(t, false)
	prevP, prevIdx, prevFrozen := g.progress, g.levelIdx, progressFrozen
	t.Cleanup(func() { g.progress, g.levelIdx, progressFrozen = prevP, prevIdx, prevFrozen })
	progressFrozen = true
	g.progress = Progress{Unlocked: 1, Stats: map[string]int{}}
	slots := campaignSlots()
	for s := 0; s < len(slots)-1; s++ {
		g.levelIdx = slots[s]
		g.unlockNext()
		if g.progress.Unlocked != s+2 || !g.partyReached(slots[s+1]) {
			t.Fatalf("after row %d: unlocked %d", s+1, g.progress.Unlocked)
		}
		if g.campaignMenuSel() != s+1 {
			t.Errorf("CONTINUAR on row %d, want %d", g.campaignMenuSel()+1, s+2)
		}
	}
	g.levelIdx = slots[0] // replaying an old party opens nothing
	g.unlockNext()
	if g.progress.Unlocked != len(slots) {
		t.Errorf("unlocked %d", g.progress.Unlocked)
	}
	com := campaignIdx("festival")
	for _, i := range slots {
		k, ok := g.interludeAfter(i)
		rocket := ok && k == interRocket
		if rocket != (i == com) {
			t.Errorf("rocket after %s: %v", campaignLevels[i].icon, rocket)
		}
	}
	if campaignNext(com) != campaignIdx("station") {
		t.Error("the COMISARÍA does not lead to the station")
	}
	pl := interludePlaces(interRocket)
	if len(pl) != 5 || pl[4] != com {
		t.Errorf("rocket memories %v, want the 5 rows before the station ending with the COMISARÍA", pl)
	}
}
