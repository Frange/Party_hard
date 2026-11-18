package main

import "math"

// ---------------------------------------------------------------------------
// PLAZA DE TOROS, THE GEOMETRY (v1.6.1, rebuilt after the user's feedback on 1.5.0: "se pisan mil cosas, no tiene
// perspectiva, puedes pisar por las gradas"). One source of truth for the generator (genBullring, gen2.go), the
// painted look (bullring_look.go), the wild bull (bullwild.go) and the tests (bullring_test.go).
//
// Seen in 3/4 (wider than tall), centred on (bullCX, bullCY):
//   sand (ruedo)   ellipse 250 x 110: the big playable arena
//   barrera        ring up to 258 x 118: SOLID (low red boards, see-through: WallFence), 4 burladeros in front of it
//   callejón       ring up to 288 x 148: walkable passage (30 px) between the barrier and the stands
//   stands         up to the outer ellipse (top y 64, bottom y 396, half width 314): SOLID (WallVoid, painted).
//                  Small on purpose: 24 px at the back (the front of the stands with its steps and the arches seen
//                  in 3/4), 26 px on the sides, 12 px at the front (the outer facade).
//   esplanade      everything outside the stands: walkable, 50 px above (to the top wall), 48 px below (to the
//                  street fence), 156 px on each side.
// The FOUR GATES, one per side, are straight passages 56 px wide (bullGateHalf*2) through the barrier, the callejón
// and the stands: north |x-480|<28 (puerta de cuadrillas), south |x-480|<28 (puerta grande, towards the street),
// east and west |y-236|<28 (west: the toriles, where the wild bull comes out). Every passage ends in the esplanade,
// never against the stands or the top wall.
// ---------------------------------------------------------------------------

const (
	bullTitle = "PLAZA DE TOROS"
	bullCX    = 480.0
	bullCY    = 236.0

	bullSandRX, bullSandRY = 250.0, 110.0 // the ruedo
	bullBarRX, bullBarRY   = 258.0, 118.0 // the outer edge of the barrier
	bullCalRX, bullCalRY   = 288.0, 148.0 // the outer edge of the callejón = the inner edge of the stands
	bullOutRX              = 314.0        // the outer edge of the stands
	bullOutTop, bullOutBot = 64.0, 396.0  // ...its top and bottom
	bullGateHalf           = 28.0         // half the width of a gate passage
)

// bullOutCY, bullOutRY: the outer ellipse of the stands (not concentric: the back stands are deeper than the front).
const (
	bullOutCY = (bullOutTop + bullOutBot) / 2
	bullOutRY = (bullOutBot - bullOutTop) / 2
)

// zones of the plaza
const (
	bzOut      = iota // the esplanade (outside the stands)
	bzStands          // solid stands
	bzCallejon        // the walkable passage behind the barrier
	bzBarrier         // the solid barrier
	bzSand            // the ruedo
	bzPass            // a gate passage (through barrier, callejón and stands): walkable
)

// bullEll: the point is inside the ellipse (centre cx,cy, half axes rx,ry).
func bullEll(x, y, cx, cy, rx, ry float64) bool {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	return dx*dx+dy*dy < 1
}

// bullInGate: the point lies on the axis band of one of the 4 gates (0 east, 1 south, 2 west, 3 north), or -1.
func bullInGate(x, y float64) int {
	switch {
	case math.Abs(x-bullCX) < bullGateHalf && y < bullCY:
		return 3
	case math.Abs(x-bullCX) < bullGateHalf:
		return 1
	case math.Abs(y-bullCY) < bullGateHalf && x > bullCX:
		return 0
	case math.Abs(y-bullCY) < bullGateHalf:
		return 2
	}
	return -1
}

// bullZone: which part of the plaza holds the point (design coordinates).
func bullZone(x, y float64) int {
	if !bullEll(x, y, bullCX, bullOutCY, bullOutRX, bullOutRY) {
		return bzOut
	}
	if bullEll(x, y, bullCX, bullCY, bullSandRX, bullSandRY) {
		return bzSand
	}
	if bullInGate(x, y) >= 0 {
		return bzPass
	}
	switch {
	case bullEll(x, y, bullCX, bullCY, bullBarRX, bullBarRY):
		return bzBarrier
	case bullEll(x, y, bullCX, bullCY, bullCalRX, bullCalRY):
		return bzCallejon
	}
	return bzStands
}

// bullBurladeros: the 4 burladeros, small solid red shields in front of the barrier, on the diagonals of the ruedo.
func bullBurladeros() []Rect {
	var out []Rect
	for _, deg := range []float64{40, 140, 220, 320} {
		a := deg * math.Pi / 180
		// the point of the barrier's inner edge on that direction, the shield 24 x 6 just inside it, touching it
		x, y := bullCX+math.Cos(a)*bullSandRX, bullCY+math.Sin(a)*bullSandRY
		top := y - 2 // north half: the shield hangs from the barrier, 2 px into it
		if math.Sin(a) > 0 {
			top = y - 4 // south half: its bottom edge 2 px into the barrier
		}
		left := x - 4 // the end towards the side of the ring rests on the barrier
		if math.Cos(a) > 0 {
			left = x - 20
		}
		out = append(out, Rect{math.Round(left), math.Round(top), 24, 6})
	}
	return out
}

// bullSolidWalls: the barrier (WallFence: low, one sees over it) and the stands (WallVoid: the look paints them) as
// strips across the ring, 2 px thick, merged while their ends move less than 3 px (the merged strip keeps the wider
// ends: never a slit). On the sides of the oval the strips are rows, at the back and the front they are columns, so a
// few hundred rectangles cover it all. The gate passages stay open; the 4 burladeros are added.
func bullSolidWalls() []Wall {
	// side: the ring there runs more up-down than left-right (its normal is more horizontal)
	side := func(x, y float64) bool {
		return math.Abs(x-bullCX)/(bullCalRX*bullCalRX) > math.Abs(y-bullCY)/(bullCalRY*bullCalRY)
	}
	type span struct{ a0, a1 float64 }
	type run struct {
		s      span
		b0, b1 float64
	}
	var out []Wall
	strips := func(zone, style int, rows bool) {
		// rows: sweep b = y, spans along a = x; columns: sweep b = x, spans along a = y
		in := func(a, b float64) bool {
			x, y := a, b
			if !rows {
				x, y = b, a
			}
			return bullZone(x, y) == zone && side(x, y) == rows
		}
		aMax, b0, b1 := 960.0, bullOutTop-2, bullOutBot+2
		if !rows {
			aMax, b0, b1 = 540, bullCX-bullOutRX-2, bullCX+bullOutRX+2
		}
		flush := func(r run) {
			if rows {
				out = append(out, Wall{Rect{r.s.a0, r.b0, r.s.a1 - r.s.a0, r.b1 - r.b0}, style})
			} else {
				out = append(out, Wall{Rect{r.b0, r.s.a0, r.b1 - r.b0, r.s.a1 - r.s.a0}, style})
			}
		}
		var open []run
		for b := b0; b < b1; b += 2 {
			var spans []span
			on, s0 := false, 0.0
			for a := 0.0; a <= aMax; a++ {
				v := a < aMax && in(a+0.5, b+1)
				if v && !on {
					on, s0 = true, a
				} else if !v && on {
					on = false
					spans = append(spans, span{s0, a})
				}
			}
			var next []run
			used := make([]bool, len(open))
			for _, sp := range spans {
				merged := false
				for i, r := range open {
					if !used[i] && math.Abs(r.s.a0-sp.a0) < 3 && math.Abs(r.s.a1-sp.a1) < 3 {
						used[i], merged = true, true
						r.s.a0, r.s.a1 = math.Min(r.s.a0, sp.a0), math.Max(r.s.a1, sp.a1)
						r.b1 = b + 2
						next = append(next, r)
						break
					}
				}
				if !merged {
					next = append(next, run{sp, b, b + 2})
				}
			}
			for i, r := range open {
				if !used[i] {
					flush(r)
				}
			}
			open = next
		}
		for _, r := range open {
			flush(r)
		}
	}
	for _, z := range [][2]int{{bzBarrier, WallFence}, {bzStands, WallVoid}} {
		strips(z[0], z[1], true)
		strips(z[0], z[1], false)
	}
	for _, r := range bullBurladeros() {
		out = append(out, Wall{r, WallFence})
	}
	return out
}

// bullGateExit: the point in the esplanade just outside the stands where gate i (0 east, 1 south, 2 west, 3 north)
// comes out: the guests who run from the bull leave there (bullwild.go).
func bullGateExit(i int) Vec {
	switch i {
	case 0:
		return Vec{bullCX + bullOutRX + 14, bullCY}
	case 1:
		return Vec{bullCX, bullOutBot + 18}
	case 2:
		return Vec{bullCX - bullOutRX - 14, bullCY}
	}
	return Vec{bullCX, bullOutTop - 16}
}
