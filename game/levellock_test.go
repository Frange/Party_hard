package game

import (
	"fmt"
	"strings"
	"testing"
)

// TestPartyListHidesLockedParties: in the party list a party not reached yet paints neither its number, nor its
// name, nor its subtitle (only "???", and from the fourth locked one on nothing at all: one line "+N más" stands for them), in ES and
// EN, with 1 and 2 players; the parties reached show all of it.
func TestPartyListHidesLockedParties(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	shown := campaignShown()
	for _, open := range []int{1, 12, shown} { // rows open: a new game, half way, everything
		for _, two := range []bool{false, true} {
			for _, lang := range []string{"es", "en"} {
				for _, sel := range []int{0, open - 1, minI(open, shown-1)} { // first row, newest open row, first locked row
					open, two, sel := open, two, sel
					sh := auditShot{fmt.Sprintf("open=%d two=%v sel=%d", open, two, sel), func(g *Game) {
						auditReset(g)
						twoPlayerMode, dbgTwoPlayers = two, two
						g.progress.Unlocked = open // (CampaignRev 7: rows of the list)
						g.mode = ModeLevelSelect
						g.menuSel = sel
					}, true}
					rec, err := auditRender(g, sh, lang)
					if err != "" {
						t.Fatal(err)
					}
					prevUI := uiLang
					uiLang = lang
					var all []string
					hidden := 0
					for _, tx := range rec.texts {
						all = append(all, tx.s)
						if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tx.s), ">")) == lockedPartyLabel {
							hidden++
						}
					}
					joined := "\n" + strings.Join(all, "\n") + "\n"
					for row := 0; row < shown; row++ {
						idx := campaignAtSlot(row)
						title := tr(levelDefs[idx].Title)
						sub := tr(partySubtitle(levelDefs[idx].Title))
						num := fmt.Sprintf("%d %s", row+1, title)
						if row < open {
							if !strings.Contains(joined, num) {
								t.Errorf("%s %s: open row %d does not show %q", sh.name, lang, row+1, num)
							}
							continue
						}
						if strings.Contains(joined, title) {
							t.Errorf("%s %s: locked row %d paints its name %q", sh.name, lang, row+1, title)
						}
						if sub != "" && strings.Contains(joined, sub) {
							t.Errorf("%s %s: locked row %d paints its subtitle %q", sh.name, lang, row+1, sub)
						}
						for _, s := range all {
							f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(s), ">"))
							if len(f) > 0 && f[0] == fmt.Sprint(row+1) {
								t.Errorf("%s %s: locked row %d paints its number in %q", sh.name, lang, row+1, s)
							}
						}
					}
					wantHidden := shown - open // v1.9.207: past the third padlock the rest is one line "+N más" (levellist_fold.go)
					if wantHidden-levelFoldKeep >= levelFoldMin {
						wantHidden = levelFoldKeep
						if more := tr(levelFoldLabel(shown - open - levelFoldKeep)); !strings.Contains(joined, "\n"+more+"\n") {
							t.Errorf("%s %s: the line %q is missing", sh.name, lang, more)
						}
					}
					if hidden != wantHidden {
						t.Errorf("%s %s: %d rows painted as %q, want %d", sh.name, lang, hidden, lockedPartyLabel, wantHidden)
					}
					uiLang = prevUI
				}
			}
		}
	}
}

// TestRandomModeOnlyReachedVenues: the random mode never plays a reroll of a party not reached yet; with
// everything open it keeps the whole pool.
func TestRandomModeOnlyReachedVenues(t *testing.T) {
	g := auditGame(t)
	all := len(levelDefs) - campaignN
	if all <= 0 {
		t.Fatal("no random-mode levels")
	}
	rerolls := 0
	for j := campaignN; j < len(levelDefs); j++ {
		if randomRollOf(j) >= 0 {
			rerolls++
		}
	}
	if rerolls == 0 {
		t.Fatal("no reroll of a campaign party was found in the random pool")
	}
	for _, open := range []int{1, 12, campaignShown()} {
		g.progress.Unlocked = open // (CampaignRev 7: rows of the list)
		pool := g.randomPool()
		if len(pool) == 0 {
			t.Fatalf("open=%d: empty random pool", open)
		}
		for _, j := range pool {
			if c := randomRollOf(j); c >= 0 && !g.partyReached(c) {
				t.Errorf("open=%d: the random mode can play %q, not reached yet", open, levelDefs[j].Title)
			}
		}
		if open == campaignShown() && len(pool) != all {
			t.Errorf("everything open: pool %d of %d", len(pool), all)
		}
		if open == 1 && len(pool) >= all {
			t.Errorf("a new game keeps the whole pool (%d)", len(pool))
		}
	}
}
