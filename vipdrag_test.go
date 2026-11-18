package main

import "testing"

// caughtGuard: a door guard standing next to p (the one who catches him).
func caughtGuard(g *Game, p *Player) *Guard {
	gd := vipStaff(g, vipDoor)[0]
	gd.pos = Vec{p.pos.X + 8, p.pos.Y}
	return gd
}

// Caught OUTSIDE the zone (chased out): thrown to the floor right there, never moved to the gate.
func TestVIPCaughtOutsideFallsWhereHeStands(t *testing.T) {
	g := warnGame(t, false)
	p, z := g.p, g.lvl.vip
	p.pos = Vec{z.gx + 60, z.in.Y + z.in.H + 70}
	if z.touches(p) || g.lvl.vipGroundBad(p.pos) {
		p.pos = z.exitPoint(0)
		p.pos.Y += 30
	}
	if z.touches(p) {
		t.Fatal("test spot must be outside")
	}
	at := p.pos
	g.vipPunish(p, caughtGuard(g, p))
	if p.vipWarns != 1 || p.knockT <= 0 || z.dragOf(p) != nil {
		t.Fatalf("outside: on the floor, no drag (warns %d knock %v drag %v)", p.vipWarns, p.knockT, z.dragOf(p) != nil)
	}
	if p.pos != at {
		t.Fatalf("outside: no teleport, %v -> %v", at, p.pos)
	}
	// second warning outside: stars, still where he is
	p.knockT, p.vipImmT = 0, 0
	g.vipPunish(p, caughtGuard(g, p))
	if p.stunT <= 0 || p.pos != at {
		t.Fatalf("2nd outside: stars where he is (stun %v pos %v)", p.stunT, p.pos)
	}
}

// Caught INSIDE: a guard drags him out through the gate (he cannot move meanwhile) and throws him there.
func TestVIPCaughtInsideIsDraggedOut(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := warnGame(t, two)
		z := g.lvl.vip
		for _, p := range g.players() {
			p.pos = inside(g)
			p.pos.X -= 14
			gd := caughtGuard(g, p)
			g.vipPunish(p, gd)
			j := z.dragOf(p)
			if j == nil || j.gd != gd {
				t.Fatalf("2P=%v: caught inside must start a drag", two)
			}
			if !z.inside(p.pos.X, p.pos.Y) {
				t.Fatal("no teleport: the drag starts where he was caught")
			}
			if g.vipIntruder(z) == p {
				t.Fatal("a dragged player is no intruder")
			}
			moved := 0.0
			last := p.pos
			for i := 0; i < 720 && z.dragOf(p) != nil; i++ {
				vipTick(g, 1.0/60)
				if z.dragOf(p) != nil && p.knockT <= 0 {
					t.Fatal("while dragged he cannot move")
				}
				moved += dist(last, p.pos)
				last = p.pos
			}
			if z.dragOf(p) != nil {
				t.Fatal("the drag never ends")
			}
			if z.touches(p) || p.knockT <= 0 || p.dead {
				t.Fatalf("2P=%v: thrown out and to the floor (touch %v knock %v)", two, z.touches(p), p.knockT)
			}
			if moved < 20 {
				t.Fatalf("he was dragged along the way (moved %.1f px), not teleported", moved)
			}
			if dist(p.pos, j.to) > 8 {
				t.Fatalf("lands at the drag spot: %v vs %v", p.pos, j.to)
			}
			if gd.state != gdWait {
				t.Error("the guard goes back to his post")
			}
		}
	}
}

// The landing spot changes with where he was caught: not always the same place.
func TestVIPDragSpotVaries(t *testing.T) {
	g := warnGame(t, false)
	p, z := g.p, g.lvl.vip
	gd := vipStaff(g, vipDoor)[0]
	spots := map[Vec]bool{}
	base := inside(g)
	for _, dx := range []float64{-40, -24, -8, 0, 8, 24, 40} {
		p.pos = Vec{base.X + dx, base.Y - 4}
		if !z.inside(p.pos.X, p.pos.Y) || g.lvl.vipGroundBad(p.pos) {
			continue
		}
		gd.pos = Vec{p.pos.X + 8, p.pos.Y}
		to, ok := g.vipDragExit(z, p, gd, 0)
		if !ok || z.touchesAt(to) || g.lvl.vipGroundBad(to) {
			t.Fatalf("spot %v must be outside and walkable", to)
		}
		spots[to] = true
	}
	if len(spots) < 3 {
		t.Fatalf("only %d different landing spots: %v", len(spots), spots)
	}
}

// If the guard falls while dragging, the player is let go at once.
func TestVIPDragEndsWhenGuardDies(t *testing.T) {
	g := warnGame(t, false)
	p, z := g.p, g.lvl.vip
	p.pos = inside(g)
	gd := caughtGuard(g, p)
	g.vipPunish(p, gd)
	if z.dragOf(p) == nil {
		t.Fatal("drag expected")
	}
	gd.dead = true
	vipTick(g, 1.0/60)
	if z.dragOf(p) != nil || p.knockT > 0.3 {
		t.Fatalf("let go (knock %v)", p.knockT)
	}
}
