package game

import (
	"math/rand"
	"testing"
)

// ESPECIAL COMISARIA-CEMENTERIO (levelobjectives_sp1.go): the staff of the COMISARÍA and the five killers of the
// CEMENTERIO. The rows of objCases (levelobjectives_test.go) use sp1KillUnits / sp1DownKillers.

// sp1KillUnits: the player stabs one staff officer of each of the first n units (the real killGuard).
func sp1KillUnits(g *Game, n int) {
	for u := 0; u < n; u++ {
		for _, gd := range g.guards {
			if gd.staff == u+1 && !gd.dead {
				g.killGuard(gd)
				break
			}
		}
	}
}

// sp1SpawnAll: every killer of the cemetery comes now (the real objGraveSpawn).
func sp1SpawnAll(g *Game) {
	sp := g.objGrave()
	for i, t := range sp.at {
		if t > 0 {
			sp.at[i] = 0
			g.objGraveSpawn(sp, i)
		}
	}
}

// sp1DownKillers: all five come and n of them fall in a trap of the player (the real trapKillSlasher).
func sp1DownKillers(g *Game, n int) {
	sp1SpawnAll(g)
	for _, s := range g.objGrave().killers[:n] {
		g.trapKillSlasher(s)
	}
}

// sp1Party: the campaign level armed as a medal party, in play, with own dice.
func sp1Party(t *testing.T, key string, seed int64) *Game {
	t.Helper()
	g := medalGame(t)
	prevRng, prevSeed := g.rng, objSP1Seed
	t.Cleanup(func() { g.rng, objSP1Seed = prevRng, prevSeed; g.slasher, g.slot2 = nil, slasherSlot{} })
	g.rng = rand.New(rand.NewSource(seed))
	objSP1Seed = seed
	g.slasher, g.slot2 = nil, slasherSlot{}
	pinSession(t, g, seed)
	pinDice(t, seed) // the guard routes, twists, rivalries... (own dice): the same party whatever test ran before
	objArm(t, g, key)
	g.time = 0
	return g
}

// COMISARÍA: the ten staff officers are always there (two of each unit) and the objective is armed.
func TestObjComisariaStaffAlways(t *testing.T) {
	for s := int64(1); s <= 3; s++ {
		g := sp1Party(t, "festival", s)
		if g.obj == nil || g.obj.o.id != objComID {
			t.Fatal("no objective in the COMISARÍA")
		}
		if n := g.comStaffCount(); n != [5]int{2, 2, 2, 2, 2} {
			t.Fatalf("staff per unit %v, want 2 of each", n)
		}
		if s, _ := g.objChip(); s != "OBJ 0/5" {
			t.Errorf("chip %q", s)
		}
		if live := g.guestLive() + len(g.guards); live > 70 {
			t.Errorf("%d people at the start", live)
		}
	}
}

// One kill of each unit: the count goes up once per unit (a second one of the same unit does not count), a trap
// counts, the chip reaches OK, g.total does not move; the officers who come by car do not count.
func TestObjComisariaCounts(t *testing.T) {
	g := sp1Party(t, "festival", 2)
	total := g.total
	sp1KillUnits(g, 1)
	if g.objComUnits() != 1 {
		t.Fatalf("units %d after one police officer", g.objComUnits())
	}
	sp1KillUnits(g, 1) // the second police officer
	if g.objComUnits() != 1 {
		t.Errorf("the second of the same unit counted: %d", g.objComUnits())
	}
	g.trapCop(&Cop{kind: unitFBI}) // a car officer: never the staff
	if g.objComUnits() != 1 {
		t.Error("an officer of a car counted")
	}
	for _, gd := range g.guards { // the FBI by a trap
		if gd.staff == 2 && !gd.dead {
			g.trapGuard(gd)
			break
		}
	}
	if g.objComUnits() != 2 {
		t.Errorf("a trap kill of the FBI did not count: %d", g.objComUnits())
	}
	g.objTick()
	if s, _ := g.objChip(); s != "OBJ 2/5" {
		t.Errorf("chip %q", s)
	}
	sp1KillUnits(g, 5)
	g.objTick()
	if s, _ := g.objChip(); s != "OBJ OK" || !g.objMet() {
		t.Errorf("chip %q met %v after the five units", s, g.objMet())
	}
	if g.total != total {
		t.Errorf("g.total %d -> %d", total, g.total)
	}
}

// A unit lost by other hands (a killer took both SWAT): the objective fails at once.
func TestObjComisariaLostUnit(t *testing.T) {
	g := sp1Party(t, "festival", 3)
	sp1KillUnits(g, 3)
	for _, gd := range g.guards {
		if gd.staff == 4 {
			gd.dead = true // not by the player (the killer's stab does exactly this)
		}
	}
	g.objTick()
	if s, _ := g.objChip(); s != "OBJ FALLADO" || g.objMet() {
		t.Errorf("chip %q met %v with the SWAT lost", s, g.objMet())
	}
}

// Reachable: the real party, the player sneaks behind one officer of each unit (out of everybody's sight) and
// stabs him with the real knife (g.stab). The staff only reacts to what it sees: no cuffs, all five units.
func TestObjComisariaReachable(t *testing.T) {
	g := sp1Party(t, "festival", 4)
	for i := 0; i < 30; i++ {
		g.updatePlay(1.0 / 30)
	}
	for u := 0; u < objComN; u++ {
		var tgt *Guard
		for _, gd := range g.guards {
			if gd.staff == u+1 && !gd.dead {
				tgt = gd
				break
			}
		}
		if tgt == nil {
			t.Fatalf("unit %d: nobody left", u)
		}
		v := dirVec(tgt.dir)
		g.p.pos = Vec{tgt.pos.X - v.X*14, tgt.pos.Y - v.Y*14}
		g.p.cooldown, g.p.stabT = 0, 0
		// nobody around to see it: the guests near him go to the far end of the map (v1.7.0: in the station a witness
		// shouts to the officers around instead of phoning, so "out of sight" must really be out of sight; NearestFree
		// of the top edge put them in the hall, right over the yard)
		far := g.lvl.NearestFree(Vec{80, 140})
		if dist(far, tgt.pos) < 400 {
			far = g.lvl.NearestFree(Vec{880, 140})
		}
		for _, gu := range g.guests {
			if !gu.out() && dist(gu.pos, tgt.pos) < 330 {
				gu.pos, gu.path = far, nil
			}
		}
		// a stray animal nearer than the officer would take the blow (the knife strikes the NEAREST thing): the pets and
		// the strays that wander the yard are put out of reach too, the stab still has to be the real one
		for _, an := range g.animals {
			if dist(an.pos, tgt.pos) < 60 {
				an.pos = far
			}
		}
		g.stab()
		if !tgt.dead {
			an, ad := g.nearAnimal(g.p.pos, 40)
			t.Fatalf("unit %d: the stab from behind did not kill (dist %.0f; player dead %v knock %.1f stun %.1f; animal %v at %.0f; cops %d; events %d)",
				u, dist(g.p.pos, tgt.pos), g.p.dead, g.p.knockT, g.p.stunT, an != nil, ad, len(g.cops), len(g.pev.act))
		}
		for i := 0; i < 90; i++ { // three seconds of party between kills
			g.updatePlay(1.0 / 30)
		}
	}
	g.objTick()
	if g.objComUnits() != 5 || !g.objMet() {
		t.Errorf("units %d, met %v", g.objComUnits(), g.objMet())
	}
	if g.p.dead {
		t.Error("the player was caught")
	}
	t.Logf("five units down, stars %d, police called %v", g.stars, g.policeCalled)
}

// The comisaria objective is not armed anywhere else: other levels' guards never count.
func TestObjComisariaOnlyThere(t *testing.T) {
	g := sp1Party(t, "house", 1)
	for _, gd := range g.guards {
		g.objGuardDown(gd)
	}
	if g.objComUnits() != 0 {
		t.Error("a unit counted outside the COMISARÍA")
	}
}

// CEMENTERIO: five killers always come (different looks, staggered 20-40 s, on foot from a side), all five hunt at
// once, the kill target never passes goalMax, the usual killer of the party does not come.
func TestObjGraveFiveKillers(t *testing.T) {
	for s := int64(1); s <= 3; s++ {
		g := sp1Party(t, "grave", s)
		sp := g.objGrave()
		if sp == nil {
			t.Fatal("no killers planned in the CEMENTERIO")
		}
		if sp.at[0] < objGraveFirst || sp.at[0] > objGraveFirst+objGraveFirstJit {
			t.Errorf("first at %.1f", sp.at[0])
		}
		for i := 1; i < objGraveN; i++ {
			if d := sp.at[i] - sp.at[i-1]; d < objGraveGapMin || d > objGraveGapMax {
				t.Errorf("gap %d: %.1f s", i, d)
			}
		}
		if g.kp.planned {
			t.Error("the usual killer is still planned")
		}
		total0, reserve0 := g.total, g.goalReserve()
		if total0+reserve0 > g.goalMax() {
			t.Errorf("start %d + reserve %d over %d", total0, reserve0, g.goalMax())
		}
		g.p.pos = g.lvl.NearestFree(Vec{480, 300})
		g.dbg.immune = true
		end := sp.at[objGraveN-1] + 2
		most := 0
		for g.time < end {
			g.updatePlay(1.0 / 20)
			g.cops = nil // no police: only the overlap of the five is measured here (the arrests: TestObjGraveCounts)
			if g.total > g.goalMax() {
				t.Fatalf("total %d over %d at %.0f s", g.total, g.goalMax(), g.time)
			}
			n := 0
			for _, k := range sp.killers {
				if k.state == slHunt {
					n++
				}
			}
			most = maxI(most, n)
		}
		g.dbg.immune = false
		if len(sp.killers) != objGraveN {
			t.Fatalf("seed %d: %d killers came", s, len(sp.killers))
		}
		names, listed := map[string]bool{}, 0
		for _, k := range sp.killers {
			names[k.name] = true
			if k.state == slArrive {
				t.Errorf("seed %d: %s never stepped in", s, k.name)
			}
			for _, o := range g.allSlashers() {
				if o == k {
					listed++
				}
			}
			if k.name == termSlug {
				t.Error("the endoskeleton in the cemetery")
			}
		}
		if len(names) != objGraveN {
			t.Errorf("seed %d: %d different killers %v", s, len(names), names)
		}
		for _, k := range sp.killers { // the ones still up are in the list of the party (draw, hits, traps, aliveCount)
			if k.state == slHunt && listed == 0 {
				t.Errorf("seed %d: a hunting killer is not listed", s)
			}
		}
		if most < objGraveN {
			t.Errorf("seed %d: at most %d hunting at once", s, most)
		}
		if g.goalReserve() > reserve0-objGraveN { // (the arsonist's place goes too if he died)
			t.Errorf("reserve %d -> %d", reserve0, g.goalReserve())
		}
		t.Logf("seed %d: total %d/%d, most at once %d, down by %.0f s: %d, killers %v", s, g.total, g.goalMax(), most, g.time, g.objGraveDown(), names)
	}
}

// The count: a killer stabbed by the player (the real g.stab, three blows from behind), one in a trap and one
// arrested by the police all count; the chip shows the count and OK at five.
func TestObjGraveCounts(t *testing.T) {
	g := sp1Party(t, "grave", 5)
	sp1SpawnAll(g)
	ks := g.objGrave().killers
	// the knife: from behind, out of his sight
	k := ks[0]
	k.pause, k.tgtP = 0, false
	for i := 0; i < 6 && k.state != slGone; i++ {
		v := dirVec(k.dir)
		g.p.pos = Vec{k.pos.X - v.X*12, k.pos.Y - v.Y*12}
		g.p.cooldown, g.p.knockT = 0, 0
		g.stab()
	}
	if k.state != slGone || g.objGraveDown() != 1 {
		t.Fatalf("the knife: state %d, down %d", k.state, g.objGraveDown())
	}
	g.trapKillSlasher(ks[1])
	// the police: an officer next to a hunting killer cuffs him (copSlashHook) or is killed trying
	c := &Cop{pos: ks[2].pos, state: cSlash}
	g.cops = append(g.cops, c)
	ks[2].kills = 3
	for i := 0; i < 40 && ks[2].state == slHunt; i++ {
		c.pos, c.timer = ks[2].pos, 0
		if c.state != cSlash { // the killer took this one: another comes
			c = &Cop{pos: ks[2].pos, state: cSlash}
			g.cops = append(g.cops, c)
		}
		g.copSlashHook(c, 0.05)
	}
	if ks[2].state != slCuffed {
		t.Fatalf("not arrested: state %d", ks[2].state)
	}
	g.objTick()
	if s, _ := g.objChip(); s != "OBJ 3/5" || g.objGraveDown() != 3 {
		t.Errorf("chip %q down %d", s, g.objGraveDown())
	}
	g.trapKillSlasher(ks[3])
	g.trapKillSlasher(ks[4])
	g.objTick()
	if s, _ := g.objChip(); s != "OBJ OK" || !g.objMet() {
		t.Errorf("chip %q met %v", s, g.objMet())
	}
}

// Not met: the party ends with killers still on their feet (or still to come).
func TestObjGraveNotMet(t *testing.T) {
	g := sp1Party(t, "grave", 6)
	g.objTick()
	if g.objMet() {
		t.Error("met with no killer down")
	}
	sp1DownKillers(g, 4)
	g.objTick()
	if g.objMet() || g.objGraveDown() != 4 {
		t.Errorf("met %v with %d down", g.objMet(), g.objGraveDown())
	}
}

// Reachable: the real party, the five killers come on their own; the player (no immunity) waits for each one to turn
// his back and stabs him three times from behind (g.stab). All five go down and the player lives.
func TestObjGraveReachable(t *testing.T) {
	g := sp1Party(t, "grave", 7)
	sp := g.objGrave()
	start, knifed := g.p.pos, 0
	for g.time < 240 && g.objGraveDown() < objGraveN && !g.p.dead {
		g.updatePlay(1.0 / 20)
		// the random zombie event can also strike the cemetery (its dice move with every change of the event pool): a
		// player who does not want to die puts down the zombie that reaches his corner (a real stab; putting down a
		// zombie is no crime), as anyone would. The objective itself (five killers) is untouched.
		if g.p.cooldown <= 0 {
			for _, gu := range g.guests {
				if gu.state == gZombie && !gu.out() && dist(gu.pos, g.p.pos) < 22 {
					g.stab()
					break
				}
			}
		}
		for _, k := range sp.killers {
			if k.state != slHunt || g.p.cooldown > 0 {
				continue
			}
			v := dirVec(k.dir)
			g.p.pos = g.lvl.NearestFree(Vec{k.pos.X - v.X*12, k.pos.Y - v.Y*12})
			if dist(g.p.pos, k.pos) < 28 && !g.sees(k.pos, k.dir, g.p.pos, 60, 0.5) {
				for _, gu := range g.guests { // nobody around to see it (as in TestObjComisariaReachable): the test is
					// about the objective, not about a witness who happens to be by the grave at that second
					if !gu.out() && dist(gu.pos, k.pos) < 200 {
						gu.pos = g.lvl.NearestFree(Vec{gu.pos.X, 30})
					}
				}
				g.stab()
				if k.state == slGone {
					knifed++
				}
			}
			g.p.pos = start // back to a safe corner between blows
			break
		}
	}
	g.objTick()
	if g.p.dead || g.objGraveDown() != objGraveN || !g.objMet() {
		t.Errorf("at %.0f s: dead %v (%s), down %d, met %v", g.time, g.p.dead, g.loseReason, g.objGraveDown(), g.objMet())
	}
	t.Logf("five killers down at %.0f s (%d by the knife, the rest arrested), guests left %d", g.time, knifed, g.aliveCount())
	if knifed == 0 {
		t.Error("the knife never took one")
	}
}

// The other levels: no extra killers, the usual plan of killerreg.go.
func TestObjGraveOnlyThere(t *testing.T) {
	g := sp1Party(t, "house", 1)
	if g.objGrave() != nil || len(g.objGraveSlots()) != 0 || g.objGraveReserve() != 0 {
		t.Error("cemetery killers outside the CEMENTERIO")
	}
	g = sp1Party(t, "grave", 1)
	g.loadLevel(campaignIdx("house")) // a stale objective of the cemetery does not leak into another level
	if g.objGrave() != nil || len(g.allSlashers()) != 0 {
		t.Error("the cemetery killers leaked into another level")
	}
}

// Texts: ES and EN, <= 48 bytes, the goal row short.
func TestObjSP1Texts(t *testing.T) {
	snapshotLang(t)
	for _, k := range []string{"festival", "grave"} {
		o := objectiveFor(k)
		if o == nil {
			t.Fatalf("%s: no objective", k)
		}
		for _, l := range []string{"es", "en"} {
			prev := uiLang
			uiLang = l
			row := objGoalLine(k)
			uiLang = prev
			if len([]rune(row)) > 36 {
				t.Errorf("%s %s: row %q is %d chars", k, l, row, len([]rune(row)))
			}
		}
	}
	for _, s := range []string{"CUERPOS %d/5 · %s", "ASESINOS %d/5", "¡Otro asesino sale de la niebla!"} {
		if langDataEN[s] == "" || len(s) > 48 {
			t.Errorf("%q: EN %q, %d bytes", s, langDataEN[s], len(s))
		}
	}
}
