package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Text that is always crisp and centred (rule of the owner, 2026-11-24).
//
// drawText / drawTextC / drawInkText already draw at a WHOLE scale (pxScale), on whole pixels, with the nearest
// filter. What was left was the BOX: bubbles sized by hand (height 16 or 30 for a font that has its ink in rows
// 3..13 of a 16 px cell, plus a drop shadow) left 4-5 px of paper above the letters and 0-1 px below them, so the
// text looked glued to (or cut by) the bottom edge. Size every bubble with bubbleFor and place its text with
// textInBox: both use the real ink of the font, not its cell.
const (
	fontInkTop  = 3  // first row of ink in the 16 px cell (accents of capitals reach row 2: ignored)
	fontInkRows = 11 // rows from the top of a capital to the bottom of a descender (3..13)
)

// textInk: the ink of one line of text at scale: its width (advance minus the empty column) and height, shadow
// (a drop shadow of pxOff) included when shadow is true.
func (g *Game) textInk(s string, scale float64, shadow bool) (w, h float64) {
	sc := pxScale(scale)
	w, h = math.Max(1, g.textW(s, sc)-sc), fontInkRows*sc
	if shadow {
		w, h = w+pxOff(sc), h+pxOff(sc)
	}
	return
}

// bubbleFor: the size of the box (paper, no border) for one line of text: ink + padding on each side, whole numbers.
func (g *Game) bubbleFor(s string, scale, padX, padY float64, shadow bool) (w, h float64) {
	iw, ih := g.textInk(s, scale, shadow)
	return math.Ceil(iw) + 2*padX, ih + 2*padY
}

// textInBox draws one line centred, by its ink, in the box x,y,w,h (equal margin above and below, left and right).
// It is drawText (shadow) or drawInkText (no shadow) at the position that makes the margins equal.
func (g *Game) textInBox(dst *ebiten.Image, s string, x, y, w, h float64, c color.RGBA, scale float64, shadow bool) {
	sc := pxScale(scale)
	iw, ih := g.textInk(s, sc, shadow)
	tx := math.Round(x + (w-iw)/2)
	ty := math.Round(y+(h-ih)/2) - fontInkTop*sc
	if shadow {
		g.drawText(dst, s, tx, ty, c, sc)
	} else {
		g.drawInkText(dst, tr(s), tx, ty, c, sc)
	}
}
