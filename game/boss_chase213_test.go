package game

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"testing"
)

// v1.9.213: a bot that chases the DJ and stabs him with the real knife (stab()), used to calibrate the life of the bosses.
// "bold" never leaves him; "careful" steps back while an attack is going on (that is the time a player spends dodging).
// The blows of the boss never land on the bot (permanent immunity): what is measured is how long it takes to bring him down.

type chaseRun struct {
	secs        float64
	blows       int
	teles, atks int
	won         bool
}

type chaseBot struct {
	path [2][]Vec
	rep  [2]float64
}

func (c *chaseBot) step(g *Game, i int, pl *Player, careful bool, dt float64) {
	b := g.boss
	if pl.cooldown > 0 {
		pl.cooldown -= dt
	}
	if pl.knockT > 0 {
		pl.knockT -= dt
		return
	}
	target := b.pos
	if tw := b.tw; tw != nil && tw.fase == 2 && !tw.down[tw.other()] && (tw.down[tw.act] || dist(pl.pos, tw.pt.pos) < dist(pl.pos, b.pos)) {
		target = tw.pt.pos
	}
	away := careful && b.st == bsAct
	goal := target
	if away {
		if dist(pl.pos, target) >= 90 {
			return
		}
		a := b.def.arena.Grow(-30)
		d := math.Max(1, dist(pl.pos, target))
		goal = Vec{clampF(pl.pos.X+(pl.pos.X-target.X)/d*60, a.X, a.X+a.W), clampF(pl.pos.Y+(pl.pos.Y-target.Y)/d*60, a.Y, a.Y+a.H)}
		if dist(goal, target) < 60 { // cornered: round him
			goal = Vec{clampF(a.X+a.W/2, a.X, a.X+a.W), clampF(a.Y+a.H/2, a.Y, a.Y+a.H)}
		}
	}
	c.rep[i] -= dt
	if c.rep[i] <= 0 || len(c.path[i]) == 0 {
		c.rep[i] = 0.3
		c.path[i] = g.lvl.Path(pl.pos, goal)
	}
	if away || dist(pl.pos, target) > 20 {
		follow(&pl.pos, new(Dir), &c.path[i], 46, dt)
	}
	if !away && dist(pl.pos, target) < bossHitR-4 {
		g.p = pl
		g.stab()
	}
}

func chaseFight(t *testing.T, d *bossDef, two, careful bool, seed int64) chaseRun {
	t.Helper()
	g := bossGame(t, two, 0)
	g.bossBegin(d.id, 0)
	g.loadLevel(d.levelIdx())
	g.lvl.graded = true
	g.mode = ModePlay
	b := g.boss
	b.rng = rand.New(rand.NewSource(seed))
	g.bossKillCrowd()
	const dt = 1.0 / 60
	for i := 0; i < 600 && b.phase != bpFight; i++ {
		g.time += dt
		g.updateBoss(dt)
	}
	if b.phase != bpFight {
		t.Fatalf("%s: the fight did not start", d.id)
	}
	var r chaseRun
	bot := &chaseBot{}
	p1 := g.p
	players := g.players()
	last := b.st
	for f := 0; f < 60*900; f++ {
		b.immT = [2]float64{9, 9}
		for i, pl := range players {
			bot.step(g, i, pl, careful, dt)
		}
		g.p = p1
		g.time += dt
		g.updateBoss(dt)
		if b.st == bsWind && last != bsWind {
			r.atks++
		}
		last = b.st
		r.secs += dt
		if b.phase != bpFight {
			r.won = true
			break
		}
		if g.mode != ModePlay {
			break
		}
	}
	r.blows, r.teles = b.hitsDone, b.teleN
	return r
}

// chaseAvg: the mean over the seeds.
func chaseAvg(t *testing.T, d *bossDef, two, careful bool, seeds int) (secs, blows, teles, atks float64, wins int) {
	for s := 0; s < seeds; s++ {
		r := chaseFight(t, d, two, careful, int64(100+s*37))
		secs += r.secs
		blows += float64(r.blows)
		teles += float64(r.teles)
		atks += float64(r.atks)
		if r.won {
			wins++
		}
	}
	n := float64(seeds)
	return secs / n, blows / n, teles / n, atks / n, wins
}

func TestBoss213MeasureTable(t *testing.T) {
	if os.Getenv("BOSS213_MEASURE") == "" {
		t.Skip("set BOSS213_MEASURE=1")
	}
	out := ""
	for _, d := range bossDefs {
		for _, two := range []bool{false, true} {
			for _, careful := range []bool{false, true} {
				s, bl, tp, at, w := chaseAvg(t, d, two, careful, 8)
				out += fmt.Sprintf("%-18s 2P=%-5v careful=%-5v secs=%6.1f blows=%5.1f teles=%4.1f attacks=%4.1f wins=%d/8\n", d.name, two, careful, s, bl, tp, at, w)
			}
		}
	}
	fmt.Print(out)
}

// every boss can be chased down, 1 and 2 players: the fight ends, and lasts about what it was calibrated to (v1.9.213).
func TestBoss213EveryFightCanBeWonByChasing(t *testing.T) {
	limits := map[string][2]float64{bossBcnID: {15, 70}, bossSkiID: {40, 170}, bossTrainID: {20, 85}, bossSpaceID: {35, 170}}
	for _, d := range bossDefs {
		for _, two := range []bool{false, true} {
			r := chaseFight(t, d, two, true, 7)
			if l := limits[d.id]; !r.won || r.secs < l[0] || r.secs > l[1] {
				t.Errorf("%s 2P=%v: won %v in %.0f s (%d blows), want %v", d.id, two, r.won, r.secs, r.blows, l)
			}
		}
	}
}
