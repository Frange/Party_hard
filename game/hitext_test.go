package game

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestHiGlyphScale(t *testing.T) {
	for _, c := range []struct{ s, k, want float64 }{
		{3.5, 1, 3}, {3.5, 2, 7}, {1.8, 1, 2}, {1.75, 1, 2}, {2.4, 1, 2}, {3, 1, 3}, {1.5, 1, 1}, {1.5, 2, 3}, {1.6, 1, 1}, {1.2, 1, 1},
	} {
		if got := hiGlyphScale(c.s, c.k); got != c.want {
			t.Errorf("hiGlyphScale(%v, %v) = %v, want %v", c.s, c.k, got, c.want)
		}
	}
	if !hiWhole(3) || !hiWhole(1.2) || hiWhole(3.5) || hiWhole(1.8) {
		t.Error("hiWhole")
	}
}

// W215: the text of the band is kept for the final screen (not painted on the blurry canvas) and, at every size, lands
// on whole pixels with a whole glyph scale, inside the screen and inside its own plate / box.
func TestBandTextKeptAndPlacedWhole(t *testing.T) {
	hiEnabled = true
	t.Cleanup(func() { hiEnabled = false })
	g := peLoad(t, 0, false)
	g.mode = ModePlay
	g.lh.closed = true
	g.lvl.graded = true
	canvas := ebiten.NewImage(canvasW, canvasH)
	g.drawCanvas(canvas)
	if len(g.hiRecs) == 0 {
		t.Fatal("no text kept for the final screen")
	}
	var quedan, label *hiRec
	for i := range g.hiRecs {
		switch r := &g.hiRecs[i]; {
		case r.k == 2 && r.s == g.bandLeft():
			quedan = r
		case r.s == "QUEDAN":
			label = r
		}
	}
	if quedan == nil || label == nil {
		t.Fatalf("the QUEDAN count (scale 2) or its label were not kept: %+v", g.hiRecs)
	}
	for _, sz := range [][2]int{{3360, 2100}, {1920, 1080}, {1680, 1050}, {2560, 1440}, {1440, 900}} {
		f := fitCanvas(canvasW, canvasH, image.Rect(0, 0, sz[0], sz[1]))
		if hiWhole(f.s) {
			continue
		}
		for _, r := range g.hiRecs {
			x, y, w, h, m := r.place(f)
			if m != float64(int(m)) || m < 1 || x != float64(int(x)) || y != float64(int(y)) {
				t.Errorf("%v %q: glyph scale %v at %v,%v is not whole", sz, r.s, m, x, y)
			}
			if x < 0 || y+fontInkTop*m < 0 || x+w > float64(sz[0]) || y+h > float64(sz[1])+1 {
				t.Errorf("%v %q: out of the screen", sz, r.s)
			}
			if m/(f.s*r.k) > 1.15 || m/(f.s*r.k) < 0.6 {
				t.Errorf("%v %q: glyphs %.0f%% of the canvas size", sz, r.s, 100*m/(f.s*r.k))
			}
		}
		// the number stays inside its plate, clear of the frame, and the label above it
		qx, qy, qw, qh, _ := quedan.place(f)
		px0, px1 := f.ox+bandNumX*f.s, f.ox+bandNumR*f.s
		if qx < px0+f.s || qx+qw > px1-f.s {
			t.Errorf("%v: the QUEDAN number leaves its plate (%v..%v in %v..%v)", sz, qx, qx+qw, px0, px1)
		}
		if _, ly, _, lh, _ := label.place(f); ly+lh > qy+qh*0.0+f.oy+(bandQuedanY+2)*f.s {
			t.Errorf("%v: the label touches the plate", sz)
		}
	}
}
