package game

import "testing"

// v1.9.212 (owner): 2P, both in custody = held at DIFFERENT places and the party is over, whether the two catches
// are in the same frame or one after the other (also with the picks already handed over).
func TestBothCaughtEndsThePartyAtTwoPlaces(t *testing.T) {
	for _, mode := range []string{"same frame", "one after the other", "with picks running", "second already escaped"} {
		g, c := jailGame(t)
		p1, p2 := g.p, g.p2
		c2 := &Cop{pos: c.pos, dir: DirLeft, state: cSweep, maxChase: 6} // both cars at the same spot
		g.cops = append(g.cops, c2)
		g.copCatch(c, p1)
		if g.mode != ModePlay || !p1.jail.held {
			t.Fatalf("%s: one held, the party goes on", mode)
		}
		switch mode {
		case "one after the other":
			for i := 0; i < 600; i++ {
				g.updateJail(1.0 / 60)
			}
		case "with picks running":
			g.handPicks(p1, p2)
			g.updateJail(19)
		case "second already escaped":
			p2.jail.lastLife = true
		}
		g.copCatch(c2, p2)
		if g.mode != ModeLose {
			t.Fatalf("%s: both in custody and the party goes on", mode)
		}
		if !p1.jail.held || !p2.jail.held {
			t.Fatalf("%s: held %v %v", mode, p1.jail.held, p2.jail.held)
		}
		if d := dist(p1.pos, p2.pos); d < 60 {
			t.Fatalf("%s: both held %.0f px apart (%v %v)", mode, d, p1.pos, p2.pos)
		}
		g.updateJail(30)
		if !p1.jail.held || !p2.jail.held || g.mode != ModeLose {
			t.Fatalf("%s: somebody got out after the defeat", mode)
		}
	}
}

// v1.9.212: the disguise takes the cuffs off every time, also after an earlier disguise of the same case (2P: the
// other player kept the case open, so "disguised" was never reset and the second disguise did nothing).
func TestSecondDisguiseAlsoTakesTheCuffsOff(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, _ := mineGame(t, two)
		me := g.p
		g.policeCalled = true
		for n := 1; n <= 2; n++ {
			g.wanted = 70
			g.markSuspect(me)
			if two {
				g.markSuspect(g.p2)
			}
			if !g.isSuspectP(me) {
				t.Fatalf("2P=%v #%d: setup not cuffed", two, n)
			}
			me.item = "disguise"
			before := me.cs
			g.autoDisguise()
			if g.isSuspectP(me) || me.cs == before || me.item == "disguise" {
				t.Fatalf("2P=%v disguise #%d: cuffed=%v item=%q", two, n, g.isSuspectP(me), me.item)
			}
		}
	}
}

// An escaped convict who changes clothes loses the cuffs but keeps the stripes (he still drags the ball).
func TestConvictKeepsStripesInDisguise(t *testing.T) {
	g, _ := jailGame(t)
	p := g.p
	p.jail.lastLife = true
	p.cs = g.prisonerCS(p)
	g.wanted = 70
	g.markSuspect(p)
	p.item = "disguise"
	g.autoDisguise()
	if g.isSuspectP(p) || p.cs != g.prisonerCS(p) {
		t.Fatalf("cuffed=%v, stripes=%v", g.isSuspectP(p), p.cs == g.prisonerCS(p))
	}
}

// v1.9.212: a riding officer does not tire on foot: when his time is up the scooter smokes, he stops and the player
// gets away. On foot nothing changes.
func TestScooterCopSmokesInsteadOfTiring(t *testing.T) {
	for _, riding := range []bool{true, false} {
		g := skLoad(t, false)
		g.god = true
		t.Cleanup(func() { g.god = false })
		g.cops = nil
		if riding {
			g.skateRider(g.p).on = true
		}
		g.p.pos = g.lvl.Def.Start
		c := &Cop{pos: Vec{g.p.pos.X + 60, g.p.pos.Y}, dir: DirLeft, state: cChase, maxChase: 1, onSceneT: 1, lastSeen: g.p.pos}
		g.cops = []*Cop{c}
		g.policeCalled, g.wanted = true, 60
		for i := 0; i < 200 && c.state == cChase; i++ {
			c.lost = 0
			g.updateCop(c, 1.0/60)
		}
		if c.state != cTired || c.timer < 4.5 || c.tiredCD <= 0 {
			t.Fatalf("riding=%v: state %d timer %.1f", riding, c.state, c.timer)
		}
		if skateCopBroken(c) != riding || (c.icon == scootBrokeLine) != riding {
			t.Fatalf("riding=%v: broken=%v line %q", riding, skateCopBroken(c), c.icon)
		}
		pos := c.pos
		for i := 0; i < 240; i++ {
			g.updateCop(c, 1.0/60)
		}
		if c.state != cTired || dist(c.pos, pos) > 1 {
			t.Fatalf("riding=%v: he did not stay stopped (state %d, moved %.0f)", riding, c.state, dist(c.pos, pos))
		}
	}
	if langDataEN[scootBrokeLine] == "" {
		t.Fatal("the scooter line has no English")
	}
}

// "Bajo el radar" and the RETO "Perfil bajo" count the bodies found, not the stars (now the type of the screen).
func TestHeatObjectiveCountsBodiesNotStars(t *testing.T) {
	g, _ := jailGame(t)
	g.stars, g.starFloor, g.starPeak = 5, 5, 5
	g.locatedN, g.bodies = 0, nil
	if g.objStarsOver() {
		t.Fatal("five stars of the police of the screen must not fail it")
	}
	g.locatedN = objHeatMax - 1
	if g.objStarsOver() {
		t.Fatal("29 bodies are still fine")
	}
	g.bodies = []*Body{{byPlayer: true, reported: true}}
	if !g.objStarsOver() {
		t.Fatal("the 30th body found fails it")
	}
}
