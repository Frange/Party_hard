package main

import (
	"encoding/hex"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// Gamepads WITHOUT a standard layout (v1.4.1). Ebiten only fills the Standard* API for pads it finds in
// its controller database; a generic USB / Bluetooth pad it does not know reported nothing and the game
// ignored it ("tengo mandos conectados y no los detecta"). Every connected pad is now a pad: the known ones
// keep the standard API, the unknown ones are read with the raw API through rawPadMap, a guess of the
// usual DirectInput / HID order (the one of most generic and PlayStation-style pads):
//
//	0 □  1 X  2 O  3 △  4 L1  5 R1  6 L2  7 R2  8 SELECT  9 START  10 L3  11 R3
//	the last 4 "buttons" (14 or more) are the hat: up, right, down, left (Ebiten counts hats as buttons)
//	axes 0 / 1: the left stick (many cheap pads also send their d-pad there)
//
// A macOS GameController pad without a mapping (Bluetooth MFi-like) has Ebiten's own order instead (rawLayout).
//
// The hardware is reached through the raw*Fn variables so that the tests can plug fake pads in.
// ---------------------------------------------------------------------------

var (
	rawPadIDsFn    = func() []ebiten.GamepadID { return ebiten.AppendGamepadIDs(nil) }
	rawStdFn       = ebiten.IsStandardGamepadLayoutAvailable
	rawBtnCountFn  = ebiten.GamepadButtonCount
	rawBtnFn       = ebiten.IsGamepadButtonPressed
	rawAxisCountFn = ebiten.GamepadAxisCount
	rawAxisFn      = ebiten.GamepadAxisValue
	rawTickFn      = ebiten.Tick
	rawSDLIDFn     = ebiten.GamepadSDLID
	rawAnyJustFn   = func(id ebiten.GamepadID) bool { return len(inpututil.AppendJustPressedGamepadButtons(id, nil)) > 0 }
)

// rawPadMap: raw button index -> standard button, for the pads without a standard layout.
var rawPadMap = [...]ebiten.StandardGamepadButton{
	ebiten.StandardGamepadButtonRightLeft, ebiten.StandardGamepadButtonRightBottom,
	ebiten.StandardGamepadButtonRightRight, ebiten.StandardGamepadButtonRightTop,
	ebiten.StandardGamepadButtonFrontTopLeft, ebiten.StandardGamepadButtonFrontTopRight,
	ebiten.StandardGamepadButtonFrontBottomLeft, ebiten.StandardGamepadButtonFrontBottomRight,
	ebiten.StandardGamepadButtonCenterLeft, ebiten.StandardGamepadButtonCenterRight,
	ebiten.StandardGamepadButtonLeftStick, ebiten.StandardGamepadButtonRightStick,
}

// rawHatDirs: the 4 hat "buttons" in Ebiten's order (up, right, down, left).
var rawHatDirs = [4]ebiten.StandardGamepadButton{
	ebiten.StandardGamepadButtonLeftTop, ebiten.StandardGamepadButtonLeftRight,
	ebiten.StandardGamepadButtonLeftBottom, ebiten.StandardGamepadButtonLeftLeft,
}

// allPadIDs: every connected pad, standard or not.
func allPadIDs() []ebiten.GamepadID {
	return rawPadIDsFn()
}

// rawLayout: what each raw button index of a non-standard pad is (-1: nothing) and which raw axes are the
// L2 / R2 triggers (-1: none). sdlID tells a GameController (MFi) pad of macOS, whose raw order Ebiten builds
// itself (A B X Y L1 R1, then L3 R3 SELECT HOME START if present, then the d-pad), from a HID / DirectInput one.
func rawLayout(n int, sdlID string) (btn []ebiten.StandardGamepadButton, trig [2]int) {
	btn = make([]ebiten.StandardGamepadButton, n)
	for i := range btn {
		btn[i] = noPad
	}
	trig = [2]int{-1, -1}
	hat := -1
	if gcMask, ok := gcPadMask(sdlID); ok {
		order := []ebiten.StandardGamepadButton{
			ebiten.StandardGamepadButtonRightBottom, ebiten.StandardGamepadButtonRightRight,
			ebiten.StandardGamepadButtonRightLeft, ebiten.StandardGamepadButtonRightTop,
			ebiten.StandardGamepadButtonFrontTopLeft, ebiten.StandardGamepadButtonFrontTopRight,
		}
		for _, o := range []struct {
			bit int
			b   ebiten.StandardGamepadButton
		}{{7, ebiten.StandardGamepadButtonLeftStick}, {8, ebiten.StandardGamepadButtonRightStick},
			{4, ebiten.StandardGamepadButtonCenterLeft}, {5, ebiten.StandardGamepadButtonCenterCenter},
			{6, ebiten.StandardGamepadButtonCenterRight}} {
			if gcMask&(1<<o.bit) != 0 {
				order = append(order, o.b)
			}
		}
		for i := 0; i < len(order) && i < n; i++ {
			btn[i] = order[i]
		}
		trig = [2]int{2, 5}
		if n >= 4 {
			hat = n - 4 // a GameController pad always has one d-pad, at the end
		}
	} else {
		for i := 0; i < len(rawPadMap) && i < n; i++ {
			btn[i] = rawPadMap[i]
		}
		if n >= 14 { // a HID pad counts its hat (d-pad) as the last 4 "buttons"
			hat = n - 4
		}
	}
	if hat >= 0 {
		for d := 0; d < 4; d++ {
			btn[hat+d] = rawHatDirs[d]
		}
	}
	return btn, trig
}

// gcPadMask: the button mask of a macOS GameController pad of Ebiten's own SDL id (byte 14 'm'), if it is one.
func gcPadMask(sdlID string) (uint16, bool) {
	b, err := hex.DecodeString(sdlID)
	if err != nil || len(b) != 16 || b[14] != 'm' {
		return 0, false
	}
	return uint16(b[12]) | uint16(b[13])<<8, true
}

// rawPadButtons is the set of standard buttons (bit b) that a non-standard pad holds right now.
func rawPadButtons(id ebiten.GamepadID) uint32 {
	var m uint32
	btn, trig := rawLayout(rawBtnCountFn(id), rawSDLIDFn(id))
	for i, b := range btn {
		if b != noPad && rawBtnFn(id, ebiten.GamepadButton(i)) {
			m |= 1 << uint(b)
		}
	}
	trigBtn := [2]ebiten.StandardGamepadButton{ebiten.StandardGamepadButtonFrontBottomLeft, ebiten.StandardGamepadButtonFrontBottomRight}
	for k, a := range trig {
		if a >= 0 && a < rawAxisCountFn(id) && rawAxisFn(id, ebiten.GamepadAxisType(a)) > 0.5 {
			m |= 1 << uint(trigBtn[k])
		}
	}
	return m
}

// rawPadSnap keeps this tick's and the previous tick's buttons of a non-standard pad (for "just pressed").
type rawPadSnap struct {
	cur, prev uint32
	tick      int64
}

var rawPadSnaps = map[ebiten.GamepadID]*rawPadSnap{}

func rawPadState(id ebiten.GamepadID) *rawPadSnap {
	s := rawPadSnaps[id]
	if s == nil {
		s = &rawPadSnap{tick: -1}
		rawPadSnaps[id] = s
	}
	if t := rawTickFn(); t != s.tick {
		now := rawPadButtons(id)
		if s.tick < 0 || t != s.tick+1 { // first look (or a gap): what is already held is not "just pressed"
			s.prev = now
		} else {
			s.prev = s.cur
		}
		s.cur, s.tick = now, t
	}
	return s
}

// padHeldAny: the standard button b of pad id is held (standard API, or the raw fallback).
func padHeldAny(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool {
	if rawStdFn(id) {
		return ebiten.IsStandardGamepadButtonPressed(id, b)
	}
	if b < 0 || b > ebiten.StandardGamepadButtonMax {
		return false
	}
	return rawPadState(id).cur&(1<<uint(b)) != 0
}

// padJustAny: the standard button b of pad id started being pressed this tick.
func padJustAny(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool {
	if rawStdFn(id) {
		return inpututil.IsStandardGamepadButtonJustPressed(id, b)
	}
	if b < 0 || b > ebiten.StandardGamepadButtonMax {
		return false
	}
	s := rawPadState(id)
	bit := uint32(1) << uint(b)
	return s.cur&bit != 0 && s.prev&bit == 0
}

// padAxisAny: a standard axis of pad id (the raw fallback only knows the left stick, axes 0 and 1).
func padAxisAny(id ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64 {
	if rawStdFn(id) {
		return ebiten.StandardGamepadAxisValue(id, a)
	}
	raw := -1
	switch a {
	case ebiten.StandardGamepadAxisLeftStickHorizontal:
		raw = 0
	case ebiten.StandardGamepadAxisLeftStickVertical:
		raw = 1
	}
	if raw < 0 || raw >= rawAxisCountFn(id) {
		return 0
	}
	return rawAxisFn(id, ebiten.GamepadAxisType(raw))
}

// padJustButtons appends the standard buttons of pad id that started being pressed this tick.
func padJustButtons(id ebiten.GamepadID, buf []ebiten.StandardGamepadButton) []ebiten.StandardGamepadButton {
	if rawStdFn(id) {
		return inpututil.AppendJustPressedStandardGamepadButtons(id, buf)
	}
	s := rawPadState(id)
	for b := ebiten.StandardGamepadButton(0); b <= ebiten.StandardGamepadButtonMax; b++ {
		bit := uint32(1) << uint(b)
		if s.cur&bit != 0 && s.prev&bit == 0 {
			buf = append(buf, b)
		}
	}
	return buf
}

// padAnyJust: any button of pad id (mapped or not) was just pressed: a pad that moves a button is a pad.
func padAnyJust(id ebiten.GamepadID) bool {
	return len(padJustButtonsFn(id, nil)) > 0 || rawAnyJustFn(id)
}

var padJustButtonsFn = padJustButtons
