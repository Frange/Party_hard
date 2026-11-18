package main

import (
	"math"
	"testing"
)

func seaLifeDefs(t *testing.T) map[string]*LevelDef {
	t.Helper()
	out := map[string]*LevelDef{}
	for _, c := range campaignLevels {
		if c.title == "CRUCERO NOCTURNO" || c.icon == "pirate" {
			out[c.icon] = genNamed(c.kind, c.seed, c.title)
		}
	}
	if len(out) != 2 {
		t.Fatalf("expected the cruise and the pirate ship, got %d levels", len(out))
	}
	return out
}

// The sea life is sparse (one event per 10 s slot at most, inside its slot), always over open water, and the shark
// that breaches only exists on the pirate ship.
func TestSeaLifeSparseAndOnOpenWater(t *testing.T) {
	for icon, def := range seaLifeDefs(t) {
		kinds := map[int]int{}
		events := 0
		const slots = 300
		for k := 0; k < slots; k++ {
			e := slPick(def, k)
			if !e.ok {
				continue
			}
			events++
			kinds[e.kind]++
			if e.t0 < float64(k)*slSlot || e.t0+e.dur > float64(k+1)*slSlot {
				t.Fatalf("%s slot %d: event [%.1f, %.1f] leaves its slot", icon, k, e.t0, e.t0+e.dur)
			}
			for u := 0.0; u <= 1.0; u += 0.125 {
				x, y := slArc(e, u)
				if e.kind == slFin || e.kind == slSeal || e.kind == slWhale {
					y = e.y0
				}
				if !seaOpen(def, x, e.y0, 10) || !seaOpen(def, x, y, 10) {
					t.Fatalf("%s slot %d kind %d: leaves the open water at u=%.2f (%.0f,%.0f)", icon, k, e.kind, u, x, y)
				}
				if x < 16 || x > def.W-16 || y < 16 || y > def.H-16 {
					t.Fatalf("%s slot %d: too close to the border (%.0f,%.0f)", icon, k, x, y)
				}
			}
		}
		if events < slots/5 || events > slots*6/10 {
			t.Errorf("%s: %d events in %d slots (not sparse or not alive)", icon, events, slots)
		}
		for _, kd := range []int{slFish, slDolphin, slSeal, slFin} {
			if kinds[kd] == 0 {
				t.Errorf("%s: kind %d never happens", icon, kd)
			}
		}
		if icon == "pirate" && (kinds[slFlyFish] > 0 || kinds[slWhale] > 0) {
			t.Errorf("the flying fish and the whale are the cruise's, not the pirate ship's")
		}
		if icon != "pirate" {
			for _, kd := range []int{slFlyFish, slWhale} {
				if kinds[kd] == 0 {
					t.Errorf("%s: kind %d never happens", icon, kd)
				}
			}
			t.Logf("cruise kinds in %d slots: %v", slots, kinds)
		}
		if (icon == "pirate") != (kinds[slShark] > 0) {
			t.Errorf("%s: the breaching shark must exist only on the pirate ship (got %d)", icon, kinds[slShark])
		}
	}
}

// The view never rocks (twist_sway.go camOff): the sea, the sky and the horizon stay still.
func TestSwayKeepsCameraStill(t *testing.T) {
	s := &twistSway{period: 8}
	g := &Game{}
	for tm := 0.0; tm < 60; tm += 0.25 {
		g.time = tm
		if c := s.camOff(g); c != (Vec{}) || math.IsNaN(c.X) {
			t.Fatalf("camOff at %.2f = %v", tm, c)
		}
	}
}
