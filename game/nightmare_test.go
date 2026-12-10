package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// the card of the party list: the four bonus parties (rows 5, 21, 23 and 25) open their subtitle with the word "PESADILLA" in its own
// colour, the rest of the line right after it; no other party has it; nothing is cut; ES and EN.
func TestNightmareTagOnTheFourBonusCards(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	pu := g.progress.Unlocked
	t.Cleanup(func() { g.progress.Unlocked = pu; auditReset(g) })
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		auditReset(g)
		g.progress.Unlocked = 99
		shown := campaignShown()
		tag := tr(nightmareTag)
		if want := map[string]string{"es": "PESADILLA", "en": "NIGHTMARE"}[lang]; tag != want {
			t.Fatalf("%s: the tag reads %q", lang, tag)
		}
		var rows []int
		for sel := 0; sel < shown; sel++ {
			idx := campaignAtSlot(sel)
			L, _, ok := g.levelCardFor(sel, shown)
			if !ok {
				t.Fatalf("%s row %d: no card", lang, sel+1)
			}
			var tagLine, rest *cardLine
			for i := range L.lines {
				l := &L.lines[i]
				switch {
				case l.s == tag:
					tagLine = l
				case strings.HasPrefix(l.s, " · ") && tagLine != nil && l.y == tagLine.y:
					rest = l
				case strings.Contains(l.s, tag):
					t.Errorf("%s row %d: the tag is inside the line %q", lang, sel+1, l.s)
				}
			}
			if !isBonusIdx(idx) {
				if tagLine != nil {
					t.Errorf("%s row %d (%s): a plain party with the tag", lang, sel+1, levelDefs[idx].Icon)
				}
				continue
			}
			rows = append(rows, sel+1)
			if tagLine == nil || rest == nil {
				t.Fatalf("%s row %d (%s): tag %v, rest of the subtitle %v", lang, sel+1, levelDefs[idx].Icon, tagLine != nil, rest != nil)
			}
			if tagLine.col != nightmareCol || tagLine.scale != 1 || rest.x != tagLine.x+g.textW(tag, 1) {
				t.Errorf("%s row %d: tag %+v, rest %+v", lang, sel+1, *tagLine, *rest)
			}
			if !strings.HasPrefix(tag+rest.s, tag+" · ") || !strings.HasPrefix(tr(nightmareTag)+" · "+partySubtitle(levelDefs[idx].Title), tag+rest.s) {
				t.Errorf("%s row %d: the subtitle reads %q", lang, sel+1, tag+rest.s)
			}
			if right := rest.x + g.textW(rest.s, 1); L.cut || right > levelCardX+levelCardW-levelCardPad+0.5 || tagLine.x < levelCardX+levelCardPad {
				t.Errorf("%s row %d: the subtitle is cut or leaves the card (ends at %.0f)", lang, sel+1, right)
			}
		}
		if fmt.Sprint(rows) != "[5 21 23 25]" {
			t.Errorf("%s: bonus rows with the tag %v, want 5 21 23 25", lang, rows)
		}
	}
}

// his line under the objective card of each of the four: registered in both languages, short, in a box centred under the card, 16 px
// below it and 16 px inside the screen, with 1 and 2 players; drawn only while a card is up.
func TestNightmareLineUnderTheObjectiveCard(t *testing.T) {
	snapshotLang(t)
	g := auditGame(t)
	pb, pm, pr, pmode, ptwo := g.bonus, g.maze, g.royale, g.mode, g.p2
	t.Cleanup(func() { g.bonus, g.maze, g.royale, g.mode, g.p2 = pb, pm, pr, pmode, ptwo; auditReset(g) })
	if len(nightmareLines) != 4 {
		t.Fatalf("%d lines for the four bonus parties", len(nightmareLines))
	}
	for icon, p := range nightmareLines {
		if !isBonusIcon(icon) || langDataEN[p[0]] != p[1] {
			t.Errorf("%s: %q / %q", icon, p[0], langDataEN[p[0]])
		}
		for _, s := range p {
			if n := len([]rune(s)); n == 0 || n > 48 {
				t.Errorf("%q: %d characters (max 48)", s, n)
			}
		}
	}
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	set := func(icon string) {
		g.bonus, g.maze, g.royale = nil, nil, nil
		switch icon {
		case huntedIcon, wallyIcon:
			g.bonus = &bonusState{kind: icon, introT: 1}
		case mazeIcon:
			g.maze = &mazeState{introT: 1}
		case royaleIcon:
			g.royale = &royaleState{introT: 1}
		}
	}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		for _, two := range []bool{false, true} {
			g.p2 = nil
			if two {
				g.p2 = g.p
			}
			for icon, p := range nightmareLines {
				set(icon)
				g.mode = ModePlay
				ctx := fmt.Sprintf("%s two=%v %s", lang, two, icon)
				card, ic, ok := g.nightmareCard()
				if !ok || ic != icon {
					t.Fatalf("%s: card up %v for %q", ctx, ok, ic)
				}
				x, y, w, h, line, fits := g.nightmareLineRect(card, icon)
				if !fits || line != p[0] {
					t.Fatalf("%s: the line does not fit under the card (%.0f,%.0f %.0fx%.0f)", ctx, x, y, w, h)
				}
				if y-(card.Y+card.H) < 16 || x < 16 || x+w > screenW-16 || y+h > screenH-16 {
					t.Errorf("%s: box %.0f,%.0f %.0fx%.0f under a card that ends at %.0f", ctx, x, y, w, h, card.Y+card.H)
				}
				if mid := x + w/2; mid < card.X+card.W/2-1 || mid > card.X+card.W/2+1 {
					t.Errorf("%s: the box is centred on %.0f, the card on %.0f", ctx, mid, card.X+card.W/2)
				}
				textRec = &textRecorder{}
				g.drawNightmareLine(img)
				rec := textRec
				textRec = nil
				if len(rec.texts) != 1 || rec.texts[0].s != tr(p[0]) {
					t.Fatalf("%s: drawn %+v", ctx, rec.texts)
				}
				r := rec.texts[0]
				x0, y0, x1, y1 := r.ink()
				if x0 < x+6 || x1 > x+w-6 || y0 < y+4 || y1 > y+h-4 || r.x != float64(int(r.x)) || r.y != float64(int(r.y)) || r.scale != 1 {
					t.Errorf("%s: ink %.0f,%.0f..%.0f,%.0f in the box %.0f,%.0f %.0fx%.0f", ctx, x0, y0, x1, y1, x, y, w, h)
				}
				// the card went away, or the party is not being played: nothing
				g.mode = ModeLose
				textRec = &textRecorder{}
				g.drawNightmareLine(img)
				n := len(textRec.texts)
				g.mode = ModePlay
				g.bonus, g.maze, g.royale = nil, nil, nil
				g.drawNightmareLine(img)
				n += len(textRec.texts)
				textRec = nil
				if n != 0 {
					t.Errorf("%s: drawn without a card", ctx)
				}
			}
		}
	}
}
