package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

// The party list folds its locked rows (v1.9.207). A new game used to be a wall of 26 padlocks "???": now the list shows the open
// rows, the next levelFoldKeep locked ones and, in the place of the rest, ONE line "+N más". ALEATORIO, the island and the secret
// screen follow it (they are the same rows as before). Nothing else changes: the columns (levelRowsPerCol) and the row numbers are
// the same, and with every party open the view is the list itself, row by row, so the screen is exactly the one of before.
//
// A "row" is what g.menuSel holds (a row of the campaign, ALEATORIO = shown, the island...); a "place" is where something is
// drawn (column place/levelRowsPerCol, line place%levelRowsPerCol). levelListView gives, for every place, its row.

const (
	levelFoldKeep = 3  // locked rows that stay in view after the open ones
	levelFoldMin  = 2  // a single row is never folded: "+1 más" would take the same line as the row itself
	levelFoldRow  = -1 // in the view: the line "+N más" (not a row: it cannot be selected)
)

// levelFoldLabel: the line that stands for n locked rows (Spanish; tr() gives the English one).
func levelFoldLabel(n int) string { return fmt.Sprintf("+%d más", n) }

func init() {
	if _, ok := langDataEN["+%d más"]; !ok {
		langDataEN["+%d más"] = "+%d more"
	}
}

// levelListView: the rows of the list in the order of their places, with levelFoldRow where the folded rows were; more: how many
// rows that line stands for (0: nothing is folded and view is 0..rows-1). shown: the rows of the campaign; rows: all the rows.
func (g *Game) levelListView(shown, rows int) (view []int, more int) {
	locked := 0
	for i := 0; i < rows && i < shown; i++ {
		if !g.partyReached(campaignAtSlot(i)) {
			locked++
		}
	}
	fold := locked - levelFoldKeep
	if fold < levelFoldMin {
		fold = 0
	}
	view = make([]int, 0, rows)
	seen := 0
	for i := 0; i < rows; i++ {
		if fold > 0 && i < shown && !g.partyReached(campaignAtSlot(i)) {
			seen++
			if seen > levelFoldKeep {
				if seen == levelFoldKeep+1 {
					view = append(view, levelFoldRow)
				}
				continue
			}
		}
		view = append(view, i)
	}
	return view, fold
}

// levelPlaceXY: the centre x and the top y of a place of the list.
func levelPlaceXY(place int) (cx, y float64) {
	return levelColX[place/levelRowsPerCol], levelRowY0 + float64(place%levelRowsPerCol)*levelRowDY
}

// levelPlaceOf: the place of a row in the view, -1 when the row is folded away (or is not a row).
func levelPlaceOf(view []int, row int) int {
	if row < 0 {
		return -1
	}
	for p, r := range view {
		if r == row {
			return p
		}
	}
	return -1
}

// levelListPick: the row under the pointer, -1 for none (the line "+N más" is not a row).
func (g *Game) levelListPick(shown, rows int, mx, my float64) int {
	view, _ := g.levelListView(shown, rows)
	for p, r := range view {
		if r == levelFoldRow {
			continue
		}
		if cx, y := levelPlaceXY(p); mx >= cx-112 && mx <= cx+112 && my >= y-4 && my <= y+levelRowDY-4 {
			return r
		}
	}
	return -1
}

// levelListSnap: a selection that fell on a folded row goes to the last row in view before it (the last "???"); one past the list
// goes to the first row.
func (g *Game) levelListSnap(shown, rows int) {
	if g.menuSel >= rows || g.menuSel < 0 {
		g.menuSel = 0 // v1.4.1: the RETO DE HOY button on top is gone (reto.go); daily.go stays inert
	}
	view, more := g.levelListView(shown, rows)
	if more == 0 || levelPlaceOf(view, g.menuSel) >= 0 {
		return
	}
	for p, r := range view {
		if r == levelFoldRow && p > 0 {
			g.menuSel = view[p-1]
			return
		}
	}
	g.menuSel = 0
}

// levelListNav: the arrows of the list. Up and down walk the places in order (and wrap); left and right jump one column
// (levelRowsPerCol places, wrapping like before) when there is more than one. A jump or a step never ends on the line "+N más".
func (g *Game) levelListNav(shown, rows int) {
	g.levelListSnap(shown, rows)
	view, _ := g.levelListView(shown, rows)
	n := len(view)
	p := levelPlaceOf(view, g.menuSel)
	if n == 0 || p < 0 {
		return
	}
	move := func(step, skip int) {
		p = ((p+step)%n + n) % n
		for view[p] == levelFoldRow {
			p = ((p+skip)%n + n) % n
		}
	}
	if actDown.just() {
		move(1, 1)
	}
	if actUp.just() {
		move(-1, -1)
	}
	if n > levelRowsPerCol { // (one column: there is nowhere to jump)
		if actLeft.just() {
			move(-levelRowsPerCol, -1)
		} else if actRight.just() {
			move(levelRowsPerCol, 1)
		}
	}
	g.menuSel = view[p]
}

// drawLevelFoldLine: the line "+N más" at its place, centred like the names of the rows, in the grey of the locked ones.
func (g *Game) drawLevelFoldLine(dst *ebiten.Image, place, more int) {
	cx, y := levelPlaceXY(place)
	g.drawTextC(dst, levelFoldLabel(more), cx, y, rgb(0x5a6878), 1.3)
}
