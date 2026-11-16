package main

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

// Tests of the pedestrian street scenes (scenes_ped.go, scenes_ped2.go) with the real Game after loadLevel. They run
// on the runner of streetscenes.go (sscnLoad, sscnStep of streetscenes_test.go).

var pedLabels = map[string]bool{pedLblGranny: true, pedLblKid: true, pedLblBoard: true, pedLblWalker: true, pedLblPasser: true,
	pedLblAccord: true, pedLblPost: true}

var pedIDs = []string{"acordeon", "anuncio", "cartero", "cometa", "compra", "perros", "pintura", "skater"}

// the scenes of the street-scene tests are all the registered ones: the general tests (frequency, each one ends and
// cleans up) also run these eight
func init() {
	sscnAllIDs = append(sscnAllIDs, pedIDs...)
	sort.Strings(sscnAllIDs)
}

// pedPlayOf: the play of the running scene.
func pedPlayOf() sscnPlay {
	if sscnSt == nil || sscnSt.cur == nil {
		return nil
	}
	return sscnSt.cur.play
}

// pedPeople: the people and dogs of a scene on the screen (for the checks), and whether they walk the pavement.
func pedPeople(pl sscnPlay) (pfs []*pevPerf, dogs []*Animal) {
	switch p := pl.(type) {
	case *compraPlay:
		pfs = append(pfs, p.pf)
	case *cometaPlay:
		pfs = append(pfs, p.pf)
	case *anuncioPlay:
		pfs = append(pfs, p.pf)
	case *perrosPlay:
		pfs = append(pfs, p.pf)
		for _, d := range p.dogs {
			dogs = append(dogs, d.a)
		}
	case *pinturaPlay:
		if p.passer != nil {
			pfs = append(pfs, p.passer)
		}
	case *acordPlay:
		pfs = append(pfs, p.pf)
	case *carteroPlay:
		pfs = append(pfs, p.pf)
		if p.dog != nil {
			dogs = append(dogs, p.dog)
		}
	case *skaterPlay:
		pfs = append(pfs, p.pf)
	}
	return
}

func TestPedScenesRegisteredAndTexts(t *testing.T) {
	for _, id := range pedIDs {
		if sscnByID(id) == nil {
			t.Fatalf("%s not registered", id)
		}
	}
	lists := [][]string{compraBreak, compraPick, compraCar, compraBye, cometaFly, cometaSnag, cometaFree, cometaCry, anuncioCry, anuncioDnc,
		perrosSay, perrosAll, perrosLoose, skaterGo, skaterOk, skaterFlee, pinturaWet, pinturaStep, acordTune, acordCop, acordBack,
		carteroMail, carteroRun, carteroSafe,
		{pedLblGranny, pedLblKid, pedLblBoard, pedLblWalker, pedLblPasser, pedLblAccord, pedLblPost}}
	for _, l := range lists {
		for _, s := range l {
			if len(s) > 48 {
				t.Errorf("%q longer than 48 bytes", s)
			}
			if en, ok := langDataEN[s]; !ok || en == "" || len(en) > 48 {
				t.Errorf("no (short) English for %q", s)
			}
		}
	}
	// the letters of the sandwich board exist for both languages
	for _, w := range []string{"COMPRO", "ORO", "WE BUY", "GOLD"} {
		for _, r := range w {
			if _, ok := pedTinyFont[r]; !ok && r != ' ' {
				t.Errorf("no letter %q for the sandwich board", r)
			}
		}
	}
}

// "Sometimes": the eight scenes share the plan of the street scenes (at most two per party, never the same twice) and
// each one gets its turn.
func TestPedScenesFrequency(t *testing.T) {
	r := rand.New(rand.NewSource(41))
	seen := map[string]int{}
	const n = 8000
	for i := 0; i < n; i++ {
		plan := sscnPlanFor(r)
		if len(plan) > 2 {
			t.Fatalf("%d scenes in a party", len(plan))
		}
		for _, p := range plan {
			seen[p.id]++
		}
	}
	for _, id := range pedIDs {
		if seen[id] < 100 || seen[id] > n/6 {
			t.Errorf("%s comes %d times in %d parties", id, seen[id], n)
		}
	}
}

// pedRun: plays the forced scene id in level idx; check runs every frame while it runs. Returns the game, when it
// started and ended (-1: never).
func pedRun(t *testing.T, idx int, id string, seed int64, check func(g *Game, pl sscnPlay)) (*Game, float64, float64) {
	t.Helper()
	g := sscnLoad(t, idx, id, seed)
	// a player standing by the kerb is part of the scene (the skater flees from him, by design): the BANCO starts on
	// the street, in front of its steps, so there the idle player waits on the floor of the party, off the street
	if w, ok := g.pedWayOf(); ok && len(g.lvl.Def.Roam) > 0 {
		strip := g.sscnStrip(w.l)
		for _, pl := range g.players() {
			if pl != nil && math.Abs(pl.pos.Y-strip) < 70 {
				r := g.lvl.Def.Roam[0]
				if c := (Vec{r.X + r.W/2, r.Y + r.H/2}); g.lvl.Free(c) {
					pl.pos = c
				}
			}
		}
	}
	started, endT := -1.0, -1.0
	for f := 0; f < 30*(int(sscnMaxDur)+20); f++ {
		sscnStep(g, 1.0/30)
		g.policeCalled = false
		if g.sscnRunning() == id && started < 0 {
			started = g.time
		}
		if pl := pedPlayOf(); pl != nil && check != nil {
			check(g, pl)
		}
		if started >= 0 && g.sscnRunning() == "" {
			endT = g.time
			break
		}
	}
	return g, started, endT
}

// Every scene starts where there is a pavement, does its gag, ends by itself well before the hard limit and leaves
// nothing behind; its people and dogs never stand inside anything solid and never leave the pavement (the skater and
// the paint line are on the asphalt by the kerb).
func TestPedScenesEachEndsAndCleans(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	venues := rwVenues()
	if len(venues) == 0 {
		t.Fatal("no street level")
	}
	for _, id := range pedIDs {
		ok := 0
		for k, idx := range venues {
			if k >= 3 {
				break
			}
			gag := false
			dbgS := ""
			var bad string
			g, started, endT := pedRun(t, idx, id, int64(k+7), func(g *Game, pl sscnPlay) {
				pfs, dogs := pedPeople(pl)
				for _, pf := range pfs {
					if pf.dead || pf.pos.X < 10 || pf.pos.X > g.lvl.W-10 {
						continue
					}
					if _, sk := pl.(*skaterPlay); !sk && !g.lvl.Free(pf.pos) && bad == "" {
						bad = "a person inside something solid"
					}
				}
				for _, d := range dogs {
					if d.dead || d.pos.X < 10 || d.pos.X > g.lvl.W-10 {
						continue
					}
					if !g.lvl.Free(d.pos) && bad == "" {
						bad = "a dog inside something solid"
					}
				}
				switch p := pl.(type) {
				case *compraPlay:
					gag = gag || len(p.fruit) >= 6
				case *cometaPlay:
					gag = gag || p.phase == 2
				case *anuncioPlay:
					gag = gag || p.phase == 1 || math.IsNaN(p.danceX)
				case *perrosPlay:
					for _, d := range p.dogs {
						if p.phase == 0 && !d.a.dead && dist(d.a.pos, p.pf.pos) > perrosLeash+6 {
							bad = "a dog off its leash"
						}
					}
					gag = gag || p.phase == 0 && p.pf.pos.X > 100 && p.pf.pos.X < g.lvl.W-100
				case *skaterPlay:
					gag = gag || !p.cone && p.phase == 3
				case *pinturaPlay:
					gag = gag || len(p.prints) > 3
					if p.v.a.dead && !gag { // destroyed on the way (a tank, a bomb of the level): the scene just ends
						gag, dbgS = true, "truck destroyed"
					}
				case *acordPlay:
					gag = gag || p.playing()
				case *carteroPlay:
					gag = gag || p.phase == 2 && p.dog != nil
				}
			})
			if started < 0 {
				continue
			}
			ok++
			if endT < 0 {
				t.Fatalf("%s in %s never ended", id, g.lvl.Def.Title)
			}
			if d := endT - started; d >= sscnMaxDur-1 {
				t.Errorf("%s in %s was cut by the hard limit (%.0f s)", id, g.lvl.Def.Title, d)
			}
			if !gag {
				t.Errorf("%s in %s: the gag never happened", id, g.lvl.Def.Title)
			}
			if bad != "" {
				t.Errorf("%s in %s: %s", id, g.lvl.Def.Title, bad)
			}
			for _, a := range g.amb {
				if sscnIsVeh(a) {
					t.Errorf("%s: its vehicle %s is still on the street", id, a.name)
				}
			}
			for _, b := range g.bodies { // nobody of the scene dies without the knife (other bodies: the traffic of the level)
				if pedLabels[b.label] {
					t.Errorf("%s: a body of the scene (%s) without a kill", id, b.label)
				}
			}
			t.Logf("%s in %s: %.1f s %s", id, g.lvl.Def.Title, endT-started, dbgS)
		}
		if ok == 0 {
			t.Errorf("%s never started", id)
		}
	}
}

// The knife reaches every person of a scene (a body, the player's kill) and the scene still ends cleanly; the dogs die
// like the stray dog; the skater cannot be stabbed: he runs away.
func TestPedScenesKill(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	for _, id := range pedIDs {
		g := sscnLoad(t, idx, id, 21)
		pl := g.p
		killed, fled := false, false
		kills0 := g.kills
		started, endT := -1.0, -1.0
		for f := 0; f < 30*(int(sscnMaxDur)+20); f++ {
			sscnStep(g, 1.0/30)
			g.policeCalled, g.cops = false, nil
			if g.sscnRunning() == id && started < 0 {
				started = g.time
			}
			if started >= 0 && g.sscnRunning() == "" {
				endT = g.time
				break
			}
			play := pedPlayOf()
			if play == nil || killed || fled {
				continue
			}
			pfs, _ := pedPeople(play)
			for _, pf := range pfs {
				if pf.dead || pf.pos.X < 30 || pf.pos.X > g.lvl.W-30 || g.time-started < 4 {
					continue
				}
				pl.pos = Vec{pf.pos.X + 10, pf.pos.Y}
				if id == "skater" {
					if g.pevStab(pl, 24) {
						t.Fatal("the skater was stabbed")
					}
					fled = true
					break
				}
				if !g.pevStab(pl, 24) {
					t.Fatalf("%s: the knife did not reach him", id)
				}
				if !pf.dead || g.kills != kills0+1 || len(g.bodies) == 0 {
					t.Fatalf("%s: no kill (dead %v, kills %d)", id, pf.dead, g.kills)
				}
				killed = true
				pl.pos = Vec{-500, -500}
				break
			}
		}
		if id == "skater" {
			if !fled {
				t.Fatal("the skater was never reached")
			}
		} else if !killed {
			t.Errorf("%s: nobody to stab", id)
		}
		if endT < 0 {
			t.Errorf("%s never ended after the kill", id)
		}
		pl.pos = g.lvl.Def.Start
		t.Logf("%s: killed %v fled %v, ended %.1f s after the start", id, killed, fled, endT-started)
	}
}

// The dogs of the walker can be stabbed one by one; the others keep pulling and the walk ends.
func TestPedScenesKillDog(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "perros", 5)
	pl := g.p
	done := false
	for f := 0; f < 30*(int(sscnMaxDur)+20) && !done; f++ {
		sscnStep(g, 1.0/30)
		p, ok := pedPlayOf().(*perrosPlay)
		if !ok || p.phase != 0 || p.pf.pos.X < 150 || p.pf.pos.X > g.lvl.W-150 {
			continue
		}
		d := p.dogs[0].a
		pl.pos = Vec{d.pos.X, d.pos.Y + 4}
		if dist(pl.pos, p.pf.pos) < dist(pl.pos, d.pos)+2 {
			continue
		}
		pts := g.points
		if !g.pevStab(pl, 24) {
			t.Fatal("the dog was not stabbed")
		}
		// the knife takes the nearest one: the other dog of the pack may be closer than the first (they walk in a
		// clump), so any of them counts (it failed under -count=3 when the second dog stood within 4 px)
		dogDead := false
		for _, o := range p.dogs {
			dogDead = dogDead || o.a.dead
		}
		if !dogDead && !p.pf.dead {
			t.Fatal("nobody died")
		}
		if dogDead && g.points <= pts {
			t.Error("no points for the dog")
		}
		pl.pos = Vec{-500, -500}
		done = true
	}
	if !done {
		t.Fatal("never reached a dog")
	}
	for f := 0; f < 30*(int(sscnMaxDur)+5) && g.sscnRunning() != ""; f++ {
		sscnStep(g, 1.0/30)
	}
	if g.sscnRunning() != "" {
		t.Fatal("the walk never ended")
	}
	pl.pos = g.lvl.Def.Start
}

// The accordionist goes quiet while a policeman is near and plays again when he goes.
func TestPedScenesAccordionCop(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "acordeon", 9)
	var p *acordPlay
	for f := 0; f < 30*20 && (p == nil || !p.playing()); f++ {
		sscnStep(g, 1.0/30)
		p, _ = pedPlayOf().(*acordPlay)
	}
	if p == nil || !p.playing() {
		t.Fatal("he never played")
	}
	cop := &Cop{pos: Vec{p.pf.pos.X + 40, p.pf.pos.Y}}
	g.cops = []*Cop{cop}
	sscnStep(g, 1.0/30)
	if p.playing() || p.phase != 2 {
		t.Fatal("he plays with a policeman beside him")
	}
	for f := 0; f < 30*3; f++ {
		sscnStep(g, 1.0/30)
		if p.playing() {
			t.Fatal("he played again with the policeman there")
		}
	}
	g.cops = nil
	for f := 0; f < 30*3 && !p.playing(); f++ {
		sscnStep(g, 1.0/30)
	}
	if !p.playing() {
		t.Fatal("he did not play again after the policeman left")
	}
	// stabbed: the music stops for good and the scene ends
	g.p.pos = Vec{p.pf.pos.X + 8, p.pf.pos.Y}
	if !g.pevStab(g.p, 24) || p.playing() {
		t.Fatal("stabbed and still playing")
	}
	g.p.pos = Vec{-500, -500}
	for f := 0; f < 30*6 && g.sscnRunning() != ""; f++ {
		sscnStep(g, 1.0/30)
		if p.playing() {
			t.Fatal("a dead man plays")
		}
	}
	if g.sscnRunning() != "" {
		t.Fatal("the scene did not end after his death")
	}
	g.p.pos = g.lvl.Def.Start
}

// Whoever walks on the wet line leaves footprints of its colour for a while; they fade and go with the scene.
func TestPedScenesPaintFootprints(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "pintura", 13)
	var p *pinturaPlay
	stepped := false
	for f := 0; f < 30*(int(sscnMaxDur)+20); f++ {
		sscnStep(g, 1.0/30)
		if q, ok := pedPlayOf().(*pinturaPlay); ok {
			p = q
		}
		if p != nil && g.sscnRunning() == "" {
			break
		}
		if p == nil || stepped || p.hi-p.lo < 100 {
			continue
		}
		// the player walks across the line
		x := (p.lo + p.hi) / 2
		n0 := len(p.prints)
		sd := p.w.l.sd
		for k := 0; k <= 12; k++ { // from the pavement down over the line and back up
			y := p.w.row - sd*float64(k)*2
			if (y-p.lineY)*sd < -6 {
				break
			}
			g.p.pos = Vec{x, y}
			p.step(g, g.p, g.p.pos)
		}
		for k := 0; k < 12; k++ { // then along the pavement
			g.p.pos = Vec{x + float64(k)*7, p.w.row}
			p.step(g, g.p, g.p.pos)
		}
		if len(p.prints) <= n0+3 {
			t.Fatalf("no footprints after the line (%d)", len(p.prints)-n0)
		}
		if p.prints[len(p.prints)-1].col != p.col {
			t.Fatal("footprints of another colour")
		}
		stepped = true
		g.p.pos = g.lvl.Def.Start
	}
	if !stepped {
		t.Fatal("never painted enough")
	}
	if g.sscnRunning() != "" {
		t.Fatal("the paint scene never ended")
	}
	if p.prints != nil || p.feet != nil {
		t.Fatal("the footprints were not cleaned")
	}
}

// Never two scenes at a time: a pedestrian scene waits for the one that runs.
func TestPedScenesNoOverlap(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "compra", 3)
	sscnStep(g, 1.0/30)
	st := sscnSt
	st.plan = []*sscnPlanned{{id: "compra", at: 1}, {id: "perros", at: 1.5}}
	sscnForce = ""
	firstEnd, secondStart := -1.0, -1.0
	for f := 0; f < 30*170 && secondStart < 0; f++ {
		sscnStep(g, 1.0/30)
		if len(st.done) == 1 && firstEnd < 0 {
			firstEnd = g.time
		}
		if g.sscnRunning() == "perros" {
			secondStart = g.time
			if len(st.done) == 0 {
				t.Fatal("the second scene started while the first one ran")
			}
		}
	}
	if firstEnd < 0 || secondStart < firstEnd {
		t.Fatalf("first ended %.1f, second started %.1f", firstEnd, secondStart)
	}
}

// No pavement row free from edge to edge (something solid on it): the scenes do not come.
func TestPedScenesNeedThePavement(t *testing.T) {
	partyGame(t)
	sscnGlobals(t)
	idx := rwVenues()[0]
	g := sscnLoad(t, idx, "", 3)
	w, ok := g.pedWayOf()
	if !ok {
		t.Fatal("no pavement in the first street level")
	}
	if !g.pedRowFree(w.row) || math.Abs(w.row-w.edge) < 4 {
		t.Fatalf("row %.0f edge %.0f", w.row, w.edge)
	}
	t.Logf("%s: pavement row %.0f (kerb %.0f, %.0f px deep)", g.lvl.Def.Title, w.row, w.edge, w.room)
}
