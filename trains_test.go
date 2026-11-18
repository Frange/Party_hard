package main

import (
	"math"
	"testing"
)

// The train station (user, 2026-11-17: "más trenes"): in 5 minutes both tracks carry many trains, each track on its
// own timetable, sometimes both at once in opposite ways, never two trains on the same track at the same time; the
// first train arrives within 10 s, every train is announced first (crossing lights) and the stopping trains never
// push the party past the guest ceiling.
func TestTrainStationBothTracksBusy(t *testing.T) {
	pr, ps, pv := trainRng, trainSeed, trainRun
	t.Cleanup(func() { trainRng, trainSeed, trainRun = pr, ps, pv })
	for _, seed := range []int64{3, 21, 77} {
		g := peLoad(t, campaignIdx("train"), false)
		trainRng, trainSeed = nil, seed // after peLoad: pinDice pins trainRng too
		g.policeCalled, g.cops = false, nil
		for _, gu := range g.guests { // nobody on the tracks: this test counts trains, not victims
			gu.state = gIdle
		}
		g.time = 0
		g.trainReset(false)
		nTr := len(g.lvl.Def.Tracks)
		if nTr != 2 || len(g.trains) != 2 {
			t.Fatalf("seed %d: %d tracks, %d train slots", seed, nTr, len(g.trains))
		}
		const minPerTrack = 12 // v1.4.0 had about 7 per track in 5 minutes (one train at a time, long pauses)
		perTrack := make([]int, nTr)
		seen := map[*Train]bool{}
		first, both, opposite, unwarned := -1.0, 0.0, false, 0
		maxTotal := 0
		dt := 1.0 / 30
		for f := 0; f < 30*300; f++ {
			g.time += dt
			g.updateTrains(dt)
			if g.mode != ModePlay {
				g.mode = ModePlay
			}
			onTrack := map[float64]int{}
			moving := []*Train{}
			for k, tr := range g.trains {
				if tr == nil {
					continue
				}
				if tr.track != k || tr.trackY != g.lvl.Def.Tracks[k] {
					t.Fatalf("seed %d: a train of slot %d runs on track %d (y %v)", seed, k, tr.track, tr.trackY)
				}
				onTrack[tr.trackY]++
				if !seen[tr] {
					seen[tr] = true
					perTrack[k]++
					if tr.state != trWarn {
						unwarned++
					}
				}
				if tr.state != trWarn {
					if first < 0 {
						first = g.time
					}
					if !g.trainWarning() && math.Abs(tr.vx) > 25 {
						t.Errorf("seed %d: a moving train without the crossing lights", seed)
					}
					moving = append(moving, tr)
				}
			}
			for y, n := range onTrack {
				if n > 1 {
					t.Fatalf("seed %d: %d trains on the track at y=%v at once (t=%.1f)", seed, n, y, g.time)
				}
			}
			if len(moving) == 2 {
				both += dt
				opposite = opposite || moving[0].dir != moving[1].dir
			}
			maxTotal = maxI(maxTotal, g.total)
		}
		for k, n := range perTrack {
			if n < minPerTrack {
				t.Errorf("seed %d: only %d trains on track %d in 5 minutes (want >= %d)", seed, n, k, minPerTrack)
			}
		}
		if first < 0 || first > 10 {
			t.Errorf("seed %d: the first train came at %.1f s (want <= 10 s)", seed, first)
		}
		if unwarned > 0 {
			t.Errorf("seed %d: %d trains came with no warning first", seed, unwarned)
		}
		if both < 5 || !opposite {
			t.Errorf("seed %d: both tracks busy at once only %.1f s (opposite ways %v)", seed, both, opposite)
		}
		if maxTotal > g.totalCap() {
			t.Errorf("seed %d: the party reached %d people (ceiling %d)", seed, maxTotal, g.totalCap())
		}
		t.Logf("seed %d: trains per track %v, first at %.1f s, both tracks busy %.0f s, total %d", seed, perTrack, first, both, maxTotal)
	}
}
