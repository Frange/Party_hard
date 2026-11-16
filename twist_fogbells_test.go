package main

import (
	"math"
	"math/rand"
	"testing"
)

// fbGame: the shared headless game with the twist globals (twist.go) restored at the end.
func fbGame(t *testing.T) *Game {
	t.Helper()
	g := partyGame(t)
	prev := [...]any{twistForce, twistRng, twistSeed}
	t.Cleanup(func() {
		twistForce, twistRng, twistSeed = prev[0].(string), prev[1].(*rand.Rand), prev[2].(int64)
		twistCur = twistRun{}
		twistIceReset()
	})
	twistRng, twistSeed = nil, 5151
	return g
}

// fbLoad: party idx with the twist id forced (as -twist id -level idx+1 does).
func fbLoad(t *testing.T, g *Game, idx int, id string) {
	t.Helper()
	if idx < 0 {
		t.Fatal("no such party")
	}
	twistForce = id
	g.loadLevel(idx)
	twistForce = ""
}

// fbRun: the twist alone for secs seconds of play.
func fbRun(g *Game, secs float64) {
	const dt = 1.0 / 60
	for i := 0; i < int(secs*60); i++ {
		g.time += dt
		g.twistTick(dt)
	}
}

// the fog only in the graveyard, the bells only in PARÍS, ALCALÁ and GUADALAJARA (never BARCELONA)
func TestTwistFogBellsOnlyInTheirLevels(t *testing.T) {
	_ = layerGame(t, false) // levelDefs complete
	bells := map[string]bool{"eiffel": true, "alcala": true, "guadalajara": true}
	for i, e := range campaignLevels {
		d := levelDefs[i]
		got := ""
		if td := twistFor(d); td != nil {
			got = td.id
		}
		if (got == "fog") != gyLevel(d) {
			t.Errorf("party %d (%s): twist %q, the fog belongs to the graveyard only", i+1, d.Title, got)
		}
		if (got == "bells") != bells[e.icon] {
			t.Errorf("party %d (%s): twist %q, the bells belong to PARÍS, ALCALÁ and GUADALAJARA", i+1, d.Title, got)
		}
	}
	if d := levelDefs[campaignIdx("ranch")]; twistFor(d) != nil && twistFor(d).id == "bells" {
		t.Error("BARCELONA has no bells")
	}
	if fogChance <= 0.3 || fogChance >= 0.9 || bellsChance <= 0.3 || bellsChance >= 0.9 {
		t.Errorf("they must come sometimes, not always nor never: fog %.2f, bells %.2f", fogChance, bellsChance)
	}
}

// a free point of the level at d px from p in a straight line of sight
func fbSightPair(g *Game, d float64) (Vec, Vec, Dir, bool) {
	for y := 160.0; y < g.lvl.Def.H-40; y += 12 {
		for x := 40.0; x < g.lvl.Def.W-40-d; x += 12 {
			a, b := Vec{x, y}, Vec{x + d, y}
			if twistFree(g.lvl, a) && twistFree(g.lvl, b) && g.lvl.LOS(a, b) {
				return a, b, DirRight, true
			}
		}
	}
	return Vec{}, Vec{}, DirRight, false
}

// -twist fog: a bank comes for real in the graveyard; guests, guards and police see only fogSightR while it is thick,
// the usual range before and after; nobody is added and nothing is left behind.
func TestTwistFogCutsEverybodysSightAndRestores(t *testing.T) {
	g := fbGame(t)
	fbLoad(t, g, campaignIdx("grave"), "fog")
	if g.twistID() != "fog" {
		t.Fatalf("the forced fog did not start in the graveyard: %q", g.twistID())
	}
	f := g.twistNow().(*twistFog)
	total, guests := g.total, len(g.guests)
	from, to, dir, ok := fbSightPair(g, 110)
	if !ok {
		t.Fatal("no clear line of 110 px in the graveyard")
	}
	g.visK, g.blk = 1, blackoutState{}
	if !g.sees(from, dir, to, guestRange, guestDot) || !g.sees(from, dir, to, copRange, copDot) {
		t.Fatal("before the fog a guest and a cop see 110 px")
	}
	if g.twistSight(copRange) != copRange {
		t.Error("the sight is cut before the fog")
	}
	fbRun(g, fogDemoAt-fogWarn+0.1)
	if f.k != 0 || f.bandK <= 0 || !f.warned {
		t.Errorf("the warning must come first, with bands and no fog yet: k %.2f bands %.2f", f.k, f.bandK)
	}
	fbRun(g, fogWarn+fogFade+0.5)
	if !f.on() || f.k < 0.999 {
		t.Fatalf("the fog is not thick after its fade: %.2f", f.k)
	}
	for _, r := range []float64{guestRange, copRange, guardRange * 1.4, 110} {
		if got := g.twistSight(r); math.Abs(got-fogSightR) > 1e-9 {
			t.Errorf("range %.0f in the fog: %.1f, want %.0f", r, got, fogSightR)
		}
	}
	if g.twistSight(60) != 60 {
		t.Error("a short range must stay as it is")
	}
	if g.sees(from, dir, to, guestRange, guestDot) || g.sees(from, dir, to, copRange, copDot) || g.sees(from, dir, to, guardRange*1.4, guardDot) {
		t.Error("in the fog guests, police and guards still see 110 px")
	}
	if fogSightR < fogClearR || fogSightR > fogEdgeR || fogEdgeR < 110 || fogEdgeR > 140 {
		t.Errorf("the others must see about as far as the player: %.0f in %.0f..%.0f", fogSightR, fogClearR, fogEdgeR)
	}
	fbRun(g, f.dur) // the whole bank, the fade out included
	if f.on() || f.k != 0 {
		t.Fatalf("the bank did not go away: %.2f", f.k)
	}
	if !g.sees(from, dir, to, guestRange, guestDot) || g.twistSight(copRange) != copRange {
		t.Error("after the fog the sight is not the usual one")
	}
	if f.nextAt < g.time+fogGapMin-1 || f.banks != 1 {
		t.Errorf("the next bank must wait: next %.0f now %.0f banks %d", f.nextAt, g.time, f.banks)
	}
	if g.total != total || len(g.guests) != guests {
		t.Errorf("the fog changed the party: total %d->%d guests %d->%d", total, g.total, guests, len(g.guests))
	}
	// a new party without the fog: nothing of it is left
	fbLoad(t, g, campaignIdx("skate"), "fog")
	if g.twistID() == "fog" || g.twistSight(copRange) != copRange {
		t.Error("the fog leaked into another party")
	}
}

// the banks come and go: never permanent, each of fogDurMin..fogDurMax with a gap between them
func TestTwistFogComesAndGoes(t *testing.T) {
	g := fbGame(t)
	fbLoad(t, g, campaignIdx("grave"), "")
	r := rand.New(rand.NewSource(9))
	f := newTwistFog(g, r, false)
	if f.nextAt < g.time+fogFirstAt || f.nextAt > g.time+fogFirstAt+fogFirstV {
		t.Fatalf("first bank at %.0f", f.nextAt-g.time)
	}
	twistCur.im = f
	on, onT, offT := false, 0.0, 0.0
	var lens []float64
	const dt = 1.0 / 30
	for i := 0; i < 30*600; i++ {
		g.time += dt
		f.tick(g, dt)
		if f.k > 0 && !on {
			on, onT = true, g.time
		} else if f.k == 0 && on {
			on, offT = false, g.time
			lens = append(lens, offT-onT)
		}
	}
	if len(lens) < 3 {
		t.Fatalf("only %d banks in 10 minutes", len(lens))
	}
	for _, l := range lens {
		if l < fogDurMin-0.2 || l > fogDurMax+0.2 {
			t.Errorf("a bank of %.1f s", l)
		}
	}
}

// the pixel art: the hole is clear in the middle, hard steps (no smooth ramp) and nothing at its edge; the bands
// have two strengths only
func TestTwistFogPixelArt(t *testing.T) {
	h := fogHoleBuf()
	n := h.w
	if h.p[((n/2)*n+n/2)*4+3] != 255 || h.p[3] != 0 {
		t.Error("the hole must be clear in the middle and closed at its corner")
	}
	for i := 3; i < len(h.p); i += 4 {
		if a := h.p[i]; a%51 != 0 {
			t.Fatalf("a smooth alpha %d in the hole", a)
		}
	}
	b := fogBandBuf(1)
	for i := 3; i < len(b.p); i += 4 {
		if a := b.p[i]; a != 0 && a != 38 && a != 70 {
			t.Fatalf("a band alpha %d", a)
		}
	}
	if fogBaseA+70*(1-fogBaseA/255) > 236 {
		t.Error("the fog must never be darker than the blackout")
	}
}

// -twist bells: they ring for real in ALCALÁ, GUADALAJARA and PARÍS (not in BARCELONA nor in the graveyard); the free
// guests stop 3-4 s facing the tower, the ones held by a party event and the police do not; nobody is added
func TestTwistBellsStopTheTown(t *testing.T) {
	for _, icon := range []string{"alcala", "guadalajara", "eiffel"} {
		g := fbGame(t)
		fbLoad(t, g, campaignIdx(icon), "bells")
		if g.twistID() != "bells" {
			t.Fatalf("%s: the forced bells did not start: %q", icon, g.twistID())
		}
		b := g.twistNow().(*twistBells)
		total, guests := g.total, len(g.guests)
		taken := map[*Guest]bool{}
		for _, gu := range g.guests {
			if g.pevTaken(gu) {
				taken[gu] = true
			}
		}
		copState := map[*Cop]cState{}
		for _, c := range g.cops {
			copState[c] = c.state
		}
		fbRun(g, bellsDemoAt-0.1)
		if b.rang {
			t.Fatalf("%s: rang too early", icon)
		}
		fbRun(g, 0.3)
		if !b.rang || !b.on() {
			t.Fatalf("%s: the bells did not ring", icon)
		}
		if len(b.held) == 0 {
			t.Fatalf("%s: nobody stopped", icon)
		}
		pos := map[*Guest]Vec{}
		for _, gu := range b.held {
			pos[gu] = gu.pos
			if taken[gu] {
				t.Errorf("%s: a guest held by a party event was stopped", icon)
			}
			if gu.state != gIdle || gu.path != nil || gu.timer < bellsHoldMin || gu.timer > bellsHoldMax {
				t.Errorf("%s: a stopped guest: state %d timer %.1f", icon, gu.state, gu.timer)
			}
			if gu.dir != faceTo(gu.pos, b.tower) {
				t.Errorf("%s: a stopped guest does not look at the tower", icon)
			}
		}
		for c, s := range copState {
			if c.state != s {
				t.Errorf("%s: the bells moved a cop", icon)
			}
		}
		fbRun(g, bellsShow)
		if b.on() || b.held != nil {
			t.Errorf("%s: the show did not end", icon)
		}
		for gu, p := range pos {
			if gu.pos != p {
				t.Errorf("%s: the bells moved a guest", icon)
			}
		}
		if g.total != total || len(g.guests) != guests {
			t.Errorf("%s: total %d->%d guests %d->%d", icon, total, g.total, guests, len(g.guests))
		}
		fbRun(g, 200) // once per party
		if b.e < 200 {
			t.Errorf("%s: rang twice", icon)
		}
	}
	g := fbGame(t)
	for _, icon := range []string{"ranch", "grave"} {
		fbLoad(t, g, campaignIdx(icon), "bells")
		if g.twistID() == "bells" {
			t.Errorf("%s: the bells rang where there is no tower", icon)
		}
	}
}

// the bells swing where the backdrops already paint them, up in the scenery band (no wall is touched)
func TestTwistBellsOnThePaintedBells(t *testing.T) {
	for _, c := range []struct {
		name  string
		spots []bellSpot
		back  *pixBuf
		h     float64
	}{{"alcala", bellsAlcala, alcalaBackdrop(), alcBackH}, {"guadalajara", bellsGdl, guadalajaraBackdrop(), gdlBackH}, {"paris", bellsParis, parisBackdrop(), parBackH}} {
		for _, s := range c.spots {
			if float64(s.oy+s.oh) > c.h || s.ox < 0 || s.ox+s.ow > 960 {
				t.Errorf("%s: a bell out of the backdrop", c.name)
			}
			if s.bx-1 < s.ox || s.bx+s.bw+1 > s.ox+s.ow || s.by < s.oy || s.by+s.bh > s.oy+s.oh {
				t.Errorf("%s: the swinging bell leaves its opening", c.name)
			}
			want := rgb(0xb08a40) // the painted bell
			if c.name == "paris" {
				want = rgb(0xf0ece2) // the white bell tower of the Sacré-Cœur
			}
			if got := c.back.get(s.bx+s.bw/2, s.by+s.bh/2); got != want {
				t.Errorf("%s: no bell painted at %d,%d (%v)", c.name, s.bx, s.by, got)
			}
		}
	}
}

// texts in Spanish and English, short
func TestTwistFogBellsTexts(t *testing.T) {
	for _, s := range append([]string{fogWarnMsg, fogLeaveMsg, bellsMsg}, bellsLines...) {
		en, ok := langDataEN[s]
		if !ok || en == "" {
			t.Errorf("%q has no English", s)
		}
		if len(s) > 48 || len(en) > 48 {
			t.Errorf("too long: %q / %q", s, en)
		}
	}
}
