package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ---------------------------------------------------------------------------
// CRISP TEXT AT ANY SCREEN SIZE (v1.9.215).
//
// The canvas of 960x600 goes on the screen with a fractional scale on most monitors (3.5x on a 3360x2100 Mac, 1.8x on
// 1920x1080...). Whatever the filter, a pixel font that is made 3.5 times bigger has strokes of 3 and 4 pixels or soft
// edges: the text of the scoreboard and of the bubbles came out blurry. Black frames to get a whole scale were already
// refused (1.9.213), so the TEXT of those two places (the band: g.hudImg, and the bubbles: drawBubbleBox) is not
// painted on the canvas but written down (hiRec) and painted AFTER the canvas has been scaled, directly on the screen,
// at a WHOLE glyph scale (the whole number nearest to canvas scale x text scale), centred on the same place the text
// had on the canvas, with a nearest filter: every stroke is the same whole number of screen pixels, nothing is blended.
// The pictures (sprites, boxes) keep the sharp-bilinear scaling of finalscreen.go.
//
// With a whole canvas scale, or a window smaller than the canvas, the text is simply painted on the canvas as always
// (hiFlushCanvas). Only the real game turns it on (hiEnabled, Main); the tests draw as before.
// ---------------------------------------------------------------------------

// hiEnabled: the real game (Main) defers the text of the band and the bubbles.
var hiEnabled bool

// hiRec: one text line written down on the canvas: s (already translated), its cell box in canvas pixels, colour and
// logical scale.
type hiRec struct {
	s          string
	x, y, w, h float64
	c          color.RGBA
	k          float64
	al         int // hiLeft / hiCentre / hiRight: which point of the text keeps its place when the glyphs are made whole
}

// the alignment the caller used (g.hiAlign, set just before drawText and read once)
const (
	hiLeft = iota
	hiCentre
	hiRight
)

// hiCapture is called by drawText: true when the text was kept for the final screen instead of painted.
func (g *Game) hiCapture(dst *ebiten.Image, s string, x, y float64, c color.RGBA, k float64) bool {
	al := g.hiAlign
	g.hiAlign = hiLeft // read once
	if !g.hiOn || s == "" {
		return false
	}
	dy := 0.0
	switch {
	case g.hudImg != nil && dst == g.hudImg:
	case g.hiBub && g.stagePic != nil && dst == g.stagePic:
		dy = float64(curStageY)
	default:
		return false
	}
	w, h := textMeasure(g, s)
	g.hiRecs = append(g.hiRecs, hiRec{s, x, y + dy, w * k, h * k, c, k, al})
	return true
}

// hiPaint: one line of text with its drop shadow at (x, y) at glyph scale m (shadow: whole pixels).
func (g *Game) hiPaint(dst *ebiten.Image, s string, x, y float64, c color.RGBA, m, sh float64) {
	scale := pxScale(m) // whole already
	op := &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x+sh, y+sh)
	op.ColorScale.ScaleWithColor(color.RGBA{0, 0, 0, 255})
	text.Draw(dst, s, g.face, op)
	op = &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, g.face, op)
}

// hiFlushCanvas paints the kept text on the canvas itself (logical scale) and forgets it.
func (g *Game) hiFlushCanvas(canvas *ebiten.Image) {
	for _, r := range g.hiRecs {
		g.hiPaint(canvas, r.s, r.x, r.y, r.c, r.k, pxOff(r.k))
	}
	g.hiRecs = g.hiRecs[:0]
}

// hiGlyphScale: the whole glyph scale for a text of logical scale k on a canvas scale s: the whole number below s*k (so
// the text never grows out of its box; at 3.5x a scale-1 text is 3) when that is at least 80 % of it; else the one above
// if it is at most 15 % bigger (1.8x -> 2); else the one below anyway (1.5x -> 1). At least 1.
func hiGlyphScale(s, k float64) float64 {
	r := s * k
	lo, hi := math.Floor(r), math.Ceil(r)
	switch {
	case lo < 1:
		return 1
	case lo/r >= 0.8:
		return lo
	case hi/r <= 1.15:
		return hi
	}
	return lo
}

// hiWhole: does the canvas scale already give whole pixels (or is the window smaller than the canvas)?
func hiWhole(s float64) bool { return s < 1.5 || math.Abs(s-math.Round(s)) < 0.001 }

// hiDraw paints the kept text on the final screen (composeFinal, after the canvas) and keeps it for another target.
func (g *Game) hiDraw(screen finalTarget, f finalGeom) {
	if len(g.hiRecs) == 0 {
		return
	}
	b := screen.Bounds()
	if g.hiLayer == nil || g.hiLayer.Bounds().Dx() != b.Dx() || g.hiLayer.Bounds().Dy() != b.Dy() {
		if g.hiLayer != nil {
			g.hiLayer.Deallocate()
		}
		g.hiLayer = ebiten.NewImage(b.Dx(), b.Dy())
	}
	g.hiLayer.Clear()
	for _, r := range g.hiRecs {
		x, y, _, _, m := r.place(f)
		sh := math.Max(1, math.Round(pxOff(r.k)*m/r.k))
		g.hiPaint(g.hiLayer, r.s, x, y, r.c, m, sh)
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
	screen.DrawImage(g.hiLayer, op)
}

// place: where the line goes on the final screen: its top left corner, its size and its whole glyph scale m. The point
// of the alignment keeps its place; the line is centred on its own height.
func (r hiRec) place(f finalGeom) (x, y, w, h, m float64) {
	m = hiGlyphScale(f.s, r.k)
	w, h = r.w/r.k*m, r.h/r.k*m
	ax, left := r.x, 0.0 // the point that keeps its place
	switch r.al {
	case hiCentre:
		ax, left = r.x+r.w/2, -w/2
	case hiRight:
		ax, left = r.x+r.w, -w
	}
	cy := (r.y+r.h/2)*f.s + f.oy
	return math.Round(ax*f.s + f.ox + left), math.Round(cy - h/2), w, h, m
}
