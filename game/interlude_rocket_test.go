package game

import (
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestRocketInterludeAfterParty23(t *testing.T) {
	g := testGame()
	builtinLevels()
	disco := campaignIdx("festival") // the last row before the space station (v1.7.0: the COMISARÍA; it was the pirate ship)
	if k, ok := g.interludeAfter(disco); !ok || k != interRocket || campaignSlotOf(disco) != campaignShown()-2 {
		t.Fatal("after the COMISARÍA (row 24, the last before the space station) there must be the rocket interlude")
	}
	for _, i := range []int{campaignIdx("pirate"), campaignIdx("grave"), campaignIdx("disco70"), campaignIdx("roof"), campaignIdx("cake"), campaignIdx("station")} { // (the train station has the boat since v1.9.207)
		if _, ok := g.interludeAfter(i); ok {
			t.Errorf("level %d should not have an interlude", i)
		}
	}
	g.markSeen("seen_interlude20")
	if _, ok := g.interludeAfter(disco); ok {
		t.Error("the rocket interlude shows again after being seen")
	}
	// the other two are not affected
	if _, ok := g.interludeAfter(campaignAtSlot(interCarRow)); !ok {
		t.Error("seeing the rocket marked the car interlude as seen")
	}
}

func TestRocketInterludeIsListed(t *testing.T) {
	g := testGame()
	debugSnap = nil
	if sceneList[sceneInter3].key != "seen_interlude20" {
		t.Fatal("the scene is not keyed by seen_interlude20")
	}
	if g.sceneUnlocked(sceneInter3) {
		t.Error("locked scene open without being seen")
	}
	if g.sceneName(sceneInter3) != "¿ESTO ES UN BARRIL?" || g.sceneText(sceneInter3) == "" {
		t.Error("the locked label and its hint are missing")
	}
	g.markSeen("seen_interlude20")
	if !g.sceneUnlocked(sceneInter3) || g.sceneName(sceneInter3) != "INTERLUDIO: CORREOS ESPACIALES" {
		t.Error("the scene stays locked after being seen")
	}
	// the memories are the last five parties of the campaign, all of them beaten before the interlude
	pl := interludePlaces(interRocket)
	if len(pl) != 5 || pl[0] != campaignIdx(mazeIcon) || pl[4] != campaignIdx("festival") { // (v1.9.3: rows 21-25)
		t.Errorf("memories: %v", pl)
	}
}

func TestRocketTimeline(t *testing.T) {
	if !(rkScrollEnd < rkStop && rkGuard < rkStop && rkStop < rkAsk && rkAsk < rkTicket && rkTicket < rkLook && rkLook < rkCard &&
		rkCard < rkStamp && rkStamp < rkPum && rkPum < rkPass && rkPass < rkBoard && rkBoard+0.9 < rkCount0 &&
		rkCount0+5*rkTick0 <= rkLift && rkLift < rkSpace && rkSpace < rkLoop && rkLoop < rkRoll && rkRoll < rkTumble &&
		rkTumble < rkDock && rkDock < rkHit && rkHit < rkFade && rkFade < rocketLen) {
		t.Fatal("the rocket timeline is out of order")
	}
	// v1.9.1: its clock runs at rateInterRkt so that every caption can be read (readtime.go): about 39 s on the screen
	if real := rocketLen / rateInterRkt; real < 20 || real > 42 {
		t.Errorf("the interlude lasts %.1f s: it must be 20-42 s", real)
	}
	// the walk is one constant pace: the hero ends exactly where the guard waits for him
	g := testGame()
	if x, _, _ := g.rocketHeroPos(rkStop); x != rkHeroX {
		t.Errorf("the hero stops at %.1f, not at %.1f", x, rkHeroX)
	}
	for _, c := range [][2]float64{{0.5, 1.5}, {2, 3}, {4, 4.9}, {5.1, 5.9}} {
		d := (rocketDist(c[1]) - rocketDist(c[0])) / (c[1] - c[0])
		if math.Abs(d-rkWalkV) > 1e-6 {
			t.Errorf("the pace between %.1f and %.1f is %.1f, not %.1f", c[0], c[1], d, rkWalkV)
		}
	}
	if rocketHeight(rkLift-1) != 0 || rocketCam(rkLift+0.5) != 0 {
		t.Error("it moves before the lift off")
	}
	prev := -1.0
	for x := 0.0; x <= rocketLen; x += 0.05 {
		h := rocketHeight(x)
		if h < prev {
			t.Fatalf("the rocket goes down at %.2f", x)
		}
		prev = h
	}
	if rocketHeight(rkSpace) < 600 {
		t.Error("it is not high enough to be in space when the free flight starts")
	}
}

// the flight: it never leaves the screen (with a margin), it makes a full loop, rolls and tumbles, and it ends in the port
func TestRocketFlightPath(t *testing.T) {
	var rotMin, rotMax, sqMin float64
	sqMin = 1
	for x := rkSpace; x <= rocketLen; x += 1.0 / 60 {
		px, py, rot, sq, sc := rocketPose(x)
		if px < 80 || px > 880 || py < 90 || py > 450 {
			t.Fatalf("t=%.2f: the rocket is at %.0f,%.0f, too close to the edge", x, px, py)
		}
		if sc < rkFlyScale-1e-9 || sc > 1+1e-9 {
			t.Fatalf("t=%.2f: scale %.2f", x, sc)
		}
		rotMin, rotMax = math.Min(rotMin, rot), math.Max(rotMax, rot)
		sqMin = math.Min(sqMin, sq)
	}
	if rotMin > -2*math.Pi+0.1 {
		t.Errorf("the loop is not complete (min rotation %.2f)", rotMin)
	}
	if rotMax < 2*math.Pi {
		t.Errorf("no somersault (max rotation %.2f)", rotMax)
	}
	if sqMin > -0.9 {
		t.Errorf("no barrel roll (min squash %.2f)", sqMin)
	}
	// it is continuous: no jump of more than 12 px between two frames
	px, py, _, _, _ := rocketPose(rkSpace)
	for x := rkSpace + 1.0/60; x <= rocketLen; x += 1.0 / 60 {
		nx, ny, _, _, _ := rocketPose(x)
		if math.Hypot(nx-px, ny-py) > 14 {
			t.Fatalf("t=%.2f: the rocket jumps %.1f px in one frame", x, math.Hypot(nx-px, ny-py))
		}
		px, py = nx, ny
	}
	hx, hy, _, _, _ := rocketPose(rkHit + 1)
	if math.Abs(hx-rkHitX) > 2 || math.Abs(hy-rkPortY) > 4 {
		t.Errorf("it does not rest in the port: %.1f,%.1f", hx, hy)
	}
	// where the roof scene ends it is where the flight starts (no cut)
	sx, sy, _, _, ss := rocketPose(rkSpace)
	if sx != rkX || ss != 1 || math.Abs(sy-(rkBase-170-110)) > 1 {
		t.Errorf("the flight starts at %.1f,%.1f scale %.2f, not where the climb ends", sx, sy, ss)
	}
}

// one key skips it (the usual interlude needs two), and after the end the next party starts without touching the save
func TestRocketSkipAndEnd(t *testing.T) {
	g := auditGame(t)
	oldFrozen := progressFrozen
	progressFrozen = true
	t.Cleanup(func() { progressFrozen = oldFrozen })
	t.Cleanup(func() { navFake = nil })
	if got := rocketSkipHint(); got == "" {
		t.Error("no skip hint")
	}
	for _, mode := range []string{"skip", "end"} {
		g.startInterlude(interRocket, 5)
		for len(g.inter.bgs) < len(interludePlaces(interRocket)) {
			g.inter.bgs = append(g.inter.bgs, ebiten.NewImage(8, 8))
		}
		in := g.inter
		if mode == "skip" {
			in.t = 3
			// one press of the confirm key: finished
			navFake = map[Action]bool{actConfirm: true}
			g.updateInterlude()
			navFake = nil
			if g.inter != nil {
				t.Fatal("one press must skip the rocket interlude")
			}
			continue
		}
		frames := 0
		for g.inter != nil && frames < 60*60 {
			g.updateInterlude()
			frames++
		}
		if g.inter != nil {
			t.Fatal("the rocket interlude never ends")
		}
		if s := float64(frames) / 60; s < rocketLen/rateInterRkt-0.2 || s > rocketLen/rateInterRkt+0.2 {
			t.Errorf("it took %.1f s", s)
		}
	}
}

// the music of the rocket and its memories fit together: same tempo and the same length, so the cross-fade is in step
func TestRocketMusicIsInStep(t *testing.T) {
	a, b := songs[ambRocket], songs[ambMemC]
	if a.bpm != b.bpm || a.bars != b.bars || a.bpm == 0 {
		t.Fatalf("rocket %v bpm x %d bars, memories %v x %d", a.bpm, a.bars, b.bpm, b.bars)
	}
	if sceneMusicCount != sceneRocketN || sceneRocketN != 7 {
		t.Errorf("the rocket song must be file number 7 (it is %d, count %d)", sceneRocketN, sceneMusicCount)
	}
	found := 0
	for _, k := range ambientKinds {
		if k == ambRocket || k == ambMemC {
			found++
		}
	}
	if found != 2 {
		t.Error("the tunes are not in the list that is built in the background")
	}
}

// the guard of the roof is drawn solid
func TestRocketGuardIsSolid(t *testing.T) {
	sp := guardSpec(rand.New(rand.NewSource(77)))
	for _, vw := range []int{vFront, vSide, vBack} {
		b := genChar(&sp, vw, poseFor(AnimIdle, 0))
		op, soft := opaqueCount(b)
		if op < 100 {
			t.Errorf("view %d: only %d opaque pixels", vw, op)
		}
		_ = soft
	}
}

// the redesigned rocket: it is drawn at every moment of the sequence without panics, in 1P and 2P, and its
// footprint stays inside the 960x540 canvas where it sits on the roof. (Not checked here: how it looks.)
func TestRocketBodyDrawsInsideCanvas(t *testing.T) {
	g := auditGame(t) // fonts and px, no window
	oldPx := px
	if px == nil {
		px = ebiten.NewImage(1, 1)
		px.Fill(color.White)
	}
	t.Cleanup(func() { px = oldPx })
	x0, y0, x1, y1 := rocketBox()
	if x0 != math.Round(x0) || y0 != math.Round(y0) || x1 <= x0 || y1 <= y0 {
		t.Fatalf("bad box %v %v %v %v", x0, y0, x1, y1)
	}
	if rkX+x0 < 0 || rkX+x1 > 960 || rkBase+y0 < 0 {
		t.Errorf("the rocket on its pad leaves the canvas: x %.0f..%.0f top %.0f", rkX+x0, rkX+x1, rkBase+y0)
	}
	if rkBase+y1 > 540 {
		t.Errorf("the rocket base is below the canvas")
	}
	for _, two := range []bool{false, true} {
		c := ebiten.NewImage(960, 540)
		for _, tt := range []float64{rkGuard, rkBoard + 2, rkCount0 + 1, rkPum + 0.2, rkCount0 + 2.5, rkLift + 0.3, rkLift + 3} {
			in := &interState{kind: interRocket, t: tt, two: two}
			g.drawRocketBody(c, in, rkX, rkBase-rocketHeight(tt), func() {})
			g.drawRocketBody(c, in, rkX, rkBase, nil)
		}
		c.Deallocate()
	}
	// the shading tones go from light to dark and the colour mix is exact at its ends
	tones := [4]uint32{1, 2, 3, 4}
	if rkShade(0.15, tones) != 1 || rkShade(0.95, tones) != 4 || rkLerp(0x000000, 0xffffff, 1) != 0xffffff || rkLerp(0x102030, 0x102030, 0.5) != 0x102030 {
		t.Error("shade/lerp helpers are wrong")
	}
}
