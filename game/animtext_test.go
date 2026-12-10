package game

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// animtext_test.go (v1.9.208): in an animation only ONE reading text is on the screen at a time (animtext.go).

type animScene struct {
	name string
	len  float64
	step float64
	draw func(g *Game, dst *ebiten.Image, t float64)
	clk  twoClock // the clock of the scene: real seconds = clk.span(a, b)
}

// animScenes: every animation, drawn at second t of its own timeline, for 1 or 2 players.
func animScenes(two bool) []animScene {
	var out []animScene
	step := 0.05
	add := func(name string, ln float64, clk twoClock, f func(g *Game, dst *ebiten.Image, t float64)) {
		out = append(out, animScene{fmt.Sprintf("%s 2P=%v", name, two), ln, step, f, clk})
	}
	pick := func(one float64, tw twoClock) twoClock {
		if two {
			return tw
		}
		return twoClock{base: one}
	}
	add("intro", introLen, pick(rateIntro, introTwoClock), func(g *Game, dst *ebiten.Image, t float64) {
		if g.intro == nil || g.intro.two != two {
			g.intro = &introState{did: map[string]bool{}, two: two}
		}
		g.intro.t = t
		g.mode, g.bedEmpty, g.bedNoTalk, g.bedQuiet = ModeIntro, t >= inStandUp, t >= inGlassFall-0.2, false // what updateIntro leaves
		g.drawIntro(dst)
	})
	for _, k := range []struct {
		name string
		kind int
		ln   float64
		clk  twoClock
	}{{"car", interCar, interLen, pick(rateInterCar, interTwoClock)}, {"boat", interBoat, boatLen, pick(rateInterBoat, boatTwoClock)},
		{"balloon", interBalloon, balloonLen, pick(rateInterBal, balTwoClock)}, {"rocket", interRocket, rocketLen, pick(rateInterRkt, rktTwoClock)}} {
		k := k
		add(k.name, k.ln, k.clk, func(g *Game, dst *ebiten.Image, t float64) {
			if g.inter == nil || g.inter.kind != k.kind || g.inter.two != two {
				g.inter = &interState{kind: k.kind, two: two, did: map[string]bool{}}
			}
			g.mode = ModeInterlude
			for len(g.inter.bgs) < len(interludePlaces(k.kind)) { // the flashbacks: blank pictures (their building is not under test)
				g.inter.bgs = append(g.inter.bgs, ebiten.NewImage(screenW, screenH))
			}
			g.inter.t = t
			g.drawInterlude(dst)
		})
	}
	for _, s := range []struct {
		name   string
		stage  int
		secret bool
		pre    int
		ln     float64
	}{
		{"walk", endWalk, false, 0, endLenFor(endWalk, false)}, {"walk secret", endWalk, true, 0, endLenFor(endWalk, true)},
		{"door", endDoor, false, 0, endLenFor(endDoor, false)}, {"door secret", endDoor, true, 0, endLenFor(endDoor, true)},
		{"bed", endBed, false, 0, endLenFor(endBed, false)}, {"bed secret", endBed, true, 0, endLenFor(endBed, true)},
		{"party", endParty, true, 0, partyLen},
		{"prelude letter", endPrelude, true, preLetter, preLetterLen}, {"prelude bad", endPrelude, false, preBad, preBadLen},
		{"prelude island", endPrelude, true, preIsland, preIslandLen},
		{"home", endHome, true, 0, homeLen}, {"stinger", endStinger, true, 0, 8.5}, {"arrival", endArrival, true, 0, arrTotal},
	} {
		s := s
		clk := twoClock{base: 1}
		switch {
		case s.stage == endPrelude:
			clk = twoClock{base: ratePrelude}
		case s.stage == endParty:
			clk = twoClock{base: rateParty}
		case s.stage == endHome:
			clk = twoClock{base: rateEndHome}
		case s.stage == endArrival:
			clk = twoClock{base: rateArrival}
		case s.stage == endWalk || s.stage == endDoor || s.stage == endBed:
			clk = twoClock{base: endRate(&endState{stage: s.stage, trueEnd: s.secret})}
			if two {
				clk = endTwoClock(s.stage, s.secret)
			}
		}
		add(s.name, s.ln, clk, func(g *Game, dst *ebiten.Image, t float64) {
			if g.end == nil || g.end.stage != s.stage || g.end.x.pre.kind != s.pre || g.end.trueEnd != s.secret || g.end.two != two {
				g.startEnding(s.secret)
				g.end.stage = s.stage
				if s.stage == endPrelude {
					g.enterPrelude(s.pre)
				}
			}
			g.end.t, g.end.total = t, t
			g.end.x.arr.t = t
			g.mode, g.bedQuiet = ModeEnding, s.stage == endBed // what updateEnding leaves
			g.drawEnding(dst)
		})
	}
	for _, p := range []struct {
		name  string
		phase int
		ln    float64
	}{{"invite arrive", invArrive, invArriveLen}, {"invite wait", invWait, 20}, {"invite open", invOpen, invOpenLen}, {"invite read", invRead, 12}, {"invite count", invCount, invStepLen * invSteps}, {"invite boom", invBoom, invBoomLen}} {
		p := p
		add(p.name, p.ln, twoClock{base: 1}, func(g *Game, dst *ebiten.Image, t float64) {
			if g.end == nil || g.end.stage != endInvite || g.end.two != two {
				g.startInvite()
				g.end.two = two
			}
			g.mode = ModeEnding
			g.end.total, g.end.t = t, t
			g.end.x.inv.phase, g.end.x.inv.t = p.phase, t
			g.drawEnding(dst)
		})
	}
	return out
}

// animTexts: every frame of the scene with the texts that are on the screen, as runs.
type animRun struct {
	a, b  float64
	texts []string
}

func animScan(t *testing.T, g *Game, sc animScene) []animRun {
	dst := ebiten.NewImage(screenW, screenH)
	defer dst.Deallocate()
	var runs []animRun
	for tt := 0.0; tt < sc.len; tt += sc.step {
		var rec []animHit
		animTick, animN = ebiten.Tick(), 0 // (the "busy" count of this frame only)
		animTextRec = &rec
		sc.draw(g, dst, tt)
		animTextRec = nil
		var txt []string
		seen := map[string]bool{}
		for _, h := range rec {
			if !seen[h.text] {
				seen[h.text] = true
				txt = append(txt, h.kind+":"+h.text)
			}
		}
		sort.Strings(txt)
		key := strings.Join(txt, "|")
		if n := len(runs); n > 0 && strings.Join(runs[n-1].texts, "|") == key {
			runs[n-1].b = tt + sc.step
			continue
		}
		runs = append(runs, animRun{tt, tt + sc.step, txt})
	}
	return runs
}

// TestAnimOneTextAtATime: every animation, drawn frame by frame (1 and 2 players), never has two reading texts on the
// screen at once, and every text stays on the screen at least the time to read it (readtime.go).
func TestAnimOneTextAtATime(t *testing.T) {
	defer func() { animTextRec = nil }()
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		for _, sc := range animScenes(two) {
			if only := os.Getenv("PH_ANIM_ONLY"); only != "" && !strings.Contains(sc.name, only) { // (to look at one scene)
				continue
			}
			runs := animScan(t, g, sc)
			for _, r := range runs {
				if len(r.texts) > 1 {
					t.Errorf("%s: %.2f-%.2f: %d texts at once: %q", sc.name, r.a, r.b, len(r.texts), r.texts)
				}
			}
			for _, it := range animItems(runs) {
				if got, need := sc.clk.span(it.a, it.b), readNeed(it.text); got+0.08 < need {
					t.Errorf("%s: %q stays %.2f s (needs %.2f s)", sc.name, it.text, got, need)
				}
			}
		}
	}
}

// the texts that each animation shows (for the report: nothing is asserted)
func TestAnimShownReport(t *testing.T) {
	defer func() { animTextRec = nil }()
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		for _, sc := range animScenes(two) {
			var sb strings.Builder
			n := 0
			for _, it := range animItems(animScan(t, g, sc)) {
				fmt.Fprintf(&sb, "   SHOWN %-7s %5.2f-%5.2f %q\n", it.kind, it.a, it.b, it.text)
				n++
			}
			t.Logf("SCENE %s: %d texts\n%s", sc.name, n, sb.String())
		}
	}
}

type animItem struct {
	kind, text string
	a, b       float64 // window, timeline seconds
}

// animItems: the texts of a scene with their window (first and last frame they are drawn).
func animItems(runs []animRun) []animItem {
	var out []animItem
	idx := map[string]int{}
	for _, r := range runs {
		for _, x := range r.texts {
			if i, ok := idx[x]; ok && math.Abs(out[i].b-r.a) < 1e-6 {
				out[i].b = r.b
				continue
			}
			k := strings.Index(x, ":")
			idx[x] = len(out)
			out = append(out, animItem{x[:k], x[k+1:], r.a, r.b})
		}
	}
	return out
}

// TestMurfxTipNeverFlashes (K210, v1.9.210): Murrey's top line, for EVERY party the trips go to (1 and 2 players: car, boat, balloon,
// rocket and the helicopter arrival), is either not shown or shown in one piece: never next to another text and for at least the
// time to read it (it used to flash for 0.05-0.5 s in the gaps between balloons).
func TestMurfxTipNeverFlashes(t *testing.T) {
	defer func() { animTextRec = nil; murfxPlan = murfxPlanT{} }()
	shown, total := 0, 0
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		for _, sc := range animScenes(two) {
			if !strings.HasPrefix(sc.name, "car") && !strings.HasPrefix(sc.name, "boat") && !strings.HasPrefix(sc.name, "balloon") &&
				!strings.HasPrefix(sc.name, "rocket") && !strings.HasPrefix(sc.name, "arrival") {
				continue
			}
			for i := range campaignLevels {
				if campaignRetired(i) || i%7 != 0 { // (a sample of the parties: each one costs a look ahead)
					continue
				}
				if _, ok := murfxTipOf(campaignLevels[i].icon); !ok {
					continue
				}
				murfxPlan = murfxPlanT{}
				dst := ebiten.NewImage(screenW, screenH)
				sc.draw(g, dst, 0)
				dst.Deallocate()
				if g.inter != nil {
					g.inter.next = i
				}
				murfxPlan = murfxPlanT{}
				runs := animScan(t, g, sc)
				total++
				got := false
				for _, r := range runs {
					if len(r.texts) > 1 {
						t.Errorf("%s -> %d: %.2f-%.2f: %q", sc.name, i, r.a, r.b, r.texts)
					}
				}
				for _, it := range animItems(runs) {
					if it.kind != "tip" {
						continue
					}
					got = true
					if span, need := sc.clk.span(it.a, it.b), readNeed(it.text); span+0.08 < need {
						t.Errorf("%s -> %d: the line %q stays %.2f s (needs %.2f s)", sc.name, i, it.text, span, need)
					}
				}
				if got {
					shown++
				}
			}
		}
	}
	t.Logf("the line is shown on %d of %d trips", shown, total)
	if shown == 0 {
		t.Error("Murrey's line never comes up")
	}
}

// SKATE210 (v1.9.210): the line DOES come up: on EVERY party, in the car and in the rocket with 1 and 2 players, and in the
// helicopter arrival of 1 player, whole (never next to another text, long enough to be read), in Spanish and English.
func TestMurfxTipComesUp(t *testing.T) {
	defer func() { animTextRec = nil; murfxPlan = murfxPlanT{} }()
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		g := layerGame(t, two)
		for _, sc := range animScenes(two) {
			kind := strings.Fields(sc.name)[0]
			if kind != "car" && kind != "rocket" && !(kind == "arrival" && !two) {
				continue
			}
			for _, lang := range []string{"es", "en"} {
				uiLang = lang
				// every phrase fits the free stretch of this screen
				murfxPlan = murfxPlanT{}
				dst := ebiten.NewImage(screenW, screenH)
				sc.draw(g, dst, 0)
				var from, to float64
				if kind == "arrival" {
					sc.draw(g, dst, arrTravel+1)
					from, to = murfxPlan.from, murfxPlan.to
				} else {
					from, to = murfxPlan.from, murfxPlan.to
				}
				dst.Deallocate()
				if from < 0 {
					t.Errorf("%s [%s]: the line has no window", sc.name, lang)
					continue
				}
				for i, p := range murfxTipTxt {
					if (murfxTipIcon[i] == "jurassic") != (kind == "arrival") {
						continue
					}
					if need := readNeed(murfxTipLine(p)); sc.clk.span(from, to) < need {
						t.Errorf("%s [%s]: %q needs %.2f s, the window has %.2f", sc.name, lang, murfxTipLine(p), need, sc.clk.span(from, to))
					}
				}
				// and it is really drawn there, alone
				mid := (from + to) / 2
				var rec []animHit
				animTick, animN = ebiten.Tick(), 0
				animTextRec = &rec
				img := ebiten.NewImage(screenW, screenH)
				sc.draw(g, img, mid)
				img.Deallocate()
				animTextRec = nil
				if len(rec) != 1 || rec[0].kind != "tip" {
					t.Errorf("%s [%s]: at %.2f the texts are %v", sc.name, lang, mid, rec)
				}
			}
		}
	}
}
