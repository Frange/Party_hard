package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// VIRTUAL POINTER (1.9.213): in every menu and window the LEFT STICK of any pad moves a mouse pointer; the confirm
// button (X / A) clicks where it points; the d-pad moves the focus as always. The pointer goes away with the d-pad, a
// key or the real mouse, and comes back with the stick. In a party (no window open) the sticks move the player.
//
// A stick only drives the pointer once it has been seen AT REST: a drifting stick never wakes it, never moves it and
// never takes the pointer away from the real mouse. With two pads the one pushed further wins (they do not add up).
// ---------------------------------------------------------------------------

const (
	vpDead     = 0.30  // under this a stick is at rest
	vpWake     = 0.50  // past this a resting stick brings the pointer out
	vpSpeedMin = 90.0  // px/s just past the dead zone
	vpSpeedMax = 660.0 // px/s at the end of the stick
)

type virtualPointer struct {
	x, y         float64 // where the pointer is (kept while hidden)
	own          bool    // the cursor of the game is this pointer, not the real mouse
	shown        bool
	click        bool // the confirm button of a pad clicked this frame
	realX, realY int
	seen, placed bool
	armed        map[ebiten.GamepadID]bool
}

var vptr = virtualPointer{armed: map[ebiten.GamepadID]bool{}}

// the real hardware (tests plug fakes here)
var (
	vpRealCursorFn = ebiten.CursorPosition
	vpRealClickFn  = func() bool { return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) }
	vpKeysFn       = func() bool { return len(inpututil.AppendJustPressedKeys(nil)) > 0 }
)

// vpCursor is the cursor every menu reads: the real mouse, or the pointer of the stick while that one is in use
// ((-1, -1) while it is hidden: nothing is hovered).
func vpCursor() (int, int) {
	if vptr.own {
		if !vptr.shown {
			return -1, -1
		}
		return int(math.Round(vptr.x)), int(math.Round(vptr.y))
	}
	return vpRealCursorFn()
}

// vpClick is the click every menu reads.
func vpClick() bool { return vptr.click || vpRealClickFn() }

// pointerAllowed: a menu or a window is on screen (never in a bare party, a cinematic or the editor, nor while the
// settings wait for a button).
func (g *Game) pointerAllowed() bool {
	if g.capturing || settingsJoin > 0 {
		return false
	}
	switch g.mode {
	case ModeMenu, ModeLevelSelect, ModeSettings, ModeShop, ModeTrophies, ModeScenes, ModeDebug, ModeConfirm,
		ModeLevelDone, ModeLose, ModeFinal:
		return true
	case ModePlay:
		return g.pause.open || g.trophyOv || g.helpOv || g.skip.active || g.taunt.active
	}
	return false
}

// pointerUpdate runs first in the frame, so that everything after it reads the same cursor and click.
func (g *Game) pointerUpdate(dt float64) {
	v := &vptr
	v.click = false
	rx, ry := vpRealCursorFn()
	moved := v.seen && (rx != v.realX || ry != v.realY)
	v.realX, v.realY, v.seen = rx, ry, true
	if !g.pointerAllowed() {
		v.own, v.shown = false, false
		clear(v.armed)
		return
	}
	if moved || vpRealClickFn() { // the real mouse takes over
		v.own, v.shown = false, false
		clear(v.armed)
		return
	}
	other := vpKeysFn()
	for _, id := range padList() {
		for _, b := range []ebiten.StandardGamepadButton{ebiten.StandardGamepadButtonLeftTop, ebiten.StandardGamepadButtonLeftBottom,
			ebiten.StandardGamepadButtonLeftLeft, ebiten.StandardGamepadButtonLeftRight} {
			other = other || padJustFn(id, b)
		}
	}
	if other { // the d-pad or the keyboard: the focus is theirs
		if v.own {
			v.shown = false
		}
		clear(v.armed)
		return
	}
	var bx, by, best float64
	for _, id := range padList() {
		x := padAxisFn(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		y := padAxisFn(id, ebiten.StandardGamepadAxisLeftStickVertical)
		m := math.Hypot(x, y)
		if m < vpDead {
			v.armed[id] = true
			continue
		}
		if v.armed[id] && (v.shown || m > vpWake) && m > best {
			bx, by, best = x, y, m
		}
	}
	if best > 0 {
		if !v.shown {
			if !v.placed { // the first time: from the real mouse if it is inside, else from the middle
				v.x, v.y, v.placed = screenW/2, screenH/2, true
				if rx > 0 && ry > 0 && rx < screenW && ry < screenH {
					v.x, v.y = float64(rx), float64(ry)
				}
			}
			v.own, v.shown = true, true
		}
		t := math.Min(1, (best-vpDead)/(1-vpDead))
		s := (vpSpeedMin + (vpSpeedMax-vpSpeedMin)*t*t) * dt
		v.x = math.Max(0, math.Min(screenW-1, v.x+bx/best*s))
		v.y = math.Max(0, math.Min(screenH-1, v.y+by/best*s))
	}
	if v.shown {
		for _, id := range padList() {
			for _, b := range []ebiten.StandardGamepadButton{binds[actConfirm].Pad, binds2[actConfirm].Pad} {
				if b != noPad && padJustFn(id, b) {
					v.click = true
				}
			}
		}
	}
}

// pointerRows: the arrow, drawn pixel by pixel ('#' outline, 'o' fill).
var pointerRows = []string{
	"#",
	"##",
	"#o#",
	"#oo#",
	"#ooo#",
	"#oooo#",
	"#ooooo#",
	"#oooooo#",
	"#ooooooo#",
	"#oooo#####",
	"#oo#o#",
	"#o# #o#",
	"##  #o#",
	"#    #o#",
	"     ###",
}

// drawPointer: the pointer of the stick, over everything (2x pixels, whole positions).
func (g *Game) drawPointer(dst *ebiten.Image) {
	if !vptr.shown || !g.pointerAllowed() {
		return
	}
	x0, y0 := math.Round(vptr.x), math.Round(vptr.y)
	for j, row := range pointerRows {
		for i, c := range row {
			col := rgb(0x0a0a0c)
			switch c {
			case ' ':
				continue
			case 'o':
				col = rgb(0xffffff)
			}
			fillRect(dst, x0+float64(i)*2, y0+float64(j)*2, 2, 2, col)
		}
	}
}

// ---- the right stick scrolls the lists that the wheel scrolls -----------------------------------------------------

var (
	wheelFn    = ebiten.Wheel
	stickRows  float64
	wheelArmed = map[ebiten.GamepadID]bool{}
)

// menuWheel: the mouse wheel, plus the right stick of any pad turned into whole notches (up = positive).
func menuWheel() (float64, float64) {
	wx, wy := wheelFn()
	v := 0.0
	for _, id := range padList() {
		a := padAxisFn(id, ebiten.StandardGamepadAxisRightStickVertical)
		if math.Abs(a) < vpDead {
			wheelArmed[id] = true // as with the pointer: only a stick seen at rest counts, a stuck one never scrolls
		}
		if wheelArmed[id] && math.Abs(a) > math.Abs(v) {
			v = a
		}
	}
	if math.Abs(v) < vpWake {
		stickRows = 0
		return wx, wy
	}
	if stickRows == 0 {
		stickRows = math.Copysign(1, v) // the first notch at once
	} else {
		stickRows += v * 8.0 / 60
	}
	if n := math.Trunc(stickRows); math.Abs(n) >= 1 {
		if math.Abs(stickRows) == 1 {
			stickRows += math.Copysign(0.001, v)
		} else {
			stickRows -= n
		}
		wy -= math.Copysign(1, n)
	}
	return wx, wy
}
