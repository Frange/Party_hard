package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// AMBIENT BLOOD (v1.9.205; it replaces the DEBUG experiment of v1.9.1).
//
//  1. Every DEATH of a guest of the party (the "x" of BAJAS x/N: g.total - guests left) is ONE thin drop of blood that starts
//     above the top edge of the screen, at a random x, and falls at its own speed (bloodDrop: 1-2 px wide, 4-6 px tall). At most
//     bloodMaxDrops at once (the rest wait their turn and are counted as lost), they never collide with anything, and they are
//     drawn UNDER the HUD, the signs and the bubbles, so the game always shows through.
//  2. A FRAME OF BLOOD grows along the edges with the deaths of the party (0 deaths: nothing; bloodFullAt deaths or more: the
//     whole irregular frame): blots, drips running down from the top and the sides, pools along the bottom and some satellite
//     drops. It never goes more than bloodInset px inwards (the middle of the screen is never touched). It is a function of the
//     number of deaths only (deterministic: the same frame for the same deaths), painted opaque, whole pixels, into one fixed
//     buffer that is uploaded once per death count (at most bloodFullAt times per party) and drawn see-through (bloodAlpha).
//
// It works in the normal parties of the campaign (1 and 2 players) and in the ROYALE crowd (there it counts the deaths with the
// same cap of drops), never in the menus, the endings, the cinematics, EL INFIERNO (it has its own blood), thumbnails nor the
// duel of the last two of the ROYALE. It uses its own random generator (never g.rng), saves nothing about the party and changes
// nothing of the simulation: with it off, or on, the game is the same. Pools are fixed (no allocation per frame).
//
// WHEN IS IT AVAILABLE: bloodUnlocked() below (today: TODOS CONTRA TI won, g.huntedWon()). Once available there is ONE switch in
// SETTINGS ("Sangre ambiental: SÍ/NO", ambientBloodPref, "ambient_blood" in settings.json, YES by default). DEBUG > REGLAS
// ("Sangre ambiental (experimento)", g.dbg.goreAmb) forces it for a look, and -blooddemo N pretends N deaths (N < 0 = pretend it
// is locked) for captures. A single small notice from Murrey the first time it is unlocked ("blood_notice" in settings.json).
// ---------------------------------------------------------------------------

const (
	bloodMaxDrops  = 40   // drops at once on screen
	bloodMaxPend   = 200  // deaths waiting for a free place
	bloodFullAt    = 60   // deaths at which the frame is complete (more deaths do not add more)
	bloodInset     = 40   // the frame never goes further than this from an edge (tested)
	bloodElems     = 380  // pieces of the frame
	bloodAlpha     = 0.78 // see-through of the whole frame
	bloodSeed      = 20527
	bloodNoticeLen = 5.0 // seconds the unlock notice stays
)

// piece kinds
const (
	bkBlot = iota // a round splash with satellite drops
	bkDrip        // a run that hangs from the edge, with a round head
	bkPool        // flat pool on the bottom edge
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
	state         uint8 // 0 free, 1 falling, 2 splat
	age           float64
}

type bloodState struct {
	built bool
	elems [bloodElems]bloodElem
	rng   *rand.Rand

	drops    [bloodMaxDrops]bloodDrop
	live     bool // the tick follows the party (false: off or not in a party)
	level    int
	lastT    float64
	lastD    int // deaths already turned into drops
	pending  int // deaths waiting to become a drop
	spawnT   float64
	born     int // deaths seen since the party began (a drop each, or lost)
	spawned  int // drops launched
	lost     int // deaths that found no place (more than bloodMaxPend waiting)
	demo     int // -blooddemo: N deaths pretended (< 0: pretend the blood is locked)
	buf      *image.RGBA
	img      *ebiten.Image
	step     int
	noticeT  float64 // > 0: the unlock notice is on (seconds)
	noticeOn bool
}

// ambientBloodPref: the SETTINGS switch (settings.json "ambient_blood"; an old file without it: YES).
// bloodNoticeSeen: the unlock notice was already shown ("blood_notice").
var (
	ambientBloodPref = true
	bloodNoticeSeen  bool
)

// bloodUnlockedReal: THE condition that unlocks the mode. Change only this line to move the unlock to another party/goal.
// Today: TODOS CONTRA TI ("hunted") won at least once (g.huntedWon(): the stat won_<huntedIdx>, progress_migrate.go).
func (g *Game) bloodUnlockedReal() bool { return g.huntedWon() }

// bloodUnlocked: the single wrapper everything asks (settings row, drawing, notice). -blooddemo N (N > 0) pretends it is
// unlocked (captures), -blooddemo -1 pretends it is locked.
func (g *Game) bloodUnlocked() bool {
	if g.ambBlood.demo != 0 {
		return g.ambBlood.demo > 0
	}
	return g.bloodUnlockedReal()
}

// bloodActive: the effect is drawn and ticked now.
func (g *Game) bloodActive() bool {
	if g.mode != ModePlay || thumbMode || g.isHell() || g.fromEditor {
		return false
	}
	if g.royale != nil && g.royale.duel.on { // the duel of the last two has its own look
		return false
	}
	if g.ambBlood.demo > 0 || g.dbg.goreAmb { // capture / DEBUG: forced
		return true
	}
	return g.bloodUnlocked() && ambientBloodPref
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
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(12)), int16(3+r.Intn(5))
			}
		case beBottom:
			e.pos = int16(skew(screenW))
			if r.Intn(100) < 60 {
				e.kind, e.size, e.ln, e.depth = bkPool, int16(2+r.Intn(4)), int16(8+r.Intn(26)), 0
			} else {
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(14)), int16(3+r.Intn(5))
			}
		default:
			e.pos = int16(skew(screenH))
			if r.Intn(100) < 30 {
				e.kind, e.ln, e.depth, e.size = bkDrip, int16(10+r.Intn(40)), int16(r.Intn(6)), int16(1+r.Intn(2))
			} else {
				e.kind, e.depth, e.size = bkBlot, int16(r.Intn(18)), int16(3+r.Intn(6))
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
	st.rng = rand.New(rand.NewSource(bloodSeed + 1))
}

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
		case bkPool:
			w := maxI(3, int(math.Round(float64(e.ln)*k)))
			h := maxI(1, int(math.Round(float64(e.size)*k)))
			x, y := bloodPt(e.edge, pos, 0)
			bloodRect(img, x-w/2, y-h+1, w, h, sh[0])
			bloodRect(img, x-w/4, y-h, w/2, 1, sh[1])
			bloodRect(img, x-w/2+1, y-h+1, maxI(w/3, 1), 1, sh[1])
		}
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
		if st.rng.Intn(4) == 0 {
			w = 2
		}
		*d = bloodDrop{
			x: float64(x), y: -8 - float64(st.rng.Intn(24)), v: 90 + st.rng.Float64()*170,
			stop:  float64(screenH - 6 - st.rng.Intn(26)),
			w:     w,
			trail: 2 + st.rng.Intn(3),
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
	g.bloodNoticeTick(dt)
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
	if st.pending > 0 {
		st.spawnT -= dt
		if st.spawnT <= 0 && st.bloodSpawn() {
			st.pending--
			st.spawnT = 0.05 + st.rng.Float64()*0.12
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
			if d.age > 0.6 {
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

// drawBloodAmbient: the frame and the drops, UNDER the HUD (draw.go calls it where drawGore was).
func (g *Game) drawBloodAmbient(dst *ebiten.Image) {
	if !g.bloodActive() {
		return
	}
	st := &g.ambBlood
	if d := g.bloodDeaths(); d > 0 {
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(bloodAlpha)
		dst.DrawImage(g.bloodLayer(d), op)
	}
	for i := range st.drops {
		d := &st.drops[i]
		switch d.state {
		case 1:
			x, y, w := math.Round(d.x), math.Round(d.y), float64(d.w)
			fillRect(dst, x, y-float64(d.trail), w, float64(d.trail), color.RGBA{0x6e, 0x0a, 0x10, 130})
			fillRect(dst, x, y, w, 2, color.RGBA{0xa4, 0x12, 0x18, 215})
		case 2:
			a := clampF(1-d.age/0.6, 0, 1)
			c := color.RGBA{0x8a, 0x10, 0x16, uint8(190 * a)}
			x, y := math.Round(d.x), math.Round(d.stop)
			fillRect(dst, x-3, y, 7, 1, c)
			fillRect(dst, x-4, y-1, 1, 1, c)
			fillRect(dst, x+4, y-1, 1, 1, c)
			fillRect(dst, x-1, y-2, 3, 1, c)
		}
	}
}

// ---- the unlock notice (Murrey) --------------------------------------------------------------------------------------

const bloodNoticeText = "Murrey: ¡sangre ambiental desbloqueada! Actívala en AJUSTES"

// bloodNoticeTick: the first time the mode is unlocked and the player is in the menu, a notice shows once and is remembered.
func (g *Game) bloodNoticeTick(dt float64) {
	st := &g.ambBlood
	if st.noticeT > 0 {
		st.noticeT += dt
		if st.noticeT > bloodNoticeLen || g.mode != ModeMenu {
			st.noticeT = 0
		}
		return
	}
	if g.mode == ModeMenu && !bloodNoticeSeen && !progressFrozen && g.bloodUnlockedReal() {
		bloodNoticeSeen = true
		saveBindings()
		st.noticeT = 0.0001
	}
}

// bloodNoticeRect: where the notice is (bottom, centred, 16 px from the edge) and whether it is on.
func (g *Game) bloodNoticeRect() (x, y, w, h float64, ok bool) {
	if g.ambBlood.noticeT <= 0 || g.mode != ModeMenu {
		return
	}
	w, h = g.bubbleFor(bloodNoticeText, 1, 10, 6, true)
	w, h = w+2, h+2
	w = math.Ceil(w/2) * 2
	return math.Round(screenW/2 - w/2), screenH - 16 - h, w, h, true
}

func (g *Game) drawBloodNotice(dst *ebiten.Image) {
	x, y, w, h, ok := g.bloodNoticeRect()
	if !ok {
		return
	}
	t := g.ambBlood.noticeT
	a := 1.0
	switch {
	case t < 0.3:
		a = t / 0.3
	case t > bloodNoticeLen-0.4:
		a = (bloodNoticeLen - t) / 0.4
	}
	al := func(v float64) uint8 { return uint8(math.Round(v * clampF(a, 0, 1))) }
	edge := color.RGBA{al(150), al(20), al(24), al(255)}
	fillRect(dst, x, y, w, h, color.RGBA{al(22), 0, 0, al(215)})
	fillRect(dst, x, y, w, 1, edge)
	fillRect(dst, x, y+h-1, w, 1, edge)
	fillRect(dst, x, y, 1, h, edge)
	fillRect(dst, x+w-1, y, 1, h, edge)
	g.textInBox(dst, bloodNoticeText, x+1, y+1, w-2, h-2, color.RGBA{al(255), al(226), al(214), al(255)}, 1, true)
}

// ---- the SETTINGS row ------------------------------------------------------------------------------------------------

const (
	setBloodX, setBloodY = 22.0, 232.0 // under the language box (12 px of air)
	setBloodW, setBloodH = 196.0, 84.0
)

const (
	bloodLockedText = "se desbloquea ganando TODOS CONTRA TI"
	bloodRowTitle   = "SANGRE AMBIENTAL"
)

func init() {
	for es, en := range map[string]string{
		bloodNoticeText:    "Murrey: ambient blood unlocked! Switch it in SETTINGS",
		bloodLockedText:    "unlocks by winning ALL AGAINST YOU",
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

func setBloodOver(mx, my float64) bool {
	return mx >= setBloodX && mx < setBloodX+setBloodW && my >= setBloodY && my < setBloodY+setBloodH
}

// bloodWrap: the lines of the (translated) text that fit in w px at scale 1.
func (g *Game) bloodWrap(s string, w float64) []string {
	s = tr(s)
	if t := tr(huntedTitle); strings.Contains(s, t) { // the name of the party stays on one line
		s = strings.ReplaceAll(s, t, strings.ReplaceAll(t, " ", "\x01"))
	}
	var lines []string
	cur := ""
	word := ""
	flush := func() {
		if word == "" {
			return
		}
		word = strings.ReplaceAll(word, "\x01", " ")
		try := word
		if cur != "" {
			try = cur + " " + word
		}
		if cur != "" && g.textW(try, 1) > w {
			lines = append(lines, cur)
			cur = word
		} else {
			cur = try
		}
		word = ""
	}
	for _, r := range s {
		if r == ' ' {
			flush()
			continue
		}
		word += string(r)
	}
	flush()
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

// settingsBloodLayout: the y (whole pixels) of the title, then of each line of the box. Unlocked: the title and the selector at
// scale 2; locked: the title, a padlock and the lines of the hint. Everything together is centred vertically in the box.
func (g *Game) settingsBloodLayout(unlocked bool) (ty float64, lines []string, ly, lineH float64) {
	_, h1 := textMeasure(g, tr(bloodRowTitle))
	h1 *= pxScale(1)
	const gap = 5.0
	if unlocked {
		label := g.settingsBloodLabel()
		_, h2 := textMeasure(g, tr(label))
		h2 *= pxScale(2)
		top := math.Round(setBloodY + (setBloodH-(h1+gap+h2))/2)
		return top, []string{label}, math.Round(top + h1 + gap), h2
	}
	lines = g.bloodWrap(bloodLockedText, setBloodW-24)
	_, hl := textMeasure(g, "Ag")
	lineH = math.Round(hl*pxScale(1)) + 2
	const lockH = 12.0
	total := h1 + gap + lockH + gap + lineH*float64(len(lines)) - 2
	top := math.Round(setBloodY + (setBloodH-total)/2)
	return top, lines, math.Round(top + h1 + gap + lockH + gap), lineH
}

func (g *Game) settingsBloodLabel() string {
	if ambientBloodPref {
		return "◄ SÍ ►"
	}
	return "◄ NO ►"
}

// drawSettingsBlood: the row of the ambient blood under the language box (the left column of SETTINGS).
func (g *Game) drawSettingsBlood(dst *ebiten.Image) {
	un := g.bloodUnlocked()
	sel := g.setSel == setRowBlood && un
	edge, tc := rgba(0x6a4ab0, 200), rgb(0xffe060)
	if !un {
		edge, tc = rgba(0x6a4ab0, 110), rgb(0x8a86a0)
	}
	fillRect(dst, setBloodX, setBloodY, setBloodW, setBloodH, rgba(0x05070e, 225))
	if sel {
		edge = rgb(0xff6a8a)
		fillRect(dst, setBloodX, setBloodY, setBloodW, setBloodH, rgba(0x6a4ab0, 70))
	}
	fillRect(dst, setBloodX, setBloodY, setBloodW, 1, edge)
	fillRect(dst, setBloodX, setBloodY+setBloodH-1, setBloodW, 1, edge)
	fillRect(dst, setBloodX, setBloodY, 1, setBloodH, edge)
	fillRect(dst, setBloodX+setBloodW-1, setBloodY, 1, setBloodH, edge)
	hc := rgb(0xffa030)
	if sel {
		hc = rgb(0xff6a8a)
	}
	if !un {
		hc = rgb(0x9a7a50)
	}
	cx := setBloodX + setBloodW/2
	ty, lines, ly, lh := g.settingsBloodLayout(un)
	g.drawTextC(dst, bloodRowTitle, cx, ty, hc, 1)
	if un {
		if !ambientBloodPref {
			tc = rgb(0xb8b0d0)
		} else {
			tc = rgb(0xff5a5a)
		}
		g.drawTextC(dst, lines[0], cx, ly, tc, 2)
		return
	}
	// the padlock (pixel art, 9 x 12): body and shackle
	_, h1 := textMeasure(g, tr(bloodRowTitle))
	lx, lyy := math.Round(cx)-4, math.Round(ty+h1*pxScale(1)+5)
	lc := rgb(0xb0a070)
	fillRect(dst, lx+2, lyy, 5, 1, lc)
	fillRect(dst, lx+1, lyy+1, 1, 4, lc)
	fillRect(dst, lx+7, lyy+1, 1, 4, lc)
	fillRect(dst, lx, lyy+5, 9, 7, lc)
	fillRect(dst, lx+4, lyy+7, 1, 3, rgb(0x2a2030))
	for i, l := range lines {
		g.drawTextC(dst, l, cx, ly+float64(i)*lh, tc, 1)
	}
}

// bloodToggle: the switch of SETTINGS (only when unlocked); saved at once.
func (g *Game) bloodToggle() {
	if !g.bloodUnlocked() {
		return
	}
	ambientBloodPref = !ambientBloodPref
	saveBindings()
	g.snd.Play("spark")
}
