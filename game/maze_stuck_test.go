package game

import (
	"fmt"
	"math"
	"testing"
)

// v1.9.204: nobody gets stuck on the hedges. Every hunter that has a target he can walk to must keep moving (never still
// for more than 2 s unless he is in the middle of a blow or waiting his turn next to the player), over many mazes.
func TestMazeHuntersNeverStuck(t *testing.T) {
	seeds := 30
	if testing.Short() {
		seeds = 6
	}
	for sd := 1; sd <= seeds; sd++ {
		seed := int64(sd*37 + 1)
		g := mzGame(t, sd%3 == 0, seed)
		s := g.maze
		g.dbg.immune = true
		for z := range s.waveOn {
			s.waveOn[z] = true
		}
		type rec struct {
			pos   Vec
			t     float64
			valid bool
		}
		recs := map[*chaseMem]*rec{}
		spots := []Vec{g.lvl.Def.Start, mazeCellCentre(mzCols/2, mzRows/2), mazeCellCentre(mzCols-3, 3), mazeCellCentre(3, mzRows/2)}
		for f := 0; f < 60*60; f++ {
			if f%(60*12) == 0 {
				g.p.pos = g.lvl.NearestFree(spots[(f/(60*12))%len(spots)])
				if g.p2 != nil {
					g.p2.pos = g.lvl.NearestFree(spots[(f/(60*12)+2)%len(spots)])
				}
			}
			g.updatePlay(1.0 / 60)
			if g.mode != ModePlay {
				t.Fatalf("seed %d: left play at frame %d (mode %d)", seed, f, g.mode)
			}
			for _, m := range s.crowd.list {
				r := recs[m]
				if r == nil {
					r = &rec{}
					recs[m] = r
				}
				tg := m.tgt
				ok := m.st == chRun && !m.gu.out() && tg != nil && !tg.dead && dist(m.gu.pos, tg.pos) > s.crowd.cfg.Reach+8
				if ok {
					if wd := s.crowd.walkDist(g, tg, m.gu.pos); wd < 0 {
						ok = false
					}
				}
				if !ok {
					r.valid = false
					continue
				}
				if !r.valid {
					*r = rec{m.gu.pos, 0, true}
					continue
				}
				r.t += 1.0 / 60
				if dist(m.gu.pos, r.pos) > 4 {
					r.pos, r.t = m.gu.pos, 0
				} else if r.t > 2 {
					t.Fatalf("seed %d frame %d: hunter stuck %.1fs at %v (target %v, wd %.0f, path %v)", seed, f, r.t, m.gu.pos, tg.pos, s.crowd.walkDist(g, tg, m.gu.pos), m.gu.path)
				}
			}
		}
	}
}

// The player slides round corners: holding a diagonal against a hedge corner never leaves him pinned, and walking the
// corridors along the shortest way with the keys that point at the next corner always arrives.
func TestMazePlayerSlidesWithoutSticking(t *testing.T) {
	for _, seed := range []int64{2, 11, 23, 40, 77, 91, 130, 201} {
		g := mzGame(t, false, seed)
		s := g.maze
		l := g.lvl
		g.dbg.immune = true
		// the way: cells from A to B by the distances from B
		dB := s.m.dist(s.m.b[0], s.m.b[1])
		i, j := s.m.a[0], s.m.a[1]
		var way []Vec
		for n := 0; n < 2000 && dB[j][i] > 0; n++ {
			best := dB[j][i]
			bi, bj := i, j
			for _, dd := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				ni, nj := i+dd[0], j+dd[1]
				if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && s.m.isOpen(i, j, ni, nj) && dB[nj][ni] >= 0 && dB[nj][ni] < best {
					best, bi, bj = dB[nj][ni], ni, nj
				}
			}
			if bi == i && bj == j {
				break
			}
			i, j = bi, bj
			if !inClear(s.m, i, j) { // the clearings have the punch bowls and the DJ stage in the middle: not corridors
				way = append(way, mazeCellCentre(i, j))
			}
		}
		g.p.pos = l.NearestFree(way[0])
		still := 0.0
		for _, w := range way {
			for f := 0; f < 60*10 && dist(g.p.pos, w) > 3; f++ {
				dx, dy := w.X-g.p.pos.X, w.Y-g.p.pos.Y
				// the keys of a human: the dominant axis plus the other one when it is far enough (a diagonal near corners)
				moveFake = map[Action]bool{}
				if dx > 2 {
					moveFake[actRight] = true
				} else if dx < -2 {
					moveFake[actLeft] = true
				}
				if dy > 2 {
					moveFake[actDown] = true
				} else if dy < -2 {
					moveFake[actUp] = true
				}
				before := g.p.pos
				g.updatePlayer(1.0 / 60)
				if dist(before, g.p.pos) < 0.01 {
					still += 1.0 / 60
				} else {
					still = 0
				}
				if still > 0.5 {
					moveFake = nil
					t.Fatalf("seed %d: the player is pinned at %v going to %v (keys %v)", seed, g.p.pos, w, fmt.Sprint(math.Round(dx), math.Round(dy)))
				}
			}
			if dist(g.p.pos, w) > 3 {
				moveFake = nil
				t.Fatalf("seed %d: the player did not reach %v (at %v)", seed, w, g.p.pos)
			}
		}
		moveFake = nil
	}
}

// v1.9.204: the hunters do not see through the hedges. A guest right behind a hedge (close in a straight line, far by the
// corridors) must not notice the player, over many mazes; and the pack never goes over the cap.
func TestMazeNobodyHuntsThroughHedges(t *testing.T) {
	for sd := 1; sd <= 12; sd++ {
		seed := int64(sd*53 + 7)
		g := mzGame(t, false, seed)
		s := g.maze
		g.dbg.immune = true
		for z := range s.waveOn {
			s.waveOn[z] = true
		}
		l := g.lvl
		s.crowd.tick(g, 1)
		// the player at the middle of the maze; the guest: the closest cell in a straight line that is far by the corridors
		g.p.pos = l.NearestFree(mazeCellCentre(mzCols/2, mzRows/2))
		s.crowd.tick(g, 1)
		f := s.crowd.field[g.p]
		var spot Vec
		found := false
		for j := 0; j < mzRows && !found; j++ {
			for i := 0; i < mzCols; i++ {
				c := l.NearestFree(mazeCellCentre(i, j))
				d := dist(c, g.p.pos)
				if d > 20 && d < 70 && !l.LOS(c, g.p.pos) {
					if w := f.walkDist(l, c); w < 0 || w > 220 {
						spot, found = c, true
						break
					}
				}
			}
		}
		if !found {
			continue
		}
		far := g.guests[0]
		for _, gu := range g.guests {
			if gu != s.dj {
				far = gu
				break
			}
		}
		s.crowd.add(far, 0)
		far.pos, far.state, far.timer, far.dead, far.gone = spot, gIdle, 0, false, false
		for _, gu := range g.guests {
			if gu != far {
				gu.state, gu.timer = gIdle, 99999
				gu.pos = Vec{-500, -500}
			}
		}
		for i := 0; i < 60*6; i++ {
			g.time += 1.0 / 60
			s.crowd.tick(g, 1.0/60)
			s.crowd.step(g, far, 1.0/60)
			if s.crowd.mem[far].st != chIdle {
				t.Fatalf("seed %d: a guest %.0f px away behind a hedge (%.0f by the corridors) hunted the player", seed, dist(spot, g.p.pos), f.walkDist(l, spot))
			}
		}
	}
}

func TestMazeHuntPackIsCapped(t *testing.T) {
	for _, two := range []bool{false, true} {
		cap := mazeChase1
		if two {
			cap = mazeChase2
		}
		for _, seed := range []int64{4, 17, 29, 58} {
			g := mzGame(t, two, seed)
			s := g.maze
			g.dbg.immune = true
			for z := range s.waveOn {
				s.waveOn[z] = true
			}
			g.p.pos = g.lvl.NearestFree(mazeCellCentre(mzCols/2, mzRows/2))
			mx := 0
			for f := 0; f < 60*50; f++ {
				g.updatePlay(1.0 / 60)
				if n := s.crowd.active(); n > mx {
					mx = n
				}
			}
			if mx > cap {
				t.Errorf("two %v seed %d: %d hunters at once, cap %d", two, seed, mx, cap)
			}
			if mx == 0 {
				t.Errorf("two %v seed %d: nobody ever hunted", two, seed)
			}
		}
	}
}
