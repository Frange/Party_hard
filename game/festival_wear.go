package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// COSTUMES: a cheap layer over the head of every guest and player (drawActor calls festWear after the sprite). The
// head is found in the pixels of the very frame that is drawn (the skin of the face), so it follows the stature, the
// bob and the side views of any character. A costume is a list of small rectangles relative to the head; it never
// leaves the 24x44 sprite (festClip). Cops and guards do not wear one.
// ---------------------------------------------------------------------------

type festHeadKey struct {
	cs  *CharSet
	key int
}

// festHeadBox: where the head is in the sprite: hx = the middle column, ht = the top row of the face, and the width of the face.
type festHeadBox struct {
	hx, ht, w int
	ok        bool
}

// festRect: one rectangle of a costume, relative to (hx, ht).
type festRect struct {
	dx, dy, w, h int
	c            color.RGBA
}

func fwr(dx, dy, w, h int, hex uint32) festRect { return festRect{dx, dy, w, h, rgb(hex)} }

// festClip: a costume rectangle in sprite coordinates, cut to the 24x44 picture of the sprite.
func festClip(x, y, w, h int) (int, int, int, int, bool) {
	if x < 0 {
		w += x
		x = 0
	}
	if y < 0 {
		h += y
		y = 0
	}
	if x+w > charW {
		w = charW - x
	}
	if y+h > charH {
		h = charH - y
	}
	return x, y, w, h, w > 0 && h > 0
}

// festHeadOf: the head of the frame (anim, direction, phase) of cs, cached for the party.
func (f *festRun) festHeadOf(cs *CharSet, anim int, d Dir, phase float64) festHeadBox {
	if cs == nil || cs.Spec == nil {
		return festHeadBox{}
	}
	if cs.Spec.Ride != 0 && (anim == AnimWalk || anim == AnimRun) {
		anim, phase = AnimIdle, 0
	}
	n := animFrameCount(anim)
	fi := int(math.Floor(phase)) % n
	if fi < 0 {
		fi += n
	}
	vw := vFront
	switch d {
	case DirUp:
		vw = vBack
	case DirLeft, DirRight:
		vw = vSide
	}
	key := festHeadKey{cs, anim*1000 + vw*100 + fi}
	if hb, ok := f.heads[key]; ok {
		return hb
	}
	hb := festFindHead(cs.frameBuf(anim, vw, fi), cs.Spec)
	if f.heads != nil {
		f.heads[key] = hb
	}
	return hb
}

// festFindHead: the face is the top rows painted in the skin (or mask) colour; with none, the top of the figure.
func festFindHead(b *pixBuf, s *CharSpec) festHeadBox {
	if b == nil || b.w <= 0 || len(b.p) < b.w*b.h*4 {
		return festHeadBox{}
	}
	face := s.Skin
	if s.Mask.A != 0 {
		face = s.Mask
	}
	at := func(x, y int) color.RGBA {
		i := (y*b.w + x) * 4
		return color.RGBA{b.p[i], b.p[i+1], b.p[i+2], b.p[i+3]}
	}
	limit := minI(b.h, 26)
	faceRows := minI(b.h, 19) // the head of every stature starts above this row: skin lower down is a torso or a leg
	// the face is the biggest patch of face colour in the upper part (a raised hand is a small one)
	seen := make([]bool, b.w*limit)
	best, bestN := festHeadBox{}, 0
	if face.A != 0 {
		for sy := 0; sy < faceRows; sy++ {
			for sx := 0; sx < b.w; sx++ {
				if seen[sy*b.w+sx] || at(sx, sy) != face {
					continue
				}
				stack := [][2]int{{sx, sy}}
				seen[sy*b.w+sx] = true
				n, top, x0, x1 := 0, sy, sx, sx
				for len(stack) > 0 {
					c := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					n++
					top = minI(top, c[1])
					x0, x1 = minI(x0, c[0]), maxI(x1, c[0])
					for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
						nx, ny := c[0]+d[0], c[1]+d[1]
						if nx < 0 || ny < 0 || nx >= b.w || ny >= limit || seen[ny*b.w+nx] || at(nx, ny) != face {
							continue
						}
						seen[ny*b.w+nx] = true
						stack = append(stack, [2]int{nx, ny})
					}
				}
				if n > bestN && x1-x0+1 >= 4 {
					// the middle of the first rows of the patch
					sum, cnt := 0, 0
					for y := top; y < top+3 && y < limit; y++ {
						for x := x0; x <= x1; x++ {
							if at(x, y) == face {
								sum += x
								cnt++
							}
						}
					}
					if mid := sum / maxI(cnt, 1); mid >= charCX-6 && mid <= charCX+6 { // the head hangs near the middle of the sprite: a hand stretched far out is not it
						best, bestN = festHeadBox{hx: mid, ht: top, w: x1 - x0 + 1, ok: true}, n
					}
				}
			}
		}
		if bestN >= 8 {
			return best
		}
	}
	for y := 0; y < limit; y++ { // robots, masks without skin: the top of the figure
		n, sum := 0, 0
		for x := charCX - 6; x <= charCX+6 && x < b.w; x++ { // the middle columns: a raised hand or a long hat brim is not the head
			if at(x, y).A > 0 {
				n++
				sum += x
			}
		}
		if n > 0 {
			return festHeadBox{hx: sum / n, ht: y + 1, w: 6, ok: true}
		}
	}
	return festHeadBox{}
}

// festWearer: guests and players wear a costume; cops, guards and the NPC do not.
func (g *Game) festWearer(cs *CharSet) bool {
	for _, p := range g.players() {
		if p != nil && p.cs == cs {
			return true
		}
	}
	for _, gu := range g.guests {
		if gu != nil && gu.cs == cs {
			return true
		}
	}
	return false
}

// festVariant: which costume of the festival this person wears (stable per character).
func festVariant(cs *CharSet, n int) int {
	if cs == nil || cs.Spec == nil || n <= 1 {
		return 0
	}
	s := cs.Spec
	h := int(s.Shirt.R)*7 + int(s.Shirt.G)*13 + int(s.Pants.B)*5 + int(s.Skin.G)*3 + s.Stature*11 + s.Hair2*17
	if h < 0 {
		h = -h
	}
	return h % n
}

// festWear: draw the costume of the festival on the head of a person (called by drawActor, at its own place).
func (g *Game) festWear(dst *ebiten.Image, cs *CharSet, anim int, phase float64, pos Vec, dir Dir, yoff float64, swim bool) {
	f := g.festNow()
	if f == nil || cs == nil || !g.festWearer(cs) {
		return
	}
	hb := f.festHeadOf(cs, anim, dir, phase)
	if !hb.ok {
		return
	}
	view := vFront
	switch dir {
	case DirUp:
		view = vBack
	case DirLeft, DirRight:
		view = vSide
	}
	rs := festCostume(f.def.id, cs, view, f.t)
	flip := dir == DirLeft
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	if swim {
		yoff += 12
	}
	cx, cy := g.wx(pos.X), g.wy(pos.Y)
	for _, r := range rs {
		x, y, w, h, ok := festClip(hb.hx+r.dx, hb.ht+r.dy, r.w, r.h)
		if !ok {
			continue
		}
		if swim && y >= 30 {
			continue
		}
		xl := x
		if flip {
			xl = charW - (x + w)
		}
		sx := math.Round(cx + (float64(xl)-charCX)*sc)
		sy := math.Round(cy + (float64(y)-charBase+yoff)*sc)
		sw := math.Max(1, math.Round(float64(w)*sc))
		sh := math.Max(1, math.Round(float64(h)*sc))
		fillRect(dst, sx, sy, sw, sh, r.c)
	}
}

// festCostume: the rectangles of the costume (relative to the head) for the festival, the person and the view.
// The view tells the front (mask over the eyes), the back (the hat alone) and the side.
func festCostume(id string, cs *CharSet, view int, t float64) []festRect {
	front := view == vFront
	side := view == vSide
	v := 0
	switch id {
	case "navidad":
		// the red Santa hat: the fur band over the forehead, the cone and the white pom-pom hanging on one side
		return []festRect{
			fwr(-4, -1, 9, 2, 0xf4f4f4), fwr(-3, -2, 7, 1, 0xd82a2a), fwr(-2, -3, 5, 1, 0xd82a2a), fwr(-1, -4, 4, 1, 0xd82a2a),
			fwr(0, -5, 3, 1, 0xc02020), fwr(2, -4, 2, 3, 0xd82a2a), fwr(3, -2, 2, 2, 0xf4f4f4),
		}
	case "halloween":
		v = festVariant(cs, 2)
		if v == 0 { // a pumpkin on the head: the whole head, with the face carved in front
			rs := []festRect{
				fwr(-3, -2, 7, 1, 0xf08a20), fwr(-4, -1, 9, 7, 0xf08a20), fwr(-3, 6, 7, 1, 0xd8701a), fwr(0, -4, 2, 2, 0x3a8a2a),
				fwr(-2, -1, 1, 6, 0xd8701a), fwr(2, -1, 1, 6, 0xd8701a),
			}
			if front {
				rs = append(rs, fwr(-3, 1, 2, 2, 0x2a1408), fwr(2, 1, 2, 2, 0x2a1408), fwr(-2, 4, 5, 1, 0x2a1408), fwr(-1, 3, 1, 1, 0x2a1408), fwr(2, 3, 1, 1, 0x2a1408))
			}
			if side {
				rs = append(rs, fwr(1, 1, 2, 2, 0x2a1408), fwr(0, 4, 3, 1, 0x2a1408))
			}
			return rs
		}
		// the witch hat: wide black brim, tall cone with a purple band
		return []festRect{
			fwr(-5, -1, 11, 1, 0x1a1024), fwr(-3, -2, 7, 1, 0x1a1024), fwr(-3, -3, 7, 1, 0x7a3aa8), fwr(-2, -4, 5, 1, 0x1a1024),
			fwr(-1, -5, 3, 1, 0x1a1024), fwr(0, -6, 2, 1, 0x1a1024), fwr(1, -7, 2, 1, 0x1a1024),
		}
	case "valentin":
		v = festVariant(cs, 2)
		if v == 0 { // a red heart on the top of the head
			return []festRect{
				fwr(-2, -4, 2, 1, 0xe8284a), fwr(1, -4, 2, 1, 0xe8284a), fwr(-3, -3, 7, 1, 0xe8284a), fwr(-2, -2, 5, 1, 0xe8284a), fwr(-1, -1, 3, 1, 0xe8284a),
				fwr(0, 0, 1, 1, 0xe8284a), fwr(-2, -4, 1, 1, 0xff9ab0),
			}
		}
		// pink heart glasses over the eyes (the front and the side), a pink ribbon behind
		if front {
			return []festRect{
				fwr(-4, 1, 3, 1, 0xf06a9a), fwr(2, 1, 3, 1, 0xf06a9a), fwr(-4, 2, 3, 2, 0xf06a9a), fwr(2, 2, 3, 2, 0xf06a9a), fwr(-3, 4, 1, 1, 0xf06a9a), fwr(3, 4, 1, 1, 0xf06a9a),
				fwr(-1, 2, 3, 1, 0xf06a9a),
			}
		}
		return []festRect{fwr(-3, -1, 7, 1, 0xf06a9a), fwr(-1, -3, 3, 2, 0xe8284a)}
	case "carnaval":
		v = festVariant(cs, 2)
		cols := [...]uint32{0x9a5ae0, 0x30c0d0, 0xe8c840, 0xe0409a}
		c := cols[festVariant(cs, len(cols)*3)%len(cols)]
		if v == 0 { // the eye mask: a strip over the eyes with a feather on one side
			rs := []festRect{fwr(4, -2, 1, 3, 0xe8c840), fwr(5, -4, 1, 3, c)}
			if front {
				rs = append(rs, fwr(-4, 1, 9, 2, c), fwr(-3, 1, 2, 1, 0x14101a), fwr(1, 1, 2, 1, 0x14101a), fwr(-4, 3, 1, 1, c), fwr(4, 3, 1, 1, c))
			} else if side {
				rs = append(rs, fwr(-1, 1, 5, 2, c), fwr(1, 1, 2, 1, 0x14101a))
			} else {
				rs = append(rs, fwr(-4, 1, 9, 1, c))
			}
			return rs
		}
		// the jester hat: two points, two colours, with bells
		return []festRect{
			fwr(-4, -1, 9, 1, 0xe8c840), fwr(-4, -2, 3, 1, c), fwr(2, -2, 3, 1, 0xe8c840), fwr(-5, -3, 3, 1, c), fwr(3, -3, 3, 1, 0xe8c840),
			fwr(-6, -4, 2, 1, c), fwr(5, -4, 2, 1, 0xe8c840), fwr(-6, -5, 2, 2, 0xf4f4f4), fwr(5, -5, 2, 2, 0xf4f4f4),
		}
	case "nuevo":
		v = festVariant(cs, 2)
		if v == 0 { // the party cone with stripes and a pom-pom
			return []festRect{
				fwr(-3, -1, 7, 1, 0xe8c840), fwr(-2, -2, 5, 1, 0xf4f4f8), fwr(-2, -3, 4, 1, 0xe8c840), fwr(-1, -4, 3, 1, 0xf4f4f8),
				fwr(0, -5, 2, 1, 0xe8c840), fwr(0, -6, 2, 1, 0xf4f4f8),
			}
		}
		// a gold tiara with sparkles that blink
		rs := []festRect{fwr(-3, -1, 7, 1, 0xe8c840), fwr(-2, -2, 1, 1, 0xe8c840), fwr(0, -3, 1, 2, 0xe8c840), fwr(2, -2, 1, 1, 0xe8c840)}
		if int(t*3+float64(len(cs.Spec.Name)))%2 == 0 {
			rs = append(rs, fwr(0, -4, 1, 1, 0xffffff))
		} else {
			rs = append(rs, fwr(-3, -3, 1, 1, 0xffffff))
		}
		return rs
	}
	return nil
}
