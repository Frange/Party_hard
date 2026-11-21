package game

import "testing"

// 1P: the player dies -> the clock the HUD shows and the records read stop at that instant, whatever g.time does in
// the defeat animation.
func TestClockFreezesWhenPlayerDies(t *testing.T) {
	snapshotGlobals(t)
	pinDice(t, 5)
	g := playGame(t, 0, 5)
	pinSession(t, g, 5)
	g.god = false
	g.time = 95
	if got := g.clockTime(); got != 95 {
		t.Fatalf("clock in play = %v, want 95", got)
	}
	g.die("Un asesino te ha dado caza")
	if g.mode != ModeLose {
		t.Fatalf("mode %v, want ModeLose", g.mode)
	}
	frozen := g.endTime
	if frozen < 95 || frozen > 95.1 {
		t.Fatalf("endTime %v, want ~95", frozen)
	}
	for i := 0; i < 600; i++ { // 10 s of defeat animation (Update adds 1/60 to g.time in ModeLose)
		g.time += 1.0 / 60
	}
	if g.clockTime() != frozen || hudClockText(g.clockTime()) != "1:35" {
		t.Fatalf("clock moved after the death: %v %q", g.clockTime(), hudClockText(g.clockTime()))
	}
}

// 1P: the police catch him -> same.
func TestClockFreezesWhenPoliceCatch(t *testing.T) {
	snapshotGlobals(t)
	pinDice(t, 6)
	g := playGame(t, 0, 6)
	pinSession(t, g, 6)
	g.god = false
	g.time = 130
	g.copCatch(&Cop{}, g.p)
	if g.mode != ModeLose {
		t.Fatalf("mode %v, want ModeLose", g.mode)
	}
	g.time += 20
	if got := g.clockTime(); got < 130 || got > 130.1 {
		t.Fatalf("clock after the arrest = %v, want ~130", got)
	}
}

// 2P: a fallen player who can still be saved does not stop the clock; it stops only at the game over.
func TestClockTwoPlayersStopsOnlyAtGameOver(t *testing.T) {
	snapshotGlobals(t)
	pinDice(t, 7)
	g := reviveGame()
	g.time = 50
	kill(g, g.p2, "Un asesino te ha dado caza")
	if g.mode != ModePlay {
		t.Fatalf("mode %v: one down, the party goes on", g.mode)
	}
	g.time = 70
	if g.clockTime() != 70 {
		t.Fatalf("clock must keep running in 2P with one hurt, got %v", g.clockTime())
	}
	kill(g, g.p, "Un asesino te ha dado caza")
	if g.mode != ModeLose {
		t.Fatalf("both dead: mode %v", g.mode)
	}
	g.time += 30
	if got := g.clockTime(); got < 70 || got > 70.1 {
		t.Fatalf("clock after the game over = %v, want ~70", got)
	}
}

// The party being completed also freezes the clock on the newspaper.
func TestClockFrozenOnLevelDone(t *testing.T) {
	g := &Game{mode: ModeLevelDone, time: 500, endTime: 200}
	if g.clockTime() != 200 {
		t.Fatalf("got %v", g.clockTime())
	}
	g.mode = ModePlay
	if g.clockTime() != 500 {
		t.Fatalf("got %v", g.clockTime())
	}
}
