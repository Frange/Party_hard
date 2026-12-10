package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.207: in the car interlude the name of the remembered place ("ESTADIO") looked doubled: the lamps and trees of the street, which
// are drawn after the picture of the memory, crossed its letters, and the letters faded with the picture. Now the texts of a memory
// are drawn after the street (and after the roof of the rocket one), end above the highest thing that goes by in front, and show
// whole or not at all.
func TestInterludeMemoryLabelIsWholeAndClear(t *testing.T) {
	g := auditGame(t)
	snapshotLang(t)
	const (
		lampTop = interGround - 154 // interStreet: the arm of the lamps
		roofTop = interGround - 156 // rocketRoof: the red light of the antenna
	)
	in := &interState{kind: interCar, did: map[string]bool{}}
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	for i := 0; i < 3; i++ {
		in.bgs = append(in.bgs, img)
	}
	in.names = []string{"FIESTA EN CASA", "CRUCERO NOCTURNO", "BARCELONA"}
	for _, lang := range []string{"es", "en"} {
		gameLang, editorLang, uiLang = lang, lang, lang
		shown, hidden := 0, 0
		for tt := 0.0; tt < 1+3*interSlot+0.5; tt += 0.01 {
			in.t = tt
			cur, _, a, ok := interMemory(tt, len(in.bgs))
			textRec = &textRecorder{}
			g.interMemoryLabel(img, in)
			rec := textRec
			textRec = nil
			if !ok || a < interMemTextA {
				hidden++
				if len(rec.texts) != 0 {
					t.Fatalf("%s t=%.2f: %d texts with the memory at %.2f", lang, tt, len(rec.texts), a)
				}
				continue
			}
			shown++
			if len(rec.texts) != 2 || rec.texts[0].s != tr(in.names[cur]) || !strings.Contains(rec.texts[1].s, "/3") {
				t.Fatalf("%s t=%.2f: texts %+v", lang, tt, rec.texts)
			}
			for _, r := range rec.texts {
				x0, y0, x1, y1 := r.ink()
				if r.x != float64(int(r.x)) || r.y != float64(int(r.y)) || r.scale != float64(int(r.scale)) {
					t.Errorf("%s %q: not on whole pixels / a whole scale (%v,%v x%v)", lang, r.s, r.x, r.y, r.scale)
				}
				if x0 < 16 || y0 < 16+16 || x1 > screenW-16 { // (the film strip takes the first 16 px)
					t.Errorf("%s %q: ink %.0f,%.0f..%.0f less than 16 px inside the picture", lang, r.s, x0, y0, x1)
				}
				if y1 > lampTop-12 || y1 > roofTop-12 {
					t.Errorf("%s %q: its ink ends at y %.0f; the lamps start at %.0f and the roof of the rocket at %.0f (12 px needed)", lang, r.s, y1, float64(lampTop), float64(roofTop))
				}
			}
			a0, b0, a1, b1 := rec.texts[0].ink()
			c0, d0, c1, d1 := rec.texts[1].ink()
			if d0 < b1+2 || a1 < a0 || c1 < c0 || b0 >= b1 || d0 >= d1 {
				t.Errorf("%s: the two lines touch (name ends y %.0f, count starts y %.0f)", lang, b1, d0)
			}
		}
		if shown == 0 || hidden == 0 {
			t.Fatalf("%s: shown %d frames, hidden %d", lang, shown, hidden)
		}
	}
	// the order of the layers: the picture, then the street (or the roof), then the texts of the memory
	for file, order := range map[string][]string{
		"interlude.go":        {"g.interPanel(c, in)", "g.interStreet(c, in)", "g.interMemoryLabel(c, in)", "g.interVehicleAndHero(c, in)"},
		"interlude_rocket.go": {"g.interPanel(c, in)", "g.rocketRoof(c, in, W)", "g.interMemoryLabel(c, in)", "g.rocketActors(c, in)"},
	} {
		b, _ := readSrcOrDie(file)
		at := 0
		for _, call := range order {
			i := strings.Index(string(b)[at:], "\t"+call)
			if i < 0 {
				t.Fatalf("%s: %q is not called after the layer before it", file, call)
			}
			at += i + len(call)
		}
	}
	// nothing in the panel itself writes text any more (it would be under the street again)
	b, _ := readSrcOrDie("interlude.go")
	src := string(b)
	p0 := strings.Index(src, "func (g *Game) interPanel(")
	p1 := strings.Index(src[p0:], "\n}\n")
	if strings.Contains(src[p0:p0+p1], "drawText") {
		t.Error("interPanel draws text: the texts of a memory belong to interMemoryLabel")
	}
}
