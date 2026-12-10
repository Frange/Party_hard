package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// OPTIONAL 2-PLAYER TROPHIES (v1.9.1). The owner: "los trofeos de 2 jugadores mejor los quitas por si hay gente que juega sola:
// ponlos como opcionales, que no cuenten como el total del 100 %". A trophy listed in optional2P can only be won with a
// companion (or is a two-player extra). It is granted, announced and kept exactly like any other (same save keys, nothing is
// taken away from an old save), but it is NOT part of:
//   - the counter "N/70" (trophyCount / trophyMainTotal), the HUD of the corner, the "Faltan" panel of COMPLETADO and the career,
//   - "every trophy" (the legend trophy, the silver / gold menu, the celebration of the last trophy, the 100 % and Murrey's offer).
// They sit in their own section OPCIONALES of the trophy grid, with a teal frame (colTrophyOpt) in the grid, the pop-up and the
// HUD (a thin bar under the counter), and their own counter "Opcionales 2J: x/y".
// The Trophy struct keeps its positional literals (many init() blocks append to trophyList), so the flag is a set by id.
// The rewards of the two older ones (the doctor's coat, the accomplice's cap) are TROPHY items of the shop: shopBuyable() never
// counts them, so the "whole shop" needs nothing from the optional trophies.
// ---------------------------------------------------------------------------

// optional2P: the ids of the optional trophies (the two older two-player ones and the six of trophies2p.go).
var optional2P = map[string]bool{"t_medic": true, "t_jailhelp": true}

// colTrophyOpt / colTrophyOptDim: the colour token of the optional section (frame of the icon, the heading, the pop-up, the HUD bar).
var (
	colTrophyOpt    = rgb(0x30d0c0)
	colTrophyOptDim = rgb(0x1a6a66)
)

// optional says whether the trophy is an optional 2-player one.
func (t Trophy) optional() bool { return optional2P[t.id] }

// trophyMainTotal: the trophies that count (the "72" became "70" when the two 2-player ones were taken out).
func trophyMainTotal() int {
	n := 0
	for _, t := range trophyList {
		if !t.optional() {
			n++
		}
	}
	return n
}

// trophyOptTotal: the optional 2-player trophies.
func trophyOptTotal() int { return len(trophyList) - trophyMainTotal() }

// trophyHeadCount: the counter of the header of the TROFEOS tab: the trophies that count, won / all, and how many optional ones there
// are besides ("16 / 70 · 8 opcionales"; v1.9.207: the bare "16 / 70" above and "1/78" below looked like two totals that did not agree).
func (g *Game) trophyHeadCount() string {
	return tr(fmt.Sprintf("%d / %d · %d opcionales", g.trophyCount(), trophyMainTotal(), trophyOptTotal()))
}

// trophyPosLabel: where the selection is in the grid, counting every trophy of the list, the optional ones too ("Trofeo 1/78": short,
// because the longest "how to win it" lines end under it).
func trophyPosLabel(pos, all int) string { return tr(fmt.Sprintf("Trofeo %d/%d", pos, all)) }

// trophyOptCount: the optional trophies already won.
func (g *Game) trophyOptCount() int {
	n := 0
	for _, t := range trophyList {
		if t.optional() && g.trophyDone(t) {
			n++
		}
	}
	return n
}

// trophyRoundUp: the first multiple of trophyCols >= n.
func trophyRoundUp(n int) int { return (n + trophyCols - 1) / trophyCols * trophyCols }

// The grid has two sections: the normal trophies and, after a heading row (one whole row of the grid), the optional ones, each
// starting on a row of its own. trophySel is an index of trophyView(); a "slot" is the position of a cell in the grid (row *
// trophyCols + column). The heading row is the only row with no cells.
func trophySlotOf(idx, nMain int) int {
	if idx < nMain {
		return idx
	}
	return trophyRoundUp(nMain) + trophyCols + idx - nMain
}

// trophyIdxAt: the view index shown in a slot (-1: padding, heading or beyond the end).
func trophyIdxAt(slot, nMain, n int) int {
	if slot < 0 {
		return -1
	}
	if slot < nMain {
		return slot
	}
	base := trophyRoundUp(nMain) + trophyCols
	if i := slot - base + nMain; slot >= base && i < n {
		return i
	}
	return -1
}

// trophyHeaderRow: the grid row of the heading OPCIONALES (-1 when there are no optional trophies).
func trophyHeaderRow(nMain, n int) int {
	if n <= nMain {
		return -1
	}
	return trophyRoundUp(nMain) / trophyCols
}

// trophyRowMove: the index reached by moving the selection `rows` grid rows (the heading row is jumped over, a short last row
// gives its last element); wrap: past either end it comes round to the other one. Pure.
func trophyRowMove(sel, nMain, n, rows int, wrap bool) int {
	if n <= 0 {
		return 0
	}
	slot := trophySlotOf(sel, nMain)
	col, row := slot%trophyCols, slot/trophyCols
	last := trophySlotOf(n-1, nMain) / trophyCols
	hdr := trophyHeaderRow(nMain, n)
	step := 1
	if rows < 0 {
		step, rows = -1, -rows
	}
	for ; rows > 0; rows-- {
		row += step
		if row == hdr {
			row += step
		}
		if row < 0 || row > last {
			if !wrap {
				return sel
			}
			if row < 0 {
				row = last
			} else {
				row = 0
			}
		}
	}
	if i := trophyIdxAt(row*trophyCols+col, nMain, n); i >= 0 {
		return i
	}
	for c := trophyCols - 1; c >= 0; c-- { // a short row: its last element
		if i := trophyIdxAt(row*trophyCols+c, nMain, n); i >= 0 {
			return i
		}
	}
	return sel
}

// trophyMainInView: how many of the elements of trophyView() are normal ones (they come first).
func trophyMainInView() int { return trophyMainTotal() }

// trophyCol: the column of the selection in the grid.
func (g *Game) trophyCol() int {
	return trophySlotOf(g.trophySel, trophyMainInView()) % trophyCols
}

// drawTrophyOptHeader: the heading row of the section (one grid row: a teal line, the title and the counter).
func (g *Game) drawTrophyOptHeader(dst *ebiten.Image, y float64) {
	cy := y + trophyCellH/2
	fillRect(dst, trophyGridX, cy-1, trophyGridW, 2, colTrophyOptDim)
	t1 := tr("OPCIONALES")
	t2 := fmt.Sprintf("%s: %d/%d", tr("Opcionales 2J"), g.trophyOptCount(), trophyOptTotal())
	w := g.textW(t1, 1.3) + 24 + g.textW(t2, 1.3) + 24
	x := trophyGridX + math.Round((trophyGridW-w)/2)
	fillRect(dst, x, cy-14, w, 28, rgb(0x05070e))
	fillRect(dst, x, cy-14, w, 2, colTrophyOpt)
	fillRect(dst, x, cy+12, w, 2, colTrophyOpt)
	g.drawText(dst, t1, x+12, cy-6, colTrophyOpt, 1.3)
	g.drawText(dst, t2, x+12+g.textW(t1, 1.3)+24, cy-6, rgb(0xb8f0ea), 1.3)
}

// drawTrophyOptFrame: the teal frame of an optional cell.
func drawTrophyOptFrame(dst *ebiten.Image, x, y float64, sel bool) {
	c := colTrophyOptDim
	if sel {
		c = colTrophyOpt
	}
	fillRect(dst, x, y, trophyCellW, 2, c)
	fillRect(dst, x, y+trophyCellH-2, trophyCellW, 2, c)
	fillRect(dst, x, y, 2, trophyCellH, c)
	fillRect(dst, x+trophyCellW-2, y, 2, trophyCellH, c)
}

// drawTrophyOptBar: under the counter of the HUD, a thin teal bar with the optional trophies won (nothing when none is won).
func (g *Game) drawTrophyOptBar(dst *ebiten.Image, a float64) {
	tot := trophyOptTotal()
	if tot == 0 {
		return
	}
	n := g.trophyOptCount()
	w := trophyHudW - 16
	c := func(c color.RGBA, al uint8) color.RGBA { c.A = uint8(float64(al) * a); return c }
	fillRect(dst, trophyHudX+8, trophyHudY+trophyHudH-4, w, 2, c(colTrophyOptDim, 255))
	if n > 0 {
		fillRect(dst, trophyHudX+8, trophyHudY+trophyHudH-4, float64(int(w*float64(n)/float64(tot))), 2, c(colTrophyOpt, 255))
	}
}

func init() {
	for k, v := range map[string]string{
		"OPCIONALES":    "OPTIONAL",
		"2 jugadores":   "2 players",
		"Opcionales 2J": "Optional 2P",
		"Opcional de 2 jugadores: no cuenta para el 100 %.": "Optional 2-player trophy: it does not count for 100 %.",
		"¡Trofeo opcional desbloqueado!":                    "Optional trophy unlocked!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// trophyToastCol: the colour of the medal, and of the prize line, of a trophy pop-up (gold; teal when optional).
func trophyToastCol(tt trophyToast) color.RGBA {
	if tt.opt {
		return colTrophyOpt
	}
	return rgb(0xe8c040)
}

// trophyToastHead: the colour of the heading line of the pop-up.
func trophyToastHead(tt trophyToast) color.RGBA {
	if tt.opt {
		return rgb(0xa8ece4)
	}
	return rgb(0x9aa0b4)
}
