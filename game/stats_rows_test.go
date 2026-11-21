package game

import (
	"fmt"
	"testing"
)

// The two counters of the stats (Niveles completados = won_N, OBJETIVOS "Bañado en oro" = medals) follow exactly the
// rows the party selector shows: campaignShown() rows, never a retired party, never the island.
func statsRowsGame(t *testing.T) *Game {
	g := layerGame(t, false)
	old, frozen := g.progress, progressFrozen
	t.Cleanup(func() { g.progress, progressFrozen = old, frozen })
	progressFrozen = true // nothing reaches assets/progress.json
	g.progress = Progress{Stats: map[string]int{}, Medals: map[string]int{}}
	return g
}

func TestStatsMatchSelectorRows(t *testing.T) {
	g := statsRowsGame(t)
	rows := campaignShown()
	if rows != len(campaignSlots()) || rows != len(medalLevels()) {
		t.Fatalf("rows %d, slots %d, medal parties %d", rows, len(campaignSlots()), len(medalLevels()))
	}
	for s := 0; s < rows; s++ { // every row of the selector done: won and with its medal
		i := campaignAtSlot(s)
		g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
		g.progress.Medals[levelDefs[i].Icon] = medalGold
	}
	for _, i := range retiredParties() { // retired parties and the island won too: they must not add up
		g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
		g.progress.Medals[campaignLevels[i].icon] = medalGold
	}
	g.progress.Stats[fmt.Sprintf("won_%d", specialJurassic)] = 1
	g.progress.Medals["jurassic"] = medalGold
	g.medalSync()
	if got := g.careerLevelsDone(); got != rows {
		t.Errorf("parties done %d/%d, want all", got, rows)
	}
	if got := g.goldCount(); got != rows || !g.medalAllGold() {
		t.Errorf("medals %d/%d, want all", got, rows)
	}
	if got := g.progress.Stats[medalStat]; got != rows {
		t.Errorf("stat goldmedals %d, want %d", got, rows)
	}
	// each trophy that reads the medal counter agrees with the list
	for _, tr := range trophyList {
		if tr.id == medalTrophy && tr.need != rows {
			t.Errorf("trophy need %d, rows %d", tr.need, rows)
		}
	}
}

func TestStatsOneRowMissing(t *testing.T) {
	for miss := 0; miss < campaignShown(); miss++ {
		g := statsRowsGame(t)
		rows := campaignShown()
		for s := 0; s < rows; s++ {
			if s == miss {
				continue
			}
			i := campaignAtSlot(s)
			g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
			g.progress.Medals[levelDefs[i].Icon] = medalGold
		}
		g.medalSync()
		if got := g.careerLevelsDone(); got != rows-1 {
			t.Fatalf("row %d missing: parties %d/%d", miss+1, got, rows)
		}
		if got := g.goldCount(); got != rows-1 || g.medalAllGold() {
			t.Fatalf("row %d missing: medals %d/%d", miss+1, got, rows)
		}
	}
}
