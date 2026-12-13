package game

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// THE LAST STEP: the canvas (960x600, canvas.go) goes on the window filling as much of it as it can: the whole screen
// of a MacBook (16:10), about 90 % of a 16:9 one, with a bar at each side (where the blood of edgeblood.go falls).
//
// A fractional scale (1.8x, 3.5x) with nearest filtering makes some logical pixels one screen pixel wider than others:
// the thin strokes of the pixel font come out uneven. So the picture is first made bigger by a WHOLE number with nearest
// and that one is then shrunk to its size with a linear filter ("sharp bilinear"): every stroke keeps its width and only
// the very edge of a pixel is blended. A whole scale is drawn directly with nearest.

// sim169F: see how a 16:9 screen looks on any monitor.
var sim169F = flag.Bool("sim169", false, "show the game as on a 16:9 screen: the picture is fitted in a 16:9 box of the window or the screen, with its side bars (to see the blood of the bars on a 16:10 Mac)")

// shotSizeF: -shot saves the final screen at this size (the canvas, its bars and their blood) instead of the canvas.
var shotSizeF = flag.String("shotsize", "", "WxH: with -shot, save the final screen as it would be on a screen of this size (debug)")

// finalGeom: where the canvas goes (its scale and top left corner) and the box of the screen that is in use.
type finalGeom struct {
	s, ox, oy float64
	box       image.Rectangle
}

// fitCanvas: the biggest uniform scale of a cw x ch picture in box, centred.
func fitCanvas(cw, ch int, box image.Rectangle) finalGeom {
	s := math.Min(float64(box.Dx())/float64(cw), float64(box.Dy())/float64(ch))
	return finalGeom{s, float64(box.Min.X) + (float64(box.Dx())-float64(cw)*s)/2, float64(box.Min.Y) + (float64(box.Dy())-float64(ch)*s)/2, box}
}

// box169: the biggest 16:9 box of a screen, centred.
func box169(sw, sh int) image.Rectangle {
	w, h := sw, sw*9/16
	if h > sh {
		w, h = sh*16/9, sh
	}
	return image.Rect((sw-w)/2, (sh-h)/2, (sw-w)/2+w, (sh-h)/2+h)
}

// bars: the parts of the box that the canvas leaves free: left, right, above and below it.
func (f finalGeom) bars(cw, ch int) [edgeBars]image.Rectangle {
	x0, y0 := int(math.Round(f.ox)), int(math.Round(f.oy))
	x1, y1 := int(math.Round(f.ox+float64(cw)*f.s)), int(math.Round(f.oy+float64(ch)*f.s))
	b := f.box
	r := [edgeBars]image.Rectangle{
		{image.Pt(b.Min.X, b.Min.Y), image.Pt(x0, b.Max.Y)},
		{image.Pt(x1, b.Min.Y), image.Pt(b.Max.X, b.Max.Y)},
		{image.Pt(x0, b.Min.Y), image.Pt(x1, y0)},
		{image.Pt(x0, y1), image.Pt(x1, b.Max.Y)},
	}
	for i := range r {
		if r[i].Min.X >= r[i].Max.X || r[i].Min.Y >= r[i].Max.Y {
			r[i] = image.Rectangle{}
		}
	}
	return r
}

// simMap: from the cursor ebiten gives (the canvas fitted in the whole window) to the cursor on the 16:9 box.
var simMap struct {
	on      bool
	k, x, y float64
}

func simCursor(x, y int) (int, int) {
	if !simMap.on {
		return x, y
	}
	return int(math.Floor(float64(x)*simMap.k + simMap.x)), int(math.Floor(float64(y)*simMap.k + simMap.y))
}

// finalTarget is what the composition draws on (the screen of ebiten, or an image of a capture).
type finalTarget interface {
	Bounds() image.Rectangle
	DrawImage(img *ebiten.Image, op *ebiten.DrawImageOptions)
	Fill(c color.Color)
}

// composeFinal draws the canvas off on screen at f, and the blood of the bars.
func (g *Game) composeFinal(screen finalTarget, off *ebiten.Image, f finalGeom) {
	cw, ch := off.Bounds().Dx(), off.Bounds().Dy()
	screen.Fill(color.Black)
	whole := hiWhole(f.s)
	if whole { // a whole scale (or a small window): the text goes on the canvas as always (hitext.go)
		g.hiFlushCanvas(off)
	}
	src, s := off, f.s
	op := &ebiten.DrawImageOptions{}
	if s > 1 && math.Abs(s-math.Round(s)) > 0.001 { // sharp bilinear
		k := int(math.Ceil(s))
		if g.sharp == nil || g.sharp.Bounds().Dx() != cw*k || g.sharp.Bounds().Dy() != ch*k {
			if g.sharp != nil {
				g.sharp.Deallocate()
			}
			g.sharp = ebiten.NewImage(cw*k, ch*k)
		}
		up := &ebiten.DrawImageOptions{Blend: ebiten.BlendCopy}
		up.GeoM.Scale(float64(k), float64(k))
		g.sharp.DrawImage(off, up)
		src, s = g.sharp, s/float64(k)
		op.Filter = ebiten.FilterLinear
	} else if s < 1 {
		op.Filter = ebiten.FilterLinear
	}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(math.Round(f.ox), math.Round(f.oy))
	screen.DrawImage(src, op)
	if !whole { // the text of the band and the bubbles at a whole glyph scale on the final screen (hitext.go)
		g.hiDraw(screen, f)
	}
	if g.mode == ModeEditor || !g.edgeOn() {
		return
	}
	for i, r := range f.bars(cw, ch) {
		b := &g.edge.bars[i]
		img := b.picture()
		if img == nil || r.Empty() {
			continue
		}
		bo := &ebiten.DrawImageOptions{}
		bo.GeoM.Scale(float64(r.Dx())/float64(b.w), float64(r.Dy())/float64(b.h))
		bo.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		screen.DrawImage(img, bo)
	}
}

// barSizes: the size of each bar in canvas pixels, for the blood.
func (f finalGeom) barSizes(cw, ch int) (out [edgeBars]image.Point) {
	if f.s <= 0 {
		return
	}
	for i, r := range f.bars(cw, ch) {
		out[i] = image.Pt(int(float64(r.Dx())/f.s), int(float64(r.Dy())/f.s))
	}
	return
}

// DrawFinalScreen implements ebiten.FinalScreenDrawer.
func (g *Game) DrawFinalScreen(screen ebiten.FinalScreen, off *ebiten.Image, geoM ebiten.GeoM) {
	if g.mode == ModeEditor { // the editor as before: whole scales only
		editorFinalScreen(screen, off, geoM)
		return
	}
	sb := screen.Bounds()
	cw, ch := off.Bounds().Dx(), off.Bounds().Dy()
	f := finalGeom{geoM.Element(0, 0), geoM.Element(0, 2), geoM.Element(1, 2), sb}
	simMap.on = false
	if *sim169F {
		sim := fitCanvas(cw, ch, box169(sb.Dx(), sb.Dy()))
		simMap.on, simMap.k, simMap.x, simMap.y = true, f.s/sim.s, (f.ox-sim.ox)/sim.s, (f.oy-sim.oy)/sim.s
		f = sim
	}
	if *shotSizeF == "" { // a capture of another size keeps its own bars
		g.edge.setSizes(f.barSizes(cw, ch))
	}
	g.composeFinal(screen, off, f)
}

// editorFinalScreen keeps the biggest whole scale that fits and centres the picture.
func editorFinalScreen(screen ebiten.FinalScreen, off *ebiten.Image, geoM ebiten.GeoM) {
	s := geoM.Element(0, 0)
	if s < 1 || s == math.Floor(s) {
		ebiten.DefaultDrawFinalScreen(screen, off, geoM)
		return
	}
	k := math.Floor(s)
	sb, ob := screen.Bounds(), off.Bounds()
	ox := math.Round((float64(sb.Dx()) - float64(ob.Dx())*k) / 2)
	oy := math.Round((float64(sb.Dy()) - float64(ob.Dy())*k) / 2)
	screen.Clear()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(ox, oy)
	screen.DrawImage(off, op)
}

// shotScreen: the size of -shotsize (0, 0 = none).
func shotScreen() (w, h int) {
	if n, _ := fmt.Sscanf(*shotSizeF, "%dx%d", &w, &h); n != 2 || w < 64 || h < 64 || w > 8192 || h > 8192 {
		return 0, 0
	}
	return w, h
}

// shotGeom: the geometry of a capture of w x h.
func shotGeom(cw, ch, w, h int) finalGeom {
	box := image.Rect(0, 0, w, h)
	if *sim169F {
		box = box169(w, h)
	}
	return fitCanvas(cw, ch, box)
}

// wholeWindowScale returns the window scale (in logical pixels) closest to want that is a whole
// number of device pixels.
func wholeWindowScale(want float64) (sc float64) {
	dsf := 1.0
	func() {
		defer func() { recover() }()
		if m := ebiten.Monitor(); m != nil {
			if f := m.DeviceScaleFactor(); f > 0 {
				dsf = f
			}
		}
	}()
	return wholeScaleFor(want, dsf)
}

// wholeScaleFor: the logical window scale that is a whole number of device pixels (at least 1 device pixel).
func wholeScaleFor(want, dsf float64) float64 {
	k := math.Floor(want * dsf)
	if k < 1 {
		k = 1
	}
	return k / dsf
}

var _ ebiten.FinalScreenDrawer = (*Game)(nil)
