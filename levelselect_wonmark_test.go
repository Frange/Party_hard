package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.8.0: every row of the party list that was won (won_N > 0) shows a small check, with or without the gold medal;
// the secret island (no medal) shows it too. Margins: 16 px to the panel edge, 6 px to its own name and medal,
// 12 px to any other text. ES and EN, the longest names included, a row selected at the start, the middle and the end.
func TestLevelSelectWonMarkLayout(t *testing.T) {
	pg, pe, pu := gameLang, editorLang, uiLang
	t.Cleanup(func() { gameLang, editorLang, uiLang = pg, pe, pu })
	g := medalGame(t)
	g.progress.Unlocked = campaignN
	g.progress.Stats = map[string]int{"jp_unlocked": 1, "won_island": 1}
	g.progress.Medals = map[string]int{}
	for i := 0; i < campaignN; i++ {
		g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
	}
	for i, k := range medalLevels() {
		if i%2 == 0 {
			g.progress.Medals[k] = medalGold // won with and without medal
		}
	}
	shown := campaignShown()
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, sel := range []int{0, shown / 2, shown - 1, shown + 1} {
			auditReset(g)
			g.mode, g.menuSel = ModeLevelSelect, sel
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.Draw(img)
			img.Deallocate()
			var texts []textRect
			for _, r := range textRec.texts {
				if r.x >= 230 && r.s != "3:47" {
					texts = append(texts, r)
				}
			}
			textRec = nil
			for i := 0; i < shown+2; i++ { // the campaign rows and the island row (ALEATORIO has no mark)
				if i == shown {
					continue
				}
				cx := levelColX[i/levelRowsPerCol]
				y := levelRowY0 + float64(i%levelRowsPerCol)*levelRowDY
				pre := "  "
				if i == sel {
					pre = "> "
				}
				var label string
				medal := false
				if i == shown+1 {
					label = pre + "ISLA NUBLADA"
				} else {
					label = pre + fmt.Sprintf("%d ", i+1) + tr(levelDefs[campaignAtSlot(i)].Title)
					medal = medalLevel(levelDefs[campaignAtSlot(i)].Icon)
				}
				w := g.textW(label, 1.3)
				mx := levelWonMarkX(cx, w, medal)
				m := [4]float64{mx, y + 3, mx + wonMarkW, y + 3 + wonMarkH}
				if m[2] > 930-16 {
					t.Errorf("[%s] check of row %d ends at x %.0f: too close to the panel edge", lang, i, m[2])
				}
				if medal && mx-(levelMedalX(cx, w)+medalIconW) < 6 {
					t.Errorf("[%s] check of row %d touches its medal", lang, i)
				}
				for _, r := range texts {
					x0, y0, x1, y1 := r.ink()
					if math.Abs(r.y-y) < 1 && math.Abs(r.x+r.w/2-cx) < 2 { // its own name
						if x1 > m[0]-6 {
							t.Errorf("[%s] check of row %d is %.0f px from its name %q", lang, i, m[0]-x1, r.s)
						}
						continue
					}
					dx := math.Max(x0-m[2], m[0]-x1)
					dy := math.Max(y0-m[3], m[1]-y1)
					if dx < 12 && dy < 2 {
						t.Errorf("[%s] check of row %d is %.0f px from %q", lang, i, dx, r.s)
					}
				}
			}
		}
	}
}
