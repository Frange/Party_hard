package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BLOOD ON THE BARS (v1.9.214). When the screen is not 16:10 the canvas leaves a bar at each side (16:9) or above and
// below (4:3). Blood falls down those bars while the party goes on, more of it the more people have died, and it stays:
// runs on the way down, blots, and a puddle that grows at the foot. It is cleaned when another party starts.
//
// It is painted by software, one picture per bar in canvas pixels (scaled up with nearest by finalscreen.go), only
// outside the canvas: never over the game or its texts. Off with SANGRE: NO (or the ambient blood off), frozen while
// the party is paused (the tick is only called from updatePlay), own dice (never g.rng).
// ---------------------------------------------------------------------------

const (
	edgeBars    = 4   // left, right, top, bottom
	edgeMin     = 8   // a narrower bar (canvas px) gets nothing
	edgeMax     = 480 // the widest / tallest picture of a bar is capped at this on its short side
	edgeDrops   = 40  // drops falling at once
	edgeFull    = 60  // deaths at which the rain is at its heaviest
	edgePoolMax = 56  // canvas px of the deepest puddle
	edgeSeed    = 21407
)

type edgeDrop struct {
	x, y, v float64
	w       int
	smear   float64 // chance of leaving a mark on each row it passes
}

type edgeBar struct {
	w, h  int
	marks *image.RGBA // what stays
	pool  []float64   // depth of the puddle, per column
	drops []edgeDrop
	pic   *image.RGBA // marks + puddle + drops: what is shown
	img   *ebiten.Image
	dirty bool // pic changed since it was uploaded
}

type edgeBlood struct {
	bars    [edgeBars]edgeBar
	rng     *rand.Rand
	live    bool
	level   int
	lastT   float64
	deaths  int
	pending int
	spawnT  float64
}

var (
	edgeInk   = color.RGBA{0xa4, 0x12, 0x18, 255}
	edgeTrail = color.RGBA{0x62, 0x09, 0x0e, 235}
	edgeDeep  = color.RGBA{0x50, 0x06, 0x0a, 255}
)

// edgeOn: the bars show blood now.
func (g *Game) edgeOn() bool {
	if !bloodOn() || thumbMode || g.lvl == nil || g.isHell() {
		return false
	}
	if g.mode != ModePlay && g.mode != ModeLose {
		return false
	}
	return g.ambBlood.demo > 0 || ambientBloodPref
}

// setSizes gives each bar its size in canvas pixels (0 = no bar). A bar that changes size starts clean and takes the
// blood of the deaths so far at once.
func (e *edgeBlood) setSizes(sizes [edgeBars]image.Point) {
	for i := range e.bars {
		b := &e.bars[i]
		w, h := sizes[i].X, sizes[i].Y
		if w < edgeMin || h < edgeMin {
			w, h = 0, 0
		}
		w, h = minI(w, 1200), minI(h, 1200)
		if i < 2 {
			w = minI(w, edgeMax)
		} else {
			h = minI(h, edgeMax)
		}
		if w == b.w && h == b.h {
			continue
		}
		if b.img != nil {
			b.img.Deallocate()
		}
		*b = edgeBar{w: w, h: h}
		if w == 0 {
			continue
		}
		b.marks = image.NewRGBA(image.Rect(0, 0, w, h))
		b.pic = image.NewRGBA(image.Rect(0, 0, w, h))
		b.pool = make([]float64, w)
		b.drops = make([]edgeDrop, 0, edgeDrops)
		b.dirty = true
		if e.deaths > 0 {
			e.pour(b, e.deaths/2+1)
		}
	}
}

// restart: another party: clean bars.
func (e *edgeBlood) restart() {
	e.live, e.deaths, e.pending, e.spawnT = false, 0, 0, 0
	for i := range e.bars {
		b := &e.bars[i]
		if b.w == 0 {
			continue
		}
		clear(b.marks.Pix)
		clear(b.pic.Pix)
		clear(b.pool)
		b.drops = b.drops[:0]
		b.dirty = true
	}
}

func (e *edgeBlood) dice() *rand.Rand {
	if e.rng == nil {
		e.rng = rand.New(rand.NewSource(edgeSeed))
	}
	return e.rng
}

// edgeTick: one frame of a party that is not paused (updatePlay).
func (g *Game) edgeTick(dt float64) {
	e := &g.edge
	if !g.edgeOn() {
		return
	}
	d := g.bloodDeaths()
	if !e.live || e.level != g.levelIdx || g.time < e.lastT || d < e.deaths {
		e.restart()
		e.live, e.level = true, g.levelIdx
		if g.ambBlood.demo > 0 { // -blooddemo: the bars already stained, and drops falling
			for i := range e.bars {
				if e.bars[i].w > 0 {
					e.pour(&e.bars[i], d/2+1)
				}
			}
			e.deaths, e.pending = d, d/3
		}
	}
	e.lastT = g.time
	if d > e.deaths {
		e.pending = minI(e.pending+d-e.deaths, 200)
		e.deaths = d
	}
	e.step(dt)
}

func (e *edgeBlood) step(dt float64) {
	n := 0
	for i := range e.bars {
		if e.bars[i].w > 0 {
			n++
		}
	}
	if n == 0 {
		e.pending = 0
		return
	}
	r := e.dice()
	heat := clampF(float64(e.deaths)/edgeFull, 0, 1)
	e.spawnT -= dt
	if e.spawnT <= 0 {
		switch {
		case e.pending > 0: // a new death
			e.pending--
			e.spawn(true)
			e.spawnT = 0.05 + r.Float64()*0.12
		case e.deaths > 0: // and the rain that stays: faster the more have died
			e.spawn(false)
			e.spawnT = (1.8 - 1.65*heat) * (0.6 + r.Float64()*0.8)
		}
	}
	for i := range e.bars {
		if b := &e.bars[i]; b.w > 0 {
			e.fall(b, dt)
		}
	}
}

// spawn: a drop at the top of a bar (more often the bigger bars); a death also leaves a blot somewhere on it.
func (e *edgeBlood) spawn(death bool) {
	r := e.dice()
	total := 0
	for _, b := range e.bars {
		total += b.w * b.h
	}
	if total == 0 {
		return
	}
	at := r.Intn(total)
	for i := range e.bars {
		b := &e.bars[i]
		if at -= b.w * b.h; at >= 0 || b.w == 0 {
			continue
		}
		if death && r.Intn(3) == 0 {
			e.blot(b, r.Intn(b.w), r.Intn(b.h), 1+r.Intn(3))
		}
		if len(b.drops) < edgeDrops {
			w := 1
			if death && r.Intn(5) < 2 {
				w = 2
			}
			b.drops = append(b.drops, edgeDrop{x: float64(r.Intn(maxI(b.w-w, 1))), y: -4, v: 40 + r.Float64()*130, w: w, smear: 0.25 + r.Float64()*0.7})
		}
		return
	}
}

// pour paints at once the stains of n drops that have already fallen.
func (e *edgeBlood) pour(b *edgeBar, n int) {
	r := e.dice()
	for k := 0; k < minI(n, edgeFull); k++ {
		x := r.Intn(b.w)
		to := b.h
		if r.Intn(3) > 0 {
			to = r.Intn(b.h)
		}
		for y := r.Intn(maxI(to/2, 1)); y < to; y++ {
			if r.Intn(4) > 0 {
				edgeRect(b.marks, x, y, 1, 1, edgeTrail)
			}
		}
		e.blot(b, x, to-2, 1+r.Intn(2))
		e.fill(b, x, 4+r.Intn(5))
		if r.Intn(2) == 0 {
			e.blot(b, r.Intn(b.w), r.Intn(b.h), 1+r.Intn(3))
		}
	}
	b.dirty = true
}

func (e *edgeBlood) blot(b *edgeBar, x, y, rad int) {
	r := e.dice()
	for dy := -rad; dy <= rad; dy++ {
		w := int(math.Round(math.Sqrt(float64(rad*rad - dy*dy))))
		edgeRect(b.marks, x-w, y+dy, 2*w+1, 1, edgeTrail)
	}
	for k := 0; k < 3; k++ {
		edgeRect(b.marks, x+r.Intn(4*rad+5)-2*rad-2, y+r.Intn(4*rad+5)-2*rad-2, 1, 1, edgeTrail)
	}
	b.dirty = true
}

// fill: amount of blood lands at column x of the puddle and spreads to its sides.
func (e *edgeBlood) fill(b *edgeBar, x, amount int) {
	top := math.Min(edgePoolMax, float64(b.h)/3)
	spread := 7
	for dx := -spread; dx <= spread; dx++ {
		if i := x + dx; i >= 0 && i < b.w {
			b.pool[i] = math.Min(top, b.pool[i]+float64(amount)*0.16*(1-math.Abs(float64(dx))/float64(spread+1)))
		}
	}
	b.dirty = true
}

func (e *edgeBlood) fall(b *edgeBar, dt float64) {
	r := e.dice()
	live := b.drops[:0]
	for _, d := range b.drops {
		y0 := d.y
		d.v = math.Min(d.v+60*dt, 240)
		d.y += d.v * dt
		x := int(d.x)
		floor := float64(b.h) - b.pool[minI(x, b.w-1)]
		for y := int(math.Floor(y0)); y < int(math.Floor(math.Min(d.y, floor))); y++ {
			if r.Float64() < d.smear {
				edgeRect(b.marks, x, y-5, 1, 1, edgeTrail)
			}
		}
		if d.y >= floor {
			e.fill(b, x, 3+2*d.w)
			if r.Intn(3) == 0 {
				edgeRect(b.marks, x-3-r.Intn(4), int(floor)-1-r.Intn(5), 2, 1, edgeInk)
			}
			continue
		}
		live = append(live, d)
		b.dirty = true
	}
	b.drops = live
}

// compose paints pic: the marks, the puddle and the drops on their way.
func (b *edgeBar) compose() {
	copy(b.pic.Pix, b.marks.Pix)
	for x, depth := range b.pool {
		if h := int(math.Round(depth)); h > 0 {
			edgeRect(b.pic, x, b.h-h, 1, h, edgeDeep)
			edgeRect(b.pic, x, b.h-h, 1, 1, edgeInk)
		}
	}
	for _, d := range b.drops {
		x, y := int(d.x), int(math.Round(d.y))
		edgeRect(b.pic, x, y-6, d.w, 5, edgeTrail)
		edgeRect(b.pic, x, y-1, d.w, 3, edgeInk)
	}
}

// picture: the image of the bar, uploaded only when it changed.
func (b *edgeBar) picture() *ebiten.Image {
	if b.w == 0 {
		return nil
	}
	if b.img == nil {
		b.img, b.dirty = ebiten.NewImage(b.w, b.h), true
	}
	if b.dirty {
		b.compose()
		b.img.WritePixels(b.pic.Pix)
		b.dirty = false
	}
	return b.img
}

func edgeRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	r := image.Rect(x, y, x+w, y+h).Intersect(img.Rect)
	for j := r.Min.Y; j < r.Max.Y; j++ {
		o := img.PixOffset(r.Min.X, j)
		for i := r.Min.X; i < r.Max.X; i++ {
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = premulByte(c.R, c.A), premulByte(c.G, c.A), premulByte(c.B, c.A), c.A
			o += 4
		}
	}
}

func premulByte(v, a uint8) uint8 { return uint8(int(v) * int(a) / 255) }
