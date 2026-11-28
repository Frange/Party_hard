package game

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Tests of DJ VENTISCA (ESTACIÓN DE ESQUÍ, row 12) and DJ EXPRESO (ESTACIÓN DE TREN, row 19), boss_ski*.go and boss_train*.go, and of
// the corpses of the guests that every boss clears (boss_arena.go). No window, fixed dice, nothing depends on the order.

var sktBosses = []*bossDef{bossSki, bossTrain}

// sktGame: the party of boss d loaded as the normal campaign loads it (no DEBUG): seated in his booth.
func sktGame(t *testing.T, two bool, d *bossDef) *Game {
	t.Helper()
	g := bossCampaignGameOf(t, two, d)
	if g.boss == nil || g.boss.def != d {
		t.Fatalf("%s: the campaign did not start his fight", d.id)
	}
	return g
}

// sktFight: straight into the fight, phase ph, nobody else alive, the players at the start.
func sktFight(t *testing.T, d *bossDef, two bool, ph int) *Game {
	g := sktGame(t, two, d)
	bossFightNow(g, ph)
	for i, pl := range g.players() {
		pl.pos = g.bossStartFor(i)
		pl.dead = false
	}
	g.boss.immT = [2]float64{}
	if g.boss.tw != nil {
		g.boss.tw.fxT = 1e9 // (the booth effects of the pair have their own tests: boss_twin_test.go)
	}
	return g
}

// sktAttack: the warning of attack a begins now (he stays where he is: no other attack, no walking).
func sktAttack(g *Game, a bossAtk) {
	b := g.boss
	b.clearFx(true)
	b.atk, b.last = a, -1
	b.st, b.stT, b.gap = bsWind, 0, 99
	b.path = nil
	g.bossWindBegin()
}

// sktUntil: frames until cond (at most max). It returns the frames run and whether cond came true.
func sktUntil(g *Game, max int, cond func() bool) (int, bool) {
	for i := 0; i < max; i++ {
		if cond() {
			return i, true
		}
		bossStep(g, 1)
		if g.mode != ModePlay {
			return i, cond()
		}
	}
	return max, cond()
}

// sktWarned: runs the warning of the attack up to its last frame (the attack has not begun) and checks nobody was hurt.
func sktWarned(t *testing.T, g *Game, a bossAtk) {
	t.Helper()
	b := g.boss
	warn := g.bossWarn(a)
	if warn < 1.0 {
		t.Errorf("attack %s: the warning is %.2f s: at least 1 s", bossAttacks[a].name, warn)
	}
	_, ok := sktUntil(g, int(warn*60)+120, func() bool { return b.st != bsWind || b.stT >= warn-0.03 })
	if !ok || b.st != bsWind {
		t.Fatalf("attack %s: the warning ended early (state %d at %.2f)", bossAttacks[a].name, b.st, b.stT)
	}
	for i := range b.hits {
		if b.hits[i] != 0 {
			t.Fatalf("attack %s: somebody was hurt during the warning", bossAttacks[a].name)
		}
	}
}

// sktActing: runs until the attack begins (state bsAct).
func sktActing(t *testing.T, g *Game) {
	t.Helper()
	if _, ok := sktUntil(g, 200, func() bool { return g.boss.st == bsAct }); !ok {
		t.Fatalf("the attack did not begin (state %d)", g.boss.st)
	}
}

// sktOver: runs until he is dizzy (the attack is over) and returns the seconds it lasted.
func sktOver(t *testing.T, g *Game, max float64) float64 {
	t.Helper()
	b := g.boss
	n, ok := sktUntil(g, int(max*60), func() bool { return b.st == bsStun || b.st == bsMove })
	if !ok {
		t.Fatalf("attack %s did not end in %.0f s (state %d)", bossAttacks[b.atk].name, max, b.st)
	}
	return float64(n) / 60
}

// sktFlood: the free 8 px cells of the arena of d and the ones reachable from the start (4 neighbours).
func sktFlood(g *Game, d *bossDef) (reach map[[2]int]bool, free int) {
	a := d.arena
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
	for _, p := range []Vec{g.bossStartFor(0), g.bossStartFor(1), d.land} {
		c := [2]int{int(p.X / 8), int(p.Y / 8)}
		if ok(c[0], c[1]) && !reach[c] {
			reach[c] = true
			q = append(q, c)
		}
	}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + dd[0], c[1] + dd[1]}
			if !reach[n] && ok(n[0], n[1]) {
				reach[n] = true
				q = append(q, n)
			}
		}
	}
	return
}

// ---- the table: rows, parties, songs, hints -------------------------------------------------------------------------------

func TestBossSkiTrainTableRowsSongsAndHints(t *testing.T) {
	snapshotLang(t)
	want := map[string][3]interface{}{bossSkiID: {12, 17, 10}, bossTrainID: {19, 22, 12}}
	for _, d := range sktBosses {
		w := want[d.id]
		if bossDefByID(d.id) != d || !d.live {
			t.Fatalf("%s is not a live row of the table", d.id)
		}
		if d.row != w[0].(int) || d.levelIdx() != w[1].(int) || campaignSlotOf(d.levelIdx())+1 != d.row || d.hp != w[2].(int) {
			t.Errorf("%s: row %d party %d hp %d; want %v, list row %d", d.id, d.row, d.levelIdx(), d.hp, w, campaignSlotOf(d.levelIdx())+1)
		}
		if len(d.songs) != 3 || len(d.phases) != 3 || len(d.cuts) != 2 || d.hp2 != bossTwoPlayerHP {
			t.Errorf("%s: 3 phases with their song and the two players' life factor", d.id)
		}
		seen := map[string]bool{}
		for i, s := range d.songs {
			gs, ok := genreSongs[s]
			if !ok || gs.bpm <= 0 || seen[s] {
				t.Errorf("%s: song %d (%q) missing or repeated", d.id, i, s)
			}
			seen[s] = true
			if sp := (&bossState{def: d}).songSpec(i); sp.style != s || sp.bpm != gs.bpm {
				t.Errorf("%s: song %d spec %+v", d.id, i, sp)
			}
		}
		if len(seen) != 3 || genreSongs[d.songs[0]].bpm == genreSongs[d.songs[1]].bpm {
			t.Errorf("%s: three different songs", d.id)
		}
		if d.name != strings.ToUpper(d.name) || !strings.HasPrefix(d.name, "DJ ") {
			t.Errorf("%s: name %q", d.id, d.name)
		}
		// every attack of every phase has its row, a warning of at least 1 s, a stun of 1 to 2 s and both hints
		for pi, ph := range d.phases {
			for _, a := range ph.attacks {
				r := bossAttacks[a]
				if r == nil || r.windBegin == nil || r.actBegin == nil && r.actTick == nil && r.act <= 0 || r.floor == nil {
					t.Fatalf("%s phase %d: attack %d has no complete row", d.id, pi, a)
				}
				if r.warn < 1.0 || r.stun < 1.0 || r.stun > 2.0 {
					t.Errorf("%s: %s warns %.1f s and stuns %.1f s", d.id, r.name, r.warn, r.stun)
				}
				if d.hints[a][0] == "" || d.hints[a][1] == "" {
					t.Errorf("%s: %s has no hint in both languages", d.id, r.name)
				}
			}
		}
	}
	// Murrey's own hints of the two bosses
	if bossSki.hints[baAvalanche][0] != "Cuando el suelo se oscurezca en columnas, sal de ellas." {
		t.Error("the hint of the avalanche")
	}
	if bossTrain.hints[baTrain][0] != "Si suena la bocina, sal de la vía." {
		t.Error("the hint of the train")
	}
	// the English texts exist (banners, phases, the intro)
	for _, d := range sktBosses {
		for _, k := range []string{d.name + " SALTA DE LA CABINA", d.name + " HA CAÍDO", bossRowPrefix + d.name} {
			if langDataEN[k] == "" {
				t.Errorf("no English text for %q", k)
			}
		}
		for _, ph := range d.phases {
			if langDataEN[ph.name] == "" {
				t.Errorf("no English text for %q", ph.name)
			}
		}
		if langDataEN[d.level(&LevelDef{}).Intro] == "" {
			t.Errorf("%s: the intro has no English text", d.id)
		}
	}
}

// ---- the campaign: the boss is compulsory only in the normal campaign -------------------------------------------------

func TestBossSkiTrainCampaignModes(t *testing.T) {
	for _, d := range sktBosses {
		g := sktGame(t, false, d)
		if g.boss.phase != bpSeated || !g.bossRun.on || g.bossRun.id != d.id || g.bossArena {
			t.Fatalf("%s: the campaign must start the boss seated: %+v", d.id, g.bossRun)
		}
		if g.bossOn() {
			t.Errorf("%s: before he jumps the party is a normal one for Murrey", d.id)
		}
		// compulsory: killing every guest does not complete the party
		g.bossKillCrowd()
		g.guests[0].dead = true
		g.checkDone()
		if g.mode != ModePlay {
			t.Fatalf("%s: with the boss alive the guests do not finish the party (mode %d)", d.id, g.mode)
		}
		// a party won before plays the boss anyway and keeps its mark
		g.progress.Stats["won_"+itoa(d.levelIdx())] = 1
		g.loadLevel(d.levelIdx())
		if g.boss == nil || g.progress.Stats["won_"+itoa(d.levelIdx())] != 1 {
			t.Fatalf("%s: a won party plays the boss and keeps its mark", d.id)
		}
		// the other modes: no boss, no platform, the party is the old one
		bi := d.levelIdx()
		for _, mode := range []string{"stealth", "daily", "editor", "off"} {
			g.bossRun, g.boss = bossRun{}, nil
			g.stealth, g.fromEditor, g.dcArm = false, false, nil
			prev := bossCampaignOn
			switch mode {
			case "stealth":
				g.stealthNext = true
			case "editor":
				g.fromEditor = true
			case "daily":
				dd := g.dailyToday()
				dd.level = bi
				g.dcArm = &dd
			case "off":
				bossCampaignOn = false
			}
			g.loadLevel(bi)
			bossCampaignOn = prev
			if g.boss != nil || g.bossRun.on || g.bossArena {
				t.Errorf("%s %s: the boss must not be here", d.id, mode)
			}
			for _, p := range g.lvl.Def.Props {
				if strings.HasPrefix(p.Kind, "boss_") {
					t.Errorf("%s %s: %s is in the party", d.id, mode, p.Kind)
				}
			}
			if d == bossSki && mode != "stealth" {
				rails := 0
				for _, w := range g.lvl.Def.Walls {
					if w.Style == WallRail {
						rails++
					}
				}
				if rails == 0 {
					t.Errorf("%s %s: the rails of the rink must be there when there is no boss", d.id, mode)
				}
			}
			if d == bossTrain && mode != "stealth" && len(g.lvl.Def.Tracks) == 0 {
				t.Errorf("%s %s: the tracks must be there when there is no boss", d.id, mode)
			}
		}
		g.stealth, g.fromEditor, g.dcArm = false, false, nil
		// the random mode and the other parties of the campaign: no boss
		for i := 0; i < len(levelDefs); i++ {
			if bossDefForLevel(i) != nil {
				continue
			}
			g.loadLevel(i)
			if g.boss != nil || g.bossRun.on {
				t.Fatalf("party %d (%s) has a boss", i, levelDefs[i].Title)
			}
		}
		g.loadLevel(0)
		if g.boss != nil || g.bossArena {
			t.Fatal("leaving clears the mode")
		}
	}
}

// ---- protected until the last guest dies, then he jumps ---------------------------------------------------------------

func TestBossSkiTrainProtectedUntilNoGuestsThenLeaps(t *testing.T) {
	for _, d := range sktBosses {
		g := sktGame(t, false, d)
		b := g.boss
		wantHP := d.hp
		if d.twin { // the pair: twice the life each (boss_twin.go)
			wantHP = 2 * d.hp
		}
		if b.hp != wantHP || b.maxHP != wantHP || b.phase != bpSeated || dist(b.dj.pos, d.home) > 1 {
			t.Fatalf("%s: hp %d phase %d at %v", d.id, b.hp, b.phase, b.dj.pos)
		}
		if math.Abs(b.dj.pos.X-480) > 1 || math.Abs(d.stage.Center().X-480) > 1 {
			t.Errorf("%s: the booth is not centred: DJ %v stage %v", d.id, b.dj.pos, d.stage)
		}
		// space round the booth: free floor on every side (at least 40 px) before the jump
		for _, q := range []Vec{{d.stage.X - 40, d.stage.Center().Y}, {d.stage.X + d.stage.W + 40, d.stage.Center().Y}, {480, d.stage.Y + d.stage.H + 40}} {
			if g.lvl.SolidP(q.X, q.Y) || !g.lvl.Free(q) {
				t.Errorf("%s: no room at %v round the booth", d.id, q)
			}
		}
		g.p.pos = Vec{b.dj.pos.X, b.dj.pos.Y + 20}
		for i := 0; i < 4; i++ {
			g.killGuest(b.dj, true)
			g.p.cooldown = 0
			g.stab()
			g.bossDJHurt(b.dj)
		}
		if b.dj.dead || b.hp != wantHP || b.phase != bpSeated || g.djDead {
			t.Fatalf("%s: the DJ was hurt while protected", d.id)
		}
		// the crowd goes one by one: he jumps with the last one
		live := 0
		for _, gu := range g.guests {
			if gu != b.dj && !gu.out() {
				live++
			}
		}
		for _, gd := range g.guards {
			if !gd.dead {
				live++
			}
		}
		if live == 0 {
			t.Fatalf("%s: there must be a crowd", d.id)
		}
		for _, gu := range g.guests {
			if gu == b.dj || gu.out() {
				continue
			}
			bossStep(g, 2)
			if b.phase != bpSeated {
				t.Fatalf("%s: he jumped with somebody alive", d.id)
			}
			g.killGuest(gu, true)
		}
		for _, gd := range g.guards {
			gd.dead = true
		}
		bossStep(g, 2)
		if b.phase != bpJump || !g.bossArena || !g.bossOn() {
			t.Fatalf("%s: the last one dead must make him jump (phase %d arena %v)", d.id, b.phase, g.bossArena)
		}
		bossStep(g, int(bossJumpT*60)+5)
		if b.phase != bpFight || dist(b.pos, d.land) > 10 {
			t.Fatalf("%s: after the leap he must stand at %v (phase %d at %v)", d.id, d.land, b.phase, b.pos)
		}
	}
}

// ---- the arena is clean: no objects, no corpses, nobody trapped ---------------------------------------------------------

func TestBossArenaCleanNoCorpsesAndNobodyTrapped(t *testing.T) {
	for _, d := range []*bossDef{bossBarcelona, bossSki, bossTrain} {
		g := sktGame(t, false, d)
		b := g.boss
		// some of the guests die the normal way: they leave corpses and blood
		n := 0
		for _, gu := range g.guests {
			if gu != b.dj && !gu.out() && n < 6 {
				g.killGuest(gu, true)
				n++
			}
		}
		if len(g.bodies) == 0 {
			t.Fatalf("%s: killing guests must leave corpses (the test needs them)", d.id)
		}
		g.bossKillCrowd()
		bossStep(g, 2)
		if b.phase != bpJump {
			t.Fatalf("%s: he must jump", d.id)
		}
		if len(g.bodies) != 0 || len(g.decals) != 0 {
			t.Errorf("%s: %d corpses and %d stains stay on the floor", d.id, len(g.bodies), len(g.decals))
		}
		zone := d.arena.Grow(8)
		for _, p := range g.lvl.Props {
			if d.keeps(p) {
				continue
			}
			if zone.Has(p.X, p.Y) || p.Foot.Hits(zone) {
				t.Errorf("%s: %s at %.0f,%.0f stays in the arena", d.id, p.Name, p.X, p.Y)
			}
		}
		// no solid inside the playable floor except the booth itself, and the whole floor is one piece reachable from the start
		for y := d.arena.Y + 4; y < d.arena.Y+d.arena.H; y += 8 {
			for x := d.arena.X + 4; x < d.arena.X+d.arena.W; x += 8 {
				if g.lvl.SolidP(x, y) && !d.stage.Grow(10).Has(x, y) {
					t.Fatalf("%s: a solid inside the arena at %.0f,%.0f", d.id, x, y)
				}
			}
		}
		reach, free := sktFlood(g, d)
		if free < 1500 || len(reach) != free {
			t.Errorf("%s: %d free cells, %d reachable: somebody can be trapped", d.id, free, len(reach))
		}
		for _, pl := range g.players() {
			if !d.arena.Has(pl.pos.X, pl.pos.Y) || g.lvl.SolidP(pl.pos.X, pl.pos.Y) {
				t.Errorf("%s: a player stands at %v", d.id, pl.pos)
			}
		}
		// the key points of the table are free floor
		for _, q := range g.bossKeyPoints(d) {
			if g.lvl.SolidP(q.X, q.Y) || !g.lvl.Free(q) {
				t.Errorf("%s: the point %v of the table is not free", d.id, q)
			}
		}
		// the exits are closed: the gate cannot be crossed
		for _, s := range d.seals {
			k := propKinds[s.kind]
			if k == nil || !g.lvl.SolidP(s.x, s.y-k.FH/2) {
				t.Errorf("%s: the seal %s is not solid", d.id, s.kind)
			}
		}
		// and after a defeat the fight restarts on the same clean floor (the player left a body too)
		b.immT = [2]float64{}
		bossKill(g, g.p)
		g.bossRestartFight()
		if len(g.bodies) != 0 || len(g.decals) != 0 {
			t.Errorf("%s: the restart leaves %d corpses", d.id, len(g.bodies))
		}
	}
}

// ---- nobody new comes, not even the ambient trains --------------------------------------------------------------------------

func TestBossSkiTrainNoNewPeopleAndNoStars(t *testing.T) {
	for _, d := range sktBosses {
		for _, two := range []bool{false, true} {
			g := sktFight(t, d, two, 0)
			n := len(g.guests) + len(g.guards)
			for _, a := range d.phases[0].attacks {
				sktAttack(g, a)
				bossStep(g, 150)
				g.boss.st, g.boss.stT = bsMove, 0
			}
			bossStep(g, 1800)
			if m := len(g.guests) + len(g.guards); m != n {
				t.Errorf("%s 2P %v: the number of people went from %d to %d", d.id, two, n, m)
			}
			if g.stars != 0 || g.wanted != 0 || len(g.cops) != 0 || len(g.veh) != 0 || g.bossRun.deaths[0] > 6 {
				t.Errorf("%s: stars %d cops %d cars %d", d.id, g.stars, len(g.cops), len(g.veh))
			}
			if d == bossTrain {
				if len(g.lvl.Def.Tracks) != 0 || len(g.trains) != 0 {
					t.Errorf("the ambient trains must stop for good: tracks %v trains %d", g.lvl.Def.Tracks, len(g.trains))
				}
				for _, w := range g.lvl.Walls {
					if w.Style == WallFence && (w.R.Y == 256 || w.R.Y == 326) {
						t.Error("the fences of the tracks must be gone")
					}
				}
			}
		}
	}
}

// before he jumps the party is the normal one: the trains of the station run and the fences of the tracks stand
func TestBossTrainSeatedKeepsTheNormalStation(t *testing.T) {
	g := sktGame(t, false, bossTrain)
	if len(g.lvl.Def.Tracks) != 2 || len(g.trains) != 2 {
		t.Fatalf("seated: tracks %v trains %d", g.lvl.Def.Tracks, len(g.trains))
	}
	fences := 0
	for _, w := range g.lvl.Def.Walls {
		if w.Style == WallFence && (w.R.Y == 256 || w.R.Y == 326) {
			fences++
		}
	}
	if fences != 4 {
		t.Errorf("the 4 fences of the tracks stand before the jump, got %d", fences)
	}
	if levelDefs[bossTrain.levelIdx()].Tracks == nil {
		t.Error("the party in the table must keep its tracks")
	}
}

// ---- the attacks of DJ VENTISCA ----------------------------------------------------------------------------------------------

func TestBossSkiSnowballs(t *testing.T) {
	for ph := 0; ph < 3; ph++ {
		g := sktFight(t, bossSki, false, ph)
		b := g.boss
		g.p.pos = Vec{300, 220}
		sktAttack(g, baSnowballs)
		f := b.ski()
		if len(f.lanes) < 2 || len(f.lanes) > skiParams[ph].balls {
			t.Fatalf("phase %d: %d lanes", ph, len(f.lanes))
		}
		for i, l := range f.lanes {
			if math.Abs(l.y-g.p.pos.Y) < skiLaneHalf+14 {
				t.Errorf("phase %d: lane %d (y %.0f) is on top of the player", ph, i, l.y)
			}
			for j := 0; j < i; j++ {
				if math.Abs(l.y-f.lanes[j].y) < 2*skiLaneHalf {
					t.Errorf("phase %d: lanes %d and %d overlap", ph, i, j)
				}
			}
		}
		sktWarned(t, g, baSnowballs)
		if len(f.balls) != 0 {
			t.Fatalf("phase %d: a ball rolled during the warning", ph)
		}
		// standing in a lane is a hit; a step out of it is not
		lane := f.lanes[0]
		x := 200.0
		if lane.dir < 0 {
			x = 760
		}
		g.p.pos = Vec{x, lane.y}
		sktOver(t, g, 14)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: a ball must hurt whoever stands in its lane", ph)
		}
		bossFightNow(g, ph)
		g.p.pos = Vec{300, 220}
		b.hits = [2]int{}
		sktAttack(g, baSnowballs)
		f = b.ski()
		sktWarned(t, g, baSnowballs)
		for _, l := range f.lanes { // out of every lane
			if math.Abs(g.p.pos.Y-l.y) < skiLaneHalf+14 {
				t.Fatalf("phase %d: the player's own row is in a lane", ph)
			}
		}
		sktOver(t, g, 14)
		if b.hits[0] != 0 || g.p.dead {
			t.Errorf("phase %d: the player out of the lanes was hurt", ph)
		}
		if b.st == bsStun && b.stDur < 1 {
			t.Errorf("phase %d: the stun is %.1f", ph, b.stDur)
		}
		if len(f.balls) != 0 || len(f.lanes) != 0 {
			t.Errorf("phase %d: the lanes stay after the attack", ph)
		}
	}
}

func TestBossSkiAvalancheColumns(t *testing.T) {
	for ph := 0; ph < 3; ph++ {
		g := sktFight(t, bossSki, false, ph)
		b := g.boss
		g.p.pos = Vec{300, 380}
		sktAttack(g, baAvalanche)
		f := b.ski()
		if len(f.cols) < 2 || len(f.cols) > skiParams[ph].cols {
			t.Fatalf("phase %d: %d columns", ph, len(f.cols))
		}
		cover := 0.0
		for _, c := range f.cols {
			cover += skiColW
			if c.x < b.def.arena.X || c.x > b.def.arena.X+b.def.arena.W {
				t.Errorf("a column out of the arena: %.0f", c.x)
			}
		}
		if cover > b.def.arena.W*0.35 {
			t.Errorf("phase %d: the columns cover %.0f%% of the floor: there must be free lanes", ph, 100*cover/b.def.arena.W)
		}
		onP := false
		for _, c := range f.cols {
			if math.Abs(c.x-g.p.pos.X) < skiColW/2 {
				onP = true
			}
		}
		if !onP {
			t.Errorf("phase %d: the floor must go dark under the player", ph)
		}
		sktWarned(t, g, baAvalanche)
		sktOver(t, g, 8)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: standing in a dark column is a hit", ph)
		}
		// a free lane exists and standing in it is safe
		bossFightNow(g, ph)
		b.hits = [2]int{}
		g.p.pos = Vec{300, 380}
		sktAttack(g, baAvalanche)
		f = b.ski()
		sktWarned(t, g, baAvalanche)
		free := -1.0
		for x := b.def.arena.X + 10; x < b.def.arena.X+b.def.arena.W-10; x += 4 {
			ok := true
			for _, c := range f.cols {
				if math.Abs(c.x-x) < skiColW/2+6 {
					ok = false
				}
			}
			if ok && math.Abs(x-g.p.pos.X) < 400 {
				free = x
				break
			}
		}
		if free < 0 {
			t.Fatalf("phase %d: no free lane", ph)
		}
		g.p.pos = Vec{free, 380}
		sktOver(t, g, 8)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: a free lane must be safe", ph)
		}
	}
}

func TestBossSkiIceCirclesAndSlide(t *testing.T) {
	g := sktFight(t, bossSki, false, 1)
	b := g.boss
	g.p.pos = Vec{300, 380}
	sktAttack(g, baIceBlast)
	f := b.ski()
	if len(f.blasts) < 2 || !f.blasts[0].follows {
		t.Fatalf("circles: %+v", f.blasts)
	}
	if dist(f.blasts[0].pos, g.p.pos) > 20 {
		t.Errorf("the first circle must be on the player: %v", f.blasts[0].pos)
	}
	for i := range f.blasts {
		for j := 0; j < i; j++ {
			if dist(f.blasts[i].pos, f.blasts[j].pos) < skiBlastR {
				t.Errorf("circles %d and %d overlap", i, j)
			}
		}
	}
	// the player steps out in the last part of the warning: no blow
	bossStep(g, int(g.bossWarn(baIceBlast)*60*0.7))
	g.p.pos = Vec{g.p.pos.X + 110, g.p.pos.Y}
	if g.lvl.SolidP(g.p.pos.X, g.p.pos.Y) {
		g.p.pos = Vec{g.p.pos.X - 220, g.p.pos.Y}
	}
	for _, bl := range f.blasts {
		if dist(bl.pos, g.p.pos) < skiBlastR+6 {
			g.p.pos = g.lvl.NearestFree(Vec{bl.pos.X, bl.pos.Y + 120})
		}
	}
	sktOver(t, g, 6)
	if b.hits[0] != 0 {
		t.Error("whoever leaves the circle in time is not hurt")
	}
	if len(f.ice) < 2 {
		t.Fatalf("the ice must stay after the attack: %d patches", len(f.ice))
	}
	// the patches make you slide like on a rink; the snow beside them grips more; they melt
	p0 := f.ice[0].pos
	kIce, onIce := g.lvl.slipAt(p0, slipPlayer)
	far := Vec{p0.X, p0.Y}
	for _, c := range []Vec{{40, 300}, {900, 60}, {60, 60}} {
		ok := true
		for _, q := range f.ice {
			if dist(q.pos, c) < skiBlastR+4 {
				ok = false
			}
		}
		if ok {
			far = c
			break
		}
	}
	kSnow, onSnow := g.lvl.slipAt(far, slipPlayer)
	if !onIce || !onSnow || kIce.accel >= kSnow.accel || kIce.fric >= kSnow.fric+1 {
		t.Errorf("ice %v %+v snow %v %+v: the ice must be the slippery one", onIce, kIce, onSnow, kSnow)
	}
	g.time += skiIceLife + 1
	bossStep(g, 2)
	if len(f.ice) != 0 {
		t.Error("the ice must melt")
	}
	if _, on := g.lvl.slipAt(p0, slipPlayer); on {
		if k, _ := g.lvl.slipAt(p0, slipPlayer); k.accel < kSnow.accel-0.01 {
			t.Error("a melted patch still slides")
		}
	}
	// standing on the circle at the end is a blow
	bossFightNow(g, 1)
	b.hits = [2]int{}
	g.p.pos = Vec{300, 380}
	sktAttack(g, baIceBlast)
	sktWarned(t, g, baIceBlast)
	sktOver(t, g, 6)
	if b.hits[0] == 0 {
		t.Error("the circle on the player must hurt him when it freezes")
	}
}

func TestBossSkiAndTrainMinionsDieInOneBlowAndDoNotCount(t *testing.T) {
	for _, c := range []struct {
		d *bossDef
		a bossAtk
	}{{bossSki, baSnowmen}, {bossTrain, baSleepers}} {
		g := sktFight(t, c.d, false, 1)
		b := g.boss
		alive := g.aliveCount()
		g.p.pos = Vec{300, 380}
		sktAttack(g, c.a)
		if len(b.dancers) < 2 {
			t.Fatalf("%s: %d places for them", c.d.id, len(b.dancers))
		}
		sktWarned(t, g, c.a)
		if len(b.minions) != 0 {
			t.Fatalf("%s: they came out during the warning", c.d.id)
		}
		sktActing(t, g)
		if len(b.minions) < 2 || len(b.minions) > bossDancersMax {
			t.Fatalf("%s: %d minions", c.d.id, len(b.minions))
		}
		for _, m := range b.minions {
			if !m.own || m.draw == nil || m.hurtAs != c.a {
				t.Errorf("%s: a minion is not of his own: %+v", c.d.id, m)
			}
		}
		if g.aliveCount() != alive {
			t.Errorf("%s: the minions count as guests (%d -> %d)", c.d.id, alive, g.aliveCount())
		}
		m, hp0 := b.minions[0], b.hp
		g.p.pos = Vec{m.pos.X + 10, m.pos.Y}
		if !g.bossStab(g.p) || !m.dead || b.hp != hp0 {
			t.Errorf("%s: a blow must kill the minion and not touch his life", c.d.id)
		}
		// the ones that reach the player hurt him: Murrey's hint is the one of this attack
		b.st = bsAct
		g.p.pos = Vec{b.minions[1].pos.X + 6, b.minions[1].pos.Y}
		g.bossRun.lastAtk = -1
		bossStep(g, 60)
		if b.hits[0] == 0 || g.bossRun.lastAtk != int(c.a) {
			t.Errorf("%s: the minion that grabs him is a blow of this attack: hits %d last %d", c.d.id, b.hits[0], g.bossRun.lastAtk)
		}
		b.st, b.stT = bsMove, 0
	}
}

func TestBossSkiSlalomRailCrashAndStun(t *testing.T) {
	for ph := 1; ph < 3; ph++ {
		g := sktFight(t, bossSki, false, ph)
		b := g.boss
		b.pos = Vec{150, 120}
		g.p.pos = Vec{400, 390}
		sktAttack(g, baSlalom)
		f := b.ski()
		if f.slLen < 100 {
			t.Fatalf("the rail is %.0f long", f.slLen)
		}
		end := Vec{b.pos.X + math.Cos(f.slDir)*f.slLen, b.pos.Y + math.Sin(f.slDir)*f.slLen}
		sktWarned(t, g, baSlalom)
		if dist(b.pos, Vec{150, 120}) > 1 {
			t.Fatal("he must stand still during the warning")
		}
		if bxSegDist(g.p.pos, b.pos, end) > skiSlalomHalf {
			t.Errorf("the rail must point at the player: %.0f px away", bxSegDist(g.p.pos, b.pos, end))
		}
		// stepping off the rail in the last part of the warning is safe
		nx, ny := -math.Sin(f.slDir), math.Cos(f.slDir)
		g.p.pos = Vec{g.p.pos.X + nx*60, g.p.pos.Y + ny*60}
		if g.lvl.SolidP(g.p.pos.X, g.p.pos.Y) || bxSegDist(g.p.pos, b.pos, end) < skiSlalomHalf+10 {
			g.p.pos = Vec{g.p.pos.X - nx*120, g.p.pos.Y - ny*120}
		}
		if bxSegDist(g.p.pos, b.pos, end) < skiSlalomHalf+10 {
			t.Fatalf("no spot off the rail: %v", g.p.pos)
		}
		dur := sktOver(t, g, 8)
		if b.hits[0] != 0 || g.p.dead {
			t.Errorf("phase %d: off the rail the player must be safe", ph)
		}
		if dist(b.pos, end) > 12 || f.bank != nil && false {
			t.Errorf("phase %d: he must end at the end of the rail: %v want %v", ph, b.pos, end)
		}
		if b.st != bsStun || b.stDur < 1.9 || b.stDur > 2.05 {
			t.Errorf("phase %d: he must be dizzy for 2 s after the crash: state %d dur %.2f", ph, b.st, b.stDur)
		}
		if f2, ok := b.fx.(*skiFx); !ok || f2.slOn {
			t.Error("the slalom must be over")
		}
		_ = dur
		// on the rail: hurt
		bossFightNow(g, ph)
		b.hits = [2]int{}
		b.pos = Vec{150, 120}
		g.p.pos = Vec{400, 390}
		sktAttack(g, baSlalom)
		sktWarned(t, g, baSlalom)
		sktOver(t, g, 8)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: whoever stays on the rail is hurt", ph)
		}
	}
}

// ---- the attacks of DJ EXPRESO -------------------------------------------------------------------------------------------------

func TestBossTrainCrossesWithHornGapAndSafePlatforms(t *testing.T) {
	// the shape of a train: cars with a gap between the second and the third
	tr := &trRun{y: 278, dir: 1, speed: 300, cars: 4, gapAt: 2, head: 700, started: true}
	if !tr.covers(Vec{690, 278}) || !tr.covers(Vec{700 - 1.5*trainCarLen, 278}) {
		t.Error("a car must cover the track")
	}
	gapX := 700 - 2*trainCarLen - trGapLen/2
	if tr.covers(Vec{gapX, 278}) || tr.covers(Vec{690, 278 + trTrackBand + 3}) || tr.covers(Vec{800, 278}) {
		t.Error("the gap, the platform and what is ahead of the head are safe")
	}
	if !tr.covers(Vec{gapX - trGapLen/2 - 20, 278}) {
		t.Error("the car behind the gap covers the track")
	}
	for ph := 0; ph < 3; ph++ {
		g := sktFight(t, bossTrain, false, ph)
		b := g.boss
		g.p.pos = Vec{300, 300} // on the tracks
		sktAttack(g, baTrain)
		f := b.train()
		if len(f.trains) != trParams[ph].trains {
			t.Fatalf("phase %d: %d trains", ph, len(f.trains))
		}
		if ph == 2 && f.trains[0].y == f.trains[1].y || ph == 2 && f.trains[0].dir == f.trains[1].dir {
			t.Error("two trains on two tracks, one each way")
		}
		sktWarned(t, g, baTrain)
		for _, tr := range f.trains {
			if tr.started {
				t.Fatalf("phase %d: a train ran during the warning", ph)
			}
		}
		// on the platform: safe for the whole crossing; on the tracks: a blow
		g.p.pos = Vec{300, 392}
		dur := sktOver(t, g, 14)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: the platform must be safe", ph)
		}
		if dur > 12 {
			t.Errorf("phase %d: the crossing lasts %.1f s", ph, dur)
		}
		bossFightNow(g, ph)
		b.hits = [2]int{}
		g.p.pos = Vec{300, trTracks[0]}
		sktAttack(g, baTrain)
		f = b.train()
		sktWarned(t, g, baTrain)
		sktActing(t, g)
		g.p.pos = Vec{480, f.trains[0].y}
		sktOver(t, g, 14)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: the train must hurt whoever stays on its track", ph)
		}
	}
}

func TestBossTrainSuitcasesLandInClosingCircles(t *testing.T) {
	for ph := 0; ph < 3; ph++ {
		g := sktFight(t, bossTrain, false, ph)
		b := g.boss
		g.p.pos = Vec{300, 380}
		sktAttack(g, baSuitcases)
		f := b.train()
		if len(f.cases) < 2 || len(f.cases) > trParams[ph].cases {
			t.Fatalf("phase %d: %d suitcases", ph, len(f.cases))
		}
		if dist(f.cases[0].to, g.p.pos) > 20 {
			t.Errorf("the first one lands on the player: %v", f.cases[0].to)
		}
		for i := range f.cases {
			for j := 0; j < i; j++ {
				if dist(f.cases[i].to, f.cases[j].to) < 2*trCaseR {
					t.Errorf("circles %d and %d overlap", i, j)
				}
			}
			if g.lvl.SolidP(f.cases[i].to.X, f.cases[i].to.Y) {
				t.Errorf("a suitcase lands inside a solid: %v", f.cases[i].to)
			}
		}
		sktWarned(t, g, baSuitcases)
		// one step out of the circle and the player is safe
		safe := Vec{g.p.pos.X, g.p.pos.Y}
		for _, d := range []Vec{{70, 0}, {-70, 0}, {0, -70}, {0, 70}} {
			q := Vec{g.p.pos.X + d.X, g.p.pos.Y + d.Y}
			ok := !g.lvl.SolidP(q.X, q.Y) && b.def.arena.Has(q.X, q.Y)
			for _, c := range f.cases {
				if dist(c.to, q) < trCaseR+8 {
					ok = false
				}
			}
			if ok {
				safe = q
				break
			}
		}
		if safe == g.p.pos {
			t.Fatalf("phase %d: no safe spot", ph)
		}
		g.p.pos = safe
		sktOver(t, g, 6)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: outside the circles nothing hurts", ph)
		}
		bossFightNow(g, ph)
		b.hits = [2]int{}
		g.p.pos = Vec{300, 380}
		sktAttack(g, baSuitcases)
		sktWarned(t, g, baSuitcases)
		sktOver(t, g, 6)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: a suitcase on the player hurts him", ph)
		}
	}
}

func TestBossTrainSteamConeWithSafeGap(t *testing.T) {
	for ph := 0; ph < 3; ph++ {
		g := sktFight(t, bossTrain, false, ph)
		b := g.boss
		b.pos = Vec{480, 300}
		g.p.pos = Vec{480 + 90, 300}
		sktAttack(g, baSteam)
		f := b.train()
		if len(f.aims) != trParams[ph].cones || math.Abs(f.aims[0]) > 0.1 {
			t.Fatalf("phase %d: aims %v", ph, f.aims)
		}
		sktWarned(t, g, baSteam)
		if !g.inSteam(Vec{480 + 90, 300}) || g.inSteam(Vec{480 - 90, 300}) {
			t.Errorf("phase %d: the cone must cover the player and leave his back free", ph)
		}
		side := Vec{480 + math.Cos(f.aims[0]+f.half+0.25)*90, 300 + math.Sin(f.aims[0]+f.half+0.25)*90}
		if g.inSteam(side) && ph != 2 {
			t.Errorf("phase %d: the side of the cone is safe", ph)
		}
		if g.inSteam(Vec{480 + 90*math.Cos(f.aims[0]+math.Pi), 300 + 90*math.Sin(f.aims[0]+math.Pi)}) {
			t.Errorf("phase %d: his back must be safe", ph)
		}
		if g.inSteam(Vec{480 + trSteamRange + 20, 300}) {
			t.Errorf("phase %d: beyond the range it is safe", ph)
		}
		if ph == 2 {
			p2 := Vec{480 + math.Cos(f.aims[1])*90, 300 + math.Sin(f.aims[1])*90}
			if !g.inSteam(p2) {
				t.Error("the second cone")
			}
		}
		// a step to the side in the last part of the warning is enough
		g.p.pos = Vec{480 + math.Cos(f.aims[0]-f.half-0.3)*90, 300 + math.Sin(f.aims[0]-f.half-0.3)*90}
		if ph == 2 && g.inSteam(g.p.pos) {
			g.p.pos = Vec{480 - 90, 300}
		}
		sktOver(t, g, 6)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: out of the cone nothing hurts", ph)
		}
		bossFightNow(g, ph)
		b.hits = [2]int{}
		b.pos = Vec{480, 300}
		g.p.pos = Vec{480 + 90, 300}
		sktAttack(g, baSteam)
		sktWarned(t, g, baSteam)
		sktOver(t, g, 6)
		if b.hits[0] == 0 {
			t.Errorf("phase %d: the steam must hurt whoever stays in the cone", ph)
		}
	}
}

func TestBossTrainTurnstileBars(t *testing.T) {
	for ph := 1; ph < 3; ph++ {
		g := sktFight(t, bossTrain, false, ph)
		b := g.boss
		b.pos = Vec{480, 300}
		g.p.pos = Vec{300, 392}
		sktAttack(g, baTurnstile)
		f := b.train()
		if f.bars.n != trParams[ph].bars || f.bars.on {
			t.Fatalf("bars %+v", f.bars)
		}
		sktWarned(t, g, baTurnstile)
		if f.bars.on {
			t.Fatal("the bars must not turn during the warning")
		}
		// hub and beyond the tips are safe for the whole attack
		a := f.barAngle(0)
		g.p.pos = Vec{b.pos.X + math.Cos(a)*(trBarHub-8), b.pos.Y + math.Sin(a)*(trBarHub-8)}
		sktOver(t, g, 8)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: the hub next to him is safe", ph)
		}
		bossFightNow(g, ph)
		b.hits = [2]int{}
		b.pos = Vec{480, 300}
		g.p.pos = Vec{300, 392}
		sktAttack(g, baTurnstile)
		f = b.train()
		sktWarned(t, g, baTurnstile)
		g.p.pos = Vec{b.pos.X + trBarLen + 30, b.pos.Y}
		sktOver(t, g, 8)
		if b.hits[0] != 0 {
			t.Errorf("phase %d: beyond the tips nothing hurts", ph)
		}
		// on a bar: a blow
		bossFightNow(g, ph)
		b.hits = [2]int{}
		b.pos = Vec{480, 300}
		g.p.pos = Vec{300, 392}
		sktAttack(g, baTurnstile)
		f = b.train()
		sktWarned(t, g, baTurnstile)
		a = f.bars.a0
		g.p.pos = Vec{b.pos.X + math.Cos(a)*60, b.pos.Y + math.Sin(a)*60}
		sktUntil(g, 60*5, func() bool { return b.hits[0] > 0 })
		if b.hits[0] == 0 {
			t.Errorf("phase %d: a bar must hurt whoever it sweeps", ph)
		}
	}
}

// ---- life, phases, afro, Murrey, two players, winning ---------------------------------------------------------------------------

func TestBossSkiTrainLifeAfroMurreyTwoPlayersAndWin(t *testing.T) {
	snapshotLang(t)
	for _, d := range sktBosses {
		if d.twin { // the pair has its own life rules: boss_twin_test.go
			continue
		}
		// one player: his life, phase changes at the cuts, a stun window
		g := sktFight(t, d, false, 0)
		b := g.boss
		if b.hp != d.hp || b.maxHP != d.hp {
			t.Fatalf("%s: life %d", d.id, b.hp)
		}
		for hit := 1; hit <= d.hp-d.cuts[0]; hit++ {
			b.st, b.stT, b.stDur, b.prot, b.shieldT = bsStun, 0, 5, 0, 0
			g.p.pos = Vec{b.pos.X + 14, b.pos.Y}
			g.bossStab(g.p)
		}
		if b.ph != 1 || b.hp != d.cuts[0] || b.st != bsPhase {
			t.Errorf("%s: after %d blows: phase %d hp %d state %d", d.id, d.hp-d.cuts[0], b.ph, b.hp, b.st)
		}
		// a death by his hand: only the fight restarts, the afro grows; a death before he jumps does not count
		for try := 1; try <= 7; try++ {
			if try > 1 {
				bossFightNow(g, 0)
			}
			bossKill(g, g.p)
			if g.mode != ModeLose || g.bossRun.deaths[0] != try || g.bossRun.defeats != try {
				t.Fatalf("%s try %d: mode %d deaths %v defeats %d", d.id, try, g.mode, g.bossRun.deaths, g.bossRun.defeats)
			}
			g.bossRestartFight()
			if g.boss.hp != d.hp || g.boss.phase != bpJump {
				t.Fatalf("%s try %d: he must start with all his life", d.id, try)
			}
			if got, want := g.bossAfro(g.p), minI(try, bossAfroMax); got != want {
				t.Fatalf("%s try %d: afro %d want %d", d.id, try, got, want)
			}
			if try == 5 && !g.bossEasy() {
				t.Errorf("%s: after 5 defeats he is a little gentler", d.id)
			}
		}
		if !g.bossEasy() || g.bossWarn(d.phases[0].attacks[0]) < bossAttacks[d.phases[0].attacks[0]].warn+bossEasyWarn-1e-9 {
			t.Errorf("%s: gentler: warn %.2f", d.id, g.bossWarn(d.phases[0].attacks[0]))
		}
		// Murrey every 5th defeat with the hint of the last attack (both languages)
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			g.bossRun.defeats, g.bossRun.murreyAt = 5, 0
			g.bossRun.lastAtk = int(d.phases[1].attacks[0])
			if !g.bossTauntRetry(func() {}) {
				t.Fatalf("%s: Murrey must come at the 5th defeat", d.id)
			}
			want := d.hints[g.bossRun.lastAtk][0]
			if lang == "en" {
				want = d.hints[g.bossRun.lastAtk][1]
			}
			if !strings.Contains(g.taunt.text, want) || strings.ContainsAny(g.taunt.text, "{}") {
				t.Errorf("%s %s: the card %q lacks the hint %q", d.id, lang, g.taunt.text, want)
			}
			g.taunt.active = false
		}
		uiLang = "es"
		// the afro only grows with deaths he caused: a fall in the party before he jumps does not
		g2 := sktGame(t, false, d)
		g2.p.dead = false
		g2.die("x")
		if g2.bossRun.deaths[0] != 0 || g2.bossAfro(g2.p) != 0 {
			t.Errorf("%s: a death before the jump must not grow the afro", d.id)
		}
		// two players: life x1.7, both can hit him
		g3 := sktFight(t, d, true, 0)
		if want := int(math.Round(float64(d.hp) * bossTwoPlayerHP)); g3.boss.maxHP != want {
			t.Errorf("%s: with two the life is %d, want %d", d.id, g3.boss.maxHP, want)
		}
		if len(g3.boss.cuts) != 2 || g3.boss.cuts[0] <= d.cuts[0] {
			t.Errorf("%s: the cuts scale with the life: %v", d.id, g3.boss.cuts)
		}
		// winning completes the party
		g4 := sktFight(t, d, false, 2)
		b4 := g4.boss
		b4.hp = 1
		b4.st, b4.stT, b4.stDur = bsStun, 0, 5
		g4.p.pos = Vec{b4.pos.X + 12, b4.pos.Y}
		if !g4.bossStab(g4.p) || b4.phase != bpDying {
			t.Fatalf("%s: the last blow: phase %d", d.id, b4.phase)
		}
		bossStep(g4, int(bossDieT*60)+5)
		if !b4.won || g4.mode != ModeLevelDone || !g4.djDead {
			t.Errorf("%s: winning must complete the party: won %v mode %d", d.id, b4.won, g4.mode)
		}
		if g4.bossRun.on {
			t.Errorf("%s: the afro goes back to normal on winning", d.id)
		}
	}
}

// ---- every attack runs to the end in every phase, with one and two players, and every mark can be drawn ----------------------------

func TestBossSkiTrainEveryAttackRunsAndDraws(t *testing.T) {
	screen := ebiten.NewImage(screenW, screenH)
	for _, d := range sktBosses {
		for _, two := range []bool{false, true} {
			for ph := range d.phases {
				for _, a := range d.phases[ph].attacks {
					g := sktFight(t, d, two, ph)
					b := g.boss
					sktAttack(g, a)
					start := b.pos
					for f := 0; f < 60*16 && b.st != bsStun && b.st != bsMove; f++ {
						bossStep(g, 1)
						if f%25 == 0 { // the marks and the things of the attack can be drawn at every moment of it
							g.drawBossFloor(screen)
							for _, it := range g.bossItems(screen, nil) {
								it.fn()
							}
							g.drawBossUI(screen)
						}
						b.immT = [2]float64{99, 99} // (nobody dies: this test only runs the attack)
						b.hits = [2]int{}
					}
					if b.st != bsStun && b.st != bsMove {
						t.Errorf("%s phase %d 2P %v: %s did not end", d.id, ph, two, bossAttacks[a].name)
					}
					if b.st == bsStun && (b.stDur < 1 || b.stDur > 2.05) {
						t.Errorf("%s: %s stuns %.2f s", d.id, bossAttacks[a].name, b.stDur)
					}
					_ = start
					if len(b.discs) != 0 || len(b.minions) > bossDancersMax {
						t.Errorf("%s: %s leaves things behind", d.id, bossAttacks[a].name)
					}
				}
			}
		}
	}
}

// the jump, the shield of the booth and the phase banners can be drawn too (no panic, whole pixels)
func TestBossSkiTrainBoothAndPropsDraw(t *testing.T) {
	for _, d := range sktBosses {
		for _, k := range d.keep {
			pk := propKinds[k]
			if pk == nil || pk.Draw == nil {
				t.Fatalf("%s: prop %s is not registered", d.id, k)
			}
			b := newPix(pk.W, pk.H)
			pk.Draw(b, 0)
			n := 0
			for y := 0; y < pk.H; y++ {
				for x := 0; x < pk.W; x++ {
					if b.get(x, y).A > 0 {
						n++
					}
				}
			}
			if n < pk.W*pk.H/12 {
				t.Errorf("%s: %s draws almost nothing (%d px)", d.id, k, n)
			}
		}
		for _, s := range d.seals {
			if propKinds[s.kind] == nil {
				t.Errorf("%s: the seal %s is not a prop", d.id, s.kind)
			}
		}
		// the middle of the booth (where the DJ stands) stays free of paint: he must be seen
		pk := propKinds[d.keep[1]]
		b := newPix(pk.W, pk.H)
		pk.Draw(b, 0)
		for y := 14; y < 50; y++ {
			for x := 60; x < 76; x++ {
				if b.get(x, y).A > 0 && y > 22 {
					t.Errorf("%s: %s covers the DJ at %d,%d", d.id, d.keep[1], x, y)
					return
				}
			}
		}
	}
}
