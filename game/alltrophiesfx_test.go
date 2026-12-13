package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func fxGame(t *testing.T) *Game {
	t.Helper()
	snapshotGlobals(t)
	snapshotLang(t)
	pinDice(t, 7)
	g := hudPlay(t, false)
	progressFrozen = true
	g.progress = cloneProgress(g.progress)
	g.allFx = allTrophiesFx{}
	t.Cleanup(func() { g.allFx = allTrophiesFx{} }) // the shared game must not keep the celebration on
	return g
}

// REGRESSION (v1.8.1): the trophy counter of the top right corner stays in the party, with 72/72 too.
func TestTrophyCounterAlwaysInParty(t *testing.T) {
	g := fxGame(t)
	for _, all := range []bool{false, true} {
		g.progress.Trophies = map[string]bool{}
		if all {
			for _, tr := range trophyList {
				g.progress.Trophies[tr.id] = true
			}
		}
		g.mode = ModePlay
		if !g.trophyHudShown() {
			t.Fatalf("all=%v: the counter is hidden in the party", all)
		}
		textRec = &textRecorder{}
		img := ebiten.NewImage(screenW, screenH)
		g.drawTrophyHud(img)
		rec := textRec
		textRec = nil
		want := "0/70"
		if all {
			want = "70/70"
		}
		found := false
		for _, tx := range rec.texts {
			if tx.s == want {
				found = true
				r, y := g.trophyRect(), tx.y
				if tx.band {
					y += bandH // recorded in stage coordinates
				}
				if tx.x < r.X || tx.x+tx.w > r.X+r.W || y < r.Y || y+tx.h > r.Y+r.H+1 {
					t.Errorf("%q leaves its box", tx.s)
				}
			}
		}
		if !found || trophyMainTotal() != 70 || len(trophyList) != 78 {
			t.Errorf("all=%v: text %q not drawn (list %d)", all, want, len(trophyList))
		}
		if trophyHudX+trophyHudW > screenW-16 || trophyHudY < 16 {
			t.Errorf("counter too close to the screen edge")
		}
	}
}

func TestAllTrophiesFxOnceOnly(t *testing.T) {
	g := fxGame(t)
	g.progress.AllTrophiesFx = 0
	g.progress.Trophies = map[string]bool{}
	for _, tr := range trophyList {
		g.progress.Trophies[tr.id] = true
	}
	// already had all: quiet boot check or no new trophy: nothing plays, flag set
	g.checkAllTrophiesFx(0, true)
	if g.allFx.on || g.progress.AllTrophiesFx != 2 {
		t.Fatalf("a save that already had everything must not celebrate (on=%v flag=%d)", g.allFx.on, g.progress.AllTrophiesFx)
	}
	// won the last one now: plays once
	g.progress.AllTrophiesFx = 0
	g.checkAllTrophiesFx(1, false)
	if !g.allFx.on || g.progress.AllTrophiesFx != 2 {
		t.Fatalf("the last trophy must start the celebration (on=%v flag=%d)", g.allFx.on, g.progress.AllTrophiesFx)
	}
	g.allFx.on = false
	g.checkAllTrophiesFx(1, false)
	if g.allFx.on {
		t.Fatal("it came a second time")
	}
	// not all yet: nothing
	g.progress.AllTrophiesFx = 0
	delete(g.progress.Trophies, legendTrophy)
	g.checkAllTrophiesFx(1, false)
	if g.allFx.on || g.progress.AllTrophiesFx != 0 {
		t.Fatal("it started with a trophy missing")
	}
}

// Through the real checkTrophies: the last trophy (the legend) is granted and the celebration starts, no block.
func TestAllTrophiesFxViaCheck(t *testing.T) {
	g := fxGame(t)
	g.progress.AllTrophiesFx = 0
	g.progress.Trophies = map[string]bool{}
	for _, tr := range trophyList {
		if tr.id != legendTrophy && !secretTrophy[tr.id] {
			g.progress.Trophies[tr.id] = true
		}
	}
	for id := range secretTrophy {
		g.progress.Trophies[id] = true
	}
	g.trophyDirty, g.trophyQuiet = true, false
	g.checkTrophies()
	if !g.progress.Trophies[legendTrophy] || !g.allFx.on {
		t.Fatalf("legend=%v fx=%v", g.progress.Trophies[legendTrophy], g.allFx.on)
	}
	for i := 0; i < int(allFxLife*60)+5; i++ {
		g.allFx.update(1.0 / 60)
	}
	if g.allFx.on {
		t.Fatal("the celebration never ends")
	}
}

func TestAllTrophiesFxDrawsInBoth(t *testing.T) {
	snapshotLang(t)
	g := fxGame(t)
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		g.allFx.start()
		g.allFx.t = 3
		textRec = &textRecorder{}
		img := ebiten.NewImage(screenW, screenH)
		g.drawAllTrophiesFx(img)
		rec := textRec
		textRec = nil
		if len(rec.texts) < 3 {
			t.Fatalf("%s: only %d texts", lang, len(rec.texts))
		}
		for _, tx := range rec.texts {
			if tx.x < allFxBoxX+6 || tx.x+tx.w > allFxBoxX+allFxBoxW-6 || tx.y < allFxBoxY+6 || tx.y+tx.h > allFxBoxY+allFxBoxH-6 {
				t.Errorf("%s: %q leaves the box", lang, tx.s)
			}
		}
	}
	// 16 px to the screen edge and clear of the HUD panel (x<212,y<92)
	if allFxBoxY < 92+12 || allFxBoxX < 16 || allFxBoxX+allFxBoxW > screenW-16 || allFxBoxY+allFxBoxH > screenH-60 {
		t.Error("box margins")
	}
}
