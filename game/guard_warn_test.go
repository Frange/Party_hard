package game

import "testing"

// 1.9.212: the first touch of a guard pushes and warns, the second one kills; per player, for the whole party.

func guardWarnGame(t *testing.T, two bool) (*Game, *Guard) {
	t.Helper()
	g := peLoad(t, 0, two)
	if len(g.guards) == 0 {
		g.guards = append(g.guards, &Guard{cs: g.as.guardCS[0], route: []Vec{g.p.pos}})
	}
	gd := g.guards[0]
	gd.vip = 0
	return g, gd
}

// openSpot: a free point with room on every side.
func openSpot(t *testing.T, g *Game) Vec {
	t.Helper()
	for y := 60.0; y < float64(screenH); y += 8 {
		for x := 60.0; x < float64(screenW); x += 8 {
			ok := true
			for d := -48.0; d <= 48 && ok; d += 4 {
				ok = !g.lvl.SolidP(x+d, y) && !g.lvl.SolidP(x, y+d)
			}
			if ok {
				return Vec{x, y}
			}
		}
	}
	t.Fatal("no open spot")
	return Vec{}
}

func shoveOut(g *Game, p *Player) {
	for i := 0; i < 30; i++ {
		g.guardShoveTick(p, 1.0/60)
	}
}

func TestGuardFirstTouchPushesSecondKills(t *testing.T) {
	g, gd := guardWarnGame(t, false)
	p := g.p
	p.pos = openSpot(t, g)
	gd.pos = Vec{p.pos.X - 10, p.pos.Y}
	gd.state, gd.sight = gdChase, 2
	start := p.pos
	g.guardTouch(gd)
	if p.dead || !p.guardWarned || p.guardSafeT <= 0 || gd.state != gdWait {
		t.Fatalf("first touch: dead %v warned %v safe %v state %v", p.dead, p.guardWarned, p.guardSafeT, gd.state)
	}
	shoveOut(g, p)
	if p.pos.X-start.X < 25 {
		t.Errorf("pushed only %.1f px", p.pos.X-start.X)
	}
	p.guardSafeT = 1
	g.guardTouch(gd) // the same contact
	if p.dead {
		t.Fatal("died inside the margin")
	}
	p.guardSafeT = 0
	g.guardTouch(gd)
	if !p.dead {
		t.Fatal("the second touch must kill")
	}
}

// Through the real guard update: the chase ends in a push the first time.
func TestGuardChaseContactWarns(t *testing.T) {
	g, gd := guardWarnGame(t, false)
	p := g.p
	p.pos = openSpot(t, g)
	gd.pos, gd.home, gd.leash = Vec{p.pos.X - 10, p.pos.Y}, p.pos, 200
	gd.dir, gd.state = faceTo(gd.pos, p.pos), gdChase
	g.updateGuard(gd, 1.0/60)
	if p.dead || !p.guardWarned {
		t.Fatalf("dead %v warned %v", p.dead, p.guardWarned)
	}
	gd.dir = faceTo(gd.pos, p.pos)
	for i := 0; i < 60; i++ { // during the margin he is not even noticed
		g.updateGuard(gd, 1.0/60)
	}
	if gd.sight != 0 || gd.state == gdChase || gd.state == gdReact {
		t.Errorf("noticed during the margin: sight %.2f state %v", gd.sight, gd.state)
	}
}

func TestGuardPushNeverCrossesWalls(t *testing.T) {
	g, gd := guardWarnGame(t, false)
	p := g.p
	checked := 0
	for y := 40.0; y < float64(screenH) && checked < 200; y += 6 {
		for x := 40.0; x < float64(screenW) && checked < 200; x += 6 {
			if g.lvl.SolidP(x, y) || !g.lvl.SolidP(x+8, y) {
				continue
			}
			checked++
			*p = Player{pos: Vec{x, y}, cs: p.cs}
			gd.pos = Vec{x - 10, y} // pushed against the solid
			g.guardTouch(gd)
			shoveOut(g, p)
			if g.lvl.SolidP(p.pos.X, p.pos.Y) || p.pos.X >= x+8 {
				t.Fatalf("from (%v,%v) pushed into / through a wall: %v", x, y, p.pos)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no wall found")
	}
}

func TestGuardWarningPerPlayerAndPerParty(t *testing.T) {
	g, gd := guardWarnGame(t, true)
	if g.p2 == nil {
		t.Fatal("no second player")
	}
	gd.pos = Vec{g.p1.pos.X - 10, g.p1.pos.Y}
	g.withPlayer(g.p1, func() { g.guardTouch(gd) })
	if !g.p1.guardWarned || g.p2.guardWarned {
		t.Fatalf("warned p1 %v p2 %v", g.p1.guardWarned, g.p2.guardWarned)
	}
	g.withPlayer(g.p2, func() { g.guardTouch(gd) })
	if g.p2.dead || !g.p2.guardWarned {
		t.Fatal("player 2 has his own first warning")
	}
	g.loadLevel(0)
	if g.p.guardWarned || (g.p2 != nil && g.p2.guardWarned) {
		t.Error("a new party starts with no warnings")
	}
}
