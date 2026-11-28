package game

import (
	"math"
	"math/rand"
	"testing"
)

// twistGame: the shared headless game with the twist globals restored at the end.
func twistGame(t *testing.T) *Game {
	t.Helper()
	g := partyGame(t)
	prev := [...]any{twistForce, twistRng, twistSeed, iceLevel, zgLive}
	t.Cleanup(func() {
		twistForce, twistRng, twistSeed = prev[0].(string), prev[1].(*rand.Rand), prev[2].(int64)
		iceLevel, zgLive = prev[3].(*Level), prev[4].(*twistZeroG)
		twistCur = twistRun{}
		twistIceReset()
	})
	twistRng, twistSeed = nil, 4242
	return g
}

// twistLoad: party idx with the twist id forced.
func twistLoad(t *testing.T, g *Game, idx int, id string) {
	t.Helper()
	twistForce = id
	g.loadLevel(idx)
	twistForce = ""
}

// twistRun: advance the twist alone (no other system moves) for secs seconds.
func twistAdvance(g *Game, secs float64, each func()) {
	const dt = 1.0 / 60
	for i := 0; i < int(secs*60); i++ {
		g.time += dt
		g.twistTick(dt)
		if each != nil {
			each()
		}
	}
}

func campaignIdxT(t *testing.T, icon string) int {
	t.Helper()
	i := campaignIdx(icon)
	if i < 0 {
		t.Fatalf("no party with icon %q", icon)
	}
	return i
}

// every twist only in its own level: beach -> tide, ships -> sway, station -> zerog, ski and hockey -> ice
func TestTwistOnlyInItsLevel(t *testing.T) {
	_ = layerGame(t, false) // levelDefs complete
	want := map[string]string{"beach": "tide", "pirate": "sway", "boat": "sway", "station": "zerog", "snow": "ice", "hockey": "ice"}
	for i, e := range campaignLevels {
		d := levelDefs[i]
		got := ""
		if td := twistFor(d); td != nil {
			got = td.id
		}
		mine := got == "tide" || got == "sway" || got == "zerog" || got == "ice"
		if (want[e.icon] != "" || mine) && got != want[e.icon] { // other twists (twist_*.go of other parties) are theirs
			t.Errorf("party %d (%s, %s): twist %q, want %q", i+1, d.Title, e.icon, got, want[e.icon])
		}
	}
	if twistFor(jurassicLevel()) != nil {
		t.Error("the island has a twist")
	}
	for _, id := range []string{"tide", "sway", "zerog", "ice"} {
		if twistByID(id) == nil {
			t.Errorf("twist %q not registered", id)
		}
	}
}

// -twist <id> starts it for real in its party (loadLevel), not in another one; nobody added, g.total untouched
func TestTwistForcedStartsOnlyInItsParty(t *testing.T) {
	g := twistGame(t)
	cases := []struct{ icon, id string }{{"beach", "tide"}, {"pirate", "sway"}, {"boat", "sway"}, {"station", "zerog"}, {"snow", "ice"}, {"hockey", "ice"}}
	for _, c := range cases {
		idx := campaignIdxT(t, c.icon)
		twistLoad(t, g, idx, c.id)
		if g.twistID() != c.id {
			t.Fatalf("%s: forced %q, running %q", c.icon, c.id, g.twistID())
		}
		total, guests, guards, alive := g.total, len(g.guests), len(g.guards), g.aliveCount()
		walls := len(g.lvl.solidsN)
		twistAdvance(g, 150, nil)
		if g.total != total || len(g.guests) != guests || len(g.guards) != guards || g.aliveCount() != alive {
			t.Errorf("%s: total %d->%d guests %d->%d guards %d->%d alive %d->%d", c.icon, total, g.total, guests, len(g.guests), guards, len(g.guards), alive, g.aliveCount())
		}
		if len(g.lvl.solidsN) != walls {
			t.Errorf("%s: the solids changed %d -> %d", c.icon, walls, len(g.lvl.solidsN))
		}
	}
	// forced on a party that is not its own: nothing (or that party's own twist)
	twistLoad(t, g, 0, "tide")
	if g.twistID() != "" {
		t.Errorf("the house party runs %q", g.twistID())
	}
	twistLoad(t, g, campaignIdxT(t, "hockey"), "zerog")
	if g.twistID() != "ice" || zgLive != nil {
		t.Errorf("hockey with -twist zerog runs %q (zero gravity %v)", g.twistID(), zgLive != nil)
	}
}

// "sometimes": the own dice give it to part of the parties, never touching g.rng
func TestTwistSometimesWithOwnDice(t *testing.T) {
	_ = layerGame(t, false)
	prev := [...]any{twistRng, twistSeed}
	t.Cleanup(func() {
		twistRng, twistSeed = prev[0].(*rand.Rand), prev[1].(int64)
		twistCur, zgLive = twistRun{}, nil
	})
	twistRng = rand.New(rand.NewSource(9))
	for _, c := range []struct {
		icon   string
		chance float64
	}{{"beach", tideChance}, {"pirate", swayChance}, {"station", zgChance}} {
		idx := campaignIdx(c.icon)
		g := &Game{lvl: buildLevel(levelDefs[idx]), levelIdx: idx} // g.rng is nil: using it would panic
		on := 0
		const n = 600
		for i := 0; i < n; i++ {
			g.twistReset()
			if g.twistNow() != nil {
				on++
			}
		}
		if f := float64(on) / n; math.Abs(f-c.chance) > 0.07 {
			t.Errorf("%s: twist in %.0f %% of the parties, want ~%.0f %%", c.icon, f*100, c.chance*100)
		}
		g.stealth = true
		g.twistReset()
		if g.twistNow() != nil {
			t.Errorf("%s: a twist in the STEALTH mode", c.icon)
		}
	}
}

// MAREA: the water rises over the strip, takes the bodies there (BAJAS does not change), the guests walk out,
// the player wades slower, nothing becomes solid and the strip stays connected to the rest
func TestTwistTide(t *testing.T) {
	g := twistGame(t)
	idx := campaignIdxT(t, "beach")
	twistLoad(t, g, idx, "tide")
	td := g.twistNow().(*twistTide)
	l := g.lvl
	wetP := l.NearestFree(Vec{560, td.shore + 12})
	dryP := l.NearestFree(Vec{560, td.shore + tideDepth + 60})
	if wetP.Y >= td.shore+tideDepth-6 {
		t.Fatalf("no free place in the strip: %v", wetP)
	}
	// connected: from the strip to the start and back (nothing solid was added)
	if l.Path(wetP, l.Def.Start) == nil || l.Path(l.Def.Start, wetP) == nil {
		t.Fatal("the strip is cut off")
	}
	victim := g.guests[0]
	victim.dead = true
	bw := &Body{pos: wetP, cs: victim.cs, byPlayer: true}
	bd := &Body{pos: dryP, cs: victim.cs}
	g.bodies = append(g.bodies, bw, bd)
	gu := g.guests[1]
	gu.pos, gu.state, gu.path, gu.perf, gu.keep, gu.dead, gu.gone = l.NearestFree(Vec{300, td.shore + 10}), gIdle, nil, "", false, false, false
	before := g.total - g.aliveCount()
	total := g.total
	sent := false
	twistAdvance(g, 6, func() {
		if gu.state == gGoto && len(gu.path) > 0 && gu.path[len(gu.path)-1].Y >= td.shore+tideDepth {
			sent = true
		}
	})
	if !td.on() {
		t.Fatalf("forced tide not up after 6 s (level %.2f)", td.level(g.time))
	}
	for _, b := range g.bodies {
		if b == bw {
			t.Error("the body in the water is still there")
		}
	}
	found := false
	for _, b := range g.bodies {
		found = found || b == bd
	}
	if !found {
		t.Error("the body on the dry sand was taken too")
	}
	if td.taken != 1 {
		t.Errorf("taken %d bodies, want 1", td.taken)
	}
	if g.total != total || g.total-g.aliveCount() != before {
		t.Errorf("BAJAS changed: %d/%d -> %d/%d", before, total, g.total-g.aliveCount(), g.total)
	}
	if !sent {
		t.Errorf("the guest in the water was not sent to the dry sand (state %d, path %v)", gu.state, gu.path)
	}
	p := &Player{pos: wetP}
	if k := g.twistSpeedMul(p); k >= 1 || k < 0.5 {
		t.Errorf("wading speed x%.2f", k)
	}
	p.pos = dryP
	if g.twistSpeedMul(p) != 1 {
		t.Error("slow on the dry sand")
	}
	// the cycle: it goes down again and comes back
	lo, hi := 1.0, 0.0
	for s := 0.0; s < td.period; s += 0.5 {
		h := td.level(g.time + s)
		lo, hi = math.Min(lo, h), math.Max(hi, h)
	}
	if lo != 0 || hi != 1 || td.period < 60 || td.period > 90 {
		t.Errorf("cycle of %.0f s from %.2f to %.2f", td.period, lo, hi)
	}
}

// OLEAJE: the view rocks a few pixels, loose things slide to the low side, never into a solid or off the deck
func TestTwistSway(t *testing.T) {
	g := twistGame(t)
	for _, icon := range []string{"pirate", "boat"} {
		twistLoad(t, g, campaignIdxT(t, icon), "sway")
		s := g.twistNow().(*twistSway)
		l := g.lvl
		victim := g.guests[0]
		victim.dead = true
		g.bodies = append(g.bodies, &Body{pos: l.NearestFree(s.area.Center()), cs: victim.cs})
		// deterministic: the random crowd of some loads has nobody idle on the deck (all walking/performing), so nothing
		// would slide (flaky ~4%). Put a few free guests on the deck, idle, as the test means to.
		for k, gu := range g.guests {
			if k >= 1 && k < 4 {
				gu.dead, gu.perf, gu.keep, gu.py, gu.path, gu.state = false, "", false, nil, nil, gIdle
				gu.pos = l.NearestFree(Vec{s.area.Center().X + float64(k-2)*50, s.area.Center().Y})
			}
		}
		maxCam := 0.0
		was := map[*Guest]Vec{}
		for _, gu := range g.guests {
			was[gu] = gu.pos
		}
		twistAdvance(g, 40, func() {
			c := g.twistCam()
			maxCam = math.Max(maxCam, math.Abs(c.X))
			for _, gu := range g.guests {
				if gu.pos != was[gu] && l.solidNPC(gu.pos.X, gu.pos.Y) { // only the twist moves them here
					t.Fatalf("%s: guest pushed into a solid at %v", icon, gu.pos)
				}
			}
			for _, b := range g.bodies {
				if l.solidNPC(b.pos.X, b.pos.Y) || b.pos.X < 0 || b.pos.Y < 0 || b.pos.X > l.Def.W || b.pos.Y > l.Def.H {
					t.Fatalf("%s: body pushed to %v", icon, b.pos)
				}
			}
		})
		if maxCam != 0 {
			t.Errorf("%s: the view must stay still, it rocks %.0f px", icon, maxCam)
		}
		if s.slid < 5 {
			t.Errorf("%s: nothing slid (%.1f px)", icon, s.slid)
		}
	}
}

// GRAVEDAD CERO: alarm, 6-8 s floating (everything slides, slower), the bodies drift, then everybody walks again
func TestTwistZeroG(t *testing.T) {
	g := twistGame(t)
	twistLoad(t, g, campaignIdxT(t, "station"), "zerog")
	z := g.twistNow().(*twistZeroG)
	l := g.lvl
	if zeroGOn(l) {
		t.Fatal("floating from the first frame")
	}
	victim := g.guests[0]
	victim.dead = true
	b := &Body{pos: l.NearestFree(Vec{480, 300}), cs: victim.cs}
	g.bodies = append(g.bodies, b)
	start := b.pos
	floatT := 0.0
	twistAdvance(g, 5+zgWarn+9, func() {
		if zeroGOn(l) {
			floatT += 1.0 / 60
			if k, ok := l.slipAt(Vec{100, 300}, slipPlayer); !ok || k.speed >= 1 {
				t.Fatal("not slow and slippery while floating")
			}
		}
		if l.solidNPC(b.pos.X, b.pos.Y) {
			t.Fatalf("the body drifted into a solid at %v", b.pos)
		}
	})
	if floatT < 5.9 || floatT > 8.1 || z.ended != 1 {
		t.Fatalf("floated %.1f s, episodes ended %d", floatT, z.ended)
	}
	if dist(b.pos, start) < 10 {
		t.Errorf("the body drifted only %.1f px", dist(b.pos, start))
	}
	if zeroGOn(l) {
		t.Fatal("still floating")
	}
	// walking again: followIce is follow() off the slippery ground
	pa, pb := []Vec{{300, 300}}, []Vec{{300, 300}}
	a, c := Vec{260, 300}, Vec{260, 300}
	v := Vec{5, 5}
	var da, dc Dir
	followIce(&a, &v, &da, &pa, 40, 1.0/60)
	follow(&c, &dc, &pb, 40, 1.0/60)
	if a != c || v != (Vec{}) {
		t.Errorf("after zero gravity followIce %v (vel %v) / follow %v", a, v, c)
	}
	// a new party clears it
	g.loadLevel(0)
	if zgLive != nil || g.twistNow() != nil {
		t.Error("zero gravity left over in another party")
	}
}

// walkers following paths while everything floats still arrive (and never stand in a solid)
func TestTwistZeroGWalkersArrive(t *testing.T) {
	_ = layerGame(t, false)
	l := withIceLevel(t, levelDefs[campaignIdxT(t, "station")])
	prev := zgLive
	t.Cleanup(func() { zgLive = prev })
	zgLive = &twistZeroG{lvl: l, phase: zgFloat}
	twistWalkersArrive(t, l, []Vec{l.Def.Start, l.NearestFree(Vec{150, 270}), l.NearestFree(Vec{810, 270})})
}

// RESBALAR: the ski slope slides (the player the most, guests the least), its paths and street do not, other parties
// do not; walkers still arrive everywhere
func TestTwistIceOnSki(t *testing.T) {
	_ = layerGame(t, false)
	d := levelDefs[campaignIdxT(t, "snow")]
	l := withIceLevel(t, d)
	kp, okp := l.slipAt(Vec{120, 300}, slipPlayer)
	kg, _ := l.slipAt(Vec{120, 300}, slipGuest)
	kl, _ := l.slipAt(Vec{120, 300}, slipLaw)
	if !okp || !(kg.accel > kl.accel && kl.accel > kp.accel) || !(kg.fric > kp.fric) {
		t.Errorf("snow: player %+v law %+v guest %+v", kp, kl, kg)
	}
	if _, ok := l.slipAt(Vec{336, 230}, slipPlayer); ok {
		t.Error("the dance floor slides")
	}
	if _, ok := l.slipAt(Vec{480, 500}, slipPlayer); ok {
		t.Error("the street slides")
	}
	if l.hasIce() {
		t.Error("the ski party must not be hasIce (the hockey events read it)")
	}
	for i, dd := range levelDefs[:campaignN] {
		if skiSlope(dd) || twistIs(dd, "hockey", "PISTA DE HOCKEY") || campaignLevels[i].retired {
			continue
		}
		o := buildLevel(dd)
		for _, p := range []Vec{{200, 200}, {480, 300}, {700, 400}} {
			if _, ok := o.slipAt(p, slipPlayer); ok {
				t.Errorf("party %d (%s) slides at %v", i+1, dd.Title, p)
			}
		}
	}
	// the player glides and stops within a few seconds (moderate friction)
	g := &Game{lvl: l}
	p := &Player{pos: Vec{120, 300}}
	for i := 0; i < 90; i++ {
		p.moving = true
		g.iceMovePlayer(p, 1, 0, 46, 1.0/60)
	}
	stop := -1
	for i := 0; i < 60*6; i++ {
		p.moving = false
		g.iceMovePlayer(p, 0, 0, 46, 1.0/60)
		if p.vel == (Vec{}) {
			stop = i
			break
		}
	}
	if stop < 15 || stop > 60*4 {
		t.Errorf("stopped after %d frames", stop)
	}
	twistWalkersArrive(t, l, []Vec{d.Start, l.NearestFree(Vec{720, 306}), l.NearestFree(Vec{120, 300})})
}

// twistWalkersArrive: like TestIceWalkersArrive (venues_test.go) for the slowest skaters (law) and the guests.
func twistWalkersArrive(t *testing.T, l *Level, origins []Vec) {
	t.Helper()
	d := l.Def
	var targets []Vec
	for _, ps := range l.POIs {
		targets = append(targets, ps...)
	}
	for _, r := range d.Roam {
		targets = append(targets, l.NearestFree(r.Center()))
	}
	for _, route := range d.Guards {
		for _, p := range route {
			targets = append(targets, l.NearestFree(p))
		}
	}
	targets = append(targets, d.Start)
	for _, class := range []int{slipLaw, slipGuest} {
		for _, from := range origins {
			for _, to := range targets {
				path := l.Path(from, to)
				if path == nil {
					continue // not reachable on foot either (geometry, not the slipping)
				}
				pos, vel, dir := from, Vec{}, DirDown
				arrived := false
				for step := 0; step < 60*150 && !arrived; step++ {
					_, arrived = followIce(&pos, &vel, &dir, &path, 46*0.86, 1.0/60, class)
					for _, r := range l.solidsN {
						if r.Grow(-0.5).Has(pos.X, pos.Y) {
							t.Fatalf("%s: walker inside a solid %v at %v going %v -> %v", d.Title, r, pos, from, to)
						}
					}
				}
				if !arrived || dist(pos, to) > 12 {
					t.Errorf("%s class %d: from %v to %v stuck at %v", d.Title, class, from, to, pos)
				}
			}
		}
	}
}

// the lines of the twists: Spanish and English, at most 48 bytes, translated
func TestTwistTexts(t *testing.T) {
	snapshotLang(t)
	for es, en := range twistTexts {
		if len(es) > 48 || len(en) > 48 {
			t.Errorf("too long: %q / %q", es, en)
		}
		uiLang = "en"
		if got := tr(es); got != en {
			t.Errorf("tr(%q) = %q, want %q", es, got, en)
		}
	}
}

// the warning box of zero gravity: inside the screen with margin, the text padded inside it, in ES and EN
func TestTwistZeroGBannerMargins(t *testing.T) {
	snapshotLang(t)
	g := layerGame(t, false)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		tw := g.textW("¡Gravedad cero!", 2)
		r := zgBannerRect(screenW, screenH, tw)
		if r.X < 16 || r.Y < 16 || r.X+r.W > screenW-16 || r.Y+r.H > screenH-16 {
			t.Errorf("%s: box %v too close to the edge", lang, r)
		}
		if r.X != math.Round(r.X) || r.Y != math.Round(r.Y) {
			t.Errorf("%s: box %v not on whole pixels", lang, r)
		}
		if tx := r.X + 14; tx-r.X < 6 || r.X+r.W-(tx+tw) < 6 || r.H-7-32 < 6 {
			t.Errorf("%s: text %.0f wide not padded in %v", lang, tw, r)
		}
	}
}
