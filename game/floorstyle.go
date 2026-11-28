package game

// ---------------------------------------------------------------------------
// floorstyle.go: the dance floors ("dance" Floor kind) of the parties. Ten pictures, one per theme, that move to the
// BPM of the music (the genre of the party, partystyle.go). The DISCO SETENTERA keeps its own floor (disco70.go).
//
//   - the style of each party is a table by Def.Icon (floorStyleOf): no two parties that follow each other in the
//     campaign share it; "default" for the rest
//   - 30 % of the parties roll the alternative style of the same party, with OWN dice (floorDice, never g.rng)
//   - cached: the grid of a floor (distances, angles, noise) is made once per party; a frame only recolours cells
//   - small palettes, no antialiasing, integer cells: legible under the time of day and the lights of the music style
// ---------------------------------------------------------------------------

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	fsTiles   = "tiles"   // wave of tiles
	fsEQ      = "eq"      // equalizer bars
	fsRipple  = "ripple"  // rings from the centre
	fsVinyl   = "vinyl"   // spinning record
	fsHearts  = "hearts"  // hearts and stars that beat
	fsPad     = "pad"     // dance-pad arrows
	fsMirror  = "mirror"  // mirror ball diamonds
	fsChecker = "checker" // chess board that flips
	fsLava    = "lava"    // liquid neon bands
	fsWood    = "wood"    // planks with moving spots
)

var floorStyles = []string{fsTiles, fsEQ, fsRipple, fsVinyl, fsHearts, fsPad, fsMirror, fsChecker, fsLava, fsWood}

// floorStyleTable: the style of each campaign party by Def.Icon. Neighbours in campaign.go never repeat
// (retired parties: disco, cinema, are skipped). TestFloorStyleNoRepeat.
var floorStyleTable = map[string]string{
	"house": fsTiles, "beach": fsLava, // "beach": MIAMI BEACH (v1.7.0: the neon bands of Ocean Drive)
	"neon": fsChecker, "ranch": fsMirror, "bull": fsChecker, "eiffel": fsHearts,
	"alcala": fsWood, "boat": fsRipple, "funfair": fsLava, "stadium": fsEQ, "disco": fsLava, "festival": fsChecker,
	"skate": fsVinyl, "grave": fsWood, "cinema": fsChecker, "guadalajara": fsTiles, "circuit": fsEQ, "snow": fsMirror,
	"roof": fsEQ, "casino": fsWood, "highway": fsLava, "italy": fsHearts, "train": fsChecker, "cake": fsWood, // "cake": the OKTOBERFEZT (its plank platform)
	"hockey": fsMirror, "pirate": fsWood, "station": fsPad, "maze": fsTiles, "wally": fsRipple, "royale": fsVinyl, "hunted": fsHearts,
}

// floorStyleAlt: the style of the 30 % (always another one, also of the same mood).
var floorStyleAlt = map[string]string{
	fsTiles: fsRipple, fsEQ: fsLava, fsRipple: fsMirror, fsVinyl: fsEQ, fsHearts: fsTiles, fsPad: fsLava,
	fsMirror: fsRipple, fsChecker: fsTiles, fsLava: fsPad, fsWood: fsVinyl,
}

const floorAltChance = 0.30

func floorStyleOf(icon string) string {
	if s, ok := floorStyleTable[icon]; ok {
		return s
	}
	return fsTiles // default
}

var (
	floorRng  *rand.Rand
	floorSeed int64 // tests: non-zero = deterministic dice
)

func floorDice() *rand.Rand {
	if floorRng == nil {
		sd := floorSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		floorRng = rand.New(rand.NewSource(sd))
	}
	return floorRng
}

func floorPick(icon string, r *rand.Rand) string {
	s := floorStyleOf(icon)
	if r.Float64() < floorAltChance {
		return floorStyleAlt[s]
	}
	return s
}

var floorPals = map[string][]uint32{
	fsTiles:   {0x8a2f5a, 0x2f4e8a, 0x2f7a62, 0x8a7a2f, 0x5e2f8a},
	fsEQ:      {0x2faa4a, 0xd0b830, 0xd04030, 0x2a6a3a, 0x203040},
	fsRipple:  {0x2f6ab8, 0x2fa0b0, 0x7a4ab8, 0xb04a8a, 0x1a2a4a},
	fsVinyl:   {0x1c1c24, 0x2c2c38, 0xd04a4a, 0xe0c040, 0x8890a0},
	fsHearts:  {0xd04a7a, 0xe0a030, 0x9a4ad0, 0x40b0c0, 0x2a1830},
	fsPad:     {0xd04a8a, 0x30b0d0, 0x40c060, 0xe0c030, 0x1a1830},
	fsMirror:  {0x30406a, 0x6a8ad0, 0xc0d0f0, 0x8a6ac0, 0x141a30},
	fsChecker: {0x2f4a8a, 0xd8d8e4, 0x8a2f3a, 0x30406a, 0x15121f},
	fsLava:    {0x3a1a6a, 0x8a2a8a, 0xd0408a, 0xe08a40, 0x20103a},
	fsWood:    {0x6a4224, 0x7e5230, 0xd0b050, 0x50a0c0, 0xb05070},
}

// floorGrid: what never changes in a floor (made once).
type floorGrid struct {
	r          Rect
	cols, rows int
	d, a       []float32 // distance to the centre (cells) and angle
	h          []uint8   // noise
}

const floorCell = 8

func newFloorGrid(r Rect) *floorGrid {
	cols, rows := int(math.Ceil(r.W/floorCell)), int(math.Ceil(r.H/floorCell))
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	fg := &floorGrid{r: r, cols: cols, rows: rows, d: make([]float32, cols*rows), a: make([]float32, cols*rows), h: make([]uint8, cols*rows)}
	cx, cy := float64(cols)/2, float64(rows)/2
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			i := y*cols + x
			fg.d[i] = float32(math.Hypot(dx, dy))
			fg.a[i] = float32(math.Atan2(dy, dx))
			fg.h[i] = uint8((x*73856093 ^ y*19349663) >> 3 & 255)
		}
	}
	return fg
}

// floorFX: the cache of the party being played.
type floorFX struct {
	lvl    *Level
	style  string
	grids  map[int]*floorGrid
	icon   string
	pal    []uint32
	rgbs   [][]color.RGBA // pal x 8 brightness steps (no shade() per cell)
	frames int
}

var floorState floorFX

func (fx *floorFX) setup(l *Level) {
	*fx = floorFX{lvl: l, grids: map[int]*floorGrid{}}
	fx.icon = l.Def.Icon
	fx.style = floorPick(fx.icon, floorDice())
	fx.build()
}

func (fx *floorFX) build() {
	fx.pal = floorPals[fx.style]
	if fx.style == fsChecker && fx.icon == "festival" {
		fx.pal = []uint32{0x2a4ab8, 0xe8ecf4, 0x20346a, 0x9aa8c8, 0x15121f} // police: blue and white
	}
	fx.rgbs = make([][]color.RGBA, len(fx.pal))
	for i, p := range fx.pal {
		for s := 0; s < 16; s++ {
			fx.rgbs[i] = append(fx.rgbs[i], capLum(shade(rgb(p), float64(s)/12), floorLumCap)) // never glaring (lightsoft.go)
		}
	}
}

func (fx *floorFX) col(i int, br float64) color.RGBA {
	n := len(fx.pal)
	i = ((i % n) + n) % n
	s := int(br*12 + 0.5)
	if s < 0 {
		s = 0
	}
	if s > 15 {
		s = 15
	}
	return fx.rgbs[i][s]
}

var bpmOverride float64 // tests

func floorBPM(g *Game) float64 {
	if bpmOverride > 0 {
		return bpmOverride
	}
	if g.lvl != nil {
		if b := g.partyGenre().bpm; b > 0 {
			return b
		}
	}
	return discoBPM(g)
}

// pad / hearts masks, 4x4 and 5x5
var padMasks = [4]string{"0110111101100110", "0110011011110110", "0010111111110010", "0100111111110100"}
var heartMask = "0101011111111110111000100"
var starMask = "0010011111011100111010001"

func maskAt(m string, w, x, y int) bool { return m[y*w+x] == '1' }

// floorCellColor: colour of cell (x, y). beat: beats of the music; kick: 0..1 pulse of the beat.
func (fx *floorFX) cell(fg *floorGrid, x, y int, beat, kick float64) (c color.RGBA, gap bool) {
	i := y*fg.cols + x
	d, a, h := float64(fg.d[i]), float64(fg.a[i]), int(fg.h[i])
	bi := int(beat)
	switch fx.style {
	case fsEQ:
		hh := float64((x/2*37+11)%100) / 100
		hgt := 0.22 + 0.7*math.Abs(math.Sin(beat*math.Pi*(0.5+hh*0.5)+hh*6))*(0.65+0.35*kick)
		fr := float64(fg.rows-1-y) / float64(fg.rows)
		if x%2 == 1 && fg.cols > 3 { // gap between bars
			return fx.col(4, 0.5), false
		}
		if fr < hgt {
			k := 0
			if fr > 0.6 {
				k = 2
			} else if fr > 0.35 {
				k = 1
			}
			return fx.col(k, 0.95), true
		}
		return fx.col(3, 0.3), true
	case fsRipple:
		v := math.Sin(d*0.9 - beat*math.Pi)
		br := 0.3 + 0.45*math.Max(0, v)
		if d < 3 {
			br += 0.25 * kick
		}
		return fx.col(int(d/3+beat/2), br), false
	case fsVinyl:
		R := float64(minInt(fg.cols, fg.rows)) / 2
		if d > R {
			return fx.col(4, 0.18), false
		}
		if d < R*0.28 {
			if d < 1.2 {
				return fx.col(4, 0.3), false
			}
			return fx.col(2+bi/8%2, 0.85+0.1*kick), false
		}
		br := 0.45 + 0.12*float64(int(d)%2)
		rot := math.Mod(beat*0.7, 2*math.Pi)
		df := math.Abs(math.Remainder(a-rot, math.Pi))
		if df < 0.35 {
			br += 0.3 + 0.2*kick
		}
		return fx.col(1, br), false
	case fsHearts:
		bx, by := x/5, y/5
		bh := (bx*31 + by*17) % 7
		m := heartMask
		if bh%2 == 1 {
			m = starMask
		}
		on := maskAt(m, 5, x%5, y%5)
		ph := math.Sin(beat*math.Pi + float64(bh))
		if on {
			return fx.col(bh/2, 0.6+0.25*math.Max(0, ph)+0.15*kick), false
		}
		return fx.col(4, 0.35), false
	case fsPad:
		bx, by := x/4, y/4
		dir := (bx + by*2) % 4
		on := maskAt(padMasks[dir], 4, x%4, y%4)
		lit := (bx*2+by*3+bi)%7 == 0
		switch {
		case on && lit:
			return fx.col(dir, 1.0-0.2*(1-kick)), false
		case on:
			return fx.col(dir, 0.3), false
		}
		return fx.col(4, 0.35), false
	case fsMirror:
		sx, sy := int(beat*2), int(beat*1.3)
		u, v := (x+sx)%6-3, (y-sy+60)%6-3
		if absI(u)+absI(v) < 3 {
			return fx.col(1+((x+sx)/6+(y-sy+60)/6)%3, 0.75+0.25*kick), false
		}
		return fx.col(0, 0.3+float64(h%3)*0.04), false
	case fsChecker:
		p := (x/2 + y/2 + bi) % 2
		if p == 0 {
			return fx.col(0, 0.75+0.2*kick), false
		}
		return fx.col(1, 0.62+0.2*kick), false
	case fsWood:
		pl := y / 2
		br := 0.62 + 0.06*float64((pl*5+h/64)%3)
		if y%2 == 1 {
			br -= 0.05
		}
		if (x+pl*3)%7 == 0 && y%2 == 0 { // plank ends
			br -= 0.15
		}
		return fx.col(pl%2, br+0.08*kick), false
	case fsLava:
		v := math.Sin(float64(x)*0.35+beat*0.8) + math.Sin(float64(y)*0.3-beat*0.6) + math.Sin(float64(x+y)*0.2+beat*0.5)
		band := int((v + 3) / 6 * 5)
		return fx.col(band, 0.55+0.1*float64(band)+0.2*kick), false
	}
	// tiles
	v := math.Sin(beat*math.Pi - float64(x+y)*0.6)
	return fx.col((x+y)/3, 0.5+0.28*v+0.2*kick), true
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// drawFloorStyle paints one "dance" floor.
func (g *Game) drawFloorStyle(dst *ebiten.Image, f Floor) {
	fx := &floorState
	if fx.lvl != g.lvl {
		fx.setup(g.lvl)
	}
	r := sr(f.R)
	key := int(f.R.X)*7919 + int(f.R.Y)*104729 + int(f.R.W)
	fg := fx.grids[key]
	if fg == nil || fg.r != f.R {
		fg = newFloorGrid(f.R)
		fx.grids[key] = fg
	}
	beat := discoBeat(g.time, floorBPM(g))
	kick, _ := discoPulse(beat)
	ox, oy := r.X+g.camI.X, r.Y+g.camI.Y
	fx.frames++
	for y := 0; y < fg.rows; y++ {
		h := math.Min(floorCell, r.H-float64(y*floorCell))
		for x := 0; x < fg.cols; x++ {
			w := math.Min(floorCell, r.W-float64(x*floorCell))
			c, gap := fx.cell(fg, x, y, beat, kick)
			if gap {
				fillRect(dst, ox+float64(x*floorCell), oy+float64(y*floorCell), w-1, h-1, c)
			} else {
				fillRect(dst, ox+float64(x*floorCell), oy+float64(y*floorCell), w, h, c)
			}
		}
	}
	if fx.style == fsWood { // moving round spots over the planks
		for k := 0; k < 3; k++ {
			t := beat*0.18 + float64(k)*2.1
			cx := r.W/2 + r.W/3*math.Sin(t)
			cy := r.H/2 + r.H/3*math.Cos(t*1.3+float64(k))
			rad := math.Max(10, math.Min(r.W, r.H)/5)
			s := fx.col(2+k%2, 0.9)
			s = color.RGBA{s.R * 70 / 255, s.G * 70 / 255, s.B * 70 / 255, 70} // premultiplied
			for yy := -rad; yy <= rad; yy += 2 {
				half := math.Floor(math.Sqrt(rad*rad - yy*yy))
				fillRect(dst, ox+math.Round(cx-half), oy+math.Round(cy+yy), math.Round(2*half), 2, s)
			}
		}
	}
}
