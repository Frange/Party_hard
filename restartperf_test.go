package main

import (
	"math/rand"
	"os"
	"sort"
	"testing"
	"time"
)

// TestVipGroundMemoMatches: the summed-area table of the zone search (vipAreaBad) answers exactly what walking the
// points answers, on its grid and off it, for every party of the campaign (the speed-up must not move a zone).
func TestVipGroundMemoMatches(t *testing.T) {
	for i, d := range builtinLevels() {
		if i >= campaignN {
			break
		}
		l := buildLevelRaw(d)
		r := rand.New(rand.NewSource(int64(i) + 1))
		direct := func(area Rect) bool {
			for y := area.Y; y <= area.Y+area.H; y += 8 {
				for x := area.X; x <= area.X+area.W; x += 8 {
					if !l.Free(Vec{x, y}) || l.badGround(Vec{x, y}) || l.InPool(Vec{x, y}) {
						return true
					}
				}
			}
			return false
		}
		bad, good := 0, 0
		for k := 0; k < 3000; k++ {
			var area Rect
			if k%4 == 3 { // anywhere, any size
				area = Rect{r.Float64() * l.W, r.Float64() * l.H, r.Float64() * 200, r.Float64() * 160}
			} else { // the grid of the search: area.X = x-14 with x from 36, area.Y = y-22 with y from 80
				area = Rect{22 + 8*float64(r.Intn(int(l.W)/8)), 58 + 8*float64(r.Intn(int(l.H)/8)), float64(28 + 32*(1+r.Intn(6))), float64(62 + 32*(1+r.Intn(3)))}
			}
			want := direct(area)
			if got := l.vipAreaBad(area); got != want {
				t.Fatalf("party %d (%s) area %v: table %v, direct %v", i+1, d.Title, area, got, want)
			}
			if want {
				bad++
			} else {
				good++
			}
		}
		if good == 0 && i < 3 {
			t.Logf("party %d: no free area found among the samples", i+1)
		}
	}
}

// TestRestartVIPSearchTiming (PH_PERF=1): the zone search of every party for many styles, timed. It is the part of a
// retried party that took up to a second (vipRoll). It prints the worst per party; it only fails over 400 ms.
func TestRestartVIPSearchTiming(t *testing.T) {
	if os.Getenv("PH_PERF") == "" {
		t.Skip("PH_PERF=1 to time the VIP zone search")
	}
	prev := vipStyleDecision
	t.Cleanup(func() { vipStyleDecision = prev })
	r := rand.New(rand.NewSource(5))
	var styles []vipStyle
	for k := 0; k < 30; k++ {
		styles = append(styles, vipRollStyle(r))
	}
	styles = append(styles, vipStyle{})
	type row struct {
		title       string
		worst, mean time.Duration
	}
	var rows []row
	for i, d := range builtinLevels() {
		if i >= campaignN || campaignRetired(i) {
			continue
		}
		var sum, worst time.Duration
		for _, st := range styles {
			for k := range vipCache {
				delete(vipCache, k)
			}
			t0 := time.Now()
			vipPlaceStyle(d, "x", st)
			dt := time.Since(t0)
			sum += dt
			if dt > worst {
				worst = dt
			}
		}
		rows = append(rows, row{d.Title, worst, sum / time.Duration(len(styles))})
	}
	sort.Slice(rows, func(a, b int) bool { return rows[a].worst > rows[b].worst })
	for _, rw := range rows {
		t.Logf("%-26s worst %6.1f ms mean %6.1f ms", rw.title, float64(rw.worst.Microseconds())/1000, float64(rw.mean.Microseconds())/1000)
		if rw.worst > 400*time.Millisecond {
			t.Errorf("%s: the VIP zone search took %v", rw.title, rw.worst)
		}
	}
}
