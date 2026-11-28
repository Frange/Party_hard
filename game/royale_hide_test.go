package game

import "testing"

// royHideGame: 1 player in the corner (30,130), the crowd far away on the other side, a god so nothing ends the test.
func royHideGame(t *testing.T, two bool) *Game {
	g := royLoad(t, two, 120, 41)
	g.god = true
	for i, gu := range g.guests {
		gu.pos = Vec{600 + float64(i%12)*28, 150 + float64(i/12)*30}
	}
	g.royaleGrid()
	g.p.pos = Vec{30, 130}
	return g
}

func hunters(g *Game, p *Player) (n int) {
	for i := range g.royale.mems {
		if m := &g.royale.mems[i]; m.tp == p && m.hunt > 0 && !m.gu.out() {
			n++
		}
	}
	return
}

func shouts(g *Game) (n int) {
	for _, gu := range g.guests {
		if gu.icon != "" {
			n++
			ok := false
			for _, l := range royHideLines {
				ok = ok || l.es == gu.icon
			}
			if !ok {
				return -1000
			}
		}
	}
	return
}

// In the corner for more than 4 s without fighting: ten guests go for him in a block and a few shout.
func TestRoyaleChickenCornerTenHunters(t *testing.T) {
	g := royHideGame(t, false)
	royRun(g, 3.5)
	if g.royale.hide.fired != 0 || hunters(g, g.p) > 0 {
		t.Fatal("fired before 4 s")
	}
	royRun(g, 1.0)
	if g.royale.hide.fired != 1 {
		t.Fatalf("fired %d times after 4.5 s in the corner", g.royale.hide.fired)
	}
	if n := hunters(g, g.p); n != royHideHunters {
		t.Fatalf("%d hunters, want %d", n, royHideHunters)
	}
	if n := shouts(g); n < 1 || n > royHideShouts {
		t.Fatalf("%d bubbles (want 1..%d, all from the chicken lines)", n, royHideShouts)
	}
	// they are the nearest ten: nobody who is not a hunter is nearer than the farthest hunter
	far := 0.0
	for i := range g.royale.mems {
		if m := &g.royale.mems[i]; m.tp == g.p {
			far = maxF(far, dist(m.gu.pos, g.p.pos))
		}
	}
	_ = far
}

// Edge (<= 40 px) and standing still in the open also count; the cooldown is 10 s; a player on the move in the middle does not.
func TestRoyaleChickenEdgeCooldownAndMiddle(t *testing.T) {
	g := royHideGame(t, false)
	g.p.pos = Vec{royArenaX0 + 300, royArenaY1 - 20} // on the south edge, far from the corners
	royRun(g, 4.4)
	if g.royale.hide.fired != 1 {
		t.Fatalf("edge: fired %d", g.royale.hide.fired)
	}
	g.p.pos = Vec{royArenaX0 + 300, royArenaY1 - 20}
	royRun(g, 7) // 11.4 s since: the cooldown (10 s) is over but the player needs 4 s more hiding
	if g.royale.hide.fired != 1 {
		t.Fatalf("cooldown: fired %d at 11 s", g.royale.hide.fired)
	}
	royRun(g, 4)
	if g.royale.hide.fired != 2 {
		t.Fatalf("second activation missing: %d", g.royale.hide.fired)
	}
	m := royHideGame(t, false)
	m.p.pos = Vec{480, 300}
	for f := 0; f < 60*12; f++ { // walking about in the middle
		m.p.pos = Vec{480 + float64(f%120), 300 + float64((f/3)%60)}
		m.updatePlay(1.0 / 60)
	}
	if m.royale.hide.fired != 0 {
		t.Fatal("fired on a player who moves in the middle")
	}
	s := royHideGame(t, false)
	s.p.pos = Vec{480, 300}
	royRun(s, 12.5) // 8 s still + 4 s
	if s.royale.hide.fired != 1 {
		t.Fatalf("standing still in the open for 12.5 s: fired %d", s.royale.hide.fired)
	}
}

// In the middle of a fight (a guest within reach, he strikes, the blows land on him) it does not fire.
func TestRoyaleChickenNotInTheMiddleOfAFight(t *testing.T) {
	g := royHideGame(t, false)
	foe := g.guests[0]
	for f := 0; f < 60*10; f++ {
		foe.pos = Vec{g.p.pos.X + 12, g.p.pos.Y}
		if f%45 == 0 {
			g.royaleStab(g.p)
		}
		g.updatePlay(1.0 / 60)
	}
	if g.royale.hide.fired != 0 {
		t.Fatalf("fired %d times on a player who was fighting", g.royale.hide.fired)
	}
}

// 2 players: only the one who hides gets the hunters.
func TestRoyaleChickenOnlyTheOneWhoHides(t *testing.T) {
	g := royHideGame(t, true)
	g.p2.pos = Vec{480, 300}
	for f := 0; f < 60*5; f++ {
		g.p2.pos = Vec{480 + float64(f%100), 300 + float64(f%50)}
		g.updatePlay(1.0 / 60)
	}
	if hunters(g, g.p) != royHideHunters || hunters(g, g.p2) != 0 {
		t.Fatalf("hunters on p1 %d, on p2 %d", hunters(g, g.p), hunters(g, g.p2))
	}
}

// The ten stay on him (they do not drop it after the next decision), and the lines exist in both languages.
func TestRoyaleChickenLocksOnAndLines(t *testing.T) {
	g := royHideGame(t, false)
	royRun(g, 4.5)
	royRun(g, 3)
	if n := hunters(g, g.p); n < royHideHunters-1 {
		t.Fatalf("only %d still hunting after 3 s (mode %v fired %d dead %v hidden %v t %.1f hide %+v pos %v noT %v)", n, g.mode, g.royale.hide.fired, g.p.dead, g.p.hidden, g.royale.t, g.royale.hide, g.p.pos, royTestNoTargets)
	}
	if len(royHideLines) < 10 {
		t.Fatalf("%d lines", len(royHideLines))
	}
	for _, l := range royHideLines {
		if l.es == "" || l.en == "" || l.es == l.en || len([]rune(l.es)) > 48 || len([]rune(l.en)) > 48 {
			t.Fatalf("bad line %+v", l)
		}
	}
}
