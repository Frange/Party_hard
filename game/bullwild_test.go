package game

import (
	"math"
	"math/rand"
	"testing"
)

// PLAZA DE TOROS: the wild bull (bullwild.go) and its objective "No mates a nadie con el cuchillo" (levelobjectives.go).

// bwParty: the campaign bullring armed as a medal party, the wild bull loose, the RNG pinned by seed.
func bwParty(t *testing.T, seed int64) *Game {
	t.Helper()
	g := medalGame(t)
	prevRng := g.rng
	t.Cleanup(func() { g.rng, g.bw = prevRng, nil })
	g.rng = rand.New(rand.NewSource(seed))
	pinSession(t, g, seed) // the session state an earlier test left (party dice, memories, pity counters: testiso_test.go)
	pinDice(t, seed)       // the other own dice of the party: the same bullring whatever test ran before
	objArm(t, g, "bull")
	g.time = 0
	g.updatePlay(1.0 / 60)
	if !g.bwActive() || g.bw.bull == nil {
		t.Fatal("no wild bull in the campaign bullring")
	}
	return g
}

// bwGuest: a guest of the party who is not the DJ.
func bwGuest(g *Game) *Guest {
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.py == nil {
			return gu
		}
	}
	return nil
}

// The bull is only wild in the campaign bullring, comes out of the toriles (west gate) and there is just one bull.
func TestBullWildOnlyInTheCampaignBullring(t *testing.T) {
	g := bwParty(t, 1)
	if d := dist(g.bw.bull.pos, g.lvl.NearestFree(bwToril)); d > 1 {
		t.Errorf("the bull starts at %v, not at its start point", g.bw.bull.pos)
	}
	bulls := 0
	for _, a := range g.animals {
		if a.kind == animBull {
			bulls++
		}
	}
	if bulls != 1 || len(g.animals) > animalMax {
		t.Errorf("%d bulls, %d animals", bulls, len(g.animals))
	}
	if !g.arrivalsClosed() {
		t.Error("guests still arrive with the bull loose")
	}
	for _, key := range []string{"house", "stadium"} {
		objArm(t, g, key)
		g.updatePlay(1.0 / 60)
		if g.bwActive() {
			t.Errorf("%s: a wild bull", key)
		}
	}
	// the random mode (a bullring beyond the campaign) and the editor: no wild bull
	g.fromEditor = true
	objArm2 := campaignIdx("bull")
	g.loadLevel(objArm2)
	g.mode = ModePlay
	g.updatePlay(1.0 / 60)
	if g.bwActive() {
		t.Error("a wild bull from the editor")
	}
	g.fromEditor = false
}

// The bull charges a guest in its way and kills him: a body (already reported: no police), BAJAS counts it, and it
// is NOT the player's: no kills, no points, no stars, the objective stays on. The ones who saw it run.
func TestBullWildKillsAGuestNotThePlayers(t *testing.T) {
	g := bwParty(t, 2)
	b := g.bw.bull
	g.time = 10
	gu := bwGuest(g)
	b.pos = g.lvl.NearestFree(Vec{bullCX - 60, bullCY + 20})
	gu.pos = g.lvl.NearestFree(Vec{bullCX + 20, bullCY + 20})
	gu.state, gu.path = gIdle, nil
	for _, o := range g.guests { // nobody else near: the bull must pick him
		if o != gu && !o.out() && dist(o.pos, b.pos) < 250 {
			o.pos = g.lvl.NearestFree(Vec{60, 300})
		}
	}
	g.p.pos = g.lvl.NearestFree(Vec{900, 420})
	// four witnesses a step apart: each one runs with bwWitnessP (0.6) and the rest freeze, so with a single one the
	// test hung on that throw (it failed 2 runs in 5); at least one of the four must run
	var witnesses []*Guest
	for _, o := range g.guests {
		if o != gu && !o.out() && o.perf == "" {
			o.pos, o.state, o.path = g.lvl.NearestFree(Vec{bullCX + 20 + float64(len(witnesses))*20, bullCY - 90}), gIdle, nil
			if witnesses = append(witnesses, o); len(witnesses) == 4 {
				break
			}
		}
	}
	b.state, b.timer, g.bw.lookT, b.face = aIdle, 5, 0, 1
	bodies, total, stars, points := len(g.bodies), g.total, g.stars, g.points
	for i := 0; i < 60*40 && g.objCount(objBullK) == 0; i++ {
		g.updateAnimals(1.0 / 60)
		g.time += 1.0 / 60
	}
	if g.objCount(objBullK) == 0 {
		t.Fatalf("the bull did not kill anybody (bull %v state %d, guest %v)", b.pos, b.state, gu.pos)
	}
	if len(g.bodies) != bodies+1 || !g.bodies[len(g.bodies)-1].reported || g.bodies[len(g.bodies)-1].byPlayer {
		t.Error("no body, or a body the police would come for")
	}
	if g.run.killsOf(0) != 0 || g.kills != 0 || g.stars != stars || g.points != points || g.total != total {
		t.Errorf("the bull's kill was credited: kills %d/%d stars %d points %d total %d->%d", g.run.killsOf(0), g.kills, g.stars, g.points, total, g.total)
	}
	if g.objCount(objBullK) != 1 || g.obj.state == rsFailed || g.objBroken() {
		t.Errorf("bull kills %d, objective state %d", g.objCount(objBullK), g.obj.state)
	}
	ran := 0
	for _, w := range witnesses {
		if w.out() { // the bull picks at random among the three nearest it sees (gu or a witness): the victim does not run
			continue
		}
		if _, ok := g.bw.flee[w]; ok {
			ran++
		}
	}
	if ran == 0 && len(witnesses) > 1 {
		t.Errorf("none of the %d witnesses of the kill runs", len(witnesses))
	}
}

// A guest who runs goes to one of the 4 gates (documented in bullring_test.go) and leaves the party there: gone,
// out of the kill target, the HUD figures stay right.
func TestBullWildGuestsLeaveByTheGates(t *testing.T) {
	g := bwParty(t, 3)
	g.bw.bull.pos = g.lvl.NearestFree(Vec{60, 120}) // out of the way
	g.bw.bull.state, g.bw.bull.timer = aIdle, 1e9
	g.bw.armT = 1e9
	gates := map[int]bool{}
	// v1.6.1: the ruedo is an oval much wider than tall, so the starts sit near each gate (bullring_geo.go)
	for k, start := range []Vec{{bullCX + 190, bullCY}, {bullCX, bullCY + 70}, {bullCX - 190, bullCY}, {bullCX, bullCY - 70}} {
		gu := bwGuest(g)
		gu.pos, gu.state, gu.path = g.lvl.NearestFree(start), gIdle, nil
		g.bwStartFlee(gu, -1)
		f := g.bw.flee[gu]
		if f == nil {
			t.Fatalf("guest %d does not run", k)
		}
		gate := f.gate
		gates[gate] = true
		total, alive := g.total, g.aliveCount()
		for i := 0; i < 60*20 && !gu.out(); i++ {
			g.updateGuest(gu, 1.0/60)
		}
		if !gu.gone || gu.dead {
			t.Fatalf("guest %d did not leave (at %v, gate %d %v)", k, gu.pos, gate, g.bw.exits[gate])
		}
		if dist(gu.pos, g.bw.exits[gate]) > bwFarDepth+8 {
			t.Errorf("guest %d left at %v, not at the gate %v", k, gu.pos, g.bw.exits[gate])
		}
		if g.total != total-1 || g.aliveCount() != alive-1 || g.total-g.aliveCount() != total-alive {
			t.Errorf("the kill target: total %d->%d alive %d->%d", total, g.total, alive, g.aliveCount())
		}
	}
	if len(gates) != 4 {
		t.Errorf("the 4 starts used %d gates: %v", len(gates), gates)
	}
	// every exit is in the passage of its gate (on its axis, beyond the barrier) and reachable from the start
	reach := g.lvl.reachFrom(g.lvl.NearestFree(g.lvl.Def.Start))
	for i, e := range g.bw.exits {
		a := bwGateDeg[i] * math.Pi / 180
		r := math.Hypot(e.X-bullCX, e.Y-bullCY)
		off := math.Abs(math.Remainder(math.Atan2(e.Y-bullCY, e.X-bullCX)-a, 2*math.Pi)) * 180 / math.Pi
		if r < 170 || off > 6 || !reach[g.lvl.navIdx(e)] {
			t.Errorf("exit %d at %v: r %.0f, %.1f deg off its gate, reachable %v", i, e, r, off, reach[g.lvl.navIdx(e)])
		}
	}
}

// The player: the first hit knocks him down, the second one kills him (game over). Never credited as a kill.
func TestBullWildPlayerTwoHits(t *testing.T) {
	g := bwParty(t, 4)
	b := g.bw.bull
	g.time = 10
	g.bwHit(b, g.p)
	if g.p.dead || g.p.knockT <= 0 || g.bw.hits[g.p] != 1 {
		t.Fatalf("first hit: dead %v knock %v", g.p.dead, g.p.knockT)
	}
	if g.bwPick(b) == any(g.p) {
		t.Error("the bull goes for the player again at once")
	}
	g.p.knockT = 0
	g.bwHit(b, g.p)
	if !g.p.dead || g.mode == ModePlay {
		t.Errorf("second hit: dead %v mode %v", g.p.dead, g.mode)
	}
	if g.run.killsOf(0) != 0 {
		t.Error("the player's death counted as a kill")
	}
}

// The objective (v1.7.0): only a kill of the knife / hands breaks it (guests, guards, cops); poison, traps, blasts, a
// contraption with no cause, and the bull's kills do not. No time limit: still met long after 2 minutes.
func TestBullWildObjectiveYourKills(t *testing.T) {
	for _, how := range []string{"hand", "guard", "cop", "poison", "trap", "blast", "credit", "zombie"} {
		g := bwParty(t, 5)
		if s, _ := g.objChip(); s != "OBJ SIN CUCHILLO" {
			t.Errorf("chip at the start %q", s)
		}
		gu := bwGuest(g)
		knife := true
		switch how {
		case "hand":
			g.killGuest(gu, true)
		case "guard":
			if len(g.guards) == 0 {
				t.Fatal("no guard")
			}
			g.killGuard(g.guards[0])
		case "cop":
			c := &Cop{pos: gu.pos}
			g.cops = append(g.cops, c)
			g.stabCop(c)
		case "zombie": // the zombie the player stabs (credit, no heat): still his knife
			g.credit, g.noHeat, g.killCause = true, true, kcKnife
			g.killGuest(gu, false)
			g.credit, g.noHeat = false, false
		case "poison": // the way poison.go kills
			knife = false
			g.credit, g.killCause = true, kcPoison
			g.killGuest(gu, false)
			g.credit = false
		case "trap": // the way a trap the player set kills (credit, kcTrap)
			knife = false
			g.credit = true
			g.trapKill(gu)
			g.credit = false
		case "blast":
			knife = false
			g.credit, g.killCause = true, kcBlast
			g.killGuest(gu, false)
			g.credit = false
		case "credit": // a credited contraption that names no cause: never the knife
			knife = false
			g.credit = true
			g.killGuest(gu, false)
			g.credit = false
		}
		g.time = 200 // well past 2 minutes: no clock of any kind
		g.objTick()
		s, _ := g.objChip()
		if knife && (s != "OBJ FALLADO" || g.objMet()) {
			t.Errorf("%s: chip %q, met %v (a knife kill must break it)", how, s, g.objMet())
		}
		if !knife && (s == "OBJ FALLADO" || !g.objMet() || g.run.killsOf(0) == 0) {
			t.Errorf("%s: chip %q, met %v, kills %d (only the knife breaks it)", how, s, g.objMet(), g.run.killsOf(0))
		}
	}
	// the RETO never draws a 2-minute clock (or the same rule) in the bullring
	o := objectiveFor("bull")
	for _, id := range []string{"calma", "sincuchillo"} {
		found := false
		for _, c := range o.clash {
			found = found || c == id
		}
		if !found {
			t.Errorf("RETO %q can be drawn in the bullring", id)
		}
	}
	g := bwParty(t, 6)
	g.time = 10
	g.bwHit(g.bw.bull, bwGuest(g))
	g.objTick()
	if g.obj.state == rsFailed || !g.objMet() {
		t.Error("the bull's kill broke the objective")
	}
}

// The whole party with an idle player (he does nothing: hidden, so the security guards, who beat anybody they stare
// at for long in every level, leave him alone): the bull and the gates empty the ruedo in under 6 minutes, the party
// is won, the objective met (medal), the player never killed, the kill target never above the cap.
func TestBullWildIdlePartyIsWon(t *testing.T) {
	var worst float64
	for _, seed := range []int64{11, 12, 13, 14, 15} {
		g := bwParty(t, seed)
		g.p.pos = g.lvl.NearestFree(g.lvl.Def.Start)
		g.p.hidden, g.p.hideProp = true, &Prop{X: g.p.pos.X, Y: g.p.pos.Y}
		maxTotal, start := g.total, g.total
		for i := 0; i < 60*360 && g.mode == ModePlay; i++ {
			g.updatePlay(1.0 / 60)
			maxTotal = maxI(maxTotal, g.total)
		}
		if g.mode == ModePlay || g.p.dead || !g.run.done {
			t.Errorf("seed %d: not won in 6:00 (alive %d, mode %v, player dead %v, %s)", seed, g.aliveCount(), g.mode, g.p.dead, g.p.deathWhy)
			for _, gu := range g.guests {
				if !gu.out() {
					_, fl := g.bw.flee[gu]
					t.Logf("  left: guest %s perf %q state %d at %v fleeing %v py %v", guestLabel(gu), gu.perf, gu.state, gu.pos, fl, gu.py != nil)
				}
			}
			for _, gd := range g.guards {
				if !gd.dead {
					t.Logf("  left: guard at %v vip %d", gd.pos, gd.vip)
				}
			}
			for _, sl := range g.allSlashers() {
				t.Logf("  slasher state %d", sl.state)
			}
			continue
		}
		if !g.run.objMet || g.run.medal != medalGold {
			t.Errorf("seed %d: won but no medal (objMet %v)", seed, g.run.objMet)
		}
		if maxTotal > totalCapOne || maxTotal > 70 || g.run.killsOf(0) != 0 {
			t.Errorf("seed %d: total %d (cap %d), player kills %d", seed, maxTotal, totalCapOne, g.run.killsOf(0))
		}
		worst = math.Max(worst, g.endTime)
		t.Logf("seed %d: won at %d:%02d, %d people, the bull killed %d, %d left by the gates", seed,
			int(g.endTime)/60, int(g.endTime)%60, start, g.objCount(objBullK), g.objCount(objBullFled))
	}
	t.Logf("slowest party: %.0f s", worst)
	if worst > 360 {
		t.Errorf("slowest party %.0f s, want under 6:00", worst)
	}
}

// Nobody is trapped: from every walkable cell of the bullring one reaches each of the 4 exits (flood fill).
func TestBullWildNobodyTrapped(t *testing.T) {
	g := bwParty(t, 7)
	l := g.lvl
	for i, e := range g.bw.exits {
		from := l.reachFrom(e)
		for c := range from {
			if !l.blocked[c] && !from[c] {
				cx, cy := c%l.cw, c/l.cw
				p := cellCenter(cx, cy)
				if p.Y < 444 { // the plaza (the street below the fence is reached by the street itself)
					if r := l.reachFrom(l.NearestFree(l.Def.Start)); r[c] {
						t.Errorf("exit %d not reachable from %v", i, p)
						break
					}
				}
			}
		}
	}
}

// The texts of the bull and its objective: ES and EN, <= 48 bytes, the list line <= 36 characters.
func TestBullWildTexts(t *testing.T) {
	o := objectiveFor("bull")
	if o == nil || o.kind != rkNever {
		t.Fatal("no rkNever objective for the bullring")
	}
	for l := 0; l < 2; l++ {
		if n := len([]rune(o.goal[l])); n > 36 {
			t.Errorf("goal %q: %d characters (max 36)", o.goal[l], n)
		}
	}
	for _, s := range []string{"¡El toro está suelto! Huyen por las puertas", "¡Revolcón! Otra cornada y no lo cuentas",
		"¡Que viene el toro!", "¡Me largo!", "La plaza se vacía: los guardias se van", "Un toro te ha embestido"} {
		if len(s) > 48 || len(langDataEN[s]) > 48 || langDataEN[s] == "" {
			t.Errorf("%q -> %q", s, langDataEN[s])
		}
	}
}

// v1.8.0: the bull starts INSIDE the ruedo (the sand) whatever the seed, and the bullring has no horse.
func TestBullStartsInsideRuedoNoHorse(t *testing.T) {
	for seed := int64(1); seed <= 8; seed++ {
		g := bwParty(t, seed)
		p := g.bw.bull.pos
		if !bullEll(p.X, p.Y, bullCX, bullCY, bullSandRX-8, bullSandRY-8) {
			t.Errorf("seed %d: the bull starts at %v, outside the ruedo", seed, p)
		}
		for _, a := range g.animals {
			if a.kind == animHorse {
				t.Errorf("seed %d: a horse in the bullring", seed)
			}
		}
		for _, a := range g.lvl.Def.Animals {
			if a.Kind == "horse" {
				t.Errorf("seed %d: a horse spawn in the bullring def", seed)
			}
		}
	}
}

// v1.8.0: no radar. The bull only picks what it can see (range, cone in front, sight line); a policeman in range is a
// valid target and its horns daze him; the pick is not always the nearest.
func TestBullPicksOnlyWhatItSees(t *testing.T) {
	g := bwParty(t, 3)
	a := g.bw.bull
	a.pos, a.face = Vec{bullCX, bullCY}, 1
	g.bw.calmT = 0
	for _, gu := range g.guests {
		gu.moving = false
	}
	// a still guest behind the bull, beyond the sense radius, and one far ahead: never seen
	if _, ok := g.bwSees(a, Vec{a.pos.X - 90, a.pos.Y}, false); ok {
		t.Error("sees a guest behind it")
	}
	if _, ok := g.bwSees(a, Vec{a.pos.X + bwSee + 20, a.pos.Y}, false); ok {
		t.Error("sees a still guest beyond its range")
	}
	if _, ok := g.bwSees(a, Vec{a.pos.X + bwSee + 20, a.pos.Y}, true); !ok {
		t.Error("does not see a runner in front just beyond the still range")
	}
	if _, ok := g.bwSees(a, Vec{a.pos.X + bwSeeMove + 20, a.pos.Y}, true); ok {
		t.Error("sees a runner beyond the moving range")
	}
	if _, ok := g.bwSees(a, Vec{a.pos.X - 20, a.pos.Y}, false); !ok {
		t.Error("does not feel what is touching it")
	}
	for i := 0; i < 200; i++ {
		if v := g.bwPick(a); v != nil {
			pos := g.bwTargetPos(v)
			if _, ok := g.bwSees(a, pos, true); !ok {
				t.Fatalf("picked %T at %v that it cannot see", v, pos)
			}
		}
	}
}

func TestBullChargesPoliceInRange(t *testing.T) {
	g := bwParty(t, 5)
	a := g.bw.bull
	a.pos, a.face = Vec{bullCX - 40, bullCY}, 1
	g.bw.calmT = 0
	g.bw.cool, g.bw.lookT = 0, 0
	for _, gu := range g.guests { // nobody else around
		gu.pos = Vec{40, 40}
	}
	g.p.pos = Vec{40, 500}
	c := &Cop{pos: Vec{bullCX + 30, bullCY}, kind: unitPolice}
	g.cops = append(g.cops, c)
	t.Cleanup(func() {
		for i, o := range g.cops {
			if o == c {
				g.cops = append(g.cops[:i], g.cops[i+1:]...)
				break
			}
		}
	})
	got := false
	for i := 0; i < 60 && !got; i++ {
		if v := g.bwPick(a); v == c {
			got = true
		}
	}
	if !got {
		t.Fatal("never picks the policeman in range and in front")
	}
	c.smogT = 0
	g.bwHit(a, c)
	if c.smogT <= 0 {
		t.Error("the horns do not daze the policeman")
	}
	// the pick is not always the nearest: with two visible, both get chosen over many looks
	d := &Cop{pos: Vec{bullCX + 70, bullCY + 10}, kind: unitPolice}
	g.cops = append(g.cops, d)
	seen := map[any]bool{}
	for i := 0; i < 200; i++ {
		seen[g.bwPick(a)] = true
	}
	g.cops = g.cops[:len(g.cops)-1]
	if !seen[c] || !seen[d] {
		t.Errorf("only %d different picks among two visible", len(seen))
	}
}

// v1.8.2: the guests who flee through a gate must be SEEN walking out across the esplanade; they used to vanish right
// in the gate mouth (14-18 px outside the stands), which looked like disappearing in the doorway.
func TestBullWildFleeingGuestsVanishFarFromTheGate(t *testing.T) {
	g := bwParty(t, 1)
	// the player (idle at the start) is not the test: with seed 1 a normal security guard (updateGuard, game.go:3788,
	// stealthy by design; neither the bull nor a killer) got him at ~7 s, the party ended (mode GameOver) and the fleeing
	// guests froze half way, so only 1 of them had left
	prevGod := g.god
	g.god = true
	t.Cleanup(func() { g.god = prevGod })
	seen := map[*Guest]bool{}
	left := 0
	for i := 0; i < 60*30; i++ {
		g.updatePlay(1.0 / 60)
		for _, gu := range g.guests {
			if !gu.gone || seen[gu] {
				continue
			}
			seen[gu] = true
			if _, ok := g.bw.flee[gu]; ok {
				continue
			}
			left++
			// the south ones used to vanish at y 403 (7 px past the stands): now well out on the esplanade
			if gu.pos.Y > bullCY && math.Abs(gu.pos.X-bullCX) < bullGateHalf && gu.pos.Y < bullOutBot+26 {
				t.Errorf("guest vanished in the gate mouth at %v", gu.pos)
			}
		}
	}
	if left < 3 {
		t.Fatalf("only %d guests left through the gates", left)
	}
}
