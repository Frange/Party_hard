package game

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// foldSetup: the party list of the shared game with `open` rows open, the island listed or not, hell not listed.
func foldSetup(t *testing.T, open int, island bool) (g *Game, shown, rows int) {
	t.Helper()
	g = auditGame(t)
	pu, ps := g.progress.Unlocked, g.progress.Stats
	t.Cleanup(func() { g.progress.Unlocked, g.progress.Stats = pu, ps; navFake = nil; auditReset(g) })
	auditReset(g)
	g.progress.Stats = map[string]int{"played": 1}
	if island {
		g.progress.Stats["jp_unlocked"] = 1
	}
	g.progress.Unlocked = open
	g.mode = ModeLevelSelect
	shown = campaignShown()
	return g, shown, minI(g.listRows(shown), levelMaxRows)
}

// the view: the open rows, the next 3 locked ones, ONE line for the rest, then ALEATORIO (and the island); nothing folded when
// fewer than 2 rows would go, and with every party open the view is the list itself.
func TestLevelListFoldView(t *testing.T) {
	shownAll := campaignShown()
	for _, c := range []struct {
		open, wantLocked, wantMore int
	}{
		{1, 3, shownAll - 4}, {3, 3, shownAll - 6}, {14, 3, shownAll - 17}, {shownAll - 5, 3, 2},
		{shownAll - 4, 4, 0}, {shownAll - 3, 3, 0}, {shownAll - 1, 1, 0}, {shownAll, 0, 0}, {99, 0, 0},
	} {
		for _, island := range []bool{false, true} {
			g, shown, rows := foldSetup(t, c.open, island)
			if rows != shown+1+boolI(island) {
				t.Fatalf("open=%d island=%v: %d rows for %d parties", c.open, island, rows, shown)
			}
			view, more := g.levelListView(shown, rows)
			ctx := fmt.Sprintf("open=%d island=%v view=%v", c.open, island, view)
			if more != c.wantMore {
				t.Errorf("%s: +%d, want +%d", ctx, more, c.wantMore)
			}
			open := minI(c.open, shown)
			var want []int
			for i := 0; i < open+c.wantLocked; i++ {
				want = append(want, i)
			}
			if c.wantMore > 0 {
				want = append(want, levelFoldRow)
			}
			for i := shown; i < rows; i++ { // ALEATORIO and the island, as before
				want = append(want, i)
			}
			if fmt.Sprint(view) != fmt.Sprint(want) {
				t.Errorf("%s: want %v", ctx, want)
			}
			if c.wantMore == 0 { // nothing folded: every row at the place of its number, as before
				for p, r := range view {
					if p != r {
						t.Errorf("%s: row %d at place %d", ctx, r, p)
					}
				}
			}
			if len(view)+maxI(more-1, 0) != rows {
				t.Errorf("%s: %d places + %d folded rows do not add up to %d rows", ctx, len(view), more, rows)
			}
		}
	}
}

// the arrows, the pad and the pointer never land on a folded row; every row in view can be reached; a selection left on a folded row
// snaps back to the last padlock in view.
func TestLevelListFoldNavigation(t *testing.T) {
	for _, open := range []int{1, 2, 9, 14, 20} {
		for _, island := range []bool{false, true} {
			g, shown, rows := foldSetup(t, open, island)
			view, more := g.levelListView(shown, rows)
			if more < levelFoldMin {
				t.Fatalf("open=%d: nothing folded", open)
			}
			inView := map[int]bool{}
			for _, r := range view {
				if r != levelFoldRow {
					inView[r] = true
				}
			}
			ctx := fmt.Sprintf("open=%d island=%v", open, island)
			press := func(a Action) {
				navFake = map[Action]bool{a: true}
				g.levelListNav(shown, rows)
				navFake = nil
			}
			// down walks every row in view once and comes back; up does the same the other way
			for _, a := range []Action{actDown, actUp} {
				g.menuSel = 0
				seen := map[int]bool{0: true}
				for i := 0; i < len(view)-1; i++ {
					press(a)
					if !inView[g.menuSel] {
						t.Fatalf("%s: action %v landed on row %d, which is not in view %v", ctx, a, g.menuSel, view)
					}
					seen[g.menuSel] = true
				}
				if len(seen) != len(inView) || g.menuSel != 0 {
					t.Errorf("%s: action %v walked %d of %d rows and ended on %d", ctx, a, len(seen), len(inView), g.menuSel)
				}
			}
			// from every row, any mix of the four arrows stays in view
			for start := range inView {
				for _, seq := range [][]Action{{actRight}, {actLeft}, {actRight, actRight, actDown}, {actLeft, actUp, actLeft}, {actDown, actRight, actUp, actLeft}} {
					g.menuSel = start
					for _, a := range seq {
						press(a)
						if !inView[g.menuSel] {
							t.Fatalf("%s: from row %d, %v landed on hidden row %d", ctx, start, seq, g.menuSel)
						}
					}
				}
			}
			// one column in view: left and right stay where they are
			if len(view) <= levelRowsPerCol {
				g.menuSel = 1
				press(actRight)
				press(actLeft)
				if g.menuSel != 1 {
					t.Errorf("%s: a jump in a list of one column moved to %d", ctx, g.menuSel)
				}
			}
			// a selection on a folded row (an old pin, a list that shrank) snaps to the last padlock in view
			hidden := open + levelFoldKeep + 1
			g.menuSel = hidden
			g.levelListSnap(shown, rows)
			if g.menuSel != open+levelFoldKeep-1 {
				t.Errorf("%s: row %d snapped to %d, want %d", ctx, hidden, g.menuSel, open+levelFoldKeep-1)
			}
			g.menuSel = rows + 5
			g.levelListSnap(shown, rows)
			if g.menuSel != 0 {
				t.Errorf("%s: a selection past the list went to %d", ctx, g.menuSel)
			}
			// the pointer: over every place it picks the row drawn there; the line "+N más" and the empty places pick nothing
			for p := 0; p < levelMaxRows; p++ {
				cx, y := levelPlaceXY(p)
				got := g.levelListPick(shown, rows, cx, y+5)
				want := -1
				if p < len(view) && view[p] != levelFoldRow {
					want = view[p]
				}
				if got != want {
					t.Errorf("%s: the pointer on place %d picks row %d, want %d", ctx, p, got, want)
				}
			}
		}
	}
	// nothing folded: the arrows are the ones of before (index arithmetic over all the rows)
	g, shown, rows := foldSetup(t, 99, true)
	for sel := 0; sel < rows; sel++ {
		for a, want := range map[Action]int{actDown: (sel + 1) % rows, actUp: (sel - 1 + rows) % rows,
			actRight: (sel + levelRowsPerCol) % rows, actLeft: (sel + rows - levelRowsPerCol%rows) % rows} {
			g.menuSel = sel
			navFake = map[Action]bool{a: true}
			g.levelListNav(shown, rows)
			navFake = nil
			if g.menuSel != want {
				t.Errorf("all open: row %d action %v -> %d, before it was %d", sel, a, g.menuSel, want)
			}
		}
	}
}

// what is drawn: 3 padlocks, one line "+N más" at the place after them (on whole pixels, inside the panel, 16 px from its edges, never
// selected), and ALEATORIO right after it; with every party open every row is drawn exactly where it was before.
func TestLevelListFoldDrawing(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		for _, open := range []int{1, 14} {
			g, shown, rows := foldSetup(t, open, true)
			gameLang, editorLang, uiLang = lang, lang, lang
			view, more := g.levelListView(shown, rows)
			for _, sel := range []int{0, open + levelFoldKeep - 1, shown} {
				g.menuSel = sel
				recs := drawRec(g)
				want := tr(levelFoldLabel(more))
				if lang == "en" && want != fmt.Sprintf("+%d more", more) || lang == "es" && want != fmt.Sprintf("+%d más", more) {
					t.Fatalf("%s: the line reads %q", lang, want)
				}
				locks, lines := 0, 0
				for _, r := range recs {
					s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(r.s), ">"))
					switch {
					case s == lockedPartyLabel && r.y >= levelRowY0:
						locks++
					case s == want:
						lines++
						p := levelPlaceOf(view, levelFoldRow+0)
						for i, v := range view {
							if v == levelFoldRow {
								p = i
							}
						}
						cx, y := levelPlaceXY(p)
						x0, _, x1, _ := r.ink()
						if r.y != y || math.Abs((x0+x1)/2-cx) > 1.5 || r.x != math.Round(r.x) || r.scale != math.Round(r.scale) {
							t.Errorf("%s open=%d: %q at %.1f,%.1f (ink %.0f..%.0f), want centred on %.0f at y %.0f", lang, open, want, r.x, r.y, x0, x1, cx, y)
						}
						if x0 < 230+16 || x1 > 930-16 {
							t.Errorf("%s open=%d: %q ink %.0f..%.0f less than 16 px inside the panel", lang, open, want, x0, x1)
						}
						if p != open+levelFoldKeep || view[p+1] != shown {
							t.Errorf("%s open=%d: the line is at place %d and row %d follows it (want place %d, then ALEATORIO)", lang, open, p, view[p+1], open+levelFoldKeep)
						}
					case strings.HasPrefix(s, "+") && strings.HasSuffix(s, tr("más")) && s != want:
						t.Errorf("%s open=%d: another line %q", lang, open, s)
					}
				}
				if locks != levelFoldKeep || lines != 1 {
					t.Errorf("%s open=%d sel=%d: %d padlock rows and %d lines %q, want %d and 1", lang, open, sel, locks, lines, want, levelFoldKeep)
				}
			}
		}
		// everything open: nothing folded, every row where its number puts it (the layout of before)
		g, shown, _ := foldSetup(t, 99, true)
		gameLang, editorLang, uiLang = lang, lang, lang
		g.menuSel = 0
		recs := drawRec(g)
		for row := 0; row < shown+2; row++ {
			label := "  ALEATORIO"
			switch {
			case row == 0:
				label = "> 1 " + tr(levelDefs[campaignAtSlot(0)].Title)
			case row < shown:
				label = fmt.Sprintf("  %d ", row+1) + tr(levelDefs[campaignAtSlot(row)].Title)
			case row == shown+1:
				label = "  " + tr("ISLA NUBLADA")
			}
			cx := levelColX[row/levelRowsPerCol]
			y := levelRowY0 + float64(row%levelRowsPerCol)*levelRowDY
			found := false
			for _, r := range recs {
				if r.s == tr(label) || r.s == label {
					x0, _, x1, _ := r.ink()
					found = r.y == y && math.Abs((x0+x1)/2-cx) <= 1.5
					if found {
						break
					}
				}
			}
			if !found {
				t.Errorf("%s all open: row %d %q is not at column x %.0f, y %.0f", lang, row+1, label, cx, y)
			}
		}
		for _, r := range recs {
			if strings.HasPrefix(strings.TrimSpace(r.s), "+") && r.y >= levelRowY0 {
				t.Errorf("%s all open: a fold line %q is drawn", lang, r.s)
			}
		}
	}
}
