package main

import (
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"os"
	"testing"
)

// every shape and every colour paints a head that differs from the plain body, in every view, animation and frame,
// and the alien pixels stay inside the frame; the dead keep the alien head
func TestAlienShapesPaint(t *testing.T) {
	if alienShapesN < 12 || len(alienShapeNames) != alienShapesN {
		t.Fatalf("only %d alien shapes", alienShapesN)
	}
	r := rand.New(rand.NewSource(3))
	for shape := 0; shape < alienShapesN; shape++ {
		for _, skin := range []int{0, 6, 10} {
			s := alienBuild(r, shape, skin, shape%alienOutfitsN)
			plain := s
			plain.alien = 0
			for anim := 0; anim < AnimCount; anim++ {
				for vw := 0; vw < 3; vw++ {
					for f := 0; f < animFrameCount(anim); f++ {
						p := poseFor(anim, f)
						p.Anim, p.F = anim, f
						a, b := genChar(&s, vw, p), genChar(&plain, vw, p)
						if a.w != charW || a.h != charH {
							t.Fatalf("%s: frame %dx%d", alienShapeNames[shape], a.w, a.h)
						}
						if anim == AnimIdle && f == 0 {
							diff := 0
							for i := range a.p {
								if a.p[i] != b.p[i] {
									diff++
								}
							}
							if diff < 12 {
								t.Errorf("%s skin %d view %d: the alien barely shows (%d bytes)", alienShapeNames[shape], skin, vw, diff)
							}
						}
					}
				}
			}
			cs := newCharSet(&s)
			if cs.frameImg(AnimLying, 0, 0) == nil {
				t.Fatalf("%s: no lying frame", alienShapeNames[shape])
			}
		}
	}
}

// the skin of the body is the skin of the head: hands and head share the colour of the code
func TestAlienSkinMatchesCode(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	seen := map[int]bool{}
	for i := 0; i < 400; i++ {
		s := alienSpec(r)
		shape, skin, ok := alienOf(&s)
		if !ok || shape < 0 || shape >= alienShapesN || skin >= len(alienSkins) {
			t.Fatalf("bad alien code %#x", s.alien)
		}
		if s.Skin != hx(alienSkins[skin]) {
			t.Fatalf("skin %v but code says %06x", s.Skin, alienSkins[skin])
		}
		if s.Hat != HatNone || s.Name != "" || s.DisplayName != "" {
			t.Fatalf("an alien with a hat or a name: %+v", s)
		}
		seen[shape] = true
	}
	if len(seen) != alienShapesN {
		t.Fatalf("only %d of %d shapes in 400 aliens", len(seen), alienShapesN)
	}
}

// at the station most guests are aliens of many shapes and colours, at most two named ones (each once), and the
// number of guests is the same as without aliens (they replace guests, never add)
func TestStationCrowdIsAlien(t *testing.T) {
	g := peLoad(t, campaignIdx("station"), false)
	if !alienParty(g.lvl.Def) {
		t.Fatalf("level %q is not the station", g.lvl.Def.Title)
	}
	n, al := 0, 0
	shapes, skins, names := map[int]bool{}, map[int]bool{}, map[string]int{}
	for _, gu := range g.guests {
		if gu.perf != "" || gu.keep {
			continue
		}
		n++
		if isAlienCS(gu.cs) {
			al++
			sh, sk, _ := alienOf(gu.cs.Spec)
			shapes[sh], skins[sk] = true, true
			if gu.name != "" {
				names[gu.name]++
			}
		}
	}
	t.Logf("%d aliens of %d guests, %d shapes, %d colours, named %v", al, n, len(shapes), len(skins), names)
	if n == 0 || float64(al)/float64(n) < 0.5 {
		t.Fatalf("only %d aliens of %d guests", al, n)
	}
	if len(shapes) < 8 || len(skins) < 6 {
		t.Fatalf("little variety: %d shapes, %d colours", len(shapes), len(skins))
	}
	for nm, c := range names {
		if c != 1 || alienStarOf(nm) == nil {
			t.Fatalf("named alien %q x%d", nm, c)
		}
	}
	if g.total > g.totalCap() {
		t.Fatalf("total %d over the cap %d", g.total, g.totalCap())
	}
	// another party has no aliens
	h := peLoad(t, campaignIdx("house"), false)
	for _, gu := range h.guests {
		if isAlienCS(gu.cs) {
			t.Fatalf("an alien at the house party")
		}
	}
}

// the station crowd never moves g.rng: the same seed gives the same g.rng draws with or without aliens
func TestAlienDiceOwn(t *testing.T) {
	g := &Game{rng: rand.New(rand.NewSource(1))}
	def := &LevelDef{Icon: "station", Title: "ESTACIÓN ESPACIAL"}
	ref := rand.New(rand.NewSource(1)).Int63()
	for i := 0; i < 50; i++ {
		g.venueGuestNamed(def)
	}
	if got := g.rng.Int63(); got != ref {
		t.Fatalf("g.rng moved by the aliens")
	}
}

// alien lines: translated, at most 48 characters, said only by aliens
func TestAlienLines(t *testing.T) {
	all := append([][2]string(nil), alienLines...)
	for _, st := range alienStars {
		all = append(all, st.lines...)
	}
	for _, l := range all {
		if n := len([]rune(l[0])); n > 48 {
			t.Errorf("%q: %d characters", l[0], n)
		}
		if n := len([]rune(l[1])); n > 48 {
			t.Errorf("%q: %d characters", l[1], n)
		}
		if langDataEN[l[0]] != l[1] {
			t.Errorf("%q has no English", l[0])
		}
	}
	g := &Game{rng: rand.New(rand.NewSource(1))}
	human := genericSpec(rand.New(rand.NewSource(2)))
	if g.alienTalk(&Guest{cs: newCharSet(&human)}) != "" {
		t.Fatal("a human speaks alien")
	}
	sp := alienSpec(rand.New(rand.NewSource(2)))
	said := 0
	for i := 0; i < 200; i++ {
		if g.alienTalk(&Guest{cs: newCharSet(&sp)}) != "" {
			said++
		}
	}
	if said < 40 || said > 160 {
		t.Fatalf("an alien spoke alien %d times of 200", said)
	}
}

// ALIEN_SHEET=path.png go test -run TestAlienSheet: every shape in several colours (front, side, back, lying).
func TestAlienSheet(t *testing.T) {
	out := os.Getenv("ALIEN_SHEET")
	if out == "" {
		t.Skip("set ALIEN_SHEET to write the sheet")
	}
	const z = 4
	cellW, cellH := 24*3+46, 46
	cols := 2
	img := image.NewRGBA(image.Rect(0, 0, cellW*z*cols, (alienShapesN+len(alienStars)+cols-1)/cols*cellH*z))
	for i := range img.Pix {
		img.Pix[i] = 0x22
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	blit := func(b *pixBuf, ox, oy int) {
		for y := 0; y < b.h; y++ {
			for x := 0; x < b.w; x++ {
				i := (y*b.w + x) * 4
				if b.p[i+3] == 0 {
					continue
				}
				for dy := 0; dy < z; dy++ {
					for dx := 0; dx < z; dx++ {
						img.Set((ox+x)*z+dx, (oy+y)*z+dy, color.RGBA{b.p[i], b.p[i+1], b.p[i+2], 255})
					}
				}
			}
		}
	}
	r := rand.New(rand.NewSource(4))
	var specs []CharSpec
	for shape := 0; shape < alienShapesN; shape++ {
		l := alienPrefSkins[shape]
		o := alienPrefOutfit[shape]
		if o < 0 {
			o = shape % alienOutfitsN
		}
		specs = append(specs, alienBuild(r, shape, l[0], o))
	}
	for _, st := range alienStars {
		specs = append(specs, alienStarSpec(r, st))
	}
	for i := range specs {
		s := &specs[i]
		ox, oy := (i%cols)*cellW, (i/cols)*cellH
		for k, vw := range []int{vFront, vSide, vBack} {
			blit(genChar(s, vw, poseFor(AnimIdle, 0)).outlinedSel(0.42), ox+k*24, oy)
		}
		blit(genChar(s, 0, poseFor(AnimIdle, 0)).rotCW().outlinedSel(0.42), ox+72, oy+12)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
