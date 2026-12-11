package game

import "testing"

// DJ VENTISCA chases over the snow and the ice keeping his velocity from one frame to the next. Without it followIce
// restarted from zero every frame and he hardly moved (about 4 % of his speed).
func TestSkiBossChaseKeepsSpeedOnIce(t *testing.T) {
	g := bossGame(t, false, 0)
	g.bossBegin(bossSki.id, 0)
	g.loadLevel(bossSki.levelIdx())
	g.titleT, g.mode = 0, ModePlay
	if g.boss == nil || g.boss.def != bossSki {
		t.Fatal("no DJ VENTISCA")
	}
	bossFightNow(g, 1)
	b, p := g.boss, g.players()[0]
	b.pos, p.pos = bossSki.land, bossSki.start
	if _, on := g.lvl.slipAt(b.pos, slipGuest); !on {
		t.Fatalf("the landing %v is not slippery", b.pos)
	}
	from, d0 := b.pos, dist(b.pos, p.pos)
	for i := 0; i < 120; i++ {
		g.bossChase(1.0 / 60)
	}
	got, want := dist(from, b.pos), min(d0-22, bossSpeed*2)
	t.Logf("walked %.1f px in 2 s (player at %.1f)", got, d0)
	if got < want*0.6 {
		t.Errorf("walked %.1f px in 2 s, want at least %.1f", got, want*0.6)
	}
}
