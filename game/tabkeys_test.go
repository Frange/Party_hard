package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// menuHW: a fake mouse, two fake pads and a fake Q / E; everything is put back by t.Cleanup.
type menuHW struct {
	x, y  int
	click bool
	just  map[ebiten.StandardGamepadButton]bool // pressed this frame (pad 2)
	axis  float64                               // where the sticks rest
	key   ebiten.Key
}

func menuFake(t *testing.T) *menuHW {
	f := &menuHW{x: -1, y: -1, just: map[ebiten.StandardGamepadButton]bool{}, key: noKey}
	oc, ok, ot, oi, oj, oh, oa, os := mouseCursorFn, mouseClickFn, tabKeyFn, padIDsFn, padJustFn, padHeldFn, padAxisFn, rawStdFn
	ob := padButtonsFn
	mouseCursorFn = func() (int, int) { return f.x, f.y }
	mouseClickFn = func() bool { return f.click }
	tabKeyFn = func(k ebiten.Key) bool { return k == f.key }
	padIDsFn = func() []ebiten.GamepadID { return []ebiten.GamepadID{1, 2} }
	padJustFn = func(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool { return id == 2 && f.just[b] }
	padHeldFn = padJustFn
	padAxisFn = func(ebiten.GamepadID, ebiten.StandardGamepadAxis) float64 { return f.axis }
	rawStdFn = func(ebiten.GamepadID) bool { return true }
	padButtonsFn = func(_ ebiten.GamepadID, buf []ebiten.StandardGamepadButton) []ebiten.StandardGamepadButton {
		return buf
	}
	t.Cleanup(func() {
		mouseCursorFn, mouseClickFn, tabKeyFn, padIDsFn, padJustFn, padHeldFn, padAxisFn, rawStdFn = oc, ok, ot, oi, oj, oh, oa, os
		padButtonsFn = ob
		backFocus, backInject = false, false
	})
	return f
}

func menuTestGame(t *testing.T, mode Mode) *Game {
	g := backGame(t, backCase{mode: mode, set: func(*Game) {}})
	w, owned, tab, sel := g.progress.Wallet, g.progress.Owned, settingsTab, g.setSel
	two := twoPlayerMode
	t.Cleanup(func() {
		g.progress.Wallet, g.progress.Owned, settingsTab, g.setSel = w, owned, tab, sel
		g.shopBuyOpen, g.shopBuyFocus, g.shopScroll, g.trophyTab, g.dbg.page = false, false, 0, 0, 0
		twoPlayerMode = two
		g.syncShop()
	})
	return g
}

// The user's bug: with two pads connected the mouse could not press things. A jumpy d-pad and drifting sticks.
func TestMouseWorksWithTwoNoisyPads(t *testing.T) {
	f := menuFake(t)
	f.axis = 0.9
	f.just[ebiten.StandardGamepadButtonLeftBottom] = true
	f.just[ebiten.StandardGamepadButtonRightRight] = true // and a jumpy "back"

	g := menuTestGame(t, ModeScenes)
	g.sceneSel = 0
	f.x, f.y, f.click = 400, int(sceneRowY(3))+6, true
	g.updateScenes()
	if g.sceneSel != 3 {
		t.Errorf("scenes: the click picked row %d, want 3", g.sceneSel)
	}

	g = menuTestGame(t, ModeSettings)
	settingsTab, g.setSel = 0, setRowLang
	f.x, f.y = int(setTabX[1]), setTabY+5
	g.updateSettings()
	if settingsTab != 1 || g.mode != ModeSettings {
		t.Errorf("settings: the click did not open the tab J2 (tab %d mode %d)", settingsTab, g.mode)
	}
	g.setSel, g.capturing = 0, true // waiting for a key: a click gets out
	g.updateSettings()
	if g.capturing {
		t.Error("settings: a click does not cancel the key capture")
	}
	settingsTab = 0

	g = menuTestGame(t, ModeShop)
	g.shopTab, g.shopSel, g.shopScroll, g.progress.Wallet, g.progress.Owned = shopFlat[0], 0, 0, 100000, nil
	g.syncShop()
	g.shopBuyFocus = true // the focus of the keys must not swallow the click on a row
	id := g.shopItems()[2].id
	f.x, f.y = 300, int(shopListY)+2*28+10
	g.updateShop()
	if !ownedID(id) || g.mode != ModeShop {
		t.Errorf("shop: the click on the third row did not buy it (%s, mode %d)", id, g.mode)
	}

	g = menuTestGame(t, ModeDebug)
	g.dbg.page, g.dbgSel = 0, 0
	x, w := debugTabRect(2)
	f.x, f.y = int(x+w/2), int(debugTabY)+5
	g.updateDebug()
	if g.dbg.page != 2 {
		t.Errorf("debug: the click did not open page 2 (%d)", g.dbg.page)
	}

	g = menuTestGame(t, ModeTrophies)
	g.goTab(tabTrophies)
	r := g.goalTabRects()[tabKillers]
	f.x, f.y = int(r[0]+r[2]/2), int(r[1]+r[3]/2)
	g.updateTrophies()
	if g.trophyTab != tabKillers || g.mode != ModeTrophies {
		t.Errorf("goals: the click did not open the tab (tab %d mode %d)", g.trophyTab, g.mode)
	}

	// L1 had left the focus on ATRÁS: the mouse takes it away
	g = menuTestGame(t, ModeScenes)
	backFocus = true
	g.backUpdate()
	if backFocus {
		t.Error("a click leaves the focus on ATRÁS")
	}
}

// A resting stick off centre is not "using the pad": the hover scroll of the lists must go on working.
func TestDriftingStickDoesNotBlockHoverScroll(t *testing.T) {
	f := menuFake(t)
	f.axis = 0.8
	edgeInputKeys() // the first look
	if edgeInputKeys() {
		t.Error("a stick that does not move counts as input")
	}
}

func TestTabsOnlyWithShoulders(t *testing.T) {
	f := menuFake(t)
	l1, r1 := ebiten.StandardGamepadButtonFrontTopLeft, ebiten.StandardGamepadButtonFrontTopRight
	cases := []struct {
		name string
		mode Mode
		page func(g *Game) int
		n    int
		upd  func(g *Game)
	}{
		{"settings", ModeSettings, func(*Game) int { return settingsTab }, 2, (*Game).updateSettings},
		{"shop", ModeShop, func(g *Game) int { return g.shopPos() }, len(shopFlat), (*Game).updateShop},
		{"goals", ModeTrophies, func(g *Game) int { return g.trophyTab }, tabCount, (*Game).updateTrophies},
		{"debug", ModeDebug, func(g *Game) int { return g.dbg.page }, dbgPages, (*Game).updateDebug},
	}
	for _, c := range cases {
		g := menuTestGame(t, c.mode)
		settingsTab, g.setSel, g.trophyTab, g.dbg.page, g.dbgSel = 0, setRowLang+0, 0, 0, 0
		g.setSel = 0
		g.shopTab, g.shopSel, g.shopScroll, g.shopBuyFocus = shopFlat[0], 0, 0, false
		step := func(what string, want int) {
			t.Helper()
			c.upd(g)
			g.backUpdate()
			if got := c.page(g); got != want {
				t.Errorf("%s, %s: page %d, want %d", c.name, what, got, want)
			}
			navFake, f.key, backFocus, backInject = nil, noKey, false, false
			clear(f.just)
		}
		// the arrows never leave the page (settings left / right on the rows of a key change the column)
		for _, a := range []Action{actRight, actLeft, actUp, actDown} {
			for i := 0; i < 60; i++ {
				navFake = map[Action]bool{a: true}
				step(actionNames[a], 0)
				if t.Failed() {
					t.FailNow()
				}
			}
		}
		if c.name == "shop" {
			g.shopTab = shopFlat[0]
		}
		f.just[r1] = true
		step("R1", 1)
		f.just[l1] = true
		step("L1", 0)
		f.key = tabKeyNext
		step("E", 1)
		f.key = tabKeyPrev
		step("Q", 0)
		f.just[l1] = true
		step("L1 from the first", c.n-1)
		if g.mode != c.mode {
			t.Errorf("%s: left the screen", c.name)
		}
	}
}

// L1 belongs to the tabs where there are tabs; elsewhere it still focuses ATRÁS.
func TestL1DoesNotFocusBackOnTabScreens(t *testing.T) {
	f := menuFake(t)
	of := backFocusFn
	t.Cleanup(func() { backFocusFn = of })
	backFocusFn = func() bool { return padJustPressed(ebiten.StandardGamepadButtonFrontTopLeft) }
	f.just[ebiten.StandardGamepadButtonFrontTopLeft] = true
	for _, c := range []struct {
		mode Mode
		want bool
	}{{ModeShop, false}, {ModeTrophies, false}, {ModeDebug, false}, {ModeSettings, false}, {ModeScenes, true}} {
		g := menuTestGame(t, c.mode)
		backFocus = false
		g.backUpdate()
		if backFocus != c.want {
			t.Errorf("mode %d: focus on ATRÁS %v, want %v", c.mode, backFocus, c.want)
		}
		backFocus = false
	}
}

func TestShopBuyAllIsFirstAndSafe(t *testing.T) {
	f := menuFake(t)
	g := menuTestGame(t, ModeShop)
	g.progress.Wallet, g.progress.Owned = 100000, nil
	g.syncShop()
	g.shopGo(0)
	if !g.shopBuyFocus {
		t.Fatal("the cursor does not start on COMPRAR TODO")
	}
	if shopBuyY+shopBuyH+12 > shopListY || shopListY+(shopRows-1)*28+26+10 > shopCountY || shopCountY+22 > shopMsgY || shopBuyY < shopTabChipY+tabChipH+12 {
		t.Error("COMPRAR TODO, the rows, the counters and the message touch")
	}
	press := func(a Action) {
		navFake = map[Action]bool{a: true}
		g.updateShop()
		navFake = nil
	}
	press(actConfirm)
	if !g.shopBuyOpen || g.shopBuyYes {
		t.Fatalf("A on COMPRAR TODO: open %v, YES chosen %v (want the question, on NO)", g.shopBuyOpen, g.shopBuyYes)
	}
	press(actConfirm)
	if g.shopBuyOpen || g.progress.Wallet != 100000 || len(g.progress.Owned) != 0 {
		t.Fatal("A twice bought something")
	}
	press(actDown)
	if g.shopBuyFocus || g.shopSel != 0 {
		t.Errorf("down from COMPRAR TODO: focus %v row %d", g.shopBuyFocus, g.shopSel)
	}
	press(actUp)
	if !g.shopBuyFocus {
		t.Error("up from the first row does not go back to COMPRAR TODO")
	}
	g.shopBuyFocus = false
	f.x, f.y, f.click = int(shopBuyX)+20, int(shopBuyY)+8, true
	g.updateShop()
	if !g.shopBuyOpen {
		t.Error("the mouse does not press COMPRAR TODO")
	}
}
