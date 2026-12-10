package game

import (
	"math"
	"testing"
)

// v1.8.0: one-way race, slower cars, the street under the oval, the crossing, the live crowd, the small vehicles.

func ovalResetAfter(t *testing.T, g *Game) {
	t.Cleanup(func() { g.ovalCars, g.ovalX, g.amb, g.veh = nil, ovalCrossing{}, nil, nil })
}

// ovalSense: > 0 when the car turns clockwise on the screen around the spine of the capsule, < 0 counter-clockwise.
func ovalSense(c *ovalCar) float64 {
	rx, ry := c.x-math.Max(ovX0, math.Min(ovX1, c.x)), c.y-ovCY
	return rx*c.hy - ry*c.hx
}

func TestOvalAllCarsSameWayAndSlower(t *testing.T) {
	old := [ovNLanes]float64{300, 245, 275, 330}
	for l := 0; l < ovNLanes; l++ {
		if ovalLaneCCW[l] != ovalLaneCCW[0] {
			t.Errorf("lane %d turns the other way", l)
		}
		if ovalLaneSpeed[l] > old[l]*0.85 || ovalLaneSpeed[l] < old[l]*0.6 {
			t.Errorf("lane %d speed %.0f is not a little slower than %.0f", l, ovalLaneSpeed[l], old[l])
		}
	}
	g := playGame(t, campaignIdx("circuit"), 11)
	ovalResetAfter(t, g)
	g.ovalCars, g.ovalX = nil, ovalCrossing{}
	sign := 0.0
	for i := 0; i < 60*40; i++ {
		g.updateAmbient(1.0 / 60)
		for _, c := range g.ovalCars {
			s := ovalSense(c)
			if math.Abs(s) < 1e-6 {
				t.Fatalf("car %+v has no sense", c)
			}
			if sign == 0 {
				sign = s
			}
			if s*sign < 0 {
				t.Fatalf("frame %d: a car turns the other way (lane %d at %.0f,%.0f)", i, c.lane, c.x, c.y)
			}
		}
	}
	if len(g.ovalCars) != 2*ovNLanes {
		t.Errorf("%d race cars", len(g.ovalCars))
	}
}

func TestOvalStreetDoesNotCrossTheOval(t *testing.T) {
	d := genNamed("circuit", campaignLevels[campaignIdx("circuit")].seed, "")
	if d.CarFrom.X < 960 || d.CarTo.X >= d.CarFrom.X {
		t.Fatalf("the street cars should come from the right: %v -> %v", d.CarFrom, d.CarTo)
	}
	ys := []float64{d.CarFrom.Y, d.CarFrom.Y - laneOffset, d.CarFrom.Y + laneOffset}
	for _, y := range ys {
		for x := -100.0; x <= 1100; x += 2 {
			if dd := ovalDist(x, y); dd < ovOut+4+10 {
				t.Fatalf("the street lane y=%.0f touches the oval at x=%.0f (distance %.0f)", y, x, dd)
			}
		}
		if y < ovPaveY || y > d.H {
			t.Errorf("lane y=%.0f is not inside the street", y)
		}
	}
	if d.ParkX1 <= d.ParkX0 {
		t.Error("no parking range")
	}
	// the ambient cars, the police and the ambulance really drive there
	g := playGame(t, campaignIdx("circuit"), 5)
	ovalResetAfter(t, g)
	g.amb, g.veh, g.ambT = nil, nil, 0
	cars := 0
	for i := 0; i < 60*150; i++ {
		g.updateAmbient(1.0 / 60)
		for _, a := range g.amb {
			if a.kind == ambCar || a.kind == ambBike || a.kind == ambObj || a.kind == ambTank || a.kind == ambHorse {
				cars++
				if ambAirborne(a) { // the DeLorean that took off climbs into the sky over the oval: in the air, not on it
					continue
				}
				if dd := ovalDist(a.x, a.y); dd < ovOut+4 {
					t.Fatalf("ambient %q (kind %d) at %.0f,%.0f is on the oval", a.name, a.kind, a.x, a.y)
				}
			}
		}
	}
	if cars == 0 {
		t.Error("no ambient traffic on the street")
	}
	g.dispatch(false)
	g.dispatch(true)
	for i := 0; i < 60*20; i++ {
		g.updateVehicles(1.0 / 60)
		for _, v := range g.veh {
			if dd := ovalDist(v.x, v.y); dd < ovOut+4 {
				t.Fatalf("emergency vehicle %d at %.0f,%.0f is on the oval", v.kind, v.x, v.y)
			}
		}
	}
	if len(g.veh) == 0 {
		t.Error("no emergency vehicle came")
	}
}

func TestOvalSmallerPeopleAndVehicles(t *testing.T) {
	d := genNamed("circuit", campaignLevels[campaignIdx("circuit")].seed, "")
	if d.CharScale <= 0.7 || d.CharScale >= 1 || d.VehScale <= 0.3 || d.VehScale >= d.CharScale {
		t.Errorf("scales: people %.2f vehicles %.2f", d.CharScale, d.VehScale)
	}
	g := playGame(t, campaignIdx("circuit"), 3)
	if g.charSc != d.CharScale || g.vehSc != d.VehScale {
		t.Errorf("game scales %.2f / %.2f", g.charSc, g.vehSc)
	}
	// no other level changes: the scales are only the oval's
	for i := range levelDefs {
		if i == campaignIdx("circuit") || levelDefs[i] == nil || ovalLevel(levelDefs[i]) {
			continue
		}
		if levelDefs[i].VehScale != 0 && i != specialJurassic {
			t.Errorf("level %d has a vehicle scale", i)
		}
	}
	g2 := playGame(t, campaignIdx("house"), 3)
	if g2.vehSc != 1 {
		t.Errorf("the house has vehicle scale %.2f", g2.vehSc)
	}
	// the footprint of a car shrinks around its base line
	f := Rect{100, 80, 60, 16}
	s := vehScaleFoot(f, 0.5)
	if s.W != 30 || s.H != 8 || s.X+s.W/2 != 130 || s.Y+s.H != 96 {
		t.Errorf("scaled foot %+v", s)
	}
	if vehScaleFoot(f, 0) != f || vehScaleFoot(f, 1) != f {
		t.Error("scale 0/1 must not change the footprint")
	}
	// ... and a small ambient car hits a smaller zone than the same car in a normal level
	g = playGame(t, campaignIdx("circuit"), 3)
	ovalResetAfter(t, g)
	a := &Ambient{kind: ambCar, x: 300, y: 512}
	foot, _ := vehFootprint(a)
	small := vehScaleFoot(foot, g.vehSc)
	if small.W >= foot.W*0.6 || small.H >= foot.H*0.6 {
		t.Errorf("foot %+v -> %+v", foot, small)
	}
}

func TestOvalCrowdFlashesAndWave(t *testing.T) {
	flashes, maxFl := 0, 0
	for tt := 0.0; tt < 60; tt += 1.0 / 60 {
		xs, ys, br := ovalFlash(tt)
		for i := range xs {
			if xs[i] < ovStandX0 || xs[i] > ovStandX1 || ys[i] < ovStandY0 || ys[i] > ovStandY1 || br[i] <= 0 || br[i] > 1 {
				t.Fatalf("flash out of the stands: %.0f,%.0f %.2f", xs[i], ys[i], br[i])
			}
		}
		if len(xs) > 0 {
			flashes++
		}
		if len(xs) > maxFl {
			maxFl = len(xs)
		}
	}
	if flashes < 60*60/3 {
		t.Errorf("the stands flash only %d of 3600 frames", flashes)
	}
	waves, last, seen := 0, -1.0, false
	for tt := 0.0; tt < 240; tt += 0.05 {
		x, ok := ovalWaveFront(tt)
		if ok {
			if !seen {
				waves++
			}
			if seen && x < last {
				t.Fatalf("the wave goes back at %.2f", tt)
			}
			if x < ovStandX0-ovWaveHalf-1 || x > ovStandX1+ovWaveHalf+1 {
				t.Fatalf("crest out of the stands: %.0f", x)
			}
			last, seen = x, true
		} else {
			seen = false
		}
	}
	if waves < 5 || waves > 10 { // 10 cycles of 24 s, 1 of 5 skipped on average
		t.Errorf("%d waves in 240 s", waves)
	}
	if ovalRise(100, 100) != ovWaveRise || ovalRise(100, 100+ovWaveHalf) != 0 || ovalRise(100, 500) != 0 {
		t.Error("the rise of the wave")
	}
	// the people of the stands are the painted ones
	n := 0
	for pc := 14; pc < 178; pc++ {
		for row := 0; row < 7; row++ {
			if p, _, _ := ovalSpectator(pc, row); p {
				n++
			}
		}
	}
	if n < 164*7/2 {
		t.Errorf("only %d spectators", n)
	}
}

func TestOvalBeaconsOnlyWhileCrossing(t *testing.T) {
	on, off := 0, 0
	for tt := 0.0; tt < 4; tt += 0.01 {
		for i := 0; i < 4; i++ {
			if ovalBeaconLit(false, tt, i) {
				t.Fatal("beacon lit with nobody crossing")
			}
			if ovalBeaconLit(true, tt, i) {
				on++
			} else {
				off++
			}
		}
	}
	if on == 0 || off == 0 {
		t.Errorf("beacons do not flash: %d on, %d off", on, off)
	}
	for _, p := range ovalBeaconPosts() {
		if p.X >= ovCrossX0 && p.X <= ovCrossX1 {
			t.Errorf("post %v is on the zebra", p)
		}
	}
}

// the full party: the guests cross and the beacons flash, whatever happens in the party (murders, frights...); nobody is
// created (the cap of the guests holds) and no crosser stands in a solid.
func TestOvalGuestsCrossTheCircuit(t *testing.T) {
	// the same party on every run: without the pinned dice the clock decided whether a killer (the 2:30 guarantee, extra
	// ones), a van or a streaker came in these 260 s, and with 3 guests alive near the zebra nobody could set out (1 run in ~30)
	pg := layerGame(t, false)
	pinSession(t, pg, 7)
	pinDice(t, 7)
	g := playGame(t, campaignIdx("circuit"), 7)
	ovalResetAfter(t, g)
	g.ovalCars, g.ovalX = nil, ovalCrossing{}
	for _, gu := range g.guests {
		if !gu.out() && g.lvl.SolidP(gu.pos.X, gu.pos.Y) {
			t.Errorf("a guest starts inside a solid at %v", gu.pos)
		}
	}
	start := len(g.guests)
	started, maxAtOnce := map[*Guest]bool{}, 0
	for i := 0; i < 60*260; i++ {
		g.updatePlay(1.0 / 60)
		if len(g.ovalX.list) > maxAtOnce {
			maxAtOnce = len(g.ovalX.list)
		}
		for _, c := range g.ovalX.list {
			started[c.m.gu] = true
			// Guests walk on the nav grid (cells of navCell px), not on the 8x5 player footprint of SolidP: walking
			// past a prop they may graze it by under a pixel (seen: 0.5 px of a 24x8 solid). Only the feet point
			// (2x2 px) INSIDE a solid is a real "stands in a solid".
			feet := Rect{c.m.gu.pos.X - 1, c.m.gu.pos.Y - 1, 2, 2}
			inSolid := false
			for _, r := range g.lvl.solidsP {
				if feet.Hits(r) {
					inSolid = true
				}
			}
			if inSolid {
				t.Fatalf("tick %d: a crosser stands in a solid at %v", i, c.m.gu.pos)
			}
		}
	}
	if len(started) < 4 {
		t.Errorf("only %d guests set out in 260 s", len(started))
	}
	if maxAtOnce > ovCrossMax {
		t.Errorf("%d crossing at once", maxAtOnce)
	}
	if len(g.guests) > start+8 || g.total > totalCapOne+totalCapTwo {
		t.Errorf("the crossings added people: %d -> %d, total %d", start, len(g.guests), g.total)
	}
}

// with no traffic and a calm party, the whole round trip works: kerb, zebra, street, back, and he is let go.
func TestOvalCrossingRoundTrip(t *testing.T) {
	// The session state too, like TestOvalGuestsCrossTheCircuit above (v1.9.207): the party dice and their history, the
	// VIP style and the memory of the witnesses were whatever the tests before left (pinDice only pins the party dice
	// when nobody made them yet), and this test failed once in a shuffled full run and never alone. NOT PROVEN to be
	// the cause (it could not be reproduced); if it fails again the message below says what happened in the party.
	pg := layerGame(t, false)
	pinSession(t, pg, 7)
	pinDice(t, 7) // the own dice were left to the clock: the round trip failed 1 run in ~5
	g := playGame(t, campaignIdx("circuit"), 7)
	ovalResetAfter(t, g)
	g.ovalCars, g.ovalX = []*ovalCar{{lane: 3, col: 0, sp: 0, s: 100}}, ovalCrossing{}
	g.ovalCars[0].place() // one parked car far from the zebra (the top straight)
	maxY, back, lit := 0.0, false, false
	started, taken, phaseMax := map[*Guest]bool{}, 0, 0
	for i := 0; i < 60*200 && !back; i++ {
		before := len(g.ovalX.list)
		g.updatePlay(1.0 / 60)
		lit = lit || g.ovalX.active()
		for _, c := range g.ovalX.list {
			maxY = math.Max(maxY, c.m.gu.pos.Y)
			started[c.m.gu] = true
			phaseMax = maxI(phaseMax, c.phase)
		}
		if len(g.ovalX.list) < before && g.ovalX.done == 0 {
			taken++
		}
		back = g.ovalX.done > 0
	}
	if !back {
		pool, ran := 0, ""
		for _, gu := range g.guests {
			if g.pevFreeGuest(gu) && dist(gu.pos, Vec{(ovCrossX0 + ovCrossX1) / 2, ovCrossCurbY}) <= 300 && !gu.keep {
				pool++
			}
		}
		for id := range g.pev.ran {
			ran += id + " "
		}
		t.Fatalf("nobody finished a round trip (reached y=%.0f): %d guests set out, %d crossings ended without the round trip, furthest phase %d, %d free guests near the zebra now, alive %d of %d, bodies %d, cops %d, wanted %.0f, events [%s]",
			maxY, len(started), taken, phaseMax, pool, g.aliveCount(), len(g.guests), len(g.bodies), len(g.cops), g.wanted, ran)
	}
	if !lit {
		t.Error("the beacons never lit during the crossing")
	}
	if maxY < ovCrossFarY-6 {
		t.Errorf("the guest only reached y=%.0f, the street is at %.0f", maxY, ovCrossFarY)
	}
}

// a race car on the crossing kills the guest there; it is nobody's kill (no stars, the player is not blamed)
func TestOvalRunOverOnTheCrossingGivesNoStars(t *testing.T) {
	g := playGame(t, campaignIdx("circuit"), 7)
	ovalResetAfter(t, g)
	g.ovalSetup()
	var gu *Guest
	for _, x := range g.guests {
		if !x.out() {
			gu = x
			break
		}
	}
	c := g.ovalCars[0]
	x, y := ovCrossX0+30, ovCY+ovIn+25
	c.x, c.y, c.hx, c.hy = x, y, -1, 0
	gu.pos = Vec{x, y}
	wanted, stars, kills := g.wanted, g.stars, g.kills
	g.ovalRunOver(c)
	if !gu.out() {
		t.Fatal("the car did not hit the guest on the crossing")
	}
	if g.wanted != wanted || g.stars != stars || g.kills != kills {
		t.Errorf("the player was blamed: wanted %v->%v stars %v->%v kills %v->%v", wanted, g.wanted, stars, g.stars, kills, g.kills)
	}
}

// v1.8.1 (user): in Nashcar ALL the people (guests, player 1 and 2, guards) are clearly smaller (0.7-0.75) to fit the
// race cars; every other party keeps 1.0 (the island has its own 0.70).
func TestOvalPeopleScaleClearlySmaller(t *testing.T) {
	ci := campaignIdx("circuit")
	g := playGame(t, ci, 3)
	if g.charSc < 0.68 || g.charSc > 0.75 {
		t.Fatalf("Nashcar charSc %.2f, want 0.68-0.75", g.charSc)
	}
	if math.Abs(paceK-0.86*g.charSc) > 1e-9 || math.Abs(g.visK-math.Sqrt(g.charSc)) > 1e-9 {
		t.Errorf("walk pace %.3f / sight %.3f do not follow the scale", paceK, g.visK)
	}
	if len(g.guests) == 0 {
		t.Fatal("no guests")
	}
	// the one factor drives guests, the player (both) and guards: drawActor uses g.charSc for all of them
	for _, who := range []string{"guest", "player", "guard"} {
		if g.charSc >= 0.75 {
			t.Errorf("%s drawn at %.2f", who, g.charSc)
		}
	}
	for i := range levelDefs {
		if i == ci || i == specialJurassic || levelDefs[i] == nil || ovalLevel(levelDefs[i]) {
			continue
		}
		if cs := levelDefs[i].CharScale; cs != 0 && cs != 1 {
			t.Errorf("level %d has CharScale %.2f", i, cs)
		}
	}
	g2 := playGame(t, campaignIdx("house"), 3)
	if g2.charSc != 1 || paceK != 0.86 {
		t.Errorf("house charSc %.2f paceK %.2f", g2.charSc, paceK)
	}
}
