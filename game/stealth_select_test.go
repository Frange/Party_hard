package game

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- the stealth mode in the level selector -----------------------------------------------------------------

func TestStealthOfferedInExactlyTwoParties(t *testing.T) {
	if len(sthLevels) != 2 {
		t.Fatalf("the stealth mode starts in 2 parties, the list has %d", len(sthLevels))
	}
	n := 0
	for i := range campaignLevels {
		if sthOffered(i) {
			n++
			ic := campaignLevels[i].icon
			if ic == mazeIcon || campaignRetired(i) || campaignLevels[i].icon == "station" {
				t.Errorf("party %d (%s) cannot offer the stealth mode", i, ic)
			}
		}
	}
	if n != 2 {
		t.Errorf("%d parties offer the stealth mode", n)
	}
	// one before the middle of the list, one towards the middle
	rows := campaignShown()
	var slots []int
	for s := 0; s < rows; s++ {
		if sthOffered(campaignAtSlot(s)) {
			slots = append(slots, s+1)
		}
	}
	if len(slots) != 2 || slots[0] > rows/2 || slots[1] < rows/3 || slots[1] > rows*2/3+1 {
		t.Errorf("rows %v of %d: one before the middle and one towards it", slots, rows)
	}
	t.Logf("stealth rows: %v of %d", slots, rows)
	if sthOffered(-1) || sthOffered(len(campaignLevels)+3) {
		t.Error("a party outside the campaign never offers it")
	}
}

func TestStealthUnlocksOnlyWithEveryPartyWon(t *testing.T) {
	g := testGame()
	g.progress.Stats = map[string]int{}
	if g.sthUnlocked() {
		t.Fatal("a new game has it locked")
	}
	var last int
	for _, i := range campaignSlots() {
		if i == mazeIdx || i >= campaignN {
			continue
		}
		g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
		last = i
		if i != campaignSlots()[len(campaignSlots())-1] && g.sthUnlocked() {
			// (the maze is skipped, so the last real party decides)
		}
	}
	if !g.sthUnlocked() {
		t.Fatal("every party won (the bonus maze apart): unlocked")
	}
	delete(g.progress.Stats, fmt.Sprintf("won_%d", last))
	if g.sthUnlocked() {
		t.Error("one party missing: locked")
	}
	g.progress.Stats[fmt.Sprintf("won_%d", last)] = 1
	delete(g.progress.Stats, fmt.Sprintf("won_%d", campaignIdx("house")))
	if g.sthUnlocked() {
		t.Error("the first party missing: locked")
	}
	// the bonus maze does not count either way
	g.progress.Stats[fmt.Sprintf("won_%d", campaignIdx("house"))] = 1
	delete(g.progress.Stats, fmt.Sprintf("won_%d", mazeIdx))
	if !g.sthUnlocked() {
		t.Error("the bonus maze is not needed")
	}
}

func TestStealthFromSelectorFreezesAndGivesTheProgressBack(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	oldP := cloneProgress(g.progress)
	t.Cleanup(func() {
		progressFrozen, g.progress, g.sthFrozen = oldF, oldP, nil
		g.stealth, g.stealthNext, g.sth = false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = false
	g.progress.Stats = map[string]int{}
	g.progress.Unlocked = 99
	house := campaignIdx("house")
	if g.startStealthFromSelector(house) || g.stealth {
		t.Fatal("locked: it must not start")
	}
	for _, i := range campaignSlots() {
		if i != mazeIdx && i < campaignN {
			g.progress.Stats[fmt.Sprintf("won_%d", i)] = 1
		}
	}
	if g.startStealthFromSelector(campaignIdx("stadium")) || g.stealth {
		t.Fatal("a party that does not offer it must not start")
	}
	before := cloneProgress(g.progress)
	if !g.startStealthFromSelector(house) || !g.stealth || g.mode != ModePlay {
		t.Fatal("unlocked: the stealth party starts")
	}
	if !progressFrozen || g.sthFrozen == nil {
		t.Fatal("the progress must be frozen while it runs")
	}
	if g.sth.intro <= 0 {
		t.Error("the plate of the mode is shown on entering")
	}
	g.stat("kills", 7) // anything that changes the memory of the progress while it runs
	g.stealthExit()
	g.stealthFreezeWatch()
	if progressFrozen || g.sthFrozen != nil {
		t.Error("the freeze must be released")
	}
	if g.progress.Stats["kills"] != before.Stats["kills"] || g.progress.Unlocked != before.Unlocked {
		t.Error("the progress was changed by a stealth party")
	}
	if g.mode != ModeLevelSelect {
		t.Errorf("the end goes back to the selector (mode %d)", g.mode)
	}
}

func TestStealthPlateStopsTheGameAndRetryDoesNotShowIt(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealthNext, g.sth = false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	g.startStealth(0)
	if g.sth.intro != sthIntroTime {
		t.Fatalf("plate %.1f s expected, %.1f", sthIntroTime, g.sth.intro)
	}
	if g.sth.grace != sthGraceTime {
		t.Errorf("a grace time without detection at the start: %.1f", g.sth.grace)
	}
	t0 := g.time
	pos := g.p.pos
	for i := 0; i < 90; i++ {
		g.updatePlay(1.0 / 60)
	}
	if g.time != t0 || g.p.pos != pos {
		t.Error("the game is stopped while the plate shows")
	}
	if g.sth.intro >= sthIntroTime-1 {
		t.Errorf("the plate counts down (%.2f)", g.sth.intro)
	}
	// the action key skips it, but not in the first instants
	navFake = map[Action]bool{actInteract: true}
	t.Cleanup(func() { navFake = nil })
	g.sth.intro, g.sth.introAge = 2, 0.1
	g.stealthIntroTick(1.0 / 60)
	if g.sth.intro <= 0 {
		t.Error("a key held from before must not skip it at once")
	}
	g.sth.introAge = sthIntroMin
	g.stealthIntroTick(1.0 / 60)
	if g.sth.intro != 0 {
		t.Error("the action key skips the plate")
	}
	navFake = nil
	// it ends by itself
	g.sth.intro, g.sth.introAge = 0.05, 1
	g.stealthIntroTick(0.1)
	if g.sth.intro > 0 {
		t.Error("it ends by time")
	}
	// retry (R, the retry of the defeat): no plate; a new entry: plate
	g.startLevel(g.levelIdx)
	if !g.stealth || g.sth.intro != 0 {
		t.Errorf("retry: stealth %v plate %.1f", g.stealth, g.sth.intro)
	}
	g.startStealth(0)
	if g.sth.intro <= 0 {
		t.Error("entering again shows the plate again")
	}
}

func TestStealthHasNoTrapsPoisonSuitsOrHidingPlaces(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealthNext, g.sth = false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	for _, idx := range []int{0, campaignIdx("italy"), campaignIdx("beach"), campaignIdx("casino"), campaignIdx("snow"), campaignIdx("roof")} {
		g.startStealth(idx)
		g.sth.intro = 0
		for _, pr := range g.lvl.Props {
			if pr.gone {
				continue
			}
			if sthStripProp(pr) {
				t.Errorf("level %d: %s (hide %v poison %v trap %q item %q) is left", idx, pr.Name, pr.K.Hide, pr.K.Poison, pr.K.Trap, pr.K.Item)
			}
		}
	}
	// the keys do nothing: a bush, a trap and a bowl of punch next to the player
	g.startStealth(0)
	g.sth.intro = 0
	for name, k := range propKinds {
		if !(k.Hide || k.Poison || k.Trap != "") || k.NoSolid {
			continue
		}
		g.p.pos = g.lvl.NearestFree(g.lvl.Def.Start)
		pr := &Prop{Name: name, K: k, X: g.p.pos.X, Y: g.p.pos.Y - 6, Foot: Rect{g.p.pos.X - 6, g.p.pos.Y - 8, 12, 8}}
		g.lvl.Props = append(g.lvl.Props, pr)
		g.p.item = "poison"
		g.p.doses = poisonDoses
		g.interact()
		if g.p.hidden || pr.armT > 0 || pr.armed || pr.armWait {
			t.Errorf("%s: the stealth mode must ignore it (hidden %v armed %v)", name, g.p.hidden, pr.armT > 0 || pr.armed)
		}
		g.lvl.Props = g.lvl.Props[:len(g.lvl.Props)-1]
		g.p.item = ""
	}
	// the help only lists the box
	if l := g.helpModeList(); len(l) != 1 {
		t.Errorf("1P help: %d lines", len(l))
	}
	g.stealth = false
	if len(g.helpModeList()) != len(helpModes) {
		t.Error("the normal help is untouched")
	}
}

func TestStealthGuestCounts(t *testing.T) {
	oldF := progressFrozen
	g := layerGame(t, false)
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealth2, g.stealthNext, g.stealth2Next, g.sth = false, false, false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	if sthGuests < 30 || sthGuests > 45 || sthGuests2P <= sthGuests || sthGuests2P > 95 {
		t.Fatalf("guest counts %d / %d", sthGuests, sthGuests2P)
	}
	g.startStealth(0)
	n := 0
	for _, gu := range g.guests {
		if gu.perf == "" && !gu.out() {
			n++
		}
	}
	if n > sthGuests || n < sthGuests-6 {
		t.Errorf("1 player: %d guests, expected about %d", n, sthGuests)
	}
}

// The SIGILO button of the card: inside it, clear of the records line and of the text above, locked and open.
func TestStealthButtonGeometryAndDrawing(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		setLang(t, lang)
		g := layerGame(t, false)
		x, y, w, h := sthBtnRect()
		divY, _, _, _, _, _ := recCardGeom()
		if x < levelCardX+8 || x+w > levelCardX+levelCardW-8 || y+h > divY-selCardGap+0.5 || y < levelCardY+8 {
			t.Errorf("button %.0f,%.0f %.0fx%.0f outside the card or glued to the line of records (div %.0f)", x, y, w, h, divY)
		}
		for _, unlocked := range []bool{false, true} {
			dbgSthUnlock = unlocked
			t.Cleanup(func() { dbgSthUnlock = false })
			if tw := g.textW(tr(g.sthBtnLabel()), 1) + 12 + 6; tw > w-12 {
				t.Errorf("%s unlocked=%v: label %.0f px in a %.0f px button", lang, unlocked, tw, w)
			}
		}
		shown := campaignShown()
		for sel := 0; sel < shown; sel++ {
			idx := campaignAtSlot(sel)
			if !sthOffered(idx) {
				if g.sthCardIdx(sel, shown) >= 0 {
					t.Errorf("row %d has the button without offering it", sel)
				}
				continue
			}
			g.progress.Unlocked = 99
			L, _, ok := g.levelCardFor(sel, shown)
			if !ok {
				t.Fatalf("row %d: no card", sel)
			}
			bottom := 0.0
			for _, l := range L.lines {
				if b := l.y + cardPitch(l.scale); b > bottom {
					bottom = b
				}
			}
			if bottom > y-4 {
				t.Errorf("%s row %d: the card text reaches %.0f, the button starts at %.0f", lang, sel, bottom, y)
			}
			if L.cut {
				t.Errorf("%s row %d: the card text is cut", lang, sel)
			}
			img := ebiten.NewImage(screenW, screenH)
			g.menuSel = sel
			for _, unlocked := range []bool{false, true} {
				dbgSthUnlock = unlocked
				g.drawLevelCard(img, shown)
			}
			dbgSthUnlock = false
		}
	}
}
