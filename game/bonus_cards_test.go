package game

import (
	"strings"
	"testing"
)

// v1.9.208: the objective card of the four bonus parties (all against you, WALLY, the maze, Battle Royal) states the
// objective in a full sentence, translated, and its box keeps 16 px from every edge, with 1 and 2 players.
func TestBonusObjectiveCardsClearAndTranslated(t *testing.T) {
	snapshotLang(t)
	type card struct {
		name string
		idx  int
		rect func(g *Game) Rect
		sent func(g *Game) [3]string
	}
	cards := []card{
		{"hunted", huntedIdx, func(g *Game) Rect { r, _, _ := g.bonusIntroRect(); return r }, func(g *Game) [3]string { return g.bonusIntroLines() }},
		{"wally", wallyIdx, func(g *Game) Rect { r, _, _ := g.bonusIntroRect(); return r }, func(g *Game) [3]string { return g.bonusIntroLines() }},
		{"maze", mazeIdx, func(g *Game) Rect { r, _, _ := g.mazeIntroRect(); return r }, func(g *Game) [3]string { return g.mazeIntroLines() }},
		{"royale", royaleIdx, func(g *Game) Rect { r, _ := g.royaleIntroRect(); return r }, func(g *Game) [3]string { return g.royaleIntroLines() }},
	}
	for _, c := range cards {
		for _, two := range []bool{false, true} {
			for _, lg := range []string{"es", "en"} {
				g := bonusGame(t, c.idx, two)
				setLang(t, lg)
				r := c.rect(g)
				if r.X < 16 || r.Y < 16 || r.X+r.W > screenW-16 || r.Y+r.H > screenH-16 {
					t.Errorf("%s 2p=%v %s: card %+v is not 16 px clear of the edge", c.name, two, lg, r)
				}
				ls := c.sent(g)
				for i, l := range ls {
					if strings.TrimSpace(l) == "" || strings.Contains(l, "%") {
						t.Errorf("%s %s: line %d empty or unformatted: %q", c.name, lg, i, l)
					}
				}
				if lg == "en" && (ls[1] == "" || strings.ContainsAny(ls[1], "áéíóúñ¿¡") || strings.Contains(ls[0], "MATA") || strings.Contains(ls[0], "ENCUENTRA")) {
					t.Errorf("%s: the card is not translated: %q", c.name, ls)
				}
			}
		}
	}
}
