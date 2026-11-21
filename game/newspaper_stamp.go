package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// ---------------------------------------------------------------------------
// THE RUBBER STAMP OF THE FRONT PAGE (v1.8.1, the owner): when the party ends with a player CAUGHT by the police
// (in custody) or DEAD, the newspaper carries a red rubber stamp, tilted, as if it had been inked by hand: "CAZADO"
// (BUSTED) or "MUERTO" (DEAD). If both things happened the graver one counts: MUERTO. With two players either of them
// counts. A normal victory has no stamp. It is drawn OVER the page (the page texture itself is never changed): a small
// picture with its own alpha, in the bottom right corner (clear of the headline, the photo and the masthead), that
// comes down with a hit (large -> normal size, a little shake and the "thud" of the game). Nothing here touches g.rng.
// ---------------------------------------------------------------------------

const (
	stampNone = 0
	stampBust = 1 // "CAZADO"
	stampDead = 2 // "MUERTO"

	stampCX, stampCY = 846, 414 // centre of the stamp on the page (inside the right column, over its lower part)
	stampTilt        = -12.0    // degrees
	stampScale       = 3        // text scale
	stampDelay       = 0.35     // seconds the page is shown before the hit
	stampFall        = 0.14     // seconds of the fall
	stampShake       = 0.30     // seconds of the tremor after the hit
)

var stampRed = color.RGBA{0xb0, 0x18, 0x18, 255}

// paperStampWord: the text of the stamp for a kind, in the language in force.
func paperStampWord(kind int) string {
	switch kind {
	case stampBust:
		return tr("CAZADO")
	case stampDead:
		return tr("MUERTO")
	}
	return ""
}

// paperStampOf: what the stamp of this party is (stampNone on a normal victory): any dead player = MUERTO, else any
// player in custody (or caught and dead by the police) = CAZADO.
func (g *Game) paperStampOf() int {
	kind := stampNone
	for _, p := range g.players() {
		switch {
		case p == nil:
		case p.dead && p.deathWhy == "¡La policía te ha atrapado!":
			kind = maxI(kind, stampBust)
		case p.dead:
			return stampDead
		case p.jail.held:
			kind = maxI(kind, stampBust)
		}
	}
	return kind
}

// stampHash: a fixed pseudo-random value for the ink texture (no game dice).
func stampHash(x, y int) uint32 {
	h := uint32(x)*73856093 ^ uint32(y)*19349663 ^ 0x9e3779b9
	h ^= h >> 13
	h *= 0x85ebca6b
	h ^= h >> 16
	return h
}

// paperStampImage: the stamp as a picture with alpha (premultiplied, like image.RGBA wants): a double frame and the
// word at scale stampScale, tilted, with the worn ink of a rubber stamp. nil for stampNone.
func paperStampImage(kind int) *image.RGBA {
	word := paperStampWord(kind)
	if word == "" {
		return nil
	}
	tw := paperTextW(word)
	const pad = 3
	mask := image.NewAlpha(image.Rect(0, 0, tw+2*pad, 16))
	d := font.Drawer{Dst: mask, Src: image.Opaque, Face: bitmapfont.Face, Dot: fixed.P(pad, pAsc)}
	d.DrawString(word)
	// the flat stamp: bw x bh
	sc := stampScale
	bw, bh := tw*sc+2*22, pInkH*sc+2*14
	flat := make([]bool, bw*bh)
	set := func(x, y int) {
		if x >= 0 && y >= 0 && x < bw && y < bh {
			flat[y*bw+x] = true
		}
	}
	rect := func(x, y, w, h, th int) { // the frame of a rectangle, th thick, corners cut
		for yy := y; yy < y+h; yy++ {
			for xx := x; xx < x+w; xx++ {
				if xx-x < th || x+w-1-xx < th || yy-y < th || y+h-1-yy < th {
					cut := (xx-x+yy-y < 3) || (x+w-1-xx+yy-y < 3) || (xx-x+y+h-1-yy < 3) || (x+w-1-xx+y+h-1-yy < 3)
					if !cut {
						set(xx, yy)
					}
				}
			}
		}
	}
	rect(0, 0, bw, bh, 3)       // the outer frame
	rect(6, 6, bw-12, bh-12, 1) // the inner one: the double border
	for my := 0; my < 16; my++ {
		for mx := 0; mx < tw+2*pad; mx++ {
			if mask.AlphaAt(mx, my).A < 128 {
				continue
			}
			for pass := 0; pass < 2; pass++ { // bold, like the headline
				for dy := 0; dy < sc; dy++ {
					for dx := 0; dx < sc; dx++ {
						set(22+(mx-pad)*sc+dx+pass, 14+(my-pInkTop)*sc+dy)
					}
				}
			}
		}
	}
	// tilt it: every pixel of the result looks back into the flat stamp
	a := stampTilt * math.Pi / 180
	ca, sa := math.Cos(a), math.Sin(a)
	ow := int(math.Ceil(math.Abs(float64(bw)*ca)+math.Abs(float64(bh)*sa))) + 2
	oh := int(math.Ceil(math.Abs(float64(bw)*sa)+math.Abs(float64(bh)*ca))) + 2
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := 0; y < oh; y++ {
		for x := 0; x < ow; x++ {
			dx, dy := float64(x)-float64(ow)/2+0.5, float64(y)-float64(oh)/2+0.5
			sx := int(math.Floor(dx*ca + dy*sa + float64(bw)/2))
			sy := int(math.Floor(-dx*sa + dy*ca + float64(bh)/2))
			if sx < 0 || sy < 0 || sx >= bw || sy >= bh || !flat[sy*bw+sx] {
				continue
			}
			h := stampHash(x, y)
			al := 205
			switch {
			case h%100 < 7: // a worn spot: the ink did not take
				continue
			case h%100 < 22: // thin ink
				al = 130
			}
			o := out.Pix[y*out.Stride+x*4:]
			o[0], o[1], o[2], o[3] = uint8(int(stampRed.R)*al/255), uint8(int(stampRed.G)*al/255), uint8(int(stampRed.B)*al/255), uint8(al)
		}
	}
	return out
}

// paperStampRect: where the stamp lies on the page (screen pixels) for a picture of this size.
func paperStampRect(im *image.RGBA) image.Rectangle {
	if im == nil {
		return image.Rectangle{}
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	x0, y0 := stampCX-w/2, stampCY-h/2
	return image.Rect(x0, y0, x0+w, y0+h)
}

// paperWithStamp: the final page with the stamp on it (what the player sees once the animation ended); used by the
// tests and by anybody who wants the picture of the page without the screen.
func paperWithStamp(page *image.RGBA, kind int) *image.RGBA {
	st := paperStampImage(kind)
	if st == nil {
		return page
	}
	out := image.NewRGBA(page.Bounds())
	copy(out.Pix, page.Pix)
	r := paperStampRect(st)
	for y := 0; y < st.Bounds().Dy(); y++ {
		for x := 0; x < st.Bounds().Dx(); x++ {
			s := st.Pix[y*st.Stride+x*4:]
			if s[3] == 0 {
				continue
			}
			px, py := r.Min.X+x, r.Min.Y+y
			if !(image.Point{px, py}).In(out.Bounds()) {
				continue
			}
			o := out.Pix[out.PixOffset(px, py):]
			for k := 0; k < 3; k++ {
				o[k] = uint8(int(s[k]) + int(o[k])*(255-int(s[3]))/255)
			}
		}
	}
	return out
}

// stampPose: the scale, alpha and shake offset of the stamp after f frames of the page; hit = it has just landed.
func stampPose(f int) (scale, alpha, ox, oy float64, shown bool) {
	t := float64(f)/60 - stampDelay
	if t < 0 {
		return 1, 0, 0, 0, false
	}
	if t < stampFall {
		k := t / stampFall
		return 1 + 1.8*(1-k)*(1-k), k, 0, 0, true
	}
	s := t - stampFall
	if s < stampShake {
		q := 1 - s/stampShake
		return 1, 1, math.Round(math.Sin(s*80) * 4 * q), math.Round(math.Cos(s*65) * 2 * q), true
	}
	return 1, 1, 0, 0, true
}

// drawPaperStamp draws the stamp of the page over dst (the page was already drawn); frames = frames since it appeared.
func (g *Game) drawPaperStamp(dst *ebiten.Image, d *paperData) {
	if d == nil || d.stamp == stampNone {
		return
	}
	pc := &paperC
	if pc.stampTex == nil || pc.stampKind != d.stamp || pc.stampLang != uiLang {
		if pc.stampTex != nil {
			pc.stampTex.Deallocate()
		}
		pc.stampIm = paperStampImage(d.stamp)
		pc.stampTex = ebiten.NewImageFromImage(pc.stampIm)
		pc.stampKind, pc.stampLang = d.stamp, uiLang
	}
	pc.frames++
	scale, alpha, ox, oy, shown := stampPose(pc.frames)
	if !shown {
		return
	}
	if !pc.stampHit && scale == 1 && alpha == 1 {
		pc.stampHit = true
		if g.snd != nil {
			g.snd.Play("thud")
		}
		g.shake = math.Max(g.shake, 0.2)
	}
	r := paperStampRect(pc.stampIm)
	w, h := float64(r.Dx()), float64(r.Dy())
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(r.Min.X)+w/2*(1-scale)+ox, float64(r.Min.Y)+h/2*(1-scale)+oy)
	op.ColorScale.ScaleAlpha(float32(alpha))
	dst.DrawImage(pc.stampTex, op)
}

// dbgPaperStamp is the debug flag -paperstamp (with -leveldonedemo): 1 = the last player (J2 with two) ends in custody,
// 2 = he ends dead; the newspaper must carry the stamp CAZADO / MUERTO.
var dbgPaperStamp int

func (g *Game) paperStampDemo() {
	ps := g.players()
	if dbgPaperStamp == 0 || len(ps) == 0 {
		return
	}
	p := ps[len(ps)-1]
	switch dbgPaperStamp {
	case 1:
		p.jail.held = true
		p.jail.pos = p.pos
	case 2:
		p.dead, p.deathWhy = true, "Un asesino te ha dado caza"
	}
	dbgPaperStamp = 0
}
