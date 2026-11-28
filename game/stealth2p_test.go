package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// two-player stealth game: level 1, both players, no stray guests or guards.
func stealth2Game(t *testing.T) *Game {
	t.Helper()
	oldF, oldS, oldP := progressFrozen, debugSnap, debugPrevFrozen
	pm, pd := twoPlayerMode, dbgTwoPlayers
	t.Cleanup(func() {
		progressFrozen, debugSnap, debugPrevFrozen = oldF, oldS, oldP
		twoPlayerMode, dbgTwoPlayers = pm, pd
	})
	progressFrozen = true
	twoPlayerMode, dbgTwoPlayers = false, false // the stealth 2P does not depend on the switch
	g := layerGame(t, false)
	oldSnd := g.snd
	t.Cleanup(func() {
		g.snd = oldSnd
		g.stealth, g.stealth2, g.stealthNext, g.stealth2Next, g.sth = false, false, false, false, stealthState{}
		// the shared game was left inside the stealth party (a 2P layer, guests gone): the next test that draws it
		// (TestUITextAudit) panicked in CharSet.img. Back to the normal first party, as medalGame does.
		g.loadLevel(0)
	})
	g.snd = &Sounds{muted: true, sfx: map[string][]byte{}}
	g.startStealth2P(0)
	g.guards, g.cops, g.cams = nil, nil, nil
	g.sth.sold = nil // the tests place their own soldiers
	g.sth.grace, g.sth.intro = 0, 0
	g.policeCalled = false
	g.p.pos = Vec{200, 300}
	g.p2.pos = Vec{200, 420}
	for _, gu := range g.guests {
		gu.gone = true
	}
	return g
}

func TestStealth2PStartsWithTwoPlayersWithoutTheSwitch(t *testing.T) {
	g := stealth2Game(t)
	if !g.stealth || !g.stealth2 || !g.is2P() || g.p2 == nil {
		t.Fatal("stealth 2P must have two players")
	}
	// the normal stealth drops the second one even with the switch on
	twoPlayerMode, dbgTwoPlayers = true, true
	g.startStealth(0)
	if g.stealth2 || g.is2P() {
		t.Error("the one-player stealth must stay with one player")
	}
}

func TestStealth2PDetectionIsPerPlayerAndAlertIsShared(t *testing.T) {
	g := stealth2Game(t)
	soldierAt(g, Vec{260, 300}, DirLeft) // only player 1 is in front
	runStealth(g, 1.2)
	if g.sth.phase != sthRed || g.sth.by[0] != 1 || g.sth.by[1] != 0 || g.sth.culprit != 0 {
		t.Fatalf("phase %d by %v culprit %d: only player 1 was seen", g.sth.phase, g.sth.by, g.sth.culprit)
	}
	if g.sth.two.meter != 0 {
		t.Error("player 2's meter must stay empty")
	}
	if g.policeCalled || len(g.cops) != 0 {
		t.Error("no police in the stealth mode")
	}
	if g.sth.responder == nil || len(g.sth.sold) == 0 {
		t.Error("the alert is for both: the soldiers are warned")
	}
}

func TestStealth2PSecondPlayerSeenIsHisFault(t *testing.T) {
	g := stealth2Game(t)
	soldierAt(g, Vec{260, 420}, DirLeft)
	runStealth(g, 1.2)
	if g.sth.by[1] != 1 || g.sth.by[0] != 0 || g.sth.culprit != 1 {
		t.Fatalf("by %v culprit %d", g.sth.by, g.sth.culprit)
	}
	if g.stealthCulpritText() != "La alerta la provocó el J2" {
		t.Error("the panel must name player 2")
	}
}

func TestStealth2PBoxIsPerPlayer(t *testing.T) {
	g := stealth2Game(t)
	soldierAt(g, Vec{260, 300}, DirLeft)
	soldierAt(g, Vec{260, 420}, DirLeft)
	g.sth.two.box = true // player 2 hides, player 1 does not
	if !g.stealthBoxed(g.p2) || g.stealthBoxed(g.p) {
		t.Fatal("the box belongs to player 2 only")
	}
	runStealth(g, 1.2)
	if g.sth.by[1] != 0 || g.sth.by[0] != 1 {
		t.Errorf("by %v: the boxed one must not be seen", g.sth.by)
	}
	// the key: E as player 2 toggles HIS box
	g.sth.box, g.sth.two.box, g.sth.phase = false, false, sthCalm
	g.asPlayer(1, func() {
		if !g.stealthInteract(g.p) {
			t.Error("E of player 2 must work")
		}
	})
	if !g.sth.two.box || g.sth.box {
		t.Error("player 2's E put the wrong box on")
	}
}

func TestStealth2PNoiseAttractsWithoutDetecting(t *testing.T) {
	g := stealth2Game(t)
	sd := soldierAt(g, Vec{200, 380}, DirDown) // 80 px below player 1, looking away from him
	g.p.dir = DirDown
	g.time = 10
	if !g.stealthWhistle(g.p) {
		t.Fatal("the decoy key must be taken")
	}
	if g.sth.noiseT <= 0 || g.sth.whistles[0] != 1 {
		t.Fatal("no noise was made")
	}
	if g.sth.detections != 0 || g.sth.phase != sthCalm {
		t.Error("the noise itself is not a detection")
	}
	// a soldier far from the noise but inside the range goes to it
	far := soldierAt(g, Vec{g.sth.noisePos.X + 90, g.sth.noisePos.Y}, DirUp)
	far.timer, far.turnT = 0.1, 1e6
	for i := 0; i < 60*5; i++ {
		g.time += 1.0 / 60
		g.updateStealthNoise(1.0 / 60)
		g.updateSoldiers(1.0 / 60)
	}
	if d := dist(far.pos, g.sth.noisePos); d > 60 {
		t.Errorf("the soldier did not go to the noise: %.0f px away", d)
	}
	_ = sd
	if g.sth.detections != 0 {
		t.Error("attracting soldiers must not detect anyone")
	}
	// cool-down
	g.time = 11
	if g.stealthWhistle(g.p); g.sth.whistles[0] != 1 {
		t.Error("a second noise at once must not work")
	}
}

func TestStealth2PNoiseNeedsAnAuthority(t *testing.T) {
	g := stealth2Game(t)
	if !g.stealthWhistle(g.p) || g.sth.noiseT > 0 {
		t.Error("with nobody near the key is taken but makes no noise")
	}
	if g.stealth2 = false; g.stealthWhistle(g.p) {
		t.Error("outside the 2P mode the key must dance as usual")
	}
}

func TestStealth2PWinTogether(t *testing.T) {
	g := stealth2Game(t)
	g.stealthWin()
	if g.mode != ModeLevelDone || len(g.toasts) == 0 {
		t.Fatal("clean party: the win and the badge")
	}
	if g.stealthDoneTitle("x") != "SIN SER VISTO" || g.stealthDoneSub("x") != "Fantasmas perfectos: nadie os detectó" {
		t.Error("two players unseen: wrong texts")
	}
	g.sth.detections = 1
	if g.stealthDoneTitle("x") == "SIN SER VISTO" {
		t.Error("detected: no badge")
	}
}

func TestStealth2PProgressFrozenAndDebugFlag(t *testing.T) {
	g := stealth2Game(t)
	if !progressFrozen {
		t.Error("progress must be frozen")
	}
	_ = g
	found := false
	for _, r := range g.debugRows() {
		if r.label == stealth2pMenuLabel {
			found = true
		}
	}
	if !found {
		t.Error("the DEBUG menu has no row for the stealth 2P")
	}
	for _, id := range g.menuList() {
		if menuLabel(id) == stealth2pMenuLabel {
			t.Error("not in the main menu")
		}
	}
	if rows := g.debugRows(); debugPageRows(rows, g.dbg.page) > debugMaxRows {
		t.Errorf("%d DEBUG rows on a page do not fit", debugPageRows(rows, g.dbg.page))
	}
}

func TestStealth2PDrawsWithoutPanic(t *testing.T) {
	g := stealth2Game(t)
	soldierAt(g, Vec{260, 300}, DirLeft)
	g.sth.phase, g.sth.t, g.sth.culprit, g.sth.exT, g.sth.exMax = sthRed, 5, 1, 1, 1.6
	g.sth.meter, g.sth.two.meter, g.sth.two.box = 0.5, 0.8, true
	g.sth.noiseFx, g.sth.noisePos = 0.6, Vec{300, 300}
	img := ebiten.NewImage(screenW, screenH)
	g.drawStealth(img)
	g.sth.phase = sthCalm
	g.drawStealth(img)
}

// With two players the rules are THE SAME as with one (soldiers, box, no traps...), only with more guests.
func TestStealth2PSameRulesMoreGuests(t *testing.T) {
	count := func(g *Game) int {
		n := 0
		for _, gu := range g.guests {
			if gu.perf == "" && !gu.out() {
				n++
			}
		}
		return n
	}
	g := layerGame(t, false)
	oldF := progressFrozen
	t.Cleanup(func() {
		progressFrozen = oldF
		g.stealth, g.stealth2, g.stealthNext, g.stealth2Next, g.sth = false, false, false, false, stealthState{}
		g.loadLevel(0)
	})
	progressFrozen = true
	for _, idx := range []int{0, 1} {
		g.startStealth(idx)
		one := count(g)
		g.startStealth2P(idx)
		two := count(g)
		if one > sthGuests || two > sthGuests2P || two <= one || g.totalCap() > 95 || two > 95 {
			t.Errorf("level %d: guests 1P %d, 2P %d (limits %d / %d, cap 95)", idx, one, two, sthGuests, sthGuests2P)
		}
		if len(g.sth.sold) != sthSoldiers || len(g.guards) != 0 || len(g.cops) != 0 {
			t.Errorf("level %d: 2 players need the same 5 soldiers and no police (%d soldiers)", idx, len(g.sth.sold))
		}
		if !g.is2P() || g.p2 == nil {
			t.Errorf("level %d: two players expected", idx)
		}
		for _, pr := range g.lvl.Props {
			if sthStripProp(pr) && !pr.gone {
				t.Errorf("level %d: a %s is left in the 2 players stealth", idx, pr.Name)
			}
		}
		if got := len(g.helpModeList()); got != 2 {
			t.Errorf("the help of 2P stealth lists the box and the decoy only (%d lines)", got)
		}
	}
}
