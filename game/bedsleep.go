package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The sleepers of the bedroom (v1.9.1). The old code laid a standing sprite down and flipped it over (a cheap
// flip, and the body looked like it lay ON the blanket). Now every posture is DRAWN, joint by joint, seen from above
// (the eight postures of a sleeper), in a small pixel raster that the room scales up 2x; a turn blends two postures
// through several frames (the shoulder rolls, the blanket is dragged), and the blanket is always painted AFTER the body
// (so he is under it), with the bumps of the legs and the chest showing through and a breath that lifts it.
// It works for any character: only its colours (skin, hair, pyjama top, trousers) are read from the CharSet.
// Everything is a pure function of the time (no state, no dice but the seed of the session: bedSeed).
// ---------------------------------------------------------------------------

// bv is a point of the body, in body units: x along the body from the head to the feet, y across (down the screen is +).
type bv struct{ x, y float64 }

// joints of the body (the head is at the origin)
const (
	jH = iota
	jSU
	jSD
	jHU
	jHD
	jKU
	jKD
	jFU
	jFD
	jEU
	jED
	jWU
	jWD
	jN
)

// sleepPose is one drawn posture: the joints, where the face looks and how the blanket lies over it.
type sleepPose struct {
	j      [jN]bv
	fv, fs float64 // face: 1 up .. -1 down into the pillow; fs = which side the profile looks to (-1 up the screen, 1 down)
	cover  float64 // x where the blanket starts (chest high = small)
	slope  float64 // the fold of the blanket is slanted by this much
	covU   float64 // the blanket reaches this far up the screen (negative y)
	covD   float64 // and this far down
	hug    float64 // 1 = holds a second pillow
	under  float64 // 1 = an arm is tucked under the pillow
}

func jp(v ...float64) (o [jN]bv) {
	for i := 0; i < jN; i++ {
		o[i] = bv{v[2*i], v[2*i+1]}
	}
	return
}

// the postures (names for the tests and the report)
const (
	pBack = iota
	pSideU
	pSideD
	pFetal
	pArmUnder
	pFootOut
	pHug
	pBelly
	pCount
)

var sleepPoseNames = [pCount]string{"boca arriba", "de lado (arriba)", "de lado (abajo)", "fetal", "brazo bajo la almohada", "pie fuera", "abrazando la almohada", "boca abajo"}

var sleepPoses = [pCount]sleepPose{
	pBack: {j: jp(0, 0, 6.5, -4.8, 6.5, 4.8, 27, -2.6, 27, 2.6, 40, -3.2, 40, 3.2, 52, -4.2, 52, 4.2, 15, -7.8, 15, 7.8, 26, -8.8, 26, 8.8),
		fv: 1, fs: 0, cover: 14, slope: 0, covU: -16.5, covD: 16.5},
	pSideU: {j: jp(0, -0.6, 6.5, -2.4, 6.5, 2.0, 26, -1.8, 26, 2.0, 37, -6.6, 38, -3.4, 47, -4.4, 49, -1.2, 11, -6.8, 12, -2.6, 5, -8.6, 7, -5.4),
		fv: 0, fs: -1, cover: 12, slope: 0.22, covU: -16.5, covD: 11, hug: 0},
	pSideD: {j: jp(0, 0.7, 6.5, -2.0, 6.5, 2.5, 25, -2.0, 25, 2.2, 35, 2.0, 36, 6.2, 44, 0.4, 47, 4.0, 9, 6.6, 12, 5.4, 0, 9.0, 6, 8.2),
		fv: 0, fs: 1, cover: 13, slope: -0.2, covU: -11, covD: 16.5},
	pFetal: {j: jp(-1, -0.8, 5.6, -3.4, 5.6, 3.0, 19, -2.4, 19, 3.2, 12, -7.6, 12, -4.0, 22, -5.8, 22, -1.6, 10, -5.2, 10, -0.8, 14, -3.2, 14, 0.8),
		fv: 0.3, fs: -1, cover: 7, slope: 0.15, covU: -16.5, covD: 14},
	pArmUnder: {j: jp(0, 0.5, 6.5, -4.6, 6.5, 4.4, 27, -2.4, 27, 2.8, 40, -3.0, 40, 3.8, 52, -3.6, 53, 4.6, 8, -9.2, 15, 7.4, -1.5, -7.2, 23, 3.4),
		fv: 0.8, fs: 0, cover: 16, slope: 0.1, covU: -16.5, covD: 16.5, under: 1},
	pFootOut: {j: jp(0, 0.5, 6.5, -4.8, 6.5, 4.8, 27, -2.8, 27, 2.8, 39, -3.2, 41, 7.4, 52, -4.0, 47, 13.4, 14, -7.5, 13, 6.5, 24, -8.5, 18, 2.5),
		fv: 1, fs: 0, cover: 18, slope: -0.1, covU: -16.5, covD: 10.5},
	pHug: {j: jp(0, 0.8, 6, -3.0, 6, 3.4, 26, -2.6, 26, 2.6, 36, 1.6, 37, 6.8, 46, 0.6, 48, 5.0, 11, 5.6, 12, 9.0, 18, 7.0, 22, 6.6),
		fv: 0, fs: 1, cover: 27, slope: -0.18, covU: -12, covD: 16.5, hug: 1},
	pBelly: {j: jp(0, 0.6, 6, -5.2, 6, 5.2, 27, -2.8, 27, 2.8, 40, -3.4, 40, 3.8, 52, -5.0, 52, 5.4, 4, -8.6, 4, 8.6, -2.5, -9.6, -3.6, 8.2),
		fv: -1, fs: 0, cover: 19, slope: 0, covU: -16.5, covD: 16.5},
}

func blendPose(a, b *sleepPose, u float64) sleepPose {
	l := func(x, y float64) float64 { return x + (y-x)*u }
	var o sleepPose
	for i := 0; i < jN; i++ {
		o.j[i] = bv{l(a.j[i].x, b.j[i].x), l(a.j[i].y, b.j[i].y)}
	}
	o.fv, o.fs = l(a.fv, b.fv), l(a.fs, b.fs)
	o.cover, o.slope, o.covU, o.covD = l(a.cover, b.cover), l(a.slope, b.slope), l(a.covU, b.covU), l(a.covD, b.covD)
	o.hug, o.under = l(a.hug, b.hug), l(a.under, b.under)
	return o
}

// ---- the schedule: a pure function of the time -------------------------------------------------------------------

const (
	sleepSlot  = 6.8 // seconds a posture lasts, turn included (the bubble of the sleeper keeps this clock, sleeperTalkState)
	sleepTrans = 1.7 // the turn at the end of a slot
)

// the little things he does while he rests
const (
	evNone = iota
	evSnore
	evWiggle
	evScratch
	evEye
	evTalk
	evDream
	evRun
	evPillow
	evCount
)

var sleepEventNames = [evCount]string{"nada", "ronca", "mueve un pie", "se rasca", "abre un ojo", "habla", "sueña", "corre en sueños", "se tapa con la almohada"}

// the dice of the bedroom: a seed per session, from its own dice (pinDice pins them in the tests)
var bedDice *rand.Rand

var bedSeedFor *rand.Rand
var bedSeedVal uint32

func bedSeed() uint32 {
	if bedDice == nil {
		bedDice = rand.New(rand.NewSource(rand.Int63()))
	}
	if bedSeedFor != bedDice {
		bedSeedFor, bedSeedVal = bedDice, bedDice.Uint32()
	}
	return bedSeedVal
}

func bedHash(seed uint32, a, b int) uint32 {
	h := uint32(a)*374761393 + uint32(b)*668265263 + seed*2246822519 + 0x9e3779b9
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return h
}

// sleepCtx: who sleeps and how the night is.
type sleepCtx struct {
	seed  uint32
	still bool // lies on his back, never turns (the quiet ending, the patient one)
	loud  bool // the neighbours' party is alive: he cannot sleep
}

// sleepCycle: the order of the postures: every P slots a new shuffle, never the same posture twice in a row.
func sleepCycle(seed uint32, c int) [pCount]int {
	var p [pCount]int
	for i := range p {
		p[i] = i
	}
	for i := pCount - 1; i > 0; i-- {
		j := int(bedHash(seed, c, 100+i) % uint32(i+1))
		p[i], p[j] = p[j], p[i]
	}
	if c > 0 {
		last := sleepCycleRaw(seed, c-1)[pCount-1]
		if p[0] == last {
			p[0], p[1] = p[1], p[0]
		}
	}
	return p
}

func sleepCycleRaw(seed uint32, c int) [pCount]int {
	var p [pCount]int
	for i := range p {
		p[i] = i
	}
	for i := pCount - 1; i > 0; i-- {
		j := int(bedHash(seed, c, 100+i) % uint32(i+1))
		p[i], p[j] = p[j], p[i]
	}
	return p
}

func sleepPoseOfSlot(ctx sleepCtx, slot int) int {
	if ctx.still {
		return pBack
	}
	if slot < 0 {
		slot = 0
	}
	return sleepCycle(ctx.seed, slot/pCount)[slot%pCount]
}

// sleepEventOf: what he does in slot n.
func sleepEventOf(ctx sleepCtx, slot int) int {
	h := int(bedHash(ctx.seed, slot, 7) % 16)
	if slot%5 == 2 && !ctx.still {
		return evTalk // at least one complaint / sleep talk now and then
	}
	var list []int
	if ctx.loud {
		list = []int{evTalk, evPillow, evEye, evScratch, evWiggle, evTalk, evNone, evPillow}
	} else {
		list = []int{evSnore, evDream, evWiggle, evScratch, evEye, evRun, evTalk, evSnore, evDream, evNone}
	}
	if ctx.still && ctx.loud {
		list = []int{evEye, evScratch, evNone}
	}
	return list[h%len(list)]
}

// sleepState is everything the drawing needs at an instant.
type sleepState struct {
	pose     sleepPose
	slot     int
	ph       float64 // seconds inside the slot
	from, to int
	turnU    float64 // 0 = resting; 0..1 while turning (already eased)
	ev       int     // the little thing and
	evU      float64 // how far it is (0..1), or -1 if none now
	breath   float64 // -1..1
	pillow   float64 // how much the pillow is over the head (evPillow)
}

func sleepStateAt(ctx sleepCtx, t float64) sleepState {
	var s sleepState
	t += float64(ctx.seed%97) * 0.37 // out of step with the other sleeper
	if t < 0 {
		t = 0
	}
	s.slot = int(t / sleepSlot)
	s.ph = math.Mod(t, sleepSlot)
	s.from, s.to = sleepPoseOfSlot(ctx, s.slot), sleepPoseOfSlot(ctx, s.slot+1)
	if ctx.still {
		s.ph = math.Mod(t, sleepSlot)
	}
	s.ev, s.evU = sleepEventOf(ctx, s.slot), -1
	if s.ev != evNone && s.ph >= 1.0 && s.ph < sleepSlot-sleepTrans-0.2 {
		s.evU = (s.ph - 1.0) / (sleepSlot - sleepTrans - 1.2)
	}
	s.breath = math.Sin(t * 2 * math.Pi / 3.8)
	a, b := &sleepPoses[s.from], &sleepPoses[s.to]
	if ctx.still || s.ph < sleepSlot-sleepTrans {
		s.pose = *a
	} else {
		u := (s.ph - (sleepSlot - sleepTrans)) / sleepTrans
		s.turnU = smooth01(u)
		s.pose = blendPose(a, b, s.turnU)
		// the shoulder lifts while he rolls, the head rises a little, the blanket is dragged along
		lift := math.Sin(math.Pi * s.turnU)
		s.pose.j[jH].x -= 0.8 * lift
		s.pose.cover += 2.4 * lift
		s.pose.covU -= 0 * lift
	}
	if s.ev == evPillow && s.evU >= 0 {
		s.pillow = math.Sin(math.Pi*math.Min(1, s.evU*1.15)) * 1.2
		if s.pillow > 1 {
			s.pillow = 1
		}
	}
	return s
}

// applyEvent bends the joints for the little thing he is doing (wiggle, scratch, run).
func applyEvent(p *sleepPose, s sleepState, t float64) (eyeOpen float64, mouthOpen bool) {
	if s.evU < 0 || s.turnU > 0 {
		return 0, s.ev == evSnore && s.breath > 0.3
	}
	env := math.Sin(math.Pi * s.evU)
	env = math.Sqrt(math.Max(0, env))
	switch s.ev {
	case evWiggle:
		w := math.Sin(t * 9)
		p.j[jFD].x += 2.2 * env * w
		p.j[jFD].y += 0.8 * env * w
	case evRun:
		w := math.Sin(t * 11)
		p.j[jKU].x += 4 * env * w
		p.j[jKD].x -= 4 * env * w
		p.j[jFU].x += 6 * env * w
		p.j[jFD].x -= 6 * env * w
		p.j[jFU].y += 1.2 * env * w
	case evScratch:
		// the hand goes to the head and rubs it
		tx, ty := 3.2+math.Sin(t*12)*0.9, -3.8
		if p.fs > 0.3 {
			ty = 3.8
		}
		p.j[jWU] = bv{p.j[jWU].x + (tx-p.j[jWU].x)*env, p.j[jWU].y + (ty-p.j[jWU].y)*env}
		p.j[jEU] = bv{p.j[jEU].x + (7-p.j[jEU].x)*env*0.7, p.j[jEU].y + (ty*1.9-p.j[jEU].y)*env*0.7}
	case evEye:
		eyeOpen = env
	case evTalk:
		mouthOpen = math.Sin(t*14) > 0
	case evSnore:
		mouthOpen = s.breath > 0.2
	}
	return eyeOpen, mouthOpen
}

// ---- the look: colours of the character -------------------------------------------------------------------------

type sleepLook struct {
	skin, hair, shirt, pants color.RGBA
	female                   bool
	hand                     color.RGBA  // the hands (gloves, bare skin)
	heads                    *sleepHeads // the real sprites of the character (bedsleep_head.go); nil only in a test without a character
}

// sleepLookOf: the look of a character: the sprite itself in the game (bedsleep_head.go), the colours of its spec as a base.
func sleepLookOf(cs *CharSet) sleepLook {
	l := sleepLookSpec(cs)
	if hs := sleepHeadsOf(cs); hs != nil { // the sprite itself is what lies in the bed; the legs under the blanket match it
		l.heads = hs
		l.pants, l.skin = hs.pants, hs.foot
	}
	if cs != nil && cs.Spec != nil && cs.Spec.hell != 0 && l.heads == nil { // the skeleton he turns into in hell: bones and nothing else
		l.skin, l.hair, l.shirt, l.pants = rgb(0xe8e4d0), rgb(0xd0ccb8), rgb(0xd8d4c0), rgb(0xb8b4a0)
	}
	return l
}

// sleepLookSpec: the colours of the spec (the drawn sleeper of a test without a character, the fallback of the sprite).
func sleepLookSpec(cs *CharSet) sleepLook {
	l := sleepLook{skin: rgb(0xe0b088), hair: rgb(0x4a3020), shirt: rgb(0xb8406a), pants: rgb(0x384a70)}
	if cs == nil || cs.Spec == nil {
		return l
	}
	sp := cs.Spec
	if sp.Skin.A > 0 {
		l.skin = opaqueC(sp.Skin)
	}
	if sp.Hair.A > 0 {
		l.hair = opaqueC(sp.Hair)
	} else {
		l.hair = shade(l.skin, 0.8)
	}
	if sp.Shirt.A > 0 {
		l.shirt = opaqueC(sp.Shirt)
	}
	if sp.Pants.A > 0 {
		l.pants = opaqueC(sp.Pants)
	}
	if sp.Top == 0 && sp.Shirt2.A > 0 {
		l.shirt = opaqueC(sp.Shirt2)
	}
	l.female = sp.Female
	return l
}

func opaqueC(c color.RGBA) color.RGBA {
	if c.A == 255 || c.A == 0 {
		c.A = 255
		return c
	}
	k := 255.0 / float64(c.A) // premultiplied: undo
	return color.RGBA{uint8(math.Min(255, float64(c.R)*k)), uint8(math.Min(255, float64(c.G)*k)), uint8(math.Min(255, float64(c.B)*k)), 255}
}

// ---- the raster ----------------------------------------------------------------------------------------------------

// sleepRaster: a small RGBA grid of cells (2x2 px each on the screen).
type sleepRaster struct {
	w, h int
	pix  []byte
	img  *ebiten.Image
	// the mapping body units -> cells
	k, ox, oy float64
	mx        float64 // +1 head on the left, -1 head on the right
	// the bed, in body units
	footX   float64 // the blanket ends here (x)
	pilHalf float64 // half the width of the pillow
	bedHalf float64 // half the height of the mattress
}

func newSleepRaster(w, h int) *sleepRaster {
	return &sleepRaster{w: w, h: h, pix: make([]byte, w*h*4)}
}

func (r *sleepRaster) clear() {
	for i := range r.pix {
		r.pix[i] = 0
	}
}

func (r *sleepRaster) put(cx, cy int, c color.RGBA) {
	if cx < 0 || cy < 0 || cx >= r.w || cy >= r.h {
		return
	}
	i := (cy*r.w + cx) * 4
	r.pix[i], r.pix[i+1], r.pix[i+2], r.pix[i+3] = c.R, c.G, c.B, 255
}

func (r *sleepRaster) at(cx, cy int) color.RGBA {
	if cx < 0 || cy < 0 || cx >= r.w || cy >= r.h {
		return color.RGBA{}
	}
	i := (cy*r.w + cx) * 4
	return color.RGBA{r.pix[i], r.pix[i+1], r.pix[i+2], r.pix[i+3]}
}

// cell -> body units (the middle of the cell)
func (r *sleepRaster) body(cx, cy int) (bx, by float64) {
	return (float64(cx) + 0.5 - r.ox) / r.k * r.mx, (float64(cy) + 0.5 - r.oy) / r.k
}

// body units -> cell coordinates
func (r *sleepRaster) cell(b bv) (float64, float64) { return r.ox + b.x*r.k*r.mx, r.oy + b.y*r.k }

// capsule paints a tapered capsule from a to b (body units); clip may refuse cells.
func (r *sleepRaster) capsule(a, b bv, ra, rb float64, c color.RGBA, clip func(cx, cy int) bool) {
	ax, ay := r.cell(a)
	bx, by := r.cell(b)
	rA, rB := ra*r.k, rb*r.k
	m := math.Max(rA, rB) + 1
	x0, x1 := int(math.Floor(math.Min(ax, bx)-m)), int(math.Ceil(math.Max(ax, bx)+m))
	y0, y1 := int(math.Floor(math.Min(ay, by)-m)), int(math.Ceil(math.Max(ay, by)+m))
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	for cy := y0; cy <= y1; cy++ {
		for cx := x0; cx <= x1; cx++ {
			px, py := float64(cx)+0.5-ax, float64(cy)+0.5-ay
			t := 0.0
			if l2 > 0 {
				t = math.Max(0, math.Min(1, (px*dx+py*dy)/l2))
			}
			ex, ey := px-dx*t, py-dy*t
			if math.Hypot(ex, ey) <= rA+(rB-rA)*t {
				if clip == nil || clip(cx, cy) {
					r.put(cx, cy, c)
				}
			}
		}
	}
}

// limb: outline first, then the fill.
func (r *sleepRaster) limb(a, b bv, ra, rb float64, c color.RGBA, clip func(cx, cy int) bool) {
	r.capsule(a, b, ra+0.5/r.k*1.6, rb+0.5/r.k*1.6, shade(c, 0.45), clip)
	r.capsule(a, b, ra, rb, c, clip)
}

// layout of the bed in the cells of one raster
type sleepLayout struct {
	k, pilHalf, bedHalf, footX float64
	cols, rows                 int
	headPX, centerPY           float64 // screen px of the head centre and of the middle of the bed
	left, top                  float64 // screen px of the raster's top left corner
	mx                         float64
}

// layouts: 1P (one bed, long), 2P (two shorter ones, the second mirrored)
func sleepLayout1P() sleepLayout {
	return sleepLayout{k: 2.5, pilHalf: 29.0 / 5, bedHalf: 86.0 / 5, footX: 68, cols: 194, rows: 112, headPX: 369, centerPY: 354, left: 330, top: 250, mx: 1}
}

func sleepLayout2P(i int) sleepLayout {
	l := sleepLayout{k: 1.5, pilHalf: 29.0 / 3, bedHalf: 86.0 / 3, footX: 63, cols: 124, rows: 112, centerPY: twoBedCenterY, top: 250}
	if i == 0 {
		l.headPX, l.left, l.mx = bedHead1X, bed1X0-8, 1
	} else {
		l.headPX, l.left, l.mx = bedHead2X, bed2X1+8-2*float64(l.cols), -1
	}
	return l
}

func (r *sleepRaster) setLayout(l sleepLayout) {
	r.k, r.mx, r.footX, r.pilHalf, r.bedHalf = l.k, l.mx, l.footX, l.pilHalf, l.bedHalf
	r.ox = (l.headPX - l.left) / 2
	r.oy = (l.centerPY - l.top) / 2
}

// sleepDraw is what renderSleeper needs besides the pose.
type sleepDraw struct {
	look              sleepLook
	main, light, dark color.RGBA // the blanket
	pillowCol         color.RGBA
	breath            float64
	eyeOpen           float64
	mouthOpen         bool
	pillowOver        float64 // the pillow on his head, 0..1
	enter             float64 // 0 = not entering; (0,1) = sliding in under the blanket
	t                 float64
	still             bool
	pHug              color.RGBA
	stripeEvery       float64 // cells
	empty, sitting    bool    // nobody in bed (only the blanket) / sitting up (only the legs lie under it)
}

// blanketAt: is the cell under the blanket? (the same rule paints it and clips the foot that sticks out)
func (r *sleepRaster) blanketAt(p *sleepPose, cx, cy int) bool {
	bx, by := r.body(cx, cy)
	if by < p.covU || by > p.covD || bx > r.footX {
		return false
	}
	return bx >= p.cover+p.slope*by
}

// renderSleeper paints the sleeper (the body, then the blanket over it, then what sticks out) into the raster.
func renderSleeper(r *sleepRaster, ps sleepPose, d sleepDraw) {
	r.clear()
	p := ps
	look := d.look
	// ---- entering: the body slides in from the lower side while the blanket is lifted ----
	dy := 0.0
	gap := false
	if d.enter > 0 && d.enter < 1 {
		e := d.enter
		slide := smooth01(e / 0.62)
		dy = (1 - slide) * (r.bedHalf + 34) // starts below the screen
		p.covD = math.Min(p.covD, 2+14.5*smooth01((e-0.5)/0.5))
		p.cover = p.cover + (1-smooth01(e))*3
		gap = e < 0.9
	}
	if dy != 0 {
		for i := range p.j {
			p.j[i].y += dy
		}
	}
	// the chest rises and falls with the breath
	chest := 1 + 0.05*d.breath
	J := func(i int) bv { return p.j[i] }
	mid := func(a, b bv) bv { return bv{(a.x + b.x) / 2, (a.y + b.y) / 2} }
	sh := mid(J(jSU), J(jSD))
	hp := mid(J(jHU), J(jHD))
	rs := math.Max(2.3, (J(jSD).y-J(jSU).y)/2+0.8) * chest
	rh := math.Max(2.1, (J(jHD).y-J(jHU).y)/2+0.7)
	pants, shirt, skin := look.pants, look.shirt, look.skin
	hand := look.hand
	if hand.A == 0 {
		hand = skin
	}
	if d.empty || d.sitting { // nobody / sitting up (the sprite is drawn by the caller; the legs only bump the blanket)
		r.paintBlanket(&p, d, false)
		return
	}
	if look.heads != nil && r.warpFor(&p, look.heads) != nil { // the sprite is the whole body (legs included): see paintHead
		if p.hug > 0.05 { // the second pillow he hugs (under the blanket and the sprite)
			pc := mixc(rgb(0xb8c0d4), rgb(0xe4e8f2), 0.3)
			r.hugPillow(p.hug, pc)
		}
		r.paintBlanket(&p, d, gap)
		r.paintHead(&p, d, look)
		r.pillowOn(&p, d)
		return
	}
	// legs (thigh and shin), the far one first
	r.limb(J(jHU), J(jKU), 2.7, 2.2, pants, nil)
	r.limb(J(jKU), J(jFU), 2.2, 1.8, pants, nil)
	r.limb(J(jHD), J(jKD), 2.7, 2.2, pants, nil)
	r.limb(J(jKD), J(jFD), 2.2, 1.8, pants, nil)
	// the feet (bare)
	r.limb(J(jFU), bv{J(jFU).x + 1.6, J(jFU).y}, 1.3, 1.1, skin, nil)
	r.limb(J(jFD), bv{J(jFD).x + 1.6, J(jFD).y}, 1.3, 1.1, skin, nil)
	if d.sitting { // he sits up: the sprite of the room is drawn by the caller, the legs stay under the blanket
		r.paintBlanket(&p, d, false)
		return
	}
	// torso (with the character's sprite the sprite is the torso: painted over the blanket, see paintHead)
	if look.heads == nil {
		r.limb(sh, hp, rs, rh, shirt, nil)
	}
	// the second pillow he hugs (before the arms, which go over it)
	if p.hug > 0.05 {
		pc := mixc(rgb(0xb8c0d4), rgb(0xe4e8f2), 0.3)
		r.hugPillow(p.hug, pc)
	}
	// arms: sleeve to the elbow, skin below
	arm := func(s, e, w bv) {
		r.limb(s, e, 1.6, 1.4, shirt, nil)
		r.limb(e, w, 1.4, 1.2, hand, nil)
		r.capsule(w, w, 1.5, 1.5, shade(hand, 0.95), nil)
	}
	if look.heads == nil {
		arm(bv{J(jSU).x, J(jSU).y}, J(jEU), J(jWU))
		arm(bv{J(jSD).x, J(jSD).y}, J(jED), J(jWD))
	}
	// the arm under the pillow: the pillow is painted over it (clipped to the pillow, off the shoulder)
	if p.under > 0.05 {
		pc := d.pillowCol
		hw := r.pilHalf
		y0, y1 := -r.bedHalf+1, J(jSU).y-0.5
		for cy := 0; cy < r.h; cy++ {
			for cx := 0; cx < r.w; cx++ {
				bx, by := r.body(cx, cy)
				if bx >= -hw && bx <= hw && by >= y0 && by <= y1 {
					r.put(cx, cy, pc)
				}
			}
		}
	}
	// ---- the blanket, over the body ----
	r.paintBlanket(&p, d, gap)
	// ---- what sticks out of the blanket: a foot (clipped to the bare mattress) ----
	out := func(cx, cy int) bool { return !r.blanketAt(&p, cx, cy) }
	if p.covD < 12 {
		r.limb(J(jKD), J(jFD), 2.2, 1.8, pants, out)
		r.limb(J(jFD), bv{J(jFD).x + 1.6, J(jFD).y}, 1.3, 1.1, skin, out)
	}
	if p.covU > -12 {
		r.limb(J(jKU), J(jFU), 2.2, 1.8, pants, out)
	}
	// ---- the head ----
	r.paintHead(&p, d, look)
	r.pillowOn(&p, d)
}

// pillowOn: the pillow he pulls over his head.
func (r *sleepRaster) pillowOn(p *sleepPose, d sleepDraw) {
	J := func(i int) bv { return p.j[i] }
	if d.pillowOver > 0.02 {
		w, h := 8.0+r.pilHalf*0.6, 9.0
		c := mixc(rgb(0xd8dee8), rgb(0xf0f4fa), 0.2)
		hc := J(jH)
		sl := 1 - d.pillowOver
		cx0 := hc.x - w/2 + 0
		cy0 := hc.y - h/2 - 6*sl
		for cy := 0; cy < r.h; cy++ {
			for cx := 0; cx < r.w; cx++ {
				bx, by := r.body(cx, cy)
				if bx >= cx0 && bx <= cx0+w && by >= cy0 && by <= cy0+h {
					edge := bx < cx0+0.9 || by < cy0+0.9
					if by > cy0+h-1 {
						r.put(cx, cy, rgb(0xa8b0c2))
					} else if edge {
						r.put(cx, cy, rgb(0xf4f8fc))
					} else {
						r.put(cx, cy, c)
					}
				}
			}
		}
	}
}

func (r *sleepRaster) paintBlanket(p *sleepPose, d sleepDraw, gap bool) {
	// the body parts that make the blanket bump (a segment and a radius at each end)
	type seg struct {
		a, b   bv
		ra, rb float64
	}
	J := func(i int) bv { return p.j[i] }
	segs := []seg{
		{J(jHU), J(jKU), 3.0, 2.5}, {J(jKU), J(jFU), 2.5, 2.1},
		{J(jHD), J(jKD), 3.0, 2.5}, {J(jKD), J(jFD), 2.5, 2.1},
		{bv{(J(jSU).x + J(jSD).x) / 2, (J(jSU).y + J(jSD).y) / 2}, bv{(J(jHU).x + J(jHD).x) / 2, (J(jHU).y + J(jHD).y) / 2},
			math.Max(2.6, (J(jSD).y-J(jSU).y)/2+1) * (1 + 0.07*d.breath), math.Max(2.3, (J(jHD).y-J(jHU).y)/2+0.9)},
		{J(jSU), J(jEU), 1.8, 1.6}, {J(jEU), J(jWU), 1.6, 1.4},
		{J(jSD), J(jED), 1.8, 1.6}, {J(jED), J(jWD), 1.6, 1.4},
	}
	var warp *spriteWarp
	if d.empty {
		segs = nil
	} else if d.sitting {
		segs = segs[:4]
	} else if d.look.heads != nil { // the sprite lies there: its silhouette makes the relief, not the drawn limbs
		warp = r.warpFor(p, d.look.heads)
		if warp != nil {
			segs = nil
		}
	}
	type cseg struct{ ax, ay, bx, by, ra, rb float64 }
	cs := make([]cseg, len(segs))
	for i, s := range segs {
		ax, ay := s.a.x, s.a.y
		bx, by := s.b.x, s.b.y
		cs[i] = cseg{ax, ay, bx, by, s.ra, s.rb}
	}
	every := d.stripeEvery
	if every <= 0 {
		every = 22
	}
	for cy := 0; cy < r.h; cy++ {
		for cx := 0; cx < r.w; cx++ {
			bx, by := r.body(cx, cy)
			if by < p.covU-1.4 || by > p.covD+1.4 || bx > r.footX {
				continue
			}
			edgeX := p.cover + p.slope*by
			if gap && by > p.covD && by <= p.covD+1.5 && bx >= edgeX {
				r.put(cx, cy, rgb(0x0a0c14)) // the dark gap under the lifted blanket
				continue
			}
			if by < p.covU || by > p.covD || bx < edgeX {
				continue
			}
			col := d.main
			// the bumps of the body under it
			best, side := 0.0, 0.0
			if warp != nil { // the character's own silhouette, through the warp that laid it down: the relief IS the body
				best, side = warp.bump(bx, by)
			}
			for _, s := range cs {
				dx, dy := s.bx-s.ax, s.by-s.ay
				l2 := dx*dx + dy*dy
				t := 0.0
				if l2 > 0 {
					t = math.Max(0, math.Min(1, ((bx-s.ax)*dx+(by-s.ay)*dy)/l2))
				}
				ex, ey := s.ax+dx*t, s.ay+dy*t
				rr := s.ra + (s.rb-s.ra)*t
				dd := math.Hypot(bx-ex, by-ey) / rr
				if dd <= 1 && 1-dd*dd > best {
					best = 1 - dd*dd
					side = by - ey
				}
			}
			if best > 0 {
				col = mixc(d.main, d.light, 0.4*best)
				if best < 0.3 {
					if side < 0 {
						col = mixc(d.main, d.light, 0.75)
					} else {
						col = d.dark
					}
				}
			} else if cx%int(every) == 0 && bx > edgeX+3 { // stripes
				col = d.dark
			}
			// the folded sheet at the top edge, the hem at the bottom
			if bx < edgeX+2.4 {
				col = mixc(rgb(0xdfe4ee), rgb(0xf4f6fb), 0.5)
				if bx < edgeX+0.5 {
					col = rgb(0xa8b2c8)
				}
			} else if bx > r.footX-1.2 || by > p.covD-0.9 {
				col = shade(d.dark, 0.85)
			} else if by < p.covU+0.7 {
				col = d.light
			}
			r.put(cx, cy, col)
		}
	}
}

func (r *sleepRaster) paintHead(p *sleepPose, d sleepDraw, look sleepLook) {
	hc := p.j[jH]
	const hr = 4.4
	hx, hy := r.cell(hc)
	rad := hr * r.k
	// the neck, from the chest to the head
	sh := bv{(p.j[jSU].x + p.j[jSD].x) / 2, (p.j[jSU].y + p.j[jSD].y) / 2}
	if look.heads != nil { // the character itself, laid on the pillow
		if r.paintSprite(p, d, look.heads) {
			return
		}
	}
	r.limb(hc, sh, 1.9, 2.4, look.skin, func(cx, cy int) bool { return !r.blanketAt(p, cx, cy) }) // never over the blanket
	// long hair spreads on the pillow
	if look.female {
		r.capsule(bv{hc.x - 3.4, hc.y}, bv{hc.x - 3.9, hc.y}, 4.0, 3.2, shade(look.hair, 0.5), nil)
		r.capsule(bv{hc.x - 3.4, hc.y}, bv{hc.x - 3.9, hc.y}, 3.6, 2.8, look.hair, nil)
	}
	// the head disc with its outline
	r.capsule(hc, hc, hr+0.45, hr+0.45, shade(look.skin, 0.4), nil)
	for cy := int(hy - rad - 2); cy <= int(hy+rad+2); cy++ {
		for cx := int(hx - rad - 2); cx <= int(hx+rad+2); cx++ {
			px, py := (float64(cx)+0.5-hx)/r.k*r.mx, (float64(cy)+0.5-hy)/r.k
			if math.Hypot(px, py) > hr {
				continue
			}
			col := look.skin
			hair := false
			switch {
			case p.fv < -0.3: // face in the pillow: all hair
				hair = math.Hypot(px, py) < hr-0.1
			case p.fv > 0.35: // face up: hair on the head end
				hair = px < -1.4+0.9*(p.fv-1)*0 || (px < 0.2 && math.Abs(py) > 3.0)
			default: // profile: hair on top, face strip on the side he looks to
				if p.fs == 0 {
					hair = px < 0
				} else {
					face := py*p.fs > 1.6 && px > -1.2
					hair = !face && !(px > 2.6 && math.Abs(py) > 1.6)
				}
			}
			if hair {
				col = look.hair
				if px < -1.0 && int(px*2+py*3)%3 == 0 { // a lock of hair
					col = shade(look.hair, 0.85)
				}
			}
			r.put(cx, cy, col)
		}
	}
	// the face
	dark := rgb(0x2a1a1a)
	if p.fv > 0.35 {
		// eyes (closed lines; one may open) and mouth
		ey := 1.9 * math.Min(1, p.fv)
		ex := 1.5
		for si, s := range []float64{-1, 1} {
			ecx, ecy := r.cell(bv{hc.x + ex, hc.y + s*ey})
			if d.eyeOpen > 0.4 && si == 0 {
				r.put(int(ecx), int(ecy), rgb(0xf8f8f8))
				r.put(int(ecx)+1, int(ecy), rgb(0x2a2a40))
				r.put(int(ecx), int(ecy)-1, rgb(0xf8f8f8))
				r.put(int(ecx)+1, int(ecy)-1, rgb(0xf8f8f8))
			} else {
				r.put(int(ecx), int(ecy), dark)
				r.put(int(ecx)+1, int(ecy), dark)
			}
		}
		mx0, my0 := r.cell(bv{hc.x + 3.1, hc.y})
		if d.mouthOpen {
			r.put(int(mx0), int(my0), rgb(0x7a1a22))
			r.put(int(mx0)+1, int(my0), rgb(0x7a1a22))
			r.put(int(mx0), int(my0)-1, rgb(0x7a1a22))
			r.put(int(mx0)+1, int(my0)-1, rgb(0x7a1a22))
		} else {
			r.put(int(mx0), int(my0), shade(look.skin, 0.55))
			r.put(int(mx0)+1, int(my0), shade(look.skin, 0.55))
		}
	} else if p.fv >= -0.3 && p.fs != 0 {
		ecx, ecy := r.cell(bv{hc.x + 1.8, hc.y + p.fs*3.3})
		if d.eyeOpen > 0.4 {
			r.put(int(ecx), int(ecy), rgb(0xf8f8f8))
			r.put(int(ecx)+1, int(ecy), rgb(0x2a2a40))
		} else {
			r.put(int(ecx), int(ecy), dark)
			r.put(int(ecx)+1, int(ecy), dark)
		}
		ncx, ncy := r.cell(bv{hc.x + 3.6, hc.y + p.fs*3.9}) // the nose and the ear
		r.put(int(ncx), int(ncy), shade(look.skin, 0.8))
		acx, acy := r.cell(bv{hc.x + 0.2, hc.y - p.fs*0.4})
		r.put(int(acx), int(acy), shade(look.skin, 0.8))
		r.put(int(acx)+1, int(acy), shade(look.skin, 0.8))
	}
}

// ---- upload and draw --------------------------------------------------------------------------------------------

var sleepRasters [3]*sleepRaster // 1P, 2P left, 2P right

func sleepRasterFor(slot int, l sleepLayout) *sleepRaster {
	r := sleepRasters[slot]
	if r == nil || r.w != l.cols || r.h != l.rows {
		r = newSleepRaster(l.cols, l.rows)
		sleepRasters[slot] = r
	}
	r.setLayout(l)
	return r
}

func (r *sleepRaster) draw(dst *ebiten.Image, l sleepLayout) {
	if r.img == nil || r.img.Bounds().Dx() != r.w {
		r.img = ebiten.NewImage(r.w, r.h)
	}
	r.img.WritePixels(r.pix)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(math.Round(l.left), math.Round(l.top))
	dst.DrawImage(r.img, op)
}

// sleeperDraw is the one call: the whole sleeper (body, blanket, pillow over the head) of a bed.
// who: 0 = the 1P bed, 1 = the left bed of 2P, 2 = the right bed.
func (g *Game) sleeperDraw(dst *ebiten.Image, who int, ctx sleepCtx, t float64, cs *CharSet, bp bedPose, main, light, dark color.RGBA) sleepState {
	var l sleepLayout
	if who == 0 {
		l = sleepLayout1P()
	} else {
		l = sleepLayout2P(who - 1)
	}
	r := sleepRasterFor(who, l)
	s := sleepStateAt(ctx, t)
	p := s.pose
	eye, mouth := applyEvent(&p, s, t)
	d := sleepDraw{look: sleepLookOf(cs), main: main, light: light, dark: dark, pillowCol: rgb(0xa2aabb),
		breath: s.breath, eyeOpen: eye, mouthOpen: mouth, pillowOver: 0, enter: bp.enter, t: t, still: ctx.still}
	if who == 0 {
		d.stripeEvery = 22
	} else {
		d.stripeEvery = 14
	}
	renderSleeper(r, p, d)
	r.draw(dst, l)
	return s
}

// sleepFrameBytes: the pixels of a posture painted alone (the tests compare postures).
func sleepFrameBytes(ps sleepPose, who int, look sleepLook) (w, h int, pix []byte) {
	var l sleepLayout
	if who == 0 {
		l = sleepLayout1P()
	} else {
		l = sleepLayout2P(who - 1)
	}
	r := newSleepRaster(l.cols, l.rows)
	r.setLayout(l)
	d := sleepDraw{look: look, main: rgb(0x3a6aa0), light: rgb(0x6a9ac8), dark: rgb(0x2c5688), pillowCol: rgb(0xa2aabb)}
	renderSleeper(r, ps, d)
	return r.w, r.h, r.pix
}

// hugPillow: the second pillow he hugs. v1.9.2: it read as an empty grey outline ("what is that thing in the bed?"):
// the rim was dark and the fill the colour of the sheet. Now it is a plump near-white pillow with a soft blue rim, a
// highlight along the top and a seam down the middle, so nobody takes it for a cable.
func (r *sleepRaster) hugPillow(hug float64, pc color.RGBA) {
	fill := mixc(pc, rgb(0xf6f4ee), 0.7)
	r.limb(bv{11, 7.4}, bv{26, 7.8}, 3.3*hug+0.9, 3.1*hug+0.9, mixc(fill, rgb(0x6a74a0), 0.55), nil)
	r.limb(bv{11, 7.4}, bv{26, 7.8}, 3.3*hug, 3.1*hug, fill, nil)
	r.limb(bv{12.5, 6.2}, bv{24.5, 6.5}, 0.7*hug, 0.7*hug, mixc(fill, rgb(0xffffff), 0.6), nil)    // light on the top
	r.limb(bv{18.5, 5.4}, bv{18.8, 9.6}, 0.35*hug, 0.35*hug, mixc(fill, rgb(0x8890b4), 0.45), nil) // the seam
}
