package main

import "testing"

// v1.7.0 point 7: the COMISARÍA has no phone booths at all (red or yellow), not even from an old correction.
func TestComisariaNoPhones(t *testing.T) {
	snapshotPropKinds(t)
	for s := int64(1); s <= 6; s++ {
		d := genNamed("comisaria", s*97, "")
		d.Props = append(d.Props, PropInst{Kind: "phone", X: 300, Y: 300}) // as if an editor correction kept one
		l := buildLevel(d)
		for _, p := range l.Props {
			if p.K.Phone || p.K.TechPhone {
				t.Fatalf("seed %d: a phone booth %q at (%.0f,%.0f)", s, p.Name, p.X, p.Y)
			}
		}
	}
	// the other parties keep theirs
	other := buildLevel(genNamed("comisaria", 97, ""))
	_ = other
	for _, def := range builtinLevels() {
		if comNoPhones(def) || len(def.Props) == 0 {
			continue
		}
		l := buildLevel(def)
		n := 0
		for _, p := range l.Props {
			if p.K.Phone {
				n++
			}
		}
		if n < 2 {
			t.Errorf("%s lost its phones (%d)", def.Title, n)
		}
		break
	}
}

func comGame(t *testing.T) *Game {
	t.Helper()
	killTargetLevels(t)
	g := playGame(t, campaignIdx("festival"), 5)
	if !g.comisariaNow() {
		t.Fatal("not the station")
	}
	p := g.p
	oldPos, oldWanted := p.pos, g.wanted
	t.Cleanup(func() { p.pos, g.wanted = oldPos, oldWanted })
	g.wanted = 0
	return g
}

// splitStaff: one staff officer next to `at` and one far away (moved there), the rest out of the way.
func splitStaff(t *testing.T, g *Game, at, far Vec) (*Guard, *Guard) {
	var near, away *Guard
	for _, gd := range g.guards {
		if gd.staff == 0 || gd.dead {
			continue
		}
		gd.state, gd.timer, gd.sight, gd.path = gdWait, 99, 0, nil
		switch {
		case near == nil:
			near = gd
			gd.pos = g.lvl.NearestFree(Vec{at.X + 40, at.Y})
		case away == nil:
			away = gd
			gd.pos = g.lvl.NearestFree(far)
		default:
			gd.pos = g.lvl.NearestFree(far)
		}
	}
	if near == nil || away == nil {
		t.Fatal("not enough staff")
	}
	return near, away
}

// A call never brings a police car to the station: the officers near the spot react, the far ones know nothing.
func TestComisariaCallIsLocal(t *testing.T) {
	g := comGame(t)
	at, far := Vec{620, 330}, Vec{80, 120}
	if dist(at, far) < comSeeR+20 {
		t.Fatal("test spots too close")
	}
	near, away := splitStaff(t, g, at, far)
	g.p.pos = Vec{600, 330}
	nveh := len(g.veh)
	g.raisePolice(at, true)
	if g.policeCalled || g.pendingCar >= 0 || g.pendingUnit >= 0 || len(g.veh) != nveh {
		t.Fatalf("a police car was called (called %v pending %v/%v veh %d)", g.policeCalled, g.pendingCar, g.pendingUnit, len(g.veh))
	}
	if near.state != gdReact || near.lastSeen != g.p.pos {
		t.Fatalf("the officer next to the shout must come for the player (state %d)", near.state)
	}
	if away.state != gdWait {
		t.Fatalf("an officer far away heard nothing (state %d)", away.state)
	}
	if g.wanted <= 0 {
		t.Error("an officer heard it: the cuffs go on")
	}
	// a body found (not informed): they go and look
	g.wanted = 0
	near.state, near.timer = gdWait, 99
	g.raisePolice(at, false)
	if near.state != gdInvestigate || g.wanted > 0 {
		t.Fatalf("a body: the officer goes to look (state %d), no cuffs (%v)", near.state, g.wanted)
	}
	// the escalation of the stars never sends a car either
	g.escalateTo(unitFBI)
	if g.pendingCar >= 0 || g.pendingUnit >= 0 {
		t.Fatal("the stars sent a car to the station")
	}
	if !g.canKillCops() {
		t.Fatal("the officers can be killed in the station")
	}
}

// A witness does not look for a phone: he shouts, and the officers around come; nobody around, he just runs.
func TestComisariaWitnessShouts(t *testing.T) {
	for _, heard := range []bool{true, false} {
		g := comGame(t)
		at := Vec{620, 330}
		near, _ := splitStaff(t, g, at, Vec{80, 120})
		if !heard {
			near.pos = g.lvl.NearestFree(Vec{80, 140})
		}
		g.p.pos = Vec{560, 330}
		gu := &Guest{cs: g.plainGuestCS(), pos: at, state: gAlarm, timer: 0.01, sawKiller: true, sawP: g.p}
		g.guests = append(g.guests, gu)
		g.callerGuest = gu
		g.updateGuest(gu, 1.0/60)
		if gu.state == gToPhone || gu.state == gCall {
			t.Fatalf("heard=%v: the witness went to a phone", heard)
		}
		if g.policeCalled || g.pendingCar >= 0 {
			t.Fatalf("heard=%v: a car was called", heard)
		}
		if heard && (near.state != gdReact || !gu.warned) {
			t.Fatalf("the officer next to the witness must come (state %d warned %v)", near.state, gu.warned)
		}
		if !heard && (near.state != gdWait || gu.warned || g.wanted > 0) {
			t.Fatalf("nobody around: nothing happens (state %d warned %v wanted %v)", near.state, gu.warned, g.wanted)
		}
		if g.callerGuest == gu {
			t.Error("the caller slot is freed")
		}
	}
}

// The start plate of the station warns that the officers can be killed (and that there are no phones), in ES and EN,
// whatever the level has (VIP, cameras, traps).
func TestComisariaStartPlateWarns(t *testing.T) {
	g := comGame(t)
	lines := g.levelHintLines()
	if len(lines) != 2 || lines[0] != hintComKill || lines[1] == "" {
		t.Fatalf("plate %q", lines)
	}
	if th := hintThemes[comIcon]; th.goal != hintComKill || th.tip != hintComPhones {
		t.Fatalf("theme %+v: without other data the tip says there are no phones", th)
	}
	for _, s := range []string{hintComKill, hintComPhones} {
		if len([]rune(s)) > 48 || langDataEN[s] == "" || len([]rune(langDataEN[s])) > 48 {
			t.Errorf("%q: too long or no English (%q)", s, langDataEN[s])
		}
	}
	h := &levelHint{}
	h.reset(g)
	if len(h.lines) < 2 || h.lines[0] != hintComKill {
		t.Error("the warning is the first thing the plate shows")
	}
}
