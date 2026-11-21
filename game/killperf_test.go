package game

import "testing"

// v1.4.1: every artist / extra of a party dies to the normal attack (pe_killperf.go). For each event with actors of its
// own: the player stands on the artist and stabs (g.stab, the real attack): the artist is dead, there is one more body
// and one more kill, the count of the party (g.total, aliveCount) does not move, and the act ends by itself with every
// guest it held released.

// kpStabAt: the player on pos, ready to strike, and the real attack. Returns kills and bodies before.
func kpStabAt(g *Game, pos Vec) (int, int, int, int) {
	k, b, tot, alive := g.kills, len(g.bodies), g.total, g.aliveCount()
	g.p.pos, g.p.cooldown, g.p.hidden, g.p.carrying = pos, 0, false, nil
	g.p.knockT, g.p.stunT = 0, 0
	g.stab()
	return k, b, tot, alive
}

func kpCheckKill(g *Game, k, b, tot, alive int) string {
	switch {
	case g.kills != k+1:
		return "the stab was not a kill"
	case len(g.bodies) != b+1:
		return "no body"
	case !g.bodies[len(g.bodies)-1].byPlayer:
		return "the body is not the player's"
	case g.total != tot:
		return "the count of the party changed"
	case g.aliveCount() != alive:
		return "a guest died instead of the artist"
	}
	return ""
}

// kpEndsClean: the act ends within its own time (2 x Dur at most) and nobody it took is still held.
func kpEndsClean(g *Game, id string) string {
	touched := map[*Guest]bool{}
	for s := 0; s < 30*170 && g.partyRunning(id) != nil; s++ {
		peTrack(g, touched)
		peStep(g, 1.0/30, true)
		if s%20 == 0 {
			peDraw(g)
		}
	}
	if g.partyRunning(id) != nil {
		return "the act did not end"
	}
	if gu := peStale(g, touched); gu != nil {
		return "a guest is still held by the act"
	}
	return ""
}

func TestKillPerfStreetArtistsDie(t *testing.T) {
	type perfOf func(g *Game, a *partyAct) *pevPerf
	show := func(s *pevShow) *pevPerf {
		if s.phase != showAct {
			return nil
		}
		return s.pf
	}
	cases := []struct {
		id string
		pf perfOf
	}{
		{"busker", func(g *Game, a *partyAct) *pevPerf { return show(&a.D.(*buskerState).show) }},
		{"juggler", func(g *Game, a *partyAct) *pevPerf { return show(&a.D.(*jugglerState).show) }},
		{"mime", func(g *Game, a *partyAct) *pevPerf { return show(&a.D.(*mimeState).show) }},
		{"magician", func(g *Game, a *partyAct) *pevPerf { return show(&a.D.(*magicState).show) }},
		{"waiters", func(g *Game, a *partyAct) *pevPerf {
			for _, w := range a.D.(*waitersState).w {
				if w.phase == wGo || w.phase == wOffer {
					return w.pf
				}
			}
			return nil
		}},
	}
	for _, c := range cases {
		c := c
		t.Run(c.id, func(t *testing.T) {
			peRetry(t, c.id, false, func(g *Game) string {
				var pf *pevPerf
				for s := 0; s < 30*60 && pf == nil; s++ {
					a := g.partyRunning(c.id)
					if a == nil {
						return "the act ended before the artist was in place"
					}
					pf = c.pf(g, a)
					if pf == nil {
						peStep(g, 1.0/30, true)
					}
				}
				if pf == nil {
					return "the artist never got to work"
				}
				k, b, tot, alive := kpStabAt(g, pf.pos)
				if !pf.dead {
					return "the stab did not kill the artist"
				}
				if msg := kpCheckKill(g, k, b, tot, alive); msg != "" {
					return msg
				}
				if a := g.partyRunning(c.id); a != nil {
					if bs, ok := a.D.(*buskerState); ok && bs.second != nil && !bs.second.dead {
						// the partner left alive can be stabbed too
						k, b, tot, alive = kpStabAt(g, bs.second.pos)
						if !bs.second.dead {
							return "the second busker could not be stabbed"
						}
						if msg := kpCheckKill(g, k, b, tot, alive); msg != "" {
							return "second busker: " + msg
						}
					}
				}
				return kpEndsClean(g, c.id)
			})
		})
	}
}

// The driver of the stalled car: a body by the car, and the event still ends (the car goes back to the traffic).
func TestKillPerfCarDriverDies(t *testing.T) {
	probe := partyGame(t)
	for k, idx := range streetLevels(t, probe, "averia") {
		if k >= 6 {
			break
		}
		g := streetStart(t, "averia", idx, false, int64(k+1))
		a := g.partyRunning("averia")
		if a == nil {
			continue
		}
		s := a.D.(*averiaState)
		for i := 0; i < 30*40 && s.phase != avLook && g.partyRunning("averia") != nil; i++ {
			streetStep(g, 1.0/30)
		}
		if s.phase != avLook {
			continue
		}
		drv := s.drv
		kk, b, tot, alive := kpStabAt(g, drv.pos)
		if !drv.dead {
			t.Fatalf("level %d: the driver was not killed", idx)
		}
		if msg := kpCheckKill(g, kk, b, tot, alive); msg != "" {
			t.Fatalf("level %d: %s", idx, msg)
		}
		for i := 0; i < 30*80 && g.partyRunning("averia") != nil; i++ {
			streetStep(g, 1.0/30)
			if i%15 == 0 {
				peDraw(g)
			}
		}
		if g.partyRunning("averia") != nil {
			t.Fatalf("level %d: the event never ended after the driver died", idx)
		}
		return
	}
	t.Skip("no stalled car with its driver out in the street levels tried")
}

// oldBirthdayIdx: v1.5.x took the FIESTA DE CUMPLEAÑOS out of the campaign (the OKTOBERFEZT has its place and its
// icon "cake"); its generator stays, so the tests of its decorative entertainers load it appended to levelDefs (with
// the icon it always had) and keep checking that code.
func oldBirthdayIdx(t *testing.T) int {
	t.Helper()
	partyGame(t)
	d := genNamed("birthday", 331, "FIESTA DE CUMPLEAÑOS")
	if d == nil {
		t.Fatal("no birthday generator")
	}
	d.Icon = "cake"
	n := len(levelDefs)
	levelDefs = append(levelDefs, d)
	t.Cleanup(func() { levelDefs = levelDefs[:n] })
	return n
}

// The two decorative entertainers of the birthday party (clown and magician props): the prop goes and a body stays,
// and that party has no magic show any more.
func TestKillPerfBirthdayEntertainers(t *testing.T) {
	idx := oldBirthdayIdx(t)
	g := peLoad(t, idx, false)
	var ents []*Prop
	for _, pr := range g.lvl.Props {
		if pr.Name == "entertainer" {
			ents = append(ents, pr)
		}
	}
	if len(ents) != 2 {
		t.Fatalf("the birthday party has %d entertainers, want 2", len(ents))
	}
	for _, pr := range ents {
		k, b, tot, alive := kpStabAt(g, Vec{pr.X, pr.Y + 4})
		if !pr.gone {
			t.Fatalf("the %s was not killed", entertainerLabel(pr.Var))
		}
		if msg := kpCheckKill(g, k, b, tot, alive); msg != "" {
			t.Fatalf("%s: %s", entertainerLabel(pr.Var), msg)
		}
		if lb := g.bodies[len(g.bodies)-1].label; lb != entertainerLabel(pr.Var) {
			t.Errorf("body label %q", lb)
		}
	}
	a := &partyAct{ev: partyByID("magician"), t0: g.time}
	if magicStart(g, a) {
		t.Error("a magic show started at a birthday party whose magician is dead")
	}
	peDraw(g)
}

// The magician of the birthday party stabbed in the middle of his show (the show runs at the prop).
func TestKillPerfBirthdayMagicianMidShow(t *testing.T) {
	idx := oldBirthdayIdx(t)
	for seed := int64(1); seed <= 6; seed++ {
		peLoadSeed = seed
		g := peLoad(t, idx, false)
		peLoadSeed = 0
		peForce(g, "magician")
		for s := 0; s < 30*40 && g.partyRunning("magician") == nil && len(g.pev.plan) > 0; s++ {
			peStep(g, 1.0/30, true)
		}
		a := g.partyRunning("magician")
		if a == nil {
			continue
		}
		m := a.D.(*magicState)
		if m.prop == nil {
			t.Fatal("the birthday magic show is not at the decorative magician")
		}
		peStep(g, 1.0/30, true)
		k, b, tot, alive := kpStabAt(g, m.show.pf.pos)
		if !m.dead || !m.prop.gone {
			t.Fatal("the decorative magician did not die")
		}
		if msg := kpCheckKill(g, k, b, tot, alive); msg != "" {
			t.Fatal(msg)
		}
		if msg := kpEndsClean(g, "magician"); msg != "" {
			t.Fatal(msg)
		}
		return
	}
	t.Fatal("the magic show never started at the birthday party")
}

// The stage: the band and the DJ are guests and die to the knife like any guest (they count for the party: one alive
// less, the total of the party does not change), and the DJ's death is noted (the music changes, game.go).
func TestKillPerfStageBandAndDJ(t *testing.T) {
	// (v1.7.0: MIAMI BEACH was rebuilt with a DJ only; the band of the OKTOBERFEZT stands in for its old concert)
	want := map[string]bool{"HOUSE PARTY": true, "MIAMI BEACH": true, "PLAZA DE TOROS": true, comisariaTitle: true, oktoberTitle: true}
	seen := map[string]bool{}
	for i := range campaignLevels {
		if i >= len(levelDefs) || !want[levelDefs[i].Title] || campaignRetired(i) {
			continue
		}
		g := peLoad(t, i, false)
		var perfs []*Guest
		for _, gu := range g.guests {
			if gu.perf != "" {
				perfs = append(perfs, gu)
			}
		}
		if len(perfs) == 0 {
			t.Fatalf("%s: no performers", levelDefs[i].Title)
		}
		for _, gu := range perfs {
			k, b, tot, alive := kpStabAt(g, gu.pos)
			if !gu.dead {
				t.Fatalf("%s: the %s was not killed", levelDefs[i].Title, gu.perf)
			}
			if g.kills != k+1 || len(g.bodies) != b+1 || g.total != tot || g.aliveCount() != alive-1 {
				t.Fatalf("%s %s: kills %d->%d bodies %d->%d total %d->%d alive %d->%d", levelDefs[i].Title, gu.perf,
					k, g.kills, b, len(g.bodies), tot, g.total, alive, g.aliveCount())
			}
			if gu.perf == "dj" && !g.djDead {
				t.Fatalf("%s: the DJ died but the party did not notice", levelDefs[i].Title)
			}
			seen[gu.perf] = true
		}
	}
	for _, r := range []string{"dj", "sing", "guitar", "drum"} {
		if !seen[r] {
			t.Errorf("no %s performer was tried", r)
		}
	}
}
