package main

import (
	"math"
	"math/rand"
	"os"
	"strings"
	"testing"
)

// duelForceT: duels at 3 s of every party of this test (no dice), the plan of the earlier party forgotten.
func duelForceT(t *testing.T) {
	t.Helper()
	pf, pb := duelForce, duelBook
	t.Cleanup(func() { duelForce, duelBook = pf, pb })
	duelForce, duelBook = 1, duelPlan{}
}

// duelLevels: campaign parties with a dance floor or room to roam (where the duel can find its ring).
func duelLevels(g *Game) []int {
	var out []int
	for i := range campaignLevels {
		if i >= len(levelDefs) || campaignRetired(i) {
			continue
		}
		if tr := partyTraitsOf(levelDefs[i], i); (tr.dance || tr.roam) && tr.guests >= 20 {
			out = append(out, i)
		}
	}
	return out
}

// duelStartIn: party idx (seeded), guests walking 2 s, then frames until the duel starts (nil = it never did in 40 s).
func duelStartIn(t *testing.T, idx int, two bool, seed int64) (*Game, *duelState) {
	t.Helper()
	peLoadSeed = seed
	g := peLoad(t, idx, two)
	peLoadSeed = 0
	g.rng = rand.New(rand.NewSource(seed*131 + int64(idx)))
	duelRng = rand.New(rand.NewSource(seed*7919 + int64(idx)))
	duelBook = duelPlan{}
	for s := 0; s < 30*40; s++ {
		peStep(g, 1.0/30, true)
		if a := g.partyRunning("duelo"); a != nil {
			return g, a.D.(*duelState)
		}
	}
	return g, nil
}

// duelRunToEnd: frames until the duel is over (or 60 s); the guests it took are noted in touched.
func duelRunToEnd(g *Game, s *duelState, touched map[*Guest]bool, each func()) {
	for i := 0; i < 30*60 && g.partyRunning("duelo") != nil; i++ {
		peStep(g, 1.0/30, true)
		if i%15 == 0 {
			peDraw(g)
		}
		peTrack(g, touched)
		if each != nil {
			each()
		}
	}
}

// The duel is not a planned party event: it never enters partyPlan (so it adds nothing to the mean of
// TestPartyEventsFrequencyPerParty), and its own dice give a duel in ~1 party in 4-6, at most two.
func TestDuelOutsideMeanAndFrequency(t *testing.T) {
	g := partyGame(t)
	e := partyByID("duelo")
	if e == nil || !e.Reactive || e.DailyOK || !e.Big || e.Group != "dance" {
		t.Fatal("duelo: bad registration")
	}
	r := rand.New(rand.NewSource(9))
	for k := 0; k < 3000; k++ {
		idx := r.Intn(len(campaignLevels))
		for _, p := range partyPlan(r, g, partyTraitsOf(levelDefs[idx], idx), nil, false) {
			if p.ev.ID == "duelo" {
				t.Fatal("the duel was planned by partyPlan")
			}
		}
	}
	mean, _, _ := peFreqSim(g, rand.New(rand.NewSource(4242)), 4000)
	if mean > 4.5 {
		t.Errorf("party events per party %.2f", mean)
	}
	n, with, two := 20000, 0, 0
	for k := 0; k < n; k++ {
		a, b := duelRoll(rand.New(rand.NewSource(int64(k) + 1)))
		if a > 0 {
			with++
			if a < duelAtMin || a > duelAtMax {
				t.Fatalf("duel at %.0f s", a)
			}
		}
		if b > 0 {
			two++
			if a == 0 || b <= a+60 {
				t.Fatalf("second duel at %.0f after %.0f", b, a)
			}
		}
	}
	f := float64(with) / float64(n)
	t.Logf("party events per party (mean of the frame) %.2f; parties that roll a duel %.1f %% (1 in %.1f), with two %.1f %%",
		mean, f*100, 1/f, 100*float64(two)/float64(n))
	if f < 1.0/6.5 || f > 1.0/3.5 {
		t.Errorf("duels in %.1f %% of the parties, want ~1 in 4-6", f*100)
	}
}

// The duel really starts in several parties and seeds: a ring of 6-10 all around the two (a real circle), two rounds or
// three of different dances, then the loser dies like any death of an event (a body, not the player's kill, no stars)
// and the winner lives; g.total does not change and nobody stays held. 1 and 2 players.
func TestDuelRingAndLoserDies(t *testing.T) {
	g0 := partyGame(t)
	duelForceT(t)
	lv := duelLevels(g0)
	if len(lv) < 6 {
		t.Fatalf("only %d parties fit", len(lv))
	}
	ok, tried := 0, 0
	for k, idx := range []int{lv[0], lv[len(lv)/3], lv[len(lv)/2], lv[2*len(lv)/3], lv[len(lv)-1]} {
		for seed := int64(1); seed <= 3; seed++ {
			tried++
			g, s := duelStartIn(t, idx, k == 2, seed)
			if s == nil {
				t.Logf("party %d seed %d: no duel", idx, seed)
				continue
			}
			total, kills, bodies := g.total, g.kills, len(g.bodies)
			if s.rounds < 2 || s.rounds > 3 {
				t.Fatalf("%d rounds", s.rounds)
			}
			for i := 0; i < s.rounds; i++ {
				if s.animA[i] == s.animB[i] || i > 0 && (s.animA[i] == s.animA[i-1] || s.animB[i] == s.animB[i-1]) {
					t.Fatalf("round %d: same dance (%d %d)", i, s.animA[i], s.animB[i])
				}
				if s.roundLen[i] < 3 || s.roundLen[i] > 4 {
					t.Fatalf("round of %.1f s", s.roundLen[i])
				}
			}
			n := len(s.ring)
			if n < duelRingMin || n > duelRingMax {
				t.Fatalf("a ring of %d", n)
			}
			if gap := duelRingGap(s); gap > duelRingGapMax {
				t.Errorf("party %d: the ring is not a circle (gap %.2f rad)", idx, gap)
			}
			for _, m := range s.ring {
				d := math.Hypot(m.pt.X-s.center.X, (m.pt.Y-s.center.Y)/0.8)
				if d < duelRingR0*0.65 || d > duelRingR1+6 {
					t.Errorf("a ring spot %.0f px from the centre", d)
				}
			}
			a, b := s.a.gu, s.b.gu
			for _, gu := range []*Guest{a, b} {
				if gu.name != "" || gu.perf != "" || gu.vipCard || gu.quirk != "" || g.personaOf(gu) != psUndecided {
					t.Fatal("a duelist who is not an ordinary guest")
				}
			}
			touched := map[*Guest]bool{}
			sawDance, maxRing := false, 0
			duelRunToEnd(g, s, touched, func() {
				if s.phase == dlRound {
					if a.state != gFun || b.state != gFun || a.dAnim == b.dAnim || a.dAnim == AnimIdle {
						t.Errorf("round %d: anims %d %d states %d %d", s.round, a.dAnim, b.dAnim, a.state, b.state)
					}
					sawDance = true
					arrived := 0
					for _, m := range s.ring {
						if dist(m.gu.pos, m.pt) < 5 {
							arrived++
						}
					}
					maxRing = maxI(maxRing, arrived)
				}
			})
			if s.cut {
				t.Logf("party %d seed %d: cut (something of the party)", idx, seed)
				if g.total != total {
					t.Fatal("g.total changed")
				}
				continue
			}
			if g.partyRunning("duelo") != nil {
				t.Fatalf("party %d: it never ended", idx)
			}
			if !sawDance || maxRing < duelRingMin-2 { // one or two of the ring may be taken by the party itself on the way
				t.Errorf("party %d: danced %v, ring in place %d", idx, sawDance, maxRing)
			}
			lose, win := b, a
			if s.winner == 1 {
				lose, win = a, b
			}
			if !lose.dead || win.dead || s.killed != lose {
				t.Fatalf("party %d: loser dead %v, winner dead %v", idx, lose.dead, win.dead)
			}
			if len(g.bodies) < bodies+1 {
				t.Fatal("no body")
			}
			var body *Body
			for _, bd := range g.bodies[bodies:] {
				if dist(bd.pos, lose.pos) < 1 {
					body = bd
				}
			}
			if body == nil || body.byPlayer {
				t.Fatal("the loser's body is missing or the player's")
			}
			if g.total != total || g.kills != kills || g.stars != 0 {
				t.Fatalf("total %d->%d kills %d->%d stars %d", total, g.total, kills, g.kills, g.stars)
			}
			if gu := peStale(g, touched); gu != nil {
				t.Fatal("a guest is still held after the duel")
			}
			if g.paperDuelNow()[1].name == "" && rivalPerson(lose).name != "" && rivalPerson(win).name != "" {
				t.Error("the newspaper does not know the duel")
			}
			ok++
		}
	}
	t.Logf("duels to the end %d of %d parties", ok, tried)
	if ok < 5 {
		t.Errorf("only %d duels ended with a death in %d parties", ok, tried)
	}
}

// duelRingGap: the widest empty angle of the ring around the centre.
func duelRingGap(s *duelState) float64 {
	var angs []float64
	for _, m := range s.ring {
		angs = append(angs, math.Atan2((m.pt.Y-s.center.Y)/0.8, m.pt.X-s.center.X))
	}
	if len(angs) < 2 {
		return 2 * math.Pi
	}
	for i := 1; i < len(angs); i++ {
		for j := i; j > 0 && angs[j] < angs[j-1]; j-- {
			angs[j], angs[j-1] = angs[j-1], angs[j]
		}
	}
	best := angs[0] + 2*math.Pi - angs[len(angs)-1]
	for i := 1; i < len(angs); i++ {
		best = math.Max(best, angs[i]-angs[i-1])
	}
	return best
}

// The clean cut: the player kills a duelist, the police are called, or a watcher dies: it stops at once, nobody else
// dies, everybody is let go.
func TestDuelCleanCut(t *testing.T) {
	g0 := partyGame(t)
	duelForceT(t)
	lv := duelLevels(g0)
	for _, how := range []string{"duelist", "police", "watcher"} {
		done := false
		for _, idx := range []int{lv[0], lv[len(lv)/2], lv[len(lv)-1]} {
			for seed := int64(1); seed <= 3 && !done; seed++ {
				g, s := duelStartIn(t, idx, false, seed)
				if s == nil {
					continue
				}
				for i := 0; i < 30*30 && s.phase != dlRound && g.partyRunning("duelo") != nil; i++ {
					peStep(g, 1.0/30, true)
				}
				if s.phase != dlRound {
					continue
				}
				total := g.total
				touched := map[*Guest]bool{}
				peTrack(g, touched)
				dead := map[*Guest]bool{}
				for _, gu := range g.guests {
					if gu.dead {
						dead[gu] = true
					}
				}
				var victim *Guest
				switch how {
				case "duelist":
					victim = s.b.gu
					g.killGuest(victim, true)
				case "police":
					g.policeCalled = true
				case "watcher":
					victim = s.ring[0].gu
					peleaKill(g, victim)
				}
				peStep(g, 1.0/30, true)
				if g.partyRunning("duelo") != nil || !s.cut {
					t.Fatalf("%s: it did not stop", how)
				}
				for i := 0; i < 30*3; i++ {
					peStep(g, 1.0/30, true)
				}
				for _, gu := range g.guests {
					if gu.dead && !dead[gu] && gu != victim {
						t.Fatalf("%s: somebody else died", how)
					}
				}
				if gu := peStale(g, touched); gu != nil {
					t.Fatalf("%s: a guest is still held", how)
				}
				if g.total != total {
					t.Fatalf("%s: g.total changed", how)
				}
				if g.paperDuelNow()[0].name != "" {
					t.Fatalf("%s: a cut duel in the newspaper", how)
				}
				done = true
			}
		}
		if !done {
			t.Errorf("%s: no duel reached its rounds", how)
		}
	}
}

// Texts: every line in ES and EN, at most 48 bytes; the news names the two in both languages.
func TestDuelTextsAndPaper(t *testing.T) {
	for _, l := range [][]string{duelDareTx, duelAcceptTx, duelCrowdTx, duelWinTx, duelLoseTx} {
		if len(l) < 3 {
			t.Fatal("too few variants")
		}
		for _, s := range l {
			en, ok := langDataEN[s]
			if len(s) > 48 || !ok || en == "" || len(en) > 48 {
				t.Errorf("%q: %d bytes, en %q", s, len(s), en)
			}
		}
	}
	if paperBriefHeads[paperDuelHead] == "" || langDataEN[paperDuelHead] == "" {
		t.Error("no English head")
	}
	f := paperFacts{duel: [2]ptPerson{{name: "Marta"}, {name: "Pepe"}}}
	for seed := int64(0); seed < 8; seed++ {
		f.seed = seed
		bs := paperDuelBriefs(f)
		if len(bs) != 1 {
			t.Fatal("no brief")
		}
		for _, s := range []string{bs[0].es, bs[0].en} {
			if !strings.Contains(s, "Marta") || !strings.Contains(s, "Pepe") || strings.ContainsAny(s, "{}") {
				t.Errorf("brief %q", s)
			}
		}
	}
	if len(paperDuelBriefs(paperFacts{})) != 0 {
		t.Error("a brief without a duel")
	}
}

// Measure (opt-in, DUEL_MEASURE=1, ~2 min): in how many real parties a duel that is due finds its room and people, over
// 200+ seeds of random campaign parties (guests walking 20 s first); the share seen is that times the dice of duelRoll.
func TestDuelMeasureSeeds(t *testing.T) {
	if os.Getenv("DUEL_MEASURE") == "" {
		t.Skip("measurement only: DUEL_MEASURE=1")
	}
	g0 := partyGame(t)
	pf, pb := duelForce, duelBook
	t.Cleanup(func() { duelForce, duelBook = pf, pb })
	lv := duelLevels(g0)
	n, started, died := 0, 0, 0
	for seed := int64(1); seed <= 210; seed++ {
		idx := lv[int(seed*7)%len(lv)]
		duelForce, duelBook = -1, duelPlan{}
		peLoadSeed = seed
		g := peLoad(t, idx, seed%5 == 0)
		peLoadSeed = 0
		g.rng = rand.New(rand.NewSource(seed*131 + int64(idx)))
		duelRng = rand.New(rand.NewSource(seed * 7919))
		for s := 0; s < 30*20; s++ {
			peStep(g, 1.0/30, true)
		}
		duelForce, duelBook = 1, duelPlan{}
		n++
		var s *duelState
		for i := 0; i < 30*60 && s == nil; i++ {
			peStep(g, 1.0/30, true)
			if a := g.partyRunning("duelo"); a != nil {
				s = a.D.(*duelState)
			}
		}
		if s == nil {
			continue
		}
		started++
		duelRunToEnd(g, s, map[*Guest]bool{}, nil)
		if s.killed != nil {
			died++
		}
	}
	roll, two := 0, 0
	for k := 0; k < 20000; k++ {
		a, b := duelRoll(rand.New(rand.NewSource(int64(k) + 1)))
		if a > 0 {
			roll++
		}
		if b > 0 {
			two++
		}
	}
	pr := float64(roll) / 20000
	ps := float64(started) / float64(n)
	t.Logf("%d parties: a due duel started in %d (%.0f %%), ended with a death in %d; dice %.1f %% -> duel seen in ~%.1f %% of the parties (1 in %.1f)",
		n, started, 100*ps, died, 100*pr, 100*pr*ps, 1/(pr*ps))
}
