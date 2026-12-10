package game

import (
	"fmt"
	"testing"
)

func bonusGame(t *testing.T, idx int, two bool) *Game {
	t.Helper()
	g := supGame(t, two)
	g.loadLevel(idx)
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	return g
}

func wallyGame(t *testing.T, two bool, seed int64, kind int) *Game {
	t.Helper()
	oldS, oldK := wallySeedOverride, wallyKindOverride
	t.Cleanup(func() { wallySeedOverride, wallyKindOverride = oldS, oldK })
	wallySeedOverride, wallyKindOverride = seed, kind
	g := bonusGame(t, wallyIdx, two)
	if !g.wallyOn() {
		t.Fatal("WALLY did not start")
	}
	return g
}

// The registry: the three bonus parties are in the list, spread out, never next to a boss, the maze or each other, before the
// station; they do not count for the "all parties" trophies.
func TestBonusPartiesPlacedInList(t *testing.T) {
	_ = layerGame(t, false)
	bosses := map[string]bool{"ranch": true, "snow": true, "train": true, "festival": true, "station": true, mazeIcon: true}
	rows := campaignSlots()
	for s, i := range rows {
		ic := campaignLevels[i].icon
		if !isBonusIcon(ic) || ic == mazeIcon {
			continue
		}
		for _, d := range []int{-1, 1} {
			if s+d < 0 || s+d >= len(rows) {
				continue
			}
			nb := campaignLevels[rows[s+d]].icon
			if bosses[nb] || isBonusIcon(nb) {
				t.Errorf("%s (row %d) is next to %s", ic, s+1, nb)
			}
		}
		if s >= len(rows)-2 {
			t.Errorf("%s is among the last two rows", ic)
		}
	}
	if campaignLevels[wallyIdx].icon != wallyIcon || campaignLevels[royaleIdx].icon != royaleIcon || campaignLevels[huntedIdx].icon != huntedIcon || campaignLevels[huntedIdx+1].icon != "station" {
		t.Error("indices of the bonus parties moved")
	}
}

// Saves: a rev 8 save keeps its wins (the station moved 28 -> 31) and its open rows; a rev < 8 save runs through every step.
func TestMigrateRev9KeepsSaves(t *testing.T) {
	_ = layerGame(t, false)
	p := Progress{CampaignRev: 8, Unlocked: 26, Stats: map[string]int{"won_28": 3, "won_27": 2, "won_0": 1, "won_20": 4}}
	migrateProgressTo(&p, 9)
	if p.CampaignRev != 9 || p.Stats["won_31"] != 3 || p.Stats["won_28"] != 0 || p.Stats["won_27"] != 2 || p.Stats["won_0"] != 1 || p.Stats["won_20"] != 4 {
		t.Errorf("stats after rev 9: %v rev %d", p.Stats, p.CampaignRev)
	}
	if p.Unlocked != 29 {
		t.Errorf("everything open stays open: %d", p.Unlocked)
	}
	// rows 0..19 open (the AZOTEA is the last one): WALLY is before it, so it opens too
	q := Progress{CampaignRev: 8, Unlocked: 20, Stats: map[string]int{}}
	migrateProgressTo(&q, 9)
	if q.Unlocked != 21 {
		t.Errorf("20 open rows -> %d, want 21 (WALLY opens too)", q.Unlocked)
	}
	q2 := Progress{CampaignRev: 8, Unlocked: 10, Stats: map[string]int{}}
	migrateProgressTo(&q2, 9)
	if q2.Unlocked != 10 {
		t.Errorf("10 open rows -> %d, want 10", q2.Unlocked)
	}
	// a save that was at the very beginning does not change
	z := Progress{CampaignRev: 8, Unlocked: 3, Stats: map[string]int{}}
	migrateProgressTo(&z, 9)
	if z.Unlocked != 3 {
		t.Errorf("3 open rows -> %d", z.Unlocked)
	}
	// an old save (rev 7, the maze not there yet) goes through 8 and 9
	o := Progress{CampaignRev: 7, Unlocked: 26, Stats: map[string]int{"won_27": 1}}
	migrateProgressTo(&o, 9)
	if o.CampaignRev != 9 || o.Stats["won_31"] != 1 || o.Stats["won_27"] != 0 || o.Unlocked != 29 {
		t.Errorf("rev 7 save: %v unlocked %d rev %d", o.Stats, o.Unlocked, o.CampaignRev)
	}
	again := cloneProgress(o)
	migrateProgressTo(&again, 9)
	if fmt.Sprint(again.Stats) != fmt.Sprint(o.Stats) || again.Unlocked != o.Unlocked {
		t.Error("not idempotent")
	}
	// a never-migrated save (rev 0)
	r0 := Progress{Unlocked: 5, Stats: map[string]int{"won_0": 1}}
	migrateProgressTo(&r0, 9)
	if r0.CampaignRev != 9 || r0.Stats["won_0"] != 1 {
		t.Errorf("rev 0 save: %v", r0)
	}
	// the bonus parties are not counted for Veterano
	st := Progress{Stats: map[string]int{}}
	for _, i := range campaignSlots() {
		if !isBonusIdx(i) {
			st.Stats[fmt.Sprintf("won_%d", i)] = 1
		}
	}
	if levelRowsWon(&st, false) != 25 {
		t.Errorf("Veterano count %d, want 25", levelRowsWon(&st, false))
	}
}

// WALLY: one odd guest, exactly one detail different, everybody else the same; the others cannot die; killing him wins.
func TestWallyOddOneUniqueAndOthersImmune(t *testing.T) {
	kinds := map[int]bool{}
	specs := map[string]bool{}
	for _, two := range []bool{false, true} {
		for seed := int64(1); seed <= 12; seed++ {
			g := wallyGame(t, two, seed, 0)
			s := g.bonus
			if s.odd == nil {
				t.Fatal("no odd one")
			}
			kinds[s.oddKind] = true
			specs[fmt.Sprintf("%s/%v", s.base.Name, s.base.Shirt)] = true
			n := 0
			for _, gu := range g.guests {
				if gu.perf != "" || gu.py != nil {
					continue
				}
				n++
				if gu == s.odd {
					if d := wallySpecsDiffer(&s.base, gu.cs.Spec); d != 1 {
						t.Fatalf("seed %d: the odd one differs in %d details", seed, d)
					}
					continue
				}
				if gu.cs.Spec != s.guests0Spec(g) {
					t.Fatalf("seed %d: a guest is dressed differently", seed)
				}
			}
			limit := wallyCrowdMax(two) // v1.9.208: the user's exception to the cap (wally_crowd.go)
			if n < 40 || n > limit {
				t.Errorf("seed %d two %v: %d guests", seed, two, n)
			}
			// immunity
			for _, gu := range g.guests {
				if gu == s.odd || gu.perf != "" {
					continue
				}
				g.killGuest(gu, true)
				if gu.dead {
					t.Fatalf("seed %d: a ghost died", seed)
				}
			}
			if g.mode != ModePlay {
				t.Fatal("the party ended before the odd one died")
			}
			g.killGuest(s.odd, true)
			if !s.odd.dead {
				t.Fatal("the odd one did not die")
			}
			g.checkDone()
			if g.mode == ModePlay {
				t.Errorf("seed %d: killing the odd one did not win (mode %d)", seed, g.mode)
			}
		}
	}
	if len(kinds) != wallyKinds {
		t.Errorf("only %d kinds of detail in 24 loads: %v", len(kinds), kinds)
	}
	if len(specs) < 4 {
		t.Errorf("the base character does not vary: %d", len(specs))
	}
}

// guests0Spec: the spec shared by the normal guests (the first guest that is not the odd one).
func (s *bonusState) guests0Spec(g *Game) *CharSpec {
	for _, gu := range g.guests {
		if gu != s.odd && gu.perf == "" && gu.py == nil {
			return gu.cs.Spec
		}
	}
	return nil
}

// WALLY: a new character and a new detail every load.
func TestBonusLevelsAreTheRightOnes(t *testing.T) {
	_ = layerGame(t, false)
	for i, ic := range map[int]string{wallyIdx: wallyIcon, royaleIdx: royaleIcon, huntedIdx: huntedIcon, huntedIdx + 1: "station"} {
		if levelDefs[i].Icon != ic {
			t.Errorf("levelDefs[%d] is %q, want %q (%s)", i, levelDefs[i].Icon, ic, levelDefs[i].Title)
		}
	}
}

func TestWallyDiffersEveryLoad(t *testing.T) {
	seen := map[string]bool{}
	for seed := int64(1); seed <= 8; seed++ {
		g := wallyGame(t, false, seed, 0)
		seen[fmt.Sprintf("%v/%d", g.bonus.base.Shirt, g.bonus.oddKind)] = true
	}
	if len(seen) < 5 {
		t.Errorf("8 loads gave only %d different looks", len(seen))
	}
}

// WALLY: the hint after a minute.
func TestWallyHintAfterAMinute(t *testing.T) {
	g := wallyGame(t, false, 5, 1+wallyKindShoes)
	g.bonus.introT = 0
	g.dbg.immune = true
	for f := 0; f < 60*61; f++ {
		g.updatePlay(1.0 / 60)
	}
	if !g.bonus.hinted {
		t.Error("no hint after 61 s")
	}
}

// ALL AGAINST YOU: waves, caps, hearts, never stuck.
func TestHuntedWavesAndNeverStuck(t *testing.T) {
	seeds := 6
	if testing.Short() {
		seeds = 2
	}
	for sd := 0; sd < seeds; sd++ {
		g := bonusGame(t, huntedIdx, sd%2 == 1)
		if !g.huntedOn() {
			t.Fatal("ALL AGAINST YOU did not start")
		}
		g.bonus.introT = 0
		g.rng.Seed(int64(sd*31 + 7))
		g.dbg.immune = true
		s := g.bonus
		if g.lvl.Def.Police != "none" || len(g.lvl.Def.Guards) != 0 {
			t.Fatal("the party has police")
		}
		type rec struct {
			pos   Vec
			t     float64
			valid bool
		}
		recs := map[*chaseMem]*rec{}
		maxHunt := 0
		for f := 0; f < 60*100; f++ {
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				t.Fatalf("seed %d: left play at frame %d", sd, f)
			}
			maxHunt = maxI(maxHunt, s.crowd.hunting())
			if s.crowd.hunting() > g.huntChaseCap()+s.crowd.cfg.MaxStrike {
				t.Fatalf("seed %d: %d hunters, cap %d", sd, s.crowd.hunting(), g.huntChaseCap())
			}
			for _, m := range s.crowd.list {
				r := recs[m]
				if r == nil {
					r = &rec{}
					recs[m] = r
				}
				tg := m.tgt
				ok := m.st == chRun && !m.gu.out() && tg != nil && !tg.dead && dist(m.gu.pos, tg.pos) > s.crowd.cfg.Reach+8
				if ok && s.crowd.walkDist(g, tg, m.gu.pos) < 0 {
					ok = false
				}
				if !ok {
					r.valid = false
					continue
				}
				if !r.valid {
					*r = rec{m.gu.pos, 0, true}
					continue
				}
				r.t += 1.0 / 60
				if dist(m.gu.pos, r.pos) > 6 {
					r.pos, r.t = m.gu.pos, 0
				} else if r.t > 3 {
					t.Fatalf("seed %d: a hunter is stuck at %.0f,%.0f for 3 s", sd, m.gu.pos.X, m.gu.pos.Y)
				}
			}
		}
		if maxHunt < 2 {
			t.Errorf("seed %d: nobody hunted (max %d)", sd, maxHunt)
		}
		if !s.waveOn[huntWaves-1] {
			t.Errorf("seed %d: the last wave never came", sd)
		}
	}
}

// ALL AGAINST YOU: three hearts, the last one kills; killing everybody wins.
func TestHuntedHeartsAndWin(t *testing.T) {
	g := bonusGame(t, huntedIdx, false)
	g.dbg.immune, g.god, g.powerImmune = false, false, false
	s := g.bonus
	if s.hp[0] != 3 || huntHearts != 3 {
		t.Fatalf("hearts %d", s.hp[0])
	}
	for i := 0; i < 2; i++ {
		s.imm[0] = 0
		g.huntHit(g.p, Vec{g.p.pos.X + 10, g.p.pos.Y})
	}
	if s.hp[0] != 1 || g.p.dead {
		t.Errorf("hearts %d dead %v", s.hp[0], g.p.dead)
	}
	s.imm[0] = 0
	g.huntHit(g.p, Vec{g.p.pos.X + 10, g.p.pos.Y})
	if !g.p.dead {
		t.Error("the third blow did not kill")
	}
	g2 := bonusGame(t, huntedIdx, false)
	for _, gu := range g2.guests {
		if gu.perf == "" {
			g2.killGuest(gu, true)
		}
	}
	g2.checkDone()
	if g2.mode == ModePlay {
		t.Error("killing everybody did not win")
	}
}
