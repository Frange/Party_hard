package game

import (
	"flag"
	"image"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// LABERINTO (v1.9.3, EN the same name): a hedge maze seen from above. The map is NEVER the same twice: every time the
// party starts a new maze is grown from a seed (maze_level.go calls mazeNewSeed). This file is the pure generator and has
// no graphics: a grid of mzCols x mzRows cells, each cell a 32x32 corridor square, separated by 16 px hedges (so the
// corridors are 32 px wide: the player walks through 8 px, two players fit side by side). On the 16 px "unit" grid the
// maze is mzCols*3+1 x mzRows*3+1 units (58 x 31); the units that are hedge are merged into as few wall rectangles as
// possible (maze_geom.go builds the LevelDef).
//
// The maze is a "perfect" maze (a recursive backtracker: exactly one path between two cells) plus a few extra openings
// (loops, so a crowd cannot trap you in a dead end for ever) and two open clearings of 2x2 cells: A (the entrance, bottom
// left, where the player starts) and B (the exit, top right, where the DJ stands). Because it starts perfect, A and B are
// ALWAYS connected; mazeCheck proves it again (and every unit of corridor is reachable) for the tests.
// ---------------------------------------------------------------------------

const (
	mzCols = 19 // cells across
	mzRows = 10 // cells down
	mzUnit = 16.0
	mzOX   = 16.0 // where the maze starts (screen pixels): the left hedge border
	mzOY   = 32.0 // ...and the top one (the HUD sits over the first row)
	mzUW   = mzCols*3 + 1
	mzUH   = mzRows*3 + 1
)

// mazeSeedF: -mazeseed N plays the maze grown from seed N (0 = a new one every time).
var mazeSeedF = flag.Int64("mazeseed", 0, "debug: the seed of the LABERINTONTO (0 = a different maze every time)")

// mazeRng: the own dice of the maze seeds (pinDice fixes it in the tests).
var mazeRng *rand.Rand

// mazeSeedNext: the seed of the next maze (the flag if given, else the own dice).
func mazeSeedNext() int64 {
	if *mazeSeedF != 0 {
		return *mazeSeedF
	}
	if mazeRng == nil {
		mazeRng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return mazeRng.Int63()
}

// mazeGrid: the passages between the cells.
type mazeGrid struct {
	seed      int64
	right     [mzRows][mzCols]bool // right[j][i]: open between (i,j) and (i+1,j)
	down      [mzRows][mzCols]bool // down[j][i]: open between (i,j) and (i,j+1)
	a, b      [2]int               // the first cell of clearing A (entrance) and clearing B (exit): their top-left cells
	gates     []Rect               // the hedges that are gates: closed walls between two cells that are far apart by the corridors
	closedImg *image.RGBA          // the picture with the gates shut (the patches of the gates are cut from it)
}

// mazeClear: the two clearings are 2x2 cells; their top-left cell.
func mazeClearA() [2]int { return [2]int{0, mzRows - 2} }
func mazeClearB() [2]int { return [2]int{mzCols - 2, 0} }

// newMaze grows the maze of a seed. Deterministic: the same seed is the same maze.
func newMaze(seed int64) *mazeGrid {
	rng := rand.New(rand.NewSource(seed))
	m := &mazeGrid{seed: seed, a: mazeClearA(), b: mazeClearB()}
	var seen [mzRows][mzCols]bool
	type cell struct{ i, j int }
	si, sj := rng.Intn(mzCols), rng.Intn(mzRows)
	stack := []cell{{si, sj}}
	seen[sj][si] = true
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		var opts []cell
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			ni, nj := c.i+d[0], c.j+d[1]
			if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && !seen[nj][ni] {
				opts = append(opts, cell{ni, nj})
			}
		}
		if len(opts) == 0 {
			stack = stack[:len(stack)-1]
			continue
		}
		n := opts[rng.Intn(len(opts))]
		m.open(c.i, c.j, n.i, n.j)
		seen[n.j][n.i] = true
		stack = append(stack, n)
	}
	// loops: some dead ends get a second way out (a crowd that chases you cannot corner you in every cul-de-sac), and a
	// few random walls fall
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			if m.degree(i, j) == 1 && rng.Float64() < 0.45 {
				var opts []cell
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					ni, nj := i+d[0], j+d[1]
					if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && !m.isOpen(i, j, ni, nj) {
						opts = append(opts, cell{ni, nj})
					}
				}
				if len(opts) > 0 {
					n := opts[rng.Intn(len(opts))]
					m.open(i, j, n.i, n.j)
				}
			}
		}
	}
	for k := 0; k < 10; k++ {
		i, j := rng.Intn(mzCols-1), rng.Intn(mzRows-1)
		if rng.Intn(2) == 0 {
			m.right[j][i] = true
		} else {
			m.down[j][i] = true
		}
	}
	// the two clearings: every wall inside the 2x2 block falls
	for _, c := range [][2]int{m.a, m.b} {
		m.open(c[0], c[1], c[0]+1, c[1])
		m.open(c[0], c[1]+1, c[0]+1, c[1]+1)
		m.open(c[0], c[1], c[0], c[1]+1)
		m.open(c[0]+1, c[1], c[0]+1, c[1]+1)
	}
	m.pickGates(rng)
	return m
}

// pickGates chooses the shortcuts: closed walls between two cells whose way round is long (the longer the better), apart
// from each other and from the clearings.
func (m *mazeGrid) pickGates(rng *rand.Rand) {
	type cand struct {
		r    Rect
		detr int
	}
	var cs []cand
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			dd := m.dist(i, j)
			if i+1 < mzCols && !m.right[j][i] && !inClear(m, i, j) && !inClear(m, i+1, j) && dd[j][i+1] >= 12 {
				cs = append(cs, cand{R(mzOX+float64(3*i+3)*mzUnit, mzOY+float64(3*j+1)*mzUnit, mzUnit, 2*mzUnit), dd[j][i+1]})
			}
			if j+1 < mzRows && !m.down[j][i] && !inClear(m, i, j) && !inClear(m, i, j+1) && dd[j+1][i] >= 12 {
				cs = append(cs, cand{R(mzOX+float64(3*i+1)*mzUnit, mzOY+float64(3*j+3)*mzUnit, 2*mzUnit, mzUnit), dd[j+1][i]})
			}
		}
	}
	rng.Shuffle(len(cs), func(a, b int) { cs[a], cs[b] = cs[b], cs[a] })
	for _, c := range cs {
		if len(m.gates) >= mazeGates {
			break
		}
		ok := true
		for _, g := range m.gates {
			if math.Hypot(g.X-c.r.X, g.Y-c.r.Y) < 200 {
				ok = false
			}
		}
		if ok {
			m.gates = append(m.gates, c.r)
		}
	}
}

// gateRects: the hedges that are gates.
func (m *mazeGrid) gateRects() []Rect { return m.gates }

// open: the wall between two neighbour cells falls.
func (m *mazeGrid) open(i, j, ni, nj int) {
	switch {
	case ni == i+1 && nj == j:
		m.right[j][i] = true
	case ni == i-1 && nj == j:
		m.right[j][ni] = true
	case nj == j+1 && ni == i:
		m.down[j][i] = true
	case nj == j-1 && ni == i:
		m.down[nj][i] = true
	}
}

// isOpen: is there a passage between two neighbour cells?
func (m *mazeGrid) isOpen(i, j, ni, nj int) bool {
	switch {
	case ni == i+1 && nj == j:
		return m.right[j][i]
	case ni == i-1 && nj == j:
		return m.right[j][ni]
	case nj == j+1 && ni == i:
		return m.down[j][i]
	case nj == j-1 && ni == i:
		return m.down[nj][i]
	}
	return false
}

// degree: how many passages a cell has.
func (m *mazeGrid) degree(i, j int) int {
	n := 0
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		ni, nj := i+d[0], j+d[1]
		if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && m.isOpen(i, j, ni, nj) {
			n++
		}
	}
	return n
}

// units: the 16 px unit grid, true = hedge. Cell (i,j) is the 2x2 units (3i+1..3i+2, 3j+1..3j+2); the units at the
// multiples of 3 are the walls between cells.
func (m *mazeGrid) units() [mzUH][mzUW]bool {
	var u [mzUH][mzUW]bool
	for v := range u {
		for x := range u[v] {
			u[v][x] = true
		}
	}
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			for dv := 1; dv <= 2; dv++ {
				for dx := 1; dx <= 2; dx++ {
					u[3*j+dv][3*i+dx] = false
				}
			}
			if i+1 < mzCols && m.right[j][i] {
				u[3*j+1][3*i+3], u[3*j+2][3*i+3] = false, false
			}
			if j+1 < mzRows && m.down[j][i] {
				u[3*j+3][3*i+1], u[3*j+3][3*i+2] = false, false
			}
		}
	}
	for _, c := range [][2]int{m.a, m.b} { // the pillar in the middle of a clearing falls too
		u[3*c[1]+3][3*c[0]+3] = false
	}
	return u
}

// unitsOpen: the units with every gate open (the gates are walls of their own, maze_level.go).
func (m *mazeGrid) unitsOpen() [mzUH][mzUW]bool {
	u := m.units()
	for _, r := range m.gates {
		for ux := int((r.X - mzOX) / mzUnit); ux < int((r.X+r.W-mzOX)/mzUnit); ux++ {
			for uy := int((r.Y - mzOY) / mzUnit); uy < int((r.Y+r.H-mzOY)/mzUnit); uy++ {
				u[uy][ux] = false
			}
		}
	}
	return u
}

// cellRect: the corridor square of cell (i,j) in screen pixels.
func mazeCellRect(i, j int) Rect {
	return R(mzOX+float64(3*i+1)*mzUnit, mzOY+float64(3*j+1)*mzUnit, 2*mzUnit, 2*mzUnit)
}

// mazeCellCentre: the middle of a cell.
func mazeCellCentre(i, j int) Vec {
	r := mazeCellRect(i, j)
	return Vec{r.X + r.W/2, r.Y + r.H/2}
}

// mazeCellAt: the cell under a point (-1,-1 when it is on a hedge or outside).
func mazeCellAt(p Vec) (int, int) {
	ux, uy := int((p.X-mzOX)/mzUnit), int((p.Y-mzOY)/mzUnit)
	if p.X < mzOX || p.Y < mzOY || ux >= mzUW || uy >= mzUH {
		return -1, -1
	}
	if ux%3 == 0 || uy%3 == 0 {
		return -1, -1
	}
	return ux / 3, uy / 3
}

// mazeRects: the hedge units merged into rectangles (screen pixels). A row run is merged with the identical run of the
// row below, so a straight hedge of any length is one rectangle.
func (m *mazeGrid) mazeRects() []Rect {
	u := m.unitsOpen()
	type run struct{ x0, x1 int }
	var out []Rect
	open := map[run]int{} // run -> index in out (still growing downwards)
	for v := 0; v < mzUH; v++ {
		now := map[run]int{}
		x := 0
		for x < mzUW {
			if !u[v][x] {
				x++
				continue
			}
			x0 := x
			for x < mzUW && u[v][x] {
				x++
			}
			r := run{x0, x}
			if k, ok := open[r]; ok {
				out[k].H += mzUnit
				now[r] = k
			} else {
				out = append(out, R(mzOX+float64(x0)*mzUnit, mzOY+float64(v)*mzUnit, float64(x-x0)*mzUnit, mzUnit))
				now[r] = len(out) - 1
			}
		}
		open = now
	}
	return out
}

// mazeDist: the walking distance in CELLS from a cell to every other (-1 = not reached), through the open passages.
func (m *mazeGrid) dist(i0, j0 int) [mzRows][mzCols]int {
	var d [mzRows][mzCols]int
	for j := range d {
		for i := range d[j] {
			d[j][i] = -1
		}
	}
	d[j0][i0] = 0
	q := [][2]int{{i0, j0}}
	for h := 0; h < len(q); h++ {
		c := q[h]
		for _, dd := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			ni, nj := c[0]+dd[0], c[1]+dd[1]
			if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && d[nj][ni] < 0 && m.isOpen(c[0], c[1], ni, nj) {
				d[nj][ni] = d[c[1]][c[0]] + 1
				q = append(q, [2]int{ni, nj})
			}
		}
	}
	return d
}

// mazeCheck: every cell can be reached from the entrance (so the exit too, and nobody can be shut in). Returns "" when
// the maze is fine, else what is wrong.
func (m *mazeGrid) check() string {
	d := m.dist(m.a[0], m.a[1])
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			if d[j][i] < 0 {
				return "a cell cannot be reached"
			}
		}
	}
	if d[m.b[1]][m.b[0]] < 8 {
		return "the exit is too near the entrance"
	}
	return ""
}
