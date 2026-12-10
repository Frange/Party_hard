package game

import (
	"math"
	"math/rand"
	"testing"
)

// 1.9.212, the secret machine gun.

func smgGame(t *testing.T, two bool) *Game {
	t.Helper()
	g := peLoad(t, 0, two)
	g.mode = ModePlay
	return g
}

// crowd: n guests in sight of p, and nobody else around.
func smgCrowd(t *testing.T, g *Game, p *Player, n int) {
	t.Helper()
	p.pos = openSpot(t, g)
	if len(g.guests) < n {
		t.Fatalf("only %d guests", len(g.guests))
	}
	for i, gu := range g.guests {
		gu.armed = false
		if i < n {
			a := float64(i) / float64(n) * 2 * math.Pi
			gu.pos = Vec{p.pos.X + 30*math.Cos(a), p.pos.Y + 30*math.Sin(a)}
		} else {
			gu.pos = Vec{-4000, -4000}
		}
	}
	for _, gd := range g.guards {
		gd.pos = Vec{-4000, -4000}
	}
}

func smgOut(g *Game) (n int) {
	for _, gu := range g.guests {
		if gu.dead {
			n++
		}
	}
	return n
}

func TestSmgDropsOneInThree(t *testing.T) {
	g := smgGame(t, false)
	g.smg.rng = rand.New(rand.NewSource(7))
	n := 0
	const tries = 3000
	for i := 0; i < tries; i++ {
		g.smg.drops = nil
		g.copDefeated(&Cop{kind: unitSWAT, pos: g.p.pos})
		n += len(g.smg.drops)
	}
	if n < tries*28/100 || n > tries*39/100 {
		t.Errorf("%d drops of %d, want about 1 in 3", n, tries)
	}
	for _, kind := range []int{unitPolice, unitFBI, unitRangers} {
		g.smg.drops = nil
		for i := 0; i < 60; i++ {
			g.copDefeated(&Cop{kind: kind, pos: g.p.pos})
		}
		if len(g.smg.drops) != 0 {
			t.Errorf("unit %d drops a gun", kind)
		}
	}
	g.smg.drops = nil
	for i := 0; i < 60; i++ {
		g.copDefeated(&Cop{kind: unitMilitary, pos: g.p.pos})
	}
	if len(g.smg.drops) == 0 {
		t.Error("a soldier never drops it")
	}
}

func TestSmgTenPeopleThenBreaks(t *testing.T) {
	g := smgGame(t, false)
	p := g.p
	smgCrowd(t, g, p, 14)
	g.smgDropAt(p.pos)
	if !g.smgPickup(p) || p.smgT != smgTime || len(g.smg.drops) != 0 {
		t.Fatal("the action key must take it")
	}
	chain := g.run.chainMax[0]
	for i := 0; i < 60*4; i++ {
		g.time += 1.0 / 60
		g.smgTick(p, 1.0/60)
	}
	if n := smgOut(g); n != smgMaxShots {
		t.Errorf("%d dead, want %d", n, smgMaxShots)
	}
	if p.smgT > 0 || p.smgShots != smgMaxShots || p.smgBroke <= -5 {
		t.Errorf("it must break: t %.2f shots %d", p.smgT, p.smgShots)
	}
	if g.run.chainMax[0] != chain {
		t.Errorf("the gun built a kill chain: %d", g.run.chainMax[0])
	}
}

func TestSmgLastsThreeSeconds(t *testing.T) {
	g := smgGame(t, false)
	p := g.p
	smgCrowd(t, g, p, 0)
	g.smgArm(p)
	for i := 0; i < 60*3-5; i++ {
		g.smgTick(p, 1.0/60)
	}
	if p.smgT <= 0 {
		t.Fatal("broke before 3 s")
	}
	for i := 0; i < 10; i++ {
		g.smgTick(p, 1.0/60)
	}
	if p.smgT > 0 || p.smgBroke <= 0 {
		t.Fatalf("must jam after 3 s: t %.2f broke %.2f", p.smgT, p.smgBroke)
	}
}

func TestSmgTwoPlayersAndExclusions(t *testing.T) {
	g := smgGame(t, true)
	if g.p2 == nil {
		t.Fatal("no second player")
	}
	smgCrowd(t, g, g.p2, 3)
	g.p1.pos = Vec{g.p2.pos.X + 20, g.p2.pos.Y}
	g.smgDropAt(g.p2.pos)
	g.withPlayer(g.p2, func() {
		if !g.smgPickup(g.p2) {
			t.Fatal("player 2 takes it")
		}
		for i := 0; i < 60*4; i++ {
			g.smgTick(g.p2, 1.0/60)
		}
	})
	if g.p1.dead || g.p1.smgT != 0 || smgOut(g) != 3 {
		t.Errorf("2P: p1 dead %v, dead guests %d", g.p1.dead, smgOut(g))
	}
	g.royale = &royaleState{}
	if g.smgAllowed() {
		t.Error("not in ROYALE")
	}
	g.royale = nil
	g.bossRun.on, g.bossArena = true, true
	if g.smgAllowed() || g.smgPickup(g.p1) {
		t.Error("not in a boss fight")
	}
	g.bossRun.on, g.bossArena = false, false
	g.stealth = true
	if g.smgAllowed() {
		t.Error("not in the stealth mode")
	}
	g.stealth = false
}

func TestSmgNewPartyHasNone(t *testing.T) {
	g := smgGame(t, false)
	g.smgDropAt(g.p.pos)
	g.smgArm(g.p)
	g.loadLevel(0)
	if len(g.smg.drops) != 0 || g.p.smgT != 0 {
		t.Error("a new party starts without the gun")
	}
}
