package game

import (
	"fmt"
	"strings"
	"testing"
)

func TestComplPercentPure(t *testing.T) {
	p := func(got, all int) complPart { return complPart{"1 x", "%d x", got, all} }
	cases := []struct {
		parts []complPart
		want  int
	}{
		{nil, 0},
		{[]complPart{p(0, 10), p(0, 10)}, 0},
		{[]complPart{p(5, 10), p(10, 10)}, 75},
		{[]complPart{p(303, 304), p(50, 50)}, 99}, // almost: never rounds up to 100
		{[]complPart{p(304, 304), p(50, 50), p(0, 0)}, 100},
		{[]complPart{p(999, 304)}, 100}, // over the total is clamped
	}
	for i, c := range cases {
		if got := complPercent(c.parts); got != c.want {
			t.Errorf("case %d: %d%%, want %d%%", i, got, c.want)
		}
	}
	m := complMissing([]complPart{p(0, 5), {"1 y", "%d y", 0, 20}, p(3, 3), {"1 z", "%d z", 19, 20}}, 2)
	if len(m) != 2 || m[0] != "20 y" || m[1] != "5 x" {
		t.Errorf("complMissing = %v", m)
	}
	if m := complMissing([]complPart{{"1 y", "%d y", 19, 20}}, 4); len(m) != 1 || m[0] != "1 y" {
		t.Errorf("singular: %v", m)
	}
}

func TestComplRealPartsSane(t *testing.T) {
	g := layerGame(t, false)
	parts := g.complParts()
	if len(parts) != 7 {
		t.Fatalf("%d parts", len(parts))
	}
	for _, p := range parts {
		if p.all <= 0 || p.got < 0 || p.got > p.all {
			t.Errorf("part %q: %d / %d", p.many, p.got, p.all)
		}
	}
	if pc := complPercent(parts); pc < 0 || pc > 100 {
		t.Errorf("percent %d", pc)
	}
}

// the block of the main menu is ONE line (v1.9.207): the percentage. Top right, 16 px under the trophy counter and 16 px from the right
// edge, in both languages; what is missing is not there any more.
func TestComplBlockIsOneLine(t *testing.T) {
	g := auditGame(t)
	snapshotLang(t)
	pt := g.progress.MenuTier
	t.Cleanup(func() { g.progress.MenuTier = pt; complCache.parts = nil; auditReset(g) })
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		auditReset(g)
		g.mode = ModeMenu
		g.progress.MenuTier = tierNormal
		parts := g.complParts()
		title := g.complTitle(parts)
		if pc := complPercent(parts); pc < 100 && title != tr(fmt.Sprintf("COMPLETADO %d%%", pc)) {
			t.Errorf("[%s] title %q with %d%%", lang, title, pc)
		}
		n := 0
		for _, r := range drawRec(g) {
			if strings.HasPrefix(r.s, tr("Faltan:")) || strings.HasPrefix(r.s, tr("Nuevo:")) {
				t.Errorf("[%s] the main menu still lists what is missing: %q", lang, r.s)
			}
			if r.s == title {
				n++
				x0, y0, x1, y1 := r.ink()
				if x0 < complRight-g.textW(title, 1)-complPad-1 || x1 > complRight-complPad+1 || y0 < complY || y1 > complY+complPitch {
					t.Errorf("[%s] %q drawn at %.0f,%.0f..%.0f,%.0f, out of its box", lang, title, x0, y0, x1, y1)
				}
			}
		}
		if n != 1 {
			t.Errorf("[%s] the title %q is drawn %d times", lang, title, n)
		}
	}
	if l := g.complTitle([]complPart{{"1 x", "%d x", 5, 5}}); l != "100 %" {
		t.Errorf("100%%: %q", l)
	}
	if screenW-complRight < 16 || (complY-3)-(trophyHudY+trophyHudH) < 16 {
		t.Errorf("margins: right %v, under the counter %v", screenW-complRight, (complY-3)-(trophyHudY+trophyHudH))
	}
}

// what is missing is a line of the header of the OBJETIVOS window: the biggest gaps first, cut to the room there is, in every tab, 16 px
// from the title and from the counter of the tab (the longest one is the one of TROFEOS), in both languages and with the biggest numbers.
func TestComplBreakdownInGoalsHeader(t *testing.T) {
	g := auditGame(t)
	snapshotLang(t)
	pt, tab := g.progress.MenuTier, g.trophyTab
	t.Cleanup(func() { g.progress.MenuTier, g.trophyTab = pt, tab; complCache.parts = nil; auditReset(g) })
	big := []complPart{{"1 fiesta", "%d fiestas", 0, 999}, {"1 personaje", "%d personajes", 0, 999}, {"1 VIP", "%d VIPs", 0, 999},
		{"1 asesino", "%d asesinos", 0, 999}, {"1 policía", "%d policías", 0, 999}, {"1 trofeo", "%d trofeos", 0, 999}, {"1 de tienda", "%d de tienda", 0, 999}}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		g.progress.MenuTier = tierNormal
		if l := g.complBreakdown([]complPart{{"1 x", "%d x", 5, 5}}, 400); l != "" {
			t.Errorf("[%s] nothing missing gives %q", lang, l)
		}
		if l := g.complBreakdown(big, 400); !strings.HasPrefix(l, tr("Faltan:")+" ") || g.textW(l, 1) > 400 || strings.Count(l, "·") < 2 {
			t.Errorf("[%s] breakdown %q (%.0f px)", lang, l, g.textW(l, 1))
		}
		if l := g.complBreakdown(big, 10); l != tr("Faltan:")+" "+tr("999 fiestas") {
			t.Errorf("[%s] with no room the first gap alone must stay: %q", lang, l)
		}
		g.progress.MenuTier = tierGold
		if l := g.complBreakdown([]complPart{{"1 trofeo", "%d trofeos", 59, 60}}, 400); l != tr("Nuevo:")+" "+tr("1 trofeo") {
			t.Errorf("[%s] after the gold: %q", lang, l)
		}
		g.progress.MenuTier = tierNormal
		for tab := 0; tab < tabCount; tab++ {
			auditReset(g)
			g.mode = ModeTrophies
			g.trophyTab = tab
			complCache.parts = big
			complCache.frame = 1 // (the cache is read 29 more frames)
			want, wx := g.goalMissingLine()
			if want == "" {
				t.Fatalf("[%s] no line", lang)
			}
			var line, title, counter *textRect
			recs := drawRec(g)
			for i := range recs {
				r := &recs[i]
				switch {
				case r.s == want:
					line = r
				case r.s == tr("OBJETIVOS") && r.y == goalHeadY:
					title = r
				case r.y == goalHeadY && r.x >= 700 && strings.Contains(r.s, " / "):
					counter = r
				}
			}
			if line == nil || title == nil || counter == nil {
				t.Fatalf("[%s] tab %d: line %v title %v counter %v", lang, tab, line != nil, title != nil, counter != nil)
			}
			lx0, _, lx1, _ := line.ink()
			_, _, tx1, _ := title.ink()
			cx0, _, cx1, _ := counter.ink()
			if line.x != wx || lx0-tx1 < goalHeadGap-1 || cx0-lx1 < goalHeadGap {
				t.Errorf("[%s] tab %d: %q at %.0f..%.0f, title ends %.0f, counter %q starts %.0f", lang, tab, want, lx0, lx1, tx1, counter.s, cx0)
			}
			if trophyCloseX-cx1 < 16 {
				t.Errorf("[%s] tab %d: the counter %q ends at %.0f, %0.f px from the close button", lang, tab, counter.s, cx1, trophyCloseX-cx1)
			}
		}
	}
}

// v1.9.207: "MODO BÁSICO" is not drawn while the basic mode is the only one the player has (its slogan stays); the other modes show
// their name as before, and the basic one shows it once another mode was reached.
func TestBasicModeNameHiddenUntilAnotherMode(t *testing.T) {
	g := auditGame(t)
	snapshotLang(t)
	pt, pl := g.progress.MenuTier, twoPlayerMode
	t.Cleanup(func() { g.progress.MenuTier, g.dbg.tier, twoPlayerMode = pt, 0, pl; auditReset(g) })
	const slogan = "Nadie te dejó dormir. Ahora nadie saldrá de la fiesta."
	drawn := func(s string) bool {
		for _, r := range drawRec(g) {
			if r.s == tr(s) {
				return true
			}
		}
		return false
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, two := range []bool{false, true} {
			auditReset(g)
			twoPlayerMode = two
			g.mode = ModeMenu
			// a new game, as the player sees it (no override): the real mode is the basic one and there is no other
			g.dbg.tier, g.progress.MenuTier = 0, tierNormal
			if g.menuTier() != tierNormal {
				t.Skipf("the shared save is past the basic mode (tier %d)", g.menuTier())
			}
			if drawn("MODO BÁSICO") || !drawn(slogan) {
				t.Errorf("%s two=%v new game: name drawn %v, slogan drawn %v (want false, true)", lang, two, drawn("MODO BÁSICO"), drawn(slogan))
			}
			// the same save through the override of a capture: still nothing to tell it from
			g.dbg.tier = tierNormal + 1
			if drawn("MODO BÁSICO") {
				t.Errorf("%s two=%v: the name shows with no other mode reached", lang, two)
			}
			// another mode was reached: the basic one (seen from DEBUG) has its name, and the others theirs
			g.progress.MenuTier = tierBronze
			if !drawn("MODO BÁSICO") || !drawn(slogan) {
				t.Errorf("%s two=%v: with bronze reached the basic mode must show its name and slogan", lang, two)
			}
			for tier := tierBronze; tier <= tierGold; tier++ {
				g.dbg.tier = tier + 1
				if !drawn(menuModeName(tier)) {
					t.Errorf("%s two=%v: %s not drawn", lang, two, menuModeName(tier))
				}
			}
			g.dbg.tier, g.progress.MenuTier = 0, tierBronze
			if !drawn("MODO BRONCE") {
				t.Errorf("%s two=%v: the real bronze mode lost its name", lang, two)
			}
		}
	}
}
