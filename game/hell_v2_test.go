package game

import "testing"

// v2Game: hell with the improved Satan on, already standing and fighting; the player is immune (immT) unless the test says so.
func v2Game(t *testing.T, fails int) *Game {
	t.Helper()
	snapshotLang(t)
	prev, prevF, prevFo := hellV2, hellV2Fails, hellV2Force
	hellV2, hellV2Fails, hellV2Force = true, fails, 0
	t.Cleanup(func() { hellV2, hellV2Fails, hellV2Force = prev, prevF, prevFo })
	g := hellGame(t)
	g.hellForceFight()
	hellStep(g, 2)
	if !g.hell.v2.on {
		t.Fatal("the improved Satan is not on")
	}
	return g
}

func v2Near(g *Game) { g.p.pos = Vec{g.hell.pos.X + 12, g.hell.pos.Y} }

// off (the default): nothing of the improved fight exists
func TestHellV2OffIsTheOldFight(t *testing.T) {
	snapshotLang(t)
	prev := hellV2
	hellV2 = false
	t.Cleanup(func() { hellV2 = prev })
	g := hellGame(t)
	g.hellForceFight()
	hellStep(g, 2)
	h := g.hell
	if h.v2.on || hellV2 {
		t.Fatal("v2 must be off by default")
	}
	for i := 0; i < 60*20 && g.mode == ModePlay; i++ {
		h.immT = 100
		v2Near(g)
		if i%20 == 0 {
			g.hellStab(g.p)
		}
		hellStep(g, 1)
		if h.sb == sbTele || h.atk >= atkKinds || len(h.v2.imps)+len(h.v2.bolts) > 0 || h.v2.teleCount > 0 {
			t.Fatalf("a new move showed up with v2 off (sb %d atk %d)", h.sb, h.atk)
		}
	}
	if h.hitsDone == 0 || h.hp != hellSatanHP-h.hitsDone {
		t.Fatalf("old rules changed: hits %d hp %d", h.hitsDone, h.hp)
	}
}

// 5 blows = a teleport; a chain of 3 blows makes him react; 15 in a row are impossible; he can still be beaten
func TestHellV2TeleportEveryFiveAndNoChains(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	firstTp, hitsAtTp := -1, -1
	run := 0 // consecutive blows landed without anything of his in between (a frame count)
	best := 0
	for i := 0; i < 60*240 && h.phase == hpFight; i++ {
		h.immT = 100
		v2Near(g)
		before := h.hitsDone
		g.hellStab(g.p) // the player hits as often as he can
		if h.hitsDone > before {
			run++
			if run > best {
				best = run
			}
		}
		if h.sb == sbChase && h.sbT > 0.3 {
			run = 0
		}
		hellStep(g, 1)
		if firstTp < 0 && h.v2.teleCount > 0 {
			firstTp, hitsAtTp = i, h.hitsDone
		}
	}
	if firstTp < 0 || hitsAtTp != hellV2TeleEvery {
		t.Fatalf("first teleport after %d blows (frame %d), want %d", hitsAtTp, firstTp, hellV2TeleEvery)
	}
	if h.v2.maxStreak > hellV2Chain {
		t.Fatalf("%d blows in a row, the limit is %d", h.v2.maxStreak, hellV2Chain)
	}
	if h.phase != hpDying || h.hp != 0 {
		t.Fatalf("he cannot be beaten: phase %d hp %d after the simulation", h.phase, h.hp)
	}
	if h.v2.teleCount < 3 {
		t.Fatalf("only %d teleports in a whole fight", h.v2.teleCount)
	}
	if len(h.v2.imps) != 0 || len(h.v2.bolts) != 0 {
		t.Fatal("imps or bolts left after his death")
	}
}

// the teleport: smoke first, a mark 0.6 s before, he is somewhere else, away from the player, and nothing hurts him in between
func TestHellV2TeleportMarkAndInvulnerable(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	h.immT = 100
	from := h.pos
	g.p.pos = Vec{h.pos.X + 20, h.pos.Y}
	g.v2StartTele()
	if h.sb != sbTele {
		t.Fatal("no teleport")
	}
	hp := h.hp
	for h.sb == sbTele {
		g.hellStab(g.p)
		hellStep(g, 1)
		h.immT = 100
	}
	if h.hp != hp {
		t.Fatal("he was hurt while he teleported")
	}
	if dist(h.pos, from) < 60 || dist(h.pos, g.p.pos) < 60 || !g.lvl.Free(h.pos) {
		t.Fatalf("bad spot: from %v to %v player %v", from, h.pos, g.p.pos)
	}
	if hellV2MarkT < 0.6 || hellV2TeleT-hellV2DissolveT < 0.6 {
		t.Fatal("the mark must show at least 0.6 s before he appears")
	}
	if h.v2.postTele != true {
		t.Fatal("his next attack must be a different one")
	}
	g.p.pos = Vec{h.pos.X + 20, h.pos.Y + 4}
	h.v2.postTele = true
	h.lastAtk = -1
	for i := 0; i < 50; i++ {
		at, ok := g.v2Pick()
		h.v2.postTele = true
		if ok && at == atkClaw {
			t.Fatal("the claw right after a teleport")
		}
	}
}

// the shield: nothing hurts him for 3 s; bolts have a warning and hit a player standing on the mark; then he is stunned
func TestHellV2ShieldBlocksBoltsHitAfterWarning(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	h.immT = 100
	v2Near(g)
	g.hellStartAttack(atkShield)
	hp := h.hp
	hellStep(g, int((hellWindOf(atkShield)+0.5)*60))
	if h.sb != sbStrike {
		t.Fatalf("shield not up (state %d)", h.sb)
	}
	for i := 0; i < 20; i++ {
		v2Near(g)
		g.hellStab(g.p)
	}
	if h.hp != hp || h.hitsDone != 0 {
		t.Fatalf("the shield did not stop the blows: hp %d -> %d", hp, h.hp)
	}
	if len(h.v2.bolts) == 0 {
		t.Fatal("no bolts")
	}
	for _, b := range h.v2.bolts {
		if b.t0 < 0.5 {
			t.Fatalf("a bolt warns only %.2f s", b.t0)
		}
	}
	// a player standing on a mark gets the normal hit (first blow: skeleton)
	h.immT = 0
	var b0 hellBolt
	for _, b := range h.v2.bolts {
		if !b.landed {
			b0 = b
			break
		}
	}
	g.p.pos = b0.pos
	hellStep(g, int((hellWarn(hellBoltWarn)+0.1)*60))
	if h.hits != 1 || !g.hellSkeleton() || g.p.dead {
		t.Fatalf("a bolt must give the skeleton hit, not more: hits %d dead %v", h.hits, g.p.dead)
	}
	// the shield ends: stunned 1 s and now the blows land
	g.p.pos = Vec{h.pos.X + 12, h.pos.Y + 150}
	h.immT = 100
	for i := 0; i < 60*4 && h.sb != sbRecover; i++ {
		hellStep(g, 1)
	}
	hellStep(g, 5)
	if h.sb != sbRecover || h.atk != atkShield {
		t.Fatalf("after the shield he must be stunned (state %d)", h.sb)
	}
	v2Near(g)
	if !g.hellStab(g.p) || h.hp != hp-1 {
		t.Fatal("the blow must land when the shield is down")
	}
}

// the scream pushes without damage, never out of the arena nor into a solid; he is stunned 2 s afterwards
func TestHellV2ScreamPushesSafelyAndStuns(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	h.immT = 0
	h.pos = Vec{480, 300}
	g.p.pos = Vec{480 + 40, 300}
	start := g.p.pos
	g.hellStartAttack(atkScream)
	hellStep(g, int(hellWindOf(atkScream)*60)-3)
	if g.p.pos != start || h.hits != 0 {
		t.Fatal("the push began during the wind-up")
	}
	hellStep(g, 3+30)
	moved := dist(g.p.pos, start)
	if moved < 40 || moved > hellScreamPush+2 || g.p.pos.X <= start.X {
		t.Fatalf("pushed %.1f px to %v, want 40..80 away from him", moved, g.p.pos)
	}
	if h.hits != 0 || g.p.dead {
		t.Fatal("the scream must not hurt")
	}
	if h.sb != sbRecover {
		t.Fatalf("he must be stunned after the scream (state %d)", h.sb)
	}
	hellStep(g, 60*1) // 1 s later he is still stunned
	if h.sb != sbRecover {
		t.Fatal("stun shorter than 2 s")
	}
	// the stun survives a blow (the window is for hitting him)
	v2Near(g)
	g.hellStab(g.p)
	if h.sb != sbRecover {
		t.Fatalf("a blow cut the stun short (state %d)", h.sb)
	}
	hellStep(g, 60*2)
	if h.sb == sbRecover && h.atk == atkScream {
		t.Fatal("the stun never ends")
	}
	// anywhere in the arena: never out of it, never inside a solid, even against the edge
	spots := []Vec{{hellFloor.X + 14, 300}, {hellFloor.X + hellFloor.W - 14, 300}, {480, hellFloor.Y + 14}, {480, hellFloor.Y + hellFloor.H - 14}}
	for i := 0; i < 40; i++ {
		spots = append(spots, Vec{hellFloor.X + 20 + g.hellRand()*(hellFloor.W-40), hellFloor.Y + 20 + g.hellRand()*(hellFloor.H-40)})
	}
	tested := 0
	for _, sp := range spots {
		if !g.lvl.Free(sp) || g.lvl.SolidP(sp.X, sp.Y) || !hellInArena(sp, 8) {
			continue
		}
		for _, o := range []Vec{{-30, 0}, {30, 0}, {0, 30}, {0, -30}} {
			sat := Vec{sp.X + o.X, sp.Y + o.Y}
			if !g.lvl.Free(sat) {
				continue
			}
			h.pos, g.p.pos, h.immT, g.p.knockT = sat, sp, 100, 0
			h.sb, h.sbT, h.atk = sbWind, 0, atkScream
			h.v2.pushes = nil
			g.hellBeginStrike()
			for f := 0; f < 40; f++ {
				hellStep(g, 1)
				if !hellInArena(g.p.pos, 8) || g.lvl.SolidP(g.p.pos.X, g.p.pos.Y) {
					t.Fatalf("pushed into a wall or out of the arena: %v (from %v, he at %v)", g.p.pos, sp, sat)
				}
			}
			tested++
		}
	}
	if tested < 30 {
		t.Fatalf("only %d pushes tested", tested)
	}
}

// he never repeats the attack he just did (also with the new ones), with 3 distances
func TestHellV2NeverRepeatsAndUsesNewAttacks(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	seen := map[int]bool{}
	for _, d := range []float64{20, 70, 150} {
		for last := -1; last <= atkSummon; last++ {
			for i := 0; i < 30; i++ {
				h.pos, g.p.pos = Vec{480, 300}, Vec{480 + d, 300}
				h.lastAtk, h.v2.imps = last, nil
				at, ok := g.v2Pick()
				if !ok {
					continue
				}
				if at == last {
					t.Fatalf("repeated attack %d at distance %.0f", at, d)
				}
				seen[at] = true
			}
		}
	}
	for _, at := range []int{atkScream, atkShield, atkSummon, atkClaw, atkFan, atkCharge, atkRain} {
		if !seen[at] {
			t.Errorf("attack %d is never picked", at)
		}
	}
	for i, w := range hellV2WindDur {
		if w < 0.5 {
			t.Errorf("new attack %d warns only %.2f s", i, w)
		}
	}
	if hellImpWindT < 0.5 || hellBoltWarn < 0.5 {
		t.Fatal("warnings under 0.5 s")
	}
}

// the imps: 2-3, one blow each, they hit with the same rules, they do not count for the victory
func TestHellV2ImpsDieInOneBlowAndDoNotCount(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	h.immT = 100
	h.pos, g.p.pos = Vec{480, 300}, Vec{480 + 80, 300}
	g.hellStartAttack(atkSummon)
	hellStep(g, int((hellWindOf(atkSummon)+0.5)*60))
	n := len(h.v2.imps)
	if n < 2 || n > 3 {
		t.Fatalf("%d imps, want 2 or 3", n)
	}
	hp, guests := h.hp, g.aliveCount()
	im := h.v2.imps[0]
	g.p.pos = Vec{im.pos.X + 8, im.pos.Y}
	h.pos = Vec{im.pos.X + 200, im.pos.Y}
	if !g.hellStab(g.p) || len(h.v2.imps) != n-1 {
		t.Fatal("one blow must kill an imp")
	}
	if h.hp != hp || g.aliveCount() != guests {
		t.Fatal("an imp counted for the victory")
	}
	// an imp strikes like any guest of hell: first the skeleton, never more in one blow
	im = h.v2.imps[0]
	im.st, im.t, im.born, im.lock = imWind, 0, 0, g.p.pos
	h.immT = 0
	hellStep(g, int((hellWarn(hellImpWindT)+0.1)*60))
	if h.hits != 1 || g.p.dead {
		t.Fatalf("an imp's blow: hits %d dead %v", h.hits, g.p.dead)
	}
	// and Satan can fall with imps alive
	h.hp = 1
	h.v2.streak = 0
	h.pos = Vec{g.p.pos.X + 10, g.p.pos.Y}
	g.hellStab(g.p)
	if h.phase != hpDying {
		t.Fatal("he did not fall with imps around")
	}
}

// the hit rules are the old ones: skeleton, then death, and the screen restarts; five deaths in a row make it gentler
func TestHellV2DeathRulesAndGentleAfterFive(t *testing.T) {
	g := v2Game(t, 0)
	h := g.hell
	g.hellHitsPlayer()
	if !g.hellSkeleton() || g.p.dead {
		t.Fatal("the first blow must make a skeleton")
	}
	h.immT = 0
	g.hellHitsPlayer()
	if !g.p.dead || g.mode != ModeLose || hellV2Fails != 1 {
		t.Fatalf("the second blow must kill: dead %v mode %d fails %d", g.p.dead, g.mode, hellV2Fails)
	}
	if h.v2.windExtra() != 0 || h.v2.speedK() != 1 {
		t.Fatal("gentle too soon")
	}
	g2 := v2Game(t, 5)
	v := g2.hell.v2
	if v.windExtra() != 0.2 || v.speedK() != 0.85 || !v.soft {
		t.Fatalf("after five deaths: extra %.2f speed %.2f", v.windExtra(), v.speedK())
	}
	// the gentler wind-up really lasts longer
	h2 := g2.hell
	h2.pos, g2.p.pos, h2.immT = Vec{480, 300}, Vec{480 + 22, 300}, 0
	g2.hellStartAttack(atkClaw)
	hellStep(g2, int((hellWindOf(atkClaw)+0.1)*60))
	if h2.sb != sbWind {
		t.Fatal("the claw came at the old time")
	}
	hellStep(g2, 20)
	if h2.sb == sbWind {
		t.Fatal("the claw never came")
	}
	// his fall forgets the deaths
	g2.hell.hp = 1
	g2.p.pos = Vec{g2.hell.pos.X + 10, g2.hell.pos.Y}
	g2.hellStab(g2.p)
	if hellV2Fails != 0 {
		t.Fatal("deaths not forgotten after the victory")
	}
}

// the DEBUG row exists and flips the switch
func TestHellV2DebugRow(t *testing.T) {
	snapshotLang(t)
	prev := hellV2
	t.Cleanup(func() { hellV2 = prev })
	g := hellGame(t)
	hellV2 = false
	found := false
	for _, r := range g.debugRows() {
		if r.label == "Satán mejorado (prueba)" {
			found = true
			r.act()
			if !hellV2 || r.val() != "SÍ" {
				t.Fatal("the row did not turn it on")
			}
			r.act()
			if hellV2 {
				t.Fatal("the row did not turn it off")
			}
		}
	}
	if !found {
		t.Fatal("no row in the DEBUG page INFIERNO")
	}
}
