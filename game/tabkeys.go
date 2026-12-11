package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// Menus (1.9.210): the pages of a screen change ONLY with L1 / R1 on a pad (Q / E on the keyboard, Tab as before) and with
// a click on the tab; the arrows, the d-pad and the stick move inside the page in view. And the mouse always works: its
// hardware goes through the two variables below (tests), and a click wins over whatever a pad says in that same frame.
// ---------------------------------------------------------------------------

var (
	mouseCursorFn = vpCursor // the real mouse, or the pointer of the stick (vpointer.go)
	mouseClickFn  = vpClick
	tabKeyFn      = inpututil.IsKeyJustPressed
	tabShiftFn    = func() bool { return ebiten.IsKeyPressed(ebiten.KeyShift) }
)

// mouseOverrides: on the frame of a click the pads neither move the cursor nor go back (a second pad with a jumpy d-pad
// moved the row between the click and what the click does).
func mouseOverrides(a Action) bool {
	switch a {
	case actUp, actDown, actLeft, actRight, actBack:
		return mouseClickFn()
	case actConfirm: // X / A with the pointer out is a click where it points, not "press the focused row"
		return vptr.click
	}
	return false
}

const (
	tabKeyPrev = ebiten.KeyQ
	tabKeyNext = ebiten.KeyE
)

func isTabKey(k ebiten.Key) bool { return k == tabKeyPrev || k == tabKeyNext }

// tabKeyFree: the player has not given that key to the cursor, to confirm or to go back.
func tabKeyFree(k ebiten.Key) bool {
	for _, a := range []Action{actUp, actDown, actLeft, actRight, actConfirm, actBack} {
		if binds[a].Keys[0] == k || binds[a].Keys[1] == k {
			return false
		}
	}
	return true
}

// tabStep: -1 / +1 when the page before / after was asked for this frame, 0 if not. useTab: the Tab key counts too (not in
// the shop, where it swaps the player).
func tabStep(useTab bool) int {
	switch {
	case tabKeyFn(tabKeyPrev) && tabKeyFree(tabKeyPrev):
		return -1
	case tabKeyFn(tabKeyNext) && tabKeyFree(tabKeyNext):
		return 1
	case useTab && tabKeyFn(ebiten.KeyTab):
		if tabShiftFn() {
			return -1
		}
		return 1
	}
	for _, id := range padList() { // any pad
		if padJustFn(id, ebiten.StandardGamepadButtonFrontTopLeft) {
			return -1
		}
		if padJustFn(id, ebiten.StandardGamepadButtonFrontTopRight) {
			return 1
		}
	}
	return 0
}

// screenHasTabs: L1 belongs to the tabs there, not to the ATRÁS button (backbtn.go).
func (g *Game) screenHasTabs() bool {
	switch g.mode {
	case ModeShop, ModeTrophies, ModeDebug:
		return true
	case ModeSettings:
		return !g.showCredits
	}
	return false
}

// tabLabels: what the two chips beside the tabs say.
func tabLabels() (string, string) {
	if hintOnPad(0) {
		return "L1", "R1"
	}
	return "Q", "E"
}

const tabChipW, tabChipH = 24.0, 16.0

func (g *Game) drawTabChip(dst *ebiten.Image, label string, x, y float64) {
	fillRect(dst, x, y, tabChipW, tabChipH, rgba(0x05070e, 235))
	fillRect(dst, x, y, tabChipW, 1, rgb(0x6a4ab0))
	fillRect(dst, x, y+tabChipH-1, tabChipW, 1, rgb(0x6a4ab0))
	fillRect(dst, x, y, 1, tabChipH, rgb(0x6a4ab0))
	fillRect(dst, x+tabChipW-1, y, 1, tabChipH, rgb(0x6a4ab0))
	g.textInBox(dst, label, x, y, tabChipW, tabChipH, rgb(0xf0e060), 1, false)
}
