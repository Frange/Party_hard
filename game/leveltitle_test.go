package game

import (
	"fmt"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The party card of every party (the campaign and the random venues), in Spanish and in English (v1.9.207: a box with
// the title, the small line and the objective): the box keeps >= 16 px from the HUD panel, from the "?" button and from
// the screen edges; every text is inside the box with its padding, on whole pixels, and no two texts share a row;
// short names keep the big size.
func TestLevelTitleClearOfHUD(t *testing.T) {
	snapshotLang(t)
	g := hudPlay(t, false)
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	prevLvl, prevT, prevIdx, prevObj := g.lvl, g.titleT, g.levelIdx, g.obj
	prevCh, prevSt, prevDc, prevEd := g.challenge, g.stealth, g.dc, g.fromEditor
	t.Cleanup(func() {
		g.lvl, g.titleT, g.levelIdx, g.obj = prevLvl, prevT, prevIdx, prevObj
		g.challenge, g.stealth, g.dc, g.fromEditor = prevCh, prevSt, prevDc, prevEd
	})
	g.challenge, g.stealth, g.dc, g.fromEditor = false, false, nil, false
	goals, widest := 0, 0.0
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for i, d := range levelDefs {
			g.lvl, g.levelIdx = &Level{Def: d}, i
			g.titleT = 1
			textRec = &textRecorder{}
			g.drawLevelTitle(img)
			rec := textRec
			textRec = nil
			what := fmt.Sprintf("%s %q", lang, d.Title)
			if len(rec.panels) != 1 {
				t.Errorf("%s: %d boxes drawn, want 1", what, len(rec.panels))
				continue
			}
			b := rec.panels[0]
			widest = math.Max(widest, b.w)
			if bx, by, bw, bh := g.startCardRect(); bx != b.x || by != b.y || bw != b.w || bh != b.h {
				t.Errorf("%s: startCardRect (%.0f,%.0f %.0fx%.0f) is not the box drawn (%.0f,%.0f %.0fx%.0f)", what, bx, by, bw, bh, b.x, b.y, b.w, b.h)
			}
			if b.x != math.Round(b.x) || b.y != math.Round(b.y) || b.w != math.Round(b.w) || b.h != math.Round(b.h) {
				t.Errorf("%s: box not on whole pixels (%.2f,%.2f %.2fx%.2f)", what, b.x, b.y, b.w, b.h)
			}
			if gap := b.x - (hudX + hudW); gap < 16 {
				t.Errorf("%s: box %.0f px from the HUD panel, want >= 16", what, gap)
			}
			if gap := helpBtnX - (b.x + b.w); gap < 16 {
				t.Errorf("%s: box %.0f px from the \"?\" button, want >= 16", what, gap)
			}
			if gap := trophyHudX - (b.x + b.w); gap < 16 {
				t.Errorf("%s: box %.0f px from the trophy counter, want >= 16", what, gap)
			}
			if b.y < 16 || b.y+b.h > screenH/2 {
				t.Errorf("%s: box y %.0f..%.0f (16 px from the top edge, upper half of the screen)", what, b.y, b.y+b.h)
			}
			if math.Abs(b.x+b.w/2-screenW/2) > 0.5 {
				t.Errorf("%s: box not centred (%.1f)", what, b.x+b.w/2)
			}
			if g.levelTitleBottom() != b.y+b.h {
				t.Errorf("%s: levelTitleBottom %.0f, the box ends at %.0f", what, g.levelTitleBottom(), b.y+b.h)
			}
			found, lines := false, 0
			var rows [][2]float64 // the rows of ink of every text: they must not share one
			for _, tx := range rec.texts {
				off, ink0, ink1 := 0.0, tx.y+fontInkTop*tx.scale, tx.y+(fontInkTop+fontInkRows)*tx.scale
				switch tx.kind {
				case "bigText":
					found = true
					off = pxOff(tx.scale)
					if tx.x != math.Round(tx.x) || tx.scale != math.Round(tx.scale) || tx.y != math.Round(tx.y) {
						t.Errorf("%s: title not on whole pixels (x %.2f, y %.2f, scale %.2f)", what, tx.x, tx.y, tx.scale)
					}
					ink0, ink1 = ink0-off, ink1+2*off
				case "drawText":
					lines++
					if tx.x != math.Round(tx.x) || tx.y != math.Round(tx.y) || tx.scale != 1 {
						t.Errorf("%s: line %q not on whole pixels at scale 1 (%.2f, %.2f x%.0f)", what, tx.s, tx.x, tx.y, tx.scale)
					}
					ink1++ // its shadow
				default:
					t.Errorf("%s: unexpected text %q (%s)", what, tx.s, tx.kind)
				}
				if left, right := tx.x-off, tx.x+tx.w+2*off; left < b.x+startCardPadX-0.5 || right > b.x+b.w-startCardPadX+0.5 {
					t.Errorf("%s: %q spans %.0f..%.0f, the box inside its padding is %.0f..%.0f", what, tx.s, left, right, b.x+startCardPadX, b.x+b.w-startCardPadX)
				}
				if ink0 < b.y+startCardPadY-0.5 || ink1 > b.y+b.h-startCardPadY+0.5 {
					t.Errorf("%s: %q ink rows %.0f..%.0f, the box inside its padding is %.0f..%.0f", what, tx.s, ink0, ink1, b.y+startCardPadY, b.y+b.h-startCardPadY)
				}
				for _, r := range rows {
					if ink0 < r[1]+3 && r[0] < ink1+3 {
						t.Errorf("%s: %q (rows %.0f..%.0f) within 3 px of another text (rows %.0f..%.0f)", what, tx.s, ink0, ink1, r[0], r[1])
					}
				}
				rows = append(rows, [2]float64{ink0, ink1})
			}
			if !found {
				t.Errorf("%s: no title drawn", what)
			}
			want := len(g.levelCardLines())
			if goal := g.startCardGoal(); goal != "" {
				want++
				goals++
				if !campaignRetired(i) && i < campaignN && goal != objGoalLine(d.Icon) {
					t.Errorf("%s: the objective line %q was cut (the party list says %q)", what, goal, objGoalLine(d.Icon))
				}
			} else if i < campaignN && medalLevel(d.Icon) {
				t.Errorf("%s: a medal party with no objective line on its card", what)
			}
			if lines != want {
				t.Errorf("%s: %d small lines drawn, want %d", what, lines, want)
			}
		}
	}
	if goals < 2*20 {
		t.Errorf("only %d cards with the objective line", goals)
	}
	t.Logf("widest box %.0f px of %.0f; %d cards with the objective", widest, startCardMaxW(), goals)
	if startCardMaxW() < 400 || startCardMaxW() > screenW-2*(hudX+hudW+16) {
		t.Errorf("startCardMaxW %.0f", startCardMaxW())
	}
	for _, s := range []string{guadalajaraTitle, vegasTitle, "ITALIA", "FIESTA EN CASA"} {
		if g.levelTitleScale(s) != 4 {
			t.Errorf("%q should keep the big size", s)
		}
	}
	if sc := g.levelTitleScale(alcalaTitle); g.levelTitleSpan(alcalaTitle, sc) > levelTitleRoom() {
		t.Errorf("%q at size %v does not fit in the box", alcalaTitle, sc)
	}
	// out of the campaign (RETO DE HOY, stealth, the editor, a random-mode roll) the card has no objective line
	g.lvl, g.levelIdx = &Level{Def: levelDefs[0]}, 0
	if g.startCardGoal() == "" {
		t.Fatal("the first party should show its objective")
	}
	g.stealth = true
	if s := g.startCardGoal(); s != "" {
		t.Errorf("stealth: objective line %q", s)
	}
	g.stealth, g.challenge = false, true
	if s := g.startCardGoal(); s != "" {
		t.Errorf("RETO DE HOY: objective line %q", s)
	}
	g.challenge, g.fromEditor = false, true
	if s := g.startCardGoal(); s != "" {
		t.Errorf("editor: objective line %q", s)
	}
	g.fromEditor = false
	if len(levelDefs) > campaignN {
		g.lvl, g.levelIdx = &Level{Def: levelDefs[campaignN]}, campaignN
		if s := g.startCardGoal(); s != "" {
			t.Errorf("random-mode roll: objective line %q", s)
		}
	}
}

// The DESCRIPTION message of every visible party (v1.7.0: in the message bar at the bottom, msgbar.go), in Spanish and
// in English, with and without lines of forces in the HUD: ONE box (two messages never show at once), >= 12 px from the
// HUD panel (its real height), >= 16 px from the screen edges, the text 6 px inside its box (QA
// v1.4.0: in ES the box of the PARQUE DE ATRACCIONES went over the panel).
func TestLevelTitleClearOfHUDDescBox(t *testing.T) {
	oldCornerHUD(t)
	snapshotLang(t)
	g := hudPlay(t, false)
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	prevLvl, prevT, prevMsgs, prevLh := g.lvl, g.titleT, g.msgs, g.lh
	t.Cleanup(func() { g.lvl, g.titleT, g.msgs, g.lh = prevLvl, prevT, prevMsgs, prevLh })
	g.lh.closed = true // the hint of the start has the bar first: this test looks at the news
	prevBar, prevToasts := g.bar, g.toasts
	t.Cleanup(func() { g.bar, g.toasts = prevBar, prevToasts })
	g.bar, g.toasts = msgBarState{}, nil
	barPlayersAway(t, g) // nobody under the bar
	far := func(ax, ay, aw, ah, bx, by, bw, bh, gap float64) bool {
		return ax >= bx+bw+gap || bx >= ax+aw+gap || ay >= by+bh+gap || by >= ay+ah+gap
	}
	checked, wrapped := 0, 0
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, forces := range []bool{false, true} {
			g.cops = nil
			if forces {
				for _, k := range []int{unitPolice, unitFBI, unitMilitary, unitSWAT, unitRangers} {
					g.cops = append(g.cops, &Cop{kind: k, state: cChase})
				}
			}
			for i, d := range levelDefs {
				if campaignRetired(i) || d.Intro == "" {
					continue
				}
				g.lvl = &Level{Def: d}
				g.titleT = 1
				g.msgs = []HudMsg{{d.Intro, 4}, {"¡A bailar!", 4}}
				hudRecord(g) // sets g.hud.bottom with the real height of the panel
				panelH := g.hud.bottom - 3 - hudY
				textRec = &textRecorder{}
				g.drawMsgBoxes(img)
				rec := textRec
				textRec = nil
				if len(rec.panels) != 1 {
					t.Errorf("%s %q: %d boxes drawn, want 1 (one message at a time)", lang, d.Title, len(rec.panels))
					continue
				}
				checked++
				for _, b := range g.msgBoxes() {
					if len(b.lines) > 1 {
						wrapped++
					}
					what := fmt.Sprintf("%s %q forces=%v box (%.0f,%.0f %.0fx%.0f)", lang, d.Title, forces, b.x, b.y, b.w, b.h)
					if !far(b.x, b.y, b.w, b.h, hudX, hudY, hudW, panelH, levelTitleGap) {
						t.Errorf("%s: within %.0f px of the HUD panel (bottom %.0f)", what, levelTitleGap, hudY+panelH)
					}
					if b.x < 16 || b.y < 16 || b.x+b.w > screenW-16 || b.y+b.h > screenH-16 {
						t.Errorf("%s: under 16 px from the screen edge", what)
					}
					if b.y < screenH/2 {
						t.Errorf("%s: not at the bottom of the screen", what)
					}
				}
				for _, tx := range rec.texts {
					in := false
					for _, p := range rec.panels {
						in = in || (tx.x >= p.x+6 && tx.x+tx.w <= p.x+p.w-6 && tx.y >= p.y+6 && tx.y < p.y+p.h)
					}
					if !in {
						t.Errorf("%s %q: text %q (%.0f..%.0f) not inside its box", lang, d.Title, tx.s, tx.x, tx.x+tx.w)
					}
				}
			}
		}
	}
	if checked < 4*20 {
		t.Errorf("only %d parties checked", checked)
	}
	t.Logf("%d parties checked, %d long descriptions split in lines", checked, wrapped)
}
