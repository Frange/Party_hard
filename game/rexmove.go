package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The T-Rex of the island as a BIG body (v1.9.1).
//
//   - It cannot cross fences, walls, rock, props or the lake: its feet (a box rexHalfW wide) are tested against the
//     level's solids (SolidP rectangles) at every step, and its paths are searched on a grid of cells where that box fits.
//   - It roams the WHOLE island: the island is cut into rexZonesX x rexZonesY zones and the next walk goes to the one
//     it has not visited for longest (or to somebody it smells), with rests in between.
//   - Its tail kills too: whoever stands right behind it gets a warning (the tail rises, a red mark on the ground) and
//     half a second later the swipe kills them like the stomp does.
//   - The life bar floats over it when it is hurt; on the ground it shows the time left to get up.
// ---------------------------------------------------------------------------

const (
	rexZonesX = 4
	rexZonesY = 3
	rexHalfW  = 13.0 // half the width of its feet box: it fits through a gate (46 px) but not through a fence
	rexFootH  = 7.0

	rexTailWind  = 0.55 // warning before the swipe
	rexTailRX    = 34.0 // the swipe zone behind it (an ellipse)
	rexTailRY    = 24.0
	rexTailBack  = rexK * 46
	rexTailEvery = 4.0 // minimum seconds between two swipes
)

// rexClear: can the rex stand with its feet at p?
func (g *Game) rexClear(p Vec) bool {
	l := g.lvl
	if p.X < 8 || p.Y < 8 || p.X > l.W-8 || p.Y > l.H-4 {
		return false
	}
	box := Rect{p.X - rexHalfW, p.Y - 4, 2 * rexHalfW, rexFootH}
	for _, r := range l.solidsP {
		if box.Hits(r) {
			return false
		}
	}
	for _, dx := range [3]float64{-rexHalfW, 0, rexHalfW} {
		if l.InPool(Vec{p.X + dx, p.Y}) {
			return false
		}
	}
	return true
}

func (g *Game) rexCellOK(r *JRex, cx, cy int) bool {
	l := g.lvl
	if cx < 0 || cy < 0 || cx >= l.cw || cy >= l.ch {
		return false
	}
	if len(r.okGrid) != l.cw*l.ch {
		r.okGrid = make([]int8, l.cw*l.ch)
	}
	i := cy*l.cw + cx
	if r.okGrid[i] == 0 {
		r.okGrid[i] = 2
		if g.rexClear(cellCenter(cx, cy)) {
			r.okGrid[i] = 1
		}
	}
	return r.okGrid[i] == 1
}

// rexLineClear: the straight walk a->b keeps its feet box clear all the way.
func (g *Game) rexLineClear(a, b Vec) bool {
	n := int(dist(a, b)/3) + 1
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		if !g.rexClear(Vec{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}) {
			return false
		}
	}
	return true
}

// rexNearCell: the closest cell where it fits.
func (g *Game) rexNearCell(r *JRex, p Vec) (int, int, bool) {
	cx, cy := g.lvl.cellOf(p)
	for rad := 0; rad < 14; rad++ {
		bd, bx, by := math.MaxFloat64, 0, 0
		for dy := -rad; dy <= rad; dy++ {
			for dx := -rad; dx <= rad; dx++ {
				if (abs(dx) == rad || abs(dy) == rad) && g.rexCellOK(r, cx+dx, cy+dy) {
					if d := dist(cellCenter(cx+dx, cy+dy), p); d < bd {
						bd, bx, by = d, cx+dx, cy+dy
					}
				}
			}
		}
		if bd < math.MaxFloat64 {
			return bx, by, true
		}
	}
	return cx, cy, false
}

// rexReach: every cell the rex can walk to from `from` (a flood fill; nil when it fits nowhere).
func (g *Game) rexReach(from Vec) []bool {
	r := g.rex
	l := g.lvl
	sx, sy, ok := g.rexNearCell(r, from)
	if !ok {
		return nil
	}
	seen := make([]bool, l.cw*l.ch)
	seen[sy*l.cw+sx] = true
	queue := []int{sy*l.cw + sx}
	for h := 0; h < len(queue); h++ {
		cx, cy := queue[h]%l.cw, queue[h]/l.cw
		for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if !g.rexCellOK(r, nx, ny) || seen[ny*l.cw+nx] {
				continue
			}
			if d[0] != 0 && d[1] != 0 && (!g.rexCellOK(r, cx+d[0], cy) || !g.rexCellOK(r, cx, cy+d[1])) {
				continue
			}
			seen[ny*l.cw+nx] = true
			queue = append(queue, ny*l.cw+nx)
		}
	}
	return seen
}

// rexPath is a walking path for the rex: only through cells where its whole feet box fits, and with the
// string-pulling checked against the same box, so a straight stretch never cuts a corner of a fence.
func (g *Game) rexPath(from, to Vec) []Vec {
	r := g.rex
	l := g.lvl
	sx, sy, ok1 := g.rexNearCell(r, from)
	ex, ey, ok2 := g.rexNearCell(r, to)
	if !ok1 || !ok2 {
		return nil
	}
	if sx == ex && sy == ey {
		return []Vec{cellCenter(ex, ey)}
	}
	prev := make([]int32, l.cw*l.ch)
	for i := range prev {
		prev[i] = -2
	}
	start, goal := sy*l.cw+sx, ey*l.cw+ex
	prev[start] = -1
	queue := []int{start}
	found := false
	for h := 0; h < len(queue) && !found; h++ {
		cur := queue[h]
		cx, cy := cur%l.cw, cur/l.cw
		for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			nx, ny := cx+d[0], cy+d[1]
			if !g.rexCellOK(r, nx, ny) {
				continue
			}
			if d[0] != 0 && d[1] != 0 && (!g.rexCellOK(r, cx+d[0], cy) || !g.rexCellOK(r, cx, cy+d[1])) {
				continue
			}
			ni := ny*l.cw + nx
			if prev[ni] != -2 {
				continue
			}
			prev[ni] = int32(cur)
			if ni == goal {
				found = true
				break
			}
			queue = append(queue, ni)
		}
	}
	if !found {
		return nil
	}
	var cells []Vec
	for i := goal; i != -1; i = int(prev[i]) {
		cells = append(cells, cellCenter(i%l.cw, i/l.cw))
	}
	for i, j := 0, len(cells)-1; i < j; i, j = i+1, j-1 {
		cells[i], cells[j] = cells[j], cells[i]
	}
	return g.rexPull(from, cells)
}

// rexPull: string pulling over the cell centres (cells run start -> goal).
func (g *Game) rexPull(from Vec, cells []Vec) []Vec {
	var out []Vec
	cur := from
	for i := 0; i < len(cells); {
		j := i
		for k := i + 1; k < len(cells) && k < i+18; k++ {
			if g.rexLineClear(cur, cells[k]) {
				j = k
			}
		}
		out = append(out, cells[j])
		cur = cells[j]
		i = j + 1
	}
	return out
}

// rexMove walks along r.path at this speed without ever entering a solid. It returns whether it moved.
func (g *Game) rexMove(r *JRex, speed, dt float64) bool {
	if len(r.path) == 0 {
		return false
	}
	prev := r.pos
	tmp, path := r.pos, r.path
	var dir Dir
	follow(&tmp, &dir, &path, speed, dt)
	stuckInside := !g.rexClear(r.pos) // started inside something: it may walk out
	switch {
	case g.rexClear(tmp) || stuckInside:
		r.pos, r.path = tmp, path
	case g.rexClear(Vec{tmp.X, r.pos.Y}) && tmp.X != r.pos.X: // slide along the obstacle
		r.pos.X = tmp.X
	case g.rexClear(Vec{r.pos.X, tmp.Y}) && tmp.Y != r.pos.Y:
		r.pos.Y = tmp.Y
	default:
		r.path, r.repath = nil, 0 // blocked: think again
		r.blockedT += dt
		return false
	}
	r.blockedT = 0
	if dx := r.pos.X - prev.X; math.Abs(dx) > 0.02 {
		if dx > 0 {
			r.face = 1
		} else {
			r.face = -1
		}
	}
	return r.pos != prev
}

func (g *Game) rexZoneOf(p Vec) int {
	zx := clampI(int(p.X/(g.lvl.W/rexZonesX)), 0, rexZonesX-1)
	zy := clampI(int(p.Y/(g.lvl.H/rexZonesY)), 0, rexZonesY-1)
	return zy*rexZonesX + zx
}

// rexWanderGoal: where to walk next. Sometimes towards a guest it smells, otherwise to a spot of the zone it has
// not been to for longest. Only spots it can really walk to.
func (g *Game) rexWanderGoal(r *JRex) (Vec, bool) {
	reach := g.rexReach(r.pos)
	if reach == nil {
		return Vec{}, false
	}
	l := g.lvl
	okAt := func(p Vec) bool {
		cx, cy := l.cellOf(p)
		return cx >= 0 && cy >= 0 && cx < l.cw && cy < l.ch && reach[cy*l.cw+cx]
	}
	if g.rng.Float64() < 0.35 { // somebody near enough to smell: go and see
		var cand []Vec
		for _, gu := range g.guests {
			if !gu.out() && gu.state != gSwim && dist(gu.pos, r.pos) < 420 && okAt(gu.pos) {
				cand = append(cand, gu.pos)
			}
		}
		if len(cand) > 0 {
			return cand[g.rng.Intn(len(cand))], true
		}
	}
	// the zone left alone for longest (a random tie-break), but not the one it stands in
	here := g.rexZoneOf(r.pos)
	bestZ, bestScore := -1, -1.0
	for z := 0; z < rexZonesX*rexZonesY; z++ {
		if z == here {
			continue
		}
		sc := (g.time - r.zoneSeen[z]) + g.rng.Float64()*25
		if sc > bestScore {
			bestZ, bestScore = z, sc
		}
	}
	zw, zh := l.W/rexZonesX, l.H/rexZonesY
	for _, z := range []int{bestZ, here} {
		if z < 0 {
			continue
		}
		zr := Rect{float64(z%rexZonesX) * zw, float64(z/rexZonesX) * zh, zw, zh}
		for try := 0; try < 60; try++ {
			p := Vec{zr.X + g.rng.Float64()*zr.W, zr.Y + g.rng.Float64()*zr.H}
			if okAt(p) && dist(p, r.pos) > 60 {
				return p, true
			}
		}
	}
	return Vec{}, false
}

// ---- the tail -----------------------------------------------------------------------------

// rexTailZone: the spot of the ground the tail sweeps (behind the rex).
func (r *JRex) tailCenter() Vec { return Vec{r.pos.X - r.face*rexTailBack, r.pos.Y} }

func (r *JRex) inTail(p Vec) bool {
	c := r.tailCenter()
	dx, dy := (p.X-c.X)/rexTailRX, (p.Y-c.Y)/rexTailRY
	return dx*dx+dy*dy <= 1 && (p.X-r.pos.X)*r.face < -8
}

// rexKillPrey kills somebody the way the stomp does: no stars, no points, witnesses report it.
func (g *Game) rexKillPrey(pr rexPrey) {
	nb := len(g.bodies)
	pr.kill()
	for _, b := range g.bodies[nb:] {
		b.byRex = !b.byPlayer
		g.rexWitnesses(b)
	}
}

// rexTail: the swipe. Returns true while it keeps the rex still (the warning).
func (g *Game) rexTail(r *JRex, dt float64) bool {
	r.tailCD -= dt
	r.tailLand -= dt
	if r.tailT > 0 {
		r.tailT -= dt
		r.moving = false
		if r.tailT <= 0 {
			g.rexSwipe(r)
		}
		return true
	}
	if r.tailCD > 0 || r.state == jrEat || r.state == jrRoar {
		return false
	}
	r.tailScan -= dt
	if r.tailScan > 0 {
		return false
	}
	r.tailScan = 0.25
	for _, c := range g.rexCandidates() {
		if r.inTail(c.at()) {
			r.tailT = rexTailWind
			r.path = nil
			r.repath = 0
			g.snd.Play("rex_step")
			return true
		}
	}
	return false
}

func (g *Game) rexSwipe(r *JRex) {
	r.tailCD = rexTailEvery + g.rng.Float64()*3
	r.tailLand = 0.3
	g.snd.Play("rex_bite")
	if g.shake < 0.2 {
		g.shake = 0.2
	}
	c := r.tailCenter()
	g.burst(Vec{c.X, c.Y - 8}, 14, 120, rgba(0xb8a888, 200), 0.6, 2, 30)
	for _, pr := range g.rexCandidates() {
		p := pr.at()
		if !r.inTail(p) {
			continue
		}
		if pr.player {
			for _, pl := range g.players() {
				if pl.pos == p && !pl.dead && !g.safeFrom(pl) {
					if g.is2P() {
						pl := pl
						g.withPlayer(pl, func() { g.die("Te ha golpeado la cola del T-Rex") })
					} else {
						g.lose("Te ha golpeado la cola del T-Rex")
					}
					g.rexSplat(pl.pos, nil)
					return
				}
			}
			continue
		}
		g.rexKillPrey(pr)
		g.rexSplat(p, pr.cs)
	}
}

// ---- drawing the life, the warning and the shots ------------------------------------------------

func (g *Game) drawRexExtras(dst *ebiten.Image, r *JRex, x, y float64) {
	// the tail warning: a red half-ring on the ground behind it that closes in, and the swipe itself
	if r.tailT > 0 || r.tailLand > 0 {
		c := r.tailCenter()
		cx, cy := g.wx(c.X), g.wy(c.Y)
		k := 1.0
		a := uint8(150)
		col := color.RGBA{230, 40, 30, 0}
		if r.tailT > 0 {
			k = 0.5 + 0.5*r.tailT/rexTailWind
			if int(r.tailT*14)%2 == 0 {
				a = 70
			}
		} else {
			k, col, a = 1, color.RGBA{255, 250, 230, 0}, uint8(60+r.tailLand/0.3*190)
		}
		col.A = a
		for ang := 0.0; ang < 2*math.Pi; ang += 0.12 {
			fillRect(dst, math.Round(cx+math.Cos(ang)*rexTailRX*wk*k), math.Round(cy+math.Sin(ang)*rexTailRY*wk*k), 2, 2, col)
		}
	}
	// the life bar: only when hurt (or down); never above the top margin of the screen
	if r.hp >= rexMaxHP-0.5 && r.state != jrDown {
		return
	}
	const bw, bh = 48.0, 5.0
	bx := math.Round(x - bw/2)
	by := math.Round(y - 118)
	if by < 12 {
		by = 12
	}
	bx = math.Max(16, math.Min(bx, float64(screenW)-16-bw))
	fillRect(dst, bx-2, by-2, bw+4, bh+4, color.RGBA{250, 250, 250, 200}) // light rim: readable over any ground
	fillRect(dst, bx-1, by-1, bw+2, bh+2, color.RGBA{10, 8, 14, 240})
	if r.state == jrDown {
		w := math.Round(bw * (1 - r.downT/rexDownTime)) // the time to get up fills up
		fillRect(dst, bx, by, bw, bh, color.RGBA{40, 50, 70, 255})
		fillRect(dst, bx, by, w, bh, color.RGBA{90, 170, 240, 255})
		return
	}
	f := clampF(r.hp/rexMaxHP, 0, 1)
	col := color.RGBA{70, 200, 80, 255}
	if f < 0.5 {
		col = color.RGBA{230, 190, 40, 255}
	}
	if f < 0.25 {
		col = color.RGBA{220, 50, 40, 255}
	}
	fillRect(dst, bx, by, bw, bh, color.RGBA{60, 24, 24, 255})
	fillRect(dst, bx, by, math.Max(1, math.Round(bw*f)), bh, col)
}

// drawRexShots: the tracers of the last shots (a short bright line from the officer to the T-Rex).
func (g *Game) drawRexShots(dst *ebiten.Image) {
	for _, s := range g.rexShots {
		n := int(dist(s.from, s.to)/3) + 1
		for i := 0; i <= n; i++ {
			t := float64(i) / float64(n)
			fillRect(dst, math.Round(g.wx(s.from.X+(s.to.X-s.from.X)*t)), math.Round(g.wy(s.from.Y+(s.to.Y-s.from.Y)*t)), 2, 1, color.RGBA{255, 240, 150, 220})
		}
	}
}

// rexWallBetween: a fence or wall between the mouth and the prey (it cannot bite through them).
func (g *Game) rexWallBetween(a, b Vec) bool {
	for _, r := range g.lvl.solidsP {
		if segHitsRect(a, b, r) && !r.Has(b.X, b.Y) {
			return true
		}
	}
	return false
}
