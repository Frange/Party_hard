package main

import "testing"

// zfChases: one step of the zombie with a fresh mind; true = it went for someone (it set its repath timer, which
// updateZombie only does when it has a target).
func zfChases(g *Game, z *Guest) bool {
	z.repath, z.path, z.timer = 0, nil, 1
	zs := g.zSpread(z) // a fresh mind: no dispersal shuffle nor held target (zombie_spread.go)
	zs.roamT, zs.tgt = 0, nil
	g.updateZombie(z, 1.0/60)
	return z.repath > 0
}

// The graveyard fog (twist_fog.go) reaches the zombies too: while it is thick a zombie notices a player (1P and
// 2P) or a guest only within fogSightR, like everybody's sight (twistSight); before and after, its usual radii.
func TestZombieFogCutsTheChase(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := fbGame(t)
		prevTwo, prevDbg2 := twoPlayerMode, dbgTwoPlayers
		t.Cleanup(func() { twoPlayerMode, dbgTwoPlayers = prevTwo, prevDbg2 })
		twoPlayerMode, dbgTwoPlayers = two, two
		fbLoad(t, g, campaignIdx("grave"), "fog")
		if g.twistID() != "fog" {
			t.Fatalf("the forced fog did not start in the graveyard: %q", g.twistID())
		}
		if g.is2P() != two {
			t.Fatalf("two players %v: is2P %v", two, g.is2P())
		}
		f := g.twistNow().(*twistFog)
		from, to, _, ok := fbSightPair(g, 120)
		if !ok {
			t.Fatal("no clear line of 120 px in the graveyard")
		}
		near := Vec{from.X + 80, from.Y}
		g.events = nil
		var z *Guest
		for _, gu := range g.guests {
			if !gu.out() && gu.perf == "" {
				z = gu
				break
			}
		}
		g.makeZombie(z)
		far := func() { // nobody but the hunted one around
			for _, gu := range g.guests {
				if gu != z && !gu.out() {
					gu.pos = Vec{from.X + 5000, from.Y + 5000}
				}
			}
		}
		far()
		target := g.first()
		if two {
			g.first().pos = Vec{from.X + 3000, from.Y + 3000}
			target = g.p2
		}
		for _, pl := range g.players() {
			pl.hidden, pl.dead = false, false
		}
		at := func(p Vec) bool {
			z.pos, target.pos = from, p
			return zfChases(g, z)
		}
		tag := map[bool]string{false: "1P", true: "2P"}[two]
		if !at(to) {
			t.Errorf("%s: without fog the zombie ignores a player 120 px away", tag)
		}
		fbRun(g, fogDemoAt+fogFade+0.5)
		if !f.on() || f.k < 0.999 {
			t.Fatalf("%s: the fog is not thick: %.2f", tag, f.k)
		}
		if at(to) {
			t.Errorf("%s: in the fog the zombie still chases a player 120 px away", tag)
		}
		if !at(near) {
			t.Errorf("%s: in the fog the zombie ignores a player 80 px away", tag)
		}
		// a guest: 150 px is out of reach in the fog, inside its usual radius after it
		target.pos = Vec{from.X + 4000, from.Y + 4000}
		var o *Guest
		for _, gu := range g.guests {
			if gu != z && !gu.out() && gu.state != gZombie && gu.state != gLift {
				o = gu
				break
			}
		}
		z.pos, o.pos = from, Vec{from.X + 150, from.Y}
		if zfChases(g, z) {
			t.Errorf("%s: in the fog the zombie still goes for a guest 150 px away", tag)
		}
		fbRun(g, f.dur)
		if f.on() || f.k != 0 {
			t.Fatalf("%s: the bank did not go away: %.2f", tag, f.k)
		}
		z.pos, o.pos = from, Vec{from.X + 150, from.Y}
		if !zfChases(g, z) {
			t.Errorf("%s: after the fog the zombie ignores a guest 150 px away", tag)
		}
		far()
		if !at(to) {
			t.Errorf("%s: after the fog the zombie ignores a player 120 px away", tag)
		}
	}
}
