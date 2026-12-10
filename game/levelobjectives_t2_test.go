package game

import (
	"testing"
)

// helpers of the TANDA 2 tests (rows of objCases in levelobjectives_test.go)

func t2Props(g *Game, name string) []*Prop {
	var out []*Prop
	for _, p := range g.lvl.Props {
		if p.Name == name && !p.gone {
			out = append(out, p)
		}
	}
	return out
}

// t2Guest: a plain living guest of the party, moved to p.
func t2Guest(t *testing.T, g *Game, p Vec, skip ...*Guest) *Guest {
	t.Helper()
next:
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.py != nil {
			continue
		}
		for _, s := range skip {
			if s == gu {
				continue next
			}
		}
		gu.pos = p
		return gu
	}
	t.Fatal("no free guest")
	return nil
}

// Every TANDA 2 objective can be done in its campaign level: the actors and traps it needs are there and can be
// reached, the zones it reads are where the level puts them, and the head count stays under the cap (70).
func TestObjT2LevelsHaveWhatTheyNeed(t *testing.T) {
	g := medalGame(t)
	for _, key := range []string{"snow", "roof", "highway", "italy", "train", "cake", "disco70", "pirate", "station"} {
		for try := 0; try < 3; try++ {
			objArm(t, g, key)
			if g.total > totalCapOne || len(g.guests)+len(g.guards) > totalCapOne+8 {
				t.Errorf("%s: total %d guests %d guards %d", key, g.total, len(g.guests), len(g.guards))
			}
			switch key {
			case "snow":
				g.updateVenueActs(0.05)
				b := va.ball
				if !b.wait || b.on || b.y != objBallY || b.x < objBallMinX || b.x > objBallMaxX {
					t.Fatalf("snow: the ball does not wait up the slope: %+v", b)
				}
				if !t1Reachable(g, Vec{b.x, b.y + 14}) {
					t.Errorf("snow: nobody can reach the ball at x %.0f", b.x)
				}
			case "roof":
				fb := t2Props(g, "fusebox")
				if len(fb) != 1 || fb[0].K.Trap != "electric" || len(g.lvl.Pools) == 0 || !t1Reachable(g, Vec{fb[0].X, fb[0].Y + 10}) {
					t.Errorf("roof: fuse boxes %d, pools %d", len(fb), len(g.lvl.Pools))
				}
			case "highway":
				if g.objStarsOver() {
					t.Error("highway: failed at the start")
				}
			case "italy":
				arena := Vec{italyColos.X - 40, italyColos.Y + 10}
				if !inItalyArena(arena) || inItalyArena(Vec{italyColos.X, italyColos.Y + colosRY + 4}) || !t1Reachable(g, arena) {
					t.Error("italy: the arena zone is wrong or cannot be reached")
				}
				djIn := false
				for _, gu := range g.guests {
					djIn = djIn || gu.perf == "dj" && inItalyArena(gu.pos)
				}
				inRoam := false
				for _, r := range g.lvl.Def.Roam {
					inRoam = inRoam || inItalyArena(r.Center())
				}
				if !djIn || !inRoam {
					t.Errorf("italy: dj in the arena %v, guests walk there %v", djIn, inRoam)
				}
			case "train":
				r := g.objFloorRect("rails", Rect{})
				crossing := Vec{480, 294}
				if r != trainRails || !r.Has(crossing.X, crossing.Y) || !t1Reachable(g, crossing) {
					t.Errorf("train: rails %v (want %v), crossing reachable %v", r, trainRails, t1Reachable(g, crossing))
				}
			case "cake": // the OKTOBERFEZT: places to drink (bars, stalls, buffet, long tables) that can be reached
				spots, tables := 0, 0
				for _, p := range g.lvl.Props {
					if p.K.UseKind != "drink" {
						continue
					}
					for _, u := range p.K.Use {
						if t1Reachable(g, Vec{p.X + u.X, p.Y + u.Y}) {
							spots++
							if p.Name == "okt_table" {
								tables++
							}
						}
					}
				}
				if spots < 16 || tables < 8 || len(t2Props(g, "bombcake")) != 0 {
					t.Errorf("cake: %d reachable places to drink (%d at the long tables), want >= 16 (8); no exploding cake", spots, tables)
				}
			case "disco70":
				if len(g.lvl.Def.Dance) == 0 || !t1Reachable(g, g.lvl.Def.Dance[0].Center()) {
					t.Error("disco70: no dance floor to reach")
				}
			case "pirate":
				cs := t2Props(g, objCannonProp)
				if len(cs) < 3 {
					t.Errorf("pirate: %d cannons", len(cs))
				}
				for _, c := range cs {
					if c.K.Trap != "explode" || !t1Reachable(g, Vec{c.X, c.Y + 12}) {
						t.Errorf("pirate: cannon at %.0f,%.0f not a trap or unreachable", c.X, c.Y)
					}
				}
			case "station":
				z := zgLive
				if z == nil || z.lvl != g.lvl || len(z.at) < 2 || g.twistID() != "zerog" {
					t.Fatalf("station: no zero gravity armed (%v)", z)
				}
				starts := 0
				for g.time = 0; g.time < 400; g.time += 0.1 {
					was := z.on()
					z.tick(g, 0.1)
					if z.on() && !was {
						starts++
					}
				}
				if starts != len(objZgAt) || z.ended != len(objZgAt) {
					t.Errorf("station: %d zero gravity episodes, want %d", starts, len(objZgAt))
				}
				g.time = 0
			}
		}
	}
	// without the objective nothing is forced: no exploding cake in the OKTOBERFEZT, the ball keeps its old dice
	g.obj = nil
	g.loadLevel(campaignIdx("cake"))
	if n := len(t2Props(g, "bombcake")); n != 0 {
		t.Errorf("cake without the objective: %d cakes at the start", n)
	}
	g.loadLevel(campaignIdx("snow"))
	g.mode = ModePlay
	g.updateVenueActs(0.05)
	if va != nil && va.ball.wait {
		t.Error("snow without the objective: the ball waits for the player")
	}
}

// The real hooks: traps, kills, dancing, the arena, zero gravity, the tracks, the stars and the snowball.
func TestObjT2Hooks(t *testing.T) {
	g := medalGame(t)

	// ROOFTOP: the fuse box kills who is in the pool; it reloads objReloadSecs later
	objArm(t, g, "roof")
	fb := t2Props(g, "fusebox")[0]
	pool := g.lvl.Pools[0]
	in := t2Guest(t, g, pool.Center())
	out := t2Guest(t, g, Vec{pool.X - 60, pool.Y + 20}, in)
	g.triggerTrap(fb)
	if !in.dead || out.dead || g.objCount(objZapK) < 1 || !fb.used { // swimmers already in the pool count too
		t.Fatalf("roof: in %v out %v zap %d used %v", in.dead, out.dead, g.objCount(objZapK), fb.used)
	}
	g.time += objReloadSecs - 1
	g.objT2Tick()
	if !fb.used {
		t.Error("roof: reloaded too soon")
	}
	g.time += 2
	g.objT2Tick()
	if fb.used || fb.armed {
		t.Error("roof: the fuse box did not reload")
	}

	// OKTOBERFEZT (icon "cake"): the players' kills of drinking guests only
	objArm(t, g, "cake")
	dr := t2Guest(t, g, g.p.pos)
	dr.state = gDrink
	g.killGuest(dr, true)
	idle := t2Guest(t, g, g.p.pos)
	idle.state = gIdle
	g.killGuest(idle, true)
	notMine := t2Guest(t, g, g.p.pos)
	notMine.state = gDrink
	g.killGuest(notMine, false)
	if n := g.objCount(objDrinkK); n != 1 {
		t.Errorf("cake: %d drinking kills, want 1 (the player's, of a drinker)", n)
	}

	// BARCO PIRATA: a cannon's dead count, the dynamite's do not
	objArm(t, g, "pirate")
	can := t2Props(g, objCannonProp)[0]
	t2Guest(t, g, Vec{can.X, can.Y - 8})
	g.triggerTrap(can)
	nc := g.objCount(objCannonK)
	if nc < 1 {
		t.Fatal("pirate: the cannon killed nobody for the objective")
	}
	if dy := t2Props(g, "pdynamite"); len(dy) > 0 {
		t2Guest(t, g, Vec{dy[0].X, dy[0].Y - 8})
		g.triggerTrap(dy[0])
		if g.objCount(objCannonK) != nc {
			t.Error("pirate: the dynamite counted as a cannon")
		}
	}
	// somebody else's kill (not the player's) never counts
	gu := t2Guest(t, g, Vec{can.X, can.Y})
	g.killGuest(gu, false)
	if g.objCount(objCannonK) != nc {
		t.Error("pirate: a kill that was not the player's counted")
	}

	// ITALIA: inside the ring only
	objArm(t, g, "italy")
	g.killGuest(t2Guest(t, g, Vec{italyColos.X - 40, italyColos.Y + 10}), true)
	g.killGuest(t2Guest(t, g, Vec{200, 300}), true)
	g.killGuest(t2Guest(t, g, Vec{italyColos.X, italyColos.Y}), false)
	if n := g.objCount(objArenaK); n != 1 {
		t.Errorf("italy: %d arena kills, want 1", n)
	}

	// DISCO SETENTERA: dancing guests only
	objArm(t, g, "disco70")
	d := t2Guest(t, g, g.lvl.Def.Dance[0].Center())
	d.state = gDance
	g.killGuest(d, true)
	w := t2Guest(t, g, g.lvl.Def.Dance[0].Center())
	w.state = gDanceWith
	g.killGuest(w, true)
	s := t2Guest(t, g, g.lvl.Def.Dance[0].Center())
	s.state = gIdle
	g.killGuest(s, true)
	if n := g.objCount(objDanceK); n != 2 {
		t.Errorf("disco70: %d dancing kills, want 2", n)
	}

	// ESTACIÓN ESPACIAL: only while the gravity is gone
	objArm(t, g, "station")
	g.killGuest(t2Guest(t, g, g.p.pos), true)
	zgLive.phase = zgFloat
	g.killGuest(t2Guest(t, g, g.p.pos), true)
	zgLive.phase = zgAlarm
	g.killGuest(t2Guest(t, g, g.p.pos), true)
	zgLive.phase = zgWait
	if n := g.objCount(objZeroGK); n != 2 {
		t.Errorf("station: %d zero gravity kills, want 2", n)
	}

	// ESTACIÓN DE TREN: the players' bodies on the rails, once each, not while carried
	objArm(t, g, "train")
	g.killGuest(t2Guest(t, g, Vec{480, 294}), true) // killed on the crossing
	g.objT2Tick()
	g.killGuest(t2Guest(t, g, Vec{200, 400}), true) // killed on the platform, then dropped on the tracks
	g.killGuest(t2Guest(t, g, Vec{260, 400}), false)
	g.objT2Tick()
	var mineB, otherB *Body
	for _, b := range g.bodies {
		if b.pos == (Vec{200, 400}) {
			mineB = b
		}
		if b.pos == (Vec{260, 400}) {
			otherB = b
		}
	}
	if g.objCount(objRailK) != 1 || mineB == nil || otherB == nil {
		t.Fatalf("train: %d on the rails after one kill on the crossing", g.objCount(objRailK))
	}
	mineB.pos, mineB.carried = Vec{470, 290}, true
	otherB.pos = Vec{490, 300}
	g.objT2Tick()
	if g.objCount(objRailK) != 1 {
		t.Error("train: a carried body or a body that is not the player's counted")
	}
	mineB.carried = false
	g.objT2Tick()
	g.objT2Tick()
	if g.objCount(objRailK) != 2 {
		t.Errorf("train: %d after dropping the body on the tracks, want 2", g.objCount(objRailK))
	}

	// AUTOPISTA: objHeatMax found bodies of the player fail it (since v1.9.212; the stars are the police type of the screen)
	objArm(t, g, "highway")
	g.stars, g.starFloor, g.policeCalled = 2, 2, true
	if g.objStarsOver() {
		t.Error("highway: 2 stars fail it")
	}
	g.locatedN = objHeatMax
	g.objTick()
	if g.obj.state != rsFailed {
		t.Error("highway: objHeatMax located kills do not fail it")
	}
	g.locatedN, g.stars, g.starFloor, g.policeCalled = 0, 0, 0, false

	// ESTACIÓN DE ESQUÍ: the ball waits, the player pushes it, its dead are his; then the next one waits
	objArm(t, g, "snow")
	g.updateVenueActs(0.05)
	b := &va.ball
	g.p.pos = Vec{b.x + 12, b.y + 10}
	if !g.objBallCanPush(va, g.p) {
		t.Fatal("snow: the player next to the ball cannot push it")
	}
	g.p.pos = Vec{b.x + 200, b.y + 200}
	if g.objBallInteract(g.p) {
		t.Fatal("snow: pushed from far away")
	}
	g.p.pos = Vec{b.x + 12, b.y + 10}
	x := b.x
	victims := []*Guest{t2Guest(t, g, Vec{x, 200})}
	victims = append(victims, t2Guest(t, g, Vec{x + 4, 320}, victims...))
	traps := g.run.total(kcTrap)
	if !g.objBallInteract(g.p) || !b.on || b.wait {
		t.Fatalf("snow: push failed %+v", *b)
	}
	g.p.pos = Vec{x + 300, 400}
	for i := 0; i < 400 && !b.done; i++ {
		g.vaBallStep(va, 0.05)
	}
	if !victims[0].dead || !victims[1].dead || g.objCount(objBallK) < 2 || g.run.total(kcTrap)-traps < 2 {
		t.Fatalf("snow: victims %v %v, ball kills %d, trap kills %d", victims[0].dead, victims[1].dead, g.objCount(objBallK), g.run.total(kcTrap)-traps)
	}
	for i := 0; i < int(objBallNext/0.05)+4; i++ {
		g.time += 0.05
		g.vaBallStep(va, 0.05)
	}
	if !b.wait {
		t.Error("snow: no next ball up the slope")
	}
}
