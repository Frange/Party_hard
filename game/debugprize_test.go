package game

import (
	"encoding/json"
	"strings"
	"testing"
)

func prizeGame(t *testing.T) *Game {
	t.Helper()
	snapshotGlobals(t)
	snapshotLang(t)
	oNav, oBack := navFake, backInject
	t.Cleanup(func() { navFake, backInject = oNav, oBack })
	progressFrozen, debugSnap, debugPrevFrozen = true, nil, false // in memory only: never the real progress.json
	g := layerGame(t, false)
	g.progress.DebugPrize = 0
	g.debugMenu, g.konamiOn, g.konami = false, false, 0
	g.dbg, g.mainSel = debugState{}, 0
	g.allFx = allTrophiesFx{}
	g.murray, g.blood, g.toasts, g.done100T = murrayOffer{}, bloodFx{}, nil, 0 // the shared game keeps what the last test left
	// points of a party an earlier test left on the shared game: the menu banks them (bankPoints) into the progress, adding the stats
	// "earned" and "best" (TestBossDebugPageListsTheTable: "the progress changed", seed 777)
	g.points = 0
	// v1.9.202: g.bossBack (a boss fight launched from DEBUG > JEFES) left true on the shared game by an earlier test made the first
	// Update of the next one jump to ModeDebug (bossDebugReturn), freezing Murrey: TestBloodDemoEndsAndReturnsToDebug failed with
	// -shuffle 1795686704690910000. Clean at start and at the end.
	g.bossBack = false
	t.Cleanup(func() { g.bossBack = false })
	// v1.9.1 (area C, C10): a window left open by an earlier test (the trophy list, the help, the pause, the goal detail) makes
	// Update return before the menu runs: Murrey "did not come" with -shuffle. The menu starts clean in every test.
	oPause, oPauseNow, oGoal := g.pause, pauseNow, goalDet.open
	g.trophyOv, g.helpOv, g.pause, pauseNow, goalDet.open, g.iconMode = false, false, pauseState{}, false, false, false
	t.Cleanup(func() { g.trophyOv, g.helpOv, g.pause, pauseNow, goalDet.open = false, false, oPause, oPauseNow, oGoal })
	t.Cleanup(func() {
		g.konamiOn, g.konami, g.progress.MenuTier = false, 0, 0
		g.murray, g.blood, g.toasts, g.done100T = murrayOffer{}, bloodFx{}, nil, 0 // Murrey's focus and talk must not leak into the next test (shared game)
		g.progress.DebugPrize, g.progress.HellDone, g.progress.HellUnlocked, g.progress.HellTold = 0, false, false, false
	})
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats["won_island"] = 1 // the offer needs the secret island won too (debugprize.go murreyReady)
	t.Cleanup(func() { delete(g.progress.Stats, "won_island") })
	g.mode = ModeMenu
	return g
}

func hasDebugRow(g *Game) bool {
	for _, id := range g.menuList() {
		if id == menuDebug {
			return true
		}
	}
	return false
}

// pressSeq presses the actions one per frame in the main menu (Game.Update).
func pressSeq(t *testing.T, g *Game, seq []Action) {
	t.Helper()
	for _, a := range seq {
		navFake = map[Action]bool{a: true}
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
		navFake = nil
		if err := g.Update(); err != nil { // a frame with nothing pressed between presses
			t.Fatal(err)
		}
	}
}

// The secret code opens the DEBUG row on any save (v1.9.1 final: the HellDone rule was revoked); a wrong key
// resets it; nothing is saved.
func TestKonamiOpensDebugOnEmptySave(t *testing.T) {
	g := prizeGame(t)
	debugFlagForce = -1
	t.Cleanup(func() { debugFlagForce = 0 })
	g.progress = Progress{Stats: map[string]int{"played": 1}, Trophies: map[string]bool{}, HellDone: true, HellTold: true}
	g.mode = ModeMenu
	if hasDebugRow(g) {
		t.Fatal("DEBUG row without the code")
	}
	pressSeq(t, g, []Action{actUp, actUp, actDown, actDown, actLeft, actLeft, actRight, actLeft, actRight}) // a slip: no
	if hasDebugRow(g) {
		t.Fatal("a wrong sequence opened DEBUG")
	}
	pressSeq(t, g, konamiSeq)
	if !hasDebugRow(g) || !g.konamiOn {
		t.Fatal("the Konami code did not open the DEBUG row")
	}
	if l := g.menuList(); l[0] != menuDebug || g.mainSel != 0 {
		t.Errorf("DEBUG must be the first row and selected: %v sel=%d", l, g.mainSel)
	}
	if g.progress.DebugPrize != 0 || g.menuMsgT <= 0 {
		t.Errorf("secret code: prize=%d msgT=%.1f", g.progress.DebugPrize, g.menuMsgT)
	}
	g.debugBegin()
	g.debugEnd()
	if !hasDebugRow(g) {
		t.Error("the row must survive a DEBUG session")
	}
	if js, _ := json.Marshal(g.progress); strings.Contains(string(js), "konami") {
		t.Error("the code is never saved")
	}
}

// On a brand new save (empty progress, no debug.flag, no flag) the code opens DEBUG; another sequence does not; nothing is saved.
func TestKonamiOpensDebugWithEmptyProgress(t *testing.T) {
	g := prizeGame(t)
	debugFlagForce = -1 // no debug.flag
	t.Cleanup(func() { debugFlagForce = 0 })
	g.progress = Progress{}
	g.mode = ModeMenu
	g.debugMenu = false
	pressSeq(t, g, []Action{actUp, actUp, actDown, actDown, actLeft, actLeft, actRight, actRight, actDown, actDown}) // not the code
	if hasDebugRow(g) || g.konamiOn {
		t.Fatal("another sequence opened DEBUG")
	}
	pressSeq(t, g, konamiSeq)
	if !hasDebugRow(g) || !g.konamiOn {
		t.Fatalf("the Konami code must open DEBUG on an empty save (row=%v on=%v)", hasDebugRow(g), g.konamiOn)
	}
	if g.progress.HellDone || g.progress.DebugPrize != 0 {
		t.Error("the code must not touch the progress")
	}
	for tier := tierBronze; tier <= tierGold; tier++ { // every menu theme/mode
		g.konamiOn, g.konami, g.progress.MenuTier = false, 0, tier
		pressSeq(t, g, konamiSeq)
		if !g.konamiOn || !hasDebugRow(g) {
			t.Errorf("the code does not work in the menu tier %d", tier)
		}
	}
}

// The flags still open DEBUG; the prize no longer does by itself (the popup teaches the code).
func TestDebugRowGates(t *testing.T) {
	g := prizeGame(t)
	debugFlagForce = -1
	t.Cleanup(func() { debugFlagForce = 0 })
	g.progress.DebugPrize = debugPrizeSeen
	if hasDebugRow(g) {
		t.Fatal("the popup alone must not open DEBUG")
	}
	g.debugMenu = true // -menudebug / -debugscreen
	if !hasDebugRow(g) {
		t.Fatal("the command line flag must still open DEBUG")
	}
}

// The pending state comes the first time the save is 100 % (GOLD) and only then; once Murrey has spoken it never returns.
func TestDebugPrizeGrantOnce(t *testing.T) {
	g := prizeGame(t)
	g.progress.MenuTier = tierSilver
	g.grantDebugPrize()
	if g.progress.DebugPrize != 0 {
		t.Fatal("pending before gold")
	}
	g.dbg.tier = tierGold + 1 // -menumode oro / DEBUG row: an override is not an achievement
	g.grantDebugPrize()
	g.dbg.tier = 0
	if g.progress.DebugPrize != 0 {
		t.Fatal("a mode override granted it")
	}
	g.progress.MenuTier = tierGold
	g.grantDebugPrize()
	if g.progress.DebugPrize != debugPrizePending || len(g.toasts) != 0 {
		t.Fatalf("prize %d toasts %d (in the menu there is no notification: Murrey comes)", g.progress.DebugPrize, len(g.toasts))
	}
	g.progress.DebugPrize = debugPrizeSeen
	g.grantDebugPrize() // gold again does not come back
	if g.progress.DebugPrize != debugPrizeSeen {
		t.Error("the state went back")
	}
}

// The mode name under the case, in the colour of the mode, in both languages.
func TestMenuModeName(t *testing.T) {
	snapshotLang(t)
	want := map[int][2]string{
		tierNormal: {"MODO BÁSICO", "BASIC MODE"}, tierBronze: {"MODO BRONCE", "BRONZE MODE"},
		tierSilver: {"MODO PLATA", "SILVER MODE"}, tierGold: {"MODO ORO", "GOLD MODE"},
	}
	g := textGame()
	for tier, w := range want {
		for i, lang := range []string{"es", "en"} {
			uiLang = lang
			if got := tr(menuModeName(tier)); got != w[i] {
				t.Errorf("tier %d [%s]: %q, want %q", tier, lang, got, w[i])
			}
			if x := g.textW(tr(menuModeName(tier)), 1.5); x > 300 {
				t.Errorf("tier %d [%s]: %.0f px is wider than the case area", tier, lang, x)
			}
		}
	}
}

// No grant inside a DEBUG session; wiping the progress drops it.
func TestDebugPrizeNotInSessionAndWiped(t *testing.T) {
	g := prizeGame(t)
	g.progress.MenuTier = tierGold
	g.debugBegin()
	g.grantDebugPrize()
	if g.progress.DebugPrize != 0 {
		t.Error("granted inside a DEBUG session")
	}
	g.debugEnd()
	g.progress.DebugPrize = debugPrizeSeen
	g.wipeProgress()
	if g.progress.DebugPrize != 0 {
		t.Error("the prize survived the wipe")
	}
}

// Old saves (no field) load as "no prize"; the field is not written until it is won; the signed save round-trips.
func TestDebugPrizeSaveCompat(t *testing.T) {
	var old Progress
	if err := json.Unmarshal([]byte(`{"unlocked":5,"stats":{"won_1":1},"trophies":{},"wallet":10,"guestMin":0,"guestMax":0,"owned":[],"equip":{}}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.DebugPrize != 0 {
		t.Error("old save with a prize")
	}
	if js, _ := json.Marshal(old); strings.Contains(string(js), "debugPrize") {
		t.Error("the field must be omitted while 0 (the old save stays byte-compatible)")
	}
	old.DebugPrize = debugPrizeSeen
	data, err := encodeProgress(old)
	if err != nil {
		t.Fatal(err)
	}
	back, signed, err := decodeProgress(data, false)
	if err != nil || !signed || back.DebugPrize != debugPrizeSeen || back.Unlocked != 5 {
		t.Fatalf("round trip: %v signed=%v %+v", err, signed, back)
	}
	if c := cloneProgress(old); c.DebugPrize != debugPrizeSeen {
		t.Error("cloneProgress loses the prize")
	}
}

// Murrey's code bubble fits: its lines are inside the bubble in both languages (no "Konami" in the visible texts).
func TestDebugPrizeTextFits(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	_, _, bw, _ := murrayCodeBubble()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range []string{murreyDebugTitle[0], murreyCodeFull[0], murreyCodeShort[0]} {
			sc := finBubScale
			if s == murreyDebugTitle[0] {
				sc = 2.6
			}
			lines := g.murreyCodeLines(s, murreyStageCodeW)
			if s != murreyCodeFull[0] {
				lines = g.murreyCodeLines(s, murrayCodeW)
			}
			if s == murreyDebugTitle[0] {
				lines = []string{tr(s)}
			}
			if len(lines) > 2 {
				t.Errorf("[%s] %q needs %d lines", lang, s, len(lines))
			}
			for _, l := range lines {
				lim := bw - 2*finBubPad
				if s == murreyCodeFull[0] {
					lim = murreyStageCodeW
				}
				if w := g.textW(l, sc); w > lim {
					t.Errorf("[%s] %q is %.0f px wide for a bubble of %.0f", lang, l, w, bw)
				}
			}
			if strings.Contains(strings.ToLower(tr(s)), "konami") {
				t.Errorf("[%s] %q names the code", lang, s)
			}
		}
	}
}

func TestDebugEventListCoversAll(t *testing.T) {
	if len(debugEvtNames) != evKinds {
		t.Fatalf("debugEvtNames has %d names for %d events (events.go)", len(debugEvtNames), evKinds)
	}
	l := debugEventList()
	if l[0] != "ninguno" || len(l) != 1+evKinds+len(partyEvents()) {
		t.Errorf("event list: %d entries", len(l))
	}
}

// "Jugar una fiesta" offers every played party and the island, never a retired one.
func TestDebugPartiesNoRetired(t *testing.T) {
	l := debugParties()
	if l[len(l)-1] != specialJurassic || len(l) != campaignShown()+1 {
		t.Fatalf("parties %d, shown %d", len(l), campaignShown())
	}
	for _, i := range l[:len(l)-1] {
		if campaignRetired(i) {
			t.Errorf("retired party %d offered", i)
		}
	}
}

// The row "Jugar una fiesta" starts the chosen party with the forced event, progress frozen; leaving DEBUG clears it.
func TestDebugPlayPartyForcesEvent(t *testing.T) {
	g := prizeGame(t)
	progressFrozen = false
	old := testStartLevel
	t.Cleanup(func() { testStartLevel = old; dbgPartyEvent = "" })
	got := -1
	testStartLevel = func(_ *Game, i int) { got = i }
	g.dbg.party, g.dbg.event = len(debugParties())-1, 3 // the island, "ev:superman"
	g.debugPlayParty()
	if got != specialJurassic || g.forceEv != 3 || !progressFrozen {
		t.Errorf("level %d forceEv %d frozen %v", got, g.forceEv, progressFrozen)
	}
	g.dbg.event = 1 + len(debugEvtNames)
	g.debugPlayParty()
	if g.forceEv != 0 || dbgPartyEvent != debugEventList()[g.dbg.event] {
		t.Errorf("party event %q forceEv %d", dbgPartyEvent, g.forceEv)
	}
	g.debugEnd()
	if dbgPartyEvent != "" || g.forceEv != 0 {
		t.Error("debugEnd left a forced event")
	}
}

// The arrows row of the code bubble fits inside it with air on both sides, and clear of the lines above and below.
func TestDebugPrizeArrowsFit(t *testing.T) {
	bx, by, bw, bh := murrayCodeBubble()
	half := float64(len(konamiSeq)-1)/2*(float64(2*prizeArrowSize)+prizeArrowGap) + float64(prizeArrowSize)
	if bx+bw/2-half < bx+12 || bx+bw/2+half > bx+bw-12 {
		t.Errorf("arrows span %.0f px in a bubble of %.0f", 2*half, bw)
	}
	titleBottom := murrayCodeTitleY + 20 // the title (scale 2.6): its ink ends ~20 px under its top
	if murrayCodeArrowY-prizeArrowSize-2 < titleBottom+12 {
		t.Error("arrows too close to the title")
	}
	if murrayCodeTextY < murrayCodeArrowY+prizeArrowSize+12 {
		t.Error("arrows too close to the phrase")
	}
	if murrayCodeTextY+28+32 > bh-4 { // two lines of the phrase (the cell of the last one is 32 px) end inside the paper
		t.Errorf("the phrase leaves the bubble: %v of %v", murrayCodeTextY+60, bh)
	}
	if by+bh+finBubTail > murrayBtnY-12 || by < 16 {
		t.Error("the bubble is too close to the buttons or the top")
	}
}

// Through Game.Update: a save that reaches GOLD gets Murrey in the menu after a short wait, once.
func TestGoldMenuOpensMurreyViaUpdate(t *testing.T) {
	g := prizeGame(t)
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	twoPlayerMode = false
	g.progress.MenuTier = tierGold
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if g.progress.DebugPrize != debugPrizePending {
		t.Fatalf("no pending state at gold: %d", g.progress.DebugPrize)
	}
	frames(t, g, int(murrayWait*60)+10)
	if g.murray.phase != murrayTalk || g.progress.DebugPrize != debugPrizeSeen || len(g.murray.pages) != len(murrayPagesFor(murProp)) {
		t.Fatalf("Murrey did not come: phase %d prize %d pages %d", g.murray.phase, g.progress.DebugPrize, len(g.murray.pages))
	}
}
