package game

import (
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PESADILLA (v1.9.207). The four odd parties of the campaign (TODOS CONTRA TI, ENCUENTRA AL DISTINTO, LABERINTONTO and BATTLE ROYAL)
// had no place in the story. They are nightmares: he has not slept and he dreams of the party. Nothing else is told and nothing
// new is shown: a small word "PESADILLA" on the card of those four in the party list, and one short line of his under the
// objective card that opens each of them. No new scene, and Murrey does not present anything.
// ---------------------------------------------------------------------------

// nightmareTag: the word of the card of the party list (Spanish; tr() gives the English one).
const nightmareTag = "PESADILLA"

// nightmareLines: what he says under the objective card of each one, by the icon of the party.
var nightmareLines = map[string][2]string{
	huntedIcon: {"Sin dormir. Y ahora sueño que vienen a por mí.", "No sleep. And now I dream they all come for me."},
	wallyIcon:  {"Qué sueño más raro: todos tienen la misma cara.", "What a weird dream: they all have the same face."},
	mazeIcon:   {"Sueño con setos. Y la música sigue sonando.", "I dream of hedges. And the music keeps playing."},
	royaleIcon: {"Sueño con una multitud. Nadie me deja dormir.", "I dream of a crowd. Nobody lets me sleep."},
}

func init() {
	if _, ok := langDataEN[nightmareTag]; !ok {
		langDataEN[nightmareTag] = "NIGHTMARE"
	}
	for _, p := range nightmareLines {
		if _, ok := langDataEN[p[0]]; !ok {
			langDataEN[p[0]] = p[1]
		}
	}
}

var nightmareCol = rgb(0xc090f0) // the violet of the word and of his line

// nightmareSub: the subtitle of the card of a party of the list: the one of the party, after the word "PESADILLA" in a bonus party.
func nightmareSub(icon, sub string) string {
	if !isBonusIcon(icon) {
		return sub
	}
	return tr(nightmareTag) + " · " + sub
}

// nightmareTint: in the layout of the card of a bonus party the word "PESADILLA" that opens the subtitle gets its own colour (the
// rest of the line stays as it is, at the same place: the line is only cut in two).
func (g *Game) nightmareTint(L *cardLayout) {
	tag := tr(nightmareTag)
	for i, l := range L.lines {
		if !strings.HasPrefix(l.s, tag+" ") {
			continue
		}
		rest := l
		rest.s = l.s[len(tag):]
		rest.x = l.x + math.Round(g.textW(tag, l.scale))
		L.lines[i].s, L.lines[i].col = tag, nightmareCol
		L.lines = append(L.lines, rest)
		return
	}
}

const (
	nightmareGap  = 16.0 // from the objective card down to his line
	nightmarePadX = 12.0
	nightmarePadY = 7.0
)

// nightmareCard: the objective card on screen now (its panel and the icon of its party); ok = false when none is up.
func (g *Game) nightmareCard() (r Rect, icon string, ok bool) {
	if g.mode != ModePlay {
		return
	}
	switch {
	case g.bonus != nil && g.bonus.introT > 0:
		r, _, _ = g.bonusIntroRect()
		return r, g.bonus.kind, true
	case g.maze != nil && g.maze.introT > 0:
		r, _, _ = g.mazeIntroRect()
		return r, mazeIcon, true
	case g.royale != nil && g.royale.introT > 0:
		r, _ = g.royaleIntroRect()
		return r, royaleIcon, true
	}
	return
}

// nightmareLineRect: the box of his line: centred under the objective card, nightmareGap px below it.
func (g *Game) nightmareLineRect(card Rect, icon string) (x, y, w, h float64, line string, ok bool) {
	p, has := nightmareLines[icon]
	if !has {
		return
	}
	line = p[0]
	w, h = g.bubbleFor(tr(line), 1, nightmarePadX, nightmarePadY, true)
	x = math.Round(card.X + card.W/2 - w/2)
	y = card.Y + card.H + nightmareGap
	return x, y, w, h, line, x >= 16 && x+w <= screenW-16 && y+h <= screenH-16
}

// drawNightmareLine: his line under the objective card of a bonus party, while the card is up (drawn after the three cards).
func (g *Game) drawNightmareLine(dst *ebiten.Image) {
	card, icon, ok := g.nightmareCard()
	if !ok {
		return
	}
	x, y, w, h, line, fits := g.nightmareLineRect(card, icon)
	if !fits {
		return
	}
	fillRect(dst, x, y, w, h, rgba(0x08060f, 235))
	g.textInBox(dst, line, x, y, w, h, nightmareCol, 1, true)
}
