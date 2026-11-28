package game

import (
	"fmt"
	"strings"
	"testing"
)

func trophyByIDT(id string) (Trophy, bool) {
	for _, t := range trophyList {
		if t.id == id {
			return t, true
		}
	}
	return Trophy{}, false
}

// Every secret trophy has a short hint in both languages that is not just its condition.
func TestSecretTrophiesHaveHints(t *testing.T) {
	g := goalsGame(t)
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	for id := range secretTrophy {
		h, ok := secretHints[id]
		if !ok {
			t.Errorf("secret %s has no hint", id)
			continue
		}
		tt, _ := trophyByIDT(id)
		if strings.EqualFold(h[0], tt.how) || strings.EqualFold(h[2], tt.how) || h[0] == h[2] {
			t.Errorf("hint of %s: %q / %q", id, h[0], h[2])
		}
		uiLang = "en"
		if en := secretHint(id); en == h[0] || en == "" {
			t.Errorf("hint of %s not translated: %q", id, en)
		}
		for lang, max := range map[string]float64{"es": 660, "en": 660} {
			uiLang = lang
			for _, i := range []int{0, 2} {
				if w := g.textW(tr(h[i]), 1); w > max {
					t.Errorf("hint of %s (%s) is %.0f px wide, max %.0f: %q", id, lang, w, max, tr(h[i]))
				}
			}
		}
		uiLang = "es"
		if secretHint(id) != h[0] {
			t.Errorf("hint of %s in Spanish: %q", id, secretHint(id))
		}
	}
	for id := range secretHints {
		if !secretTrophy[id] {
			t.Errorf("hint for %s, which is not secret", id)
		}
	}
}

// "Bañado en oro" no longer spoils the secret island; the two win counters are 25 and 26.
func TestTrophyThresholdsAndGoldText(t *testing.T) {
	gold, _ := trophyByIDT(medalTrophy)
	if strings.Contains(gold.how, "Isla") || strings.Contains(langDataEN[gold.how], "Isla") {
		t.Fatalf("spoiler in %q / %q", gold.how, langDataEN[gold.how])
	}
	for id, n := range map[string]int{"t_w40": 25, "t_w100": 26} {
		tt, ok := trophyByIDT(id)
		if !ok || tt.need != n || (tt.stat != "rows25" && tt.stat != "rows26") {
			t.Fatalf("%s: %+v", id, tt)
		}
		if _, ok := langDataEN[tt.how]; !ok {
			t.Errorf("%s: no English for %q", id, tt.how)
		}
	}
	for _, old := range []string{"Completa 40 fiestas.", "Completa 100 fiestas.", "Completa 26 fiestas.", "Completa 25 fiestas."} {
		if _, ok := langDataEN[old]; ok {
			t.Errorf("orphan key %q", old)
		}
	}
}

// Distinct parties, not repeated wins: 25 rows of the list -> "Veterano"; 26 with the island -> "Imbatible". Whoever had
// either trophy keeps it; repeated wins of one party do not count.
func TestTrophyThresholdMigration(t *testing.T) {
	g := goalsGame(t)
	prevP := g.progress
	t.Cleanup(func() { g.progress, g.toasts, g.trophyQuiet = prevP, nil, false })
	g.toasts = nil
	slots := campaignSlots()
	if len(slots) != 29 {
		t.Fatalf("%d rows in the list, the trophy wants 29", len(slots))
	}
	var core []int // the 25 parties that count for the trophies (the LABERINTONTO is a bonus one: goalstats.go levelRowsWon)
	for _, i := range slots {
		if !isBonusIdx(i) {
			core = append(core, i)
		}
	}
	st := map[string]int{"wins": 500}
	for _, i := range core[:24] {
		st[fmt.Sprintf("won_%d", i)] = 9
	}
	g.progress.Trophies, g.progress.Stats = map[string]bool{"t_w100": true}, st // won with the old 100 wins
	g.syncRowStats()
	g.trophyQuiet, g.trophyDirty = true, true
	g.checkTrophies()
	if g.progress.Trophies["t_w40"] || !g.progress.Trophies["t_w100"] {
		t.Fatalf("24 rows: %v (500 wins must not count; the old holder keeps his)", g.progress.Trophies)
	}
	st[fmt.Sprintf("won_%d", core[24])] = 1
	g.syncRowStats()
	g.trophyQuiet, g.trophyDirty = true, true
	g.checkTrophies()
	if !g.progress.Trophies["t_w40"] || len(g.toasts) != 0 {
		t.Fatalf("25 rows: %v", g.progress.Trophies)
	}
	g.progress.Trophies = nil
	g.syncRowStats()
	g.trophyQuiet, g.trophyDirty = true, true
	g.checkTrophies()
	if g.progress.Trophies["t_w100"] {
		t.Fatal("26 without the island")
	}
	st["seen_end2"] = 1 // an older save that already saw the island ending
	g.syncRowStats()
	g.trophyQuiet, g.trophyDirty = true, true
	g.checkTrophies()
	if !g.progress.Trophies["t_w100"] {
		t.Fatalf("25 rows + island: %v", g.progress.Trophies)
	}
}

// A trophy slides from the top in a party; the cards of the objectives keep the message bar.
func TestTrophyPillInPlay(t *testing.T) {
	if !trophyPill(trophyToast{name: "x"}) || trophyPill(trophyToast{medal: medalGold}) || trophyPill(trophyToast{reto: 1}) || trophyPill(trophyToast{secretGuest: 5}) {
		t.Fatal("trophyPill classifies wrongly")
	}
}

// Simulation of a career: winning party after party (the stats the game writes in completeLevel) really grants
// "Veterano" on the 25th distinct party and "Imbatible" once the island is won too; repeating a party counts nothing.
func TestTrophiesRows25And26CanBeWon(t *testing.T) {
	g := goalsGame(t)
	prevP := g.progress
	t.Cleanup(func() { g.progress, g.toasts, g.trophyToasted = prevP, nil, nil })
	g.toasts, g.trophyToasted = nil, nil
	g.progress.Trophies, g.progress.Stats = map[string]bool{}, map[string]int{}
	win := func(i int) { // what completeLevel writes
		if g.progress.Stats[fmt.Sprintf("won_%d", i)] == 0 {
			g.stat(fmt.Sprintf("won_%d", i), 1)
		}
		g.stat("wins", 1)
		g.syncRowStats()
		g.checkTrophies()
	}
	slots := campaignSlots()
	for n, i := range slots {
		win(i)
		win(i) // repeated wins add nothing
		if want := n == len(slots)-1; g.progress.Trophies["t_w40"] != want {
			t.Fatalf("after %d distinct parties: t_w40 = %v", n+1, g.progress.Trophies["t_w40"])
		}
	}
	if g.progress.Trophies["t_w100"] {
		t.Fatal("t_w100 without the island")
	}
	g.stat("won_island", 1)
	g.syncRowStats()
	g.checkTrophies()
	if !g.progress.Trophies["t_w100"] || progressStat(&g.progress, "rows26") != 26 {
		t.Fatalf("island won: %v, rows26 %d", g.progress.Trophies["t_w100"], progressStat(&g.progress, "rows26"))
	}
}
