package main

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
	g.debugMenu = false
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

// Without the prize there is no DEBUG row; with it, always; the flags still open it.
func TestDebugPrizeGatesDebugRow(t *testing.T) {
	g := prizeGame(t)
	if hasDebugRow(g) {
		t.Fatal("DEBUG row without the prize")
	}
	g.progress.DebugPrize = debugPrizeSeen
	if !hasDebugRow(g) {
		t.Fatal("no DEBUG row with the prize")
	}
	g.progress.DebugPrize = 0
	g.debugMenu = true // -menudebug / -debugscreen
	if !hasDebugRow(g) {
		t.Fatal("the command line flag must still open DEBUG")
	}
}

// Winning the island grants it once; the popup waits for the menu, is closed by a key and never comes back.
func TestDebugPrizePopupOnce(t *testing.T) {
	g := prizeGame(t)
	g.grantDebugPrize()
	if g.progress.DebugPrize != debugPrizePending || !g.prizeOpen() {
		t.Fatalf("prize %d open=%v", g.progress.DebugPrize, g.prizeOpen())
	}
	g.mode = ModePlay
	if g.prizeOpen() {
		t.Error("the popup must wait for the main menu")
	}
	g.mode = ModeMenu
	navFake = map[Action]bool{actConfirm: true}
	if !g.updatePrize() || g.progress.DebugPrize != debugPrizePending {
		t.Fatal("the key that leaves the ending must not close the popup at once")
	}
	for i := 0; i < 40; i++ {
		navFake = nil
		g.updatePrize()
	}
	navFake = map[Action]bool{actConfirm: true}
	g.updatePrize()
	navFake = nil
	if g.progress.DebugPrize != debugPrizeSeen || g.prizeOpen() || g.updatePrize() {
		t.Fatalf("popup not closed: %d", g.progress.DebugPrize)
	}
	g.grantDebugPrize() // winning again does not reopen it
	if g.progress.DebugPrize != debugPrizeSeen || g.prizeOpen() {
		t.Error("the popup came back")
	}
	if !hasDebugRow(g) {
		t.Error("DEBUG row lost after the popup")
	}
}

// No grant inside a DEBUG session; wiping the progress drops it.
func TestDebugPrizeNotInSessionAndWiped(t *testing.T) {
	g := prizeGame(t)
	g.debugBegin()
	g.grantDebugPrize()
	if g.progress.DebugPrize != 0 {
		t.Error("granted inside a DEBUG session")
	}
	g.debugEnd()
	g.progress.DebugPrize = debugPrizeSeen
	g.wipeProgress()
	if g.progress.DebugPrize != 0 || hasDebugRow(g) {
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

// The popup and the new DEBUG rows fit: the popup lines are inside the box in both languages.
func TestDebugPrizeTextFits(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range prizeLines {
			if w := g.textW(s, 1.4); w > prizeBoxW-2*24 {
				t.Errorf("[%s] %q is %.0f px wide for a box of %.0f", lang, s, w, prizeBoxW)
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
