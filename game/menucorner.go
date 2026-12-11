package game

import "github.com/hajimehoshi/ebiten/v2"

// ---------------------------------------------------------------------------
// The top right corner of the main menu with the D-PAD (1.9.213): the "?" and the trophy counter were mouse only.
// UP from the first row (or RIGHT from a row, when Murrey's icon is not there) goes to the trophy counter; LEFT / RIGHT
// move between the "?" and the counter; X / A opens; DOWN (or O, or LEFT from the "?") goes back to the row; UP goes on
// round the menu. Only a pad gets in, so the keyboard keeps its old path; with the focus there Enter and the arrows work.
// ---------------------------------------------------------------------------

const (
	cornerNone = iota
	cornerHelp
	cornerTrophy
)

// padNav: the pad part of a menu action was just pressed.
func padNav(a Action) bool {
	b := bindsFor(inputP)[a]
	return b.Pad != noPad && !mouseOverrides(a) && padJustPressed(b.Pad)
}

// updateMenuCorner runs before the rows of the main menu; true when the corner owns this frame.
func (g *Game) updateMenuCorner(rows int, onPlayers, kon bool) bool {
	mx, my := mouseCursorFn()
	moved := mx >= 0 && (mx != g.cornerMX || my != g.cornerMY)
	g.cornerMX, g.cornerMY = mx, my
	if kon || moved || mouseClickFn() { // the mouse (or the pointer) is in charge again
		g.cornerSel = cornerNone
		return false
	}
	if g.cornerSel == cornerNone {
		if g.murray.iconSel {
			return false
		}
		up := g.mainSel == 0 && padNav(actUp)
		right := !onPlayers && !g.murrayIconShown() && padNav(actRight)
		if !up && !right {
			return false
		}
		g.cornerSel = cornerTrophy
		return true
	}
	switch {
	case actConfirm.just():
		if g.cornerSel == cornerHelp {
			g.helpOv = true
		} else {
			g.trophyOv = true
			g.trophySel, g.trophyScroll = 0, 0
		}
	case actDown.just() || actBack.just():
		g.cornerSel = cornerNone
	case actUp.just():
		g.cornerSel = cornerNone
		if g.murrayIconShown() {
			g.murray.iconSel = true
		} else {
			g.mainSel = rows - 1
		}
	case actLeft.just():
		if g.cornerSel == cornerTrophy {
			g.cornerSel = cornerHelp
		} else {
			g.cornerSel = cornerNone
		}
	case actRight.just():
		g.cornerSel = cornerTrophy
	}
	return true
}

// drawCornerRing: the 2 px focus frame inside a corner box.
func drawCornerRing(dst *ebiten.Image, x, y, w, h float64) {
	c := rgb(0xffffff)
	fillRect(dst, x, y, w, 2, c)
	fillRect(dst, x, y+h-2, w, 2, c)
	fillRect(dst, x, y, 2, h, c)
	fillRect(dst, x+w-2, y, 2, h, c)
}
