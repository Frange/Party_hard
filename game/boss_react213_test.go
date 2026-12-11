package game

import "testing"

// v1.9.213: the DJs can be hit all the time and react every 2-3 blows (boss_react.go).

func reactFight(t *testing.T, two bool) *Game {
	t.Helper()
	g := bossCampaignGame(t, two)
	g.bossKillCrowd()
	bossStep(g, 2)
	bossFightNow(g, 0)
	g.boss.cuts = nil
	g.boss.hp, g.boss.maxHP = 9999, 9999
	return g
}

// reactOnce: blows (without the armour of the moment) until he reacts; returns how many it took.
func reactOnce(t *testing.T, g *Game) int {
	t.Helper()
	b := g.boss
	b.st, b.stT, b.stDur, b.shieldT, b.taken = bsStun, 0, 9, 0, 0
	need := b.need
	for i := 0; i < need; i++ {
		b.prot = 0
		if !bossHitNow(g) {
			t.Fatalf("blow %d of %d did not land (st %d)", i+1, need, b.st)
		}
	}
	return need
}

func TestBossReactsEveryFewBlowsNeverTwoTeleports(t *testing.T) {
	g := reactFight(t, false)
	b := g.boss
	last, needs := rkNone, map[int]int{}
	for i := 0; i < 200; i++ {
		n := reactOnce(t, g)
		needs[n]++
		k := b.lastKind
		if k == rkNone || (b.st != bsTele && b.st != bsFlee && b.shieldT <= 0) {
			t.Fatalf("reaction %d: he did nothing (kind %d st %d)", i, k, b.st)
		}
		if k == rkTele && last == rkTele {
			t.Fatalf("reaction %d: two teleports in a row", i)
		}
		last = k
		to := b.fleeTo
		if k == rkTele {
			to = b.tpTo
		}
		if k == rkTele || k == rkRun || k == rkShove {
			if to.Y < bossMinY-0.5 || !g.lvl.Free(to) || bossCorner(b.def.arena, to) && to != b.pos {
				t.Errorf("reaction %d: bad place %v", i, to)
			}
		}
		b.clearFx(true)
		b.st, b.shieldT = bsMove, 0
		b.pos, g.p.pos = b.def.land, Vec{b.def.land.X + 100, b.def.land.Y}
	}
	if needs[1] != 0 || needs[2] == 0 || needs[3] == 0 || len(needs) != 2 {
		t.Errorf("blows per reaction: %v", needs)
	}
	for k := rkTele; k <= rkShield; k++ {
		if b.reacts[k] == 0 {
			t.Errorf("kind %d never happened: %v", k, b.reacts)
		}
	}
	if b.reacts[rkShield]*4 > 200 {
		t.Errorf("the shield is too frequent: %v", b.reacts)
	}
}

func TestBossShoveInAnAttackNoDamageThenLeaves(t *testing.T) {
	g := reactFight(t, false)
	b := g.boss
	b.pos = b.def.land
	g.bossStartAttack(baDiscs)
	need := b.need
	for i := 0; i < need; i++ {
		b.prot = 0
		if !bossHitNow(g) {
			t.Fatal("a blow during the warning must land")
		}
	}
	if !b.owe || b.st != bsWind || b.prot <= 0 || len(b.pushes) != 1 {
		t.Fatalf("he must shove and carry on: owe %v st %d prot %.1f pushes %d", b.owe, b.st, b.prot, len(b.pushes))
	}
	d0 := dist(g.p.pos, b.pos)
	bossStep(g, 20)
	if g.bossHits() != 0 || dist(g.p.pos, b.pos) < d0+35 {
		t.Errorf("the shove moves without hurting: hits %d dist %.0f->%.0f", g.bossHits(), d0, dist(g.p.pos, b.pos))
	}
	for i := 0; i < 60*12 && b.owe; i++ {
		b.immT = [2]float64{1, 1}
		bossStep(g, 1)
	}
	if b.owe || (b.st != bsFlee && b.st != bsTele && b.shieldT <= 0) {
		t.Errorf("after the attack he must leave: owe %v st %d", b.owe, b.st)
	}
}

func TestBossShieldAndArmourMoment(t *testing.T) {
	g := reactFight(t, false)
	b := g.boss
	b.st, b.stT, b.stDur = bsStun, 0, 9
	hp := b.hp
	bossHitNow(g)
	if b.hp != hp-1 || b.prot <= 0 {
		t.Fatalf("the first blow lands and arms him a moment: hp %d prot %.2f", b.hp, b.prot)
	}
	if bossHitNow(g); b.hp != hp-1 || b.armor <= 0 {
		t.Errorf("a blow inside that moment only sparks")
	}
	b.prot, b.shieldT = 0, bossShieldT
	if b.vulnerable() || bossShieldT > 1.5 {
		t.Errorf("the dome stops blows and is short (%.1f s)", bossShieldT)
	}
	bossStep(g, int(bossShieldT*60)+3)
	if !b.vulnerable() {
		t.Error("the dome ends")
	}
}

func TestBossTeleportMarkAndBack(t *testing.T) {
	g := reactFight(t, false)
	b := g.boss
	g.bossStartTele()
	to := b.tpTo
	if bossHitNow(g) {
		t.Error("nobody to hit while he is smoke")
	}
	bossStep(g, int(bossTeleDis*60)+2)
	markT := 0.0
	for b.teleHidden() {
		bossStep(g, 1)
		markT += 1.0 / 60
	}
	bossStep(g, 20)
	if markT < 0.5 || b.st != bsMove || dist(b.pos, to) > 40 {
		t.Errorf("mark %.2f s, st %d, pos %v want %v", markT, b.st, b.pos, to)
	}
}

func TestTwinPartnerReactsWithoutTeleport(t *testing.T) {
	g := twinFight(t, false)
	b := g.boss
	tw := b.tw
	g.twinJumpPhase2()
	twinRun(g, twinRiseT+0.3)
	tw.hp[1], tw.max[1] = 50, 50
	pt := &tw.pt
	pt.st, pt.gap = ptMove, 99
	pt.pos = Vec{300, 380}
	g.p.pos = Vec{312, 380}
	for i := 0; i < bossNeedMin; i++ {
		pt.prot = 0
		g.bossStab(g.p)
	}
	if pt.st != ptFlee || len(b.pushes) == 0 || tw.hp[1] != 48 {
		t.Fatalf("the twin must shove and run: st %d pushes %d hp %v", pt.st, len(b.pushes), tw.hp)
	}
	from := pt.pos
	b.immT = [2]float64{9, 9}
	for i := 0; i < 130; i++ {
		b.gap = 99
		bossStep(g, 1)
	}
	if pt.st == ptFlee || dist(from, pt.pos) < 40 || pt.pos.Y < bossMinY-0.5 {
		t.Errorf("he ran to another place: st %d %v->%v", pt.st, from, pt.pos)
	}
}
