package game

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"testing"
)

// ---------------------------------------------------------------------------
// "Sigo sin ver la conga / los pogos / las manos" (owner, 2026-11-15, after 1.4.1). The old tests forced the conga at
// second 3, with every guest still free next to the floor; in a real party at 70-240 s only 1 guest in 5 was free
// (pevPaired, pe_common.go) and it never started. These tests start them in the MIDDLE of a real party (the real
// partyPlan running, the guests after 90 s of their own life), and the last one measures how many parties really see
// each of the four (PH_FREQ_N=300 go test -run TestPevSeenPerParty).
// ---------------------------------------------------------------------------

// peMidParty: level idx after `secs` seconds of a real party (its own plan of events, guests on their own).
func peMidParty(t *testing.T, idx int, seed int64, secs float64) *Game {
	t.Helper()
	peLoadSeed = seed
	g := peLoad(t, idx, false)
	peLoadSeed = 0
	g.god = true
	// v1.9.1 time guarantee (killermulti.go killerPityDue): a party with no killer after 150 s gets one, and the pogo runs at
	// 100 s + its walk and mosh, so it met a killer, bodies and the police in half the parties. These are the guests alone:
	// the killer is not under test (killerExtrasOK is false with slasherT >= 1e8, and the old timer cannot fire either).
	g.slasherT = 1e9
	// ...nor the lethal randomness of the venue: the rampaging stars (Goku's beam, the Hulk, Thor) and the animals (the bull of the
	// stadium, the horses, the snakes) killed guests next to the circle in about half the parties, and a body within 140 px
	// makes the pogo run away (pogoAlarm; its own test). Their kills have their own tests.
	for _, gu := range g.guests {
		if sl := guestSlug(gu); sl == "goku" || sl == "hulk" || sl == "thor" {
			gu.starT = 1e9
		}
	}
	g.animals = nil
	partyRng = rand.New(rand.NewSource(seed*7919 + int64(idx)))
	g.pev.ready = false // the real plan of this party (partyReset)
	for s := 0; s < int(secs*60) && g.mode == ModePlay; s++ {
		g.updatePlay(1.0 / 60)
	}
	return g
}

// peInject: the event comes now through the real planner (it waits if its group or a Big one is busy, retries...).
func peInject(g *Game, id string) {
	var keep []*partyPlanned
	for _, p := range g.pev.plan {
		if p.ev.ID != id {
			keep = append(keep, p)
		}
	}
	g.pev.plan = append(keep, &partyPlanned{ev: partyByID(id), at: g.time})
}

// peHeldAfter: guests still held by an event that is no longer running (timer 9999 or a held state without an owner).
func peHeldAfter(g *Game, ms []*Guest) *Guest {
	for _, gu := range ms {
		if gu.out() || g.pevTaken(gu) {
			continue
		}
		if gu.timer > 1000 && (gu.state == gIdle || gu.state == gGoto || gu.state == gDance) {
			return gu
		}
	}
	return nil
}

// The conga in the middle of real parties: it starts in (almost) every party with room, with a clear line of 6-12,
// walks its route and breaks up by itself, letting everybody go.
func TestPevCongaStartsMidParty(t *testing.T) {
	probe := partyGame(t)
	levels := peEligible(probe, "conga")
	tried, started, long := 0, 0, 0
	for li := 0; li < len(levels); li += 2 {
		idx := levels[li]
		for _, seed := range []int64{5, 9} {
			g := peMidParty(t, idx, seed, 90)
			name := g.lvl.Def.Icon
			tried++
			peInject(g, "conga")
			var a *partyAct
			for s := 0; s < 60*45 && a == nil; s++ {
				g.updatePlay(1.0 / 60)
				a = g.partyRunning("conga")
			}
			if a == nil {
				t.Logf("%-10s seed %d: no conga (plan left %d, running %d)", name, seed, len(g.pev.plan), len(g.pev.act))
				continue
			}
			started++
			st := a.D.(*congaState)
			var all []*Guest
			for s := 0; s < 60*80 && g.partyRunning("conga") != nil; s++ {
				g.updatePlay(1.0 / 60)
				for _, m := range st.line {
					found := false
					for _, x := range all {
						found = found || x == m.gu
					}
					if !found {
						all = append(all, m.gu)
					}
				}
			}
			if g.partyRunning("conga") != nil {
				t.Errorf("%s seed %d: the conga never breaks up", name, seed)
			}
			if st.most > congaMax {
				t.Errorf("%s: %d dancers, more than %d", name, st.most, congaMax)
			}
			if st.most >= 6 {
				long++
			}
			for k := 0; k < 60; k++ {
				g.updatePlay(1.0 / 60)
			}
			if gu := peHeldAfter(g, all); gu != nil {
				t.Errorf("%s seed %d: a dancer is still held after the conga (state %d)", name, seed, gu.state)
			}
			t.Logf("%-10s seed %d: conga of up to %d (wanted %d), alarm %v", name, seed, st.most, st.want, st.alarm)
		}
	}
	t.Logf("conga mid-party: started %d of %d, %d with 6+ dancers", started, tried, long)
	if started*10 < tried*8 {
		t.Errorf("the conga started in %d of %d real parties, want at least 80 %%", started, tried)
	}
	if long*10 < started*7 {
		t.Errorf("only %d of %d congas had 6+ dancers", long, started)
	}
}

// Cut: the leader dies -> the whole line lets go at once; the police are called -> the same.
func TestPevCongaCutByDeathAndPolice(t *testing.T) {
	probe := partyGame(t)
	levels := peEligible(probe, "conga")
	done := map[string]bool{}
	for _, idx := range levels {
		if done["lead"] && done["police"] {
			break
		}
		for _, how := range []string{"lead", "police"} {
			if done[how] {
				continue
			}
			g := peMidParty(t, idx, 3, 80)
			peInject(g, "conga")
			var a *partyAct
			for s := 0; s < 60*45 && a == nil; s++ {
				g.updatePlay(1.0 / 60)
				a = g.partyRunning("conga")
			}
			if a == nil {
				continue
			}
			st := a.D.(*congaState)
			for s := 0; s < 60*6; s++ {
				g.updatePlay(1.0 / 60)
			}
			if g.partyRunning("conga") == nil || len(st.line) < 3 || how == "police" && st.pol {
				continue
			}
			var ms []*Guest
			for _, m := range st.line {
				ms = append(ms, m.gu)
			}
			if how == "lead" {
				g.killGuest(st.line[0].gu, false)
			} else {
				g.policeCalled = true
			}
			for s := 0; s < 3; s++ {
				g.updatePlay(1.0 / 60)
			}
			if g.partyRunning("conga") != nil {
				t.Errorf("%s: the conga goes on after %s", g.lvl.Def.Icon, how)
			}
			for s := 0; s < 60; s++ {
				g.updatePlay(1.0 / 60)
			}
			if gu := peHeldAfter(g, ms); gu != nil {
				t.Errorf("%s: after %s a dancer is still held (state %d)", g.lvl.Def.Icon, how, gu.state)
			}
			done[how] = true
			t.Logf("%s: cut by %s with %d dancers, all let go", g.lvl.Def.Icon, how, len(ms))
		}
	}
	if !done["lead"] || !done["police"] {
		t.Errorf("could not test the cut: %v", done)
	}
}

// The pogo in the middle of real parties of fast music: it starts, the circle forms (5-8) and moshes, it ends by itself.
func TestPevPogoStartsMidParty(t *testing.T) {
	probe := partyGame(t)
	levels := peEligible(probe, "pogo")
	tried, started, moshed := 0, 0, 0
	for _, idx := range levels {
		// 12 seeds: with 6 any shift of the random stream moved the share across the line (81-84% of 120 mosh)
		for seed := int64(4); seed <= 48; seed += 4 {
			g := peMidParty(t, idx, seed, 100)
			name := g.lvl.Def.Icon
			tried++
			peInject(g, "pogo")
			var a *partyAct
			for s := 0; s < 60*45 && a == nil; s++ {
				g.updatePlay(1.0 / 60)
				a = g.partyRunning("pogo")
			}
			if a == nil {
				t.Logf("%-9s seed %d: no pogo", name, seed)
				continue
			}
			started++
			s := a.D.(*pogoState)
			var ms []*Guest
			for _, m := range s.mem {
				ms = append(ms, m.gu)
			}
			mosh := 0.0
			for k := 0; k < 60*120 && g.partyRunning("pogo") != nil; k++ {
				g.updatePlay(1.0 / 60)
				if s.phase == pgMosh {
					mosh += 1.0 / 60
				}
			}
			if g.partyRunning("pogo") != nil {
				t.Errorf("%s: the pogo never ends", name)
			}
			if mosh > 5 && s.maxN >= pogoMinN {
				moshed++
			}
			for k := 0; k < 60; k++ {
				g.updatePlay(1.0 / 60)
			}
			if gu := peHeldAfter(g, ms); gu != nil {
				t.Errorf("%s: a member is still held after the pogo (state %d)", name, gu.state)
			}
			t.Logf("%-9s seed %d: pogo of %d, %.0f s of mosh, %d falls", name, seed, s.maxN, mosh, s.falls)
		}
	}
	t.Logf("pogo mid-party: started %d of %d, moshed %d", started, tried, moshed)
	if started*10 < tried*8 || moshed*10 < started*7 {
		t.Errorf("pogo: started %d of %d real parties, moshed %d", started, tried, moshed)
	}
}

// TestPevSeenPerParty: how many parties really SEE each of the four (the real plan with the memory of the last
// parties, the real game running, no kills). PH_FREQ_N parties (default 0: only the table header). Slow: ~1-2 s each.
func TestPevSeenPerParty(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("PH_FREQ_N"))
	t.Logf("PH_FREQ_N=%d parties (set it to measure; 300 takes several minutes)", n)
	if n <= 0 {
		return
	}
	partyGame(t)
	handsTestForce(t, 0)
	prevHist := partyHist
	t.Cleanup(func() { partyHist = prevHist })
	partyHist = nil
	type cnt struct{ fit, seen int }
	res := map[string]*cnt{"satan": {}, "god": {}, "conga": {}, "pogo": {}}
	r := rand.New(rand.NewSource(2026))
	var shown []int
	for i := range campaignLevels {
		if i < len(levelDefs) && !campaignRetired(i) {
			shown = append(shown, i)
		}
	}
	for k := 0; k < n; k++ {
		idx := shown[r.Intn(len(shown))]
		L := 300 + r.Float64()*180
		peLoadSeed = int64(k + 1)
		g := peLoad(t, idx, false)
		peLoadSeed = 0
		g.god = true
		handsRng = rand.New(rand.NewSource(int64(k)*31 + 7))
		g.handsReset()
		partyRng = rand.New(rand.NewSource(int64(k)*7919 + 13))
		g.pev.ready = false
		g.updatePlay(1.0 / 60) // partyReset: the real plan
		tr := partyTraitsOf(g.lvl.Def, idx)
		res["satan"].fit++
		res["god"].fit++
		for _, id := range []string{"conga", "pogo"} {
			if partyByID(id).Eligible(g, tr) {
				res[id].fit++
			}
		}
		pending := func() bool {
			for _, p := range g.pev.plan {
				if p.ev.ID == "conga" || p.ev.ID == "pogo" {
					return true
				}
			}
			return g.partyRunning("conga") != nil || g.partyRunning("pogo") != nil || handsPlan.satAt > 0 || handsPlan.godAt > 0 || g.handBusy()
		}
		for s := 0; g.time < L && g.mode == ModePlay && pending(); s++ {
			g.updatePlay(1.0 / 30)
		}
		if g.pev.ran["conga"] {
			res["conga"].seen++
		}
		if g.pev.ran["pogo"] {
			res["pogo"].seen++
		}
		if g.handSat {
			res["satan"].seen++
		}
		if g.handGod {
			res["god"].seen++
		}
	}
	t.Logf("%-6s %8s %8s %10s %12s %14s", "event", "parties", "seen", "per party", "1 in", "where it fits")
	for _, id := range []string{"satan", "god", "conga", "pogo"} {
		c := res[id]
		pp := float64(c.seen) / float64(n)
		fit := 0.0
		if c.fit > 0 {
			fit = float64(c.seen) / float64(c.fit)
		}
		one := "-"
		if pp > 0 {
			one = fmt.Sprintf("%.1f", 1/pp)
		}
		t.Logf("%-6s %8d %8d %10.3f %12s %8.3f (%d)", id, n, c.seen, pp, one, fit, c.fit)
	}
}
