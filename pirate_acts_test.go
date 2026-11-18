package main

import (
	"math"
	"testing"
)

// ---------------------------------------------------------------------------------------------------------------
// BARCO PIRATA rebuilt (v1.7.0, point 16 of the owner): the shape of the galleon and its night, different from the
// CRUCERO NOCTURNO; the treasure wheel, the talking parrot, the kraken and the plank (pirate_acts.go).
// ---------------------------------------------------------------------------------------------------------------

// pirFindProp: the first prop of that name in the level.
func pirFindProp(t *testing.T, g *Game, name string) *Prop {
	t.Helper()
	for _, pr := range g.lvl.Props {
		if pr.Name == name && !pr.gone {
			return pr
		}
	}
	t.Fatalf("no %s on board", name)
	return nil
}

// the hull is a galleon's: narrower transom, the full beam in the waist, an ogive bow; not the cruise's outline
func TestPirateGalleonShape(t *testing.T) {
	if !(pirateHalf(pirX0) < pirateBeam*0.85 && pirateHalf(pirXs) == pirateBeam && pirateHalf(pirX1+100) < pirateBeam*0.97 &&
		pirateHalf(pirTip-40) < pirateBeam*0.5) {
		t.Errorf("the hull is not curved: half %0.f / %.0f / %.0f / %.0f", pirateHalf(pirX0), pirateHalf(pirXs),
			pirateHalf(pirX1+100), pirateHalf(pirTip-40))
	}
	prev := pirateHalf(pirX0)
	for x := pirX0; x <= pirTip-8; x += 4 { // (the last px close to a point) // widening to the waist, then narrowing to the bow: no step
		h := pirateHalf(x)
		if x <= pirXs && h < prev-0.01 || x >= pirX1 && h > prev+0.01 || math.Abs(h-prev) > 12 {
			t.Fatalf("the outline jumps at x %.0f (%.1f -> %.1f)", x, prev, h)
		}
		prev = h
	}
	for _, p := range []Vec{{pirX0 + 2, pirTop + 2}, {pirX0 + 2, pirBot - 2}, {pirTip - 30, pirTop + 20}} {
		if pirateDeck(p.X, p.Y, 0) {
			t.Errorf("%v is deck: the corners of a rectangle", p)
		}
	}
	// compared with the cruise (yachtShape) in the same frame: they differ in a good part of the screen
	diff, n := 0, 0
	for y := 0.0; y < 540; y += 6 {
		for x := 0.0; x < 960; x += 6 {
			if pirateShape(x, y, 0) != yachtShape(x, y, 0) {
				diff++
			}
			n++
		}
	}
	if float64(diff)/float64(n) < 0.25 {
		t.Errorf("the pirate ship and the cruise share %.0f%% of their outline", 100-100*float64(diff)/float64(n))
	}
	// the hull side is higher at the stern and at the bow (the castles) than in the waist
	if !(pirateDepth(pirX0) > pirateDepth(450)+12 && pirateDepth(pirTip-20) > pirateDepth(450)+6) {
		t.Errorf("the sheer: stern %.0f, waist %.0f, bow %.0f", pirateDepth(pirX0), pirateDepth(450), pirateDepth(pirTip-20))
	}
}

// the night: a dark sky with the moon and the skull island on the horizon; the galleon's own pieces are on board
func TestPirateNightSceneAndPieces(t *testing.T) {
	sc := pirateScene()
	lum := func(x, y int) float64 {
		c := sc.get(x, y)
		return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
	}
	if l := lum(int(pirMoonX), int(pirMoonY)); l < 200 {
		t.Errorf("no moon in the sky (luminance %.0f)", l)
	}
	if l := lum(560, 6); l > 40 {
		t.Errorf("the sky is not a night sky (luminance %.0f)", l)
	}
	if l := lum(282, int(pirHor)+4); l > 12 { // the left eye cave of the skull island
		t.Errorf("no skull island on the horizon (luminance %.0f at its eye)", l)
	}
	if l := lum(800, 500); l > 70 {
		t.Errorf("the sea in front is not a night sea (luminance %.0f)", l)
	}
	d := genNamed("pirate", campaignLevels[pirateIdx].seed, "")
	n := map[string]int{}
	for _, p := range d.Props {
		n[p.Kind]++
	}
	for _, k := range []string{"pcabin", "pcage", pirPlankName, "phold", pirWheelName, "pnet", "phelm"} {
		if n[k] == 0 {
			t.Errorf("no %s on board", k)
		}
	}
	if k := propKinds["phelm"]; k.W < 44 || k.H < 50 {
		t.Errorf("the helm is %dx%d: it must be giant", k.W, k.H)
	}
	// the sails are black now: the main sail is dark under its white skull
	m := renderPropSprite("pmast", propKinds["pmast"], 0)
	c := m.get(pmastW/2-30, 112)
	if 0.299*float64(c.R)+0.587*float64(c.G)+0.114*float64(c.B) > 60 {
		t.Errorf("the main sail is not black: %v", c)
	}
	// the ghost ship, the lightning and the fog come and go with the time
	ghost, bolt := 0, 0
	for tm := 0.0; tm < 300; tm += 0.1 {
		if _, _, a, ok := pirGhostPos(tm); ok && a > 0 {
			ghost++
		}
		if _, _, ok := pirBoltAt(tm); ok {
			bolt++
		}
	}
	if ghost < 300 || ghost > 2400 || bolt < 20 || bolt > 300 {
		t.Errorf("ghost ship %d / lightning %d tenths of a second in 300 s", ghost, bolt)
	}
}

// the treasure wheel: a player spins it, it stops on a prize and pays it; pirWheelSpins per party
func TestPirateTreasureWheel(t *testing.T) {
	ps, pr := pirSeed, pirRng
	t.Cleanup(func() { pirSeed, pirRng, pirCur = ps, pr, nil })
	pirSeed, pirRng = 77, nil
	g := playGame(t, pirateIdx, 7)
	pirCur = nil
	w := pirFindProp(t, g, pirWheelName)
	p := g.p
	p.pos, p.carrying = g.lvl.NearestFree(Vec{w.X, w.Y + 6}), nil
	if l, _ := g.useLabel(w); l != "Girar la ruleta" || langDataEN[l] == "" {
		t.Fatalf("the wheel prompt reads %q", l)
	}
	paid := map[int]bool{}
	for spin := 0; spin < pirWheelSpins; spin++ {
		before := g.points
		if !g.pirInteract(p) {
			t.Fatalf("spin %d: the wheel does not turn", spin)
		}
		run := g.pirActive()
		if l, _ := g.useLabel(w); l != "" {
			t.Errorf("spin %d: it can be spun again while it turns (%q)", spin, l)
		}
		frames := map[int]bool{}
		for i := 0; i < int((pirWheelSecs+0.3)*60); i++ {
			g.time += 1.0 / 60
			frames[pirateAnimVar(pirWheelName, 0, g.time, w.X)] = true
			g.pirStep(1.0 / 60)
		}
		if len(frames) < 4 {
			t.Errorf("spin %d: the wheel showed only %d frames while turning", spin, len(frames))
		}
		got := g.points - before
		want := pirWheelPrizes[run.spinPrize].pts
		if got != want || pirWheelTop(pirateAnimVar(pirWheelName, 0, g.time, w.X)) != run.spinPrize {
			t.Errorf("spin %d: paid %d, prize %d (%d), the pointer on prize %d", spin, got, run.spinPrize, want,
				pirWheelTop(pirateAnimVar(pirWheelName, 0, g.time, w.X)))
		}
		paid[got] = true
	}
	if l, _ := g.useLabel(w); l != "" {
		t.Errorf("after %d spins it still offers %q", pirWheelSpins, l)
	}
	if g.pirInteract(p) {
		t.Error("a spin past the limit")
	}
	// every slice is one of the four prizes, and each prize is on the wheel
	seen := map[int]bool{}
	for f := 0; f < pwheelFrames; f++ {
		seen[pirWheelTop(f)] = true
	}
	if len(seen) != len(pirWheelPrizes) {
		t.Errorf("the wheel shows %d of the %d prizes", len(seen), len(pirWheelPrizes))
	}
}

// the parrot croaks when a player is near, and gives away a body left by it
func TestPirateParrotTalks(t *testing.T) {
	ps, pr := pirSeed, pirRng
	t.Cleanup(func() { pirSeed, pirRng, pirCur = ps, pr, nil })
	pirSeed, pirRng = 5, nil
	g := playGame(t, pirateIdx, 9)
	pirCur = nil
	par := pirFindProp(t, g, "pparrot")
	g.p.pos = g.lvl.NearestFree(Vec{par.X + 30, par.Y + 10})
	said := func() string {
		for _, b := range g.bubbles {
			if dist(b.pos, Vec{par.X, par.Y - 44}) < 1 {
				return b.txt
			}
		}
		return ""
	}
	g.bubbles = nil
	for i := 0; i < 60*25 && said() == ""; i++ {
		g.time += 1.0 / 60
		g.pirStep(1.0 / 60)
	}
	s := said()
	if s == "" {
		t.Fatal("the parrot said nothing in 25 s with the player by it")
	}
	if langDataEN[s] == "" || len([]rune(s)) > 48 || len([]rune(langDataEN[s])) > 48 {
		t.Errorf("parrot line %q: untranslated or too long", s)
	}
	g.bodies = append(g.bodies, &Body{pos: g.lvl.NearestFree(Vec{par.X + 40, par.Y + 20}), cs: g.guests[0].cs})
	g.bubbles = nil
	for i := 0; i < 60*25 && said() == ""; i++ {
		g.time += 1.0 / 60
		g.pirStep(1.0 / 60)
	}
	if said() != pirParrotBody {
		t.Errorf("with a body by it the parrot says %q", said())
	}
	for _, l := range pirParrotLines {
		if langDataEN[l] == "" || len([]rune(l)) > 48 || len([]rune(langDataEN[l])) > 48 {
			t.Errorf("parrot line %q: untranslated or too long", l)
		}
	}
}

// the kraken: rises by the north rail, takes at most pirKrakenMax guests standing there (never the player), their
// bodies sink, nobody is added and the party never runs out because of it
func TestPirateKraken(t *testing.T) {
	ps, pr := pirSeed, pirRng
	t.Cleanup(func() { pirSeed, pirRng, pirCur = ps, pr, nil })
	pirSeed, pirRng = 3, nil
	g := playGame(t, pirateIdx, 13)
	g.god = false
	pirCur = nil
	g.pirStep(1.0 / 60) // starts the run
	run := g.pirActive()
	run.krakenAt, run.krakenOut = g.time+0.5, false
	total, bodies := g.total, len(g.bodies)
	alive0 := g.aliveCount()
	placed := false
	for i := 0; i < 60*(pirKrakenRise+1); i++ {
		g.time += 1.0 / 60
		g.pirStep(1.0 / 60)
		if run.krakenOn && !placed { // put guests (and the player) where its arms reach
			placed = true
			k := 0
			for _, gu := range g.guests {
				if k >= 2*len(run.tent) || !lifeFree(gu) {
					continue
				}
				tn := run.tent[k%len(run.tent)]
				gu.pos = Vec{tn.reach.X + float64(k/len(run.tent))*6, tn.reach.Y + 4}
				gu.path = nil
				k++
			}
			g.p.pos = Vec{run.tent[1].reach.X - 4, run.tent[1].reach.Y}
		}
	}
	if !run.krakenOn || len(run.tent) == 0 {
		t.Fatal("the kraken did not come")
	}
	for i := 0; i < 60*(pirKrakenGrab+pirKrakenSink+1); i++ {
		g.time += 1.0 / 60
		g.pirStep(1.0 / 60)
	}
	gone := alive0 - g.aliveCount()
	if run.taken == 0 || gone == 0 || gone > pirKrakenMax {
		t.Errorf("the kraken took %d guests (%d dead), want 1..%d", run.taken, gone, pirKrakenMax)
	}
	if g.p.dead {
		t.Error("the kraken killed the player")
	}
	if g.total != total || len(g.bodies) != bodies {
		t.Errorf("total %d -> %d, bodies %d -> %d: the taken ones sink and nobody is added", total, g.total, bodies, len(g.bodies))
	}
	if run.krakenOn || !run.krakenOut {
		t.Error("the kraken never went back under")
	}
	if _, on := run.krakenView(g.time); on {
		t.Error("the kraken is still drawn")
	}
	// it never empties the party
	alive := 0
	for _, gu := range g.guests {
		if !gu.out() {
			alive++
		}
	}
	if alive <= pirKrakenLeave {
		t.Errorf("only %d left after the kraken", alive)
	}
}

// the plank: a body carried to it goes over the side (hidden, like the closets: points and the count)
func TestPiratePlankThrowsBody(t *testing.T) {
	g := playGame(t, pirateIdx, 4)
	pirCur = nil
	t.Cleanup(func() { pirCur = nil })
	pl := pirFindProp(t, g, pirPlankName)
	p := g.p
	p.pos = g.lvl.NearestFree(Vec{pl.X, pl.Y + 6})
	if l, _ := g.useLabel(pl); l != "" {
		t.Errorf("with empty hands the plank offers %q", l)
	}
	b := &Body{pos: p.pos, cs: g.guests[0].cs}
	g.bodies = append(g.bodies, b)
	p.carrying = b
	if l, _ := g.useLabel(pl); l != "Tirar por la plancha" || langDataEN[l] == "" {
		t.Fatalf("carrying a body the plank offers %q", l)
	}
	hid, pts := g.objCount(objHid), g.points
	if !g.pirInteract(p) {
		t.Fatal("the body cannot be thrown off the plank")
	}
	for _, o := range g.bodies {
		if o == b {
			t.Error("the body is still on board")
		}
	}
	if p.carrying != nil || g.obj != nil && g.objCount(objHid) != hid+1 || g.points <= pts {
		t.Errorf("carrying %v, hidden %d -> %d, points %d -> %d", p.carrying, hid, g.objCount(objHid), pts, g.points)
	}
}
