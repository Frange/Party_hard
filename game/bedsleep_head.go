package game

import (
	"image/color"
	"math"
)

// bedsleep_head.go: the sleeper IS the character. What lies in the bed is the very sprite the player sees in the wardrobe
// and in the party (the standing frame of the front, back or side view of its CharSet: skin, hair, hat, mask, horns,
// wings, cape, tail, overalls...), copied pixel by pixel and laid down on the pillow, head to the head end of the bed.
// Nothing is cut out or reinterpreted by guessing colours: every sprite is a 24x44 canvas, so one fixed transform lays any
// of them. The legs and feet (and their bumps) under the blanket stay drawn (bedsleep.go); the blanket goes over the sprite.

const (
	sleepSprW    = 24   // every character frame is 24 x 44
	sleepSprH    = 44   //
	sleepHeadRow = 11.5 // the row of the canvas where the middle of the head is
)

// sleepHeads: the three standing views of a character (copied, read only) and the colours of its legs and shoes.
type sleepHeads struct {
	views       [3]*pixBuf // vFront, vBack, vSide
	pants, foot color.RGBA
}

type sleepHeadKey struct {
	cs   *CharSet
	spec *CharSpec
	dr   dressKey
	fat  bool
}

var sleepHeadCache = map[sleepHeadKey]*sleepHeads{}

// sleepHeadsOf reads the sprites of cs. nil only without a character (a test without a game): in the game the sleeper is
// always the sprite of the player.
func sleepHeadsOf(cs *CharSet) *sleepHeads {
	if cs == nil || cs.Spec == nil {
		return nil
	}
	key := sleepHeadKey{cs, cs.Spec, cs.dress, cs.fat}
	if h, ok := sleepHeadCache[key]; ok {
		return h
	}
	if len(sleepHeadCache) > 24 {
		sleepHeadCache = map[sleepHeadKey]*sleepHeads{}
	}
	h := readSleepHeads(cs)
	sleepHeadCache[key] = h
	return h
}

func readSleepHeads(cs *CharSet) (h *sleepHeads) {
	defer func() {
		if recover() != nil {
			h = nil
		}
	}()
	h = &sleepHeads{}
	for _, vw := range []int{vFront, vBack, vSide} {
		b := cs.frameBuf(AnimIdle, vw, 0)
		if b == nil || b.w != sleepSprW || b.h != sleepSprH {
			return nil
		}
		h.views[vw] = b
	}
	f := h.views[vFront]
	h.pants = f.modeRows(30, 38, rgb(0x17111f))
	h.foot = f.modeRows(41, 44, rgb(0x17111f))
	if h.foot.A == 0 {
		h.foot = h.pants
	}
	if h.pants.A == 0 {
		h.pants = h.foot
	}
	return h
}

// px: the colour of a pixel of the sprite (A == 0: nothing there).
func (b *pixBuf) px(x, y int) color.RGBA {
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return color.RGBA{}
	}
	k := (y*b.w + x) * 4
	if b.p[k+3] < 128 {
		return color.RGBA{}
	}
	return color.RGBA{b.p[k], b.p[k+1], b.p[k+2], 255}
}

// modeRows: the commonest opaque colour of some rows (never the colour avoid); A == 0 when there is none.
func (b *pixBuf) modeRows(y0, y1 int, avoid color.RGBA) color.RGBA {
	cnt := map[color.RGBA]int{}
	best, bn := color.RGBA{}, 0
	for y := y0; y < y1; y++ {
		for x := 0; x < b.w; x++ {
			p := b.px(x, y)
			if p.A == 0 || p == avoid {
				continue
			}
			cnt[p]++
			if cnt[p] > bn || (cnt[p] == bn && headLum(p) > headLum(best)) {
				best, bn = p, cnt[p]
			}
		}
	}
	return best
}

func headLum(c color.RGBA) float64 { return 0.3*float64(c.R) + 0.59*float64(c.G) + 0.11*float64(c.B) }

// shutEye: the pixel of an open eye (white next to a dark one) of the face, painted as the lid: the colour of the
// face around it (the darkest neighbour when everything around is dark or white).
func (b *pixBuf) shutEye(x, y int, p color.RGBA) (color.RGBA, bool) {
	if y < 6 || y > 17 || headLum(p) < 225 {
		return p, false
	}
	dark := false
	var lid color.RGBA
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if q := b.px(x+d[0], y+d[1]); q.A > 0 && headLum(q) < 80 {
			dark = true
		}
	}
	if !dark {
		return p, false
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if q := b.px(x+dx, y+dy); q.A > 0 && headLum(q) >= 80 && headLum(q) < 225 {
				lid = q
			}
		}
	}
	if lid.A == 0 {
		return rgb(0x2a1a1a), true
	}
	return lid, true
}

// ---- the puppet: one warp lays the sprite on the pose, and the blanket takes its relief from the same warp ----------------

// the rows of the standing sprite where its head, shoulders, hips, knees and feet are, and the lengths of the same
// stretches of the standing body of the drawn postures (pBack), to know how much a posture folds them
var (
	sprJointRows = [5]float64{sleepHeadRow, 17.5, 30, 37, 43.5}
	sprRefLen    = [4]float64{6.5, 20.5, 13, 12}
)

// spriteWarp: where each cell of the bed falls on the sprite. The sprite is straight, its stretches (head to shoulders,
// shoulders to hips, thigh, shin) folded by what the posture folds, and each joint shifted across by where the posture has it.
type spriteWarp struct {
	b     *pixBuf
	xs    [5]float64 // body x of the joints of the sprite
	as    [5]float64 // body y (across) of the same joints
	sc    float64    // body units per sprite pixel
	flipY bool       // on its side looking down the screen
}

// sleepSpriteView: the view of the sprite the posture shows (face up: front, face down: back, on its side: profile).
func sleepSpriteView(p *sleepPose, hs *sleepHeads) (vw int, flipY bool) {
	switch {
	case p.fv < -0.3:
		return vBack, false
	case p.fv > 0.35:
		return vFront, false
	case p.fs != 0:
		return vSide, p.fs > 0
	}
	return vBack, false
}

func (r *sleepRaster) warpFor(p *sleepPose, hs *sleepHeads) *spriteWarp {
	vw, flip := sleepSpriteView(p, hs)
	b := hs.views[vw]
	if b == nil {
		return nil
	}
	w := &spriteWarp{b: b, flipY: flip, sc: 3 / r.k} // one pixel of the sprite = 3 cells (1P) / 2 cells (2P) of the raster
	if r.k < 2 {
		w.sc = 2 / r.k
	}
	J := func(i int) bv { return p.j[i] }
	mid := func(a, b int) bv { return bv{(J(a).x + J(b).x) / 2, (J(a).y + J(b).y) / 2} }
	chain := [5]bv{J(jH), mid(jSU, jSD), mid(jHU, jHD), mid(jKU, jKD), mid(jFU, jFD)}
	w.xs[0], w.as[0] = chain[0].x, chain[0].y
	for i := 0; i < 4; i++ {
		fold := math.Max(0.3, math.Min(1.1, (chain[i+1].x-chain[i].x)/sprRefLen[i]))
		w.xs[i+1] = w.xs[i] + (sprJointRows[i+1]-sprJointRows[i])*w.sc*fold
		w.as[i+1] = chain[i+1].y
	}
	return w
}

// at: the pixel of the sprite under the body point (bx, by) (and its row and column as numbers).
func (w *spriteWarp) at(bx, by float64) (sx, sy int, row, col float64) {
	switch {
	case bx <= w.xs[0]:
		row = sprJointRows[0] + (bx-w.xs[0])/w.sc
		by -= w.as[0]
	case bx >= w.xs[4]:
		row = sprJointRows[4] + (bx-w.xs[4])/w.sc
		by -= w.as[4]
	default:
		i := 0
		for i < 3 && bx > w.xs[i+1] {
			i++
		}
		u := (bx - w.xs[i]) / math.Max(0.01, w.xs[i+1]-w.xs[i])
		row = sprJointRows[i] + u*(sprJointRows[i+1]-sprJointRows[i])
		by -= w.as[i] + u*(w.as[i+1]-w.as[i])
	}
	col = 11.5 - by/w.sc // a quarter turn: the top of the sprite is the head end of the bed
	if w.flipY {
		col = 11.5 + by/w.sc
	}
	return int(math.Floor(col + 0.5)), int(math.Floor(row)), row, col
}

// bump: how far into the sprite a cell is (0 = outside .. 1 = deep inside), and on which side of the body its edge is
// (-1 up the screen, 1 down): the relief of the blanket over the body of the character.
func (w *spriteWarp) bump(bx, by float64) (depth, side float64) {
	sx, sy, _, _ := w.at(bx, by)
	if w.b.px(sx, sy).A == 0 {
		return 0, 0
	}
	steps := func(dx, dy int) int {
		n := 0
		for n < 3 && w.b.px(sx+dx*(n+1), sy+dy*(n+1)).A > 0 {
			n++
		}
		return n
	}
	m := math.Min(math.Min(float64(steps(1, 0)), float64(steps(-1, 0))), math.Min(float64(steps(0, 1)), float64(steps(0, -1))))
	// lateral edge: the column count grows to the left of the sprite when the screen goes down (not flipped)
	lo, hi := steps(-1, 0), steps(1, 0)
	if lo < hi {
		side = 1 // the edge is the one with the greater y
	} else if hi < lo {
		side = -1
	}
	if w.flipY {
		side = -side
	}
	return 0.15 + 0.45*m, side
}

// paintSprite lays the character down: face up (front view), face down (back view) or on its side (the profile looking
// where p.fs says). The head goes to the head end of the bed, wings, horns, hats and capes included.
func (r *sleepRaster) paintSprite(p *sleepPose, d sleepDraw, hs *sleepHeads) bool {
	w := r.warpFor(p, hs)
	if w == nil {
		return false
	}
	vw, _ := sleepSpriteView(p, hs)
	b := w.b
	closed := d.eyeOpen <= 0.4
	for cy := 0; cy < r.h; cy++ {
		for cx := 0; cx < r.w; cx++ {
			if r.blanketAt(p, cx, cy) {
				continue
			}
			bx, by := r.body(cx, cy)
			if !r.spriteMayShow(p, bx, by) {
				continue
			}
			sx, sy, _, _ := w.at(bx, by)
			c := b.px(sx, sy)
			if c.A == 0 {
				continue
			}
			if closed && vw != vBack {
				if l, ok := b.shutEye(sx, sy, c); ok {
					c = l
				}
			}
			if d.mouthOpen && vw == vFront && sy == 15 && (sx == 11 || sx == 12) {
				c = rgb(0x7a1a22)
			}
			r.put(cx, cy, c)
		}
	}
	return true
}

// spriteMayShow: may a pixel of the lying sprite show at this body point? The head end of the bed (before the fold of the
// blanket) always; past the fold only the foot that is out of the blanket. Anything else of the sprite that reaches beyond
// the blanket's outline (a cape, a wing, a tail that the warp lays outside the mask) was a stray "wrinkle" next to it (v1.9.2).
func (r *sleepRaster) spriteMayShow(p *sleepPose, bx, by float64) bool {
	if bx < p.cover+p.slope*by {
		return true
	}
	near := func(a, b bv, rad float64) bool {
		dx, dy := b.x-a.x, b.y-a.y
		l2 := dx*dx + dy*dy
		t := 0.0
		if l2 > 0 {
			t = math.Max(0, math.Min(1, ((bx-a.x)*dx+(by-a.y)*dy)/l2))
		}
		return math.Hypot(bx-(a.x+dx*t), by-(a.y+dy*t)) <= rad
	}
	if p.covD < 12 && near(p.j[jKD], p.j[jFD], 4.5) {
		return true
	}
	if p.covU > -12 && near(p.j[jKU], p.j[jFU], 4.5) {
		return true
	}
	return false
}
