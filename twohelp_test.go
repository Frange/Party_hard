package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Two players: the help between them redefined (2026-11-18). The yellow booth calls the ambulance, the hurt
// player holds 60 s, the chained one waits for the picks and then 20 s (twojail.go, revive.go).

// stepHelp advances the party seconds s in 0.1 s steps (the rescue and the clocks).
func stepHelp(g *Game, s float64) {
	for i := 0; i < int(s*10); i++ {
		g.time += 0.1
		g.updateVehicles(0.1)
		g.updateTwoPlayers(0.1)
		g.updateJail(0.1)
	}
}

func hlpGame(t *testing.T) *Game {
	t.Helper()
	snapshotGlobals(t)
	progressFrozen = true
	pinDice(t, 41)
	old := jailHold
	jailHold = false
	t.Cleanup(func() { jailHold = old })
	return reviveGame()
}

func TestHurtHoldsSixtySecondsThenIsDeadForGood(t *testing.T) {
	g := hlpGame(t)
	kill(g, g.p2, "Un asesino te ha dado caza")
	if got := g.reviveHurtLeft(g.p2); got != revHurtT {
		t.Fatalf("a fresh hurt player has %v s, got %v", revHurtT, got)
	}
	stepHelp(g, 59)
	if g.reviveTarget() != g.p2 || !g.canCallAmbulance(g.p) {
		t.Fatal("at 59 s he can still be saved")
	}
	if l := g.reviveHurtLeft(g.p2); l < 0.5 || l > 1.5 {
		t.Fatalf("about 1 s left, got %.2f", l)
	}
	stepHelp(g, 2)
	if !g.rev.lost[1] || g.reviveTarget() != nil || g.canCallAmbulance(g.p) {
		t.Fatal("after 60 s he is dead for good: nobody can call for him")
	}
	if !g.p2.dead || g.mode != ModePlay {
		t.Fatal("the survivor goes on alone")
	}
	if g.reviveHudLine() != "J2 no aguantó" {
		t.Errorf("HUD: %q", g.reviveHudLine())
	}
	if _, ok := g.reviveNoticeBox(0); ok {
		t.Error("no notice for a partner who is gone")
	}
	if d, _ := g.reviveNoticeWho(); d != nil {
		t.Error("the booth must not light up for somebody who is gone")
	}
	if reviveClock(61) != "1:01" || reviveClock(0.2) != "0:01" {
		t.Error("clock format")
	}
}

func TestCallInTimeStopsTheClockAndSavesHim(t *testing.T) {
	g := hlpGame(t)
	kill(g, g.p2, "Un asesino te ha dado caza")
	stepHelp(g, 20)
	g.callAmbulance(g.p, nil)
	stepHelp(g, 40)
	if g.p2.dead || g.rev.done != 1 || g.rev.lost[1] {
		t.Fatalf("called at 20 s: he is saved (dead=%v done=%d lost=%v)", g.p2.dead, g.rev.done, g.rev.lost[1])
	}
}

func TestCallTooLateTheAmbulanceComesForNobody(t *testing.T) {
	g := hlpGame(t)
	kill(g, g.p2, "Un asesino te ha dado caza")
	stepHelp(g, 58)
	g.callAmbulance(g.p, nil) // the delay of the dispatch alone is 4 s: he cannot be reached in the 2 s left
	stepHelp(g, 60)
	if !g.p2.dead || !g.rev.lost[1] || g.rev.done != 0 {
		t.Fatalf("called too late: he stays dead (dead=%v lost=%v done=%d)", g.p2.dead, g.rev.lost[1], g.rev.done)
	}
	if g.rev.job != nil {
		t.Fatal("the rescue is over")
	}
}

func TestOneCallPerPlayerAndPartyWithTheYellowBooth(t *testing.T) {
	g := hlpGame(t)
	kill(g, g.p2, "Un asesino te ha dado caza")
	g.callAmbulance(g.p, nil)
	stepHelp(g, 40)
	if g.p2.dead {
		t.Fatal("first death: saved")
	}
	g.p2.knockT = 0
	kill(g, g.p2, "Un asesino te ha dado caza")
	stepHelp(g, 1)
	if g.reviveTarget() != nil || g.canCallAmbulance(g.p) || g.reviveHurtLeft(g.p2) != 0 {
		t.Fatal("a second death of the same player in the same party is final, with no clock")
	}
	// and J1 still has his own
	kill(g, g.p, "Un asesino te ha dado caza")
	if g.mode != ModeLose {
		t.Fatal("both down and J2 gone for good: the party ends")
	}
}

func TestBothDownEndsTheParty(t *testing.T) {
	g := hlpGame(t)
	kill(g, g.p2, "Un asesino te ha dado caza")
	kill(g, g.p, "Un asesino te ha dado caza")
	if g.mode != ModeLose {
		t.Fatal("both players down: both lose")
	}
}

func TestYellowBoothOffersTheCallOnlyWhileSomebodyIsHurt(t *testing.T) {
	g := hlpGame(t)
	var yel, red *Prop
	for _, pr := range g.lvl.Props {
		if pr.K.TechPhone && yel == nil {
			yel = pr
		}
		if pr.K.Phone && red == nil {
			red = pr
		}
	}
	if yel == nil {
		t.Fatal("the test level has no yellow booth")
	}
	if lab, _ := g.useLabel(yel); lab != "" {
		t.Fatalf("nobody hurt: the yellow booth offers nothing (%q)", lab)
	}
	if d, _ := g.reviveNoticeWho(); d != nil {
		t.Fatal("nobody hurt: the booth is not lit")
	}
	kill(g, g.p2, "Un asesino te ha dado caza")
	if lab, _ := g.useLabel(yel); lab != "Llamar a la ambulancia" {
		t.Fatalf("hurt partner: the yellow booth calls the ambulance (%q)", lab)
	}
	if red != nil {
		if lab, _ := g.useLabel(red); lab != "Cortar cable" {
			t.Fatalf("the red phone only cuts the line (%q)", lab)
		}
	}
	if d, c := g.reviveNoticeWho(); d != g.p2 || c != g.p {
		t.Fatal("the booth is lit while J2 is hurt")
	}
	// drawing the markers and the clocks must work (no pixels can be read before the game loop starts)
	revivePx(t)
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	g.drawPhoneMarkers(img)
	g.drawReviveHud(img)
	g.callAmbulance(g.p, nil)
	if d, _ := g.reviveNoticeWho(); d != nil {
		t.Fatal("already called: the booth goes dark")
	}
}

func TestHurtClockDrawnOverTheBodyInsideTheMargins(t *testing.T) {
	for _, l := range []string{"es", "en"} {
		setLang(t, l)
		g := hlpGame(t)
		kill(g, g.p2, "Un asesino te ha dado caza")
		textRec = &textRecorder{}
		img := ebiten.NewImage(screenW, screenH)
		g.drawReviveHud(img)
		n := 0
		for _, tx := range textRec.texts {
			if tx.s == "1:00" {
				n++
				if tx.x < 16 || tx.y < 16 || tx.x+tx.w > screenW-16 || tx.y+tx.h > screenH-16 {
					t.Errorf("%s: the clock %+v leaves the 16 px margin", l, tx)
				}
			}
		}
		textRec = nil
		img.Deallocate()
		if n != 1 {
			t.Errorf("%s: one clock over the hurt player, got %d", l, n)
		}
	}
}

func TestShotPlayerCannotBeRevivedAndNoClock(t *testing.T) {
	g := hlpGame(t)
	g.p2.jail.lastLife = true
	c := &Cop{pos: Vec{220, 300}, dir: DirLeft, state: cChase}
	g.cops = append(g.cops, c)
	g.copCatch(c, g.p2)
	if !g.p2.dead || g.reviveHurtLeft(g.p2) != 0 || g.reviveTarget() != nil {
		t.Fatal("shot: dead, no clock, no yellow booth")
	}
	if g.reviveHudLine() != "J2 no se puede reanimar" {
		t.Errorf("HUD %q", g.reviveHudLine())
	}
}

func TestNobodyFreeToHelpEndsTheParty(t *testing.T) {
	g := hlpGame(t)
	c := &Cop{pos: Vec{220, 300}, dir: DirLeft, state: cChase}
	g.cops = append(g.cops, c)
	kill(g, g.p2, "Un asesino te ha dado caza") // hurt, waiting for the booth
	g.copCatch(c, g.p)                          // the one who had to call is caught: nobody free
	if g.mode != ModeLose {
		t.Fatal("the helper was caught while the partner lies hurt: both lose")
	}
}

func TestOnePlayerUntouchedByTheNewHelp(t *testing.T) {
	g := twoGame(false)
	g.mode = ModePlay
	g.updateRevive(1)
	if g.reviveTarget() != nil || g.canCallAmbulance(g.p) {
		t.Fatal("one player: no help rules")
	}
	for _, pr := range g.lvl.Props {
		if pr.K.TechPhone {
			if lab, _ := g.useLabel(pr); lab != "" {
				t.Fatalf("one player: the yellow booth offers %q", lab)
			}
		}
	}
	g.die("¡La policía te ha atrapado!")
	if g.mode != ModeLose {
		t.Fatal("one player: a catch ends the party as always")
	}
}

func TestHelpTrophiesNeedTwoOfEach(t *testing.T) {
	snapshotGlobals(t)
	progressFrozen = true
	want := map[string]string{"t_medic": "revives", "t_jailhelp": "jail_helps"}
	for id, stat := range want {
		found := false
		for _, tr := range trophyList {
			if tr.id == id {
				found = true
				if tr.stat != stat || tr.need != 2 {
					t.Errorf("%s must count %q up to 2, it is %q %d", id, stat, tr.stat, tr.need)
				}
			}
		}
		if !found {
			t.Errorf("trophy %s missing", id)
		}
	}
	// somebody who already had 3 or more revivals keeps the trophy, and 1 of each is not enough
	g := twoGame(false)
	g.progress.Stats = map[string]int{"revives": 3, "jail_helps": 1}
	g.progress.Trophies = nil
	g.trophyDirty = true
	g.checkTrophies()
	if !g.progress.Trophies["t_medic"] || g.progress.Trophies["t_jailhelp"] {
		t.Fatalf("3 revives earn t_medic, 1 escape does not earn t_jailhelp: %v", g.progress.Trophies)
	}
	g.stat("jail_helps", 1)
	g.checkTrophies()
	if !g.progress.Trophies["t_jailhelp"] {
		t.Fatal("2 escapes helped earn the trophy")
	}
	// the counter is global across parties: a new party does not reset it
	g.setupPlayers(g.lvl.Def)
	if g.progress.Stats["jail_helps"] != 2 {
		t.Fatal("the counter lives in the progress, not in the party")
	}
}

func TestNoYellowBoothMeansFinalDeathWithoutNoticeOrClock(t *testing.T) {
	g := hlpGame(t)
	for _, pr := range g.lvl.Props {
		if pr.K.TechPhone {
			pr.gone = true // a party with no yellow booth (the COMISARÍA has no phones)
		}
	}
	kill(g, g.p2, "Un asesino te ha dado caza")
	if g.hasYellowBooth() || g.reviveTarget() != nil || g.canCallAmbulance(g.p) {
		t.Fatal("no yellow booth: nobody can be saved")
	}
	if g.reviveHurtLeft(g.p2) != 0 {
		t.Fatal("no clock without a booth")
	}
	if _, ok := g.reviveNoticeBox(0); ok {
		t.Fatal("no notice without a booth")
	}
	revivePx(t)
	textRec = &textRecorder{}
	img := ebiten.NewImage(screenW, screenH)
	g.drawReviveHud(img)
	for _, tx := range textRec.texts {
		if tx.s == "1:00" || tx.s == "0:59" {
			t.Errorf("clock drawn without a booth: %q", tx.s)
		}
	}
	textRec = nil
	img.Deallocate()
	stepHelp(g, 70)
	if g.rev.lost[1] || g.mode != ModePlay || !g.p2.dead {
		t.Fatal("final death, the survivor goes on alone")
	}
	if g.reviveHudLine() != "J2 no se puede reanimar" {
		t.Errorf("HUD: %q", g.reviveHudLine())
	}
}

func TestLegendKeptWhenANewTrophyIsAdded(t *testing.T) {
	snapshotGlobals(t)
	progressFrozen = true
	g := twoGame(false)
	g.progress.Trophies = map[string]bool{legendTrophy: true} // won before t_jailhelp existed: everything else "missing"
	g.progress.MenuTier = tierSilver
	g.trophyDirty = true
	g.checkTrophies()
	if !g.progress.Trophies[legendTrophy] || !g.hasLegend() {
		t.Fatal("the Legend trophy is never taken away")
	}
	if !g.allTrophies() {
		t.Fatal("the golden menu tier is kept (MenuTier)")
	}
}
