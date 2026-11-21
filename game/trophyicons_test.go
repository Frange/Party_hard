package game

import (
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"

	"github.com/hajimehoshi/bitmapfont/v3"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func iconSum(b *pixBuf) uint64 {
	h := fnv.New64a()
	h.Write(b.p)
	return h.Sum64()
}

func iconInk(b *pixBuf) int {
	n := 0
	for i := 3; i < len(b.p); i += 4 {
		if b.p[i] != 0 {
			n++
		}
	}
	return n
}

// every trophy has its own scene from the table (none falls into the fallback), every motif it uses exists and
// leaves the frame free, and every icon is distinct
func TestTrophyIconsEachHasOwnScene(t *testing.T) {
	scenes := map[string]string{}
	for _, tr := range trophyList {
		ic, ok := trophyIconOf(tr)
		if !ok {
			t.Errorf("%s (%s): no scene of its own (falls into the generic icon)", tr.id, tr.name)
			continue
		}
		if len(ic.layers) == 0 {
			t.Errorf("%s: empty scene", tr.id)
		}
		key := ""
		for _, ly := range ic.layers {
			rows, ok := trophyMotifs[ly.m]
			if !ok {
				t.Errorf("%s: unknown motif %q", tr.id, ly.m)
				continue
			}
			w := 0
			for _, r := range rows {
				w = maxI(w, len(r))
			}
			// art + its outline inside the 1 px frame
			if ly.x < 2 || ly.y < 1 || ly.x+w > trophyIconSize-2 || ly.y+len(rows) > trophyIconSize-2 {
				t.Errorf("%s: motif %s at %d,%d (%dx%d) touches the frame", tr.id, ly.m, ly.x, ly.y, w, len(rows))
			}
			key += ly.m + ","
		}
		if o, dup := scenes[key]; dup {
			t.Errorf("%s and %s use the very same scene %s", tr.id, o, key)
		}
		scenes[key] = tr.id
		for _, r := range ic.badge {
			if _, ok := trophyDigits[r]; !ok {
				t.Errorf("%s: badge %q has a glyph without font", tr.id, ic.badge)
			}
		}
	}
	for id := range trophyIcons {
		found := false
		for _, tr := range trophyList {
			found = found || tr.id == id
		}
		if !found {
			t.Errorf("scene for %s, which is not a trophy (stale key?)", id)
		}
	}
}

func TestTrophyIconsNotEmptyAndDistinct(t *testing.T) {
	seen := map[uint64]string{}
	seenScene := map[uint64]string{}
	for _, tr := range trophyList {
		b := trophyIconBuf(tr, false, false)
		ic, _ := trophyIconOf(tr)
		sc := trophyScene(ic)
		if iconInk(sc) < 60 {
			t.Errorf("%s: scene nearly empty (%d px)", tr.id, iconInk(sc))
		}
		h := iconSum(b)
		if o, ok := seen[h]; ok {
			t.Errorf("%s and %s have the same icon", tr.id, o)
		}
		seen[h] = tr.id
		hs := iconSum(sc) // the drawing alone (without tile, frame or number) is also unique
		if o, ok := seenScene[hs]; ok {
			t.Errorf("%s and %s have the same drawing", tr.id, o)
		}
		seenScene[hs] = tr.id
		if iconInk(trophyIconBuf(tr, true, secretTrophy[tr.id])) < 300 {
			t.Errorf("%s: locked silhouette empty", tr.id)
		}
	}
}

// a locked icon has no colour of the scene: only greys (silhouette), and the padlock
func TestTrophyIconsLockedAreGrey(t *testing.T) {
	for _, tr := range trophyList {
		b := trophyIconBuf(tr, true, false)
		for i := 0; i < len(b.p); i += 4 {
			r, g, bl := int(b.p[i]), int(b.p[i+1]), int(b.p[i+2])
			if b.p[i+3] == 0 {
				continue
			}
			if maxI(maxI(r, g), bl)-minI(minI(r, g), bl) > 0x16 {
				t.Errorf("%s: the locked icon shows colour (%02x%02x%02x)", tr.id, r, g, bl)
				break
			}
		}
		if iconSum(b) == iconSum(trophyIconBuf(tr, false, false)) {
			t.Errorf("%s: locked equals unlocked", tr.id)
		}
	}
}

func TestTrophyIconsLockedDoNotReveal(t *testing.T) {
	var first uint64
	for _, tr := range trophyList {
		if !secretTrophy[tr.id] {
			continue
		}
		locked := iconSum(trophyIconBuf(tr, true, true))
		if first == 0 {
			first = locked
		} else if locked != first {
			t.Errorf("%s: the locked secret icon differs from the other secrets (it reveals its kind)", tr.id)
		}
		if locked == iconSum(trophyIconBuf(tr, false, false)) {
			t.Errorf("%s: locked equals unlocked", tr.id)
		}
	}
	if first == 0 {
		t.Fatal("no secret trophies")
	}
}

// TROPHY_SHEET=path.png writes a contact sheet: every icon in colour at x4 with its key below (and the locked look
// of the first ones). Only on demand.
func TestTrophyIconsContactSheet(t *testing.T) {
	path := os.Getenv("TROPHY_SHEET")
	if path == "" {
		t.Skip("set TROPHY_SHEET=out.png")
	}
	const k, cols, cw, ch = 4, 10, 112, 122
	n := len(trophyList) + 3
	rows := (n + cols - 1) / cols
	im := image.NewRGBA(image.Rect(0, 0, cols*cw, rows*ch))
	draw.Draw(im, im.Bounds(), &image.Uniform{color.RGBA{0x12, 0x0c, 0x24, 0xff}}, image.Point{}, draw.Src)
	d := &font.Drawer{Dst: im, Src: image.NewUniform(color.RGBA{0xf4, 0xf0, 0xff, 0xff}), Face: bitmapfont.Face}
	put := func(i int, b *pixBuf, label string) {
		x0, y0 := (i%cols)*cw+(cw-24*k)/2, (i/cols)*ch+4
		for y := 0; y < b.h; y++ {
			for x := 0; x < b.w; x++ {
				c := b.get(x, y)
				if c.A == 0 {
					continue
				}
				draw.Draw(im, image.Rect(x0+x*k, y0+y*k, x0+x*k+k, y0+y*k+k), &image.Uniform{c}, image.Point{}, draw.Src)
			}
		}
		d.Dot = fixed.P((i%cols)*cw+4, (i/cols)*ch+ch-6)
		d.DrawString(label)
	}
	for i, tr := range trophyList {
		put(i, trophyIconBuf(tr, false, false), tr.id)
	}
	put(len(trophyList), trophyIconBuf(trophyList[0], true, false), "locked t_first")
	put(len(trophyList)+1, trophyIconBuf(trophyList[4], true, false), "locked t_k2000")
	put(len(trophyList)+2, trophyIconBuf(trophyList[60], true, true), "locked secret")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		t.Fatal(err)
	}
}

func TestTrophyGridScrollKeepsSelectionVisible(t *testing.T) {
	g := &Game{}
	for sel := 0; sel < len(trophyList); sel++ {
		g.trophySel = sel
		g.trophyKeepVisible()
		if sel < g.trophyScroll || sel >= g.trophyScroll+trophyRows || g.trophyScroll%trophyCols != 0 {
			t.Fatalf("sel %d scroll %d", sel, g.trophyScroll)
		}
	}
}
