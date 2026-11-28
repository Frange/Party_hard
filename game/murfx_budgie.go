package game

import (
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE BUDGIE (area C: C5 it talks in the menu, C6 its cosmetics).
// C5: now and then (murfxBudEvery seconds of the room's clock) the bird of the room (budgie.go) says a short thing in a small
// bubble: "¡A dormir!", "Tengo sueño"... Only in the menu (not in the scenes of the endings), only while the bird is awake and in
// sight, never during Murrey's talk or the blood, and ONE bubble at a time: while the bird talks, the chat bubble of the fixed Murrey
// hides (murfxBudSpeaking). The bubble sits over the bird (under it near the top) inside the free band of the room and is dropped
// when it would touch the version lines, the mode name or Murrey's own bubble.
// C6: the six optional 2-player trophies (trophies2p.go) give the bird a cosmetic each: party hat, sunglasses, eye mask, tie, crown
// and top hat. Nothing is saved: a cosmetic is active while its trophy is won (old saves get theirs). With several, the room shows
// one of them, chosen by the seed of the room (it changes from one visit to the next).
// ---------------------------------------------------------------------------

const (
	murfxBudShow  = 3.2 // seconds the bubble stays
	murfxBudFirst = 9.0 // the first one, seconds after the room starts
)

// murfxBudEvery: seconds between two sayings (a range, picked by the dice).
func murfxBudEvery(r int) float64 { return 22 + float64(r%19) }

type murfxBudSt struct {
	next, until, last float64
	seed              uint32
	txt               [2]string
	i                 int
	init              bool
	hoverNext         float64 // the pointer may wake it again from this second of the room's clock (3 s after the last saying)
	hoverI            int     // the last greeting (never twice in a row)
}

// murfxBudHoverGap: seconds of silence between two greetings of the pointer.
const murfxBudHoverGap = 3.0

// budHoverPad: the pointer counts as over the bird this far outside its picture.
const budHoverPad = 10.0

// budHoverShot: the debug flag -budgiehover (never set in the game).
var budHoverShot bool

// budCursor: the pointer (a variable so the tests can put it over the bird).
var budCursor = ebiten.CursorPosition

// murfxBudHover: is the pointer over the bird that stands at (x, y)? (its feet when perched, its middle when flying)
func murfxBudHover(x, y float64) bool {
	if budHoverShot { // -budgiehover: the capture of a greeting
		return true
	}
	if mouseMenuOff {
		return false
	}
	cx, cy := budCursor()
	return float64(cx) >= x-budHoverPad-9 && float64(cx) < x+budHoverPad+9 && float64(cy) >= y-budHoverPad-17 && float64(cy) < y+budHoverPad+7
}

// murfxBudGreet: the pointer is over the bird: it says a greeting (not the last one), then keeps quiet for murfxBudHoverGap s.
func (g *Game) murfxBudGreet(t, x, y float64) {
	b := &murfxBud
	if !b.init || t < b.until || t < b.hoverNext || len(murfxBudHello) == 0 || !murfxBudHover(x, y) {
		return
	}
	if !g.murfxBudMayTalkHover(true) || g.kofi.ask || g.helpOv || g.trophyOv {
		return
	}
	n := b.rnd(len(murfxBudHello))
	if len(murfxBudHello) > 1 && n == b.hoverI {
		n = (n + 1) % len(murfxBudHello)
	}
	b.hoverI, b.txt = n, murfxBudHello[n]
	b.until = t + murfxBudShow
	b.hoverNext = b.until + murfxBudHoverGap
	b.next = math.Max(b.next, b.until+murfxBudHoverGap)
}

var murfxBud murfxBudSt

// murfxBudPos: where the bird was drawn the last frame (the tests put the pointer there).
var murfxBudPos Vec

// the debug hooks of the captures (never set in the game): PH_MURFX_BUD = cosmetic 0..5 shown (whatever the trophies say),
// PH_MURFX_BUDSAY = 1 the bird talks at once.
var (
	murfxBudForce    = envInt("PH_MURFX_BUD", -1)
	murfxBudSayForce = envInt("PH_MURFX_BUDSAY", 0) == 1
)

func envInt(k string, def int) int {
	s := os.Getenv(k)
	if s == "" {
		return def
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return def
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// murfxBudSpeaking: the bird has a bubble up now (Murrey's chat bubble hides meanwhile).
func murfxBudSpeaking(t float64) bool {
	return murfxBud.init && t < murfxBud.until && t >= murfxBud.until-murfxBudShow
}

// ---- C5 ---------------------------------------------------------------------------------------------------------------

// murfxBudDice: its own dice.
func (b *murfxBudSt) rnd(n int) int {
	if b.seed == 0 {
		b.seed = 2463534242
	}
	b.seed ^= b.seed << 13
	b.seed ^= b.seed >> 17
	b.seed ^= b.seed << 5
	if n <= 1 {
		return 0
	}
	return int(b.seed>>8) % n
}

// murfxBudMayTalk: the room is in a state where the bird may talk.
func (g *Game) murfxBudMayTalk() bool { return g.murfxBudMayTalkHover(false) }

// murfxBudMayTalkHover: the same; the greeting of the pointer (hover) is also allowed while a gag of the room plays (they last 4-9 s
// every 20-60 s: before, a pointer over the bird during one was ignored), except the gag where the bird itself talks.
func (g *Game) murfxBudMayTalkHover(hover bool) bool {
	if g.mode != ModeMenu || bedSceneBird || bedSceneDead || len(murfxBudgie) == 0 {
		return false
	}
	if g.murray.phase != murrayIdle || g.blood.on || g.allFx.on || g.murChat.bye || (gagNowID >= 0 && !(hover && gagNowID != gagBudgie)) {
		return false
	}
	return true // awake, flying or asleep in its cage (it talks in its sleep): it is in the room
}

// murfxBudStep: the clock of the sayings (t: the clock of the room, as drawBudgie gets it).
func (g *Game) murfxBudStep(t float64) {
	b := &murfxBud
	if !b.init || t < b.last-0.5 { // a new room
		first := murfxBudFirst
		if murfxBudSayForce {
			first = 0.2
		}
		*b = murfxBudSt{init: true, seed: b.seed, i: -1, next: t + first}
	}
	b.last = t
	if t < b.until || t < b.next {
		return
	}
	if !g.murfxBudMayTalk() {
		b.next = t + 1.5
		return
	}
	n := b.rnd(len(murfxBudgie))
	if len(murfxBudgie) > 1 && n == b.i {
		n = (n + 1) % len(murfxBudgie)
	}
	b.i, b.txt = n, murfxBudgie[n]
	b.until = t + murfxBudShow
	b.next = b.until + murfxBudEvery(b.rnd(1000))
}

// murfxBudBubbleRect: where the bubble goes for a bird at (x, y) (its feet or middle) and the text; ok = it fits clear of the others.
// It tries above the bird, under it, to its left and to its right (the perches under the panel at the top right and the showcase
// have no free band above them: before v1.9.1 their bubble was silently dropped and the greeting of the pointer "did nothing").
func (g *Game) murfxBudBubbleRect(x, y float64, txt string) (bx, by, bw, bh float64, below, ok bool) {
	bw, bh = g.bubbleFor(txt, 1, 8, 5, false) // ink + 8 px of paper each side and 5 above and below (textInBox centres the text)
	maxX := float64(screenW) - menuCornerMargin - bw
	cx := math.Max(312, math.Min(maxX, math.Round(x-bw/2)))
	type cand struct {
		x, y  float64
		below bool
	}
	cs := []cand{
		{cx, math.Round(y) - 12 - 6 - bh - 4, false},               // above the bird, with the tail
		{cx, math.Round(y) + 8 + 4, true},                          // under it
		{math.Round(x) - 12 - bw, math.Round(y) - bh/2 - 6, false}, // to its left
		{math.Round(x) + 12, math.Round(y) - bh/2 - 6, false},      // to its right
	}
	for i, c := range cs {
		if i == 0 && c.y < 16 {
			continue
		}
		c.x = math.Max(312, math.Min(maxX, c.x))
		c.y = math.Max(16, c.y)
		if i >= 2 { // beside the bird the tail has no room: the bubble just stands next to it
			c.below = false
		}
		clear := true
		for _, r := range g.murfxBudAvoid() {
			if c.x < r[0]+r[2]+8 && c.x+bw+8 > r[0] && c.y < r[1]+r[3]+8 && c.y+bh+8 > r[1] {
				clear = false
			}
		}
		if i == 0 || clear || (!ok && i == len(cs)-1) {
			bx, by, below = c.x, c.y, c.below
		}
		if clear {
			return bx, by, bw, bh, below, true
		}
	}
	return bx, by, bw, bh, below, false
}

// murfxBudAvoid: the rects of the menu that the bubble of the bird must keep clear of (x, y, w, h).
func (g *Game) murfxBudAvoid() [][4]float64 {
	r := [][4]float64{
		{430, 224, 176, 18}, // the name of the mode under the window sill (menutier.go)
		{0, 480, 960, 60},   // the version lines and the foot of the menu
		{0, 0, 304, 540},    // the list of rows, the logo and the title
		{788, 8, 164, 112},  // the question mark, the trophy count and the panel of COMPLETADO / Faltan (top right)
	}
	if g.murrayIconShown() {
		x, y, w, h := murrayIconRect()
		r = append(r, [4]float64{x, y, w, h})
	}
	return r
}

// murfxBudgieSay draws the bubble of the bird (called at the end of drawBudgie with its place).
func (g *Game) murfxBudgieSay(dst *ebiten.Image, t, x, y float64) {
	murfxBudPos = Vec{x, y}
	g.murfxBudStep(t)
	g.murfxBudGreet(t, x, y)
	if !murfxBudSpeaking(t) {
		return
	}
	txt := pickLang(murfxBud.txt)
	bx, by, bw, bh, below, ok := g.murfxBudBubbleRect(x, y, txt)
	if !ok {
		return
	}
	ink, paper := rgb(0x14121c), rgb(0xfffaf0)
	fillRect(dst, bx-2, by-2, bw+4, bh+4, ink)
	fillRect(dst, bx, by, bw, bh, paper)
	tx := math.Round(math.Max(bx+6, math.Min(bx+bw-10, x-2))) // the tail points at the bird
	if below {
		fillRect(dst, tx, by-4, 4, 2, ink)
		fillRect(dst, tx+1, by-3, 2, 2, paper)
	} else {
		fillRect(dst, tx, by+bh, 4, 4, ink)
		fillRect(dst, tx+1, by+bh, 2, 3, paper)
	}
	g.textInBox(dst, txt, bx, by, bw, bh, ink, 1, false) // ink text, no shadow, whole scale and whole pixels, centred by its ink (textfix.go)
}

// ---- C6 ---------------------------------------------------------------------------------------------------------------

// murfxCosmeticTrophy: the optional trophy that gives each cosmetic, in the order of murfxCosmeticNames.
var murfxCosmeticTrophy = [6]string{"t2_duet", "t2_five", "t2_distract", "t2_heal3", "t2_clean", "t2_tired"}

const (
	budPartyHat = iota
	budShades
	budMask
	budTie
	budCrown
	budTopHat
)

// murfxCosmeticsWon: the cosmetics the save has (the trophy is won).
func (g *Game) murfxCosmeticsWon() []int {
	var out []int
	for i, id := range murfxCosmeticTrophy {
		if g.progress.Trophies[id] {
			out = append(out, i)
		}
	}
	return out
}

// murfxCosmeticNow: the one the bird wears in this room (-1: none).
func (g *Game) murfxCosmeticNow(seed uint32) int {
	if murfxBudForce >= 0 && murfxBudForce < len(murfxCosmeticTrophy) {
		return murfxBudForce
	}
	won := g.murfxCosmeticsWon()
	if len(won) == 0 {
		return -1
	}
	return won[int(seed)%len(won)]
}

// the head of the bird in the pictures: the top row of the head (columns x0..x1), the eye, the chest
type budHead struct{ x0, x1, top, eyeX, eyeY, chX, chY int }

var (
	budHeadPerch = budHead{2, 4, 0, 3, 1, 3, 3} // budgiePerchImg, 6 x 12, looking right
	budHeadFly   = budHead{6, 8, 2, 7, 3, 6, 4} // budgieFlyImg, 11 x 8, looking right
)

// hatPx: one pixel of a cosmetic, in the coordinates of the picture of the bird looking right (it may be above it: y < 0).
type hatPx struct {
	x, y int
	hex  uint32
}

// murfxHatPixels: the pixels of cosmetic k over the bird (perched or flying). Pure.
func murfxHatPixels(k int, flying bool) []hatPx {
	h := budHeadPerch
	if flying {
		h = budHeadFly
	}
	var out []hatPx
	px := func(cx, cy int, hex uint32) { out = append(out, hatPx{cx, cy, hex}) }
	cx := (h.x0 + h.x1) / 2
	switch k {
	case budPartyHat:
		px(cx, h.top-3, 0xf0d040)
		px(cx, h.top-2, 0xd02848)
		px(h.x0, h.top-1, 0xd02848)
		px(cx, h.top-1, 0xf4f0e0)
		px(h.x1, h.top-1, 0xd02848)
	case budShades:
		px(h.eyeX-1, h.eyeY, 0x14141c)
		px(h.eyeX, h.eyeY, 0x2a2a44)
		px(h.eyeX+1, h.eyeY, 0x14141c)
	case budMask:
		px(h.eyeX-2, h.eyeY, 0x7a2a9a)
		px(h.eyeX-1, h.eyeY, 0x7a2a9a)
		px(h.eyeX+1, h.eyeY, 0x7a2a9a)
		px(h.eyeX, h.eyeY-1, 0x7a2a9a)
	case budTie:
		px(h.chX, h.chY, 0x701018)
		px(h.chX, h.chY+1, 0xd02828)
		px(h.chX, h.chY+2, 0xd02828)
	case budCrown:
		px(h.x0, h.top-2, 0xf0c030)
		px(h.x1, h.top-2, 0xf0c030)
		px(h.x0, h.top-1, 0xf0c030)
		px(cx, h.top-1, 0xd02848)
		px(h.x1, h.top-1, 0xf0c030)
	case budTopHat:
		for x := h.x0 - 1; x <= h.x1+1; x++ {
			px(x, h.top-1, 0x14141c)
		}
		for y := h.top - 4; y <= h.top-2; y++ {
			for x := h.x0; x <= h.x1; x++ {
				c := uint32(0x14141c)
				if y == h.top-2 {
					c = 0xb02838
				}
				px(x, y, c)
			}
		}
	}
	return out
}

// murfxBudgieHat draws the cosmetic over the bird whose picture has its top left corner at (ox, oy), w pixels wide (mirrored when it
// looks left). Whole pixels of 1 x 1, like the bird.
func (g *Game) murfxBudgieHat(dst *ebiten.Image, k int, ox, oy float64, w int, face int, flying bool) {
	if k < 0 {
		return
	}
	for _, p := range murfxHatPixels(k, flying) {
		x := float64(p.x)
		if face < 0 {
			x = float64(w - 1 - p.x)
		}
		fillRect(dst, math.Round(ox)+x, math.Round(oy)+float64(p.y), 1, 1, rgb(p.hex))
	}
}
