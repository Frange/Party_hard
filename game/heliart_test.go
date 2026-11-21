package game

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// the redrawn helicopters (heliart.go): every livery and view is painted, keeps the old canvas
// size, has glass, a dark outline and its own look; the police one carries POLICE.
func TestHeliArtSprites(t *testing.T) {
	countCol := func(b *pixBuf, want func(r, g, bl uint8) bool) int {
		n := 0
		for i := 0; i < len(b.p); i += 4 {
			if b.p[i+3] > 0 && want(b.p[i], b.p[i+1], b.p[i+2]) {
				n++
			}
		}
		return n
	}
	glass := func(r, g, bl uint8) bool { return bl > 150 && bl > r+40 && g > r } // blue glass
	outline := func(r, g, bl uint8) bool { return r == heliOutline.R && g == heliOutline.G && bl == heliOutline.B }
	var sides []*pixBuf
	for i, l := range heliLivery {
		s := genHeliSide(l[0], l[1], int(l[2]))
		if s.w != 112 || s.h != 64 {
			t.Fatalf("livery %d: side sprite %dx%d, want 112x64 (the anchor and the rotors depend on it)", i, s.w, s.h)
		}
		if n := opaque(s); n < 1500 {
			t.Fatalf("livery %d: side sprite almost empty (%d px)", i, n)
		}
		if countCol(s, glass) < 40 {
			t.Fatalf("livery %d: no glass on the side sprite", i)
		}
		if countCol(s, outline) < 150 {
			t.Fatalf("livery %d: no dark outline", i)
		}
		for _, front := range []bool{true, false} {
			v := genHeliView(l[0], l[1], int(l[2]), front)
			if v.w != 64 || v.h != 64 || opaque(v) < 600 {
				t.Fatalf("livery %d front=%v: view %dx%d with %d px", i, front, v.w, v.h, opaque(v))
			}
		}
		for j, o := range sides {
			if same(o, s) {
				t.Fatalf("liveries %d and %d look the same", j, i)
			}
		}
		sides = append(sides, s)
	}
	// the stock sprite keeps the size the anchor (41,34) was set for, and the civil one is different
	st := genHeliStock()
	if st.w != 112 || st.h != 64 {
		t.Fatalf("stock helicopter %dx%d", st.w, st.h)
	}
	civil := genHeliSide(arrHeliBody, arrHeliTrim, 0)
	if same(civil, sides[0]) || opaque(civil) < 1500 {
		t.Fatal("the civil rental helicopter is empty or the police one")
	}
	// POLICE: the white letters stand on the boom of the police livery only
	white := func(r, g, bl uint8) bool { return r > 235 && g > 235 && bl > 240 }
	area := func(b *pixBuf) int {
		n := 0
		for y := 29; y < 34; y++ {
			for x := 62; x < 86; x++ {
				i := (y*b.w + x) * 4
				if b.p[i+3] > 0 && white(b.p[i], b.p[i+1], b.p[i+2]) {
					n++
				}
			}
		}
		return n
	}
	if n := area(genHeliSide(heliLivery[0][0], heliLivery[0][1], int(heliLivery[0][2]))); n < 40 {
		t.Fatalf("POLICE letters missing on the boom (%d white px)", n)
	}
	// the old exported helicopter and the new one are both recognised as stock, a redrawn one is not
	if !heliStockSprite(genHeliStock()) || !heliStockSprite(genHeli().scaled(wk).outlinedSel(0.45)) {
		t.Fatal("a stock helicopter is not recognised")
	}
	if sameSprite(genHeliStock(), genHeli().scaled(wk).outlinedSel(0.45)) {
		t.Fatal("the new helicopter looks like the old one")
	}
	r := genHeliStock()
	for i := 0; i < len(r.p); i += 4 {
		r.p[i], r.p[i+1] = 255-r.p[i], 255-r.p[i+1]
	}
	if heliStockSprite(r) {
		t.Fatal("a redrawn helicopter is taken for the stock one")
	}
	// optional: dump the sprites (x4) to look at them
	if dir := os.Getenv("PH_HELI_DUMP"); dir != "" {
		dump := func(name string, b *pixBuf) {
			s := b.scaled(4)
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			png.Encode(f, image.Image(s.toRGBA()))
		}
		for i, l := range heliLivery {
			dump("side"+string(rune('0'+i)), genHeliSide(l[0], l[1], int(l[2])).outlinedSel(0.45))
			dump("front"+string(rune('0'+i)), genHeliView(l[0], l[1], int(l[2]), true).outlinedSel(0.45))
			dump("rear"+string(rune('0'+i)), genHeliView(l[0], l[1], int(l[2]), false).outlinedSel(0.45))
		}
		dump("civil", civil.outlinedSel(0.45))
		dump("civilfront", genHeliView(arrHeliBody, arrHeliTrim, 0, true).outlinedSel(0.45))
	}
}

// PH_HELI_EXPORT=dir writes the stock helicopter as the export does (to refresh assets/ by hand).
func TestHeliArtExport(t *testing.T) {
	dir := os.Getenv("PH_HELI_EXPORT")
	if dir == "" {
		t.Skip("set PH_HELI_EXPORT to write the sprite")
	}
	b := genHeliStock()
	oa := &ObjAsset{Meta: ObjMeta{Name: "heli", Category: "vehicle", AnchorX: b.w / 2, AnchorY: b.h - 1, FootX: 0, FootY: b.h - 4, FootW: b.w, FootH: 4}, Frames: []*pixBuf{b}}
	if err := saveObjAsset(dir, oa); err != nil {
		t.Fatal(err)
	}
}
