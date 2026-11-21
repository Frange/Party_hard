package game

import (
	"crypto/sha256"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

// circusWCNames: the props redrawn in v1.4.1 (circusart.go).
var circusWCNames = []string{"tent", "portapotty", "stall", "toilet"}

// circusWCOldStock: sha256 of the pixels of the v1.4.0 stock export of each frame (the files the editor wrote before
// the redraw). The export below only replaces a frame that is this one or the new drawing: never one the user painted.
var circusWCOldStock = map[string][]string{
	"tent": {"7a34851f75f8ccf72e67bf813ce3d01576aafa884776069a04a23e7572b510b9", "560bf18de553e4b741e5095de30541ccd38a13cdb6aa36d29c1d02642b8de74a",
		"9cd67f10cf87f58ace112f07b8f78d71bfccdf3f90080c5b345d483fdaee8c60", "32751a187e19e31c400411926f803761301d649e7e8db6360f2e6e2c6a94739e"},
	"toilet":     {"80b5cf19f7b7d23475ac616af459a866be6140a83cc5072c1e033afc31da0fdf"},
	"portapotty": {"1fd40bc6c1089e9aa5801f521049b06e22a110b18e6f6f572c0829e6d8353d2f", "2aaac664aad2b6d4b2e744a50dade9ac2096202c924c826005d4a9b1106994b1"},
	"stall":      {"0ce99c90e46f11e12eb0c3279591b45e8e7013545745395daf340ff66f33c7a0"},
}

func circusBuiltin(t *testing.T, n string) *PropKind {
	t.Helper()
	k := propKinds[n]
	if k == nil || k.Draw == nil || k.Native != nil {
		t.Fatalf("%s: not the built-in kind", n)
	}
	return k
}

func rawProp(k *PropKind, v int) *pixBuf {
	b := newPix(k.W+2, k.H+2)
	b.ox, b.oy = 1, 1
	k.Draw(b, v)
	return b
}

// The size, footprint, hide and use points did not change with the redraw.
func TestCircusWCKeepGameplay(t *testing.T) {
	type want struct {
		w, h       int
		fw, fh     float64
		vars       int
		hide       bool
		useKind    string
		use        []Vec
		notNoSolid bool
	}
	cases := map[string]want{
		"tent":       {66, 54, 60, 18, 4, false, "", nil, true},
		"portapotty": {28, 48, 26, 8, 2, true, "toilet", []Vec{{0, 10}}, true},
		"stall":      {30, 46, 26, 8, 0, true, "", nil, true},
		"toilet":     {16, 22, 14, 8, 0, false, "toilet", []Vec{{0, 12}}, true},
	}
	for n, w := range cases {
		k := circusBuiltin(t, n)
		if k.W != w.w || k.H != w.h || k.FW != w.fw || k.FH != w.fh || k.Vars != w.vars || k.Hide != w.hide || k.UseKind != w.useKind || k.NoSolid == w.notNoSolid {
			t.Errorf("%s: %+v", n, k)
		}
		if fmt.Sprint(k.Use) != fmt.Sprint(w.use) {
			t.Errorf("%s use %v, want %v", n, k.Use, w.use)
		}
	}
}

// The big top: red/white stripes (main variant), blue and yellow variants, a yellow pennant on the pole, a dark door
// wedge at the bottom centre and the dark outline.
func TestCircusTentArt(t *testing.T) {
	k := circusBuiltin(t, "tent")
	count := func(b *pixBuf, col color.RGBA, x0, y0, x1, y1 int) int {
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if b.get(x, y) == col {
					n++
				}
			}
		}
		return n
	}
	for v := 0; v < 4; v++ {
		b := rawProp(k, v)
		pal := circusTentCols[v]
		if n := count(b, c(pal[0]), 0, 8, 66, 30); n < 150 {
			t.Errorf("v%d: %d stripe pixels in the dome", v, n)
		}
		if n := count(b, c(pal[1]), 0, 8, 66, 30); n < 150 {
			t.Errorf("v%d: %d white pixels in the dome", v, n)
		}
		if n := count(b, c(pal[2]), 34, 0, 42, 3); n < 8 {
			t.Errorf("v%d: pennant %d pixels", v, n)
		}
		if n := count(b, c(circusDoorDark), 26, 44, 41, 52); n < 80 {
			t.Errorf("v%d: door %d dark pixels", v, n)
		}
		if n := count(b, c(circusOutline), 0, 0, 66, 54); n < 120 {
			t.Errorf("v%d: outline %d pixels", v, n)
		}
	}
	if circusTentCols[0][0] != 0xd8283c || circusTentCols[0][1] != 0xf4f0e6 {
		t.Error("the main variant is not red and white")
	}
	if circusTentCols[1][0] == circusTentCols[0][0] || circusTentCols[3][0] == circusTentCols[0][0] {
		t.Error("the colour variants are missing")
	}
	if r := renderPropSprite("tent", k, 0); r.w != 68 || r.h != 56 {
		t.Errorf("sprite %dx%d", r.w, r.h)
	}
}

// Every toilet booth carries a readable "WC": the W glyph in dark ink at the expected place, with plate between.
func TestWCSignOnToilets(t *testing.T) {
	check := func(name string, v, x, y int, ground color.RGBA) {
		b := rawProp(circusBuiltin(t, name), v)
		ink := c(wcInk)
		for j, row := range wcGlyphW {
			for i, ch := range row {
				got := b.get(x+i, y+j)
				if ch == 'X' && got != ink {
					t.Errorf("%s v%d: W pixel (%d,%d) = %v", name, v, i, j, got)
				}
				if ch == '.' && got != ground {
					t.Errorf("%s v%d: W gap (%d,%d) = %v", name, v, i, j, got)
				}
			}
		}
		if b.get(x+6, y+2) != ink && b.get(x+7, y+2) != ink {
			t.Errorf("%s v%d: no C", name, v)
		}
	}
	check("portapotty", 0, 9, 16, c(wcPlate))
	check("portapotty", 1, 9, 16, c(wcPlate))
	check("stall", 0, 10, 17, c(wcPlate))
	check("toilet", 0, 3, 2, c(0xe6eaee))
}

// The asset files of these props are the stock export of the new drawing (the game draws the asset files).
func TestCircusWCAssetsAreStock(t *testing.T) {
	for _, n := range circusWCNames {
		oa, err := loadObjAsset(filepath.Join("assets", "sprites", "objetos", n))
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		k := circusBuiltin(t, n)
		for v, f := range oa.Frames {
			r := renderPropSprite(n, k, v)
			if r.w != f.w || r.h != f.h || string(r.p) != string(f.p) {
				t.Errorf("%s frame %d is not the built-in drawing", n, v)
			}
		}
	}
}

// CIRCUSWC_EXPORT=assets go test -run TestCircusWCExport rewrites only the frames of these four folders (meta kept).
// It refuses a frame that is neither the v1.4.0 stock export nor the new drawing (somebody painted it in the editor).
func TestCircusWCExport(t *testing.T) {
	root := os.Getenv("CIRCUSWC_EXPORT")
	if root == "" {
		t.Skip("set CIRCUSWC_EXPORT to an assets folder")
	}
	for _, n := range circusWCNames {
		oa, err := loadObjAsset(filepath.Join(spritesDir(root, "objetos"), n))
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		k := circusBuiltin(t, n)
		for v, f := range oa.Frames {
			sum := fmt.Sprintf("%x", sha256.Sum256(f.p))
			r := renderPropSprite(n, k, v)
			isNew := r.w == f.w && r.h == f.h && string(r.p) == string(f.p)
			if (v >= len(circusWCOldStock[n]) || sum != circusWCOldStock[n][v]) && !isNew {
				t.Fatalf("%s frame %d was painted by hand: not overwritten", n, v)
			}
		}
		cnt := k.Vars
		if cnt == 0 {
			cnt = 1
		}
		oa.Frames = nil
		for v := 0; v < cnt; v++ {
			oa.Frames = append(oa.Frames, renderPropSprite(n, k, v))
		}
		metaPath := filepath.Join(spritesDir(root, "objetos"), n, "meta.json")
		meta, _ := os.ReadFile(metaPath)
		if err := saveObjAsset(root, oa); err != nil {
			t.Fatal(err)
		}
		if len(meta) > 0 { // the meta file stays byte for byte as it was (only the frames change)
			if err := os.WriteFile(metaPath, meta, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}
