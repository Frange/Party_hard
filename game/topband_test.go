package game

import "testing"

// The prototype of the top band: off by default; on, nobody of the three parties stands under it and the rest of the
// party can still be reached from the start.
func TestUI212TopBand(t *testing.T) {
	if topBandOn {
		t.Fatal("the band is on by default")
	}
	old := topBandOn
	t.Cleanup(func() { topBandOn = old })
	for _, idx := range []int{0, 3, 17} {
		topBandOn = false
		g := peLoad(t, idx, true)
		if g.bandOn() {
			t.Fatalf("level %d: band without the switch", idx)
		}
		walls := len(g.lvl.solidsP)
		topBandOn = true
		g = peLoad(t, idx, true)
		g.mode = ModePlay
		if !g.bandOn() || len(g.lvl.solidsP) <= walls-3 {
			t.Fatalf("level %d (%s): no band", idx, g.lvl.Def.Icon)
		}
		reach := g.lvl.reachFrom(g.lvl.NearestFree(g.lvl.Def.Start))
		n := 0
		for _, ok := range reach {
			if ok {
				n++
			}
		}
		if n < len(reach)/4 {
			t.Fatalf("level %d: only %d of %d cells reached", idx, n, len(reach))
		}
		// somebody pushed up goes back
		g.guests[0].pos.Y, g.p.pos.Y = 10, 20
		for k := 0; k < 60*20; k++ {
			g.updatePlay(1.0 / 60)
			for i, gu := range g.guests {
				if !gu.out() && gu.pos.Y < bandFoot-0.01 {
					t.Fatalf("level %d frame %d: guest %d at y=%v", idx, k, i, gu.pos.Y)
				}
			}
			for _, p := range g.players() {
				if p.pos.Y < bandFoot-0.01 {
					t.Fatalf("level %d frame %d: player at y=%v", idx, k, p.pos.Y)
				}
			}
			for _, c := range g.cops {
				if c.pos.Y < bandFoot-0.01 {
					t.Fatalf("level %d frame %d: cop at y=%v", idx, k, c.pos.Y)
				}
			}
		}
	}
}
