package game

import (
	"testing"
)

func islandGame(t *testing.T, seed int64) *Game {
	t.Helper()
	g := playGame(t, specialJurassic, seed)
	if g.rex == nil {
		t.Fatal("no T-Rex on the island")
	}
	return g
}

// what the T-Rex kills is reported: the police come (the local police first) and the player gets no stars
func TestRexKillsBringThePolice(t *testing.T) {
	called := 0
	for s := int64(1); s <= 4; s++ {
		g := islandGame(t, s)
		r := g.rex
		r.state, r.timer, r.roarIn = jrWander, 0, 1e9
		v := victimInView(g)
		if v == nil {
			continue
		}
		r.pos = Vec{v.pos.X + 40, v.pos.Y + 18}
		r.face = -1
		g.jrEats(rexPrey{id: v, at: func() Vec { return v.pos }, cs: v.cs, alive: func() bool { return !v.out() }, kill: func() { g.killGuest(v, false) }})
		if len(g.bodies) == 0 || !g.bodies[len(g.bodies)-1].byRex {
			t.Fatal("the T-Rex's victim must be marked")
		}
		r.state, r.pos = jrWander, Vec{790, 256}
		g.p.pos = g.lvl.Def.Start
		if runPlay(g, 45, func() bool { return g.policeCalled }) {
			called++
			if g.stars != 0 {
				t.Fatalf("a T-Rex death gave the player %d stars", g.stars)
			}
			if g.respKind != unitPolice {
				t.Fatal("the local police come first")
			}
		} else {
			b := g.bodies[len(g.bodies)-1]
			t.Logf("seed %d: no call: seers %d reported %v carried %v caller %v st %v ph %v", s, len(b.seers), b.reported, b.carried, g.callerGuest != nil, func() int {
				if g.callerGuest == nil {
					return -1
				}
				return int(g.callerGuest.state)
			}(), g.phoneSpot(b.pos) != nil)
		}
	}
	if called < 3 {
		t.Fatalf("only %d of 4 T-Rex deaths brought the police", called)
	}
}

// on the island an officer who has done his search and bagged two bodies still stays for the rest
func TestIslandPoliceCoverEveryBody(t *testing.T) {
	g := islandGame(t, 1)
	g.bodies = nil
	for i := 0; i < 3; i++ {
		g.bodies = append(g.bodies, &Body{pos: g.lvl.RandomRoam(g.rng), reported: true, byRex: true})
	}
	c := &Cop{pos: g.lvl.Def.Start, kind: unitPolice, searchT: 99, maxSearch: 30, bagN: 2, onSceneT: 99}
	g.cops = []*Cop{c}
	g.ambCalled = true
	g.copNext(c)
	// 2026-11-11: the police only COVER the bodies (cBagHere), carrying them is the paramedics' job
	if c.state != cBagHere || c.target == nil {
		t.Fatalf("with bodies uncovered the officer must cover them, not leave (state %d)", c.state)
	}
	c.target.claimed, c.target = nil, nil
	g.bodies = nil // all picked up
	g.copNext(c)
	if c.state != cLeave {
		t.Fatalf("everything picked up: he may go (state %d)", c.state)
	}
}
