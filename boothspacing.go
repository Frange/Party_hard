package main

import "math"

// ---------------------------------------------------------------------------
// Booths keep their distance (v1.7.0, point 10 of the owner): phone booths, the
// technicians' phone, closets and wardrobes, toilets and portable toilets,
// dumpsters and the drinks that can be poisoned never stand right next to each
// other, so every one of them can be seen (and used) on its own. Between two
// of these the footprints keep at least boothGap px; a row of the same thing
// (the portable toilets of a festival, the toilets of a washroom, two closets
// of a bedroom) only has to keep them from touching (boothRowGap).
//
// The rule is applied where the objects are placed: resolveOverlaps moves the
// ones a level or a generator put too close (geoProp.clashes, overlap.go) and
// ensureBooth never adds one too close (Level.boothSpotOK, level.go).
// ---------------------------------------------------------------------------

const (
	boothGap    = 48.0 // px between the footprints of two different booths
	boothRowGap = 4.0  // px between two booths of the same row kind
)

// boothRowKinds may stand in a row with others of their own kind.
var boothRowKinds = map[string]bool{"toilet": true, "portapotty": true, "closet": true, "wardrobe": true, "dumpster": true}

// boothSpaced: is this one of the objects that keep their distance?
func boothSpaced(name string, k *PropKind) bool {
	if k == nil {
		return false
	}
	if k.Phone || k.TechPhone || k.Poison {
		return true
	}
	switch name {
	case "closet", "wardrobe", "portapotty", "toilet", "dumpster":
		return true
	}
	return false
}

// boothMinGap: the gap two spaced objects must keep.
func boothMinGap(an, bn string) float64 {
	if an == bn && boothRowKinds[an] {
		return boothRowGap
	}
	return boothGap
}

// rectGapDist: the distance between two rectangles (0 when they touch or overlap).
func rectGapDist(a, b Rect) float64 {
	dx := math.Max(0, math.Max(a.X-(b.X+b.W), b.X-(a.X+a.W)))
	dy := math.Max(0, math.Max(a.Y-(b.Y+b.H), b.Y-(a.Y+a.H)))
	return math.Hypot(dx, dy)
}

// boothsTooClose: do these two stand too close?
func boothsTooClose(an string, ak *PropKind, af Rect, bn string, bk *PropKind, bf Rect) bool {
	if !boothSpaced(an, ak) || !boothSpaced(bn, bk) {
		return false
	}
	if an == bn && boothRowKinds[an] { // a row: the drawings must not touch (two cabins one behind the other overlap)
		return rectGapDist(boothSprite(ak, af), boothSprite(bk, bf)) < boothRowGap-0.01
	}
	return rectGapDist(af, bf) < boothMinGap(an, bn)-0.01
}

// boothSprite: the rectangle a booth is drawn in, from its footprint (anchor at the middle of the bottom edge).
func boothSprite(k *PropKind, foot Rect) Rect {
	ax, ay := foot.X+foot.W/2, foot.Y+foot.H
	if k.hasFoot {
		ax, ay = foot.X-k.FootDX, foot.Y-k.FootDY
	}
	w, h := math.Max(float64(k.W), foot.W), math.Max(float64(k.H), foot.H)
	return Rect{ax - w/2, ay - h, w, h}
}

// boothTooClose: would a prop of this kind at p stand too close to a booth of the level (skip aside)?
func (l *Level) boothTooClose(name string, k *PropKind, p Vec, skip *Prop) bool {
	if !boothSpaced(name, k) {
		return false
	}
	foot := instFoot(PropInst{Kind: name, X: p.X, Y: p.Y}, k)
	for _, o := range l.Props {
		if o == skip || o.gone {
			continue
		}
		if boothsTooClose(name, k, foot, o.Name, o.K, o.Foot) {
			return true
		}
	}
	return false
}

// ---- wide passages -----------------------------------------------------------------------------------------
// The generators demand passages wide enough to walk round every object (genBad: extraGrow 7). The things the game
// adds on load are checked against the same grid, rasterised straight from the solids (cheap: no initNav).

const wideGrow = 4 + 7

func markWide(l *Level, grid []bool, r Rect) {
	g := r.Grow(wideGrow)
	x0, x1 := int(math.Ceil(g.X/navCell-0.5)), int(math.Floor((g.X+g.W)/navCell-0.5))
	y0, y1 := int(math.Ceil(g.Y/navCell-0.5)), int(math.Floor((g.Y+g.H)/navCell-0.5))
	for cy := max(y0, 0); cy <= y1 && cy < l.ch; cy++ {
		for cx := max(x0, 0); cx <= x1 && cx < l.cw; cx++ {
			grid[cy*l.cw+cx] = true
		}
	}
}

// wideCells: how many cells a footprint covers on the wide grid.
func wideCells(r Rect) int {
	g := r.Grow(wideGrow)
	return int(math.Ceil(g.W/navCell+1) * math.Ceil(g.H/navCell+1))
}

// wideGrid: the blocked cells of the level with wide passages.
func (l *Level) wideGrid() []bool {
	grid := make([]bool, l.cw*l.ch)
	for _, r := range l.solidsN {
		markWide(l, grid, r)
	}
	return grid
}

// wideReachCount: how many cells of the wide grid can be walked to from the start.
func wideReachCount(l *Level, grid []bool) int {
	n, _ := wideReach(l, grid)
	return n
}

// wideUsesOK: every use point of a thing at p, and the use points of the level round it, can be walked to on the
// wide grid (a cell within 16 px of each): a rum barrel under the captain's table shut its seats (BARCO PIRATA).
func wideUsesOK(l *Level, seen []bool, k *PropKind, p Vec, sc float64) bool {
	var pts []Vec
	for _, u := range k.Use {
		pts = append(pts, Vec{p.X + u.X*sc, p.Y + u.Y*sc})
	}
	for _, ps := range l.POIs {
		for _, q := range ps {
			if dist(q, p) < 70 {
				pts = append(pts, q)
			}
		}
	}
	for _, q := range pts {
		cx, cy := int(q.X/navCell), int(q.Y/navCell)
		ok := false
		for dy := -2; dy <= 2 && !ok; dy++ {
			for dx := -2; dx <= 2 && !ok; dx++ {
				x, y := cx+dx, cy+dy
				ok = x >= 0 && y >= 0 && x < l.cw && y < l.ch && seen[y*l.cw+x]
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// wideReach: how many cells of the wide grid can be walked to from the start, and which.
func wideReach(l *Level, grid []bool) (int, []bool) {
	if l.cw == 0 || l.ch == 0 {
		return 0, nil
	}
	sx, sy := int(l.Def.Start.X/navCell), int(l.Def.Start.Y/navCell)
	found := false
	for r := 0; r < 8 && !found; r++ { // the start may stand right by a wall: the nearest open cell
		for dy := -r; dy <= r && !found; dy++ {
			for dx := -r; dx <= r && !found; dx++ {
				x, y := sx+dx, sy+dy
				if x >= 0 && y >= 0 && x < l.cw && y < l.ch && !grid[y*l.cw+x] {
					sx, sy, found = x, y, true
				}
			}
		}
	}
	if !found {
		return 0, make([]bool, len(grid))
	}
	seen := make([]bool, len(grid))
	q := []int{sy*l.cw + sx}
	seen[q[0]] = true
	n := 0
	for len(q) > 0 {
		c := q[len(q)-1]
		q = q[:len(q)-1]
		n++
		x, y := c%l.cw, c/l.cw
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= l.cw || ny >= l.ch {
				continue
			}
			i := ny*l.cw + nx
			if !seen[i] && !grid[i] {
				seen[i] = true
				q = append(q, i)
			}
		}
	}
	return n, seen
}
