package game

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// retoGame: the shared headless game in a party, with the RETO state and the progress fields put back afterwards.
func retoGame(t *testing.T) *Game {
	t.Helper()
	g := auditGame(t)
	auditPlay(g, false)
	pIn, pCur, pLast := g.progress.RetoIn, g.progress.RetoCur, g.progress.RetoLast
	prevDice, prevForce, prevFrozen := retoDice, retoForce, progressFrozen
	daily, retos := g.progress.Stats["daily"], g.progress.Stats["retos"]
	progressFrozen = true
	prevLH, prevSB := g.lh, g.sb
	t.Cleanup(func() {
		g.lh, g.sb = prevLH, prevSB
		g.progress.RetoIn, g.progress.RetoCur, g.progress.RetoLast = pIn, pCur, pLast
		retoDice, retoForce, progressFrozen = prevDice, prevForce, prevFrozen
		g.progress.Stats["daily"], g.progress.Stats["retos"] = daily, retos
		g.rt, g.toasts, g.run = nil, nil, runStats{}
		g.policeCalled = false
		g.mode = ModeMenu
	})
	g.progress.RetoIn, g.progress.RetoCur, g.progress.RetoLast = 0, "", ""
	return g
}

// retoParty: what startLevel does for the RETO, without the heavy load: a new party in progress.
func retoParty(g *Game) {
	g.run, g.rt, g.toasts = runStats{}, nil, nil
	g.policeCalled, g.stars, g.time, g.endTime = false, 0, 0, 0
	g.mode = ModePlay
	g.lh.closed = true // no level hint plate and no start marker: the card comes at once
	g.sb.t = 1e9
	g.retoBegin()
	if g.rt != nil && len(g.toasts) != 0 {
		panic("the RETO card came before the start marker / hint plate were gone")
	}
	g.retoTick()
}

// A RETO every 2 or 3 parties (both happen), never the same one twice in a row, and the plain parties in between.
func TestRetoEvery2or3NoRepeat(t *testing.T) {
	g := retoGame(t)
	retoDice = rand.New(rand.NewSource(7))
	var withReto []int
	last := ""
	gaps := map[int]bool{}
	for n := 0; n < 200; n++ {
		retoParty(g)
		if g.rt == nil {
			continue
		}
		id := g.rt.def().id
		if id == last {
			t.Fatalf("party %d: the RETO %q twice in a row", n, id)
		}
		if len(g.toasts) != 1 || g.toasts[0].reto != g.rt.idx+1 || g.toasts[0].retoDone {
			t.Fatalf("party %d: no start card for the RETO (%+v)", n, g.toasts)
		}
		last = id
		if len(withReto) > 0 {
			gaps[n-withReto[len(withReto)-1]] = true
		}
		withReto = append(withReto, n)
		g.endTime = 1
		g.retoWin() // won: over (met or not)
		if g.progress.RetoCur != "" || g.progress.RetoLast != id {
			t.Fatalf("after the win: cur %q last %q", g.progress.RetoCur, g.progress.RetoLast)
		}
	}
	for gap := range gaps {
		if gap != 2 && gap != 3 {
			t.Errorf("a RETO came after %d parties (want every 2 or 3)", gap)
		}
	}
	if !gaps[2] || !gaps[3] {
		t.Errorf("gaps seen %v: want both 2 and 3", gaps)
	}
	if len(withReto) < 200/3 {
		t.Errorf("only %d RETOs in 200 parties", len(withReto))
	}
}

// A lost party keeps the RETO armed: the next party brings the same one, and no plain party is counted.
func TestRetoLostPartyKeepsIt(t *testing.T) {
	g := retoGame(t)
	retoParty(g)
	if g.rt == nil {
		t.Fatal("an old save (RetoIn 0) gets no RETO in its next party")
	}
	id := g.rt.def().id
	retoParty(g) // lost / left: no retoWin
	if g.rt == nil || g.rt.def().id != id {
		t.Fatalf("the RETO %q did not wait for the next party", id)
	}
}

// The points: once, only when it was met and the party won, after the x5, in the newspaper; the old "daily" stat too.
func TestRetoPointsOnce(t *testing.T) {
	g := retoGame(t)
	i, _ := retoByID("fantasma")
	retoForce = i + 1
	retoParty(g)
	g.points = 1000
	g.time, g.endTime = 100, 100
	g.retoTick()
	fin := g.previewFinish()
	if fin.reto != retoBank[i].pts || fin.total != 1000+fin.complete+fin.unseen+fin.speed+fin.reto {
		t.Fatalf("met RETO: reto %d total %d (%+v)", fin.reto, fin.total, fin)
	}
	d0 := g.progress.Stats["daily"]
	g.finishScore()
	g.retoWin()
	g.retoWin() // twice: nothing more
	if g.progress.Stats["daily"] != d0+1 || g.progress.Stats["retos"] < 1 {
		t.Errorf("stats daily %d (was %d) retos %d", g.progress.Stats["daily"], d0, g.progress.Stats["retos"])
	}
	if g.run.fin.reto != retoBank[i].pts {
		t.Errorf("the final breakdown has reto %d", g.run.fin.reto)
	}
	found := false
	for _, r := range g.paperDataNow().score {
		if r[0] == tr("Reto cumplido") {
			found = true
		}
	}
	if !found {
		t.Error("the newspaper does not show the RETO points")
	}
	// broken: seen killing -> no points, red chip
	retoParty(g)
	g.run.seen[0] = 1
	g.retoTick()
	if s, _ := g.retoChip(); s != "RETO FALLADO" || g.previewFinish().reto != 0 {
		t.Errorf("a broken RETO: chip %q points %d", s, g.previewFinish().reto)
	}
}

// Each kind of condition reads the right counter.
func TestRetoConditions(t *testing.T) {
	g := retoGame(t)
	force := func(id string) {
		i, ok := retoByID(id)
		if !ok {
			t.Fatalf("no RETO %q", id)
		}
		retoForce = i + 1
		retoParty(g)
	}
	force("calma")
	g.time = 50
	g.run.kills[0][kcKnife] = 1
	g.retoTick()
	if g.rt.state != rsFailed {
		t.Error("calma: a kill at 0:50 does not fail it")
	}
	force("calma")
	g.time = retoCalmS + 1
	g.retoTick()
	g.run.kills[0][kcKnife] = 3
	g.retoTick()
	if g.rt.state != rsSafe || len(g.toasts) != 2 || !g.toasts[1].retoDone {
		t.Errorf("calma: after 2:00 it is not safe or no 'done' card (state %d, toasts %d)", g.rt.state, len(g.toasts))
	}
	force("cadena")
	g.run.chainMax[0] = 4
	g.retoTick()
	if s, _ := g.retoChip(); s != "RETO 4/5" {
		t.Errorf("cadena chip %q", s)
	}
	g.run.chainMax[0] = 5
	g.retoTick()
	if !g.retoMet() {
		t.Error("cadena 5 not met")
	}
	force("pasito")
	g.p.running = true
	g.retoTick()
	if g.rt.state != rsFailed {
		t.Error("pasito: running does not fail it")
	}
	g.p.running = false
	force("sirenas")
	g.policeCalled = true
	g.retoTick()
	if g.retoMet() {
		t.Error("sirenas: met with the police called")
	}
	force("expres")
	g.time = retoFastS + 1
	g.retoTick()
	if g.retoMet() {
		t.Error("expres: met after 4:00")
	}
	force("limpieza")
	g.rt.hid = 3
	g.retoTick()
	if !g.retoMet() {
		t.Error("limpieza: 3 hidden bodies not met")
	}
}

// No RETO in STEALTH, and the bank: 8-12 challenges, points that grow with the difficulty, short ES/EN texts.
func TestRetoBankAndStealth(t *testing.T) {
	g := retoGame(t)
	g.stealth = true
	retoParty(g)
	g.stealth = false
	if g.rt != nil {
		t.Error("a RETO in STEALTH")
	}
	if n := len(retoBank); n < 8 || n > 12 {
		t.Errorf("%d RETOs, want 8-12", n)
	}
	pu := uiLang
	t.Cleanup(func() { uiLang = pu })
	seen := map[string]bool{}
	for _, d := range retoBank {
		if seen[d.id] {
			t.Errorf("RETO %q twice", d.id)
		}
		seen[d.id] = true
		if d.pts < 250 || d.pts > 800 {
			t.Errorf("%s: %d points", d.id, d.pts)
		}
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			if len([]rune(tr(d.desc))) > 48 {
				t.Errorf("%s [%s]: %q longer than 48", d.id, lang, tr(d.desc))
			}
			if lang == "en" && (tr(d.desc) == d.desc || tr(d.name) == d.name && d.name != "Fantasma") {
				t.Errorf("%s: not translated (%q / %q)", d.id, tr(d.name), tr(d.desc))
			}
		}
	}
}

// The card: inside the screen, clear of the HUD panel, the text inside the pill with >= 6 px, ES and EN.
func TestRetoCardLayout(t *testing.T) {
	oldCornerHUD(t)
	g := retoGame(t)
	pu, pg := uiLang, gameLang
	t.Cleanup(func() { uiLang, gameLang = pu, pg; textRec = nil })
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	for _, lang := range []string{"es", "en"} {
		uiLang, gameLang = lang, lang
		for i := range retoBank {
			for _, done := range []bool{false, true} {
				tt := trophyToast{reto: i + 1, retoDone: done, t: 2, lvl: g.lvl}
				g.toasts = []trophyToast{tt}
				g.lh.closed = true   // the hint of the start would have the bar first
				barPlayersAway(t, g) // nobody under the bar
				textRec = &textRecorder{}
				g.drawMsgBar(img) // v1.7.0: the card is in the message bar at the bottom (msgbar.go)
				x, w := g.bar.rect[0], g.bar.rect[2]
				if !g.bar.drawn || x < 16 || x+w > screenW-16 || g.bar.rect[1] < screenH/2 {
					t.Errorf("[%s] %s: the card is not in the bar at the bottom: %v", lang, retoBank[i].id, g.bar.rect)
				}
				if len(textRec.texts) != 2 {
					t.Fatalf("[%s] %d texts", lang, len(textRec.texts))
				}
				for _, r := range textRec.texts {
					if r.x < x+6 || r.x+r.w > x+w-6 {
						t.Errorf("[%s] %q leaves the card (%.0f..%.0f in %.0f..%.0f)", lang, r.s, r.x, r.x+r.w, x, x+w)
					}
				}
				textRec = nil
			}
		}
	}
}

// The party list: no RETO DE HOY button any more; the RETO line instead, and the menu never selects the old button.
func TestRetoMenuLine(t *testing.T) {
	g := retoGame(t)
	g.progress.RetoIn = 2
	if l := g.retoMenuLine(); !strings.Contains(l, "3") {
		t.Errorf("menu line %q", l)
	}
	g.progress.RetoIn = 0
	g.progress.RetoCur = "fantasma"
	if l := g.retoMenuLine(); !strings.Contains(l, "Fantasma") {
		t.Errorf("menu line %q", l)
	}
	textRec = &textRecorder{}
	t.Cleanup(func() { textRec = nil })
	g.mode, g.menuSel = ModeLevelSelect, 0
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	g.Draw(img)
	for _, r := range textRec.texts {
		if strings.Contains(r.s, tr("RETO DE HOY")) {
			t.Errorf("the party list still shows %q", r.s)
		}
	}
}
