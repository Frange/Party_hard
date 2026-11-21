package game

import (
	"fmt"
	"testing"
)

// TestLevelCardBigTextFits: the card of the selected party (thumbs.go) shows its name at 2x and its objective smaller
// (1.5x or less), left aligned; every line stays inside the box with its padding, keeps clear of the picture, the medal and the
// list below, and nothing is cut, for every listed party in Spanish and English.
func TestLevelCardBigTextFits(t *testing.T) {
	g := auditGame(t)
	snapshotLang(t)
	_, fh := textMeasure(g, "Ág")
	big := 0
	total := 0
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, d := range levelDefs { // every party (also extras and retired ones): the longest texts, at a 2-digit row
			e := struct{ icon string }{d.Icon}
			special := ""
			if o := objectiveFor(d.Icon); o != nil {
				special = objLang(o.special)
			}
			L := g.levelCardLayout(fmt.Sprintf("%d %s", 25, tr(d.Title)), partySubtitle(d.Title),
				rgb(0xffffff), rgb(0xffffff), medalLevel(d.Icon), objGoalLine(d.Icon), special)
			total++
			if L.cut {
				t.Errorf("[%s] %s: the card cut a text", lang, e.icon)
			}
			if L.lines[0].scale != 2 {
				t.Errorf("[%s] %s: the title is not at 2x", lang, e.icon)
			}
			for _, l := range L.lines[1:] {
				if l.scale >= 2 {
					t.Errorf("[%s] %s: %q as big as the title", lang, e.icon, l.s) // v1.9.1: the objective is smaller than the name
				}
				if l.x != L.lines[0].x && (L.medalY < 0 || l.x != L.medalX+2*medalIconW+10) {
					t.Errorf("[%s] %s: %q is not on the left column", lang, e.icon, l.s)
				}
			}
			if L.medalY >= 0 {
				big++
				if L.medalX != L.lines[0].x || L.divY < 0 || L.divY+1+selCardGap > L.medalY {
					t.Errorf("[%s] %s: medal not aligned / divider too near", lang, e.icon)
				}
				prevEnd := 0.0
				for _, l := range L.lines {
					if l.y < L.divY && l.y+fh*l.scale > prevEnd {
						prevEnd = l.y + fh*l.scale
					}
				}
				if L.divY-prevEnd < 6 {
					t.Errorf("[%s] %s: divider only %.0f px under the subtitle", lang, e.icon, L.divY-prevEnd)
				}
			}
			for _, l := range L.lines {
				w := g.textW(l.s, l.scale)
				x0, y0, x1, y1 := l.x, l.y, l.x+w, l.y+fh*l.scale
				if x0 < levelCardX+6 || x1 > levelCardX+levelCardW-6 || y0 < levelCardY+4 || y1 > levelCardY+levelCardH-2 {
					t.Errorf("[%s] %s: %q leaves the card (%.0f,%.0f)-(%.0f,%.0f)", lang, e.icon, l.s, x0, y0, x1, y1)
				}
				if x0 < levelThumbX+thumbW+2+12 {
					t.Errorf("[%s] %s: %q is too near the picture", lang, e.icon, l.s)
				}
				if L.medalY >= 0 && y1 > L.medalY && y0 < L.medalY+medalIconH*L.medalS && x0 < L.medalX+medalIconW*L.medalS+6 {
					t.Errorf("[%s] %s: %q is on the medal", lang, e.icon, l.s)
				}
				if testing.Verbose() {
					t.Logf("[%s] %-10s x%.0f y%3.0f %q", lang, e.icon, l.scale, l.y, l.s)
				}
			}
		}
	}
	if levelCardY+levelCardH+12 > levelRowY0 {
		t.Errorf("the card (ends %.0f) is too near the list (%.0f)", levelCardY+levelCardH, levelRowY0)
	}
	if big == 0 {
		t.Errorf("no card with a medal row among %d", total)
	}
	t.Logf("font height %.0f; %d of %d cards with a medal row", fh, big, total)
}
