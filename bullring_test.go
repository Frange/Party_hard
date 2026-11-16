package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"testing"
)

// PLAZA DE TOROS (bullring_look.go): the user asked to make the level look like a real bullring BUT to keep its 4 exits
// (the 4 gates of the barrier of the ruedo) exactly as they were: position, size and how they work. These tests were
// written BEFORE the new look, with the numbers of the old level, and must keep passing.

// bullringDef: the campaign PLAZA DE TOROS (kind "bullring", icon "bull").
func bullringDef(t *testing.T) (*LevelDef, int) {
	t.Helper()
	killTargetLevels(t)
	for i, e := range campaignLevels {
		if e.kind == "bullring" {
			if e.icon != "bull" || e.title != "PLAZA DE TOROS" {
				t.Fatalf("the bullring entry changed: %+v", e)
			}
			return levelDefs[i], i
		}
	}
	t.Fatal("no bullring in the campaign")
	return nil, -1
}

// bullGap is one opening of the barrier: the angles (degrees) of the two posts at its ends.
type bullGap struct{ a0, a1 float64 }

// bullringGates finds the openings of the ring of posts (11x11 wood posts around the sand).
func bullringGates(d *LevelDef) (gaps []bullGap, posts int) {
	const cx, cy = 480.0, 232.0
	var angs []float64
	for _, w := range d.Walls {
		if w.Style != WallWood || w.R.W != 11 || w.R.H != 11 {
			continue
		}
		px, py := w.R.X+5.5, w.R.Y+5.5
		a := math.Atan2(py-cy, px-cx) * 180 / math.Pi
		if a < 0 {
			a += 360
		}
		angs = append(angs, math.Round(a*10)/10)
	}
	sort.Float64s(angs)
	for i := range angs {
		a, b := angs[i], angs[(i+1)%len(angs)]
		d := b - a
		if d <= 0 {
			d += 360
		}
		if d > 7.5 { // the posts are 5 degrees apart
			gaps = append(gaps, bullGap{a, b})
		}
	}
	return gaps, len(angs)
}

// wallsHash: every wall of the level (rect and style), the start, the size and the walkable zones.
func bullringGeomHash(d *LevelDef) string {
	h := fnv.New64a()
	for _, w := range d.Walls {
		fmt.Fprintf(h, "w%.2f,%.2f,%.2f,%.2f,%d;", w.R.X, w.R.Y, w.R.W, w.R.H, w.Style)
	}
	for _, r := range d.Roam {
		fmt.Fprintf(h, "r%.2f,%.2f,%.2f,%.2f;", r.X, r.Y, r.W, r.H)
	}
	for _, dr := range d.Doors {
		fmt.Fprintf(h, "d%.2f,%.2f,%.2f,%.2f;", dr.R.X, dr.R.Y, dr.R.W, dr.R.H)
	}
	fmt.Fprintf(h, "s%.2f,%.2f;W%.0f,H%.0f", d.Start.X, d.Start.Y, d.W, d.H)
	return fmt.Sprintf("%x", h.Sum64())
}

// The 4 exits of the ruedo: same openings (the posts at their ends, to a tenth of a degree), same number of posts,
// same walls/zones/doors/start/size as the old level (numbers taken from the level before the new look).
func TestBullringFourExitsUnchanged(t *testing.T) {
	d, _ := bullringDef(t)
	gaps, posts := bullringGates(d)
	want := []bullGap{{64.9, 114.7}, {154.7, 204.9}, {245.1, 295.3}, {335.3, 25.1}}
	if posts != 36 || fmt.Sprint(gaps) != fmt.Sprint(want) {
		t.Errorf("the gates of the ruedo changed: %d posts, gaps %v (want 36, %v)", posts, gaps, want)
	}
	if h := bullringGeomHash(d); h != "c2bff4ee122a3321" {
		t.Errorf("walls, zones, doors, start or size of the bullring changed (hash %s)", h)
	}
	if d.W != 960 || d.H != 540 {
		t.Errorf("size %vx%v, want 960x540", d.W, d.H)
	}
}

// Every gate works both ways: from the start (the street) one reaches the sand through each of the 4 gates, the cells
// along the axis of each gate (from inside the ruedo to outside the barrier) are walkable, and the dance floor, the DJ
// and every walkable zone are reachable.
func TestBullringGatesReachable(t *testing.T) {
	d, _ := bullringDef(t)
	l := buildLevel(d)
	reach := l.reachFrom(l.NearestFree(d.Start))
	ok := func(p Vec) bool {
		cx, cy := l.cellOf(p)
		return l.cellFree(cx, cy) && reach[cy*l.cw+cx]
	}
	for _, deg := range []float64{0, 90, 180, 270} {
		a := deg * math.Pi / 180
		for r := 118.0; r <= 190; r += 6 { // r 118: in front of the DJ (north), well inside the sand
			p := Vec{480 + math.Cos(a)*r, 232 + math.Sin(a)*r}
			if !ok(p) {
				t.Errorf("gate at %v deg: %v (r %v) is blocked or unreachable", deg, p, r)
			}
		}
	}
	for _, dz := range d.Dance {
		if !ok(dz.Center()) {
			t.Errorf("dance floor %v unreachable", dz)
		}
	}
	for _, r := range d.Roam {
		if !ok(l.NearestFree(r.Center())) {
			t.Errorf("roam zone %v unreachable", r)
		}
	}
	// each gate is a real way in: with the east gate shut the sand is still reachable through the other three
	shut := append([]bool(nil), l.blocked...)
	for cy := 0; cy < l.ch; cy++ {
		for cx := 0; cx < l.cw; cx++ {
			p := cellCenter(cx, cy)
			dd := math.Hypot(p.X-480, p.Y-232)
			if dd > 140 && dd < 165 && p.X > 480 && math.Abs(p.Y-232) < 70 {
				l.blocked[cy*l.cw+cx] = true // the east gate shut
			}
		}
	}
	if r2 := l.reachFrom(l.NearestFree(d.Start)); !r2[(232/int(navCell))*l.cw+480/int(navCell)] {
		t.Error("with the east gate shut the centre of the ruedo is unreachable")
	}
	copy(l.blocked, shut)
}
