package game

import (
	"math"
	"testing"
)

// v1.9.210: the DJ bosses: fewer life for the pair, longer warnings, new floor patterns that can be dodged, and nobody in the
// top quarter of the screen.

func game210(t *testing.T, d *bossDef, two bool, ph int) *Game {
	t.Helper()
	if d != bossSpace {
		return sktFight(t, d, two, ph)
	}
	g := supGame(t, two)
	bossFightNow(g, ph)
	for i, pl := range g.players() {
		pl.pos, pl.dead = g.bossStartFor(i), false
	}
	return g
}

var bosses210 = []*bossDef{bossBarcelona, bossSki, bossTrain, bossSpace}

func TestBoss210PairLifeIsLower(t *testing.T) {
	for _, c := range []struct {
		two    bool
		p1, p2 int
	}{{false, 12, 6}, {true, 23, 12}} {
		g := game210(t, bossSki, c.two, 0)
		tw := g.boss.tw
		if tw.max != [2]int{c.p1, c.p1} {
			t.Errorf("2P %v: phase 1 %v want %d each", c.two, tw.max, c.p1)
		}
		g.twinJumpPhase2()
		if tw.max != [2]int{c.p2, c.p2} {
			t.Errorf("2P %v: phase 2 %v want %d each", c.two, tw.max, c.p2)
		}
		if total := 2 * (c.p1 + c.p2); !c.two && total != 36 {
			t.Errorf("one player: %d blows in all, want 36", total)
		}
	}
	for d, hp := range map[*bossDef]int{bossBarcelona: 18, bossTrain: 22, bossSpace: 44} {
		if d.hp != hp {
			t.Errorf("%s: life %d, want %d (v1.9.213)", d.id, d.hp, hp)
		}
	}
}

func TestBoss210EveryWarningIsLonger(t *testing.T) {
	g := game210(t, bossBarcelona, false, 0)
	for a := bossAtk(0); a < baN; a++ {
		w, base := g.bossWarn(a), bossAttacks[a].warn
		if w < bossWarnMin || w < 1.4*base-1e-9 {
			t.Errorf("%s: warns %.2f s (row %.2f)", bossAttacks[a].name, w, base)
		}
	}
	// the marks that stop following the player leave at least 0.8 s
	for what, left := range map[string]float64{
		"drop": 0.45 * g.bossWarn(baDrop), "behind": (1 - supBehindK) * g.bossWarn(baTeleBehind),
		"twin dash": (1 - twinDashLock) * g.twinDashWarn(), "booth laser": g.twinLaserWarn(), "spotlight": twinSpotWarm,
		"second fan": bossFanSecond - bossFanPreview, "speaker flash": bossSpkFlash,
	} {
		if left < 0.8 {
			t.Errorf("%s: only %.2f s to get away", what, left)
		}
	}
}

// dodge210: a walking player (46 px/s) who leaves every zone that is about to hit.
func dodge210(g *Game, dt float64) {
	b := g.boss
	now := b.stT - g.bossWarn(b.atk)
	if b.st == bsAct {
		now = b.stT
	}
	pl := g.p
	danger := func(q Vec, horizon float64) float64 {
		bad := 0.0
		for i := range b.zones {
			z := b.zones[i]
			if now >= z.at+zoneDur || z.at-now > horizon {
				continue
			}
			if z.follow != 0 && now <= z.lock { // still following: it cannot be dodged yet
				continue
			}
			c := z
			c.r += 4
			if c.kind == zRect {
				c.box = c.box.Grow(3)
			}
			if c.kind == zRing {
				c.r0 -= 4
			}
			if c.has(q) {
				bad += 1 / (0.2 + math.Max(0, z.at-now))
			}
		}
		return bad
	}
	if danger(pl.pos, 1.4) == 0 {
		return
	}
	best, bs := pl.pos, math.Inf(1)
	a := b.def.arena.Grow(-8)
	for y := a.Y; y < a.Y+a.H; y += 6 {
		for x := a.X; x < a.X+a.W; x += 6 {
			q := Vec{x, y}
			d := dist(q, pl.pos)
			if d > 130 || !g.lvl.Free(q) || g.lvl.SolidP(x, y) {
				continue
			}
			if s := danger(q, 1.4)*1000 + d; s < bs {
				best, bs = q, s
			}
		}
	}
	if d := dist(best, pl.pos); d > 0.1 {
		k := math.Min(1, 46*dt/d)
		pl.pos = Vec{pl.pos.X + (best.X-pl.pos.X)*k, pl.pos.Y + (best.Y-pl.pos.Y)*k}
	}
}

func runPattern210(t *testing.T, g *Game, a bossAtk, dodge bool) (hits int) {
	t.Helper()
	b := g.boss
	b.hits, b.immT = [2]int{}, [2]float64{}
	g.bossStartAttack(a)
	if len(b.zones) == 0 {
		t.Fatalf("%s: no zones", bossAttacks[a].name)
	}
	for i := 0; i < 900 && g.mode == ModePlay; i++ {
		if dodge {
			dodge210(g, 1.0/60)
		}
		bossStep(g, 1)
		if b.st == bsWind && b.hits[0] != 0 {
			t.Fatalf("%s: hurt during the warning", bossAttacks[a].name)
		}
		if b.st == bsStun {
			return b.hits[0]
		}
		if b.hits[0] > 0 {
			return b.hits[0]
		}
	}
	t.Fatalf("%s did not end", bossAttacks[a].name)
	return 0
}

func TestBoss210NewPatternsHurtAndCanBeDodged(t *testing.T) {
	for _, d := range bosses210 {
		if len(d.fresh) != 2 {
			t.Fatalf("%s: %d new attacks", d.id, len(d.fresh))
		}
		for _, a := range d.fresh {
			if h := d.hints[a]; h[0] == "" || h[1] == "" {
				t.Errorf("%s: %s has no hint", d.id, bossAttacks[a].name)
			}
			found := false
			for _, ph := range d.phases {
				for _, x := range ph.attacks {
					found = found || x == a
				}
			}
			if !found {
				t.Errorf("%s: %s is in no phase", d.id, bossAttacks[a].name)
			}
		}
		g := game210(t, d, false, 1)
		for _, a := range d.fresh {
			name := bossAttacks[a].name
			for try := 0; try < 4; try++ { // dodged from several places
				g.p.pos = g.lvl.NearestFree(Vec{d.arena.X + d.arena.W*(0.15+0.23*float64(try)), bossMinY + 60})
				if try == 3 {
					g.p.pos = g.lvl.NearestFree(Vec{d.start.X, d.start.Y})
				}
				if h := runPattern210(t, g, a, true); h != 0 {
					t.Errorf("%s try %d: a walking player cannot dodge it", name, try)
				}
			}
			// standing still, sooner or later it hits
			hit := false
			for try := 0; try < 6 && !hit; try++ {
				g.p.pos = g.lvl.NearestFree(Vec{d.arena.X + 60 + float64(try)*70, bossMinY + 50})
				hit = runPattern210(t, g, a, false) > 0
				g.mode, g.p.dead = ModePlay, false
			}
			if !hit {
				t.Errorf("%s never hits", name)
			}
		}
	}
}

func TestBoss210NeverTwiceInARow(t *testing.T) {
	for _, d := range bosses210 {
		g := game210(t, d, false, len(d.phases)-1)
		b := g.boss
		for i := 0; i < 200; i++ {
			a := g.bossPick()
			if a == b.last {
				t.Fatalf("%s: repeats %s", d.id, bossAttacks[a].name)
			}
			b.last = a
		}
	}
}

func TestBoss210DebugRowOnlyThrowsTheNewOnes(t *testing.T) {
	for _, d := range bosses210 {
		g := game210(t, d, false, 0)
		g.bossRun.onlyNew = true
		for i := 0; i < 6; i++ {
			if a := g.bossPick(); a != d.fresh[i%2] {
				t.Fatalf("%s: pick %d is %s", d.id, i, bossAttacks[a].name)
			}
		}
	}
}

// A long fight with a player who stays at the very top, teleports forced and every attack thrown: no DJ, twin or hologram ever
// reaches the top quarter of the screen (sprite included, jumps included).
func TestBoss210NeverInTheTopQuarter(t *testing.T) {
	if bossMinY-bossTall < screenH/4 || bossMinY-bossTall-bossLift(bossMinY, 150) < screenH/4 {
		t.Fatal("the limit does not keep the sprite out of the top quarter")
	}
	for _, d := range bosses210 {
		for _, two := range []bool{false, true} {
			phases := len(d.phases)
			for ph := 0; ph < phases; ph++ {
				g := game210(t, d, two, ph)
				b := g.boss
				g.god = true
				if b.tw != nil {
					b.tw.fxT = 2
					if ph == 2 {
						g.twinJumpPhase2()
					}
				}
				check := func(what string, p Vec, i int) {
					if p.Y < bossMinY-0.01 {
						t.Fatalf("%s phase %d 2P %v: %s at y %.1f (frame %d, attack %s, state %d)", d.id, ph, two, what, p.Y, i, bossAttacks[b.atk].name, b.st)
					}
				}
				pool := d.phases[b.ph].attacks
				next := 0
				for i := 0; i < 60*90; i++ {
					for k, pl := range g.players() {
						x := d.arena.X + d.arena.W*(0.5+0.45*math.Sin(float64(i)*0.004+float64(k)*2))
						y := d.arena.Y + 8
						if (i/1200)%3 == 2 {
							y = d.arena.Y + d.arena.H*0.7
						}
						pl.pos, pl.dead = g.lvl.NearestFree(Vec{x, y}), false
					}
					b.immT = [2]float64{9, 9}
					if b.st == bsMove && b.gap > 0.3 {
						b.gap = 0.3
					}
					if b.st == bsStun && b.stT > 0.1 && next < i && b.phase == bpFight && (b.tw == nil || b.tw.fall <= 0) { // every attack in turn
						next = i + 30
						g.bossStartAttack(pool[(i/30)%len(pool)])
					}
					if i%700 == 350 && b.st == bsMove {
						g.bossStartTele()
					}
					bossStep(g, 1)
					if b.phase != bpFight {
						t.Fatalf("%s: the fight ended (%d)", d.id, b.phase)
					}
					check("the DJ", b.pos, i)
					if b.st == bsTele {
						check("the teleport mark", b.tpTo, i)
					}
					if b.tw != nil && b.tw.fase == 2 {
						check("the twin", b.tw.pt.pos, i)
					}
					if b.sp != nil {
						for _, f := range b.sp.fakes {
							check("a hologram", f.pos, i)
						}
					}
				}
			}
		}
	}
}
