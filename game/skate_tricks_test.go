package game

import (
	"strings"
	"testing"
)

// v1.9.205: the catalogue of tricks of the stolen board (skate_tricks.go).

func skRider1(t *testing.T, kind int) (*Game, *Player, *skRider) {
	t.Helper()
	g := skLoad(t, false)
	g.skateMount(g.p, kind, hx(0x3a8ae0))
	r := g.skateRider(g.p)
	g.p.moving = false
	g.points = 0
	return g, g.p, r
}

// skSettle waits for the animation of the current trick to end.
func skSettle(g *Game, p *Player, r *skRider) {
	for i := 0; i < 90 && r.trickT > 0; i++ {
		g.time += 1.0 / 60
		g.skateRiderTick(p, r, 1.0/60)
	}
}

func skHeldRun(t *testing.T, on bool) {
	t.Helper()
	moveFake = map[Action]bool{actRun: on}
	t.Cleanup(func() { moveFake = nil })
}

func TestSkateEveryTrickFiresWithPointsAndName(t *testing.T) {
	snapshotLang(t)
	for _, kind := range []int{2, 1} {
		g, p, r := skRider1(t, kind)
		type step struct {
			run  bool
			want int
		}
		do := func(run bool, want int) {
			t.Helper()
			skHeldRun(t, run)
			r.pts = 0 // (the cap has its own test)
			before, pts := g.points, r.pts
			g.skateInteract(p)
			if r.trick != want {
				t.Fatalf("kind %d: trick %d, wanted %d (%s)", kind, r.trick, want, skTricks[want].name)
			}
			d := skTricks[want]
			if d.points < 5 || d.points > 20 {
				t.Errorf("%s: %d points is not a modest value (5-20)", d.name, d.points)
			}
			if got := g.points - before; got < 1 || got > d.points*skateComboMax || r.pts-pts != got {
				t.Errorf("%s: gave %d points (base %d)", d.name, got, d.points)
			}
			uiLang = "es"
			if !strings.Contains(r.msg, skateTrickName(kind, want)) {
				t.Errorf("sign %q lacks %q", r.msg, skateTrickName(kind, want))
			}
			uiLang = "en"
			if _, ok := langDataEN[skateTrickName(kind, want)]; !ok {
				t.Errorf("%q has no English", skateTrickName(kind, want))
			}
			uiLang = "es"
			skSettle(g, p, r)
		}
		do(false, stOllie)
		do(false, stSpin360)
		do(false, stAirplane)
		do(false, stGrab)
		do(false, stSpin540)
		// a new jump on the run chain
		for i := 0; i < 120 && r.airT > 0; i++ {
			g.time += 1.0 / 60
			g.skateRiderTick(p, r, 1.0/60)
		}
		if r.airT > 0 {
			t.Fatal("never landed")
		}
		r.pts, r.comboN = 0, 0
		do(false, stShoveIt)
		do(true, stKickflip)
		do(true, stTabletop)
		do(true, stHeelflip)
		do(true, stBackflip)
		if r.airDur > skateAirMax+1e-9 {
			t.Errorf("jump of %.2f s passes the max %.2f", r.airDur, skateAirMax)
		}
		for i := 0; i < 120 && r.airT > 0; i++ {
			g.time += 1.0 / 60
			g.skateRiderTick(p, r, 1.0/60)
		}
		// the rest of the lists, in a third and a fourth jump
		r.comboN = 0
		do(false, stImpossible)
		do(false, stSkyStroll)
		do(false, stSpin720)
		do(true, stBarrel)
		do(true, stFrontflip)
		for i := 0; i < 120 && r.airT > 0; i++ {
			g.time += 1.0 / 60
			g.skateRiderTick(p, r, 1.0/60)
		}
		// manual (moving) and nose manual (standing) with RUN + E on the ground
		r.comboN = 0
		p.moving = true
		do(true, stManual)
		r.manualT = 0
		do(true, stPogo)
		r.manualT = 0
		p.moving = false
		do(true, stNoseManual)
	}
}

func TestSkateGrindsCycleOnABench(t *testing.T) {
	g, p, r := skRider1(t, 2)
	g.lvl.Props = append(g.lvl.Props, &Prop{Name: "bench", Foot: Rect{p.pos.X - 10, p.pos.Y - 4, 20, 8}})
	t.Cleanup(func() { g.lvl.Props = g.lvl.Props[:len(g.lvl.Props)-1] })
	p.moving = true
	var seen []int
	for i := 0; i < len(skateGrindCycle)+1; i++ {
		r.grindT = 0
		g.skateInteract(p)
		if r.grindT <= 0 {
			t.Fatal("no grind")
		}
		seen = append(seen, r.trick)
	}
	for i, id := range skateGrindCycle {
		if seen[i] != id {
			t.Errorf("grind %d is %d, wanted %d", i, seen[i], id)
		}
	}
	if seen[len(seen)-1] != skateGrindCycle[0] {
		t.Error("the cycle must come round")
	}
}

func TestSkateTrickPointsCapPerParty(t *testing.T) {
	g, p, r := skRider1(t, 2)
	for i := 0; i < 80; i++ {
		g.skateTrickDo(p, r, "¡OLLIE!", 20)
	}
	if r.pts != skateTrickCap || g.points != skateTrickCap {
		t.Errorf("points %d / %d, cap %d", r.pts, g.points, skateTrickCap)
	}
	if !strings.Contains(r.msg, "OLLIE") || strings.Contains(r.msg, "+") {
		t.Errorf("past the cap the sign shows the name with no points: %q", r.msg)
	}
	// dismounting and riding again does not reset it, a new party does
	g.skateDismount(p)
	g.skateMount(p, 2, hx(0x3a8ae0))
	g.skateTrickDo(p, g.skateRider(p), "¡OLLIE!", 20)
	if g.points != skateTrickCap {
		t.Errorf("mounting again gave points: %d", g.points)
	}
	// the best trick of each kind is far from farming: even all of them in a row are below the cap x 1
	sum := 0
	for _, d := range skTricks {
		sum += d.points
	}
	if sum > 3*skateTrickCap {
		t.Errorf("the whole catalogue gives %d points", sum)
	}
}

func TestSkateTrickLooksDiffer(t *testing.T) {
	r := &skRider{on: true, kind: 2}
	flat := r.look(0)
	seen := map[skateLook]bool{}
	for _, id := range []int{stKickflip, stHeelflip, stGrab} {
		r.trick, r.trickD, r.trickT = id, 0.4, 0.2
		seen[r.look(0)] = true
	}
	r.trickT = 0
	for _, k := range []int{stManual, stNoseManual} {
		r.manualT, r.manualK = 1, k
		seen[r.look(0)] = true
	}
	r.manualT = 0
	for _, k := range skateGrindCycle {
		r.grindT, r.grindK = 1, k
		seen[r.look(0.01)] = true
	}
	r.grindT = 0
	r.hitT = skateHitT / 2
	seen[r.look(0)] = true
	if flat != (skateLook{sx: 1, sy: 1, mastSx: 1, roll: 1}) {
		t.Errorf("a plain ride must look flat: %+v", flat)
	}
	if len(seen) < 9 {
		t.Errorf("only %d different looks for the tricks", len(seen))
	}
	if skateFlipAngle(stBackflip, DirRight, 0.5) == skateFlipAngle(stFrontflip, DirRight, 0.5) {
		t.Error("backflip and frontflip turn the same way")
	}
	if skateFlipAngle(stBackflip, DirRight, 0.99) == 0 {
		t.Error("the loop never turns")
	}
}

// v1.9.210: many presses in a row, from the ground and in the air, with and without RUN: never the same trick twice in a row,
// in 1 and 2 players, and the new ones look different from each other.
func TestSkateNeverTheSameTrickTwiceInARow(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := skLoad(t, two)
		for _, p := range g.players() {
			g.skateMount(p, 2, hx(0x3a8ae0))
			r := g.skateRider(p)
			last, seen := 0, map[int]bool{}
			for i := 0; i < 120; i++ {
				run := i%3 == 0 || i%7 == 0
				skHeldRun(t, run)
				p.moving = i%4 < 2
				if i%11 == 0 { // gets off and on: the lists go on where they were
					g.skateDismount(p)
					g.skateMount(p, 2, hx(0x3a8ae0))
				}
				n := r.tricks
				g.skateTrickPick(p, r, run)
				if r.tricks > n {
					if r.trick == last {
						t.Fatalf("2P=%v: %s twice in a row (press %d)", two, skTricks[last].name, i)
					}
					last, seen[r.trick] = r.trick, true
				}
				for k := 0; k < 40; k++ {
					g.time += 1.0 / 60
					g.skateRiderTick(p, r, 1.0/60)
				}
				r.manualT = 0
			}
			for _, id := range []int{stShoveIt, stImpossible, stAirplane, stSkyStroll, stTabletop, stBarrel, stPogo} {
				if !seen[id] {
					t.Errorf("2P=%v: %s never came up", two, skTricks[id].name)
				}
			}
		}
	}
}

func TestSkateNewTricksLookDifferent(t *testing.T) {
	for _, kind := range []int{1, 2} {
		seen := map[skateLook]int{}
		r := &skRider{on: true, kind: kind}
		for _, id := range []int{stKickflip, stHeelflip, stGrab, stShoveIt, stImpossible, stAirplane, stSkyStroll, stTabletop, stBarrel} {
			r.trick, r.trickD, r.trickT = id, 1, 0.65
			l := r.look(0)
			if prev, ok := seen[l]; ok {
				t.Errorf("kind %d: %s looks like %s", kind, skTricks[id].name, skTricks[prev].name)
			}
			seen[l] = id
		}
		r.trickT, r.manualT, r.manualK = 0, 1, stPogo
		if _, ok := seen[r.look(0.1)]; ok || r.look(0.1).hop <= 0 {
			t.Errorf("kind %d: the pogo does not show", kind)
		}
	}
}

func TestSkateDismountKeyAndHint(t *testing.T) {
	g, p, r := skRider1(t, 2)
	if r.hintT <= 0 {
		t.Error("mounting shows the controls hint")
	}
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		h := tr("%s: truco · %s: golpe · %s: bajar")
		if lang == "en" && !strings.Contains(h, "trick") {
			t.Errorf("hint English: %q", h)
		}
	}
	r.airT, r.airDur = 0.3, 0.55
	g.skateDismountKey(p)
	if !g.skateOn(p) {
		t.Error("in the air the dance key does not drop him")
	}
	r.airT = 0
	g.skateDismountKey(p)
	if g.skateOn(p) {
		t.Error("the dance key must get him off")
	}
}
