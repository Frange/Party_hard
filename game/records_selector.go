package game

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The detail of each party in the selector (thumbs.go card): under the objective, one line with the BEST SCORE and the BEST
// STREAK of that party (records_core.go), after a thin divider. The card keeps recCardReserve px free at the bottom for it
// (levelCardLayoutRes), so nothing of the card above is cut or touches it. With one player it shows the 1P score, with two
// the 2P one (the points of both add up). A party with no record yet shows "-". ALEATORIO and EL INFIERNO show nothing.
// ---------------------------------------------------------------------------

const (
	recCardReserve = 32.0 // px at the bottom of the card: the divider, the gap and the line (16 px of text)
	recCardLine    = 16.0
)

// recCardIdx: the party whose records the row sel shows (-1: a row without records: ALEATORIO, hell, hidden parties).
func (g *Game) recCardIdx(sel, shown int) int {
	switch {
	case sel == shown, sel == g.hellRow(shown):
		return -1
	case sel == shown+1 && g.jpListed():
		return specialJurassic
	}
	idx := campaignAtSlot(sel)
	if idx < 0 || idx >= len(levelDefs) || !g.partyReached(idx) {
		return -1
	}
	return idx
}

func recNum(n int) string {
	if n <= 0 {
		return "-"
	}
	return fmt.Sprint(n)
}

// recCardTexts: the two halves of the line (already translated).
func (g *Game) recCardTexts(idx int) (score, streak string) {
	s, st := g.levelRecords(idx)
	return tr(recLblScore) + ": " + recNum(s), tr(recLblStreak) + ": " + recNum(st)
}

// recCardGeom: where the line goes: the divider (y, x, w) and the text row y; the score at the left, the streak at the right.
func recCardGeom() (divY, divX, divW, textY, xL, xR float64) {
	xL = levelCardX + levelCardPad
	xR = levelCardX + levelCardW - levelCardPad
	textY = levelCardY + levelCardH - levelCardPad - recCardLine
	divY = textY - selCardGap
	return divY, xL, xR - xL, textY, xL, xR
}

// drawLevelRecords: called by drawLevelCard after the card.
func (g *Game) drawLevelRecords(dst *ebiten.Image, sel, shown int) {
	idx := g.recCardIdx(sel, shown)
	if idx < 0 {
		return
	}
	divY, divX, divW, textY, xL, xR := recCardGeom()
	fillRect(dst, divX, divY, divW, 1, rgb(0x3a2a64))
	a, b := g.recCardTexts(idx)
	wa, wb := g.textW(a, 1), g.textW(b, 1)
	if wa+wb+12 > divW { // never in the real game (the numbers are short), but nothing may cross: cut the score label
		a = g.fitText(a, 1, divW-wb-12)
	}
	g.drawText(dst, a, xL, textY, rgb(0xffd27a), 1)
	g.drawText(dst, b, math.Round(xR-wb), textY, rgb(0xc8d0e0), 1)
}
