package game

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- v1.9.208: the end of WALLY with the slow motion on, the crowd, the tired knife, no killers, the faces ----------------

// The bug of 2026-11-30: the odd one dies, the slow motion begins, ends and the party went on for ever (slowTick only knew "no
// guest alive" and the maze). With the slow motion ON (the tests run with it off), 1 and 2 players, the four details, the first
// player and the second as killer, and again after a restart.
func TestWallyOddDeathEndsPartyWithSlowmo(t *testing.T) {
	slowOn(t)
	for _, two := range []bool{false, true} {
		for kind := 1; kind <= wallyKinds; kind++ {
			for killer := 0; killer < 2; killer++ {
				if killer == 1 && !two {
					continue
				}
				g := wallyGame(t, two, int64(10+kind), kind)
				for round := 0; round < 2; round++ { // round 1: after a restart (the same party loaded again)
					if round == 1 {
						g.loadLevel(wallyIdx)
						g.lvl.graded = true
						g.mode = ModePlay
						if !g.wallyOn() || g.slow.fired {
							t.Fatalf("restart: wally=%v slow=%+v", g.wallyOn(), g.slow)
						}
					}
					s := g.bonus
					if g.aliveCount() < 20 {
						t.Fatalf("only %d alive: the test would pass for the wrong reason", g.aliveCount())
					}
					wallyStabOdd(g, killer)
					if !s.odd.dead {
						p := g.players()[killer]
						t.Fatalf("two=%v kind=%d killer=%d round=%d: the odd one did not die (odd %v state %d, player %v hidden %v carrying %v cool %v stabT %v, animals %d cops %d, tired %v)", two, kind, killer, round, s.odd.pos, s.odd.state, p.pos, p.hidden, p.carrying != nil, p.cooldown, p.stabT, len(g.animals), len(g.cops), s.tired)
					}
					if !g.slow.active {
						t.Fatalf("the slow motion did not start")
					}
					for f := 0; f < 200 && g.mode == ModePlay; f++ {
						g.slowTick()
					}
					if g.mode == ModePlay {
						t.Fatalf("two=%v kind=%d killer=%d round=%d: the odd one is dead, %d alive and the party goes on", two, kind, killer, round, g.aliveCount())
					}
				}
			}
		}
	}
}

// Dying first and restarting must not leave the party unwinnable.
func TestWallyWinAfterDeathAndRestart(t *testing.T) {
	slowOn(t)
	g := wallyGame(t, false, 77, 2)
	g.die("test")
	g.loadLevel(wallyIdx)
	g.lvl.graded = true
	g.mode = ModePlay
	wallyStabOdd(g, 0)
	for f := 0; f < 200 && g.mode == ModePlay; f++ {
		g.slowTick()
	}
	if g.mode == ModePlay {
		t.Fatal("not won after a death and a restart")
	}
}

// The other bonus parties end with the slow motion on too: the maze with its DJ, the royale with the last one, ALL AGAINST YOU
// with the last guest.
func TestOtherBonusPartiesEndWithSlowmo(t *testing.T) {
	slowOn(t)
	g := bonusGame(t, huntedIdx, false)
	for _, gu := range g.guests {
		if !gu.out() && gu.py == nil {
			gu.dead = true
		}
	}
	g.checkDone()
	for f := 0; f < 200 && g.mode == ModePlay; f++ {
		g.slowTick()
	}
	if g.mode == ModePlay {
		t.Error("ALL AGAINST YOU did not end")
	}
	m := bonusGame(t, mazeIdx, false)
	if !m.mazeOn() || m.maze.dj == nil {
		t.Skip("no maze DJ in this load")
	}
	m.maze.dj.dead = true
	m.mazeCheckDone()
	for f := 0; f < 200 && m.mode == ModePlay; f++ {
		m.slowTick()
	}
	if m.mode == ModePlay {
		t.Error("the maze did not end")
	}
}

func wallyMinDist(g *Game) float64 {
	min := 1e9
	for i, a := range g.guests {
		for _, b := range g.guests[i+1:] {
			if a.out() || b.out() || a.perf != "" || b.perf != "" {
				continue
			}
			min = math.Min(min, dist(a.pos, b.pos))
		}
	}
	return min
}

// +30 guests, well apart, and they stay apart while they move.
func TestWallyCrowdBiggerAndSeparated(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := wallyGame(t, two, 5, 1)
		n := 0
		for _, gu := range g.guests {
			if gu.perf == "" && gu.py == nil {
				n++
			}
		}
		if n < 70 || n > wallyCrowdMax(two) {
			t.Errorf("two=%v: %d guests (want 70..%d)", two, n, wallyCrowdMax(two))
		}
		if g.total != len(g.guests)+len(g.guards)-g.vipStaffN() {
			t.Errorf("two=%v: total %d does not match the crowd", two, g.total)
		}
		if d := wallyMinDist(g); d < 15 {
			t.Errorf("two=%v: two guests start %.1f px apart", two, d)
		}
		g.titleT = 0
		g.bonus.introT = 0
		close := 0
		for f := 0; f < 60*30; f++ {
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				t.Fatalf("the party ended at frame %d", f)
			}
		}
		for i, a := range g.guests {
			for _, b := range g.guests[i+1:] {
				if !a.out() && !b.out() && a.perf == "" && b.perf == "" && dist(a.pos, b.pos) < 6 {
					close++
				}
			}
		}
		if close > 2 { // (two walkers may cross each other for a moment; a pile is what must not happen)
			t.Errorf("two=%v: %d pairs of guests piled up (< 6 px) after 30 s; min %.1f", two, close, wallyMinDist(g))
		}
		if g.guestLive() < n-2 {
			t.Errorf("two=%v: the crowd shrank from %d to %d on its own (enforceGuestCap?)", two, n, g.guestLive())
		}
	}
}

// The share of guests who face down: about 70 %, never all, the odd one in the same list; stable after they move.
func TestWallyFacesMostlyDown(t *testing.T) {
	// The guests walk with the shared dice, so one party gives only ~20 standing guests (a share of 0.48 is just bad luck):
	// the rule is measured on several parties pooled (and also sampled every 5 s), never on the threshold of one of them.
	const parties = 8
	stillShare := func(g *Game) (down, n int) {
		for _, gu := range g.guests {
			if gu.out() || gu.perf != "" || gu.moving || !wallyStillState(gu.state) {
				continue
			}
			n++
			if gu.dir == DirDown {
				down++
			}
		}
		return
	}
	pd, pn := 0, 0
	for i := 0; i < parties; i++ {
		g := wallyGame(t, false, int64(9+i), 3)
		g.bonus.introT = 0
		all, nAll := 0, 0
		for _, gu := range g.guests {
			if gu.out() || gu.perf != "" {
				continue
			}
			nAll++
			if gu.dir == DirDown {
				all++
			}
		}
		if f := float64(all) / float64(maxI(nAll, 1)); f < 0.65 || f > 0.75 || nAll < 70 {
			t.Errorf("party %d at the start: %.2f face down of %d", i, f, nAll)
		}
		for f := 0; f < 60*20; f++ {
			g.updatePlay(1.0 / 60)
			if f%300 == 299 { // every 5 s
				d, n := stillShare(g)
				pd, pn = pd+d, pn+n
			}
		}
		if i == 0 {
			// stable: two consecutive frames give the same directions
			before := map[*Guest]Dir{}
			for _, gu := range g.guests {
				if !gu.moving && wallyStillState(gu.state) {
					before[gu] = gu.dir
				}
			}
			g.updatePlay(1.0 / 60)
			flick := 0
			for gu, d := range before {
				if !gu.moving && wallyStillState(gu.state) && gu.dir != d {
					flick++
				}
			}
			if flick > 2 {
				t.Errorf("%d guests changed direction in one frame", flick)
			}
		}
	}
	f := float64(pd) / float64(maxI(pn, 1))
	t.Logf("pooled: %.3f face down of %d standing samples", f, pn)
	if pn < 200 || f < 0.6 || f > 0.93 || f == 1 {
		t.Errorf("after moving: %.2f face down of %d standing samples", f, pn)
	}
}

// The tired knife: five blows exhaust, the fifth still lands, the sixth is refused, three seconds later it works again; each
// player has his own bar.
func TestWallyKnifeGetsTired(t *testing.T) {
	g := wallyGame(t, true, 21, 1)
	g.bonus.introT = 0
	s := g.bonus
	swing := func(pl int) bool {
		p := g.players()[pl]
		p.cooldown, p.hidden, p.knockT, p.stunT, p.stabT = 0, false, 0, 0, 0
		g.asPlayer(pl, func() { g.stab() })
		return p.stabT > 0
	}
	// away from everybody: the swings hit the air
	for _, pl := range g.players() {
		pl.pos = Vec{0, 0}
	}
	n := int(math.Round(1 / wallyFatHit))
	for i := 0; i < n; i++ {
		if !swing(0) {
			t.Fatalf("blow %d was refused before the bar was full", i+1)
		}
	}
	if s.tired[0] <= 0 {
		t.Fatal("not exhausted after a full bar")
	}
	if swing(0) {
		t.Error("an exhausted knife swung")
	}
	if !swing(1) {
		t.Error("the second player is tired too: the bars must be separate")
	}
	g.wallyFatigueTick(wallyTiredSecs / 2)
	if swing(0) || s.fat[0] > 0.55 || s.fat[0] < 0.45 {
		t.Errorf("half way: fat %.2f", s.fat[0])
	}
	g.wallyFatigueTick(wallyTiredSecs/2 + 0.01)
	if !swing(0) {
		t.Error("recovered but refused")
	}
	// a calm pace never tires
	g2 := wallyGame(t, false, 22, 1)
	g2.bonus.introT = 0
	g2.p.pos = Vec{0, 0}
	for i := 0; i < 40; i++ {
		g2.p.cooldown, g2.p.stabT = 0, 0
		g2.stab()
		if g2.p.stabT <= 0 {
			t.Fatalf("a calm pace was refused at blow %d", i)
		}
		for k := 0; k < 66; k++ { // 1.1 s
			g2.wallyFatigueTick(1.0 / 60)
		}
	}
}

// The blow that fills the bar can be the one that kills the odd one: it is never lost.
func TestWallyLastBlowStillKillsOdd(t *testing.T) {
	g := wallyGame(t, false, 33, 4)
	g.bonus.introT = 0
	g.bonus.fat[0] = 1 - wallyFatHit
	wallyStabOdd(g, 0)
	if !g.bonus.odd.dead {
		t.Error("the blow that exhausts did not kill the odd one")
	}
}

// Draw: the bars in both languages, one and two players, inside the screen with 16 px of margin and apart.
func TestWallyFatigueBarsLayout(t *testing.T) {
	for _, two := range []bool{false, true} {
		for _, lang := range []string{"es", "en"} {
			g := wallyGame(t, two, 4, 2)
			g.bonus.introT = 0
			setLang(t, lang)
			g.bonus.fat[0], g.bonus.tired[0] = 1, 2
			img := ebiten.NewImage(screenW, screenH)
			g.wallyFatDraw(img)
			var prev *Rect
			for i := range g.players() {
				_, lh := g.bubbleFor(wallyFatLabel(g, i, true), pxScale(1), 0, 0, true)
				r := wallyFatRect(i, lh)
				if r.X < 16 || r.Y < 16 || r.X+r.W > screenW-16 || r.Y+r.H > screenH-16 {
					t.Errorf("bar %d out of the margins: %+v", i, r)
				}
				if w, _ := g.bubbleFor(wallyFatLabel(g, i, true), pxScale(1), 0, 0, true); w+2*wallyBarPad > r.W {
					t.Errorf("label %q does not fit (%v in %v)", wallyFatLabel(g, i, true), w, r.W)
				}
				if prev != nil && prev.Y-(r.Y+r.H) < 12 {
					t.Errorf("bars too close")
				}
				rr := r
				prev = &rr
			}
		}
	}
}

// No special killer in the special parties, even with -killer / -killers / fast events.
func TestNoSlashersInSpecialParties(t *testing.T) {
	dk, fe, dks := dbgKiller, fastEv, dbgKillers
	t.Cleanup(func() { dbgKiller, fastEv, dbgKillers = dk, fe, dks })
	dbgKiller, fastEv, dbgKillers = true, true, 3
	for _, idx := range []int{wallyIdx, royaleIdx, huntedIdx, mazeIdx, hellLevelIndex} {
		g := bonusGame(t, idx, false)
		if g.spawnSlasher() {
			t.Errorf("level %d: spawnSlasher worked", idx)
		}
		for f := 0; f < 60*30; f++ {
			g.time += 1.0 / 60
			g.updateSlashers(1.0 / 60)
		}
		if g.slasher != nil || g.kp.spawned != 0 || g.killerActive() != 0 || len(g.veh) != 0 {
			t.Errorf("level %d: a killer came (spawned %d, vehicles %d)", idx, g.kp.spawned, len(g.veh))
		}
		g.powerKiller()
		if g.slasher != nil {
			t.Errorf("level %d: the shop power sent a killer", idx)
		}
	}
	// control: an ordinary party still gets one with the same flags
	g := bonusGame(t, 0, false)
	for f := 0; f < 60*30 && g.slasher == nil; f++ {
		g.time += 1.0 / 60
		g.updateSlashers(1.0 / 60)
	}
	if g.slasher == nil && g.kp.spawned == 0 {
		t.Error("control: the killer never comes in an ordinary party with -killer (the test proves nothing)")
	}
}
