package main

import (
	"bytes"
	"math"
	"testing"
)

func TestOvalName(t *testing.T) {
	d := genNamed("circuit", campaignLevels[campaignIdx("circuit")].seed, campaignLevels[campaignIdx("circuit")].title)
	if d == nil || d.Title != "CIRCUITO DE NASHCAR" {
		t.Fatalf("title %v", d)
	}
	prev := uiLang
	t.Cleanup(func() { uiLang = prev })
	uiLang = "en"
	if got := tr(d.Title); got != "NASHCAR CIRCUIT" {
		t.Errorf("EN %q", got)
	}
}

func TestOvalReachableAndExits(t *testing.T) {
	d := genNamed("circuit", campaignLevels[campaignIdx("circuit")].seed, "")
	l := buildLevel(d)
	if p := l.PathG(d.Start, l.NearestFree(Vec{780, 300})); p == nil {
		t.Error("the infield ends are not connected")
	}
	// two crossings: from the infield to the outside strip on both ends of the oval
	for _, to := range []Vec{{60, 270}, {900, 270}} {
		if p := l.PathG(d.Start, l.NearestFree(to)); p == nil {
			t.Errorf("no way out of the infield to %v", to)
		}
	}
	if !ovalLevel(d) {
		t.Error("not the oval")
	}
	// the crossing of the pedestrians: infield kerb -> gate of the fence -> pavement of the street, and back
	for _, x := range []float64{ovCrossX0 + 4, 620, ovCrossX1 - 4} {
		a, b := l.NearestFree(Vec{x, ovCrossCurbY}), l.NearestFree(Vec{x, ovCrossFarY})
		if l.PathG(a, b) == nil || l.PathG(b, a) == nil {
			t.Errorf("no way over the zebra at x=%.0f", x)
		}
		if l.SolidP(x, ovCrossCurbY) || l.SolidP(x, ovCrossFarY) {
			t.Errorf("the kerbs of the crossing are solid at x=%.0f", x)
		}
	}
}

func TestOvalCarSpritesChangeWithDirection(t *testing.T) {
	for col := 0; col < ovColors; col++ {
		seen := map[string]int{}
		for k := 0; k < ovDirs; k++ {
			seen[string(ovalCarPix(col, k).p)] = k
		}
		if len(seen) != ovDirs {
			t.Errorf("colour %d: only %d distinct sprites of %d", col, len(seen), ovDirs)
		}
	}
	for c1 := 0; c1 < ovColors; c1++ {
		for c2 := c1 + 1; c2 < ovColors; c2++ {
			if bytes.Equal(ovalCarPix(c1, 0).p, ovalCarPix(c2, 0).p) {
				t.Errorf("colours %d and %d look the same", c1, c2)
			}
		}
	}
	for _, tc := range []struct {
		hx, hy float64
		want   int
	}{{1, 0, 0}, {1, 1, 1}, {0, 1, 2}, {-1, 1, 3}, {-1, 0, 4}, {-1, -1, 5}, {0, -1, 6}, {1, -1, 7}} {
		if got := ovalDirIdx(tc.hx, tc.hy); got != tc.want {
			t.Errorf("heading %v,%v -> %d want %d", tc.hx, tc.hy, got, tc.want)
		}
	}
}

func TestOvalCarsRunAndTurn(t *testing.T) {
	g := playGame(t, campaignIdx("circuit"), 7)
	t.Cleanup(func() { g.ovalCars = nil })
	g.ovalCars = nil
	dirs := map[int]bool{}
	var minX, maxX = 1e9, -1e9
	cw, ccw := 0, 0
	g.ovalX = ovalCrossing{}
	for i := 0; i < 60*30; i++ {
		g.updateAmbient(1.0 / 60)
		for _, c := range g.ovalCars {
			dirs[ovalDirIdx(c.hx, c.hy)] = true
			minX, maxX = math.Min(minX, c.x), math.Max(maxX, c.x)
			if d := ovalDist(c.x, c.y); d < ovIn || d > ovOut {
				t.Fatalf("a car left the asphalt at %.0f,%.0f", c.x, c.y)
			}
		}
	}
	for _, c := range g.ovalCars {
		if ovalLaneCCW[c.lane] {
			ccw++
		} else {
			cw++
		}
	}
	if len(g.ovalCars) < 6 || cw+ccw != len(g.ovalCars) || cw != 0 && ccw != 0 {
		t.Errorf("%d cars, %d cw, %d ccw", len(g.ovalCars), cw, ccw)
	}
	if len(dirs) != 8 {
		t.Errorf("cars used %d of 8 sprite directions in 30 s", len(dirs))
	}
	if maxX-minX < 600 {
		t.Errorf("cars only covered x %.0f..%.0f", minX, maxX)
	}
}

func TestOvalCarRunsOverAGuest(t *testing.T) {
	g := playGame(t, campaignIdx("circuit"), 7)
	t.Cleanup(func() { g.ovalCars = nil })
	g.ovalSetup()
	var gu *Guest
	for _, x := range g.guests {
		if !x.out() {
			gu = x
			break
		}
	}
	if gu == nil {
		t.Skip("no guest")
	}
	c := g.ovalCars[0]
	gu.pos = Vec{c.x, c.y}
	g.ovalRunOver(c)
	if !gu.out() {
		t.Error("the car did not run the guest over")
	}
}
