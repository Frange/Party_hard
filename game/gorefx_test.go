package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// goreGame: the shared headless party with both experiments off and the state of them clean; everything goes back after.
func goreGame(t *testing.T) *Game {
	t.Helper()
	g := hudPlay(t, false)
	prevDbg, prevGore, prevTotal, prevTitle := g.dbg, g.gore, g.total, g.titleT
	prevRun := g.run
	t.Cleanup(func() { g.dbg, g.gore, g.total, g.titleT, g.run = prevDbg, prevGore, prevTotal, prevTitle, prevRun })
	g.dbg.goreAmb, g.dbg.goreMsg = false, false
	g.gore = goreState{}
	g.titleT = 0
	g.total = 40
	g.mode = ModePlay
	return g
}

func TestGoreOffTicksNothing(t *testing.T) {
	g := goreGame(t)
	g.run.kills[0][kcKnife] = 30
	g.goreTick(1.0 / 60)
	scr := ebiten.NewImage(screenW, screenH)
	defer scr.Deallocate()
	g.drawGoreToast(scr)
	if _, _, _, _, ok := g.goreToastRect(); ok {
		t.Error("messages off: there is a sign")
	}
	if g.gore.inited || g.gore.toastN != 0 {
		t.Errorf("both off: state was touched %+v", g.gore)
	}
}

func TestGoreMessageComesExactlyEveryTenKills(t *testing.T) {
	g := goreGame(t)
	g.dbg.goreMsg = true
	for k := 0; k <= 45; k++ {
		g.run.kills[0][kcKnife] = k
		g.goreTick(1.0 / 60)
		want := 0
		if k >= 10 {
			want = (k / 10) * 10
		}
		// the sign shows from the kill 10 on and is replaced at 20, 30...
		if k < 10 && g.gore.toastN != 0 {
			t.Fatalf("a sign at %d kills", k)
		}
		if k >= 10 && g.gore.toastN != want {
			t.Fatalf("at %d kills the sign names %d, want %d", k, g.gore.toastN, want)
		}
	}
	// it goes away after its life and does not come back with the same count
	for i := 0; i < int(goreToastLife*60)+5; i++ {
		g.goreTick(1.0 / 60)
	}
	if g.gore.toastN != 0 {
		t.Errorf("the sign did not leave (%d)", g.gore.toastN)
	}
	// a kill of the second player counts too
	g.run.kills[1][kcKnife] = 5
	g.goreTick(1.0 / 60)
	if g.gore.toastN != 50 {
		t.Errorf("45 + 5 kills of two players: sign %d, want 50", g.gore.toastN)
	}
}

func TestGoreMessageTextEscalatesAndIsTranslated(t *testing.T) {
	snapshotLang(t)
	seen := map[string]bool{}
	for n := 10; n <= 100; n += 10 {
		s := goreToastText(n)
		if s == "" || seen[s] {
			t.Errorf("%d: %q empty or repeated", n, s)
		}
		seen[s] = true
		uiLang = "en"
		en := tr(s)
		uiLang = "es"
		if en == s {
			t.Errorf("%q has no English text", s)
		}
	}
}

func TestGoreMessageFitsTheScreenClearOfTheHUD(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		for _, two := range []bool{false, true} {
			g := goreGame(t)
			if two {
				g = hudPlay(t, true)
				g.dbg.goreAmb, g.dbg.goreMsg = false, false
				g.gore = goreState{}
				g.titleT = 0
			}
			gameLang, editorLang, uiLang = lang, lang, lang
			g.dbg.goreMsg = true
			for n := 10; n <= 100; n += 10 {
				g.gore.toastN, g.gore.toastT, g.gore.inited = n, 0.5, true
				g.gore.level, g.gore.lastT = g.levelIdx, g.time
				x, y, w, h, ok := g.goreToastRect()
				if !ok {
					t.Fatalf("%s %d: no sign", lang, n)
				}
				if x < 16 || y < 16 || x+w > screenW-16 || y+h > screenH-16 {
					t.Errorf("%s %d: sign %.0f,%.0f %.0fx%.0f closer than 16 px to the edge", lang, n, x, y, w, h)
				}
				ph := g.hud.bottom - 3 - hudY
				for name, r := range map[string][4]float64{
					"HUD panel":  {hudX, hudY, hudW, ph},
					"help":       {helpBtnX, helpBtnY, helpBtnW, helpBtnH},
					"trophy":     {trophyHudX, trophyHudY, trophyHudW, trophyHudH},
					"stars":      {screenW/2 - 40, 16, 80, 10},
					"phone":      {screenW - 90, 40, 80, 80},
					"stealth":    {650, 34, 290, 54},
					"key strip":  {0, screenH - 26, screenW, 26},
					"controls 2": {0, screenH - 64, screenW, 64},
				} {
					if (name == "key strip" || name == "controls 2") && y+h > r[1] && y < r[1]+r[3] && y > screenH/2 {
						t.Errorf("%s %d: sign overlaps the %s", lang, n, name)
					}
					if name != "key strip" && name != "controls 2" && rectsHit(x, y, w, h, r[0], r[1], r[2], r[3]) {
						t.Errorf("%s %d: sign %.0f,%.0f %.0fx%.0f overlaps the %s", lang, n, x, y, w, h, name)
					}
				}
				if g.barPlayerNear(x, y, w, h, 8) {
					t.Errorf("%s %d: sign over a player", lang, n)
				}
				// the text is inside the box and 4 px of paper above and below the ink
				textRec = &textRecorder{}
				img := ebiten.NewImage(screenW, screenH)
				g.drawGoreToast(img)
				rec := textRec
				textRec = nil
				img.Deallocate()
				if len(rec.texts) != 1 {
					t.Fatalf("%s %d: %d texts", lang, n, len(rec.texts))
				}
				tx := rec.texts[0]
				if tx.x < x || tx.x+tx.w > x+w {
					t.Errorf("%s %d: text %q [%.0f..%.0f] leaves the box [%.0f..%.0f]", lang, n, tx.s, tx.x, tx.x+tx.w, x, x+w)
				}
			}
		}
	}
}

func TestGoreMessageWaitsForPopups(t *testing.T) {
	g := goreGame(t)
	g.dbg.goreMsg = true
	g.gore.toastN, g.gore.toastT, g.gore.inited = 10, 0.5, true
	g.gore.level, g.gore.lastT = g.levelIdx, g.time
	_, y0, _, _, _ := g.goreToastRect()
	g.rec.q = append(g.rec.q, recToast{head: "R", sub: "x", life: 4})
	defer func() { g.rec.q = nil }()
	x, y, w, h, _ := g.goreToastRect()
	rx, ry, rw, rh := g.recToastRect(g.rec.q[0])
	rr := image.Rect(int(rx), int(ry), int(rx+rw), int(ry+rh))
	if image.Rect(int(x), int(y), int(x+w), int(y+h)).Overlaps(rr) {
		t.Errorf("the sign (y %.0f, was %.0f) overlaps the record pop-up %v", y, y0, rr)
	}
	g.titleT = 2
	if _, _, _, _, ok := g.goreToastRect(); ok {
		t.Error("the sign shows over the big title of the party")
	}
}
