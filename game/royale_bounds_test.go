package game

import (
	"math/rand"
	"testing"
)

// The bug the user saw: a knock-back that is checked only at its end point jumped over the thin fence and left the plaza.
func TestRoyaleKnockNeverLeaves(t *testing.T) {
	g := royLoad(t, true, 5, 21)
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 20000; i++ {
		p := g.players()[i%2]
		p.pos = Vec{royArenaX0 + rng.Float64()*(royArenaX1-royArenaX0), royArenaY0 + rng.Float64()*(royArenaY1-royArenaY0)}
		if i%3 == 0 { // the edges, where it happens
			p.pos.Y = royArenaY1 - rng.Float64()*14
		}
		from := Vec{p.pos.X + rng.Float64()*60 - 30, p.pos.Y + rng.Float64()*60 - 30}
		if i%2 == 0 {
			g.royaleKnock(p, from, 18)
		} else {
			g.royaleKnockFixed(p, from)
		}
		if !royInside(p.pos) {
			t.Fatalf("iteration %d: pushed out of the plaza to %v (from %v)", i, p.pos, from)
		}
	}
}

func royAllInside(t *testing.T, g *Game, what string) {
	t.Helper()
	for i, p := range g.players() {
		if p != nil && !royInside(p.pos) {
			t.Fatalf("%s: player %d at %v is out of the enclosure", what, i+1, p.pos)
		}
	}
	for _, gu := range g.guests {
		if !gu.out() && !royInside(gu.pos) {
			t.Fatalf("%s: a guest at %v is out of the enclosure", what, gu.pos)
		}
	}
}

// Walking, running, being pushed, the fights: two players on the walking bot (random directions, they run) among 300
// guests, a minute, WITHOUT the hard clamp: the invisible solids and the slides alone keep everybody inside.
func TestRoyaleNobodyLeavesWalking(t *testing.T) {
	snapshotGlobals(t)
	snapshotPropKinds(t)
	royTestNoClamp = true
	defer func() { royTestNoClamp = false }()
	for _, seed := range []int64{31, 32} {
		g := royLoad(t, true, 300, seed)
		g.god = true
		g.walkBot = true
		t.Cleanup(func() { g.walkBot = false })
		for f := 0; f < 60*45 && g.mode == ModePlay; f++ {
			g.updatePlay(1.0 / 60)
			if f%7 == 0 {
				royAllInside(t, g, "walking")
			}
		}
	}
}

// Whatever throws somebody (a teleport, a scooter, a huge step): the clamp of the end of the frame puts everybody back.
func TestRoyaleClampHugeSteps(t *testing.T) {
	g := royLoad(t, true, 200, 33)
	g.god = true
	rng := rand.New(rand.NewSource(3))
	for f := 0; f < 600 && g.mode == ModePlay; f++ {
		for _, p := range g.players() {
			p.pos = Vec{p.pos.X + rng.Float64()*4000 - 2000, p.pos.Y + rng.Float64()*4000 - 2000}
		}
		for i := 0; i < 20; i++ {
			gu := g.guests[rng.Intn(len(g.guests))]
			gu.pos = Vec{rng.Float64()*3000 - 1000, rng.Float64()*3000 - 1000}
		}
		g.updatePlay(1.0 / 60)
		royAllInside(t, g, "huge steps")
	}
}

// Thousands of random pushes of both players in a row (the knock-backs of the crowd and of the duel), at the edges and corners.
func TestRoyaleKnockSeriesNeverLeaves(t *testing.T) {
	g := royLoad(t, true, 5, 34)
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 30000; i++ {
		p := g.players()[i%2]
		if i%50 == 0 {
			corners := []Vec{{royArenaX0, royArenaY0}, {royArenaX1, royArenaY0}, {royArenaX0, royArenaY1}, {royArenaX1, royArenaY1}}
			p.pos = corners[rng.Intn(4)]
		}
		from := Vec{p.pos.X + rng.Float64()*80 - 40, p.pos.Y + rng.Float64()*80 - 40}
		if i%3 == 0 {
			g.royaleKnockFixed(p, from)
		} else {
			g.royaleKnock(p, from, 6+rng.Float64()*60)
		}
		if !royInside(p.pos) {
			t.Fatalf("push %d took the player to %v", i, p.pos)
		}
	}
}

// The duel starts inside the enclosure, and the arena has nothing drawn or solid to hide behind.
func TestRoyaleOpenPlazaNoCover(t *testing.T) {
	g := royLoad(t, true, 0, 35)
	for _, w := range g.lvl.Def.Walls {
		t.Fatalf("a wall drawn at %v", w.R)
	}
	if len(g.lvl.Def.Props) != 0 {
		t.Fatalf("%d props in the arena: places to hide", len(g.lvl.Def.Props))
	}
	for y := royArenaY0 + 4; y < royArenaY1-4; y += 6 {
		for x := royArenaX0 + 6; x < royArenaX1-6; x += 6 {
			if g.lvl.SolidP(x, y) {
				t.Fatalf("solid inside the arena at (%.0f,%.0f)", x, y)
			}
		}
	}
	g.royaleTick(1.0 / 60)
	if !g.royale.duel.on {
		t.Fatal("no duel")
	}
	royAllInside(t, g, "duel")
}
