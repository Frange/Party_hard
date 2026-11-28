package game

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- v1.9.1: the sleepers, the decor, the budgie and the gags of the bedroom ---------------------------------------

func testLook() sleepLook {
	return sleepLook{skin: rgb(0xff00ff), hair: rgb(0x00ffff), shirt: rgb(0x00ff00), pants: rgb(0xffff00)}
}

func renderTest(ps sleepPose, who int, enter float64) (*sleepRaster, sleepLook) {
	var l sleepLayout
	if who == 0 {
		l = sleepLayout1P()
	} else {
		l = sleepLayout2P(who - 1)
	}
	r := newSleepRaster(l.cols, l.rows)
	r.setLayout(l)
	look := testLook()
	renderSleeper(r, ps, sleepDraw{look: look, main: rgb(0x3a6aa0), light: rgb(0x6a9ac8), dark: rgb(0x2c5688), pillowCol: rgb(0xa2aabb), enter: enter})
	return r, look
}

func isBody(c color.RGBA, look sleepLook) bool {
	if c.A == 0 {
		return false
	}
	for _, b := range []color.RGBA{look.skin, look.hair, look.shirt, look.pants} {
		if c.R == b.R && c.G == b.G && c.B == b.B {
			return true
		}
		o := shade(b, 0.45) // the outlines
		if c.R == o.R && c.G == o.G && c.B == o.B {
			return true
		}
	}
	return false
}

// every posture is drawn on its own: different pixels from each other and not a flip or a turn of another one
func TestSleepPosturesAreDrawnNotFlipped(t *testing.T) {
	for who := 0; who <= 2; who++ {
		var frames [pCount][]byte
		var w, h int
		for i := 0; i < pCount; i++ {
			w, h, frames[i] = sleepFrameBytes(sleepPoses[i], who, testLook())
		}
		diff := func(a, b []byte, tf func(x, y int) (int, int)) float64 {
			n, d := 0, 0
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					i := (y*w + x) * 4
					fx, fy := tf(x, y)
					j := (fy*w + fx) * 4
					if a[i+3] == 0 && b[j+3] == 0 {
						continue
					}
					n++
					if a[i] != b[j] || a[i+1] != b[j+1] || a[i+2] != b[j+2] || a[i+3] != b[j+3] {
						d++
					}
				}
			}
			return float64(d) / math.Max(1, float64(n))
		}
		same := func(x, y int) (int, int) { return x, y }
		flipX := func(x, y int) (int, int) { return w - 1 - x, y }
		flipY := func(x, y int) (int, int) { return x, h - 1 - y }
		rot180 := func(x, y int) (int, int) { return w - 1 - x, h - 1 - y }
		for i := 0; i < pCount; i++ {
			for j := 0; j < pCount; j++ {
				if i == j {
					continue
				}
				for name, tf := range map[string]func(int, int) (int, int){"igual": same, "espejo X": flipX, "espejo Y": flipY, "giro 180": rot180} {
					if d := diff(frames[i], frames[j], tf); d < 0.05 {
						t.Errorf("bed %d: %q is only %.1f%% different from %q (%s)", who, sleepPoseNames[i], d*100, sleepPoseNames[j], name)
					}
				}
			}
		}
	}
	// a posture is not its own mirror image either (it is not the same drawing flipped)
	w, h, a := sleepFrameBytes(sleepPoses[pSideU], 0, testLook())
	_, _, b := sleepFrameBytes(sleepPoses[pSideD], 0, testLook())
	same := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if a[(y*w+x)*4+3] != 0 && b[((h-1-y)*w+x)*4+3] != 0 && string(a[(y*w+x)*4:(y*w+x)*4+4]) == string(b[((h-1-y)*w+x)*4:((h-1-y)*w+x)*4+4]) {
				same++
			}
		}
	}
	tot := 0
	for i := 3; i < len(a); i += 4 {
		if a[i] != 0 {
			tot++
		}
	}
	if float64(same) > 0.93*float64(tot) {
		t.Errorf("the two side postures are one drawing flipped (%d of %d pixels)", same, tot)
	}
}

// the blanket is painted OVER the body: no pixel of body colour where the blanket lies (only what sticks out of it)
func TestBlanketIsDrawnOverTheBody(t *testing.T) {
	for who := 0; who <= 2; who++ {
		for i := 0; i < pCount; i++ {
			ps := sleepPoses[i]
			r, look := renderTest(ps, who, 0)
			for cy := 0; cy < r.h; cy++ {
				for cx := 0; cx < r.w; cx++ {
					if r.blanketAt(&ps, cx, cy) && isBody(r.at(cx, cy), look) {
						t.Fatalf("bed %d posture %q: body colour over the blanket at cell %d,%d", who, sleepPoseNames[i], cx, cy)
					}
				}
			}
			covered := 0
			for cy := 0; cy < r.h; cy++ {
				for cx := 0; cx < r.w; cx++ {
					if r.blanketAt(&ps, cx, cy) {
						covered++
					}
				}
			}
			if covered < 400 {
				t.Errorf("posture %q: the blanket covers only %d cells", sleepPoseNames[i], covered)
			}
		}
	}
}

// getting in: the body slides in from the side under the lifted blanket: under it at every step, and in the end it is the same picture
func TestEnterSlidesUnderTheBlanket(t *testing.T) {
	ps := sleepPoses[pBack]
	seenBody := false
	var prev string
	changes := 0
	for e := 0.05; e < 1; e += 0.1 {
		r, look := renderTest(ps, 0, e)
		p2 := ps
		// during the entrance the blanket edge is pulled back: use the same rule as renderSleeper
		p2.covD = math.Min(p2.covD, 2+14.5*smooth01((e-0.5)/0.5))
		p2.cover += (1 - smooth01(e)) * 3
		for cy := 0; cy < r.h; cy++ {
			for cx := 0; cx < r.w; cx++ {
				c := r.at(cx, cy)
				if isBody(c, look) {
					seenBody = true
					if r.blanketAt(&p2, cx, cy) {
						t.Fatalf("e=%.2f: body over the blanket at %d,%d", e, cx, cy)
					}
				}
			}
		}
		if s := string(r.pix); s != prev {
			changes++
			prev = s
		}
	}
	if !seenBody || changes < 8 {
		t.Errorf("the entrance shows no body or does not move (%v, %d changes)", seenBody, changes)
	}
	r0, _ := renderTest(ps, 0, 0)
	r1, _ := renderTest(ps, 0, 1)
	if string(r0.pix) != string(r1.pix) {
		t.Error("when the entrance is over the bed must look like the normal one")
	}
	// at the start nobody is on the mattress yet: the body is below the bed, outside it
	rs, look := renderTest(ps, 0, 0.02)
	for cy := 0; cy < rs.h; cy++ {
		for cx := 0; cx < rs.w; cx++ {
			if isBody(rs.at(cx, cy), look) {
				_, by := rs.body(cx, cy)
				if by < rs.bedHalf-6 {
					t.Fatalf("at the start of the entrance a body cell is already on the mattress (y=%.1f)", by)
				}
			}
		}
	}
}

// a turn is made of several frames between two postures, with a smooth curve
func TestTurnHasIntermediateFrames(t *testing.T) {
	ctx := sleepCtx{seed: 12345, loud: true}
	for slot := 0; slot < 6; slot++ {
		a, b := sleepPoseOfSlot(ctx, slot), sleepPoseOfSlot(ctx, slot+1)
		if a == b {
			t.Fatalf("slot %d: the same posture twice in a row (%d)", slot, a)
		}
		start := float64(slot)*sleepSlot - float64(ctx.seed%97)*0.37 + (sleepSlot - sleepTrans)
		var frames []string
		prevU := -1.0
		for k := 1; k <= 6; k++ {
			tt := start + sleepTrans*float64(k)/7
			if tt < 0 {
				continue
			}
			s := sleepStateAt(ctx, tt)
			if s.turnU <= prevU || s.turnU <= 0 || s.turnU >= 1 {
				t.Fatalf("slot %d step %d: turn progress %v is not growing inside (0,1)", slot, k, s.turnU)
			}
			prevU = s.turnU
			r, _ := renderTest(s.pose, 0, 0)
			frames = append(frames, string(r.pix))
		}
		if len(frames) == 0 {
			continue
		}
		seen := map[string]bool{}
		ra, _ := renderTest(sleepPoses[a], 0, 0)
		rb, _ := renderTest(sleepPoses[b], 0, 0)
		seen[string(ra.pix)], seen[string(rb.pix)] = true, true
		inter := 0
		for _, f := range frames {
			if !seen[f] {
				seen[f] = true
				inter++
			}
		}
		if inter < 3 {
			t.Errorf("slot %d (%s -> %s): only %d distinct intermediate frames", slot, sleepPoseNames[a], sleepPoseNames[b], inter)
		}
	}
}

// over a night he uses (nearly) all the postures and does his little things; the peaceful one snores and dreams, the loud one pulls the pillow
func TestSleeperVariety(t *testing.T) {
	for _, loud := range []bool{true, false} {
		ctx := sleepCtx{seed: 777, loud: loud}
		poses, evs := map[int]bool{}, map[int]bool{}
		for slot := 0; slot < 200; slot++ {
			poses[sleepPoseOfSlot(ctx, slot)] = true
			evs[sleepEventOf(ctx, slot)] = true
		}
		if len(poses) != pCount {
			t.Errorf("loud=%v: only %d of %d postures used", loud, len(poses), pCount)
		}
		want := []int{evTalk, evScratch, evWiggle, evEye}
		if loud {
			want = append(want, evPillow)
		} else {
			want = append(want, evSnore, evDream, evRun)
		}
		for _, e := range want {
			if !evs[e] {
				t.Errorf("loud=%v: he never does %q", loud, sleepEventNames[e])
			}
		}
	}
	still := sleepCtx{seed: 5, still: true}
	for slot := 0; slot < 30; slot++ {
		if sleepPoseOfSlot(still, slot) != pBack {
			t.Fatal("the quiet one must lie on his back")
		}
	}
	// the events bend the joints and the picture changes
	base := sleepPoses[pBack]
	for _, ev := range []int{evWiggle, evScratch, evRun} {
		p := base
		applyEvent(&p, sleepState{ev: ev, evU: 0.5}, 0.31)
		if p == base {
			t.Errorf("event %q does not move anything", sleepEventNames[ev])
		}
	}
}

// any character: the colours come from its spec; no name is special-cased (the skeleton of hell gets bones)
func TestSleepLookFollowsTheSpec(t *testing.T) {
	sp := &CharSpec{Name: "x", Skin: rgb(0x112233), Hair: rgb(0x445566), Shirt: rgb(0x778899), Pants: rgb(0xaabbcc)}
	l := sleepLookSpec(&CharSet{Spec: sp})
	if l.skin != sp.Skin || l.shirt != sp.Shirt || l.pants != sp.Pants || l.hair != sp.Hair {
		t.Errorf("look %+v does not follow the spec", l)
	}
	sk := *sp
	sk.hell = 1
	if sleepLookOf(&CharSet{Spec: &sk}).skin == sp.Skin {
		t.Error("the skeleton of hell keeps its human colours")
	}
	if sleepLookOf(nil).skin.A == 0 {
		t.Error("no character: a default look")
	}
	// transparent colours (a premultiplied one) come back opaque
	if c := opaqueC(color.RGBA{50, 50, 50, 100}); c.A != 255 {
		t.Error("opaqueC")
	}
}

func budSim(t *testing.T, seed int64, secs float64, noiseAt func(now float64) bool, two bool) (positions [][3]float64, states []int) {
	pinDice(t, seed)
	bedBud = budgie{}
	for now := 0.0; now < secs; now += 1.0 / 30 {
		env := budEnv{noise: noiseAt(now), two: two}
		bedBud.step(now, env)
		x, y, _ := bedBud.pos(now)
		x, y = budgieClamp(x, y)
		positions = append(positions, [3]float64{now, x, y})
		states = append(states, bedBud.st)
	}
	return
}

func hudRect(x, y float64) bool { return x > 800 && y < 100 }

func TestBudgieFliesSleepsAndWakes(t *testing.T) {
	snapshotGlobals(t)
	for _, two := range []bool{false, true} {
		// quiet: it ends up asleep in the cage, and stays
		pos, st := budSim(t, 3, 120, func(float64) bool { return false }, two)
		if st[len(st)-1] != bSleep {
			t.Fatalf("two=%v: after 2 minutes of silence the budgie is in state %s", two, budStateNames[st[len(st)-1]])
		}
		cage := budgieSpots(two)[len(budgieSpots(two))-1]
		last := pos[len(pos)-1]
		if math.Abs(last[1]-cage.x) > 1 || math.Abs(last[2]-cage.y) > 1 {
			t.Errorf("it sleeps at %.0f,%.0f, not in the cage (%.0f,%.0f)", last[1], last[2], cage.x, cage.y)
		}
		flew := false
		for _, s := range st {
			flew = flew || s == bFly
		}
		if !flew {
			t.Error("it never flew")
		}
		for _, p := range pos {
			if p[1] < 304 || p[1] > 930 || p[2] < 8 || p[2] > 300 || hudRect(p[1], p[2]) {
				t.Fatalf("two=%v: the budgie left the free band at %.1f: %.0f,%.0f", two, p[0], p[1], p[2])
			}
		}
		// with noise it never sleeps
		_, st = budSim(t, 3, 150, func(float64) bool { return true }, two)
		for _, s := range st {
			if s == bSleep {
				t.Fatalf("two=%v: the budgie sleeps with the party on", two)
			}
		}
		// the music comes back: it wakes with a start and flies off
		_, st = budSim(t, 3, 150, func(now float64) bool { return now > 100 }, two)
		sawStart, sawSleepBefore := false, false
		for i, s := range st {
			if i < 100*30 && s == bSleep {
				sawSleepBefore = true
			}
			if i >= 100*30 && s == bStartle {
				sawStart = true
			}
		}
		if !sawSleepBefore || !sawStart || st[len(st)-1] == bSleep {
			t.Errorf("two=%v: asleep before %v, startled %v, last state %s", two, sawSleepBefore, sawStart, budStateNames[st[len(st)-1]])
		}
	}
	// deterministic with the same dice
	a, _ := budSim(t, 9, 60, func(float64) bool { return false }, false)
	b, _ := budSim(t, 9, 60, func(float64) bool { return false }, false)
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("the same dice give different flights")
		}
	}
	// four different wing frames
	seen := map[string]bool{}
	for _, f := range budFly {
		seen[strings.Join(f, "")] = true
	}
	if len(seen) != 4 {
		t.Errorf("the wing beats in %d frames, want 4", len(seen))
	}
	// the spots are inside the free band and its feet on something
	for _, two := range []bool{false, true} {
		for _, s := range budgieSpots(two) {
			if s.x < 304 || s.x > 930 || s.y < 8 || s.y > 300 || hudRect(s.x, s.y) {
				t.Errorf("spot %q at %.0f,%.0f is out of the free band", s.name, s.x, s.y)
			}
		}
	}
}

func TestBedGagsAreManyQuietAndSpaced(t *testing.T) {
	names := map[string]bool{}
	for _, g := range bedGags {
		if g.name == "" || names[g.name] {
			t.Fatalf("gag %d has no unique name", g.id)
		}
		names[g.name] = true
		if g.dur < 3 {
			t.Errorf("gag %q lasts %.1f s", g.name, g.dur)
		}
		if g.text != "" {
			if n := len([]rune(g.text)); n > 24 {
				t.Errorf("caption %q has %d letters", g.text, n)
			}
			if 0.9*g.dur < bedGagTextSeconds(g) {
				t.Errorf("caption %q: %.1f s on screen, the readtime asks %.1f s", g.text, 0.9*g.dur, bedGagTextSeconds(g))
			}
		}
	}
	if len(names) < 8 {
		t.Fatalf("only %d gags", len(names))
	}
	for _, two := range []bool{false, true} {
		for _, tier := range []int{tierNormal, tierBronze, tierSilver, tierGold} {
			prev := bedGagSlot{id: -1}
			ids := map[int]bool{}
			for k := 0; k < 150; k++ {
				s := bedGagPlan(4242, tier, two, nil, k, prev)
				if k > 0 {
					if gap := s.start - prev.end; gap < 20-1e-9 || gap > 60+1e-9 {
						t.Fatalf("tier %d two=%v gag %d: %.1f s after the previous one", tier, two, k, gap)
					}
					if s.id == prev.id {
						t.Fatalf("the same gag twice in a row (%d)", s.id)
					}
				}
				if !bedGagOK(s.id, tier, two) {
					t.Fatalf("gag %q planned where it cannot happen (tier %d two=%v)", bedGags[s.id].name, tier, two)
				}
				ids[s.id] = true
				prev = s
			}
			if len(ids) < 7 {
				t.Errorf("tier %d two=%v: only %d kinds in 150 gags", tier, two, len(ids))
			}
		}
	}
}

// the gags that use the zone of the clock wait until the sleeper is not talking or dreaming (no overlap with his balloon)
func TestBedGagsDoNotOverlapTheSleepersBalloon(t *testing.T) {
	snapshotGlobals(t)
	pinDice(t, 11)
	g := animGame(t)
	g.mode = ModeMenu
	for _, tier := range []int{tierNormal, tierGold} {
		g.dbg.tier = tier + 1
		t.Cleanup(func() { g.dbg.tier = 0 })
		ctx := g.sleepCtx1()
		bad, alarms := 0, 0
		for tm := 0.0; tm < 4000; tm += 0.5 {
			id, _ := g.bedGagAt(tm)
			if id < 0 || !bedGags[id].bed1P {
				continue
			}
			alarms++
			if _, k := sleeperTalkState(ctx, tm); k == 2 || k == 4 {
				bad++
			}
		}
		if bad > 0 {
			t.Errorf("tier %d: the alarm gag overlapped the balloon %d times (of %d samples)", tier, bad, alarms)
		}
	}
}

// every phrase of the bedroom: <= 48 letters, translated, no crickets
func TestBedroomTextsAreTranslatedAndShort(t *testing.T) {
	snapshotLang(t)
	var all []string
	all = append(all, sleeperLines...)
	for _, l := range sleeperLinesByTier {
		all = append(all, l...)
	}
	for _, tier := range menuTwoLinesByTier {
		all = append(all, tier[0]...)
		all = append(all, tier[1]...)
	}
	all = append(all, menuLines1...)
	all = append(all, menuLines2...)
	for _, g := range bedGags {
		if g.text != "" {
			all = append(all, g.text)
		}
	}
	all = append(all, budgieLoud...)
	all = append(all, budgieQuiet...)
	seen := map[string]bool{}
	for _, s := range all {
		if seen[s] {
			continue
		}
		seen[s] = true
		if n := len([]rune(s)); n > 48 {
			t.Errorf("%q has %d letters", s, n)
		}
		uiLang = "en"
		en := tr(s)
		uiLang = "es"
		if en == s {
			t.Errorf("%q has no English text", s)
		}
		if len([]rune(en)) > 48 {
			t.Errorf("English %q too long", en)
		}
		for _, bad := range []string{"cricket", "grillo", "chirrido"} {
			if strings.Contains(strings.ToLower(s), bad) || strings.Contains(strings.ToLower(en), bad) {
				t.Errorf("%q mentions %s", s, bad)
			}
		}
	}
	// the sleeper never complains about music when the window is dead: the tier lines talk about the silence
	for tier, ls := range sleeperLinesByTier {
		for _, l := range ls {
			for _, w := range []string{"¡que paren", "así no hay quien", "baja"} {
				if strings.Contains(l, w) {
					t.Errorf("tier %d: %q complains of noise in a silent night", tier, l)
				}
			}
		}
	}
}

type decRect struct {
	name       string
	x, y, w, h float64
}

func rectsGap(a, b decRect) float64 {
	dx := math.Max(math.Max(a.x-(b.x+b.w), b.x-(a.x+a.w)), 0)
	dy := math.Max(math.Max(a.y-(b.y+b.h), b.y-(a.y+a.h)), 0)
	if dx == 0 && dy == 0 {
		return -1
	}
	return math.Hypot(dx, dy)
}

// the new decor keeps clear of everything the menu puts in the room: the rows (both languages), the case, the HUD, the Murrey
// icon, the version lines, the beds (1 and 2 players); 12 px from texts and boxes, 4 px from the furniture; nothing inside the margins
func TestBedroomDecorLayout(t *testing.T) {
	snapshotLang(t)
	snapshotGlobals(t)
	g := animGame(t)
	// the menu must not depend on what an earlier test left in the shared game: the DEBUG row (it adds a tenth row and moves
	// JUGADORES down onto the radiator) is pinned here, on and off, and restored at the end (found with -shuffle)
	oDbg, oKon, oForce := g.debugMenu, g.konamiOn, debugFlagForce
	t.Cleanup(func() { g.debugMenu, g.konamiOn, debugFlagForce = oDbg, oKon, oForce })
	g.konamiOn, debugFlagForce = false, -1
	for _, dbg := range []bool{false, true} {
		g.debugMenu = dbg
		for _, two := range []bool{false, true} {
			twoPlayerMode = two
			for _, lang := range []string{"es", "en"} {
				uiLang = lang
				var ui []decRect
				list := g.menuList()
				for i, id := range list {
					y := menuRowY(i, len(list))
					w := g.textW(menuLabel(id), 2.2) + 24
					if id == menuPlayers {
						w = 190
					}
					ui = append(ui, decRect{"fila " + menuLabel(id), 110, y, w, 22})
				}
				ui = append(ui,
					decRect{"logo", 90, 0, 150, 112}, decRect{"titulo de modo", 110, 124, 150, 14},
					decRect{"vitrina", caseX, caseY, caseW, caseH},
					decRect{"HUD", 812, 16, 132, 70},
					decRect{"icono Murrey", 774, 332, 170, 150},
					decRect{"version", 640, 494, 310, 40},
					decRect{"nombre del modo", 440, 224, 160, 14}, decRect{"lema", 470, 246, 340, 10})
				var beds []decRect
				if two {
					for _, b := range menuBedsX(true) {
						beds = append(beds, decRect{"cama", b[0] - 16, 250, b[1] - b[0] + 30, 212})
					}
					beds = append(beds, decRect{"mesa", bedSideTableX0 + menuBedShiftX, 304, 56, 120})
				} else {
					beds = append(beds, decRect{"cama", 320, 250, 400, 212}, decRect{"mesilla", 280, 304, 40, 100})
				}
				boxes := bedDecorBoxes(two, 0)
				if dbg { // with the DEBUG row the radiator is not drawn (bedDecorBack): JUGADORES sits right over it
					kept := boxes[:0:0]
					for _, b := range boxes {
						if b.name != decRadiator.name {
							kept = append(kept, b)
						}
					}
					boxes = kept
				}
				for _, b := range boxes {
					d := decRect{b.name, b.x, b.y, b.w, b.h}
					if d.x < 16 || d.y < 0 || d.x+d.w > screenW-16 || d.y+d.h > screenH-16 {
						t.Errorf("two=%v %s: %s leaves the 16 px margin", two, lang, b.name)
					}
					for _, u := range ui {
						if gap := rectsGap(d, u); gap < 12 {
							t.Errorf("two=%v %s: %s is %.0f px from %s (needs 12)", two, lang, b.name, gap, u.name)
						}
					}
					for _, bd := range beds {
						if gap := rectsGap(d, bd); gap < 4 {
							t.Errorf("two=%v %s: %s is %.0f px from %s (needs 4)", two, lang, b.name, gap, bd.name)
						}
					}
				}
				// decor against decor: 4 px (the lamp's cord and the bracket are part of their pieces)
				bx := boxes
				for i := range bx {
					for j := i + 1; j < len(bx); j++ {
						a, b := bx[i], bx[j]
						if (a.name == "estante" || b.name == "estante") || (a.name == "lampara colgante" || b.name == "lampara colgante") {
							continue // the shelf carries the console, the pad, the TV and the lamp; the pendant lamp hangs in front of the wall over the window
						}
						if gap := rectsGap(decRect{a.name, a.x, a.y, a.w, a.h}, decRect{b.name, b.x, b.y, b.w, b.h}); gap < 4 {
							t.Errorf("two=%v: %s and %s are %.0f px apart", two, a.name, b.name, gap)
						}
					}
				}
			}
		}
		// the rug leaves when the beds slide down a lot (DEBUG row)
		for _, b := range bedDecorBoxes(true, 36) {
			if b.name == "alfombra" {
				t.Error("the rug stays under the beds that slid down")
			}
		}
	}
}

// the room draws in the 4 modes, 1 and 2 players, with the budgie asleep and awake and with each gag on: no panic, and the cinematics keep the old room
func TestBedroomDrawsEveryModeAndGag(t *testing.T) {
	snapshotGlobals(t)
	pinDice(t, 21)
	g := animGame(t)
	g.mode = ModeMenu
	oldTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oldTwo; g.dbg.tier = 0; gagNowID = -1 })
	scr := ebiten.NewImage(screenW, screenH)
	for _, two := range []bool{false, true} {
		twoPlayerMode = two
		for tier := tierNormal; tier <= tierGold; tier++ {
			g.dbg.tier = tier + 1
			for k := 0; k < 40; k++ {
				g.time = float64(k) * 9.7
				g.Draw(scr)
			}
		}
	}
	// every gag is drawn once at several moments
	for id := 0; id < gagCount; id++ {
		for _, u := range []float64{0.1, 0.5, 0.9} {
			gagNowID, gagNowU = id, u
			g.drawGagWindow(scr, id, u, 3, false)
			g.drawGagWindow(scr, id, u, 3, true)
			g.drawGagRoom(scr, id, u, 3)
			g.drawGagCaption(scr, id, u)
		}
	}
	gagNowID = -1
	if g.bedRich() == false {
		t.Error("the menu room is not rich")
	}
	g.startIntro()
	if !g.bedRich() {
		t.Error("the intro must use the new room (v1.9.2); its window stays alive because bedTier is normal there")
	}
	g.intro, g.mode = nil, ModeMenu
}
