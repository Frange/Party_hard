package game

import (
	"math"
	"testing"
)

func cruiseDef(t *testing.T) *LevelDef {
	t.Helper()
	return seaLifeDefs(t)["boat"]
}

// Everything the cruise's sea paints (buoys, foam, glitter of the rail lights, the sun's glitter) lies over open water,
// never over the ship, and the table is built once per level.
func TestCruiseSeaOnOpenWater(t *testing.T) {
	def := cruiseDef(t)
	if !cruiseParty(def) || cruiseParty(seaLifeDefs(t)["pirate"]) {
		t.Fatal("cruiseParty must be true only for the cruise")
	}
	c := cruSeaFor(def)
	if cruSeaFor(def) != c {
		t.Error("the table is rebuilt every call")
	}
	if len(c.buoys) < 4 || len(c.foam) < 100 || len(c.glints) < 10 || len(c.refl) < 5 {
		t.Fatalf("too little sea: %d buoys, %d foam, %d glints, %d glitter", len(c.buoys), len(c.foam), len(c.glints), len(c.refl))
	}
	sh := seaShape(def)
	for _, b := range c.buoys {
		if sh(b.x, b.y, 18) || b.x < 20 || b.x > def.W-20 || b.y > def.H-20 {
			t.Errorf("buoy at %.0f,%.0f is not over open water", b.x, b.y)
		}
	}
	for _, p := range c.glints {
		if sh(p[0], p[1], 2) {
			t.Errorf("glint at %.0f,%.0f on the ship", p[0], p[1])
		}
	}
	for _, p := range c.refl {
		if p[1] > 78 && sh(p[0], p[1], 4) {
			t.Errorf("sun glitter at %.0f,%.0f on the ship", p[0], p[1])
		}
	}
}

// The whale and the flying fish glide only over water the ship does not cover, and the fish do not stray off their span.
func TestCruiseNewFaunaOnOpenWater(t *testing.T) {
	def := cruiseDef(t)
	n := map[int]int{}
	for k := 0; k < 600; k++ {
		e := slPick(def, k)
		if !e.ok || (e.kind != slFlyFish && e.kind != slWhale) {
			continue
		}
		n[e.kind]++
		for u := 0.0; u <= 1.0; u += 0.1 {
			x := e.x0 + (e.x1-e.x0)*u
			if !seaOpen(def, x, e.y0, 10) || !seaOpen(def, x, e.y0-e.arc*math.Sin(math.Pi*u), 10) {
				t.Fatalf("slot %d kind %d leaves the water at u=%.1f", k, e.kind, u)
			}
		}
		if e.kind == slWhale {
			for _, d := range []float64{-24, 0, 24} {
				if !seaOpen(def, e.x0+d, e.y0, 10) || !seaOpen(def, e.x0+d, e.y0-20, 10) {
					t.Fatalf("whale of slot %d overlaps the ship", k)
				}
			}
		}
		if math.Abs(e.x1-e.x0) > 120 {
			t.Fatalf("slot %d: span too long", k)
		}
	}
	if n[slFlyFish] == 0 || n[slWhale] == 0 {
		t.Errorf("flying fish %d, whales %d in 600 slots", n[slFlyFish], n[slWhale])
	}
	t.Logf("flying fish %d, whales %d in 600 slots", n[slFlyFish], n[slWhale])
}
