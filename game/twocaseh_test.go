package game

import "testing"

// v1.8.0, case H: J2 in custody and J1 hurt (revivable). The party is NOT lost at once: J1 holds on 60 s. He is saved
// only if J2 breaks free before and calls the ambulance; if not, both lose and the defeat screen is free (nobody held).

func caseHGame(t *testing.T) (*Game, *Cop) {
	t.Helper()
	g := hlpGame(t)
	g.policeCalled, g.pendingCar, g.pendingUnit = true, -1, -1
	g.p.pos, g.p2.pos = Vec{200, 300}, Vec{240, 300}
	c := &Cop{pos: Vec{220, 300}, dir: DirLeft, state: cSweep, maxChase: 6}
	g.cops = append(g.cops, c)
	return g, c
}

func TestCaseHFreedInTimeSavesTheHurtOne(t *testing.T) {
	g, c := caseHGame(t)
	g.jailPlayer(c, g.p2)
	g.handPicks(g.p2, g.p) // J1 handed the picks, then got hurt
	stepHelp(g, 5)
	kill(g, g.p, "Un asesino te ha dado caza")
	if g.mode != ModePlay {
		t.Fatal("J1 hurt and J2 held with a booth: the party is not lost yet")
	}
	if l := g.reviveHurtLeft(g.p); l <= 0 {
		t.Fatalf("J1 must be on his 60 s clock, left %v", l)
	}
	stepHelp(g, 16) // the chains break 20 s after the picks
	if g.p2.jail.held || !g.p2.jail.lastLife {
		t.Fatal("J2 must have broken free")
	}
	g.p2.knockT, g.p2.immT = 0, 0
	if !g.canCallAmbulance(g.p2) {
		t.Fatal("the freed J2 must be able to call the ambulance")
	}
	g.callAmbulance(g.p2, nil)
	stepHelp(g, 45)
	if g.p.dead || g.rev.done != 1 || g.mode != ModePlay {
		t.Fatalf("freed before 60 s and called: J1 is saved (dead=%v done=%d mode=%d)", g.p.dead, g.rev.done, g.mode)
	}
}

func TestCaseHNotFreedBothLoseAndTheScreenIsFree(t *testing.T) {
	g, c := caseHGame(t)
	g.jailPlayer(c, g.p2) // nobody can hand him the picks: J1 is hurt
	kill(g, g.p, "Un asesino te ha dado caza")
	if g.mode != ModePlay {
		t.Fatal("not lost yet")
	}
	stepHelp(g, 58)
	if g.mode != ModePlay {
		t.Fatal("at 58 s J1 still holds on")
	}
	stepHelp(g, 3)
	if g.mode != ModeLose {
		t.Fatalf("60 s with J2 still held: both lose (mode %d)", g.mode)
	}
	if jailHold {
		t.Fatal("the defeat screen must not keep the custody flag (it blocked the officers)")
	}
	if g.loseReason == "" {
		t.Fatal("the defeat panel needs its reason")
	}
	// the defeat screen goes on without anything holding it
	for i := 0; i < 120; i++ {
		g.updateJail(1.0 / 60)
		g.updateTwoPlayers(1.0 / 60)
	}
	if g.mode != ModeLose || jailHold {
		t.Fatal("the defeat screen stays free")
	}
}

func TestCaseHWithoutBoothOrBlockedLosesAtOnce(t *testing.T) {
	g, c := caseHGame(t)
	g.jailPlayer(c, g.p2)
	kill(g, g.p, "Te ha pisado el T-Rex")
	if g.mode != ModeLose {
		t.Fatal("a death without remedy with the partner held: lost at once")
	}
}

// The knife of one player never touches the other: no blow, no second body next to a player lying down.
func TestStabNeverHitsThePartnerNorDuplicatesHisBody(t *testing.T) {
	g := hlpGame(t)
	g.guests, g.guards, g.bodies = nil, nil, nil
	g.p.pos, g.p2.pos = Vec{200, 300}, Vec{206, 300}
	for _, down := range []bool{false, true} {
		g.p.cooldown, g.p.knockT, g.p.stunT = 0, 0, 0
		if down {
			kill(g, g.p2, "Un asesino te ha dado caza")
		}
		nb := len(g.bodies)
		g.stab()
		if len(g.bodies) != nb {
			t.Fatalf("down=%v: the knife left a body (%d -> %d): the partner is not a victim", down, nb, len(g.bodies))
		}
		if g.p2.dead != down || g.p2.knockT > 0 {
			t.Fatalf("down=%v: the partner was touched (dead=%v knock=%v)", down, g.p2.dead, g.p2.knockT)
		}
	}
	if g.mode != ModePlay {
		t.Fatal("the party must go on")
	}
}

// The gold "where am I" arrow: shown over a free player who stands still, never over a prisoner (his cuffs, bars and clock
// already sit over his head and the arrow pierced the cuffs).
func TestIdleArrowNotOverAPrisoner(t *testing.T) {
	g := hlpGame(t)
	g.p.pos = Vec{300, 300}
	g.p.idleT = idleShowAfter + 1
	painted := func() bool { return g.idleMarkShown(g.p) }
	if !painted() {
		t.Fatal("a free player standing still gets the arrow")
	}
	g.p.jail.held = true
	if painted() {
		t.Fatal("a prisoner gets no arrow over his cuffs")
	}
}

// The hurt notice moves to another place when a player stands under it, and there it clears (12 px) the players, the
// big title with its music line, the message bar, the "?" and trophy counter and the key strips, and the screen edges (16 px).
func TestReviveNoticeMovedClearOfEverything(t *testing.T) {
	for _, l := range []string{"es", "en"} {
		setLang(t, l)
		for _, scene := range []struct {
			name           string
			title, bar, ks bool
			free           Vec // where the living player stands (world)
		}{
			{"hud", false, false, false, Vec{}},
			{"title", true, false, false, Vec{}},
			{"bar", false, true, false, Vec{}},
			{"all", true, true, true, Vec{}},
		} {
			g := reviveGame()
			kill(g, g.p2, "Un asesino te ha dado caza")
			_, ry, _ := g.hudSide()
			b0, ok := g.reviveNoticeBox(ry)
			if !ok {
				t.Fatal("no notice")
			}
			// J1 stands under the box in the HUD column
			g.p.pos = Vec{(b0.x + b0.w/2 - g.wx(0)), (b0.y + b0.h/2 - g.wy(0))}
			g.p2.pos = Vec{900, 600} // out of the way
			if scene.title {
				g.titleT = 3
			}
			if scene.bar {
				g.bar.drawn, g.bar.rect = true, [4]float64{200, screenH - 16 - 30, 560, 30}
			}
			if scene.ks {
				g.time = 1
			} else {
				g.time = controlsHelpTime + 5
			}
			b := g.reviveNoteClear(b0)
			if b.x == b0.x && b.y == b0.y {
				t.Fatalf("%s/%s: the box did not move with the player under it", l, scene.name)
			}
			r := Rect{b.x, b.y, b.w, b.h}
			if b.x < 16 || b.y < 16 || b.x+b.w > screenW-16 || b.y+b.h > screenH-16 {
				t.Errorf("%s/%s: the box %v leaves the 16 px margin", l, scene.name, r)
			}
			if g.reviveNoteBlocked(r, true) {
				t.Errorf("%s/%s: the moved box %v touches a player or something the party draws", l, scene.name, r)
			}
		}
	}
}
