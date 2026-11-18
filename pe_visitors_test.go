package main

import (
	"math/rand"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// VISITANTES SORPRESA (pe_visitors.go) and CUMPLEAÑOS INESPERADO (pe_cumple.go).
// ---------------------------------------------------------------------------

// visitStartGame: a party where the visit really starts, and g.total before it came in.
func visitStartGame(t *testing.T, id string, seed int64) (*Game, int) {
	t.Helper()
	probe := partyGame(t)
	var idxs []int
	for _, i := range peEligible(probe, "visita") {
		if visitEligible(id, partyTraitsOf(levelDefs[i], i)) {
			idxs = append(idxs, i)
		}
	}
	if len(idxs) == 0 {
		t.Fatalf("%s: no campaign level fits it", id)
	}
	for try := int64(0); try < 4; try++ {
		for _, idx := range idxs {
			peLoadSeed = seed + 6*try
			g := peLoad(t, idx, false)
			peLoadSeed = 0
			g.rng = rand.New(rand.NewSource((seed+6*try)*131 + int64(idx)))
			partyRng = rand.New(rand.NewSource((seed+6*try)*7919 + int64(idx)))
			tot0 := g.total
			peForce(g, "visita:"+strings.TrimPrefix(id, "visita_"))
			for s := 0; s < 30*40 && g.partyRunning("visita") == nil && len(g.pev.plan) > 0; s++ {
				peStep(g, 1.0/30, true)
			}
			if a := g.partyRunning("visita"); a != nil {
				if st, ok := a.D.(*visitState); ok && len(st.mem) > 0 && st.kind.id == id && g.pev.ran[id] {
					return g, tot0
				}
			}
		}
	}
	t.Fatalf("%s: it never started", id)
	return nil, 0
}

func TestPevVisitRegisteredAndSometimes(t *testing.T) {
	g := partyGame(t)
	list := partyList()
	for _, id := range []string{"visita", "cumple"} {
		e := partyByID(id)
		if e == nil {
			t.Fatalf("%s is not registered", id)
		}
		if !strings.Contains(list, id) {
			t.Errorf("%s is not in -pevents", id)
		}
		if e.Prob < 0.10 || e.Prob > 0.15 || e.DailyOK || e.Reactive || e.Minor || e.Cooldown > 0 {
			t.Errorf("%s: chance %.2f daily %v reactive %v minor %v cooldown %.0f: it must be a 'sometimes' thing", id, e.Prob, e.DailyOK, e.Reactive, e.Minor, e.Cooldown)
		}
		fit := len(peEligible(g, id))
		if fit == 0 {
			t.Errorf("%s fits %d of %d parties", id, fit, len(campaignLevels))
		}
		if id == "visita" && (!e.Big || e.Group != "visit") {
			t.Errorf("%s must be a Big event of the group visit", id)
		}
	}
	for _, id := range visitIDs {
		if _, ok := paperEventPools[id]; !ok {
			t.Errorf("%s has no news", id)
		}
		n := 0
		for i := range campaignLevels {
			if visitEligible(id, partyTraitsOf(levelDefs[i], i)) {
				n++
			}
		}
		if n == 0 {
			t.Errorf("%s fits no party", id)
		}
	}
	// the crew needs a dance floor; the surprise birthday also comes to the OKTOBERFEZT (icon "cake": the birthday party
	// that had its own cake left the campaign in v1.5.x)
	okto := false
	for i := range campaignLevels {
		if tr := partyTraitsOf(levelDefs[i], i); tr.icon == oktoIcon && partyByID("cumple").Eligible(g, tr) {
			okto = true
		}
		tr := partyTraitsOf(levelDefs[i], i)
		if visitEligible("visita_baile", tr) && !tr.dance {
			t.Errorf("level %d: a dance crew without a dance floor", i)
		}
		if levelDefs[i].Title == "FIESTA DE CUMPLEAÑOS" {
			t.Errorf("level %d: the birthday party is still in the campaign", i)
		}
	}
	if !okto {
		t.Error("the surprise birthday never comes to the OKTOBERFEZT")
	}
	// the texts: short, and in English
	for _, s := range pevTextES {
		if len(s) > 48 {
			t.Errorf("%q is longer than 48 bytes", s)
		}
		if _, ok := langDataEN[s]; !ok {
			t.Errorf("no English for %q", s)
		}
	}
}

// Each group comes in counted (g.total, BAJAS x/N), does its act, ends by itself and leaves nobody held; the visitors stay
// in the party as ordinary guests (alive, not gone, counted in aliveCount).
func TestPevVisitRunsCountsAndReleases(t *testing.T) {
	for _, id := range visitIDs {
		id := id
		t.Run(id, func(t *testing.T) {
			g, tot0 := visitStartGame(t, id, 1)
			st := g.partyRunning("visita").D.(*visitState)
			k := visitKinds[id]
			n := len(st.mem)
			if n < k.min || n > k.max {
				t.Fatalf("%d visitors, want %d-%d", n, k.min, k.max)
			}
			if g.total-tot0 != n {
				t.Errorf("g.total went up by %d for %d visitors", g.total-tot0, n)
			}
			members := append([]*pevMem{}, st.mem...)
			live0 := g.aliveCount()
			touched := map[*Guest]bool{}
			acted := false
			for s := 0; s < 30*200 && g.partyRunning("visita") != nil; s++ {
				peStep(g, 1.0/30, true)
				if s%10 == 0 {
					peDraw(g)
				}
				crowdTrack(g, "visita", touched)
				if a := g.partyRunning("visita"); a != nil && a.D.(*visitState).phase == vsAct {
					acted = true
				}
			}
			if g.partyRunning("visita") != nil {
				t.Fatal("it did not finish in 200 s")
			}
			if !acted {
				t.Error("they never reached their place")
			}
			if gu := peStale(g, touched); gu != nil {
				t.Errorf("a guest is still held at the end (state %d timer %.0f dur %.0f fun %d)", gu.state, gu.timer, gu.dur, gu.fun)
			}
			for _, m := range members {
				in := false
				for _, gu := range g.guests {
					if gu == m.gu {
						in = true
					}
				}
				if !in || m.gu.gone {
					t.Errorf("a visitor left the party (in %v gone %v)", in, m.gu.gone)
				}
				if m.gu.dur >= 9999 && m.gu.state != gDrink {
					t.Errorf("a visitor keeps the 'walk and stay' length")
				}
			}
			if g.aliveCount() > live0 || capBreaches != 0 {
				t.Errorf("alive %d -> %d, cap breaches %d", live0, g.aliveCount(), capBreaches)
			}
		})
	}
}

// The visitors are guests like any: a stab kills them (the player's kill, counted), the act ends and nobody stays held.
func TestPevVisitLeaderIsKillableAndTheActEnds(t *testing.T) {
	for _, id := range visitIDs {
		g, _ := visitStartGame(t, id, 2)
		st := g.partyRunning("visita").D.(*visitState)
		lead := st.mem[0].gu
		others := append([]*pevMem{}, st.mem[1:]...)
		tot, alive := g.total, g.aliveCount()
		g.credit = true
		g.killGuest(lead, true)
		g.credit = false
		touched := map[*Guest]bool{}
		for s := 0; s < 30*5; s++ {
			peStep(g, 1.0/30, true)
			crowdTrack(g, "visita", touched)
		}
		if !lead.dead {
			t.Fatalf("%s: the leader did not die", id)
		}
		if g.partyRunning("visita") != nil {
			t.Errorf("%s: the act goes on without its leader", id)
		}
		if g.total != tot || g.aliveCount() != alive-1 {
			t.Errorf("%s: total %d -> %d, alive %d -> %d", id, tot, g.total, alive, g.aliveCount())
		}
		for _, m := range others {
			touched[m.gu] = true
		}
		if gu := peStale(g, touched); gu != nil {
			t.Errorf("%s: a visitor is still held (state %d timer %.0f)", id, gu.state, gu.timer)
		}
	}
}

// No room in the party (full or closing): no visit, nobody added.
func TestPevVisitNeedsRoom(t *testing.T) {
	g := partyGame(t)
	idx := peEligible(g, "visita")[0]
	g = peLoad(t, idx, false)
	prev := g.total
	t.Cleanup(func() { g.total = prev })
	g.total = g.goalMax() // the kill target is full
	n, tot := len(g.guests), g.total
	a := &partyAct{ev: partyByID("visita"), t0: g.time}
	if visitStart(g, a, visitKinds["visita_boda"]) {
		t.Error("a wedding came into a full party")
	}
	if len(g.guests) != n || g.total != tot {
		t.Errorf("guests %d -> %d, total %d -> %d", n, len(g.guests), tot, g.total)
	}
}

// The wedding: three photos, the bouquet flies and somebody gets it.
func TestPevVisitWeddingBouquet(t *testing.T) {
	last := ""
	for seed := int64(1); seed <= 5; seed++ {
		g, _ := visitStartGame(t, "visita_boda", seed)
		st := g.partyRunning("visita").D.(*visitState)
		thrown, caught := false, false
		for s := 0; s < 30*120 && g.partyRunning("visita") != nil; s++ {
			peStep(g, 1.0/30, true)
			if s%10 == 0 {
				peDraw(g)
			}
			thrown = thrown || st.bqT0 > 0
			caught = caught || st.caught != nil
		}
		if thrown && caught && st.step >= 3 {
			return
		}
		last = "photos " + itoa(st.step)
		if !thrown {
			last += ", the bouquet was not thrown"
		} else if !caught {
			last += ", nobody got it"
		}
		t.Logf("party %d: %s", seed, last)
	}
	t.Error(last)
}

// The dance crew dances in step: the same move at the same beat; afterwards everybody has his own beat back.
func TestPevVisitCrewInStep(t *testing.T) {
	g, _ := visitStartGame(t, "visita_baile", 1)
	st := g.partyRunning("visita").D.(*visitState)
	offs := map[*Guest]float64{}
	for gu, o := range st.offs {
		offs[gu] = o
	}
	sync := false
	for s := 0; s < 30*120 && g.partyRunning("visita") != nil; s++ {
		peStep(g, 1.0/30, true)
		if st.step >= 2 && !sync {
			n, same := 0, true
			for _, m := range st.mem {
				if m.mine() && m.gu.state == gFun {
					n++
					if m.gu.dAnim != st.anim || m.gu.off != 0 {
						same = false
					}
				}
			}
			sync = n >= 3 && same
		}
	}
	if !sync {
		t.Error("the crew never danced in step")
	}
	for gu, o := range offs {
		if gu.off != o {
			t.Error("a dancer kept the crew's beat")
		}
	}
}

func TestPevVisitDoesNotMoveGameRng(t *testing.T) {
	for _, id := range []string{"visita", "cumple"} {
		g := peStart(t, id, false)
		g.rng = rand.New(rand.NewSource(99))
		for s := 0; s < 30*45; s++ {
			peStep(g, 1.0/30, false)
			if s%30 == 0 {
				peDraw(g)
			}
		}
		if got, want := g.rng.Int63(), rand.New(rand.NewSource(99)).Int63(); got != want {
			t.Errorf("%s moved g.rng", id)
		}
	}
}

// ---- the birthday ---------------------------------------------------------------------------------------------------

func bdayReset(t *testing.T) {
	prev := bdayBook
	t.Cleanup(func() { bdayBook = prev })
}

func TestPevCumpleSingsClapsAndCleans(t *testing.T) {
	bdayReset(t)
	peRetry(t, "cumple", false, func(g *Game) string {
		st := g.partyRunning("cumple").D.(*cumpleState)
		touched := map[*Guest]bool{st.honor.gu: true}
		sang, clapped := false, false
		for s := 0; s < 30*60 && g.partyRunning("cumple") != nil; s++ {
			peStep(g, 1.0/30, true)
			if s%10 == 0 {
				peDraw(g)
			}
			crowdTrack(g, "cumple", touched)
			sang = sang || st.phase == bdSing
			clapped = clapped || st.phase == bdClap
		}
		if g.partyRunning("cumple") != nil {
			return "it did not finish in 60 s"
		}
		if gu := peStale(g, touched); gu != nil {
			return "a guest is still held"
		}
		if !sang || !clapped || !st.blown || !bdayBook.done {
			return "it was cut before the end"
		}
		if len(touched) < 4 {
			return "fewer than three sang"
		}
		// the newspaper: his name, both languages
		b := g.paperBdayNow()
		if b.who.name == "" || b.killed {
			return "no birthday for the newspaper"
		}
		sp := paperSpecialBriefs(g.paperFactsNow())
		found := false
		for _, br := range sp {
			if br.head == paperBdayHead && strings.Contains(br.es, b.who.name) && strings.Contains(br.en, b.who.name) && !strings.ContainsAny(br.es+br.en, "{}") {
				found = true
			}
		}
		if !found {
			return "the newspaper does not tell the birthday"
		}
		if n := len(paperLevelBriefs(g.paperFactsNow())); n > paperLevelRoom { // (v1.6.1: the page asks for paperLevelRoom)
			return "more news of the party than the page asks for"
		}
		return ""
	})
}

// Killing the honoree (or the police coming) cuts the song at once and frees everybody; the paper only tells what happened.
func TestPevCumpleCutByDeathOrPolice(t *testing.T) {
	bdayReset(t)
	g := peStart(t, "cumple", false)
	st := g.partyRunning("cumple").D.(*cumpleState)
	h := st.honor.gu
	touched := map[*Guest]bool{h: true}
	crowdTrack(g, "cumple", touched)
	alive := g.aliveCount()
	g.credit = true
	g.killGuest(h, true)
	g.credit = false
	peStep(g, 1.0/30, true)
	if g.partyRunning("cumple") != nil {
		t.Fatal("the song goes on with the honoree dead")
	}
	if g.aliveCount() != alive-1 {
		t.Errorf("alive %d -> %d", alive, g.aliveCount())
	}
	for s := 0; s < 30*3; s++ {
		peStep(g, 1.0/30, true)
	}
	if gu := peStale(g, touched); gu != nil {
		t.Errorf("a guest is still held (state %d timer %.0f)", gu.state, gu.timer)
	}
	b := g.paperBdayNow()
	if bdayBook.who.name != "" && (!b.killed || b.who.name == "") {
		t.Errorf("the paper does not know the honoree died: %+v", b)
	}
	// the police
	g2 := peStart(t, "cumple", false)
	st2 := g2.partyRunning("cumple").D.(*cumpleState)
	touched2 := map[*Guest]bool{st2.honor.gu: true}
	crowdTrack(g2, "cumple", touched2)
	prevPol := g2.policeCalled
	t.Cleanup(func() { g2.policeCalled = prevPol })
	g2.policeCalled = true
	peStep(g2, 1.0/30, true)
	if g2.partyRunning("cumple") != nil {
		t.Error("they keep singing with the police there")
	}
	for s := 0; s < 30*3; s++ {
		peStep(g2, 1.0/30, true)
	}
	if gu := peStale(g2, touched2); gu != nil {
		t.Errorf("police: a guest is still held (state %d timer %.0f)", gu.state, gu.timer)
	}
	if b := g2.paperBdayNow(); b.who.name != "" {
		t.Errorf("a cut birthday reached the paper: %+v", b)
	}
}
