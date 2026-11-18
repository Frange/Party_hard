package main

import (
	"math"
	"testing"
)

// zombieSpreadStats: mean distance to the nearest fellow zombie and the most zombies in one 40 px cell.
func zombieSpreadStats(zs []*Guest) (nn float64, maxCell int) {
	cells := map[[2]int]int{}
	for i, a := range zs {
		best := math.MaxFloat64
		for j, b := range zs {
			if i != j {
				best = math.Min(best, dist(a.pos, b.pos))
			}
		}
		nn += best
		k := [2]int{int(math.Floor(a.pos.X / 40)), int(math.Floor(a.pos.Y / 40))}
		cells[k]++
		if cells[k] > maxCell {
			maxCell = cells[k]
		}
	}
	return nn / float64(len(zs)), maxCell
}

// A bite chain used to become one blob. Ten zombies born on the same spot, 80 s later (guests keep still).
func zombieRun(t *testing.T, off bool, seed int64) (nn float64, cell int, speed float64) {
	zombieSpreadOff = off
	defer func() { zombieSpreadOff = false }()
	g := peLoad(t, 2, false)
	g.events = nil
	g.p.hidden = true
	var zs []*Guest
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.py == nil && len(zs) < 10 {
			zs = append(zs, gu)
		}
	}
	at := zs[0].pos
	for _, z := range zs {
		g.makeZombie(z)
		z.pos = Vec{at.X, at.Y}
	}
	var walked float64
	for i := 0; i < 80*60; i++ {
		for _, z := range zs {
			before := z.pos
			g.updateZombie(z, 1.0/60)
			walked += dist(before, z.pos)
		}
		g.time += 1.0 / 60
	}
	nn, cell = zombieSpreadStats(zs)
	return nn, cell, walked / float64(len(zs)) / 80
}

func TestZombiesSpreadOut(t *testing.T) {
	nnOld, cOld, vOld := zombieRun(t, true, 1)
	nnNew, cNew, vNew := zombieRun(t, false, 1)
	t.Logf("ANTES  (pelotón): distancia media al vecino %.1f px, máx por celda 40px %d, velocidad media %.1f px/s", nnOld, cOld, vOld)
	t.Logf("DESPUÉS (rumbos propios): distancia media al vecino %.1f px, máx por celda 40px %d, velocidad media %.1f px/s", nnNew, cNew, vNew)
	if nnNew < nnOld*2 && nnNew < 60 {
		t.Errorf("los zombis siguen juntos: %.1f -> %.1f", nnOld, nnNew)
	}
	if cNew >= cOld && cOld > 2 {
		t.Errorf("sigue habiendo el mismo montón por celda: %d -> %d", cOld, cNew)
	}
	if vNew > 14 {
		t.Errorf("los zombis ya no son lentos: %.1f px/s", vNew)
	}
}
