package game

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// furnArtSpec: what the new furniture drawings must keep from the old ones (size, footprint, use, hiding, light) and
// the last drawn row of the old sprite (fitFootprint lifts the footprint when the drawing ends higher).
type furnArtSpec struct {
	w, h, vars int
	fw, fh     float64
	useKind    string
	use        []Vec
	hide       bool
	light      bool
	bottom     int // last row with alpha > 40 of the stylised sprite (old drawing)
}

var furnArtSpecs = map[string]furnArtSpec{
	"bar":       {76, 38, 2, 74, 14, "drink", []Vec{{-26, 14}, {0, 14}, {26, 14}}, false, false, 38},
	"couch":     {48, 26, 4, 46, 12, "lounge", []Vec{{-12, 14}, {12, 14}}, false, false, 26},
	"armchair":  {26, 26, 4, 24, 12, "lounge", []Vec{{0, 14}}, false, false, 26},
	"sofa":      {28, 62, 4, 26, 56, "lounge", []Vec{{-22, -20}, {-22, -40}}, false, false, 62},
	"bed":       {46, 40, 1, 46, 24, "", nil, false, false, 40},
	"tv":        {30, 32, 1, 24, 8, "lounge", []Vec{{0, 14}}, false, false, 32},
	"plant":     {16, 28, 1, 8, 6, "", nil, false, false, 28},
	"lamp":      {12, 52, 1, 6, 4, "", nil, false, true, 52},
	"bookshelf": {38, 50, 1, 38, 10, "", nil, false, false, 50},
	"fridge":    {22, 40, 1, 22, 8, "", nil, false, false, 40},
	"stool":     {12, 20, 1, 6, 4, "", nil, false, false, 20},
	"closet":    {28, 46, 1, 26, 10, "", nil, true, false, 46},
	"chair":     {18, 26, 2, 14, 6, "lounge", []Vec{{0, 12}}, false, false, 24},
	"table":     {34, 26, 1, 26, 9, "", nil, false, false, 27},
	"counter":   {38, 30, 1, 38, 12, "", nil, false, false, 30},
}

// furnArtOldStock: sha256 (16 hex) of the pixels of every frame of the asset files as the old built-in drawings
// exported them. The export overwrites a file only when it is that old stock export or already the new one.
var furnArtOldStock = map[string][]string{
	"bar":       {"42643dd4ac005346", "3bbebd5c1b714a88"},
	"couch":     {"2cbabd1d79949af6", "98c61046c8cf6e99", "12abb8cdda2be84d", "9ac4116a025506a2"},
	"armchair":  {"d4530bcca14fd104"},
	"sofa":      {"955211cf3deb8a75", "113c4e43826c97b8"},
	"bed":       {"bf4c224cd48277a9"},
	"tv":        {"95876a9838253a77"},
	"plant":     {"8604481ba7067c1d"},
	"lamp":      {"91057a546d6dc6d3"},
	"bookshelf": {"efd18ab4b10d581c"},
	"fridge":    {"3de4c5437e6a8d2c"},
	"stool":     {"d32bc4b1636b5dbc"},
	"closet":    {"e9a7fb3b2a26aa5f"},
	"table":     {"44625c9c5da75efd"},
	"counter":   {"17a9e3a6f71ff02d"},
}

func furnPixHash(b *pixBuf) string { return fmt.Sprintf("%x", sha256.Sum256(b.p))[:16] }

func furnBottom(b *pixBuf) int {
	for y := b.h - 1; y >= 0; y-- {
		for x := 0; x < b.w; x++ {
			if b.get(x, y).A > 40 {
				return y
			}
		}
	}
	return -1
}

// The new drawings keep size, footprint, use points, hiding and light; every variant has a full picture (no empty
// or half-empty sprite), reaches the same bottom row (same fitted footprint) and the colour variants differ.
func TestFurnArtKeepsSizeFootAndUse(t *testing.T) {
	for n, s := range furnArtSpecs {
		k := propKinds[n]
		if k == nil {
			t.Fatalf("%s: missing", n)
		}
		if k.W != s.w || k.H != s.h || k.FW != s.fw || k.FH != s.fh || k.Vars != s.vars && !(s.vars == 1 && k.Vars == 0) {
			t.Errorf("%s: size %dx%d foot %vx%v vars %d, want %dx%d %vx%v %d", n, k.W, k.H, k.FW, k.FH, k.Vars, s.w, s.h, s.fw, s.fh, s.vars)
		}
		if k.UseKind != s.useKind || fmt.Sprint(k.Use) != fmt.Sprint(s.use) || k.Hide != s.hide || k.Light != s.light || k.NoSolid {
			t.Errorf("%s: use %q %v hide %v light %v nosolid %v changed", n, k.UseKind, k.Use, k.Hide, k.Light, k.NoSolid)
		}
		seen := map[string]bool{}
		for v := 0; v < s.vars; v++ {
			b := stylizeSprite(renderPropSprite(n, k, v))
			if b.w != s.w+2 || b.h != s.h+2 {
				t.Errorf("%s %d: sprite %dx%d", n, v, b.w, b.h)
			}
			op := 0
			for i := 3; i < len(b.p); i += 4 {
				if b.p[i] > 40 {
					op++
				}
			}
			if op*100 < s.w*s.h*30 {
				t.Errorf("%s %d: only %d opaque pixels of %d", n, v, op, s.w*s.h)
			}
			if got := furnBottom(b); got != s.bottom {
				t.Errorf("%s %d: last drawn row %d, want %d (the footprint would move)", n, v, got, s.bottom)
			}
			h := furnPixHash(b)
			if seen[h] {
				t.Errorf("%s %d: same picture as another variant", n, v)
			}
			seen[h] = true
		}
	}
}

// Seats: the sitter is drawn over the backrest and under the seat row of seats.go, so the seat cushion of couches,
// armchairs, chairs and stools must start at that row (opaque across the middle).
func TestFurnArtSeatRows(t *testing.T) {
	for _, n := range []string{"couch", "armchair", "chair", "stool"} {
		k := propKinds[n]
		row := seatFrontRow[n]
		b := renderPropSprite(n, k, 0)
		if b.get(b.w/2, row+1).A == 0 || b.get(b.w/2, row+2).A == 0 {
			t.Errorf("%s: no seat at row %d", n, row)
		}
	}
}

// The bar has its BAR sign (three glyphs lit on the dark panel) and red stools; the couches come in red, blue,
// green and mustard.
func TestFurnArtBarAndColours(t *testing.T) {
	b := newPix(78, 40)
	b.ox, b.oy = 1, 1
	drawBarArt(b, 0)
	lit := 0
	for y := 2; y < 7; y++ {
		for x := 32; x < 43; x++ {
			if b.get(x, y) == c(0xffd27a) {
				lit++
			}
		}
	}
	if lit < 25 {
		t.Errorf("BAR sign: %d lit pixels", lit)
	}
	if b.get(25, 27) != c(0xc03a36) || b.get(51, 27) != c(0xc03a36) {
		t.Errorf("no red stools")
	}
	want := []uint32{0x9c3436, 0x3a6898, 0x2e6e48, 0xbc8a2a}
	for v, w := range want {
		if couchFabric(v).md != c(w) {
			t.Errorf("couch %d: %v", v, couchFabric(v).md)
		}
	}
}

// The asset files of these props are the stock export of the new drawings (every variant), with the same anchor,
// footprint and use points as before.
func TestFurnArtAssetsAreStock(t *testing.T) {
	for n := range furnArtOldStock {
		oa, err := loadObjAsset(filepath.Join("assets", "sprites", "objetos", n))
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		k, s := propKinds[n], furnArtSpecs[n]
		if len(oa.Frames) != s.vars || oa.Meta.Variants != (s.vars > 1) {
			t.Fatalf("%s: %d frames (variants %v), want %d", n, len(oa.Frames), oa.Meta.Variants, s.vars)
		}
		for v, f := range oa.Frames {
			r := renderPropSprite(n, k, v)
			if r.w != f.w || r.h != f.h || string(r.p) != string(f.p) {
				t.Errorf("%s frame %d is not the built-in drawing", n, v)
			}
		}
		m := oa.Meta
		if m.AnchorX != s.w/2+1 || m.AnchorY != s.h+1 || m.FootW != int(s.fw) || m.FootH != int(s.fh) || m.UseKind != s.useKind || len(m.UseX) != len(s.use) {
			t.Errorf("%s: meta changed %+v", n, m)
		}
	}
}

// FURNART_EXPORT=assets go test -run TestFurnArtExport rewrites the frames of these props (meta kept, only the
// variants flag follows the new count). A folder whose frames are neither the old stock export nor the new drawing
// (the user painted it in the editor) is left alone and reported.
func TestFurnArtExport(t *testing.T) {
	root := os.Getenv("FURNART_EXPORT")
	if root == "" {
		t.Skip("set FURNART_EXPORT to an assets folder")
	}
	for n, old := range furnArtOldStock {
		oa, err := loadObjAsset(filepath.Join(spritesDir(root, "objetos"), n))
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		k, s := propKinds[n], furnArtSpecs[n]
		stock := true
		for i, f := range oa.Frames {
			h := furnPixHash(f)
			isOld := i < len(old) && h == old[i]
			isNew := i < s.vars && h == furnPixHash(renderPropSprite(n, k, i))
			if !isOld && !isNew {
				stock = false
			}
		}
		if !stock {
			t.Errorf("%s: painted by hand in the editor: not overwritten", n)
			continue
		}
		oa.Frames = nil
		for v := 0; v < s.vars; v++ {
			oa.Frames = append(oa.Frames, renderPropSprite(n, k, v))
		}
		oa.Meta.Variants = s.vars > 1
		if err := saveObjAsset(root, oa); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d frames written", n, s.vars)
	}
}
