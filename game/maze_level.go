package game

import (
	"image"
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LABERINTONTO (v1.9.3): the LevelDef of the hedge maze (the generator is maze_gen.go, the rules maze_play.go, the fog
// maze_fog.go, the crowd that hunts you chase_crowd.go). It is a NORMAL party of the list (a trophy, a medal, the album,
// the 100 %): index mazeIdx, icon "maze", between the FIESTA EN LA AZOTEA and the BARCO PIRATA of the list (row 21 of 26), never next to a
// party with a boss. The campaign holds ONE definition (mazeLevel, built once with a seed); every time the party is loaded
// loadLevel asks g.mazeFresh for a NEW one (a new seed, a new maze, a new background), so the maze is never the same twice.
//
// The map: the maze fills the screen (960x540): hedges of 16 px, corridors of 32 px. Clearing A (bottom left) is the
// entrance and the Start; clearing B (top right) is the exit, where the DJ plays on his stage. Everything outside the
// corridors is solid (WallVoid: painted, not drawn by the wall drawer) so nobody can leave the maze.
// ---------------------------------------------------------------------------

const (
	mazeTitle = "LABERINTONTO"
	mazeIcon  = "maze"
	mazeIdx   = 27 // its place in campaignLevels (the space station moved from 27 to 28: CampaignRev 8)
)

// mazeLevel: the definition the campaign keeps (a seed of its own; loadLevel builds a fresh one every party).
func mazeLevel() *LevelDef { return mazeDef(newMaze(mazeSeedNext())) }

// mazeDef: the party of one maze.
func mazeDef(m *mazeGrid) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: mazeTitle, Intro: "Setos, niebla y todo el mundo contra ti. Mata al DJ de la salida.",
		W: 960, H: 540, Sky: "none", Police: "none", Day: true,
		Guests: 44, CellSize: 16,
		CarFrom: Vec{-80, 520}, CarTo: Vec{-40, 520},
	}
	d.Floors = []Floor{F(0, 0, 960, 540, "dirt")}
	var ws []Wall
	for _, r := range m.mazeRects() {
		ws = append(ws, Wall{r, WallVoid})
	}
	// the border: outside the hedges nobody walks
	for _, r := range []Rect{R(0, 0, 960, mzOY), R(0, mzOY+mzUH*mzUnit, 960, 540-mzOY-mzUH*mzUnit), R(0, 0, mzOX, 540), R(mzOX+mzUW*mzUnit, 0, 960-mzOX-mzUW*mzUnit, 540)} {
		ws = append(ws, Wall{r, WallVoid})
	}
	for _, r := range m.gates { // the shortcuts: closed hedges of their own (maze_play.go opens them)
		ws = append(ws, Wall{r, WallVoid})
	}
	d.Walls = ws
	d.maze = m
	a := mazeClearCentre(m.a)
	b := mazeClearCentre(m.b)
	d.Start = a
	// the DJ: his table on the top row of clearing B, he stands behind it (the player hits him from the front)
	// the two places to poison (every party has exactly two, far apart, one near the DJ: poisonspots.go): a punch bowl at the
	// front of his stage and another in the entrance clearing; both inside a clearing, so no corridor is ever closed
	d.Props = []PropInst{{Kind: "dj", X: b.X, Y: mzOY + 44}, {Kind: "bowl", X: b.X - 18, Y: mzOY + 72}, {Kind: "bowl", X: a.X + 22, Y: a.Y - 16}}
	d.Performers = []Perf{{Vec{b.X, mzOY + 28}, "dj", DirDown}}
	// where the guests wander: every corridor square
	for j := 0; j < mzRows; j++ {
		for i := 0; i < mzCols; i++ {
			c := mazeCellRect(i, j)
			if (i >= m.a[0] && i <= m.a[0]+1 && j >= m.a[1] && j <= m.a[1]+1) || (i >= m.b[0] && i <= m.b[0]+1 && j >= m.b[1] && j <= m.b[1]+1) {
				continue // nobody starts in the clearings: A is yours, B is the DJ's
			}
			d.Roam = append(d.Roam, R(c.X+4, c.Y+4, c.W-8, c.H-8))
		}
	}
	d.Guards = mazeGuardRoutes(m)
	d.PaintBG = func() *ebiten.Image { return mazeBG(m) }
	return d
}

// mazeClearCentre: the middle of a 2x2 clearing given its top-left cell.
func mazeClearCentre(c [2]int) Vec {
	r0, r1 := mazeCellRect(c[0], c[1]), mazeCellRect(c[0]+1, c[1]+1)
	return Vec{(r0.X + r1.X + r1.W) / 2, (r0.Y + r1.Y + r1.H) / 2}
}

// mazeZoneOf: the wave (0..mazeZones-1) of a cell: how far it is from the entrance along the corridors, in quarters.
const mazeZones = 4

func (m *mazeGrid) zoneOf(i, j int, d *[mzRows][mzCols]int, maxD int) int {
	if d[j][i] < 0 {
		return mazeZones - 1
	}
	z := d[j][i] * mazeZones / (maxD + 1)
	return minI(mazeZones-1, z)
}

// mazeGuardRoutes: four short patrols in the three far waves: two cells that are a few steps apart along a corridor.
func mazeGuardRoutes(m *mazeGrid) [][]Vec {
	rng := rand.New(rand.NewSource(m.seed ^ 0x6a09e667))
	d := m.dist(m.a[0], m.a[1])
	maxD := 0
	for j := range d {
		for i := range d[j] {
			maxD = maxI(maxD, d[j][i])
		}
	}
	var routes [][]Vec
	for tries := 0; tries < 400 && len(routes) < 4; tries++ {
		i, j := rng.Intn(mzCols), rng.Intn(mzRows)
		z := m.zoneOf(i, j, &d, maxD)
		if z < 1 || z != 1+len(routes)%3 || inClear(m, i, j) {
			continue
		}
		// walk 4 steps along the passages
		ci, cj := i, j
		for s := 0; s < 4; s++ {
			var opts [][2]int
			for _, dd := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				ni, nj := ci+dd[0], cj+dd[1]
				if ni >= 0 && nj >= 0 && ni < mzCols && nj < mzRows && m.isOpen(ci, cj, ni, nj) && !inClear(m, ni, nj) {
					opts = append(opts, [2]int{ni, nj})
				}
			}
			if len(opts) == 0 {
				break
			}
			o := opts[rng.Intn(len(opts))]
			ci, cj = o[0], o[1]
		}
		if ci == i && cj == j {
			continue
		}
		routes = append(routes, []Vec{mazeCellCentre(i, j), mazeCellCentre(ci, cj)})
	}
	return routes
}

// inClear: is the cell in one of the two clearings?
func inClear(m *mazeGrid, i, j int) bool {
	for _, c := range [][2]int{m.a, m.b} {
		if i >= c[0] && i <= c[0]+1 && j >= c[1] && j <= c[1]+1 {
			return true
		}
	}
	return false
}

// ---- the picture ------------------------------------------------------------------------------------------------

func mzHash(x, y int, s int64) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(s)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// mazeBG paints the maze seen from above: hedges (leafy green, light on top, a darker lip on the south and east side),
// dirt paths with the shadow of the hedge, the entrance and the DJ stage. Pixels only, no smoothing.
func mazeBG(m *mazeGrid) *ebiten.Image {
	return ebiten.NewImageFromImage(mazeBGImage(m, false))
}

// gatePatch: the hedge that closes a gate, cut from the picture with every gate shut.
func (m *mazeGrid) gatePatch(r Rect) *ebiten.Image {
	if m.closedImg == nil {
		m.closedImg = mazeBGImage(m, true)
	}
	return ebiten.NewImageFromImage(m.closedImg.SubImage(image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))))
}

func mazeBGImage(m *mazeGrid, closed bool) *image.RGBA {
	const W, H = 960, 540
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	u := m.unitsOpen()
	if closed {
		u = m.units()
	}
	hedgeAt := func(x, y int) bool {
		ux, uy := floorDiv(x-int(mzOX), int(mzUnit)), floorDiv(y-int(mzOY), int(mzUnit))
		if ux < 0 || uy < 0 || ux >= mzUW || uy >= mzUH {
			return true
		}
		return u[uy][ux]
	}
	hedgeGreens := [4]color.RGBA{rgb(0x2c6a2a), rgb(0x357a30), rgb(0x3f8a36), rgb(0x255a26)}
	dirt := [4]color.RGBA{rgb(0xb8915f), rgb(0xae8856), rgb(0xc29c6b), rgb(0xa5804f)}
	clearA, clearB := mazeClearRect(m.a), mazeClearRect(m.b)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			var c color.RGBA
			if hedgeAt(x, y) {
				n := mzHash(x/2, y/2, m.seed)
				c = hedgeGreens[n&3]
				if n>>8&15 == 0 { // a leaf highlight
					c = rgb(0x5aa84a)
				}
				if !hedgeAt(x, y-3) { // the top of the hedge catches the light
					c = mixc(c, rgb(0x7ac860), 0.45)
				}
				if !hedgeAt(x, y+3) || !hedgeAt(x+3, y) { // the lip on the shadow side
					c = shade(c, 0.62)
				}
				if n>>12&255 == 7 && hedgeAt(x, y-6) && hedgeAt(x, y+6) { // a flower now and then
					c = [3]color.RGBA{rgb(0xf08aa8), rgb(0xf0d85a), rgb(0xf4f0e8)}[(n>>20)%3]
				}
			} else {
				n := mzHash(x/2, y/2, m.seed^0x51)
				c = dirt[n&3]
				if n>>9&31 == 0 { // a pebble
					c = rgb(0x8a7048)
				}
				if hedgeAt(x, y-4) { // the hedge casts its shadow on the path
					c = shade(c, 0.78)
				}
				if clearA.Has(float64(x), float64(y)) { // the entrance: pale gravel with flagstones
					c = mixc(c, rgb(0xd8d0c0), 0.55)
					if ((x-int(clearA.X))/10+(y-int(clearA.Y))/10)%2 == 0 {
						c = shade(c, 0.94)
					}
				}
				if clearB.Has(float64(x), float64(y)) { // the DJ stage: dark boards and a pink edge
					c = mixc(rgb(0x7a5a9a), c, 0.1*float64(n&3))
					if x-int(clearB.X) < 2 || int(clearB.X+clearB.W)-x <= 2 || int(clearB.Y+clearB.H)-y <= 2 {
						c = rgb(0xe040a0)
					}
				}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// mazeClearRect: the 80x80 square of a clearing.
func mazeClearRect(c [2]int) Rect {
	r0, r1 := mazeCellRect(c[0], c[1]), mazeCellRect(c[0]+1, c[1]+1)
	return R(r0.X, r0.Y, r1.X+r1.W-r0.X, r1.Y+r1.H-r0.Y)
}
