package game

import (
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Small tools shared by the bosses with attacks of their own (DJ VENTISCA boss_ski*.go, DJ EXPRESO boss_train*.go): the
// registration of a boss from his own file, a few drawing helpers (whole pixels, nearest filter: nothing is scaled) and the
// geometry of the marks of the warnings.
// ---------------------------------------------------------------------------

// bossRegister adds a boss to the table bossDefs from his own file (init), keeping the table in the order of the list of parties.
func bossRegister(d *bossDef) {
	for _, o := range bossDefs {
		if o.id == d.id {
			return
		}
	}
	bossDefs = append(bossDefs, d)
	sort.SliceStable(bossDefs, func(i, j int) bool { return bossDefs[i].row < bossDefs[j].row })
}

// bxRect: a rectangle of the world on the screen (the corners are rounded like everything else: whole pixels).
func (g *Game) bxRect(dst *ebiten.Image, r Rect, col color.RGBA) {
	x0, y0 := g.wx(r.X), g.wy(r.Y)
	x1, y1 := g.wx(r.X+r.W), g.wy(r.Y+r.H)
	if x1 > x0 && y1 > y0 {
		fillRect(dst, x0, y0, x1-x0, y1-y0, col)
	}
}

// bxDisc: a filled circle of the world.
func (g *Game) bxDisc(dst *ebiten.Image, c Vec, rad float64, col color.RGBA) {
	r := int(math.Ceil(rad))
	for dy := -r; dy <= r; dy++ {
		w := math.Floor(math.Sqrt(math.Max(0, rad*rad-float64(dy*dy))))
		fillRect(dst, g.wx(c.X)-w, g.wy(c.Y)+float64(dy), 2*w+1, 1, col)
	}
}

// bxRing: the edge of a circle of the world, dotted.
func (g *Game) bxRing(dst *ebiten.Image, c Vec, rad float64, col color.RGBA) {
	step := math.Max(0.05, 3.0/math.Max(rad, 1))
	for ang := 0.0; ang < 2*math.Pi; ang += step {
		g.bossDot(dst, c.X+math.Cos(ang)*rad, c.Y+math.Sin(ang)*rad, col)
	}
}

// bxLine: a dotted line of the world.
func (g *Game) bxLine(dst *ebiten.Image, a, b Vec, step float64, col color.RGBA) {
	d := math.Max(1, dist(a, b))
	for t := 0.0; t <= d; t += step {
		g.bossDot(dst, a.X+(b.X-a.X)*t/d, a.Y+(b.Y-a.Y)*t/d, col)
	}
}

// bxBlink: true half of the time, hz times a second (the warnings blink: never a colour alone).
func (g *Game) bxBlink(hz float64) bool { return int(g.time*hz*2)%2 == 0 }

// bxAlpha: an alpha from 0..1 to a byte.
func bxAlpha(k float64) uint8 { return uint8(clampF(k, 0, 1) * 255) }

// bxArrow: an arrow of three pixels of thickness pointing along dir (+1 right / -1 left) for horizontal lanes.
func (g *Game) bxArrow(dst *ebiten.Image, x, y, dir float64, col color.RGBA) {
	for i := 0.0; i < 6; i++ {
		fillRect(dst, g.wx(x)-dir*i*2-1, g.wy(y)-i, 3, 1, col)
		fillRect(dst, g.wx(x)-dir*i*2-1, g.wy(y)+i, 3, 1, col)
	}
}

// bxSegHit: does the point p touch the segment a-b closer than r?
func bxSegDist(p, a, b Vec) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return dist(p, a)
	}
	t := clampF(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2, 0, 1)
	return dist(p, Vec{a.X + dx*t, a.Y + dy*t})
}

// bxRay: how far (up to max px) from a along angle ang you can go without meeting a solid or leaving the area.
func (g *Game) bxRay(a Vec, ang, max float64, area Rect) float64 {
	cs, sn := math.Cos(ang), math.Sin(ang)
	d := 0.0
	for d < max {
		q := Vec{a.X + cs*(d+4), a.Y + sn*(d+4)}
		if !area.Has(q.X, q.Y) || g.lvl.SolidP(q.X, q.Y) {
			break
		}
		d += 4
	}
	return d
}

// bxPickAway: a free point of the arena (inside area) at least minD px from every target and every one of the avoid points.
func (g *Game) bxPickAway(b *bossState, area Rect, minD float64, avoid []Vec) (Vec, bool) {
	for i := 0; i < 80; i++ {
		q := Vec{area.X + b.rng.Float64()*area.W, area.Y + b.rng.Float64()*area.H}
		if !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || b.def.stage.Grow(20).Has(q.X, q.Y) {
			continue
		}
		ok := true
		for _, pl := range g.bossTargets() {
			if dist(pl.pos, q) < minD {
				ok = false
			}
		}
		for _, o := range avoid {
			if dist(o, q) < minD {
				ok = false
			}
		}
		if ok {
			return q, true
		}
	}
	return Vec{}, false
}

// bossDropWalls: the walls that match are taken out of the level (their solids too) and the paths are made again: what a boss
// fight opens up (the fences of the tracks of DJ EXPRESO). The level of a boss is a copy of the party: nothing else changes.
func (l *Level) bossDropWalls(match func(Wall) bool) {
	var keep []Wall
	var gone []Rect
	for _, w := range l.Walls {
		if match(w) {
			gone = append(gone, wallFoot(w))
		} else {
			keep = append(keep, w)
		}
	}
	if len(gone) == 0 {
		return
	}
	l.Walls, l.Def.Walls = keep, keep
	drop := func(rs []Rect) []Rect {
		out := rs[:0]
		for _, r := range rs {
			rm := false
			for _, g := range gone {
				if r == g {
					rm = true
					break
				}
			}
			if !rm {
				out = append(out, r)
			}
		}
		return out
	}
	l.solidsP, l.solidsN, l.sight = drop(l.solidsP), drop(l.solidsN), drop(l.sight)
	l.initNav()
}
