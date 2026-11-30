package game

import (
	"fmt"
	"os"
	"testing"
	"time"
)

// royLoad: the royale party loaded the normal way (1 or 2 players), the card skipped, n people.
func royLoad(t *testing.T, two bool, n int, seed int64) *Game {
	t.Helper()
	peLoadSeed = seed
	t.Cleanup(func() { peLoadSeed = 0 })
	g := peLoad(t, royaleIdx, two)
	if n != royaleCount {
		g.royaleSetupN(n)
	}
	if g.royale == nil {
		t.Fatal("the royale was not armed")
	}
	g.royale.introT = 0
	g.mode = ModePlay
	return g
}

func royRun(g *Game, secs float64) {
	for f := 0; f < int(secs*60); f++ {
		g.time += 0 // updatePlay advances it
		g.updatePlay(1.0 / 60)
		if g.mode != ModePlay {
			return
		}
	}
}

func TestRoyaleStartsWithTheCrowd(t *testing.T) {
	g := royLoad(t, false, royaleCount, 1)
	if len(g.guests) != royaleCount || g.royale.alive != royaleCount {
		t.Fatalf("guests %d alive %d, want %d", len(g.guests), g.royale.alive, royaleCount)
	}
	if g.royale.hp[0] != royHearts {
		t.Fatalf("hearts %d", g.royale.hp[0])
	}
	if len(g.guards) != 0 || len(g.cops) != 0 {
		t.Fatalf("guards %d cops %d: no police in a royale", len(g.guards), len(g.cops))
	}
	for _, gu := range g.guests {
		if g.lvl.SolidP(gu.pos.X, gu.pos.Y) {
			t.Fatalf("a guest starts inside a solid at %v", gu.pos)
		}
	}
}

// Nobody stays stuck: over a minute, walking guests far from their target that did not move for 2 s are a tiny fraction.
func TestRoyaleNobodyStuck(t *testing.T) {
	for _, seed := range []int64{1, 2, 3} {
		g := royLoad(t, false, royaleCount, seed)
		g.god = true
		type snap struct{ pos Vec }
		last := map[*Guest]Vec{}
		stuck, samples := 0, 0
		for w := 0; w < 12; w++ {
			royRun(g, 2)
			for _, gu := range g.guests {
				m := gu.roy
				if gu.out() || m == nil {
					continue
				}
				if p, ok := last[gu]; ok && m.st == 0 && m.stun <= 0 && m.wander <= 0 && g.royale.t-m.busyAt >= 2 {
					samples++
					if dist(p, gu.pos) < 2 && m.tgt != nil && !m.tgt.gu.out() && dist(gu.pos, m.tgt.gu.pos) > royReach+12 {
						stuck++
						t.Logf("stuck at %v tgt at %v solidNear %v busy %.1f", gu.pos, m.tgt.gu.pos, g.lvl.SolidP(gu.pos.X+6, gu.pos.Y) || g.lvl.SolidP(gu.pos.X-6, gu.pos.Y) || g.lvl.SolidP(gu.pos.X, gu.pos.Y+6) || g.lvl.SolidP(gu.pos.X, gu.pos.Y-6), g.royale.t-m.busyAt)
					}
				}
				last[gu] = gu.pos
			}
		}
		if samples > 0 && float64(stuck) > 0.02*float64(samples) {
			t.Fatalf("seed %d: %d of %d samples stuck for 2 s", seed, stuck, samples)
		}
	}
}

// They fight each other: after 30 s many have fallen without the player doing anything.
func TestRoyaleGuestsFightEachOther(t *testing.T) {
	g := royLoad(t, false, royaleCount, 4)
	g.god = true
	royRun(g, 30)
	if g.royale.alive > royaleCount-40 {
		t.Fatalf("only %d fell in 30 s", royaleCount-g.royale.alive)
	}
	if g.royale.alive < 1 {
		t.Fatalf("all fell")
	}
}

// 1P: the last one standing wins (small crowd, immune player, accelerated by the count).
func TestRoyaleWin1P(t *testing.T) {
	g := royLoad(t, false, 24, 5)
	g.god = true
	for f := 0; f < 60*240 && g.mode == ModePlay; f++ {
		if f%180 == 90 { // the player's blows: the nearest guest within reach falls
			for _, gu := range g.guests {
				if !gu.out() && dist(gu.pos, g.p.pos) < 400 {
					g.killGuest(gu, true)
					break
				}
			}
		}
		g.updatePlay(1.0 / 60)
	}
	if g.royale.alive != 0 {
		t.Fatalf("%d still alive after 240 s", g.royale.alive)
	}
	if g.mode == ModePlay && !g.slow.active {
		t.Fatalf("nobody left but the party did not end")
	}
}

// A blow of the player kills the guest it lands on, lightly.
func TestRoyalePlayerKills(t *testing.T) {
	g := royLoad(t, false, 20, 6)
	gu := g.guests[0]
	g.killGuest(gu, true)
	if !gu.dead || g.royale.alive != 19 || g.kills != 1 {
		t.Fatalf("dead %v alive %d kills %d", gu.dead, g.royale.alive, g.kills)
	}
}

// A guest's blow takes one heart, the third kills; immunity stops two in a row.
func TestRoyaleHearts(t *testing.T) {
	g := royLoad(t, false, 20, 7)
	p := g.p
	g.royaleHit(p, Vec{p.pos.X + 10, p.pos.Y})
	g.royaleHit(p, Vec{p.pos.X + 10, p.pos.Y})
	if g.royale.hp[0] != royHearts-1 {
		t.Fatalf("hearts %d after two blows in a row", g.royale.hp[0])
	}
	for k := 0; k < royHearts-1; k++ {
		g.royale.imm[0] = 0
		g.royaleHit(p, Vec{p.pos.X + 10, p.pos.Y})
	}
	if !p.dead {
		t.Fatalf("player alive with %d hearts", g.royale.hp[0])
	}
}

func duelGame(t *testing.T) *Game {
	g := royLoad(t, true, 0, 8)
	g.god = false
	g.royaleTick(1.0 / 60)
	if !g.royale.duel.on {
		t.Fatal("the duel did not start with only the two players left")
	}
	return g
}

// The duel only starts when the last two alive are both players.
func TestRoyaleDuelOnlyWithTwoPlayersLast(t *testing.T) {
	g := royLoad(t, true, 5, 9)
	g.royaleTick(1.0 / 60)
	if g.royale.duel.on {
		t.Fatal("duel with guests alive")
	}
	g1 := royLoad(t, false, 0, 9)
	g1.royaleTick(1.0 / 60)
	if g1.royale.duel.on {
		t.Fatal("duel with one player")
	}
	g2 := royLoad(t, true, 0, 9)
	g2.p2.dead = true
	g2.royaleTick(1.0 / 60)
	if g2.royale.duel.on {
		t.Fatal("duel with a dead player")
	}
}

func TestRoyaleDuelRoundCardsThenFight(t *testing.T) {
	g := duelGame(t)
	d := &g.royale.duel
	if d.phase != 1 || dist(g.p.pos, g.p2.pos) < 300 {
		t.Fatalf("phase %d, apart %.0f px", d.phase, dist(g.p.pos, g.p2.pos))
	}
	t0 := 0.0
	for d.phase < 3 {
		g.royaleDuelTick(1.0 / 60)
		t0 += 1.0 / 60
		if t0 > 3 {
			t.Fatal("stuck on the cards")
		}
	}
	if t0 < 1.4 || t0 > 1.7 {
		t.Fatalf("pause %.2f s, want ~1.5", t0)
	}
}

// One blow = one heart and a fixed throw; the cooldown stops a second one at once.
func TestRoyaleDuelBlowKnocksBackOnce(t *testing.T) {
	g := duelGame(t)
	d := &g.royale.duel
	d.phase = 3
	g.p.pos, g.p2.pos = Vec{400, 300}, Vec{420, 300}
	g.p.dir = DirRight
	before := g.p2.pos
	g.p.cooldown, g.p.knockT, g.p.stunT = 0, 0, 0
	g.stab()
	if g.royale.hp[1] != royHearts-1 {
		t.Fatalf("hearts of the hit one %d", g.royale.hp[1])
	}
	moved := dist(before, g.p2.pos)
	if moved < royKnock-8 || moved > royKnock+1 {
		t.Fatalf("thrown %.1f px, want about %.0f", moved, royKnock)
	}
	if g.p2.knockT <= 0 {
		t.Fatal("no stun")
	}
	// he is thrown out of reach: a second blow (cooldown) does nothing; and even stuck to him, the immunity holds
	g.p.pos = Vec{g.p2.pos.X - 10, g.p2.pos.Y}
	g.stab()
	g.p.cooldown = 0
	g.stab()
	if g.royale.hp[1] != royHearts-1 {
		t.Fatalf("a chain of blows took %d hearts", royHearts-g.royale.hp[1])
	}
	if g.royale.hp[0] != royHearts {
		t.Fatal("the attacker lost a heart")
	}
}

// Taking the five hearts ends the round, two rounds end the match and the party.
func TestRoyaleDuelMatch(t *testing.T) {
	g := duelGame(t)
	d := &g.royale.duel
	for round := 1; round <= 2; round++ {
		d.phase = 3
		g.royale.hp[1] = 0
		for f := 0; f < 60*4 && g.mode == ModePlay && d.phase != 5; f++ {
			g.royaleDuelTick(1.0 / 60)
			if d.phase == 3 {
				break
			}
		}
		for f := 0; f < 60*4 && d.phase == 4; f++ {
			g.royaleDuelTick(1.0 / 60)
		}
		if round == 1 && (d.wins[0] != 1 || d.round != 2 || g.royale.hp[1] != royHearts) {
			t.Fatalf("after round 1: wins %v round %d hearts %d", d.wins, d.round, g.royale.hp[1])
		}
	}
	if d.winner != 0 || d.wins[0] != 2 {
		t.Fatalf("winner %d wins %v", d.winner, d.wins)
	}
}

// Real numbers: ms per frame of the logic (Update) with 600, 400 and 300 people (the drawing is measured with -gamebench).
func TestRoyaleBenchUpdate(t *testing.T) {
	if testing.Short() {
		t.Skip("bench")
	}
	for _, n := range []int{600, 400, 300} {
		g := royLoad(t, false, n, 11)
		g.god = true
		for i := range g.royale.mems {
			g.royale.mems[i].hp = 1 << 30 // nobody falls: the worst case, all of them fighting all the time
		}
		royRun(g, 2) // warm up
		const frames = 600
		t0 := time.Now()
		for f := 0; f < frames; f++ {
			g.updatePlay(1.0 / 60)
		}
		el := time.Since(t0)
		line := fmt.Sprintf("royale update %d people: %.3f ms/frame (alive at the end %d)", n, float64(el.Microseconds())/1000/frames, g.royale.alive)
		t.Log(line)
		if f := os.Getenv("ROYALE_BENCH_OUT"); f != "" {
			if fh, err := os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				fmt.Fprintln(fh, line)
				fh.Close()
			}
		}
	}
}

// How long the party lasts when the player does nothing but survive: logged (the bulk falls, the tail takes its time).
func TestRoyaleLength(t *testing.T) {
	g := royLoad(t, false, royaleCount, 12)
	g.god = true
	royTestNoTargets = true // the player is not a target: only the guests among themselves
	defer func() { royTestNoTargets = false }()
	marks := map[int]float64{}
	for f := 0; f < 60*600 && g.royale.alive > 3; f++ {
		g.updatePlay(1.0 / 60)
		for _, k := range []int{200, 100, 50, 20, 10} {
			if _, ok := marks[k]; !ok && g.royale.alive <= k {
				marks[k] = g.time
			}
		}
	}
	t.Logf("royale length: <=200 at %.0fs, <=100 at %.0fs, <=50 at %.0fs, <=20 at %.0fs, <=10 at %.0fs, alive %d at %.0fs", marks[200], marks[100], marks[50], marks[20], marks[10], g.royale.alive, g.time)
}

// v1.9.206: the "QUEDAN n" counter and the rounds box of the duel sit UNDER the big title and its small line (>= 16 px)
// while the title is up, and never go above their usual place after it; 1 and 2 players.
func TestRoyaleTopBoxesClearOfTitle(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := royLoad(t, two, 20, 3)
		g.titleT = 3
		bottom := g.levelTitleBottom()
		for _, min := range []float64{16, 112} {
			if y := g.royaleTopY(min); y < bottom+16 {
				t.Errorf("two=%v min %.0f: the box at y=%.0f is closer than 16 px to the title (bottom %.0f)", two, min, y, bottom)
			}
		}
		g.titleT = 0
		if y := g.royaleTopY(16); y != 16 {
			t.Errorf("two=%v: after the title the counter is at %.0f, want 16", two, y)
		}
	}
}
