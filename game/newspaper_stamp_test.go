package game

import (
	"image"
	"testing"
)

func stampPage(t *testing.T, two bool) (*image.RGBA, *paperLayout) {
	t.Helper()
	pw := paperNoWear
	t.Cleanup(func() { paperNoWear = pw })
	paperNoWear = true
	return renderPaper(paperSample(paperFacts{level: "5", seed: 77, kills: 5}, two, false, 3), 0)
}

func TestPaperStampKindFromThePlayers(t *testing.T) {
	g := twoGame(true)
	if k := g.paperStampOf(); k != stampNone {
		t.Fatalf("normal victory: no stamp, got %d", k)
	}
	g.p2.jail.held = true
	if k := g.paperStampOf(); k != stampBust {
		t.Fatalf("J2 in custody: CAZADO, got %d", k)
	}
	g.p.dead, g.p.deathWhy = true, "Un asesino te ha dado caza"
	if k := g.paperStampOf(); k != stampDead {
		t.Fatalf("one dead and one caught: the graver one, MUERTO, got %d", k)
	}
	g.p.dead, g.p2.jail.held = false, false
	g.p2.dead, g.p2.deathWhy = true, "¡La policía te ha atrapado!"
	if k := g.paperStampOf(); k != stampBust {
		t.Fatalf("caught by the police and out: CAZADO, got %d", k)
	}
	g.p2.deathWhy = "¡La policía te ha disparado!"
	if k := g.paperStampOf(); k != stampDead {
		t.Fatalf("shot: MUERTO, got %d", k)
	}
	g1 := twoGame(false) // one player
	if k := g1.paperStampOf(); k != stampNone {
		t.Fatalf("1P normal victory: no stamp, got %d", k)
	}
	g1.p.jail.held = true
	if k := g1.paperStampOf(); k != stampBust {
		t.Fatalf("1P caught: CAZADO, got %d", k)
	}
	g1.p.dead = true
	if k := g1.paperStampOf(); k != stampDead {
		t.Fatalf("1P dead: MUERTO, got %d", k)
	}
}

func TestPaperStampDrawnInEachCaseAndNotOnAVictory(t *testing.T) {
	for _, two := range []bool{false, true} {
		page, _ := stampPage(t, two)
		if same := paperWithStamp(page, stampNone); same != page {
			t.Fatal("no stamp on a normal victory: the page is returned as it is")
		}
		for _, kind := range []int{stampBust, stampDead} {
			im := paperStampImage(kind)
			if im == nil {
				t.Fatalf("kind %d: no picture", kind)
			}
			ink := 0
			for i := 3; i < len(im.Pix); i += 4 {
				if im.Pix[i] > 0 {
					ink++
				}
			}
			if ink < 800 {
				t.Fatalf("kind %d: the stamp has almost no ink (%d)", kind, ink)
			}
			out := paperWithStamp(page, kind)
			r := paperStampRect(im)
			changed := 0
			b := page.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if page.RGBAAt(x, y) != out.RGBAAt(x, y) {
						changed++
						if !(image.Point{x, y}).In(r) {
							t.Fatalf("kind %d: a pixel changed outside the stamp box at %d,%d", kind, x, y)
						}
					}
				}
			}
			if changed < 500 {
				t.Fatalf("kind %d two=%v: the stamp is not drawn on the page (%d px)", kind, two, changed)
			}
		}
	}
	if paperStampImage(stampNone) != nil {
		t.Fatal("no picture for none")
	}
}

func TestPaperStampClearOfHeadlinePhotoAndEdges(t *testing.T) {
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		_, lay := stampPage(t, two)
		for _, lang := range []string{"es", "en"} {
			old := uiLang
			uiLang = lang
			for _, kind := range []int{stampBust, stampDead} {
				r := paperStampRect(paperStampImage(kind))
				if r.Min.X < 16 || r.Min.Y < 16 || r.Max.X > screenW-16 || r.Max.Y > screenH-16 {
					t.Errorf("%s kind %d: the stamp %v is too near the edge", lang, kind, r)
				}
				for _, b := range lay.blocks {
					switch b.kind {
					case "masthead", "headline", "dek", "photo", "footer":
						if r.Overlaps(image.Rect(b.x-12, b.y-12, b.x+b.w+12, b.y+b.h+12)) {
							t.Errorf("%s kind %d two=%v: the stamp %v touches %s %v", lang, kind, two, r, b.kind, b)
						}
					}
				}
			}
			uiLang = old
		}
	}
}

func TestPaperStampWordsAndAnimation(t *testing.T) {
	snapshotLang(t)
	uiLang = "es"
	if paperStampWord(stampBust) != "CAZADO" || paperStampWord(stampDead) != "MUERTO" {
		t.Fatal("ES words")
	}
	uiLang = "en"
	if paperStampWord(stampBust) != "BUSTED" || paperStampWord(stampDead) != "DEAD" {
		t.Fatalf("EN words: %q %q", paperStampWord(stampBust), paperStampWord(stampDead))
	}
	if _, _, _, _, shown := stampPose(0); shown {
		t.Fatal("the stamp waits before the hit")
	}
	s0, a0, _, _, _ := stampPose(22)
	if s0 <= 1.2 || a0 >= 1 {
		t.Fatalf("it starts big and faint (scale %.2f alpha %.2f)", s0, a0)
	}
	moved := false
	for f := 31; f < 47; f++ {
		if _, _, ox, oy, _ := stampPose(f); ox != 0 || oy != 0 {
			moved = true
		}
	}
	if !moved {
		t.Fatal("the hit shakes it a little")
	}
	s1, a1, ox, oy, shown := stampPose(300)
	if s1 != 1 || a1 != 1 || ox != 0 || oy != 0 || !shown {
		t.Fatal("at rest: normal size, solid, still")
	}
}

func TestPaperDataCarriesTheStamp(t *testing.T) {
	g := scoreGame(t)
	if d := g.paperDataNow(); d.stamp != stampNone {
		t.Fatalf("a normal victory has no stamp (%d)", d.stamp)
	}
	g.p.dead, g.p.deathWhy = true, "Un asesino te ha dado caza"
	if d := g.paperDataNow(); d.stamp != stampDead {
		t.Fatalf("dead player: stamp MUERTO (%d)", d.stamp)
	}
}
