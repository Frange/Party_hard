package game

import (
	"math"
	"testing"
)

// v1.9.210: Satan warns like the DJs: +40 % and never under 0.8 s, every attack, ball of fire, bolt and imp.
func TestHell210WarningsLonger(t *testing.T) {
	check := func(what string, base, got float64) {
		if want := math.Max(0.8, base*1.4); math.Abs(got-want) > 1e-9 || got < 0.8 {
			t.Errorf("%s: warning %.2f s, want %.2f", what, got, want)
		}
	}
	for a, d := range hellWindDur {
		check("attack", d, hellWindOf(a))
	}
	for i, d := range hellV2WindDur {
		check("new attack", d, hellWindOf(atkKinds+i))
	}
	for _, two := range []bool{false, true} {
		g := hellGameN(t, two)
		g.hellRainSpawn()
		for i, d := range g.hell.drops {
			if d.t < 1.4-1e-9 {
				t.Errorf("2P %v: ball %d warns %.2f s", two, i, d.t)
			}
		}
		g.v2ShieldPulse(0)
		for _, b := range g.hell.v2.bolts {
			check("bolt", hellBoltWarn, b.t)
		}
	}
}

// A long fight with a player who stays at the very top, teleports forced and every attack thrown: neither Satan nor Satanasa
// ever puts a pixel of his sprite in the top quarter of the screen once he is off his throne.
func TestHell210NeverInTheTopQuarter(t *testing.T) {
	if hellMinY-satFeetY-2-2 < screenH/4 { // top of the picture, with the bobbing
		t.Fatal("the limit does not keep the sprite out of the top quarter")
	}
	for _, two := range []bool{false, true} {
		for _, improved := range []bool{false, true} {
			prev := hellV2
			hellV2 = improved
			g := hellGameN(t, two)
			hellV2 = prev
			g.god = true
			h := g.hell
			for _, gu := range g.guests {
				gu.dead = true
			}
			last := h.pos.Y
			for i := 0; i < 60*4 && h.phase != hpFight; i++ { // he comes down from the throne without a jump
				hellStep(g, 1)
				if h.pos.Y-last > 3 || h.pos.Y < last {
					t.Fatalf("2P %v: the way down jumps from %.1f to %.1f", two, last, h.pos.Y)
				}
				last = h.pos.Y
			}
			if h.phase != hpFight || h.pos.Y < hellMinY || !g.lvl.Free(h.pos) {
				t.Fatalf("2P %v: after the rise phase %d, Satan at %v", two, h.phase, h.pos)
			}
			if h.b2 != nil && (h.b2.pos.Y < hellMinY || !g.lvl.Free(h.b2.pos)) {
				t.Fatalf("Satanasa after the rise at %v", h.b2.pos)
			}
			used := map[int]bool{}
			closest := 1e9
			for i := 0; i < 60*120; i++ {
				for k, pl := range g.players() {
					x := screenW * (0.5 + 0.4*math.Sin(float64(i)*0.004+float64(k)*2))
					y := hellFloor.Y + 12
					if (i/1500)%3 == 2 {
						y = hellFloor.Y + hellFloor.H*0.7
					}
					pl.pos, pl.dead = g.lvl.NearestFree(Vec{x, y}), false
				}
				h.immT, h.alt.immT = 0, 0
				h.hits, h.alt.hits = 0, 0
				if improved && i%500 == 250 && h.sb == sbChase {
					g.v2StartTele()
				}
				hellStep(g, 1)
				if g.mode != ModePlay || h.phase != hpFight {
					t.Fatalf("2P %v: the fight stopped at frame %d", two, i)
				}
				used[h.atk] = true
				bosses := []Vec{h.pos}
				if h.b2 != nil {
					bosses = append(bosses, h.b2.pos)
				}
				for _, p := range bosses {
					if p.Y < hellMinY-0.01 {
						t.Fatalf("2P %v v2 %v: boss at y %.1f (frame %d, attack %d, state %d)", two, improved, p.Y, i, h.atk, h.sb)
					}
					closest = math.Min(closest, p.Y)
				}
				if h.sb == sbWind && h.atk == atkCharge && h.lock.Y < hellMinY-0.01 {
					t.Fatalf("the lane of the charge goes above the limit: %.1f", h.lock.Y)
				}
			}
			if closest > hellMinY+30 || !used[atkRain] {
				t.Fatalf("2P %v v2 %v: the test did not push him up (closest %.1f) or he did not attack %v", two, improved, closest, used)
			}
		}
	}
}
