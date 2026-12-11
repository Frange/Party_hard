package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Tests of the PAIR of DJs of the ski party (boss_twin.go): life, alternation, the booth, the fall, phase 2, the win, the restart.

func twinHitMain(g *Game) {
	b := g.boss
	b.st, b.stT, b.stDur, b.prot, b.shieldT = bsStun, 0, 9, 0, 0
	b.tw.fall, b.tw.rise = 0, 0
	g.p.pos = Vec{b.pos.X + 12, b.pos.Y}
	g.bossStab(g.p)
}

func twinFight(t *testing.T, two bool) *Game {
	g := sktFight(t, bossSki, two, 0)
	if g.boss.tw == nil {
		t.Fatal("the ski boss must be a pair")
	}
	g.boss.tw.fxT = 2.5 // (sktFight silences the booth: here it plays)
	return g
}

func twinRun(g *Game, secs float64) { bossStep(g, int(secs*60)) }

func TestTwinLifeAndTwoBars(t *testing.T) {
	g := twinFight(t, false)
	tw := g.boss.tw
	if tw.hp != [2]int{12, 12} || tw.fase != 1 || g.boss.hp != 12 || g.boss.maxHP != 12 {
		t.Errorf("one player: 12 blows each: %v hp %d", tw.hp, g.boss.hp)
	}
	g2 := twinFight(t, true)
	if g2.boss.tw.hp != [2]int{23, 23} {
		t.Errorf("two players: %v", g2.boss.tw.hp)
	}
	if tw.cs[0] == tw.cs[1] || tw.cs[0].Spec.Shirt == tw.cs[1].Spec.Shirt {
		t.Error("the twins must look different")
	}
}

func TestTwinTakeTurnsAndTheBoothPlays(t *testing.T) {
	g := twinFight(t, false)
	b := g.boss
	tw := b.tw
	g.bossBanner("", "", 0)
	// the one in the booth throws spotlights and lasers; every warning is visible first
	b.st, b.gap = bsMove, 99
	sawSpot, sawLaser := false, false
	for i := 0; i < 60*14 && !(sawSpot && sawLaser); i++ {
		bossStep(g, 1)
		b.immT = [2]float64{}
		for _, f := range tw.fx {
			if f.kind == 0 {
				sawSpot = true
				if f.t < twinSpotWarm && g.bossHits() != 0 {
					t.Fatal("hurt by a spotlight in its warning")
				}
			} else {
				sawLaser = true
			}
		}
		g.p.pos = Vec{300, 380}
		for k := range b.hits {
			b.hits[k] = 0
		}
	}
	if !sawSpot || !sawLaser {
		t.Fatalf("the booth must play spotlights and lasers: spot %v laser %v", sawSpot, sawLaser)
	}
	// a few blows make them swap: the other one comes down, with his own life
	tw.fx = nil
	for i := 0; i < twinSwapHits; i++ {
		twinHitMain(g)
		b.immT = [2]float64{}
	}
	twinRun(g, 2)
	if tw.act != 1 || tw.swaps != 1 || b.hp != 12 || tw.hp[0] != 12-twinSwapHits {
		t.Errorf("after %d blows: act %d swaps %d hp %d hps %v", twinSwapHits, tw.act, tw.swaps, b.hp, tw.hp)
	}
	if b.dj.cs != tw.cs[1] {
		t.Error("the DJ on the floor must look like the second one")
	}
}

func (g *Game) bossHits() int { return g.boss.hits[0] + g.boss.hits[1] }

func TestTwinPhaseOneEndsInFallThenPhaseTwo(t *testing.T) {
	g := twinFight(t, false)
	b := g.boss
	tw := b.tw
	// the one on the floor falls (0): the other comes, stays slumped
	tw.hp[0], b.hp = 1, 1
	twinHitMain(g)
	if !tw.down[0] || !tw.swapping {
		t.Fatalf("0 life in phase 1: he must leave for the booth slumped and his twin come: down %v swapping %v", tw.down, tw.swapping)
	}
	twinRun(g, 2)
	if tw.act != 1 || tw.fase != 1 {
		t.Fatalf("act %d fase %d", tw.act, tw.fase)
	}
	if len(tw.fx) != 0 && tw.down[0] == false {
		t.Error("a K.O. DJ plays nothing")
	}
	// the second one: both fall, the song stops
	tw.hp[1], b.hp = 1, 1
	twinHitMain(g)
	if tw.fall <= 0 || tw.fase != 1 {
		t.Fatalf("both down must start the fall: fall %v", tw.fall)
	}
	if b.vulnerable() || b.phase != bpFight {
		t.Error("nobody can be hit while they lie there")
	}
	twinRun(g, twinFallT+0.3)
	if tw.fase != 2 || b.ph != 2 || tw.hp != [2]int{6, 6} || tw.down != [2]bool{} {
		t.Fatalf("phase 2: fase %d ph %d hp %v down %v", tw.fase, b.ph, tw.hp, tw.down)
	}
	if b.songPhase != 2 {
		t.Errorf("the song of phase 2 must play: %d", b.songPhase)
	}
	twinRun(g, twinRiseT+0.2)
	if tw.rise > 0 || dist(tw.pt.pos, b.pos) < 1 {
		t.Error("the twin must be on the floor, not on top of the other")
	}
	// they never go back to the booth: nothing from the booth in phase 2
	twinRun(g, 8)
	if len(tw.fx) != 0 {
		t.Error("phase 2: the booth is empty")
	}
	g2 := twinFight(t, true)
	g2.twinJumpPhase2()
	if g2.boss.tw.hp != [2]int{12, 12} {
		t.Errorf("phase 2 with two players: %v", g2.boss.tw.hp)
	}
}

func TestTwinCombinedChargeHurtsAndCanBeHit(t *testing.T) {
	g := twinFight(t, false)
	b := g.boss
	tw := b.tw
	g.twinJumpPhase2()
	twinRun(g, twinRiseT+0.3)
	g.p.pos = Vec{b.pos.X + 160, b.pos.Y}
	tw.pt.pos = Vec{g.p.pos.X + 120, g.p.pos.Y}
	b.immT = [2]float64{}
	// the main one winds up: the twin charges with him (the combined attack)
	b.gap = 0
	tw.pt.st, tw.pt.gap = ptMove, 99
	_, ok := sktUntil(g, 300, func() bool { return b.st == bsWind })
	if !ok {
		t.Fatal("the main one never wound up")
	}
	bossStep(g, 3)
	if tw.pt.st != ptWind {
		t.Fatalf("the twin must wind up with him: state %d", tw.pt.st)
	}
	// warning: no harm; 1 s at least
	for i := 0; i < 60 && g.bossHits() == 0; i++ {
		g.p.pos = Vec{tw.pt.tgt.X, tw.pt.tgt.Y + 200}
		bossStep(g, 1)
	}
	if g.bossHits() != 0 || g.twinDashWarn() < 1 {
		t.Fatal("the charge warns first")
	}
	// the charge hurts whoever stays on the mark
	b.clearFx(true)
	b.st, b.gap = bsMove, 99
	tw.pt.st, tw.pt.stT = ptWind, 0
	tw.pt.pos = Vec{500, 330}
	g.p.pos = Vec{560, 330}
	tw.pt.tgt = g.p.pos
	b.immT = [2]float64{}
	twinRun(g, twinDashWarn+0.3+twinDashT)
	if b.hits[0] != 1 {
		t.Errorf("the charge must hurt: hits %d", b.hits[0])
	}
	// dizzy after it: a blow lands on him
	tw.pt.st, tw.pt.stT, tw.pt.prot = ptStun, 0, 0
	g.p.pos = Vec{tw.pt.pos.X + 12, tw.pt.pos.Y}
	if !g.bossStab(g.p) || tw.hp[1] != 5 {
		t.Errorf("a blow on the dizzy twin: hp %v", tw.hp)
	}
	// v1.9.213: he can be hit while he winds up too
	tw.pt.st, tw.pt.prot = ptWind, 0
	before := tw.hp[1]
	g.p.pos = Vec{tw.pt.pos.X + 12, tw.pt.pos.Y}
	g.bossStab(g.p)
	if tw.hp[1] != before-1 || tw.pt.st != ptWind {
		t.Errorf("a blow while the twin winds up: hp %d->%d st %d", before, tw.hp[1], tw.pt.st)
	}
}

func TestTwinWinWhenBothFallAndDefeatRestartsTheFight(t *testing.T) {
	g := twinFight(t, false)
	b := g.boss
	tw := b.tw
	g.twinJumpPhase2()
	twinRun(g, twinRiseT+0.3)
	// the twin falls first, the main one fights on alone
	tw.hp[1] = 1
	tw.pt.st, tw.pt.prot = ptStun, 0
	g.p.pos = Vec{tw.pt.pos.X + 12, tw.pt.pos.Y}
	g.bossStab(g.p)
	if !tw.down[1] || b.phase != bpFight {
		t.Fatalf("one down in phase 2 is not the end: down %v phase %d", tw.down, b.phase)
	}
	// not beaten yet: one still stands
	if g.mode != ModePlay {
		t.Fatal("the party goes on")
	}
	tw.hp[0], b.hp = 1, 1
	twinHitMain(g)
	if b.phase != bpDying {
		t.Fatalf("both down: he must fall, phase %d", b.phase)
	}
	bossStep(g, int(bossDieT*60)+5)
	if !b.won || g.mode != ModeLevelDone {
		t.Errorf("winning completes the party: won %v mode %d", b.won, g.mode)
	}
	// a defeat in phase 2: the fight restarts with ALL the life and in phase 1
	g2 := twinFight(t, false)
	g2.twinJumpPhase2()
	bossStep(g2, 5)
	bossKill(g2, g2.p)
	if g2.mode != ModeLose || g2.bossRun.defeats != 1 {
		t.Fatalf("mode %d defeats %d", g2.mode, g2.bossRun.defeats)
	}
	g2.bossRestartFight()
	n := g2.boss.tw
	if n == nil || n.fase != 1 || n.hp != [2]int{12, 12} || n.act != 0 || g2.boss.phase != bpJump {
		t.Errorf("the fight restarts: %+v", n)
	}
}

func TestTwinDrawsEveryStateAndBars(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		g := twinFight(t, false)
		img := newTestImage()
		g.boss.tw.fxT = 0
		twinRun(g, 4)
		twinDraw(g, img)
		g.twinSwap()
		twinRun(g, 1)
		twinDraw(g, img)
		g.twinJumpPhase2()
		twinRun(g, 0.5)
		twinDraw(g, img)
		g.boss.tw.pt.st, g.boss.tw.pt.tgt = ptWind, Vec{300, 300}
		twinDraw(g, img)
		_ = math.Pi
	}
	uiLang = "es"
}

func twinDraw(g *Game, img *ebiten.Image) {
	g.drawBossFloor(img)
	for _, it := range g.bossItems(img, nil) {
		it.fn()
	}
	g.drawBossUI(img)
}
