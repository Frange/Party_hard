package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// AMBIENT BLOOD (v1.9.205; ALWAYS ON in the normal parties since v1.9.213, with more of it).
//
//  1. Every DEATH of a guest of the party (the "x" of BAJAS x/N: g.total - guests left) is ONE thin drop of blood that starts
//     above the top edge of the screen, at a random x, and falls at its own speed (bloodDrop). At most bloodMaxDrops at once
//     (the rest wait their turn), they never collide with anything and are drawn UNDER the HUD and the signs.
//  2. A FRAME OF BLOOD grows along the edges with the deaths (0 deaths: nothing; bloodFullAt or more: the whole frame): blots,
//     drips from the top and the sides, pools along the bottom and big splashes in the four CORNERS. It never goes more than
//     bloodInset px inwards. It is a function of the number of deaths only (deterministic), painted opaque, whole pixels, into
//     one fixed buffer uploaded once per death count and drawn see-through (bloodAlpha). It leaves the speech bubbles clear.
//  3. LEAKS (goteras): from the first death on, drips hang from the top edge (1 at first, bloodLeaks with many deaths) and each
//     one lets a bead swell and fall every few seconds, faster the more deaths. One drop per leak at most, fixed pool.
//
// It works in the normal parties of the campaign (1 and 2 players) and in the ROYALE crowd, never in the menus, the endings,
// the cinematics, EL INFIERNO (it has its own blood), thumbnails nor the duel of the last two of the ROYALE. It uses its own
// random generator (never g.rng) and changes nothing of the simulation. Pools are fixed (no allocation per frame).
//
// SWITCHES: SETTINGS "Mostrar sangre" (bloodOn(), blood_switch.go) and under it "Sangre ambiental" (ambientBloodPref,
// "ambient_blood" in settings.json, YES by default). Nothing to unlock and nothing in DEBUG. -blooddemo N pretends N deaths.
// ---------------------------------------------------------------------------

const (
	bloodMaxDrops  = 52   // death drops at once on screen
	bloodMaxPend   = 200  // deaths waiting for a free place
	bloodFullAt    = 60   // deaths at which the frame is complete (more deaths do not add more)
	bloodInset     = 40   // the frame never goes further than this from an edge (tested)
	bloodElems     = 470  // pieces of the frame along the edges
	bloodPerCorner = 9    // splashes of each corner
	bloodLeaks     = 10   // leaks hanging from the top edge (goteras)
	bloodLeakEvery = 6    // one more leak every so many deaths
	bloodAlpha     = 0.78 // see-through of the whole frame
	bloodSeed      = 20527
	bloodSwell     = 0.8 // seconds the bead of a leak takes to swell
	bloodSplatLen  = 0.9 // seconds a splash stays
)

// piece kinds
const (
	bkBlot   = iota // a round splash with satellite drops
	bkDrip          // a run that hangs from the edge, with a round head
	bkPool          // flat pool on the bottom edge
	bkCorner        // a big splash of a corner, with droplets running inwards
)

// edges
const (
	beTop = iota
	beBottom
	beLeft
	beRight
)

// bloodElem: a piece of the frame; it shows from th deaths on and grows a little for the next 20 deaths.
type bloodElem struct {
	edge, kind, th, shade uint8
	pos, depth, size, ln  int16
	dots                  [2][3]int8 // dx, dy, size (0 = none)
}

type bloodDrop struct {
	x, y, v, stop float64
	w             int
	trail         int
	state         uint8 // 0 free, 1 falling, 2 splat, 3 swelling at the tip of a leak
	age           float64
}

type bloodState struct {
	built bool
	elems [bloodElems + 4*bloodPerCorner]bloodElem
	leaks [bloodLeaks]bloodDrop // the falling bead of each leak
	next  [bloodLeaks]float64   // seconds to its next bead
	rng   *rand.Rand

	drops   [bloodMaxDrops]bloodDrop
	live    bool // the tick follows the party (false: off or not in a party)
	level   int
	lastT   float64
	lastD   int // deaths already turned into drops
	pending int // deaths waiting to become a drop
	spawnT  float64
	born    int // deaths seen since the party began (a drop each, or lost)
	spawned int // drops launched
	lost    int // deaths that found no place (more than bloodMaxPend waiting)
	demo    int // -blooddemo: N deaths pretended
	buf     *image.RGBA
	img     *ebiten.Image
	step    int
}

// ambientBloodPref: the SETTINGS switch (settings.json "ambient_blood"; an old file without it: YES).
// bloodNoticeSeen: the notice of the old unlock (until v1.9.212). There is no notice any more; the "blood_notice" entry of
// settings.json is still read and written so that no file changes.
var (
	ambientBloodPref = true
	bloodNoticeSeen  bool
)

// bloodActive: the effect is drawn and ticked now.
func (g *Game) bloodActive() bool {
	if !bloodOn() { // SANGRE: NO (blood_switch.go) wins over everything, -blooddemo too
		return false
	}
	if g.mode != ModePlay || thumbMode || g.isHell() || g.fromEditor {
		return false
	}
	if g.royale != nil && g.royale.duel.on { // the duel of the last two has its own look
		return false
	}
	return g.ambBlood.demo > 0 || ambientBloodPref // -blooddemo: forced (captures)
}

// bloodDeaths: deaths of the party so far (the x of BAJAS x/N; the cleaners keep it, cleaners.go).
func (g *Game) bloodDeaths() int {
	if g.ambBlood.demo > 0 {
		return g.ambBlood.demo
	}
	d := g.total - g.aliveCount()
	if g.royale != nil {
		d = g.total - g.royale.alive
	}
	return maxI(d, 0)
}

// bloodBuild: the pieces of the frame, the same for every party (own seed).
func (st *bloodState) bloodBuild() {
	if st.built {
		return
	}
	st.built = true
	r := rand.New(rand.NewSource(bloodSeed))
	skew := func(n int) int { // along an edge, more towards the corners
		u := r.Float64()
		if r.Intn(2) == 0 {
			return int(u * u * float64(n) * 0.5)
		}
		return n - 1 - int(u*u*float64(n)*0.5)
	}
	for i := range st.elems {
		e := &st.elems[i]
		e.th = uint8(1 + i*(bloodFullAt-1)/bloodElems)
		e.shade = uint8(r.Intn(3))
		switch p := r.Intn(100); {
		case p < 30:
			e.edge = beTop
		case p < 52:
			e.edge = beBottom
		case p < 76:
			e.edge = beLeft
		default:
			e.edge = beRight
		}
		switch e.edge {
		case beTop:
			e.pos = int16(skew(screenW))
			if r.Intn(100) < 55 {
				e.kind, e.ln, e.depth, e.size = bkDrip, int16(8+r.Intn(26)), 0, int16(1+r.Intn(2))
			} else {
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(12)), int16(3+r.Intn(6))
			}
		case beBottom:
			e.pos = int16(skew(screenW))
			if r.Intn(100) < 60 {
				e.kind, e.size, e.ln, e.depth = bkPool, int16(2+r.Intn(4)), int16(8+r.Intn(26)), 0
			} else {
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(14)), int16(3+r.Intn(6))
			}
		default:
			e.pos = int16(skew(screenH))
			if r.Intn(100) < 30 {
				e.kind, e.ln, e.depth, e.size = bkDrip, int16(10+r.Intn(40)), int16(r.Intn(6)), int16(1+r.Intn(2))
			} else {
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(18)), int16(3+r.Intn(7))
			}
		}
		if e.kind == bkBlot {
			for k := 0; k < 2; k++ {
				if r.Intn(3) > 0 {
					rad := int(e.size)
					e.dots[k] = [3]int8{int8(r.Intn(2*rad+13) - rad - 6), int8(r.Intn(2*rad+13) - rad - 6), int8(1 + r.Intn(2))}
				}
			}
		}
	}
	// the corners: their own splashes, from the first deaths on
	for i := bloodElems; i < len(st.elems); i++ {
		n := i - bloodElems
		e := &st.elems[i]
		c, k := n%4, n/4 // corner (bit 0: right, bit 1: bottom), splash
		e.kind, e.shade = bkCorner, uint8(r.Intn(3))
		e.th = uint8(1 + k*(bloodFullAt-14)/bloodPerCorner + c)
		along, depth := 0, r.Intn(7)
		e.size = int16(15 + r.Intn(4)) // the first one: the heart of the corner
		if k > 0 {
			along, depth, e.size = 10+r.Intn(34+k*13), r.Intn(13), int16(6+r.Intn(7))
		}
		if k%2 == 0 { // on the top / bottom edge
			e.edge = beTop
			if c&2 != 0 {
				e.edge = beBottom
			}
			e.pos = int16(along)
			if c&1 != 0 {
				e.pos = int16(screenW - 1 - along)
			}
		} else { // on the side
			e.edge = beLeft
			if c&1 != 0 {
				e.edge = beRight
			}
			e.pos = int16(along)
			if c&2 != 0 {
				e.pos = int16(screenH - 1 - along)
			}
		}
		e.depth = int16(depth)
		e.ln = int16(c) // which corner
	}
	st.rng = rand.New(rand.NewSource(bloodSeed + 1))
}

// the leaks: where they hang, how far down, and from how many deaths on.
var (
	bloodLeakX  = [bloodLeaks]int{104, 868, 244, 726, 34, 927, 172, 794, 356, 612}
	bloodLeakLn = [bloodLeaks]int{22, 29, 17, 25, 33, 20, 27, 15, 21, 31}
)

func bloodLeakAt(i int) int { return 1 + i*bloodLeakEvery }

// bloodPt: the point at pos along the edge and depth px inwards.
func bloodPt(edge uint8, pos, depth int) (x, y int) {
	switch edge {
	case beTop:
		return pos, depth
	case beBottom:
		return pos, screenH - 1 - depth
	case beLeft:
		return depth, pos
	}
	return screenW - 1 - depth, pos
}

func bloodRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	x0, y0, x1, y1 := maxI(x, 0), maxI(y, 0), minI(x+w, screenW), minI(y+h, screenH)
	for j := y0; j < y1; j++ {
		o := j*img.Stride + x0*4
		for i := x0; i < x1; i++ {
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = c.R, c.G, c.B, c.A
			o += 4
		}
	}
}

func bloodDisc(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for dy := -r; dy <= r; dy++ {
		w := int(math.Round(math.Sqrt(float64(r*r - dy*dy))))
		bloodRect(img, cx-w, cy+dy, 2*w+1, 1, c)
	}
}

var bloodShades = [3][3]color.RGBA{ // dark, mid, light of each shade (dark reds)
	{{0x5a, 0x08, 0x0c, 255}, {0x7c, 0x0c, 0x12, 255}, {0x9c, 0x16, 0x1c, 255}},
	{{0x68, 0x0a, 0x0e, 255}, {0x8a, 0x10, 0x16, 255}, {0xa8, 0x1c, 0x22, 255}},
	{{0x4a, 0x06, 0x0a, 255}, {0x70, 0x0a, 0x10, 255}, {0x90, 0x14, 0x1a, 255}},
}

// bloodRaster paints the frame of d deaths into img (cleared first). Whole pixels, opaque. Returns nothing: the caller uploads it.
func (st *bloodState) bloodRaster(img *image.RGBA, d int) {
	st.bloodBuild()
	for i := range img.Pix {
		img.Pix[i] = 0
	}
	if d > bloodFullAt {
		d = bloodFullAt
	}
	for i := range st.elems {
		e := &st.elems[i]
		if int(e.th) > d {
			continue
		}
		k := clampF(0.45+float64(d-int(e.th))*0.55/20, 0.45, 1)
		sh := &bloodShades[e.shade%3]
		pos, depth := int(e.pos), int(e.depth)
		switch e.kind {
		case bkBlot:
			rad := maxI(1, int(math.Round(float64(e.size)*k)))
			cx, cy := bloodPt(e.edge, pos, depth)
			bloodDisc(img, cx, cy, rad, sh[0])
			if rad > 3 {
				bloodDisc(img, cx, cy, rad-2, sh[1])
			}
			if rad > 5 {
				bloodRect(img, cx-rad/3, cy-rad/3, 2, 2, sh[2])
			}
			if k >= 0.7 {
				for _, dt := range e.dots {
					if dt[2] > 0 {
						px, py := bloodPt(e.edge, pos+int(dt[0]), maxI(depth+int(dt[1]), 0))
						bloodRect(img, px, py, int(dt[2]), int(dt[2]), sh[1])
					}
				}
			}
		case bkDrip:
			ln := int(e.ln) // fixed: a head that moves would leave pixels behind (the frame only grows)
			w := int(e.size)
			x, y := bloodPt(e.edge, pos, depth)
			bloodRect(img, x, y, w, ln, sh[0])
			bloodRect(img, x, y, 1, ln, sh[1])
			bloodDisc(img, x+w/2, y+ln, w+1, sh[0]) // the round head
			bloodRect(img, x+w/2, y+ln-1, 1, 1, sh[2])
		case bkCorner:
			rad := maxI(2, int(math.Round(float64(e.size)*k)))
			cx, cy := bloodPt(e.edge, pos, depth)
			bloodDisc(img, cx, cy, rad, sh[0])
			bloodDisc(img, cx, cy, rad-3, sh[1])
			bloodRect(img, cx-rad/3, cy-rad/3, 2, 2, sh[2])
			sx, sy := 1, 1 // inwards from this corner
			if e.ln&1 != 0 {
				sx = -1
			}
			if e.ln&2 != 0 {
				sy = -1
			}
			// a spray of droplets towards the middle, smaller the further; never beyond bloodInset
			ox, oy := bloodPt(e.edge, pos, 0)
			slope := 0.35 + float64(i%5)*0.35
			for j := 1; j <= 4; j++ {
				a := float64(int(e.size) + j*6) // by the full size: they never move as the splash grows
				dx, dy := a/math.Hypot(1, slope), a*slope/math.Hypot(1, slope)
				px, py := cx+sx*int(dx), cy+sy*int(dy)
				if s := maxI(1, 4-j); absI(px-ox)+s < bloodInset-2 || absI(py-oy)+s < bloodInset-2 {
					if minI(minI(px, screenW-px-s), minI(py, screenH-py-s)) < bloodInset-s-1 {
						bloodRect(img, px, py, s, s, sh[1])
					}
				}
			}
		case bkPool:
			w := maxI(3, int(math.Round(float64(e.ln)*k)))
			h := maxI(1, int(math.Round(float64(e.size)*k)))
			x, y := bloodPt(e.edge, pos, 0)
			bloodRect(img, x-w/2, y-h+1, w, h, sh[0])
			bloodRect(img, x-w/4, y-h, w/2, 1, sh[1])
			bloodRect(img, x-w/2+1, y-h+1, maxI(w/3, 1), 1, sh[1])
		}
	}
	for i := 0; i < bloodLeaks && bloodLeakAt(i) <= d; i++ { // the hanging drip of each leak
		x, ln, sh := bloodLeakX[i], bloodLeakLn[i], &bloodShades[i%3]
		bloodRect(img, x-4, 0, 9, 2, sh[0])
		bloodRect(img, x-2, 2, 5, 3, sh[0])
		bloodRect(img, x-1, 0, 3, ln, sh[0])
		bloodRect(img, x-1, 0, 1, ln, sh[1])
		bloodDisc(img, x, ln, 2, sh[0])
		bloodRect(img, x, ln-1, 1, 1, sh[2])
	}
}

// bloodLayer: the frame as an image, rebuilt only when the number of deaths changes (up to bloodFullAt times in a party).
func (g *Game) bloodLayer(d int) *ebiten.Image {
	st := &g.ambBlood
	if d > bloodFullAt {
		d = bloodFullAt
	}
	if st.img == nil {
		st.buf = image.NewRGBA(image.Rect(0, 0, screenW, screenH))
		st.img = ebiten.NewImage(screenW, screenH)
		st.step = -1
	}
	if st.step != d {
		st.bloodRaster(st.buf, d)
		st.img.WritePixels(st.buf.Pix)
		st.step = d
	}
	return st.img
}

// bloodReset: a new party (or the switch just came on): no drops, and the deaths so far do not make drops.
func (g *Game) bloodReset(d int) {
	st := &g.ambBlood
	st.bloodBuild()
	st.live, st.level = true, g.levelIdx
	st.lastD, st.born, st.spawned, st.lost = d, 0, 0, 0
	st.pending = 0
	if st.demo > 0 {
		st.pending = minI(st.demo, bloodMaxDrops)
	}
	st.spawnT = 0
	for i := range st.drops {
		st.drops[i] = bloodDrop{}
	}
	for i := range st.leaks {
		st.leaks[i] = bloodDrop{}
		st.next[i] = 0.4 + st.rng.Float64()*2.5
	}
}

// bloodLeakTick: the beads of the leaks. d = deaths of the party.
func (st *bloodState) bloodLeakTick(dt float64, d int) {
	gap := 4.5 - 2.7*clampF(float64(d)/bloodFullAt, 0, 1) // seconds between beads of one leak
	for i := range st.leaks {
		l := &st.leaks[i]
		switch l.state {
		case 0:
			if bloodLeakAt(i) > d {
				continue
			}
			if st.next[i] -= dt; st.next[i] <= 0 {
				*l = bloodDrop{
					x: float64(bloodLeakX[i]), y: float64(bloodLeakLn[i] + 3), v: 20,
					stop: float64(screenH - 6 - st.rng.Intn(26)), w: 3, trail: 3, state: 3,
				}
				st.next[i] = gap * (0.7 + st.rng.Float64()*0.6)
			}
		case 3:
			if l.age += dt; l.age >= bloodSwell {
				l.state, l.age = 1, 0
			}
		case 1:
			l.v += 420 * dt // it drips: slow at first
			l.y += l.v * dt
			if l.y >= l.stop {
				l.state, l.age = 2, 0
			}
		case 2:
			if l.age += dt; l.age > bloodSplatLen {
				l.state = 0
			}
		}
	}
}

// bloodSpawn launches one drop from above the top edge in a free place of the pool. False when all are busy.
func (st *bloodState) bloodSpawn() bool {
	for i := range st.drops {
		d := &st.drops[i]
		if d.state != 0 {
			continue
		}
		x := 4 + st.rng.Intn(screenW-8)
		if st.rng.Intn(100) < 60 { // more towards the sides: the middle stays clearer
			if st.rng.Intn(2) == 0 {
				x = 4 + st.rng.Intn(screenW/3)
			} else {
				x = screenW - 4 - st.rng.Intn(screenW/3)
			}
		}
		w := 1
		if st.rng.Intn(5) < 2 {
			w = 2
		}
		*d = bloodDrop{
			x: float64(x), y: -8 - float64(st.rng.Intn(24)), v: 90 + st.rng.Float64()*170,
			stop:  float64(screenH - 6 - st.rng.Intn(26)),
			w:     w,
			trail: 3 + st.rng.Intn(5),
			state: 1,
		}
		st.spawned++
		return true
	}
	return false
}

// bloodTick: every frame (Update). Nothing is allocated here.
func (g *Game) bloodTick(dt float64) {
	st := &g.ambBlood
	if !g.bloodActive() {
		st.live = false
		return
	}
	d := g.bloodDeaths()
	if !st.live || st.level != g.levelIdx || g.time < st.lastT || d < st.lastD {
		g.bloodReset(d)
	}
	st.lastT = g.time
	if d > st.lastD {
		n := d - st.lastD
		st.born += n
		st.lastD = d
		room := bloodMaxPend - st.pending
		if n > room {
			st.lost += n - room
			n = room
		}
		st.pending += n
	}
	st.bloodLeakTick(dt, d)
	if st.pending > 0 {
		st.spawnT -= dt
		if st.spawnT <= 0 && st.bloodSpawn() {
			st.pending--
			st.spawnT = 0.03 + st.rng.Float64()*0.09
		}
	}
	for i := range st.drops {
		d := &st.drops[i]
		switch d.state {
		case 1:
			d.y += d.v * dt
			if d.y >= d.stop {
				d.state, d.age = 2, 0
			}
		case 2:
			d.age += dt
			if d.age > bloodSplatLen {
				d.state = 0
			}
		}
	}
}

// bloodFalling: drops on screen now (falling or splashing).
func (st *bloodState) bloodFalling() (n int) {
	for i := range st.drops {
		if st.drops[i].state != 0 {
			n++
		}
	}
	return
}

// bloodHoles: the speech bubbles of this frame that reach the frame of blood (bubbles.go): it is not painted over them.
var bloodHoles []image.Rectangle

func bloodHolesSet(pos []bubReq) {
	bloodHoles = bloodHoles[:0]
	inner := image.Rect(bloodInset, bloodInset, screenW-bloodInset, screenH-bloodInset)
	for _, r := range pos {
		w, h := math.Round(r.w), r.h
		if h == 0 {
			h = 13
		}
		x, y := int(math.Round(bubbleLeft(math.Round(r.cx), w))), int(math.Round(r.y-r.shift))
		b := image.Rect(x-1, y-1, x+int(w)+1, y+int(math.Ceil(h))+3)
		if !b.In(inner) {
			bloodHoles = append(bloodHoles, b)
		}
	}
}

// bloodCut: area minus the holes, as rectangles appended to out.
func bloodCut(area image.Rectangle, holes []image.Rectangle, out []image.Rectangle) []image.Rectangle {
	for i, h := range holes {
		in := area.Intersect(h)
		if in.Empty() {
			continue
		}
		rest := holes[i+1:]
		for _, p := range [4]image.Rectangle{
			{area.Min, image.Pt(area.Max.X, in.Min.Y)},
			{image.Pt(area.Min.X, in.Max.Y), area.Max},
			{image.Pt(area.Min.X, in.Min.Y), image.Pt(in.Min.X, in.Max.Y)},
			{image.Pt(in.Max.X, in.Min.Y), image.Pt(area.Max.X, in.Max.Y)},
		} {
			if p.Min.X < p.Max.X && p.Min.Y < p.Max.Y {
				out = bloodCut(p, rest, out)
			}
		}
		return out
	}
	return append(out, area)
}

// drawBloodAmbient: the frame and the drops, UNDER the HUD (draw.go calls it where drawGore was).
func (g *Game) drawBloodAmbient(dst *ebiten.Image) {
	if !g.bloodActive() {
		return
	}
	st := &g.ambBlood
	if d := g.bloodDeaths(); d > 0 {
		img := g.bloodLayer(d)
		var parts [64]image.Rectangle
		for _, p := range bloodCut(image.Rect(0, 0, screenW, screenH), bloodHoles, parts[:0]) {
			op := &ebiten.DrawImageOptions{}
			op.ColorScale.ScaleAlpha(bloodAlpha)
			op.GeoM.Translate(float64(p.Min.X), float64(p.Min.Y))
			src := img
			if p.Dx() != screenW || p.Dy() != screenH {
				src = img.SubImage(p).(*ebiten.Image)
			}
			dst.DrawImage(src, op)
		}
	}
	for i := range st.drops {
		bloodDrawDrop(dst, &st.drops[i])
	}
	for i := range st.leaks {
		bloodDrawDrop(dst, &st.leaks[i])
	}
}

func bloodDrawDrop(dst *ebiten.Image, d *bloodDrop) {
	if d.state == 0 {
		return
	}
	x, y, w := math.Round(d.x), math.Round(d.y), float64(d.w)
	if d.state == 2 {
		y = math.Round(d.stop)
	}
	p := image.Pt(int(x), int(y))
	for _, h := range bloodHoles {
		if p.In(h) {
			return
		}
	}
	switch d.state {
	case 3: // a bead swelling: 1x1 -> 3x4
		k := clampF(d.age/bloodSwell, 0, 1)
		bw, bh := 1+2*math.Floor(k*1.4), 1+math.Floor(k*3.5)
		fillRect(dst, x-math.Floor(bw/2), y-2, bw, bh, color.RGBA{0xa4, 0x12, 0x18, 225})
	case 1:
		if d.w >= 3 { // a leak: a fat round drop
			fillRect(dst, x, y-4, 1, 3, color.RGBA{0x6e, 0x0a, 0x10, 140})
			fillRect(dst, x-1, y-1, 3, 4, color.RGBA{0xa4, 0x12, 0x18, 225})
			fillRect(dst, x, y-2, 1, 1, color.RGBA{0xa4, 0x12, 0x18, 225})
			return
		}
		fillRect(dst, x, y-float64(d.trail), w, float64(d.trail), color.RGBA{0x6e, 0x0a, 0x10, 135})
		fillRect(dst, x, y, w, 3, color.RGBA{0xa4, 0x12, 0x18, 220})
	case 2:
		a := clampF(1-d.age/bloodSplatLen, 0, 1)
		c := color.RGBA{uint8(0x8a * a * 0.8), uint8(0x10 * a * 0.8), uint8(0x16 * a * 0.8), uint8(200 * a)}
		hop := math.Round(math.Min(d.age, 0.2) * 20)
		fillRect(dst, x-4, y, 9, 2, c)
		fillRect(dst, x-5-hop, y-1-hop, 2, 2, c)
		fillRect(dst, x+4+hop, y-1-hop, 2, 2, c)
		fillRect(dst, x-1, y-2, 3, 2, c)
	}
}

// ---- the SETTINGS row ------------------------------------------------------------------------------------------------
// (drawn by the SANGRE box of the left column, settings_left.go: second row, under the general blood switch)

const bloodRowTitle = "SANGRE AMBIENTAL"

func init() {
	for es, en := range map[string]string{
		bloodRowTitle:      "AMBIENT BLOOD",
		"◄ SÍ ►":           "◄ YES ►",
		"◄ NO ►":           "◄ NO ►",
		"Sangre ambiental": "Ambient blood",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// bloodToggle: the switch of SETTINGS; saved at once.
func (g *Game) bloodToggle() {
	if !bloodOn() { // SANGRE: NO (the row is disabled, settings_left.go)
		return
	}
	ambientBloodPref = !ambientBloodPref
	saveBindings()
	g.snd.Play("spark")
}
