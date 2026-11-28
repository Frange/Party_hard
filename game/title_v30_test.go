package game

import (
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// the zones that are emptied on the layer of the gags are exactly the ones titleKeepOut protects (the logo and the subtitle +
// tribute), with no gap: every point of titleKeepOut is inside one of the rectangles
func TestTitleGagZonesMatchKeepOut(t *testing.T) {
	zones := titleZones()
	for y := 0; y < screenH; y++ {
		for x := 0; x < screenW; x++ {
			if !titleKeepOut(float64(x), float64(y), 1) {
				continue
			}
			in := false
			for _, z := range zones {
				if x >= z.Min.X-1 && x < z.Max.X+1 && y >= z.Min.Y-1 && y < z.Max.Y+1 {
					in = true
				}
			}
			if !in {
				t.Fatalf("point %d,%d is protected by titleKeepOut but not cleared", x, y)
			}
		}
	}
}

// each of the 15 new titles has its own backdrop and its own actors, they all go through the layer that is cleared over the logo
// and the subtitle, and they draw along the whole timeline without a panic
func TestTitleGagsUseTheLayerAndAreDistinct(t *testing.T) {
	g := titleTestGame(t, false)
	img := ebiten.NewImage(screenW, screenH)
	seen := map[uintptr]int{}
	for v := 16; v <= titleVariantN; v++ {
		vr := titleVarOf(v)
		if vr.fg == nil || vr.bg == nil {
			t.Fatalf("title %d has no backdrop or no actors", v)
		}
		p := reflect.ValueOf(vr.fg).Pointer() // (the backdrops come from one maker with different colours)
		if w, ok := seen[p]; ok {
			t.Errorf("titles %d and %d share the actors", w, v)
		}
		seen[p] = v
		for i := 1; i < v; i++ {
			if o := titleVarOf(i); o.es == vr.es && o.en == vr.en {
				t.Errorf("titles %d and %d have the same name", i, v)
			}
		}
		ti := &titleState{v: v}
		before := titleActorRuns
		n := 0
		for tt := 0.0; tt < tiEnd; tt += 0.05 {
			ti.t = tt
			vr.bg(g, img, ti)
			vr.fg(g, img, ti)
			n++
		}
		if titleActorRuns-before != n {
			t.Errorf("title %d: %d frames but %d runs of the layer of actors", v, n, titleActorRuns-before)
		}
	}
}
