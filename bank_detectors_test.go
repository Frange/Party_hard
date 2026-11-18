package main

import (
	"math/rand"
	"testing"
)

// BANCO: every arch beeps for J1 and for J2 on every crossing (no dice, whatever they carry), blinks all the arches,
// and tells the security: a guard (or an officer) goes to look. Short per-player cooldown, no loop.
func TestBankArchesBeepForBothPlayersAndAlertGuards(t *testing.T) {
	killTargetLevels(t)
	prev, pb := bankSeed, mdBeepP
	t.Cleanup(func() { bankSeed, mdBeepP = prev, pb })
	bankSeed, mdBeepP = 5, 0 // the old dice would never beep: the bank must not use them
	g := layerGame(t, true)
	god, rng := g.god, g.rng
	t.Cleanup(func() { g.god, g.rng = god, rng; g.cops = nil; g.mode = ModeMenu })
	g.rng = rand.New(rand.NewSource(5))
	g.loadLevel(campaignIdx("neon"))
	g.rng = rand.New(rand.NewSource(5))
	g.mode, g.titleT, g.god, g.time = ModePlay, 0, true, 30
	if !g.is2P() || g.p2 == nil {
		t.Fatal("no second player")
	}
	run := g.mdActive()
	if run == nil {
		t.Fatal("no arches in the bank")
	}
	gates := append([]Rect{run.door}, run.extra...)
	if len(gates) != 4 {
		t.Fatalf("%d gates, want 4", len(gates))
	}
	cross := func(p *Player, gate Rect) {
		c := gate.Center()
		a, b := Vec{c.X, c.Y - 14}, Vec{c.X, c.Y + 14}
		if mdVert(gate) {
			a, b = Vec{c.X - 14, c.Y}, Vec{c.X + 14, c.Y}
		}
		p.pos = a
		g.updateMetalDet(0.02)
		p.pos = b
		g.updateMetalDet(0.02)
	}
	park := func() {
		for _, p := range g.players() {
			p.pos = Vec{5, 5}
		}
		g.updateMetalDet(0.02)
	}
	for gi, gate := range gates {
		for pi, p := range g.players() {
			park()
			g.time += 30 // out of every cooldown
			for _, gd := range g.guards {
				if gd.state == gdInvestigate {
					gd.state = gdPatrol
				}
			}
			before := run.trips
			cross(p, gate)
			if run.trips != before+1 {
				t.Errorf("gate %d player %d: no beep (%d -> %d)", gi, pi+1, before, run.trips)
			}
			if g.time >= run.alarmUntil || run.alarmUntil-g.time > mdAlarmT+0.01 {
				t.Errorf("gate %d player %d: arches not blinking", gi, pi+1)
			}
			told := 0
			for _, gd := range g.guards {
				if gd.state == gdInvestigate {
					told++
				}
			}
			if len(g.guards) > 0 && told == 0 {
				t.Errorf("gate %d player %d: no guard was told", gi, pi+1)
			}
			// crossing back at once: no second beep (no loop)
			cross(p, gate)
			if run.trips != before+1 {
				t.Errorf("gate %d player %d: beeps in a loop (%d)", gi, pi+1, run.trips-before)
			}
			park()
		}
	}
	if len(g.guards) == 0 {
		t.Fatal("the bank has no guards")
	}
}
