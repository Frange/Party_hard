package game

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

var opt2pIDs = []string{"t_medic", "t_jailhelp", "t2_duet", "t2_five", "t2_distract", "t2_heal3", "t2_clean", "t2_tired"}

func optGame(t *testing.T) *Game {
	g := fxGame(t)
	g.progress.Trophies = map[string]bool{}
	g.trophyQuiet = false
	g.toasts = nil
	t.Cleanup(func() { g.toasts = nil })
	return g
}

func TestOptionalTrophiesAreTheTwoPlayerOnes(t *testing.T) {
	if len(optional2P) != len(opt2pIDs) {
		t.Fatalf("optional set has %d ids, want %d", len(optional2P), len(opt2pIDs))
	}
	for _, id := range opt2pIDs {
		if !optional2P[id] {
			t.Errorf("%s is not optional", id)
		}
		found := false
		for _, tr := range trophyList {
			if tr.id == id {
				found = true
				if _, ok := trophyIcons[id]; !ok {
					t.Errorf("%s has no icon of its own", id)
				}
				if tr.name == "" || tr.how == "" || langDataEN[tr.name] == "" || langDataEN[tr.how] == "" {
					t.Errorf("%s: name / how without English", id)
				}
				if secretTrophy[id] {
					t.Errorf("%s must not be secret", id)
				}
			}
		}
		if !found {
			t.Errorf("%s missing from the list", id)
		}
	}
	if len(trophyList) != 78 || trophyMainTotal() != 70 || trophyOptTotal() != 8 {
		t.Errorf("list %d main %d optional %d", len(trophyList), trophyMainTotal(), trophyOptTotal())
	}
	if trophyList[len(trophyList)-1].id != legendTrophy {
		t.Error("the legend must stay the last trophy")
	}
}

// The optional ones are not part of any total: with every normal trophy won and no optional one, everything is complete.
func TestOptionalTrophiesDoNotCount(t *testing.T) {
	g := optGame(t)
	for _, tr := range trophyList {
		if !tr.optional() {
			g.progress.Trophies[tr.id] = true
		}
	}
	if g.trophyCount() != 70 || trophyMainTotal() != 70 || g.trophyOptCount() != 0 {
		t.Fatalf("count %d/%d optional %d", g.trophyCount(), trophyMainTotal(), g.trophyOptCount())
	}
	if !g.trophyHudDone() || !g.everyTrophyWon() || !g.othersDone() || !g.allTrophies() {
		t.Error("the whole counting list is won: the HUD, the last trophy fx and the legend must agree")
	}
	if !g.othersDoneExcept(medalTrophy) {
		t.Error("othersDoneExcept counts the optional ones")
	}
	// the 100 % of COMPLETADO: the trophy part is full
	for _, p := range g.complParts() {
		if p.one == "1 trofeo" && (p.got != 70 || p.all != 70) {
			t.Errorf("COMPLETADO trophies %d/%d", p.got, p.all)
		}
	}
	// one optional more does not change the main counter, only its own
	g.progress.Trophies["t2_five"] = true
	if g.trophyCount() != 70 || g.trophyOptCount() != 1 {
		t.Errorf("after an optional: %d / %d", g.trophyCount(), g.trophyOptCount())
	}
	// a normal one missing: not done
	delete(g.progress.Trophies, "t_first")
	if g.trophyCount() != 69 || g.trophyHudDone() || g.everyTrophyWon() {
		t.Error("a normal trophy missing must show")
	}
}

// An old save: 71 of 72 with a two-player one still to win now counts over the new total and is complete; what was won stays won.
func TestOptionalOldSaveCountsOnTheNewTotal(t *testing.T) {
	g := optGame(t)
	for _, tr := range trophyList {
		if tr.id != "t_medic" && tr.id != "t_jailhelp" && !tr.optional() {
			g.progress.Trophies[tr.id] = true
		}
	}
	g.progress.Trophies["t_medic"] = true // won in the old build, jailhelp pending
	if g.trophyCount() != 70 || g.trophyOptCount() != 1 {
		t.Fatalf("counts %d / %d", g.trophyCount(), g.trophyOptCount())
	}
	if !g.progress.Trophies["t_medic"] || g.trophyDone(Trophy{id: "t_jailhelp"}) {
		t.Error("the won one stays won, the pending one stays pending")
	}
	g.checkTrophies() // the new ones are granted by their stats only
	if g.progress.Trophies["t2_duet"] {
		t.Error("an optional trophy without its stat was granted")
	}
}

// Every new trophy: not won below its need, won at it (through the stat the game writes), with its pop-up in teal.
func TestOptionalNewTrophiesGrantAtTheirStat(t *testing.T) {
	for _, id := range opt2pIDs[2:] {
		var tr Trophy
		for _, x := range trophyList {
			if x.id == id {
				tr = x
			}
		}
		g := optGame(t)
		if tr.need > 1 {
			g.stat(tr.stat, tr.need-1)
			g.checkTrophies()
			if g.progress.Trophies[id] {
				t.Errorf("%s granted with %d of %d", id, tr.need-1, tr.need)
			}
			g.stat(tr.stat, 1)
		} else {
			g.checkTrophies()
			if g.progress.Trophies[id] {
				t.Errorf("%s granted without its stat", id)
			}
			g.stat(tr.stat, 1)
		}
		g.checkTrophies()
		if !g.progress.Trophies[id] {
			t.Errorf("%s not granted at its stat", id)
		}
		found := false
		for _, tt := range g.toasts {
			if tt.name == tr.name && tt.opt {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no optional pop-up (%+v)", id, g.toasts)
		}
		if g.progress.Stats[tr.stat] == 0 {
			t.Errorf("%s stat", id)
		}
	}
}

// The hooks of the game that feed the new trophies (two players in a real party object).
func TestOptionalHooks(t *testing.T) {
	snapshotGlobals(t)
	progressFrozen = true
	old := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = old })
	twoPlayerMode = true
	g := twoGame(true)
	g.progress = Progress{Stats: map[string]int{}, Trophies: map[string]bool{}}
	if !g.is2P() {
		t.Fatal("not two players")
	}
	// the duet: whole seconds
	for i := 0; i < 60*5+10; i++ {
		g.duoCountSecs(1.0 / 60)
	}
	if g.progress.Stats["duo_secs"] != 5 {
		t.Errorf("duo_secs %d (want 5)", g.progress.Stats["duo_secs"])
	}
	// the sprint bars: both empty at once (and only then)
	g.perkStamina = 6
	pl := g.players()
	pl[0].stamina, pl[1].stamina = 0, 3
	g.duoTiredCheck()
	if g.progress.Stats["duo_tired"] != 0 {
		t.Error("only one bar empty counted")
	}
	pl[1].stamina = 0
	g.duoTiredCheck()
	if g.progress.Stats["duo_tired"] != 1 {
		t.Error("both bars empty did not count")
	}
	// the high five and the revivals of one party
	g.coopHighFive(pl[0], pl[1])
	g.coopHighFive(pl[0], pl[1])
	if g.progress.Stats["duo_fives"] != 2 {
		t.Errorf("duo_fives %d", g.progress.Stats["duo_fives"])
	}
	g.rev.done = 2
	g.reviveNow(&reviveJob{target: pl[1]})
	if g.progress.Stats["duo_heal3"] != 1 || g.progress.Stats["revives"] != 1 {
		t.Errorf("3rd revival of the party: heal3 %d revives %d", g.progress.Stats["duo_heal3"], g.progress.Stats["revives"])
	}
	g2 := twoGame(true)
	g2.progress = Progress{Stats: map[string]int{}, Trophies: map[string]bool{}}
	g2.rev.done = 1
	g2.reviveNow(&reviveJob{target: g2.players()[1]})
	if g2.progress.Stats["duo_heal3"] != 0 {
		t.Error("2 revivals counted as 3")
	}
	// a party won by two with nobody dead; with a death it does not
	g.duoWinStats()
	if g.progress.Stats["duo_clean"] != 1 {
		t.Error("clean win not counted")
	}
	g.run.duoDown = true
	g.duoWinStats()
	if g.progress.Stats["duo_clean"] != 1 {
		t.Error("a win with a death counted as clean")
	}
	g.run.duoDown = false
	g.p, g.p2 = g.players()[0], g.players()[1]
	g.die("test")
	if !g.run.duoDown {
		t.Error("die() does not mark the party")
	}
	// one player: never
	g1 := twoGame(false)
	g1.progress = Progress{Stats: map[string]int{}}
	g1.duoWinStats()
	if g1.progress.Stats["duo_clean"] != 0 {
		t.Error("a one-player win counted for the 2-player trophy")
	}
}

func TestOptionalTrophyIconsUseTheTealFrame(t *testing.T) {
	for _, id := range opt2pIDs {
		var tr Trophy
		for _, x := range trophyList {
			if x.id == id {
				tr = x
			}
		}
		b := trophyIconBuf(tr, false, false)
		if c := b.get(12, 0); c != colTrophyOpt {
			t.Errorf("%s: frame %v, want the teal token", id, c)
		}
	}
	if b := trophyIconBuf(Trophy{id: "t_first", stat: "kills", need: 1}, false, false); b.get(12, 0) == colTrophyOpt {
		t.Error("a normal trophy has the teal frame")
	}
}

func TestTrophyGridSlots(t *testing.T) {
	n, nm := 78, 70
	if trophySlotOf(69, nm) != 69 || trophySlotOf(70, nm) != 70+7 || trophyHeaderRow(nm, n) != 10 {
		t.Fatalf("slots: %d %d hdr %d", trophySlotOf(69, nm), trophySlotOf(70, nm), trophyHeaderRow(nm, n))
	}
	for s := 70; s < 77; s++ {
		if trophyIdxAt(s, nm, n) != -1 {
			t.Errorf("slot %d (the heading row) holds a trophy", s)
		}
	}
	for i := 0; i < n; i++ {
		if trophyIdxAt(trophySlotOf(i, nm), nm, n) != i {
			t.Fatalf("idx %d does not round trip", i)
		}
	}
	// down from the last row of the normal ones jumps the heading row; up comes back
	if got := trophyRowMove(65, nm, n, 1, true); got != 70+(65%7) {
		t.Errorf("down over the heading: %d", got)
	}
	if got := trophyRowMove(70, nm, n, -1, true); got != 63 {
		t.Errorf("up over the heading: %d", got)
	}
	// the short last row gives its last element; past the end it wraps
	if got := trophyRowMove(74, nm, n, 1, true); got != 77 {
		t.Errorf("short row: %d", got)
	}
	if got := trophyRowMove(77, nm, n, 1, true); got != 0 {
		t.Errorf("wrap down: %d", got)
	}
	if got := trophyRowMove(3, nm, n, -1, true); got < 70 {
		t.Errorf("wrap up: %d", got)
	}
	if got := trophyRowMove(77, nm, n, 5, false); got != 77 {
		t.Errorf("page down at the end: %d", got)
	}
}

// The section is drawn: its heading in teal, in both languages, inside the grid, clear of the cells of both sections; the optional
// cells never sit on the heading row.
func TestOptionalSectionDrawsInBothLanguages(t *testing.T) {
	snapshotLang(t)
	g := optGame(t)
	g.progress.Trophies["t_medic"] = true
	g.trophyTab = tabTrophies
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, sel := range []int{0, 70, 77} {
			g.trophySel = sel
			g.trophyKeepVisible()
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.drawTrophyPanel(img)
			rec := textRec
			textRec = nil
			wantHdr := tr("OPCIONALES")
			wantCnt := tr("Opcionales 2J") + ": 1/8"
			sawH, sawC := false, false
			for _, tx := range rec.texts {
				if tx.s == wantHdr || tx.s == wantCnt {
					if tx.x < trophyGridX || tx.x+tx.w > trophyGridX+trophyGridW {
						t.Errorf("[%s] %q leaves the grid: x %.0f w %.0f", lang, tx.s, tx.x, tx.w)
					}
					if tx.y < trophyGridY || tx.y+tx.h > trophyGridY+trophyGridH {
						t.Errorf("[%s] %q leaves the grid vertically", lang, tx.s)
					}
					sawH = sawH || tx.s == wantHdr
					sawC = sawC || tx.s == wantCnt
				}
			}
			if sel == 0 && (sawH || sawC) {
				t.Errorf("[%s] the heading shows at the top of the list", lang)
			}
			if sel > 0 && (!sawH || !sawC) {
				t.Errorf("[%s] sel %d: the heading %q / counter %q is not drawn", lang, sel, wantHdr, wantCnt)
			}
		}
	}
	if tr("OPCIONALES") != "OPTIONAL" && uiLang == "en" {
		t.Error("no English heading")
	}
	if colTrophyOpt == rgb(0xe8c040) || colTrophyOpt == rgb(0xf0e060) {
		t.Error("the optional colour is the gold of the normal ones")
	}
}

// The counter of the corner and of the panel read "N/70", the bar of the HUD stays inside its box.
func TestOptionalCounterTexts(t *testing.T) {
	g := optGame(t)
	g.progress.Trophies["t2_five"] = true
	g.mode = ModePlay
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.drawTrophyHud(img)
	rec := textRec
	textRec = nil
	ok := false
	for _, tx := range rec.texts {
		if tx.s == "0/70" {
			ok = true
		}
	}
	if !ok {
		t.Error("the HUD does not read 0/70")
	}
}

// v1.9.207: the two numbers of the TROFEOS tab say what they count. Above: the trophies that count, won / all, and how many optional
// ones there are besides ("16 / 70 · 8 opcionales"); below: the place of the selection among ALL the trophies ("Trofeo 1/78").
// 70 + 8 = 78: the list has no other kind. The longer texts keep 16 px from the edges and from what is on their line, for every
// trophy selected, in both languages.
func TestTrophyCountersSayWhatTheyCount(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	psel, pscroll, ptab := g.trophySel, g.trophyScroll, g.trophyTab
	t.Cleanup(func() { g.trophySel, g.trophyScroll, g.trophyTab = psel, pscroll, ptab; auditReset(g) })
	main, opt := trophyMainTotal(), trophyOptTotal()
	if main+opt != len(trophyList) || opt == 0 {
		t.Fatalf("%d that count + %d optional != %d trophies", main, opt, len(trophyList))
	}
	for _, tt := range trophyList {
		if tt.optional() && !optional2P[tt.id] {
			t.Errorf("%s is optional without being a 2-player one", tt.id)
		}
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		word, pos := "opcionales", "Trofeo %d/%d"
		if lang == "en" {
			word, pos = "optional", "Trophy %d/%d"
		}
		head := g.trophyHeadCount()
		if want := fmt.Sprintf("%d / %d · %d %s", g.trophyCount(), main, opt, word); head != want {
			t.Fatalf("%s: header %q, want %q", lang, head, want)
		}
		if got, want := trophyPosLabel(1, len(trophyList)), fmt.Sprintf(pos, 1, len(trophyList)); got != want {
			t.Fatalf("%s: position %q, want %q", lang, got, want)
		}
		for sel := range g.trophyView() {
			auditReset(g)
			g.mode, g.trophyTab = ModeTrophies, tabTrophies
			g.trophySel = sel
			g.trophyScroll = sel / trophyCols * trophyCols // (the first row in view is the one of the selection)
			want := trophyPosLabel(sel+1, len(trophyList))
			var posR, headR *textRect
			recs := drawRec(g)
			for i := range recs {
				switch recs[i].s {
				case want:
					posR = &recs[i]
				case head:
					headR = &recs[i]
				}
			}
			if posR == nil || headR == nil {
				t.Fatalf("%s trophy %d: position drawn %v, header drawn %v", lang, sel+1, posR != nil, headR != nil)
			}
			pb, hb := inkBlock("position", *posR), inkBlock("header", *headR)
			if pb.x1() > 930-16 || hb.x1() > trophyCloseX-16+0.5 {
				t.Errorf("%s trophy %d: the position ends at %.0f (panel edge 930) and the header at %.0f (close button %.0f)", lang, sel+1, pb.x1(), hb.x1(), trophyCloseX)
			}
			for _, r := range recs {
				if r.s == want || r.s == head || r.x < 230 {
					continue
				}
				o := inkBlock(r.s, r)
				if mGap(pb, o) < 12 {
					t.Errorf("%s trophy %d: %q is %.0f px from the position %q", lang, sel+1, r.s, mGap(pb, o), want)
				}
				if mGap(hb, o) < 12 {
					t.Errorf("%s trophy %d: %q is %.0f px from the header %q", lang, sel+1, r.s, mGap(hb, o), head)
				}
			}
		}
	}
}
