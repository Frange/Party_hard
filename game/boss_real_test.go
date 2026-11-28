package game

import (
	"math"
	"testing"
)

// Tests of the REAL game of the DJ boss (boss_core.go, boss_arena.go): the campaign, the clean arena, nobody new, the
// teleport, the shield, the new attacks. No window, fixed dice.

// bossCampaignGame: the party of BARCELONA loaded as the normal campaign loads it: no bossBegin, no DEBUG.
func bossCampaignGame(t *testing.T, two bool) *Game {
	t.Helper()
	return bossCampaignGameOf(t, two, bossBarcelona)
}

// bossCampaignGameOf: the same for the party of boss d.
func bossCampaignGameOf(t *testing.T, two bool, d *bossDef) *Game {
	t.Helper()
	g := layerGame(t, two)
	snapshotLang(t)
	snapshotGlobals(t)
	pinSession(t, g, 31)
	pinDice(t, 31)
	godPrev, immPrev, dbgImmPrev := g.god, g.powerImmune, g.dbg.immune // an earlier test (shuffled order) can leave immunity on: die() would not kill
	g.god, g.powerImmune, g.dbg.immune = false, false, false
	t.Cleanup(func() { g.god, g.powerImmune, g.dbg.immune = godPrev, immPrev, dbgImmPrev })
	prevSnd, prevProg := g.snd, progressFrozen
	progressFrozen = true
	prevProgress, prevChallenge := g.progress, g.challenge
	stats := map[string]int{}
	for k, v := range g.progress.Stats {
		stats[k] = v
	}
	t.Cleanup(func() {
		g.progress = prevProgress
		g.progress.Stats = stats
		g.snd, progressFrozen = prevSnd, prevProg
		g.taunt = tauntState{}
		g.bossRun, g.boss, g.bossArena = bossRun{}, nil, false
		g.stealth, g.stealthNext, g.fromEditor, g.dcArm = false, false, false, nil
		g.loadLevel(0) // (dailyLoad drops a daily challenge left on)
		g.dc, g.challenge = nil, prevChallenge
		g.mode = ModeMenu
	})
	g.snd = &Sounds{muted: true}
	g.taunt = tauntState{}
	g.bossRun, g.boss = bossRun{}, nil
	g.loadLevel(d.levelIdx())
	g.lvl.graded = true
	g.titleT = 0
	g.mode = ModePlay
	return g
}

// ---- the campaign: the boss is the real game ---------------------------------------------------------------------------------

func TestBossCampaignBarcelonaStartsInBossMode(t *testing.T) {
	g := bossCampaignGame(t, false)
	b := bossBarcelona
	if !b.live || b.row != 3 || campaignSlotOf(b.levelIdx())+1 != b.row {
		t.Fatalf("Barcelona is row %d of the list in the table, live %v; the list says %d", b.row, b.live, campaignSlotOf(b.levelIdx())+1)
	}
	if g.boss == nil || !g.bossRun.on || g.bossRun.id != bossBcnID || g.boss.phase != bpSeated || g.bossArena {
		t.Fatalf("the normal campaign must start BARCELONA in boss mode, seated: %+v", g.bossRun)
	}
	if g.bossOn() {
		t.Error("before he jumps the party is a normal party for Murrey")
	}
	if !g.bossProtects(g.boss.dj) {
		t.Error("the DJ must be protected")
	}
	// every row of the table is the right row of the list (a live boss: the party plays it)
	for _, d := range bossDefs {
		if d.row < 1 || d.levelIdx() < 0 || d.levelIdx() >= campaignN || campaignSlotOf(d.levelIdx())+1 != d.row {
			t.Errorf("%s: row %d does not match the list (%d)", d.id, d.row, campaignSlotOf(d.levelIdx())+1)
		}
	}
	// compulsory: the last guest does not complete the party
	g.bossKillCrowd()
	g.guests[0].dead = true
	g.checkDone()
	if g.mode != ModePlay {
		t.Fatalf("with the boss alive the party cannot end by killing the guests (mode %d)", g.mode)
	}
	// the won party keeps its state and plays the boss anyway
	g.progress.Stats["won_3"] = 1
	g.mode = ModePlay
	g.loadLevel(bossBarcelona.levelIdx())
	if g.boss == nil || g.progress.Stats["won_3"] != 1 {
		t.Fatalf("a won party plays the boss and keeps its won state: boss %v won %d", g.boss, g.progress.Stats["won_3"])
	}
}

func TestBossCampaignOtherModesAndPartiesAreUntouched(t *testing.T) {
	g := bossCampaignGame(t, false)
	bi := bossBarcelona.levelIdx()
	for _, mode := range []string{"stealth", "daily", "editor"} {
		g.bossRun, g.boss = bossRun{}, nil
		g.stealth, g.fromEditor, g.dcArm = false, false, nil // (g.dc is dropped by the next loadLevel: dailyLoad)
		switch mode {
		case "stealth":
			g.stealthNext = true
		case "editor":
			g.fromEditor = true
		case "daily":
			d := g.dailyToday()
			d.level = bi
			g.dcArm = &d
		}
		g.loadLevel(bi)
		if g.boss != nil || g.bossRun.on || g.bossArena {
			t.Errorf("%s: the boss must not be in this mode", mode)
		}
		for _, p := range g.lvl.Def.Props {
			if p.Kind == "boss_booth" || p.Kind == "boss_stage" {
				t.Errorf("%s: the platform of the boss is in the party", mode)
			}
		}
	}
	g.stealth, g.fromEditor, g.dcArm = false, false, nil
	// every other party of the campaign and the random pool: no boss
	for i := 0; i < len(levelDefs); i++ {
		if i == bi || bossDefForLevel(i) != nil { // (the parties of the other bosses have theirs: tests of each boss)
			continue
		}
		g.loadLevel(i)
		if g.boss != nil || g.bossRun.on {
			t.Fatalf("party %d (%s) has a boss", i, levelDefs[i].Title)
		}
	}
	g.loadLevel(bi)
	if g.boss == nil {
		t.Fatal("back in BARCELONA the boss is there again")
	}
	g.loadLevel(0)
	if g.boss != nil || g.bossRun.on || g.bossArena {
		t.Fatal("leaving clears the mode")
	}
}

// ---- the arena is clean ------------------------------------------------------------------------------------------------------

// bossFloodFree: the free 8 px cells of the arena reachable from the points (4 neighbours).
func bossFloodFree(g *Game, from []Vec) (reach map[[2]int]bool, free int) {
	a := bossBarcelona.arena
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

func TestBossArenaIsCleanWhenHeJumps(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := bossCampaignGame(t, two)
		d := bossBarcelona
		if n := len(g.lvl.Props); n < 40 {
			t.Fatalf("the party has only %d props before the jump: the test would prove nothing", n)
		}
		inArena := 0
		for _, p := range g.lvl.Props {
			if !d.keeps(p) && (d.arena.Has(p.X, p.Y) || p.Foot.Hits(d.arena)) {
				inArena++
			}
		}
		if inArena < 10 {
			t.Fatalf("only %d props stand in the arena before the jump", inArena)
		}
		// someone hides, a car crosses, a guest hides in a bush... then the last guest dies
		g.veh = append(g.veh, &Vehicle{})
		g.amb = append(g.amb, &Ambient{})
		g.bossKillCrowd()
		bossStep(g, 2)
		b := g.boss
		if b.phase != bpJump || !g.bossArena {
			t.Fatalf("2P %v: he must jump: phase %d arena %v", two, b.phase, g.bossArena)
		}
		// nothing but the walls, the platform, the booth, the floor decoration and the fence stays in the arena
		for _, p := range g.lvl.Props {
			if d.keeps(p) {
				continue
			}
			if d.arena.Has(p.X, p.Y) || p.Foot.Hits(d.arena.Grow(8)) {
				t.Errorf("2P %v: %s (%.0f,%.0f) stays in the arena", two, p.Name, p.X, p.Y)
			}
		}
		fence := false
		for _, p := range g.lvl.Props {
			fence = fence || p.Name == "boss_fence"
		}
		if !fence {
			t.Error("the gate of the square must be closed with the fence")
		}
		if len(g.veh) != 0 || len(g.amb) != 0 {
			t.Errorf("the ambient cars stay: veh %d amb %d", len(g.veh), len(g.amb))
		}
		// no solid inside the playable zone but the platform and the fence
		okRect := func(r Rect) bool {
			if r == d.stage {
				return true
			}
			for _, p := range g.lvl.Props {
				if p.Name == "boss_fence" && p.Foot == r {
					return true
				}
			}
			for _, w := range g.lvl.Walls {
				if wallFoot(w) == r {
					return true
				}
			}
			return false
		}
		for _, r := range g.lvl.solidsP {
			if r.Hits(d.arena) && !okRect(r) {
				t.Errorf("2P %v: a solid %v inside the arena", two, r)
			}
		}
		// the free floor is one piece: everything reachable from the start of each player
		starts := []Vec{g.bossStartFor(0), g.bossStartFor(1), d.land}
		starts = append(starts, d.spots...)
		for _, pt := range g.bossKeyPoints(d) {
			if !g.lvl.Free(g.lvl.NearestFree(pt)) || dist(g.lvl.NearestFree(pt), pt) > 6 {
				t.Errorf("2P %v: the point %v of the table is not free floor", two, pt)
			}
		}
		reach, free := bossFloodFree(g, starts)
		if len(reach) != free || free < 1800 {
			t.Errorf("2P %v: the free floor is not one piece: reached %d of %d cells", two, len(reach), free)
		}
		if f := g.bossFloorFrac(d); f < 0.88 {
			t.Errorf("2P %v: only %.0f%% of the arena is free", two, f*100)
		}
		// every player is on free floor, inside the arena, and can walk to the middle
		for _, pl := range g.players() {
			if !d.arena.Has(pl.pos.X, pl.pos.Y) || g.lvl.SolidP(pl.pos.X, pl.pos.Y) || !g.lvl.Free(pl.pos) {
				t.Errorf("2P %v: a player stands at %v (solid or out of the arena)", two, pl.pos)
			}
			if g.lvl.Path(pl.pos, d.land) == nil {
				t.Errorf("2P %v: a player at %v cannot reach the middle of the arena", two, pl.pos)
			}
		}
	}
}

// nobody stays glued to the platform or the fence: every point on a ring round them has a free neighbour to walk away from
func TestBossNobodyGetsStuckAtThePlatformOrTheFence(t *testing.T) {
	g := bossCampaignGame(t, false)
	g.bossKillCrowd()
	bossStep(g, 2)
	d := bossBarcelona
	st := d.stage
	// walk a player all round the platform and the fence, pushing against them: he always ends up free again
	pl := g.p
	for _, ring := range []Rect{st.Grow(10), {454 - 6, 444 - 14, 182, 12}} {
		for x := ring.X; x <= ring.X+ring.W; x += 4 {
			for _, y := range []float64{ring.Y, ring.Y + ring.H} {
				p := Vec{x, y}
				if g.lvl.SolidP(p.X, p.Y) {
					continue
				}
				pl.pos = p
				q := g.lvl.NearestFree(p)
				if dist(p, q) > 12 || g.lvl.Path(p, d.land) == nil {
					t.Fatalf("a player at %v is stuck: nearest free %v", p, q)
				}
			}
		}
	}
	// the fence is closed: nobody leaves by the gate
	if g.lvl.Path(g.bossStartFor(0), Vec{539, 470}) != nil {
		for _, y := range []float64{446, 450} {
			if !g.lvl.SolidP(539, y) {
				t.Errorf("the gate (539,%.0f) is open", y)
			}
		}
	}
}

// the restart puts everybody on free floor, with the arena as it was
func TestBossRestartPutsPlayersOnFreeFloor(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := bossCampaignGame(t, two)
		g.bossKillCrowd()
		bossStep(g, 2)
		lvl, props := g.lvl, len(g.lvl.Props)
		for _, pl := range g.players() { // they die in the weirdest places
			pl.pos = Vec{g.boss.def.stage.X + 5, g.boss.def.stage.Y + 5}
			pl.dead = true
		}
		g.mode = ModeLose
		g.bossRun.defeats++
		g.bossRestartFight()
		if g.lvl != lvl || len(g.lvl.Props) != props {
			t.Fatal("the restart must not touch the level")
		}
		for i, pl := range g.players() {
			if pl.dead || g.lvl.SolidP(pl.pos.X, pl.pos.Y) || !g.lvl.Free(pl.pos) || dist(pl.pos, g.bossStartFor(i)) > 1 {
				t.Errorf("2P %v player %d at %v after the restart", two, i, pl.pos)
			}
		}
		bossStep(g, int((bossJumpT+0.2)*60))
		if g.boss.phase != bpFight {
			t.Errorf("after the jump he must fight (phase %d)", g.boss.phase)
		}
	}
}

// ---- nobody new --------------------------------------------------------------------------------------------------------------

func TestBossNoNewGuestsDuringTheFight(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := bossCampaignGame(t, two)
		g.bossKillCrowd()
		bossStep(g, 2)
		if !g.bossArena {
			t.Fatal("no arena")
		}
		if arrivalsOpen := !g.arrivalsClosed(); arrivalsOpen {
			t.Error("the arrivals must be closed")
		}
		for i := 0; i < 60*30; i++ {
			// every route that adds people is pushed: the arrivals, the events, the taxis, the street scenes, a rogue spawner...
			g.arrivals, g.arrivalT, g.eventT = 0, 0, 0
			g.blaze.pyroAt, g.blaze.pyroDone = 1, false // (the arsonist is a spawner too)
			g.slasherT, g.slasherDone = 0, false        // ...and so is the killer
			g.boss.immT = [2]float64{1e9, 1e9}          // (the boss does not hurt: only the people are watched)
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
				for _, gu := range g.guests {
					if !gu.out() && gu != g.boss.dj {
						t.Logf("guest %q state %d at %v perf %q py %v keep %v", gu.name, gu.state, gu.pos, gu.perf, gu.py != nil, gu.keep)
					}
				}
				for _, gd := range g.guards {
					if !gd.dead {
						t.Logf("guard %v vip %d", gd.pos, gd.vip)
					}
				}
				t.Fatalf("2P %v tick %d: %d guests alive in the fight", two, i, n)
			}
			if g.stars != 0 || g.wanted != 0 || len(g.cops) != 0 {
				t.Fatalf("2P %v tick %d: stars %d wanted %.0f cops %d", two, i, g.stars, g.wanted, len(g.cops))
			}
		}
		if g.boss.phase < bpJump {
			t.Fatal("the fight went back")
		}
	}
}

// ---- the teleport, the shield, no chains -------------------------------------------------------------------------------------

func bossHitNow(g *Game) bool {
	b := g.boss
	g.p.pos = Vec{b.pos.X + 14, b.pos.Y}
	g.p.dead = false
	g.p.cooldown = 0
	return g.bossStab(g.p)
}

func TestBossTeleportsEveryFourBlowsWithAMark(t *testing.T) {
	g := bossCampaignGame(t, false)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, 0)
	b := g.boss
	b.cuts = nil // (no change of phase in the way)
	hp0 := b.hp
	landed := 0
	for i := 0; i < bossTeleEvery; i++ {
		// each blow after the armour of the one before has gone, and with the streak forgotten (no reaction in the way)
		b.st, b.stT, b.stDur = bsStun, 0, 9
		b.prot, b.shieldT, b.streak = 0, 0, 0
		if b.st == bsTele {
			t.Fatalf("blow %d: he teleported too early", i)
		}
		if !bossHitNow(g) {
			t.Fatalf("blow %d did not land", i)
		}
		landed++
	}
	if b.hp != hp0-bossTeleEvery || b.st != bsTele || b.teleN != 1 {
		t.Fatalf("after %d blows he must be teleporting: hp %d st %d teleports %d", landed, b.hp, b.st, b.teleN)
	}
	if bossTeleMark < 0.5 {
		t.Errorf("the mark of the teleport lasts %.2f s, at least 0.5", bossTeleMark)
	}
	to := b.tpTo
	if !g.lvl.Free(to) || g.lvl.SolidP(to.X, to.Y) || !b.def.arena.Has(to.X, to.Y) || b.def.stage.Grow(20).Has(to.X, to.Y) {
		t.Errorf("he would appear at %v: not free floor of the arena", to)
	}
	if d := dist(to, g.p.pos); d < 60 {
		t.Errorf("he would appear %.0f px from the player", d)
	}
	if bossHitNow(g) || b.hp != hp0-bossTeleEvery {
		t.Error("a blow must not land while he is gone")
	}
	// the mark is on while he is hidden: at least 0.5 s
	bossStep(g, int(bossTeleDis*60)+2)
	if !b.teleHidden() || b.st != bsTele {
		t.Fatalf("he must be hidden now (st %d t %.2f)", b.st, b.stT)
	}
	markT := 0.0
	for b.teleHidden() {
		bossStep(g, 1)
		markT += 1.0 / 60
	}
	if markT < 0.5 {
		t.Errorf("the mark showed only %.2f s", markT)
	}
	bossStep(g, 20)
	if b.st != bsMove || dist(b.pos, to) > 40 || b.hp != hp0-bossTeleEvery {
		t.Fatalf("he must be back at %v walking: st %d pos %v", to, b.st, b.pos)
	}
}

func TestBossNoChainsOfBlows(t *testing.T) {
	g := bossCampaignGame(t, false)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, 0)
	b := g.boss
	b.cuts = nil // (no change of phase in the way)
	b.st, b.stT, b.stDur = bsStun, 0, 9
	hp0 := b.hp
	if !bossHitNow(g) || b.hp != hp0-1 {
		t.Fatal("the first blow must land")
	}
	if b.prot <= 0 {
		t.Fatal("after a blow he is armoured a moment")
	}
	for i := 0; i < 3; i++ { // hammering on the button: nothing more lands at once
		b.st, b.stT, b.stDur = bsStun, 0, 9
		bossHitNow(g)
	}
	if b.hp != hp0-1 || b.armor <= 0 {
		t.Fatalf("a blow inside the armour must only spark: hp %d", b.hp)
	}
	// second and third blow, each after its armour: the third in a row makes him react at once
	for k := 2; k <= bossChain; k++ {
		bossStep(g, int(bossProtHit*60)+2)
		b.st, b.stT, b.stDur = bsStun, 0, 9
		b.t = b.lastHitT + 0.5 // (bossStep moved it: the blows stay within the chain)
		if !bossHitNow(g) {
			t.Fatalf("blow %d did not land", k)
		}
	}
	reacted := b.shieldT > 0 || (b.st == bsWind && b.atk == baScream)
	if !reacted || b.hp != hp0-bossChain {
		t.Fatalf("the third blow in a row must make him react: shield %.1f st %d atk %d hp %d", b.shieldT, b.st, b.atk, b.hp)
	}
	// the shield (or the scream) goes: every blow bounces meanwhile
	if b.shieldT > 0 {
		if b.vulnerable() || bossHitNow(g) {
			t.Error("a blow must bounce on the shield")
		}
		if b.shieldT < 1.5 || b.shieldT > 2.1 {
			t.Errorf("the shield lasts %.1f s: 1.5 to 2", b.shieldT)
		}
		bossStep(g, int(bossShieldT*60)+3)
		if b.shieldT > 0 {
			t.Error("the shield must end")
		}
	}
	// a blow that comes more than 3 s after the last one starts a new chain
	b.st, b.stT, b.stDur, b.prot, b.shieldT = bsStun, 0, 9, 0, 0
	b.clearFx(true)
	b.streak, b.sinceTp = 2, 0
	b.t += bossChainReset + 0.5
	hp := b.hp
	bossHitNow(g)
	if b.hp != hp-1 || b.streak != 1 || b.shieldT > 0 || (b.st == bsWind && b.atk == baScream) {
		t.Errorf("after a pause the chain starts again: streak %d hp %d", b.streak, b.hp)
	}
}

func TestBossScreamPushesWithoutDamageAndLeavesHimDizzy(t *testing.T) {
	g := bossCampaignGame(t, true)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, 1)
	b := g.boss
	p1, p2 := g.players()[0], g.players()[1]
	b.pos = Vec{480, 360}
	p1.pos, p2.pos = Vec{520, 360}, Vec{440, 370}
	b.clearFx(true)
	g.bossStartAttack(baScream)
	if b.st != bsWind || b.atk != baScream || b.vulnerable() {
		t.Fatalf("the scream starts with a warning, armoured: st %d", b.st)
	}
	if w := g.bossWarn(baScream); w < 0.5 {
		t.Errorf("warning %.2f", w)
	}
	d1, d2 := dist(p1.pos, b.pos), dist(p2.pos, b.pos)
	steps := 0
	for b.st != bsStun && steps < 60*5 {
		bossStep(g, 1)
		steps++
	}
	bossStep(g, 20)
	if b.hits != [2]int{} || p1.dead || p2.dead {
		t.Fatalf("the scream does no harm: hits %v", b.hits)
	}
	if b.st != bsStun || b.stDur < 1.5 || !b.vulnerable() {
		t.Fatalf("he is left dizzy: st %d stun %.1f", b.st, b.stDur)
	}
	if dist(p1.pos, b.pos) < d1+40 || dist(p2.pos, b.pos) < d2+40 {
		t.Errorf("the scream must push them away: %.0f->%.0f %.0f->%.0f", d1, dist(p1.pos, b.pos), d2, dist(p2.pos, b.pos))
	}
	for _, p := range []*Player{p1, p2} {
		if g.lvl.SolidP(p.pos.X, p.pos.Y) || !b.def.arena.Has(p.pos.X, p.pos.Y) {
			t.Errorf("pushed into a solid or out of the arena: %v", p.pos)
		}
	}
}

// ---- the new attacks ---------------------------------------------------------------------------------------------------------

func TestBossEveryAttackHasItsRowOfFunctions(t *testing.T) {
	for a := baDiscs; a < baN; a++ {
		r := bossAttacks[a]
		if r == nil || r.name == "" || r.windBegin == nil || r.floor == nil || r.warn < 0.5 || r.stun <= 0 || r.windPose == 0 || r.actPose == 0 {
			t.Errorf("attack %d has an incomplete row: %+v", a, r)
		}
		if r != nil && r.act <= 0 && r.actTick == nil {
			t.Errorf("attack %d: no duration and no actTick", a)
		}
	}
	for _, d := range bossDefs { // the pools only name attacks of the table
		for pi, ph := range d.phases {
			for _, a := range ph.attacks {
				if a < 0 || a >= baN || bossAttacks[a] == nil {
					t.Errorf("%s phase %d: attack %d is not in the table", d.id, pi, a)
				}
			}
		}
	}
	// the new ones are in the phases
	have := map[bossAtk]bool{}
	for _, ph := range bossBarcelona.phases {
		for _, a := range ph.attacks {
			have[a] = true
		}
	}
	for _, a := range []bossAtk{baFan, baSpeakers, baSpin} {
		if !have[a] {
			t.Errorf("attack %d is not used by Barcelona", a)
		}
	}
	if bossAttacks[baFan].warn < 1 || bossAttacks[baSpeakers].warn < 1 || bossAttacks[baSpin].warn < 1.5 {
		t.Error("the new attacks warn at least a second")
	}
}

func bossArenaFight(t *testing.T, two bool, ph int) *Game {
	g := bossCampaignGame(t, two)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, ph)
	return g
}

// the fan: the lane towards the player is empty (green): standing there nobody is hurt; standing on a line, he is
func TestBossFanLeavesTheLaneTowardsYouEmpty(t *testing.T) {
	g := bossArenaFight(t, false, 1)
	b := g.boss
	b.pos = Vec{480, 340}
	g.p.pos = Vec{300, 380}
	b.immT = [2]float64{}
	b.atk = baFan
	g.bossWindBegin()
	n := b.phaseDef().lanes - 1
	if len(b.aims) != n {
		t.Fatalf("the fan has %d lines, want %d (the middle lane is empty)", len(b.aims), n)
	}
	for _, a := range b.aims {
		if bossAngDiff(a, b.fanGap) < bossFanStep-0.01 {
			t.Fatalf("a line at %.2f is inside the empty lane (%.2f)", a, b.fanGap)
		}
	}
	// standing in the lane the whole attack: not a scratch
	b.st, b.stT = bsAct, 0
	g.bossActBegin()
	pos := g.p.pos
	for i := 0; i < 60*4; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 0 {
		t.Fatalf("a player in the empty lane was hit (%d)", b.hits[0])
	}
	// standing on a line (60 px along it): hit
	b.hits = [2]int{}
	b.clearFx(true)
	b.immT = [2]float64{}
	b.atk = baFan
	g.bossWindBegin()
	line := b.aims[0]
	g.p.pos = Vec{b.pos.X + math.Cos(line)*60, b.pos.Y + math.Sin(line)*60}
	b.st, b.stT = bsAct, 0
	g.bossActBegin()
	pos = g.p.pos
	for i := 0; i < 60*3 && b.hits[0] == 0; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 1 {
		t.Fatal("a player on a line must be hit")
	}
	// the second fan (phase 3) shows its lines at least 0.5 s before it flies
	if bossFanSecond-bossFanPreview < 0.5 {
		t.Errorf("the second fan shows %.2f s before it flies", bossFanSecond-bossFanPreview)
	}
}

func TestBossSecondFanIsShownBeforeItFlies(t *testing.T) {
	g := bossArenaFight(t, false, 2)
	b := g.boss
	b.pos = Vec{480, 340}
	g.p.pos = Vec{300, 380}
	b.immT = [2]float64{1e9, 1e9}
	b.atk = baFan
	g.bossWindBegin()
	b.st, b.stT = bsAct, 0
	g.bossActBegin()
	if b.fanT != bossFanSecond {
		t.Fatalf("phase 3 throws two fans: fanT %.1f", b.fanT)
	}
	first := len(b.discs)
	shown, flown := -1.0, -1.0
	for i := 0; i < 60*3; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		if b.aims2 != nil && shown < 0 {
			shown = b.stT
		}
		if b.fanT == 0 && flown < 0 {
			flown = b.stT
		}
	}
	if shown < 0 || flown < 0 || flown-shown < 0.5 || first == 0 {
		t.Fatalf("the second fan: lines at %.2f, flew at %.2f (first fan %d discs)", shown, flown, first)
	}
}

func TestBossSpeakersGlowThenPulseAndOnlyHurtNearby(t *testing.T) {
	g := bossArenaFight(t, false, 1)
	b := g.boss
	g.p.pos = Vec{300, 380}
	b.immT = [2]float64{}
	b.atk = baSpeakers
	g.bossWindBegin()
	if len(b.spk) != b.phaseDef().spk {
		t.Fatalf("%d speakers, want %d", len(b.spk), b.phaseDef().spk)
	}
	for i, s := range b.spk {
		if !g.lvl.Free(s.pos) || g.lvl.SolidP(s.pos.X, s.pos.Y) || dist(s.pos, g.p.pos) < bossSpkR+16 {
			t.Errorf("speaker %d at %v is not on free floor away from the player", i, s.pos)
		}
	}
	b.st, b.stT = bsAct, 0
	g.bossActBegin()
	if bossSpkFlash < 0.5 || bossSpkPulse0 < bossSpkFlash {
		t.Errorf("a speaker glows %.1f s before its first pulse at %.1f", bossSpkFlash, bossSpkPulse0)
	}
	// a player far from every speaker is safe all the attack
	pos := g.p.pos
	for i := 0; i < 60*4; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 0 {
		t.Fatal("far from the speakers nothing may hurt")
	}
	// a player at 40 px from one of them is crossed by the wave
	b.hits = [2]int{}
	b.immT = [2]float64{}
	b.stT = 0
	g.bossActBegin()
	s := b.spk[0]
	g.p.pos = Vec{s.pos.X + 40, s.pos.Y}
	pos = g.p.pos
	for i := 0; i < 60*4 && b.hits[0] == 0; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 1 {
		t.Fatal("a player inside the reach of a speaker must be hit by its wave")
	}
}

func TestBossTurningLaserSafeRingAndHoles(t *testing.T) {
	g := bossArenaFight(t, false, 2)
	b := g.boss
	b.pos = Vec{480, 340}
	b.immT = [2]float64{}
	b.atk = baSpin
	g.p.pos = Vec{480, 380}
	g.bossWindBegin()
	s := &b.spin
	if s.n < 2 || !g.lvl.Free(s.c) || g.lvl.SolidP(s.c.X, s.c.Y) {
		t.Fatalf("the turning laser needs 2 beams and a free centre: %+v", s)
	}
	// the safe ring and the whole circle of the beams are free floor and inside the arena
	for ang := 0.0; ang < 2*math.Pi; ang += 0.2 {
		q := Vec{s.c.X + math.Cos(ang)*(s.safeR+s.safeHW), s.c.Y + math.Sin(ang)*(s.safeR+s.safeHW)}
		if !b.def.arena.Has(q.X, q.Y) || g.lvl.SolidP(q.X, q.Y) {
			t.Fatalf("the safe ring is blocked at %v", q)
		}
	}
	b.st, b.stT = bsWind, 0
	for b.stT < g.bossWarn(baSpin) { // he runs to the centre during the warning
		b.stT += 1.0 / 60
		g.bossWindTick(1.0 / 60)
	}
	if dist(b.pos, s.c) > 1 {
		t.Fatalf("he is at %v, not at the centre %v", b.pos, s.c)
	}
	// on the green ring: safe the whole attack
	g.p.pos = Vec{s.c.X + s.safeR, s.c.Y}
	b.st, b.stT = bsAct, 0
	g.bossActBegin()
	pos := g.p.pos
	for i := 0; i < int(bossAttacks[baSpin].act*60)+2; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 0 {
		t.Fatal("the green ring must be safe")
	}
	// out of the ring (100 px from the centre): the beams cross him
	b.hits, b.immT = [2]int{}, [2]float64{}
	g.p.pos = Vec{s.c.X + 105, s.c.Y}
	pos = g.p.pos
	b.stT = 0
	g.bossActBegin()
	for i := 0; i < int(bossAttacks[baSpin].act*60)+2 && b.hits[0] == 0; i++ {
		b.stT += 1.0 / 60
		g.bossProjectiles(1.0 / 60)
		g.p.pos = pos
	}
	if b.hits[0] != 1 {
		t.Fatal("outside the ring the beams must reach him")
	}
}

// the arena is the same in the two player game: every attack of the table can run to its end with nobody hurt when they hide
func TestBossEveryAttackRunsToTheEnd(t *testing.T) {
	for a := baDiscs; a < baN; a++ {
		g := bossArenaFight(t, true, 2)
		b := g.boss
		b.immT = [2]float64{1e9, 1e9}
		b.pos = Vec{480, 340}
		g.players()[0].pos, g.players()[1].pos = Vec{300, 390}, Vec{660, 390}
		b.gap = 99
		g.bossStartAttack(a)
		ended := false
		for i := 0; i < 60*20 && g.mode == ModePlay; i++ {
			g.time += 1.0 / 60
			g.updateBoss(1.0 / 60)
			if b.st == bsStun || b.st == bsMove {
				ended = true
				break
			}
		}
		if !ended {
			t.Errorf("attack %d (%s) never ended (st %d)", a, bossAttacks[a].name, b.st)
		}
	}
}
