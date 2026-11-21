package game

import (
	"math"
	"testing"
	"time"
)

// v1.7.0 fixes of the BANCO (user 2026-11-17): the sign reads BANCO / BANK, arches in both doors of the vault, the
// gold of the vault pays but sends the guards, the guests spread over the whole map, the clock tells the real time.

// The sign of the facade: every letter of the word has its 5x5 glyph and is painted (it read "A CO": no B, no N).
func TestBankSignReadable(t *testing.T) {
	for _, c := range []struct{ lang, word string }{{"es", "BANCO"}, {"en", "BANK"}} {
		b := bankBackdrop(c.lang)
		const k = 3
		x0 := bkBackW/2 - (comTextW(c.word, k)+40)/2 + 20 // where bankBackdrop starts the word
		for i, r := range c.word {
			gl, ok := comGlyphs[r]
			if !ok {
				t.Fatalf("%s: no glyph for %q", c.lang, r)
			}
			want, got := 0, 0
			for gy := 0; gy < 5; gy++ {
				for gx := 0; gx < 5; gx++ {
					px, py := x0+i*6*k+gx*k+1, 52+gy*k+1
					o := (py*b.w + px) * 4
					ink := b.p[o] == bkGoldL.R && b.p[o+1] == bkGoldL.G && b.p[o+2] == bkGoldL.B
					if gl[gy][gx] == '#' {
						want++
						if ink {
							got++
						}
					} else if ink {
						t.Errorf("%s: letter %q has ink outside its glyph at %d,%d", c.lang, r, gx, gy)
					}
				}
			}
			if want < 9 || got != want {
				t.Errorf("%s: letter %q painted %d of %d cells", c.lang, r, got, want)
			}
		}
	}
}

// The vault has two doors (C from the hall, the inner one from the security room) and both have arches that beep.
func TestBankVaultArchesBothDoors(t *testing.T) {
	killTargetLevels(t)
	prev, pb := bankSeed, mdBeepP
	t.Cleanup(func() { bankSeed, mdBeepP = prev, pb })
	bankSeed, mdBeepP = 5, 1
	g := playGame(t, campaignIdx("neon"), 5)
	run := g.mdActive()
	if run == nil {
		t.Fatal("no arches in the bank")
	}
	doors := map[Rect]bool{}
	for _, dr := range run.extra {
		doors[dr] = true
	}
	for _, gate := range []Rect{bankGate(bankDoorC, bankDivY, 10), bankInnerGate()} {
		if !doors[gate] {
			t.Fatalf("the vault door %v has no arches (%v)", gate, run.extra)
		}
		// one side of the gate is the vault, the other is not
		c := gate.Center()
		a, b := Vec{c.X, c.Y - 14}, Vec{c.X, c.Y + 14}
		if mdVert(gate) {
			a, b = Vec{c.X - 14, c.Y}, Vec{c.X + 14, c.Y}
		}
		if bankVault.Has(a.X, a.Y) == bankVault.Has(b.X, b.Y) {
			t.Errorf("the gate %v is not a door of the vault", gate)
		}
		if !bankReach(g.lvl, g.lvl.Def.Start, a) || !bankReach(g.lvl, g.lvl.Def.Start, b) {
			t.Errorf("the gate %v cannot be walked through", gate)
		}
		// a player walking through beeps (cooldown out of the way)
		before := run.trips
		run.coolUntil = 0
		g.time += 100
		g.p.pos = a
		g.updateMetalDet(0.02)
		g.p.pos = b
		g.updateMetalDet(0.02)
		if run.trips != before+1 {
			t.Errorf("crossing the gate %v did not beep (%d -> %d)", gate, before, run.trips)
		}
	}
	// the inner arch is drawn along the vertical wall, not across it
	if !mdVert(bankInnerGate()) || mdVert(bankGate(bankDoorC, bankDivY, 10)) {
		t.Error("the inner door must be the vertical one")
	}
	g.p.pos = g.lvl.Def.Start
}

// Taking the gold of the vault: the points at once, the stack goes, and the nearest guards come for the thief.
func TestBankGoldSendsTheGuards(t *testing.T) {
	killTargetLevels(t)
	prev := bankSeed
	t.Cleanup(func() { bankSeed = prev })
	bankSeed = 7
	g := playGame(t, campaignIdx("neon"), 7)
	var gold []*Prop
	for _, pr := range g.lvl.Props {
		if pr.Name == "bank_gold" {
			gold = append(gold, pr)
		}
	}
	if len(gold) != 2 {
		t.Fatalf("%d stacks of gold, want 2", len(gold))
	}
	for _, pr := range gold {
		if !bankVault.Has(pr.X, pr.Y) || pr.K.Item != "bankgold" {
			t.Fatalf("gold at %.0f,%.0f item %q", pr.X, pr.Y, pr.K.Item)
		}
		if !bankReach(g.lvl, g.lvl.Def.Start, Vec{pr.X, pr.Y + 4}) {
			t.Errorf("the gold at %.0f,%.0f cannot be reached", pr.X, pr.Y)
		}
	}
	for _, gd := range g.guards {
		gd.state, gd.icon = gdWait, ""
	}
	pr := gold[0]
	g.p.pos = g.lvl.NearestFree(Vec{pr.X, pr.Y + 6})
	if lab, _ := g.useLabel(pr); lab != "Coger el oro" {
		t.Errorf("label %q", lab)
	}
	pts := g.points
	if !g.pickupInteract(g.p) {
		t.Fatal("the gold could not be taken")
	}
	if g.points-pts != bankGoldPts || !pr.gone {
		t.Errorf("points +%d (want %d), gone %v", g.points-pts, bankGoldPts, pr.gone)
	}
	chase, look := 0, 0
	for _, gd := range g.guards {
		switch gd.state {
		case gdReact, gdChase:
			chase++
			if dist(gd.lastSeen, g.p.pos) > 1 {
				t.Errorf("a chaser looks for the thief at %v, not %v", gd.lastSeen, g.p.pos)
			}
		case gdInvestigate:
			look++
		}
	}
	if chase < 2 {
		t.Errorf("%d guards go for the thief (and %d come to look), want at least 2", chase, look)
	}
	// a few seconds later the chasers are on their way to the thief
	near0 := nearestGuard(g, g.p.pos)
	for i := 0; i < 90; i++ {
		g.time += 1.0 / 60
		g.updatePlay(1.0 / 60)
	}
	if near1 := nearestGuard(g, g.p.pos); near1 >= near0 && near1 > 20 {
		t.Errorf("the guards did not come closer (%.0f -> %.0f)", near0, near1)
	}
	// the other stack pays again; the objective (the VIPs) does not move
	if g.objProgress() != 0 && g.obj != nil {
		t.Errorf("the gold moved the objective: %d", g.objProgress())
	}
	g.p.pos = g.lvl.Def.Start
}

func nearestGuard(g *Game, at Vec) float64 {
	best := math.Inf(1)
	for _, gd := range g.guards {
		if !gd.dead && gd.vip == 0 {
			best = math.Min(best, dist(gd.pos, at))
		}
	}
	return best
}

// The guests spread over the bank: no quadrant of the map holds most of them, the top-left corner (where everybody
// was: the offices with the only drink and the toilets) is no longer the crowd, and no small area holds a big share of
// the guests who are not dancing (the dance floor of the DJ is bottom-left: a full dance floor is the party, not a jam).
// Before the fix: top-left 34-39 %, the offices alone 19-22 %, the right half 15 %.
func TestBankGuestsSpread(t *testing.T) {
	var all, allND [4]int
	tot, totND := 0, 0
	for _, seed := range []int64{1, 2, 3, 4} {
		g := sp1Party(t, "neon", seed)
		if g.lvl.Def.Title != bankTitle || len(g.bankVIPs()) != bankVIPN {
			t.Fatalf("seed %d: the party is %q, not the bank", seed, g.lvl.Def.Title)
		}
		g.god = true
		var q, qd [4]int
		cells := map[[2]int]int{} // the guests NOT dancing (a full dance floor is the party, not a jam)
		n, nd := 0, 0
		for f := 0; f < 60*90; f++ {
			g.time += 1.0 / 60
			g.updatePlay(1.0 / 60)
			if f%60 != 0 || f < 600 {
				continue
			}
			for _, gu := range g.guests {
				if gu.out() || gu.perf != "" {
					continue
				}
				i := 0
				if gu.pos.X >= 480 {
					i++
				}
				if gu.pos.Y >= 270 {
					i += 2
				}
				q[i]++
				n++
				if gu.state != gDance {
					cells[[2]int{int(gu.pos.X) / 160, int(gu.pos.Y) / 90}]++
					qd[i]++
					nd++
				}
			}
		}
		if n == 0 {
			t.Fatalf("seed %d: no guests", seed)
		}
		for i, c := range q {
			all[i] += c
			allND[i] += qd[i]
			if f := float64(c) / float64(n); f > 0.68 {
				t.Errorf("seed %d: quadrant %d holds %.0f%% of the guests %v", seed, i, f*100, q)
			}
		}
		for c, v := range cells {
			// measured 2026-11-18 over 40 runs (the dice of the party are not all pinned): the fullest 160x90 area holds
			// 18-26% of one seed's idle guests; 0.25 failed 1 run in 15, 0.30 is still far from a jam
			if f := float64(v) / float64(nd); f > 0.30 {
				t.Errorf("seed %d: the area %v holds %.0f%% of the guests", seed, c, f*100)
			}
		}
		tot += n
		totND += nd
		t.Logf("seed %d: TL TR BL BR %v", seed, q)
	}
	for i, c := range all {
		if f := float64(c) / float64(tot); f > 0.58 {
			t.Errorf("all seeds: quadrant %d holds %.0f%% %v", i, f*100, all)
		}
		// measured over 40 runs: the bottom-right quadrant holds 0.35-0.51 (mean 0.42, the hall is in the lower half),
		// 0.45 failed 2 runs in 15 and 0.50 once in 100 (0.51); 0.54 still catches a pile-up (the old one was 0.58+)
		if f := float64(allND[i]) / float64(totND); f > 0.54 {
			t.Errorf("all seeds: quadrant %d holds %.0f%% of the guests not dancing %v", i, f*100, allND)
		}
		if i == len(all)-1 {
			t.Logf("all seeds: TL TR BL BR %.2f %.2f %.2f %.2f; not dancing %.2f %.2f %.2f %.2f", float64(all[0])/float64(tot), float64(all[1])/float64(tot), float64(all[2])/float64(tot), float64(all[3])/float64(tot),
				float64(allND[0])/float64(totND), float64(allND[1])/float64(totND), float64(allND[2])/float64(totND), float64(allND[3])/float64(totND))
		}
	}
	if f := float64(all[0]) / float64(tot); f > 0.25 {
		t.Errorf("the top-left corner still holds %.0f%% of the guests", f*100)
	}
	if f := float64(all[1]+all[3]) / float64(tot); f < 0.30 {
		t.Errorf("the right half holds only %.0f%% of the guests", f*100)
	}
}

// The clock of the facade tells the real time: hands from time.Now (bankNow), none painted in the backdrop.
func TestBankClockRealTime(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 11, 17, h, m, 0, 0, time.Local) }
	near := func(a, b float64) bool {
		d := math.Mod(math.Abs(a-b), 2*math.Pi)
		return d < 1e-9 || 2*math.Pi-d < 1e-9
	}
	for _, c := range []struct {
		h, m   int
		hr, mn float64
	}{{3, 0, math.Pi / 2, 0}, {15, 0, math.Pi / 2, 0}, {6, 30, math.Pi + math.Pi/12, math.Pi}, {12, 45, math.Pi / 8, 1.5 * math.Pi}} {
		h, m := bankClockAngles(at(c.h, c.m))
		if !near(h, c.hr) || !near(m, c.mn) {
			t.Errorf("%02d:%02d -> hour %.3f minute %.3f, want %.3f %.3f", c.h, c.m, h, m, c.hr, c.mn)
		}
	}
	// at 3:00 the minute hand points up and the hour hand to the right
	if tip := bankHandTip(math.Pi/2, 10); math.Abs(tip.X-10) > 1e-9 || math.Abs(tip.Y) > 1e-9 {
		t.Errorf("hand tip at 3 o'clock %v", tip)
	}
	// the default is the computer's clock
	now := time.Now()
	h0, m0 := bankClockAngles(now)
	h1, m1 := bankClockAngles(bankNow())
	if math.Abs(h0-h1) > 0.01 || math.Abs(m0-m1) > 0.01 && math.Abs(m0-m1) < 2*math.Pi-0.01 {
		t.Error("the clock does not follow time.Now")
	}
	// no hands painted in the backdrop: the dial around the centre is clean marble
	b := bankBackdrop("es")
	cx := bkBackW / 2
	for _, p := range [][2]int{{cx, 16}, {cx, 20}, {cx + 5, 24}, {cx + 7, 24}} {
		o := (p[1]*b.w + p[0]) * 4
		if b.p[o] == bkInk.R && b.p[o+1] == bkInk.G && b.p[o+2] == bkInk.B {
			t.Errorf("a painted hand at %v", p)
		}
	}
	if bankClock.c.X != bankX0+float64(cx) || bankClock.c.Y != 24 {
		t.Errorf("clock centre %v", bankClock.c)
	}
}
