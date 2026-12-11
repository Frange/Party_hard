package game

import (
	"math"
	"strings"
	"testing"
)

// Tests of DJ SUPERNOVA, the final boss of the station (boss_space*.go), without a window and with fixed dice.

// supGame: the STATION loaded as the normal campaign loads it (no bossBegin, no DEBUG).
func supGame(t *testing.T, two bool) *Game {
	t.Helper()
	g := layerGame(t, two)
	snapshotLang(t)
	snapshotGlobals(t)
	pinSession(t, g, 41)
	pinDice(t, 41)
	prevSnd, prevProg := g.snd, progressFrozen
	progressFrozen = true
	prevProgress, prevChallenge, prevZG := g.progress, g.challenge, zgLive
	stats := map[string]int{}
	for k, v := range g.progress.Stats {
		stats[k] = v
	}
	trophies := map[string]bool{}
	for k, v := range g.progress.Trophies {
		trophies[k] = v
	}
	tier := g.progress.MenuTier
	t.Cleanup(func() {
		g.progress = prevProgress
		g.progress.Stats = stats
		g.progress.Trophies = trophies
		g.progress.MenuTier = tier
		g.snd, progressFrozen = prevSnd, prevProg
		g.taunt = tauntState{}
		g.bossRun, g.boss, g.bossArena = bossRun{}, nil, false
		g.stealth, g.stealthNext, g.fromEditor, g.dcArm = false, false, false, nil
		g.end = nil
		g.loadLevel(0)
		g.dc, g.challenge = nil, prevChallenge
		zgLive = prevZG
		g.mode = ModeMenu
	})
	g.snd = &Sounds{muted: true}
	g.taunt = tauntState{}
	g.bossRun, g.boss = bossRun{}, nil
	g.loadLevel(bossSpace.levelIdx())
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	return g
}

// supFight: the fight itself, phase ph, nobody else in the hall.
func supFight(t *testing.T, two bool, ph int) *Game {
	g := supGame(t, two)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, ph)
	g.boss.pos = bossSpace.land
	return g
}

// supStepUntil: frames until cond (max secs); false when it never came.
func supStepUntil(g *Game, secs float64, cond func() bool) bool {
	for i := 0; i < int(secs*60) && g.mode == ModePlay; i++ {
		if cond() {
			return true
		}
		g.time += 1.0 / 60
		g.updateBoss(1.0 / 60)
	}
	return cond()
}

// ---- the row of the table, the party, the compulsory fight -------------------------------------------------------------

func TestSpaceBossIsTheFinalRowOfTheCampaign(t *testing.T) {
	g := supGame(t, false)
	d := bossSpace
	if !d.live || d.row != 29 || d.levelIdx() != campaignN-1 || campaignSlotOf(d.levelIdx())+1 != 29 {
		t.Fatalf("DJ SUPERNOVA must be the live boss of row 29, the last party: live %v row %d idx %d slot %d", d.live, d.row, d.levelIdx(), campaignSlotOf(d.levelIdx())+1)
	}
	if levelDefs[d.levelIdx()].Title != "ESTACIÓN ESPACIAL" || campaignLevels[d.levelIdx()].icon != "station" {
		t.Errorf("the party of the boss is %q", levelDefs[d.levelIdx()].Title)
	}
	if bossDefByID(bossSpaceID) != d || bossDefForLevel(d.levelIdx()) != d {
		t.Error("the table does not find him")
	}
	if g.boss == nil || !g.bossRun.on || g.bossRun.id != bossSpaceID || g.boss.phase != bpSeated || g.bossArena {
		t.Fatalf("the normal campaign must start the station in boss mode, seated: %+v", g.bossRun)
	}
	if g.bossOn() || !g.bossProtects(g.boss.dj) {
		t.Error("before he jumps it is a normal party, and the DJ is protected")
	}
	if d.hp != 44 || len(d.phases) != 4 || len(d.cuts) != 3 || len(d.songs) != 4 || g.boss.maxHP != 44 {
		t.Errorf("44 blows, 4 phases, 4 songs: hp %d phases %d cuts %v songs %d", d.hp, len(d.phases), d.cuts, len(d.songs))
	}
	if g.boss.dj == nil || dist(g.boss.dj.pos, d.home) > 1 || g.boss.dj.name != "DJ SUPERNOVA" {
		t.Fatalf("the DJ is not in the middle of his console: %+v", g.boss.dj)
	}
	// compulsory: the last guest does not complete the party; the won party plays the boss too and keeps its state
	g.bossKillCrowd()
	g.guests[0].dead = true
	g.checkDone()
	if g.mode != ModePlay {
		t.Fatalf("with the boss alive the party cannot end by killing the guests (mode %d)", g.mode)
	}
	g.progress.Stats["won_31"] = 1
	g.loadLevel(d.levelIdx())
	if g.boss == nil || g.progress.Stats["won_31"] != 1 {
		t.Fatal("a won party plays the boss and keeps its won state")
	}
}

func TestSpaceBossOnlyInTheNormalCampaign(t *testing.T) {
	g := supGame(t, false)
	si := bossSpace.levelIdx()
	for _, mode := range []string{"stealth", "daily", "editor"} {
		g.bossRun, g.boss = bossRun{}, nil
		g.stealth, g.fromEditor, g.dcArm = false, false, nil
		switch mode {
		case "stealth":
			g.stealthNext = true
		case "editor":
			g.fromEditor = true
		case "daily":
			d := g.dailyToday()
			d.level = si
			g.dcArm = &d
		}
		g.loadLevel(si)
		if g.boss != nil || g.bossRun.on || g.bossArena {
			t.Errorf("%s: the boss must not be in this mode", mode)
		}
		for _, p := range g.lvl.Def.Props {
			if p.Kind == "space_console" {
				t.Errorf("%s: the console of the boss is in the party", mode)
			}
		}
	}
	g.stealth, g.fromEditor, g.dcArm = false, false, nil
	for i := 0; i < len(levelDefs); i++ { // the random pool and every other party that has no boss of its own
		if i == si || bossDefForLevel(i) != nil {
			continue
		}
		g.loadLevel(i)
		if g.boss != nil || g.bossRun.on {
			t.Fatalf("party %d (%s) has a boss", i, levelDefs[i].Title)
		}
	}
	g.loadLevel(si)
	if g.boss == nil || g.boss.def != bossSpace {
		t.Fatal("back in the station the boss is there again")
	}
	g.loadLevel(0)
	if g.boss != nil || g.bossRun.on || g.bossArena {
		t.Fatal("leaving clears the mode")
	}
}

func TestSpaceBossDebugPageAndFlag(t *testing.T) {
	g := supGame(t, false)
	found := false
	for _, r := range g.bossDebugRows() {
		if r.label == bossRowPrefix+"DJ SUPERNOVA" {
			found = true
		}
	}
	if !found {
		t.Error("DEBUG > JEFES does not list DJ SUPERNOVA by itself")
	}
	g.bossRun, g.boss = bossRun{}, nil
	if !g.bossStart(bossSpaceID, 2) || g.boss == nil || g.bossRun.defeats != 2 {
		t.Fatalf("-boss space -bossdeaths 2 did not start: %+v", g.bossRun)
	}
}

// ---- the console is protected until the last guest dies; then he jumps ------------------------------------------------

func TestSpaceBossProtectedUntilNoGuestsThenJumps(t *testing.T) {
	g := supGame(t, false)
	b := g.boss
	g.p.pos = Vec{b.dj.pos.X, b.dj.pos.Y + 34}
	for i := 0; i < 5; i++ { // nothing hurts the protected DJ
		g.killGuest(b.dj, true)
		g.p.cooldown = 0
		g.stab()
	}
	if b.dj.out() || g.djDead || b.hp != 44 || b.shld <= 0 {
		t.Fatalf("the protected DJ was hurt: dead %v djDead %v hp %d shield %v", b.dj.dead, g.djDead, b.hp, b.shld)
	}
	if left := g.bossCrowdLeft(); left < 30 {
		t.Fatalf("the party has only %d people besides the DJ", left)
	}
	// space for the console: nobody can stand within the blow of the DJ, and there is room all round
	l := g.lvl
	for a := 0.0; a < 2*math.Pi; a += 0.1 {
		for r := 0.0; r < 60; r += 2 {
			p := Vec{bossSpace.home.X + math.Cos(a)*r, bossSpace.home.Y + math.Sin(a)*r}
			if l.Free(p) && dist(p, bossSpace.home) < 30 {
				t.Fatalf("a player can stand at %v, %.0f px from the DJ", p, dist(p, bossSpace.home))
			}
		}
	}
	st := bossSpace.stage
	if math.Abs(st.Center().X-480) > 1 || math.Abs(b.dj.pos.X-480) > 1 {
		t.Errorf("the console is not centred: %v", st)
	}
	for _, p := range []Vec{{st.X - 30, st.Y + st.H/2}, {st.X + st.W + 30, st.Y + st.H/2}, {480, st.Y - 26}, {480, st.Y + st.H + 30}, bossSpace.land} {
		if q := l.NearestFree(p); dist(p, q) > 6 || l.Path(l.Def.Start, q) == nil {
			t.Errorf("no walkable room round the console at %v", p)
		}
	}
	// the last one dies: he jumps
	for _, gu := range g.guests {
		if gu != b.dj && !gu.out() {
			gu.dead = true
		}
	}
	for _, gd := range g.guards {
		gd.dead = true
	}
	bossStep(g, 2)
	if b.phase != bpJump || !g.bossArena {
		t.Fatalf("with nobody left he must jump: phase %d arena %v", b.phase, g.bossArena)
	}
	bossStep(g, int(bossJumpT*60)+3)
	if b.phase != bpFight || dist(b.pos, bossSpace.land) > 8 || b.songPhase != 0 {
		t.Fatalf("after the leap: phase %d pos %v song %d", b.phase, b.pos, b.songPhase)
	}
}

// ---- the arena is clean, nobody gets stuck, nobody new comes ---------------------------------------------------------------

// supFlood: the free 8 px cells of the arena reachable from the points.
func supFlood(g *Game, from []Vec) (reach map[[2]int]bool, free int) {
	a := bossSpace.arena
	ok := func(cx, cy int) bool {
		x, y := float64(cx)*8+4, float64(cy)*8+4
		return a.Has(x, y) && g.lvl.Free(Vec{x, y}) && !g.lvl.SolidP(x, y)
	}
	for cy := int(a.Y / 8); cy <= int((a.Y+a.H)/8); cy++ {
		for cx := int(a.X / 8); cx <= int((a.X+a.W)/8); cx++ {
			if ok(cx, cy) {
				free++
			}
		}
	}
	reach = map[[2]int]bool{}
	var q [][2]int
	for _, p := range from {
		c := [2]int{int(p.X / 8), int(p.Y / 8)}
		if ok(c[0], c[1]) && !reach[c] {
			reach[c] = true
			q = append(q, c)
		}
	}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if !reach[n] && ok(n[0], n[1]) {
				reach[n] = true
				q = append(q, n)
			}
		}
	}
	return
}

func TestSpaceBossArenaIsCleanAndNobodyGetsStuck(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := supGame(t, two)
		d := bossSpace
		inArena := 0
		for _, p := range g.lvl.Props {
			if !d.keeps(p) && p.Name != "space_console" && (d.arena.Has(p.X, p.Y) || p.Foot.Hits(d.arena)) {
				inArena++
			}
		}
		if inArena < 4 {
			t.Fatalf("only %d props stand in the hall before the jump: the test would prove nothing", inArena)
		}
		g.veh = append(g.veh, &Vehicle{})
		g.amb = append(g.amb, &Ambient{})
		g.bossKillCrowd()
		bossStep(g, 2)
		if g.boss.phase != bpJump || !g.bossArena {
			t.Fatalf("2P %v: he must jump (phase %d)", two, g.boss.phase)
		}
		doors, console, disc := 0, 0, 0
		for _, p := range g.lvl.Props {
			switch {
			case p.Name == "space_door_v" || p.Name == "space_door_h":
				doors++
			case p.Name == "space_console":
				console++
			case p.Name == "space_disc":
				disc++
			case d.arena.Has(p.X, p.Y) || p.Foot.Hits(d.arena):
				t.Errorf("2P %v: %s still stands in the hall at %.0f,%.0f", two, p.Name, p.X, p.Y)
			}
		}
		if console != 1 || disc != 1 {
			t.Errorf("2P %v: the console and its floor must stay in the hall: %d / %d", two, console, disc)
		}
		if doors != 4 {
			t.Errorf("the four gates (two docks, two modules) must be closed: %d doors", doors)
		}
		if len(g.veh) != 0 || len(g.amb) != 0 {
			t.Error("the ambient cars must go")
		}
		// no solid inside the walkable floor but the console and the doors: every free cell is reachable from the start
		starts := []Vec{d.start, {d.start.X + 22, d.start.Y}, d.land}
		for _, p := range g.players() {
			if !d.arena.Has(p.pos.X, p.pos.Y) || g.lvl.SolidP(p.pos.X, p.pos.Y) {
				t.Errorf("a player is outside the hall or in a solid: %v", p.pos)
			}
			starts = append(starts, p.pos)
		}
		reach, free := supFlood(g, starts)
		if free < 1000 || len(reach) != free {
			t.Errorf("2P %v: %d of %d free cells are reachable: somebody could be trapped", two, len(reach), free)
		}
		if f := g.bossFloorFrac(d); f < 0.8 {
			t.Errorf("only %.0f%% of the hall is free floor", f*100)
		}
		for _, p := range append([]Vec{d.start, d.land}, d.spots...) {
			if !g.lvl.Free(p) || g.lvl.SolidP(p.X, p.Y) {
				t.Errorf("key point %v is not free floor", p)
			}
		}
		// the gates really close: nothing walkable leads out of the hall
		for _, q := range []Vec{{230, 270}, {480, 120}, {480, 424}, {730, 270}} {
			if g.lvl.Path(d.start, q) != nil && g.lvl.Free(q) {
				t.Errorf("the hall is not closed: the path reaches %v", q)
			}
		}
	}
}

func TestSpaceBossNoNewPeopleAndTheZeroGravityIsOff(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := supGame(t, two)
		// the twist of the station is floating right now...
		z := &twistZeroG{lvl: g.lvl, phase: zgFloat, at: []float64{1, 2}, dur: []float64{9, 9}, bodyV: map[*Body]Vec{}}
		zgLive = z
		g.bossKillCrowd()
		bossStep(g, 2)
		if !g.bossArena {
			t.Fatal("no arena")
		}
		if zeroGOn(g.lvl) {
			t.Fatal("the zero gravity of the station must be off when he jumps: his gravity is his attack")
		}
		if !g.arrivalsClosed() {
			t.Error("the arrivals must be closed")
		}
		for i := 0; i < 1800; i++ {
			g.arrivals, g.arrivalT, g.eventT = 0, 0, 0
			g.blaze.pyroAt, g.blaze.pyroDone = 1, false
			g.slasherT, g.slasherDone = 0, false
			g.boss.immT = [2]float64{1e9, 1e9}
			z.phase = zgFloat // (somebody tries to start it again)
			g.addGuestAt(Vec{480, 400})
			g.stars, g.wanted = 3, 3
			if i%20 == 0 {
				g.guests = append(g.guests, &Guest{pos: Vec{300, 380}, cs: g.guests[0].cs, state: gIdle})
				g.guards = append(g.guards, &Guard{pos: Vec{320, 380}, cs: g.guests[0].cs})
				g.cops = append(g.cops, &Cop{})
			}
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				t.Fatalf("2P %v tick %d: mode %d (%s)", two, i, g.mode, g.loseReason)
			}
			if n := bossLiveGuests(g); n != 0 {
				t.Fatalf("2P %v tick %d: %d guests alive in the fight", two, i, n)
			}
			if g.stars != 0 || g.wanted != 0 || len(g.cops) != 0 {
				t.Fatalf("2P %v tick %d: stars %d wanted %.0f cops %d", two, i, g.stars, g.wanted, len(g.cops))
			}
			if zeroGOn(g.lvl) {
				t.Fatalf("2P %v tick %d: the zero gravity came back", two, i)
			}
		}
	}
}

func TestSpaceBossRestartIsOnlyTheFight(t *testing.T) {
	g := supFight(t, false, 2)
	b := g.boss
	b.hp = 6
	b.immT[0] = 0
	g.bossHurt(g.p, b.pos, baMeteors)
	b.immT[0] = 0
	g.bossHurt(g.p, b.pos, baMeteors)
	if g.mode != ModeLose || g.bossRun.defeats != 1 {
		t.Fatalf("he killed me: mode %d defeats %d", g.mode, g.bossRun.defeats)
	}
	guests := len(g.guests)
	g.bossRestartFight()
	nb := g.boss
	if nb == b || nb.hp != nb.maxHP || nb.hp != 44 || nb.phase != bpJump || g.mode != ModePlay {
		t.Fatalf("the fight must start again with all his life: hp %d phase %d mode %d", nb.hp, nb.phase, g.mode)
	}
	if len(g.guests) != guests || !g.bossArena {
		t.Error("the party must not load again: no new guests, the arena stays")
	}
	if nb.sp != nil && (len(nb.sp.fakes) != 0 || len(nb.sp.meteors) != 0) {
		t.Error("the new try starts without effects")
	}
	if !g.lvl.Free(g.p.pos) || g.lvl.SolidP(g.p.pos.X, g.p.pos.Y) {
		t.Errorf("the player must restart on free floor: %v", g.p.pos)
	}
}

// ---- the attacks -----------------------------------------------------------------------------------------------------------

func TestSpaceBossAttackRowsWarnAndStun(t *testing.T) {
	for _, a := range []bossAtk{baMeteors, baGravity, baBlackHole, baClones, baTeleBehind} {
		r := bossAttacks[a]
		if r == nil || r.name == "" || r.windBegin == nil || r.floor == nil {
			t.Fatalf("attack %d has an incomplete row: %+v", a, r)
		}
		if r.warn < 1.0 {
			t.Errorf("%s: a warning of %.1f s is too short for an accessible fight", r.name, r.warn)
		}
		if r.stun < 1.0 || r.stun > 2.5 {
			t.Errorf("%s: dizzy for %.1f s (1 to 2.5)", r.name, r.stun)
		}
		if r.act <= 0 && r.actTick == nil {
			t.Errorf("%s: no duration", r.name)
		}
		for _, d := range bossSpace.hints[a] {
			if strings.TrimSpace(d) == "" {
				t.Errorf("%s: no hint for Murrey in both languages", r.name)
			}
		}
	}
	if bossAttacks[baTeleBehind].warn*(1-supBehindK) < 0.5 {
		t.Error("the ring that stops following warns less than half a second")
	}
	// every attack of every phase is in the table, and every phase has its own
	for pi, ph := range bossSpace.phases {
		for _, a := range ph.attacks {
			if bossAttacks[a] == nil {
				t.Errorf("phase %d: attack %d is not in the table", pi, a)
			}
		}
	}
	in := func(ph int, a bossAtk) bool {
		for _, x := range bossSpace.phases[ph].attacks {
			if x == a {
				return true
			}
		}
		return false
	}
	if !in(0, baMeteors) || !in(0, baClones) || !in(0, baTeleBehind) || in(0, baGravity) || in(0, baBlackHole) {
		t.Error("phase 1: meteors, clones and the fall behind you")
	}
	if !in(1, baGravity) || in(1, baBlackHole) || !in(2, baBlackHole) || !in(3, baBlackHole) {
		t.Error("gravity from phase 2, the black hole from phase 3")
	}
}

func TestSpaceBossMeteorsAreShadowsThenCrash(t *testing.T) {
	for ph := 0; ph < 4; ph++ {
		g := supFight(t, false, ph)
		b := g.boss
		b.immT = [2]float64{}
		g.p.pos = Vec{330, 372}
		g.bossStartAttack(baMeteors)
		ms := b.sp.meteors
		if len(ms) != supPhases[ph].meteors {
			t.Fatalf("phase %d: %d shadows, want %d", ph, len(ms), supPhases[ph].meteors)
		}
		near := 1e9
		for i, m := range ms {
			near = math.Min(near, dist(m.pos, g.p.pos))
			if !bossSpace.arena.Has(m.pos.X, m.pos.Y) || !g.lvl.Free(m.pos) || bossSpace.stage.Grow(supMeteorR).Has(m.pos.X, m.pos.Y) {
				t.Errorf("shadow %d at %v is not on the free floor of the hall", i, m.pos)
			}
			for j := i + 1; j < len(ms); j++ {
				if dist(m.pos, ms[j].pos) < supMeteorMin-0.1 {
					t.Errorf("shadows %d and %d overlap", i, j)
				}
			}
		}
		if near > 27 {
			t.Errorf("phase %d: the first shadow is %.0f px from you: you would never have to move", ph, near)
		}
		// the warning: nothing falls and nobody is hurt
		warn := g.bossWarn(baMeteors)
		if !supStepUntil(g, warn+0.5, func() bool { return b.st == bsAct }) || b.stT > 0.5 {
			t.Fatal("the warning never ended")
		}
		if b.hits[0] != 0 {
			t.Fatalf("hurt during the warning")
		}
		// a safe spot exists, nearby
		safe := false
		var at Vec
		for x := 260.0; x < 700 && !safe; x += 8 {
			for y := 150.0; y < 395 && !safe; y += 8 {
				q := Vec{x, y}
				if !g.lvl.Free(q) || g.lvl.SolidP(x, y) {
					continue
				}
				ok := true
				for _, m := range ms {
					if dist(m.pos, q) < supMeteorR+10 {
						ok = false
					}
				}
				if ok && dist(q, g.p.pos) < 160 {
					safe, at = true, q
				}
			}
		}
		if !safe {
			t.Fatalf("phase %d: no safe spot within reach", ph)
		}
		g.p.pos = at
		supStepUntil(g, 12, func() bool { return b.st == bsStun })
		if b.hits[0] != 0 {
			t.Errorf("phase %d: standing on a safe spot you were hurt", ph)
		}
		if b.st != bsStun || len(b.sp.meteors) != 0 {
			t.Errorf("phase %d: the attack did not end (st %d)", ph, b.st)
		}
	}
	// standing in a shadow hurts
	g := supFight(t, false, 1)
	b := g.boss
	b.immT = [2]float64{}
	g.p.pos = Vec{330, 372}
	g.bossStartAttack(baMeteors)
	g.p.pos = b.sp.meteors[0].pos
	supStepUntil(g, 8, func() bool { return b.hits[0] > 0 || b.st == bsStun })
	if b.hits[0] != 1 {
		t.Errorf("a rock on your head must hurt (hits %d)", b.hits[0])
	}
}

func TestSpaceBossGravityPullsAndTheGreenRingIsSafe(t *testing.T) {
	// the control: standing still near the middle, the laser reaches you
	g := supFight(t, false, 1)
	b := g.boss
	b.immT = [2]float64{}
	g.bossStartAttack(baGravity)
	fx := b.sp
	if dist(fx.gC, bossSpace.stage.Center()) > 1 {
		t.Fatalf("the gravity pulls to the console: %v", fx.gC)
	}
	fx.gA0 = -fx.gDir * 0.9 // the laser starts a little behind a player who stands at angle 0
	g.p.pos = g.lvl.NearestFree(Vec{fx.gC.X + 66, fx.gC.Y})
	if !supStepUntil(g, 3, func() bool { return b.st == bsAct }) {
		t.Fatal("the warning never ended")
	}
	if b.hits[0] != 0 {
		t.Fatal("hurt during the warning")
	}
	if fx.gOn {
		// the pull itself, from outside the ring: towards the middle, slower than a walking player (a second of it)
		probe := g.lvl.NearestFree(Vec{fx.gC.X + 150, fx.gC.Y})
		save := g.p.pos
		g.p.pos = probe
		b.immT = [2]float64{1e9, 1e9}
		start := dist(probe, fx.gC)
		for i := 0; i < 60; i++ {
			g.time += 1.0 / 60
			g.updateBoss(1.0 / 60)
		}
		if moved := start - dist(g.p.pos, fx.gC); moved < 3 || moved > supGravPull*1.2 {
			t.Errorf("the pull moved the player %.1f px in a second (it must be between 3 and %.0f)", moved, supGravPull)
		}
		g.p.pos = save
		b.immT = [2]float64{}
	}
	supStepUntil(g, 6, func() bool { return b.hits[0] > 0 || b.st == bsStun })
	if b.hits[0] != 1 {
		t.Errorf("the laser must hurt off the green ring (hits %d)", b.hits[0])
	}
	// the safe way: stay on the green ring, walking outwards against the pull
	for _, ph := range []int{1, 3} {
		g = supFight(t, false, ph)
		b = g.boss
		b.immT = [2]float64{}
		g.bossStartAttack(baGravity)
		fx = b.sp
		a0 := fx.gA0 + 0.3
		g.p.pos = g.lvl.NearestFree(Vec{fx.gC.X + math.Cos(a0)*supGravR, fx.gC.Y + math.Sin(a0)*supGravR})
		for i := 0; i < 60*14 && g.mode == ModePlay && b.st != bsStun; i++ {
			if b.st == bsAct && dist(g.p.pos, fx.gC) < supGravR { // a player who walks out when the pull drags him in
				g.spaceMoveForTest(&g.p.pos, Vec{g.p.pos.X + (g.p.pos.X - fx.gC.X), g.p.pos.Y + (g.p.pos.Y - fx.gC.Y)}, 46.0/60)
			}
			g.time += 1.0 / 60
			g.updateBoss(1.0 / 60)
			if b.st == bsAct && b.stT > 0.2 {
				if d := dist(g.p.pos, fx.gC); math.Abs(d-supGravR) > supGravHW+2 {
					t.Fatalf("phase %d: the bot left the ring (d=%.0f)", ph, d)
				}
			}
		}
		if b.hits[0] != 0 || b.st != bsStun {
			t.Errorf("phase %d: standing on the green ring you are hurt (hits %d, st %d)", ph, b.hits[0], b.st)
		}
	}
}

// spaceMoveForTest: a plain walk of the bot in the test (no collision: the ring is in the open floor).
func (g *Game) spaceMoveForTest(p *Vec, to Vec, step float64) {
	g.supMove(p, to, step, bossSpace.arena)
}

func TestSpaceBossBlackHoleDragsButYouCanWalkAway(t *testing.T) {
	g := supFight(t, false, 2)
	b := g.boss
	b.immT = [2]float64{}
	g.p.pos = Vec{330, 372}
	g.bossStartAttack(baBlackHole)
	fx := b.sp
	if d := dist(fx.hPos, g.p.pos); d < 70 || bossSpace.stage.Grow(40).Has(fx.hPos.X, fx.hPos.Y) {
		t.Errorf("the hole opens %.0f px from you (or on the console) at %v", d, fx.hPos)
	}
	if !supStepUntil(g, 3, func() bool { return b.st == bsAct }) {
		t.Fatal("no attack after the warning")
	}
	if b.hits[0] != 0 || fx.hOn != true {
		t.Fatalf("the hole must be on and the warning harmless (hits %d)", b.hits[0])
	}
	// dragged: put the player in the pull, he goes towards the hole but slower than he walks
	g.p.pos = g.lvl.NearestFree(Vec{fx.hPos.X + 80, fx.hPos.Y})
	d0 := dist(g.p.pos, fx.hPos)
	for i := 0; i < 30; i++ {
		g.time += 1.0 / 60
		g.updateBoss(1.0 / 60)
	}
	if moved := d0 - dist(g.p.pos, fx.hPos); moved < 2 || moved > supHolePull*0.5+6 {
		t.Errorf("half a second of pull moved the player %.1f px", moved)
	}
	// ...and a player that walks away gets out of it
	for i := 0; i < 60*3 && b.st == bsAct; i++ {
		g.supMove(&g.p.pos, Vec{g.p.pos.X + (g.p.pos.X - fx.hPos.X), g.p.pos.Y + (g.p.pos.Y - fx.hPos.Y)}, 46.0/60, bossSpace.arena)
		g.time += 1.0 / 60
		g.updateBoss(1.0 / 60)
	}
	if b.hits[0] != 0 {
		t.Error("walking away from the black hole must be enough")
	}
	// the core hurts
	g2 := supFight(t, false, 2)
	b2 := g2.boss
	b2.immT = [2]float64{}
	g2.bossStartAttack(baBlackHole)
	supStepUntil(g2, 3, func() bool { return b2.st == bsAct })
	g2.p.pos = b2.sp.hPos
	supStepUntil(g2, 1, func() bool { return b2.hits[0] > 0 })
	b2.immT = [2]float64{1e9, 1e9}
	if b2.hits[0] != 1 {
		t.Errorf("the core of the black hole must hurt (hits %d)", b2.hits[0])
	}
	supStepUntil(g2, 8, func() bool { return b2.st == bsStun })
	if b2.st != bsStun || b2.sp.hOn {
		t.Errorf("the hole must close when the attack ends (st %d)", b2.st)
	}
}

func TestSpaceBossClonesOnlyTheRealOneTakesBlows(t *testing.T) {
	g := supFight(t, false, 1)
	b := g.boss
	b.immT = [2]float64{1e9, 1e9} // (nothing hurts: only the blows are watched)
	g.p.pos = Vec{330, 372}
	g.bossStartAttack(baClones)
	fx := b.sp
	if len(fx.slots) != 4 || fx.realSlot < 0 || fx.realSlot > 3 {
		t.Fatalf("four slots: %v real %d", fx.slots, fx.realSlot)
	}
	if !supStepUntil(g, 3, func() bool { return b.st == bsAct }) {
		t.Fatal("no attack after the warning")
	}
	if len(fx.fakes) != 3 {
		t.Fatalf("three holograms, got %d", len(fx.fakes))
	}
	for _, f := range fx.fakes {
		if dist(f.pos, b.pos) < 20 {
			t.Error("a hologram is on top of the real one")
		}
	}
	if supCastsShadow(true) || !supCastsShadow(false) {
		t.Error("the holograms cast NO shadow and the real one does (Murrey's hint)")
	}
	// the blow on a hologram dissolves it: no life, no points, not counted
	hp, hits, pts := b.hp, b.hitsDone, g.points
	f := fx.fakes[0]
	g.p.pos = Vec{f.pos.X + 10, f.pos.Y}
	b.pos = Vec{900, 900} // (the real one far away)
	if !g.bossStab(g.p) || !f.gone {
		t.Fatalf("the blow on the hologram did nothing (gone %v)", f.gone)
	}
	if b.hp != hp || b.hitsDone != hits || g.points != pts || b.phase != bpFight {
		t.Errorf("a hologram counts: hp %d->%d hits %d->%d points %d->%d", hp, b.hp, hits, b.hitsDone, pts, g.points)
	}
	// v1.9.213: the real one takes blows during the attack too
	b.pos, b.prot = Vec{g.p.pos.X + 12, g.p.pos.Y}, 0
	if !g.bossStab(g.p) || b.hp != hp-1 {
		t.Errorf("the real one must take the blow during the attack (hp %d)", b.hp)
	}
	hp, hits, b.taken = b.hp, b.hitsDone, 0
	// dizzy: the real one takes it, the holograms are still there and dissolve when the dizziness ends
	b.pos = fx.slots[fx.realSlot]
	supStepUntil(g, 6, func() bool { return b.st == bsStun })
	if b.st != bsStun {
		t.Fatal("never dizzy")
	}
	alive := 0
	for _, f := range fx.fakes {
		if !f.gone {
			alive++
		}
	}
	if alive == 0 {
		t.Error("the holograms must stay while he is dizzy: the player has to find the real one")
	}
	g.p.pos = Vec{b.pos.X + 12, b.pos.Y}
	b.prot = 0
	if !g.bossStab(g.p) || b.hp != hp-1 || b.hitsDone != hits+1 {
		t.Errorf("the real one must take the blow: hp %d (want %d)", b.hp, hp-1)
	}
	supStepUntil(g, 4, func() bool { return b.st == bsMove })
	bossStep(g, 40)
	if len(fx.fakes) != 0 {
		t.Errorf("the holograms must be gone when he stops being dizzy: %d left", len(fx.fakes))
	}
}

func TestSpaceBossAHologramThatTouchesYouHurtsAndVanishes(t *testing.T) {
	g := supFight(t, false, 1)
	b := g.boss
	b.immT = [2]float64{}
	g.p.pos = Vec{330, 372}
	g.bossStartAttack(baClones)
	supStepUntil(g, 3, func() bool { return b.st == bsAct })
	f := b.sp.fakes[0]
	g.p.pos = g.lvl.NearestFree(Vec{f.pos.X + 6, f.pos.Y})
	supStepUntil(g, 1, func() bool { return f.gone })
	if !f.gone || b.hits[0] != 1 {
		t.Errorf("a hologram on you must hurt once and dissolve (gone %v hits %d)", f.gone, b.hits[0])
	}
}

func TestSpaceBossFallsBehindYouWithAWarningRing(t *testing.T) {
	g := supFight(t, false, 0)
	b := g.boss
	b.immT = [2]float64{}
	g.p.pos = Vec{400, 372}
	g.p.dir = DirRight
	g.bossStartAttack(baTeleBehind)
	fx := b.sp
	if fx.lock.X >= g.p.pos.X-20 || math.Abs(fx.lock.Y-g.p.pos.Y) > 12 {
		t.Errorf("the ring must be BEHIND the player (who looks right): %v vs %v", fx.lock, g.p.pos)
	}
	warn := g.bossWarn(baTeleBehind)
	// he is gone while the ring follows, and the ring locks at the end of its follow time
	supStepUntil(g, warn*0.3, func() bool { return b.stT >= warn*0.3 })
	if !fx.hidden {
		t.Error("he must have vanished in smoke")
	}
	g.p.pos = Vec{500, 330}
	g.p.dir = DirUp
	bossStep(g, 2)
	moved := fx.lock
	if dist(moved, Vec{500, 330 + 40}) > 14 {
		t.Errorf("the ring follows the player while it is not locked: %v", moved)
	}
	supStepUntil(g, warn, func() bool { return b.stT >= warn*(supBehindK+0.05) })
	locked := fx.lock
	g.p.pos = Vec{600, 250}
	bossStep(g, 3)
	if fx.lock != locked {
		t.Error("the ring moved after it locked")
	}
	if (1-supBehindK)*warn < 0.5 {
		t.Errorf("the locked ring shows only %.2f s", (1-supBehindK)*warn)
	}
	if !b.air || fx.hidden || fx.lift <= 0 {
		t.Errorf("he must fall from above onto the ring (air %v hidden %v lift %.0f)", b.air, fx.hidden, fx.lift)
	}
	// standing elsewhere nothing happens; staying on the ring hurts
	supStepUntil(g, 2, func() bool { return b.st == bsStun })
	if b.hits[0] != 0 || b.air {
		t.Errorf("hurt away from the ring (hits %d) or still in the air", b.hits[0])
	}
	g2 := supFight(t, false, 0)
	b2 := g2.boss
	b2.immT = [2]float64{}
	g2.p.pos = Vec{400, 372}
	g2.p.dir = DirRight
	g2.bossStartAttack(baTeleBehind)
	supStepUntil(g2, 2, func() bool { return b2.st == bsAct })
	g2.p.pos = b2.sp.lock
	b2.pos = b2.sp.lock
	behindActBegin(g2)
	if b2.hits[0] != 1 {
		t.Errorf("the landing must hurt who stays under it (hits %d)", b2.hits[0])
	}
}

func TestSpaceBossEveryAttackRunsToTheEnd(t *testing.T) {
	for _, two := range []bool{false, true} {
		for ph := 0; ph < 4; ph += 3 {
			for _, a := range []bossAtk{baMeteors, baGravity, baBlackHole, baClones, baTeleBehind, baScream} {
				g := supFight(t, two, ph)
				b := g.boss
				b.immT = [2]float64{1e9, 1e9}
				g.players()[0].pos = Vec{330, 372}
				if two {
					g.players()[1].pos = Vec{630, 372}
				}
				b.gap = 99
				g.bossStartAttack(a)
				if !supStepUntil(g, 20, func() bool { return b.st == bsStun || b.st == bsMove }) {
					t.Errorf("2P %v phase %d: %s never ended (st %d)", two, ph, bossAttacks[a].name, b.st)
				}
				if b.air {
					t.Errorf("%s: he stays in the air", bossAttacks[a].name)
				}
				if b.sp != nil && (len(b.sp.meteors) != 0 || b.sp.gOn || b.sp.hOn || b.sp.hidden) {
					t.Errorf("%s: effects left after the attack", bossAttacks[a].name)
				}
			}
		}
	}
}

// ---- the phases, the songs, the life --------------------------------------------------------------------------------------

func TestSpaceBossFifteenBlowsFourPhasesFourSongs(t *testing.T) {
	g := supFight(t, false, 0)
	b := g.boss
	bpm := []float64{112, 138, 146, 170}
	seen := map[string]bool{}
	for i, st := range bossSpace.songs {
		sg, ok := genreSongs[st]
		if !ok || seen[st] {
			t.Fatalf("song %d (%s) is missing or repeated", i, st)
		}
		seen[st] = true
		if sg.bpm != bpm[i] {
			t.Errorf("song %d plays at %.0f bpm, want %.0f", i, sg.bpm, bpm[i])
		}
	}
	banners := []string{}
	phaseAt := map[int]int{} // blows done -> phase after
	for n := 1; n <= 44; n++ {
		if b.st == bsPhase {
			b.st, b.stT = bsMove, 0
		}
		b.st, b.stT, b.stDur, b.prot, b.shieldT = bsStun, 0, 99, 0, 0
		b.pos = Vec{480, 348}
		b.taken, b.owe = 0, false
		g.p.pos = Vec{b.pos.X + 12, b.pos.Y}
		if !g.bossStab(g.p) {
			t.Fatalf("blow %d did nothing", n)
		}
		phaseAt[n] = b.ph
		if n < 44 && b.st == bsPhase {
			banners = append(banners, b.banner)
			if b.songPhase != b.ph {
				t.Errorf("blow %d: song %d, phase %d", n, b.songPhase, b.ph)
			}
		}
	}
	if b.phase != bpDying || b.hp != 0 {
		t.Fatalf("44 blows must kill him: phase %d hp %d", b.phase, b.hp)
	}
	if phaseAt[10] != 0 || phaseAt[11] != 1 || phaseAt[22] != 2 || phaseAt[33] != 3 || phaseAt[43] != 3 {
		t.Errorf("the phases change at the wrong blows: %v", phaseAt)
	}
	want := []string{"FASE 2: GRAVEDAD CERO", "FASE 3: AGUJERO NEGRO", "FASE 4: SUPERNOVA"}
	if len(banners) != 3 || banners[0] != want[0] || banners[1] != want[1] || banners[2] != want[2] {
		t.Errorf("banners %v", banners)
	}
}

func TestSpaceBossTwoPlayersHaveMoreLife(t *testing.T) {
	g1 := supGame(t, false)
	if g1.boss.maxHP != 44 {
		t.Fatalf("1P life %d", g1.boss.maxHP)
	}
	g := supGame(t, true)
	hp, cuts := bossSpace.lifeFor(true)
	want := int(math.Round(44 * bossTwoPlayerHP))
	if g.boss.maxHP != want || hp != want || want != 84 || g.boss.hp != want {
		t.Errorf("2P life %d (want %d = 44 x %.1f)", g.boss.maxHP, want, bossTwoPlayerHP)
	}
	if len(cuts) != 3 || cuts[0] <= cuts[1] || cuts[1] <= cuts[2] || cuts[0] >= want {
		t.Errorf("2P cuts %v", cuts)
	}
}

func TestSpaceBossMurreyAndGentlerAfterFiveDefeats(t *testing.T) {
	snapshotLang(t)
	g := supFight(t, false, 1)
	b := g.boss
	// every death at HIS hands is a defeat
	for n := 1; n <= 8; n++ {
		b = g.boss
		b.immT = [2]float64{}
		b.hits[0] = 0
		g.bossHurt(g.p, b.pos, baClones)
		if n == 1 && b.hits[0] != 1 {
			t.Fatalf("the first blow must land: %d", b.hits[0])
		}
		b.immT = [2]float64{}
		g.bossHurt(g.p, b.pos, baClones)
		if g.mode != ModeLose {
			t.Fatalf("round %d: the second blow must kill (mode %d)", n, g.mode)
		}
		if g.bossRun.defeats != n {
			t.Fatalf("round %d: defeats %d", n, g.bossRun.defeats)
		}
		if n == 5 { // Murrey on the 5th defeat, with the hint of the attack that hurt last
			if !g.bossTauntRetry(func() {}) {
				t.Fatal("Murrey must come on the 5th defeat")
			}
			for _, lang := range []string{"es", "en"} {
				uiLang = lang
				txt := g.bossTauntText()
				key := map[string]string{"es": "hologramas", "en": "Holograms"}[lang]
				if !strings.Contains(txt, key) {
					t.Errorf("Murrey's card (%s) must carry the hint of the clones: %q", lang, txt)
				}
			}
			g.taunt = tauntState{}
		}
		if n < 8 {
			g.bossRestartFight()
			bossFightNow(g, 1)
			g.boss.pos = bossSpace.land
		}
	}
	// 5 defeats in a row: a little gentler (slower, more warning), never with less life
	if !g.bossEasy() || g.bossSpeedK() >= 1 || g.bossWarn(baMeteors) <= bossAttacks[baMeteors].warn {
		t.Error("after 5 defeats in a row he must be gentler")
	}
	if g.boss.maxHP != 44 {
		t.Errorf("never with less life: %d", g.boss.maxHP)
	}
	// a fall in the fight, even if not by his hand, is a defeat too (Murrey and the gentler boss count it)
	g2 := supFight(t, false, 1)
	g2.withPlayer(g2.p, func() { g2.die("otra cosa") })
	if g2.bossRun.defeats != 1 {
		t.Errorf("a fall in the fight is one defeat: %d", g2.bossRun.defeats)
	}
}

// ---- winning: the story goes on as always ----------------------------------------------------------------------------------------------------

func TestSpaceBossWinLeadsToTheEndingAndThenTheIsland(t *testing.T) {
	for _, two := range []bool{false, true} {
		for _, every := range []bool{false, true} {
			g := supFight(t, two, 3)
			b := g.boss
			if g.progress.Trophies == nil {
				g.progress.Trophies = map[string]bool{}
			}
			if every { // with every trophy the last party is followed by the letter to the island
				g.progress.Trophies[legendTrophy] = true
				g.progress.MenuTier = tierSilver
				if !g.allTrophies() {
					t.Fatal("the test could not give every trophy")
				}
			} else {
				g.progress.Trophies[legendTrophy] = false
			}
			b.hp = 1
			b.st, b.stT, b.stDur, b.prot, b.shieldT = bsStun, 0, 5, 0, 0
			g.p.pos = Vec{b.pos.X + 12, b.pos.Y}
			if !g.bossStab(g.p) || b.phase != bpDying || g.mode != ModePlay {
				t.Fatalf("the last blow: phase %d mode %d", b.phase, g.mode)
			}
			bossStep(g, int(bossDieT*60)+5)
			if !b.won || b.phase != bpDone || !g.djDead || g.levelIdx != campaignN-1 {
				t.Fatalf("won %v phase %d djDead %v level %d", b.won, b.phase, g.djDead, g.levelIdx)
			}
			if g.progress.Stats["won_31"] != 1 {
				t.Error("the party is not marked as won")
			}
			if g.mode != ModeEnding || g.end == nil || g.end.stage != endPrelude {
				t.Fatalf("2P %v every %v: winning the boss must lead to the ending (mode %d)", two, every, g.mode)
			}
			if every {
				if g.end.x.pre.kind != preLetter {
					t.Errorf("with every trophy the letter comes first: %d", g.end.x.pre.kind)
				}
				order, _ := runStages(g, 60, endInvite)
				if !sameStages(order, []int{endPrelude, endInvite}) {
					t.Errorf("letter stages %v", order)
				}
			} else {
				if g.end.x.pre.kind != preBad || g.end.trueEnd {
					t.Errorf("the normal ending: kind %d true %v", g.end.x.pre.kind, g.end.trueEnd)
				}
				order, _ := runStages(g, 90, endFinal)
				if !sameStages(order, []int{endPrelude, endWalk, endDoor, endFinal}) {
					t.Errorf("ending stages %v", order)
				}
			}
			if g.bossRun.on || g.bossRun.defeats != 0 {
				t.Error("the run goes back to normal once he is beaten")
			}
		}
	}
	// the island is still the party after the station: the last two parties are the station and the island
	if campaignN-1 != bossSpace.levelIdx() || specialJurassic < campaignN {
		t.Error("the station must be the last of the list; the island comes after, outside it")
	}
}

// ---- the texts -----------------------------------------------------------------------------------------------------------------------

func TestSpaceBossTextsInBothLanguages(t *testing.T) {
	snapshotLang(t)
	g := supGame(t, false)
	b := g.boss
	strs := []string{bossRowPrefix + b.def.name, b.def.name + " SALTA DE LA CABINA", b.def.name + " HA CAÍDO", g.lvl.Def.Intro}
	for _, ph := range b.def.phases {
		strs = append(strs, ph.name)
	}
	uiLang = "en"
	for _, s := range strs {
		if e := tr(s); e == s {
			t.Errorf("no English text for %q", s)
		}
	}
	if !strings.Contains(tr(b.def.name+" HA CAÍDO"), "DJ SUPERNOVA") {
		t.Error("the name of the boss must not be translated")
	}
	for _, a := range []bossAtk{baMeteors, baGravity, baBlackHole, baClones, baTeleBehind, baScream} {
		if h := b.def.hints[a]; h[0] == "" || h[1] == "" {
			t.Errorf("attack %d: no hint in both languages", a)
		}
	}
}

// 1.9.212: he attacks more often (the pause between two attacks), the warnings are not shortened.
func TestSpaceBoss212AttacksMoreOften(t *testing.T) {
	for i, want := range []float64{0.9, 0.75, 0.64, 0.53} {
		if got := bossSpace.phases[i].idle; got != want {
			t.Errorf("phase %d: pause %.2f, want %.2f", i+1, got, want)
		}
	}
}
