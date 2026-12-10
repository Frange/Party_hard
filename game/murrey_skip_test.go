package game

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// skipGame: the shared game in the FIESTA EN CASA (row 1) as the newest open party of a new save, bosses of the campaign on.
func skipGame(t *testing.T, two bool) *Game {
	g := tauntGame(t, two)
	pu, pf, pb := g.progress.Unlocked, progressFrozen, bossCampaignOn
	prt, pdc, pch, pst, ped, plv := g.rt, g.dc, g.challenge, g.stealth, g.fromEditor, g.levelIdx
	t.Cleanup(func() {
		g.progress.Unlocked, progressFrozen, bossCampaignOn = pu, pf, pb
		g.rt, g.dc, g.challenge, g.stealth, g.fromEditor, g.levelIdx = prt, pdc, pch, pst, ped, plv
		g.skip = skipOffer{}
		navFake = nil
	})
	progressFrozen = true // nothing here may reach the save of the user
	g.skip = skipOffer{}
	g.rt, g.dc, g.challenge, g.stealth, g.fromEditor = nil, nil, false, false, false
	g.progress.Unlocked = 1
	if g.levelIdx != campaignAtSlot(0) {
		t.Fatalf("the test game is in party %d, want the first row (%d)", g.levelIdx, campaignAtSlot(0))
	}
	return g
}

// loseOnce: one defeat of the party (with two players: both down).
func loseOnce(g *Game) {
	g.mode = ModePlay
	g.p.dead, g.p.hidden = false, false
	if g.p2 != nil {
		g.p2.dead = false
		g.withPlayer(g.p2, func() { g.die("x") })
	}
	g.die("x")
}

// the offer comes on the 10th defeat in the same party (not before), NO retries and it comes back 10 defeats later; that time it takes
// the place of the full-screen laugh.
func TestSkipOfferEveryTenDefeats(t *testing.T) {
	g := skipGame(t, false)
	idx := g.levelIdx
	g.progress.Stats[tauntStatKey] = 2 // the 10th defeat is also a "3rd death": the laugh is owed too
	retried := 0
	retry := func() { retried++ }
	for i := 1; i <= 2*skipEvery; i++ {
		loseOnce(g)
		if g.mode != ModeLose || g.skipDeaths(idx) != i {
			t.Fatalf("defeat %d: mode %d, counted %d", i, g.mode, g.skipDeaths(idx))
		}
		if i%skipEvery != 0 {
			if g.skip.pending || g.skipOfferRetry(retry) || g.skip.active {
				t.Fatalf("defeat %d: an offer", i)
			}
			g.taunt.pending = false
			continue
		}
		if laugh := g.progress.Stats[tauntStatKey]%tauntEvery == 0; !g.skip.pending || g.taunt.pending != laugh || (i == skipEvery && !laugh) {
			t.Fatalf("defeat %d: offer owed %v, laugh owed %v (want the offer, and the laugh %v)", i, g.skip.pending, g.taunt.pending, laugh)
		}
		g.taunt.pending = true // (the laugh is owed too: the offer must take its place)
		if !g.skipOfferRetry(retry) || !g.skip.active || g.skip.sel != 1 {
			t.Fatalf("defeat %d: the offer did not open on NO: %+v", i, g.skip)
		}
		if g.taunt.pending || g.taunt.active {
			t.Errorf("defeat %d: the laugh must give way to the offer", i)
		}
		if g.tauntRetry(retry) {
			t.Errorf("defeat %d: the laugh started after the offer", i)
		}
		if q := g.skipQuestion(); strings.ContainsAny(q, "{}|") || (g.skip.line == 0 && !strings.Contains(q, fmt.Sprint(i))) {
			t.Errorf("defeat %d: question %q", i, q)
		}
		// it holds the game; ENTER right away (the key of the retry) does nothing, then it answers what is selected: NO
		navFake = map[Action]bool{actConfirm: true}
		if !g.updateSkipOffer() || !g.skip.active {
			t.Fatalf("defeat %d: ENTER in the first frame answered", i)
		}
		navFake = nil
		for f := 0; f < int(skipGuard*60)+2; f++ {
			g.updateSkipOffer()
		}
		before := g.progress.Unlocked
		navFake = map[Action]bool{actConfirm: true}
		g.updateSkipOffer()
		navFake = nil
		if g.skip.active || retried != i/skipEvery || g.progress.Unlocked != before {
			t.Fatalf("defeat %d: NO must retry and open nothing (active %v, retries %d, rows %d)", i, g.skip.active, retried, g.progress.Unlocked)
		}
	}
	// Esc is a NO too, and the arrows move between the two buttons
	loseOnce(g)
	g.skip.pending, g.skip.idx = true, idx
	g.skipOfferRetry(retry)
	navFake = map[Action]bool{actLeft: true}
	g.updateSkipOffer()
	if g.skip.sel != 0 {
		t.Error("the arrow did not move to SÍ")
	}
	navFake = map[Action]bool{actBack: true}
	g.updateSkipOffer()
	navFake = nil
	if g.skip.active || retried != 3 || g.progress.Unlocked != 1 {
		t.Errorf("Esc: active %v retries %d rows %d", g.skip.active, retried, g.progress.Unlocked)
	}
}

// SÍ opens the next row, goes back to the list on it, and gives nothing else: the party is not won.
func TestSkipYesOpensTheNextRowAndNothingElse(t *testing.T) {
	g := skipGame(t, false)
	idx := g.levelIdx
	tauntSkipFn = func() bool { return false }
	for i := 0; i < skipEvery; i++ {
		loseOnce(g)
		g.taunt.pending = false
	}
	if !g.skipOfferRetry(func() { t.Error("SÍ must not retry") }) {
		t.Fatal("no offer after 10 defeats")
	}
	before := cloneProgress(g.progress)
	trophies, points := g.trophyCount(), g.progress.Wallet
	g.skipAnswer(0)
	if g.skip.active || g.progress.Unlocked != before.Unlocked+1 {
		t.Fatalf("SÍ: active %v, rows %d (want %d)", g.skip.active, g.progress.Unlocked, before.Unlocked+1)
	}
	if !g.taunt.active || g.taunt.text == "" || strings.ContainsAny(g.taunt.text, "{}|") {
		t.Fatalf("no goodbye of Murrey: %+v", g.taunt.text)
	}
	idleFrames(g, int(g.taunt.dur*60)+5)
	if g.taunt.active || g.mode != ModeLevelSelect || g.menuSel != campaignSlotOf(idx)+1 {
		t.Fatalf("after the goodbye: taunt %v mode %d row %d (want the list on row %d)", g.taunt.active, g.mode, g.menuSel, campaignSlotOf(idx)+1)
	}
	if !g.partyReached(campaignAtSlot(1)) {
		t.Error("the next party is not open")
	}
	// not won: nothing of the save moved but the open rows
	after := cloneProgress(g.progress)
	after.Unlocked = before.Unlocked
	if !reflect.DeepEqual(before, after) {
		for k, v := range after.Stats {
			if before.Stats[k] != v {
				t.Errorf("stat %q: %d -> %d", k, before.Stats[k], v)
			}
		}
		t.Errorf("the save changed in something else than the open rows:\n before %+v\n after  %+v", before, after)
	}
	icon := campaignLevels[idx].icon
	if g.levelWon(idx) || g.progress.Stats["wins"] != 0 || g.progress.Stats["distinct"] != 0 || g.medalOf(icon) == medalGold ||
		g.trophyCount() != trophies || g.progress.Wallet != points || g.bonusWon(icon) || g.huntedWon() {
		t.Errorf("the passed party counts as won: won %v wins %d medal %d trophies %d->%d points %d->%d", g.levelWon(idx),
			g.progress.Stats["wins"], g.medalOf(icon), trophies, g.trophyCount(), points, g.progress.Wallet)
	}
	if levelRowsWon(&g.progress, true) != 0 || g.sthOpenFor(idx) || g.careerLevelsDone() != 0 {
		t.Error("it counts for Veterano / Imbatible / the stealth mode / the career")
	}
	// it is not the frontier any more: no more counting, no more offers there
	n := g.skipDeaths(idx)
	g.levelIdx = idx
	loseOnce(g)
	if g.skipDeaths(idx) != n || g.skip.pending {
		t.Error("a party already passed keeps counting")
	}
}

// TODOS CONTRA TI (row 5, a bonus party) can be passed too, and that does not win it: the ambient blood, which opens by winning it,
// stays locked.
func TestSkipBonusPartyDoesNotWinIt(t *testing.T) {
	g := skipGame(t, false)
	idx := campaignIdx(huntedIcon)
	row := campaignSlotOf(idx)
	if row != 4 {
		t.Fatalf("TODOS CONTRA TI is row %d", row+1)
	}
	g.progress.Unlocked, g.levelIdx = row+1, idx
	if !g.skipEligible(idx) {
		t.Fatal("the bonus party at the frontier must be eligible")
	}
	g.skipPass(idx)
	if g.progress.Unlocked != row+2 || g.huntedWon() || g.bonusWon(huntedIcon) || g.bloodUnlockedReal() || g.levelWon(idx) {
		t.Errorf("rows %d, huntedWon %v, blood unlocked %v, won %v", g.progress.Unlocked, g.huntedWon(), g.bloodUnlockedReal(), g.levelWon(idx))
	}
	g.taunt = tauntState{} // (his goodbye would load the list: not needed here)
}

// never against a boss (rows 3, 12, 19, 29), in a party already won or not the newest, in the last row, in a RETO, the daily challenge,
// stealth, the editor, the random mode, the island or hell; the four bonus parties do get it.
func TestSkipNeverWhereItMustNot(t *testing.T) {
	g := skipGame(t, false)
	var bossRows, bonusRows []int
	for s, i := range campaignSlots() {
		g.progress.Unlocked, g.levelIdx = s+1, i
		el := g.skipEligible(i)
		switch {
		case bossDefForLevel(i) != nil:
			bossRows = append(bossRows, s+1)
			if el {
				t.Errorf("row %d (%s) has a boss: no offer", s+1, campaignLevels[i].icon)
			}
			g.stat(fmt.Sprintf(skipStatFmt, i), skipEvery-1)
			g.mode = ModePlay
			g.p.dead = false
			g.die("x")
			if g.skip.pending || g.skipDeaths(i) != skipEvery-1 {
				t.Errorf("row %d: a defeat against the boss counted (pending %v)", s+1, g.skip.pending)
			}
			g.bossRun = bossRun{}
		case s+1 == campaignShown():
			if el {
				t.Errorf("the last row has nothing after it to open")
			}
		default:
			if !el {
				t.Errorf("row %d (%s) must be eligible", s+1, campaignLevels[i].icon)
			}
			if isBonusIdx(i) {
				bonusRows = append(bonusRows, s+1)
			}
		}
	}
	if fmt.Sprint(bossRows) != "[3 12 19 29]" || fmt.Sprint(bonusRows) != "[5 21 23 25]" {
		t.Errorf("boss rows %v (want 3 12 19 29), bonus rows %v (want 5 21 23 25)", bossRows, bonusRows)
	}
	idx := campaignAtSlot(3) // row 4, a plain party
	set := func() { g.progress.Unlocked, g.levelIdx = 4, idx }
	set()
	if !g.skipEligible(idx) {
		t.Fatal("row 4 as the frontier must be eligible")
	}
	for name, f := range map[string]func(){
		"won":         func() { g.progress.Stats[fmt.Sprintf("won_%d", idx)] = 1 },
		"not newest":  func() { g.progress.Unlocked = 6 },
		"RETO":        func() { g.rt = &retoRun{} },
		"RETO x3":     func() { g.challenge = true },
		"daily":       func() { g.dc = &dailyChallenge{} },
		"stealth":     func() { g.stealth = true },
		"editor":      func() { g.fromEditor = true },
		"random":      func() { g.levelIdx = campaignN + 1 },
		"island":      func() { g.levelIdx = specialJurassic },
		"hell":        func() { g.levelIdx = hellLevelIndex },
		"other party": func() { g.levelIdx = campaignAtSlot(0) },
	} {
		set()
		f()
		el := g.skipEligible(idx) || g.skipEligible(g.levelIdx)
		g.skip.pending, g.skip.idx = true, idx
		opened := g.skipOfferRetry(func() {})
		delete(g.progress.Stats, fmt.Sprintf("won_%d", idx))
		g.rt, g.dc, g.challenge, g.stealth, g.fromEditor = nil, nil, false, false, false
		if el || opened || g.skip.active {
			t.Errorf("%s: eligible %v, offer opened %v", name, el, opened)
		}
		g.skip = skipOffer{}
	}
}

// two players: the defeat of the party counts (both down), not each death.
func TestSkipTwoPlayersCountsTheDefeat(t *testing.T) {
	g := skipGame(t, true)
	if g.p2 == nil {
		t.Fatal("no player 2")
	}
	idx := g.levelIdx
	g.mode = ModePlay
	g.p.dead, g.p2.dead = false, false
	g.die("x") // J1 down, J2 goes on
	if g.mode != ModePlay || g.skipDeaths(idx) != 0 {
		t.Fatalf("one player down: mode %d, counted %d", g.mode, g.skipDeaths(idx))
	}
	g.withPlayer(g.p2, func() { g.die("y") })
	if g.mode != ModeLose || g.skipDeaths(idx) != 1 {
		t.Fatalf("both down: mode %d, counted %d", g.mode, g.skipDeaths(idx))
	}
	g.stat(fmt.Sprintf(skipStatFmt, idx), skipEvery-2)
	loseOnce(g)
	if !g.skip.pending || !g.skipOfferRetry(func() {}) {
		t.Fatal("no offer on the 10th defeat of the pair")
	}
	if q := g.skipQuestion(); !strings.Contains(q, "Queréis") && !strings.Contains(q, "you") {
		t.Errorf("the question is not the one for two: %q", q)
	}
}

// the screen of the offer: the question inside its bubble, the two buttons and the two lines of the note inside the screen with 16 px,
// nothing touching anything, on whole pixels; every phrase, both languages, one and two players, with the longest count.
func TestSkipOfferLayout(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		g := skipGame(t, two)
		img := ebiten.NewImage(screenW, screenH)
		for _, lang := range []string{"es", "en"} {
			gameLang, editorLang, uiLang = lang, lang, lang
			for li := range skipLines {
				g.skip = skipOffer{active: true, sel: 1, idx: g.levelIdx, n: 9990, line: li}
				for _, p := range skipLines[li] {
					if !strings.Contains(skipLines[0][0], "pase yo?") || p == "" {
						t.Fatalf("phrase %d: %q", li, p)
					}
				}
				_, mx, my, bx, by, bw, bh := g.skipLayout()
				lines := g.tauntWrap(g.skipQuestion(), bw-2*tauntPad)
				if len(lines) > 3 {
					t.Errorf("%s two=%v phrase %d: %d lines", lang, two, li, len(lines))
				}
				for _, l := range lines {
					if w := g.textW(l, tauntTextScale); w > bw-2*tauntPad+0.5 {
						t.Errorf("%s phrase %d: line %q is %.0f px in a bubble of %.0f", lang, li, l, w, bw-2*tauntPad)
					}
				}
				x0, y0, w0, h0 := g.skipBtnRect(0)
				x1, y1, w1, h1 := g.skipBtnRect(1)
				if y0 != y1 || x1-(x0+w0) < 16 || y0-(by+bh) < 16+finBubTail || x0 < bx || x1+w1 > bx+bw {
					t.Errorf("%s phrase %d: buttons %.0f,%.0f and %.0f,%.0f under a bubble that ends at %.0f", lang, li, x0, y0, x1, y1, by+bh)
				}
				if mx < 16 || my < 16 || bx+bw > screenW-16 || by < 16 {
					t.Errorf("%s phrase %d: Murrey at %.0f,%.0f, bubble %.0f..%.0f", lang, li, mx, my, bx, bx+bw)
				}
				textRec = &textRecorder{}
				g.drawSkipOffer(img)
				rec := textRec
				textRec = nil
				seen := map[string]bool{}
				for _, r := range rec.texts {
					if r.x != float64(int(r.x)) || r.y != float64(int(r.y)) || r.scale != float64(int(r.scale)) {
						t.Errorf("%s phrase %d: %q not on whole pixels (%v,%v x%v)", lang, li, r.s, r.x, r.y, r.scale)
					}
					ix0, iy0, ix1, iy1 := r.ink()
					if ix0 < 16 || iy0 < 16 || ix1 > screenW-16 || iy1 > screenH-16 {
						t.Errorf("%s phrase %d: %q ink %.0f,%.0f..%.0f,%.0f less than 16 px from the edge", lang, li, r.s, ix0, iy0, ix1, iy1)
					}
					seen[r.s] = true
					for i, n := range []string{skipNote1, skipNote2} {
						if r.s != tr(n) {
							continue
						}
						if iy0-(y0+h0) < 12 || (i == 1 && iy1 > screenH-16-16) {
							t.Errorf("%s phrase %d: note %d at y %.0f..%.0f (buttons end at %.0f)", lang, li, i, iy0, iy1, y0+h0)
						}
						if c := (ix0 + ix1) / 2; c < bx+bw/2-2 || c > bx+bw/2+2 {
							t.Errorf("%s phrase %d: note %d centred on %.0f, the bubble on %.0f", lang, li, i, c, bx+bw/2)
						}
					}
					for i, lbl := range []string{"SÍ", "NO"} {
						if r.s != tr(lbl) {
							continue
						}
						bx0, by0, bw0, bh0 := g.skipBtnRect(i)
						if ix0 < bx0+6 || ix1 > bx0+bw0-6 || iy0 < by0+6 || iy1 > by0+bh0-6 {
							t.Errorf("%s phrase %d: %q ink out of its button", lang, li, r.s)
						}
					}
				}
				for _, s := range []string{tr("SÍ"), tr("NO"), tr(skipNote1), tr(skipNote2)} {
					if !seen[s] {
						t.Errorf("%s phrase %d: %q not drawn", lang, li, s)
					}
				}
				_, _ = h1, w1
			}
		}
		for _, p := range skipDoneLines {
			for _, s := range p {
				if s == "" || len(g.tauntWrap(tauntResolve(s, two, 10), 600)) > 3 {
					t.Errorf("goodbye %q", s)
				}
			}
		}
		img.Deallocate()
	}
	for _, s := range []string{skipNote1, skipNote2} {
		if langDataEN[s] == "" {
			t.Errorf("%q has no English", s)
		}
	}
}
