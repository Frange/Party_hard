package game

import (
	"encoding/hex"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// fakeRawPad is a connected pad seen through the raw hardware hooks of padraw.go.
type fakeRawPad struct {
	std   bool
	nBtn  int
	sdlID string
	btn   map[int]bool
	axes  []float64
}

type fakeRawHW struct {
	pads map[ebiten.GamepadID]*fakeRawPad
	tick int64
}

// rawPadTestSetup plugs fake pads into the raw hooks (the real wrappers padHeldAny & co. stay in place) and
// restores every global afterwards.
func rawPadTestSetup(t *testing.T) *fakeRawHW {
	t.Helper()
	hw := &fakeRawHW{pads: map[ebiten.GamepadID]*fakeRawPad{}}
	o1, o2, o3, o4, o5, o6, o7, o8, o9 := rawPadIDsFn, rawStdFn, rawBtnCountFn, rawBtnFn, rawAxisCountFn, rawAxisFn, rawTickFn, rawSDLIDFn, rawAnyJustFn
	p1, p2, p3, p4, p5 := padIDsFn, padHeldFn, padJustFn, padAxisFn, padButtonsFn
	oSnaps, oTwo, oIn, oDev, oPref, oTwoMode := rawPadSnaps, twoInput, inputP, playerDev, devPref, twoPlayerMode
	oB, oB2, oNav, oBack, oFocus := binds, binds2, navFake, backInject, backFocus
	t.Cleanup(func() {
		rawPadIDsFn, rawStdFn, rawBtnCountFn, rawBtnFn, rawAxisCountFn, rawAxisFn, rawTickFn, rawSDLIDFn, rawAnyJustFn = o1, o2, o3, o4, o5, o6, o7, o8, o9
		padIDsFn, padHeldFn, padJustFn, padAxisFn, padButtonsFn = p1, p2, p3, p4, p5
		rawPadSnaps, twoInput, inputP, playerDev, devPref, twoPlayerMode = oSnaps, oTwo, oIn, oDev, oPref, oTwoMode
		binds, binds2, navFake, backInject, backFocus = oB, oB2, oNav, oBack, oFocus
	})
	padIDsFn, padHeldFn, padJustFn, padAxisFn, padButtonsFn = defaultPadIDs, padHeldAny, padJustAny, padAxisAny, padJustButtons
	rawPadSnaps = map[ebiten.GamepadID]*rawPadSnap{}
	twoInput, inputP, twoPlayerMode = false, 0, false
	devPref = [2]int{devAutoPref, devAutoPref}
	binds, binds2, navFake, backInject, backFocus = defaultBindings(), defaultBindings2(), nil, false, false
	rawPadIDsFn = func() []ebiten.GamepadID {
		var ids []ebiten.GamepadID
		for id := range hw.pads {
			ids = append(ids, id)
		}
		return ids
	}
	rawStdFn = func(id ebiten.GamepadID) bool { p := hw.pads[id]; return p != nil && p.std }
	rawBtnCountFn = func(id ebiten.GamepadID) int {
		if p := hw.pads[id]; p != nil {
			return p.nBtn
		}
		return 0
	}
	rawBtnFn = func(id ebiten.GamepadID, b ebiten.GamepadButton) bool {
		p := hw.pads[id]
		return p != nil && p.btn[int(b)]
	}
	rawAxisCountFn = func(id ebiten.GamepadID) int {
		if p := hw.pads[id]; p != nil {
			return len(p.axes)
		}
		return 0
	}
	rawAxisFn = func(id ebiten.GamepadID, a ebiten.GamepadAxisType) float64 { return hw.pads[id].axes[int(a)] }
	rawTickFn = func() int64 { return hw.tick }
	rawSDLIDFn = func(id ebiten.GamepadID) string {
		if p := hw.pads[id]; p != nil {
			return p.sdlID
		}
		return ""
	}
	rawAnyJustFn = func(ebiten.GamepadID) bool { return false }
	return hw
}

func (hw *fakeRawHW) plug(id ebiten.GamepadID, nBtn int) *fakeRawPad {
	p := &fakeRawPad{nBtn: nBtn, btn: map[int]bool{}, axes: make([]float64, 4), sdlID: "03000000aaaa0000bbbb000000000000"}
	hw.pads[id] = p
	return p
}

// A pad Ebiten has no standard mapping for (a generic Bluetooth pad) is detected and drives the game.
func TestRawPadDetectedAndDrivesActions(t *testing.T) {
	hw := rawPadTestSetup(t)
	if padConnected() {
		t.Fatal("no pad plugged in yet")
	}
	p := hw.plug(5, 12) // 12 buttons, no hat: □ X O △ L1 R1 L2 R2 SELECT START L3 R3
	if !padConnected() || len(padList()) != 1 {
		t.Fatalf("a non-standard pad must count as connected, padList=%v", padList())
	}
	hw.tick = 1
	if actAttack.held() {
		t.Fatal("nothing pressed yet")
	}
	p.btn[1] = true // X (cross): attack / confirm
	hw.tick = 2
	if !actAttack.held() || !actConfirm.just() {
		t.Fatal("raw button 1 must be X (attack held, confirm just pressed)")
	}
	hw.tick = 3
	if actConfirm.just() {
		t.Fatal("a held button is just pressed only on its first tick")
	}
	if !actAttack.held() {
		t.Fatal("still held")
	}
	p.btn[1], p.btn[2], p.btn[9] = false, true, true
	hw.tick = 4
	if !actInteract.held() || !padJustPressed(ebiten.StandardGamepadButtonCenterRight) {
		t.Fatal("raw 2 must be O (interact) and raw 9 START")
	}
	p.btn[5] = true
	hw.tick = 5
	if !actRun.held() {
		t.Fatal("raw 5 must be R1 (run)")
	}
}

// Movement: the left stick on axes 0/1 and a hat counted as the last 4 buttons.
func TestRawPadStickAndHat(t *testing.T) {
	hw := rawPadTestSetup(t)
	p := hw.plug(3, 16) // 12 buttons + one hat
	hw.tick = 1
	p.axes[0], p.axes[1] = 0.9, 0.1
	if dx, dy := padAxis(); dx != 0.9 || dy != 0 {
		t.Fatalf("stick: got %v,%v want 0.9,0 (dead zone on y)", dx, dy)
	}
	p.axes[0] = 0
	p.btn[12] = true // hat up
	hw.tick = 2
	if dx, dy := padAxis(); dx != 0 || dy != -1 {
		t.Fatalf("hat up: got %v,%v", dx, dy)
	}
	if !actUp.held() {
		t.Fatal("the hat up is the D-pad up (actUp)")
	}
	p.btn[12], p.btn[15] = false, true // hat left
	hw.tick = 3
	if dx, _ := padAxis(); dx != -1 {
		t.Fatalf("hat left: dx=%v", dx)
	}
}

// A macOS GameController pad with no mapping: Ebiten's own order A B X Y L1 R1 (L3 R3 SELECT HOME START) + d-pad,
// triggers on axes 2 / 5.
func TestRawPadGameControllerLayout(t *testing.T) {
	hw := rawPadTestSetup(t)
	guid := make([]byte, 16)
	guid[0], guid[14] = 5, 'm'
	mask := uint16(1<<4 | 1<<6) // SELECT (Back) and START, no L3/R3/HOME
	guid[12], guid[13] = byte(mask), byte(mask>>8)
	btn, trig := rawLayout(12, hex.EncodeToString(guid))
	want := []ebiten.StandardGamepadButton{
		ebiten.StandardGamepadButtonRightBottom, ebiten.StandardGamepadButtonRightRight,
		ebiten.StandardGamepadButtonRightLeft, ebiten.StandardGamepadButtonRightTop,
		ebiten.StandardGamepadButtonFrontTopLeft, ebiten.StandardGamepadButtonFrontTopRight,
		ebiten.StandardGamepadButtonCenterLeft, ebiten.StandardGamepadButtonCenterRight,
		ebiten.StandardGamepadButtonLeftTop, ebiten.StandardGamepadButtonLeftRight,
		ebiten.StandardGamepadButtonLeftBottom, ebiten.StandardGamepadButtonLeftLeft,
	}
	for i := range want {
		if btn[i] != want[i] {
			t.Fatalf("GC raw %d = %v, want %v", i, btn[i], want[i])
		}
	}
	if trig != [2]int{2, 5} {
		t.Fatalf("GC triggers on %v", trig)
	}
	p := hw.plug(9, 12)
	p.sdlID = hex.EncodeToString(guid)
	p.axes = make([]float64, 6)
	p.axes[5] = 1 // R2 pulled
	p.btn[0] = true
	hw.tick = 1
	if !actImmune.held() || !actAttack.held() {
		t.Fatal("GC pad: R2 from axis 5 (immunity) and A = X (attack)")
	}
}

// Standard pads keep their place in front ("Mando 1/2" do not move); a raw pad is the next one, and with
// two players each pad drives only its player.
func TestRawPadOrderAndTwoPlayers(t *testing.T) {
	hw := rawPadTestSetup(t)
	a := hw.plug(2, 12) // raw
	b := hw.plug(7, 12)
	b.std = true // standard: its buttons come from the standard API (not pressed in a test)
	if l := padList(); len(l) != 2 || l[0] != 7 || l[1] != 2 {
		t.Fatalf("standard first: %v", l)
	}
	twoPlayerMode = true
	refreshPlayerDevices()
	if playerDev != [2]int{0, 1} {
		t.Fatalf("two pads: one each, got %v", playerDev)
	}
	twoInput = true
	a.btn[1] = true
	hw.tick = 1
	if actAttack.heldFor(0) {
		t.Fatal("player 1 (Mando 1, the standard pad) must not read the raw pad of player 2")
	}
	if !actAttack.heldFor(1) {
		t.Fatal("player 2 plays with the raw pad")
	}
}

// Hot plug: the list is read every time, a pad plugged in or pulled out is seen at once.
func TestRawPadHotPlug(t *testing.T) {
	hw := rawPadTestSetup(t)
	if padConnected() {
		t.Fatal("empty")
	}
	p := hw.plug(4, 12)
	p.btn[1] = true
	hw.tick = 1
	if !padConnected() || !actAttack.held() {
		t.Fatal("plugged in while running: detected at once")
	}
	delete(hw.pads, 4)
	hw.tick = 2
	if padConnected() || actAttack.held() {
		t.Fatal("pulled out: gone at once")
	}
}

// A pad button in settings.json out of range falls back to the default (never an unusable binding).
func TestBindingFromBrokenPadValue(t *testing.T) {
	def := defaultBindings()[actAttack]
	if got := bindingFrom(savedBinding{Keys: []string{"Space"}, Pad: 99}, def); got.Pad != def.Pad {
		t.Fatalf("pad 99 -> %v, want the default %v", got.Pad, def.Pad)
	}
	if got := bindingFrom(savedBinding{Keys: []string{"Space"}, Pad: -1}, def); got.Pad != noPad {
		t.Fatal("-1 (cleared by the player) stays cleared")
	}
}
