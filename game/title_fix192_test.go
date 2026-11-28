package game

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// the two lines under the logo (subtitle and tribute) are translated in every one of the 30 titles, and the name of the
// work is named "Party Hard" in both languages
func TestTitleSubtitleTranslated(t *testing.T) {
	snapshotLang(t)
	img := ebiten.NewImage(screenW, screenH)
	g := titleTestGame(t, false)
	want := map[string][2]string{"es": {"FIESTANOCTURNA", "tributo a Party Hard"}, "en": {"NIGHTPARTY", "tribute to Party Hard"}}
	for lang, w := range want {
		uiLang = lang
		for v := 1; v <= titleVariantN; v++ {
			g.startTitleVar(v, ModeMenu)
			textRec = &textRecorder{}
			for f := 0; f < 60*5 && g.mode == ModeTitle; f++ {
				g.updateTitle()
				if f%5 == 0 && g.title != nil {
					g.drawTitle(img)
				}
			}
			rec := textRec
			textRec = nil
			trib := false
			for _, r := range rec.texts {
				if r.s == w[1] {
					trib = true
				}
				if strings.Contains(r.s, "homenaje") {
					t.Errorf("[%s] title %d: old tribute line %q", lang, v, r.s)
				}
			}
			// the letters come one by one: gather them in order of drawing of the last full pass
			letters := ""
			for _, r := range rec.texts {
				if r.y == titleY+194 && r.s != " " {
					letters += r.s
				}
			}
			if !strings.HasSuffix(letters, w[0]) {
				t.Errorf("[%s] title %d: subtitle letters %q, want ...%q", lang, v, letters, w[0])
			}
			if !trib {
				t.Errorf("[%s] title %d: tribute line %q not drawn", lang, v, w[1])
			}
		}
	}
}

// nothing decorative of the titles 5, 6 and 8 enters the zone of the subtitle (8 px of air around it)
func TestTitleDecorationClearOfSubtitle(t *testing.T) {
	_, _, _, y1 := titleSubZone()
	for i := 0; i < 40; i++ {
		for tt := 0.0; tt < 8; tt += 0.05 {
			for _, kick := range []float64{0, 1} {
				h := titleEqHeight(i, tt, kick, 1)
				top := screenH - math.Ceil(h/10)*10
				if h > 0 && top < y1 {
					t.Fatalf("equalizer bar %d at t=%.2f kick=%v reaches y=%.0f, the subtitle zone ends at %.0f", i, tt, kick, top, y1)
				}
			}
		}
	}
	x0, _, x1, _ := titleSubZone()
	for i := 0; i < 20; i++ {
		for tt := 0.0; tt < 10; tt += 0.05 {
			x := titleBalloonX(i, tt)
			if x+22 > x0 && x-22 < x1 {
				t.Fatalf("balloon %d at t=%.2f spans %.0f..%.0f, over the subtitle zone %.0f..%.0f", i, tt, x-22, x+22, x0, x1)
			}
		}
	}
	// title 12 (synthwave): every row of the grid of the floor that falls in the subtitle zone is cut there (titleKeepOut)
	zx0, zy0, _, zy1 := titleSubZone()
	cut := 0
	for tt := 0.0; tt < 9; tt += 0.05 {
		for j := 0; j < 12; j++ {
			y := titleSynthRowY(j, tt)
			in := y+1 > zy0 && y < zy1
			if in != titleKeepOut(screenW/2, y, 1) || in != titleKeepOut(zx0+1, y, 1) {
				t.Fatalf("synthwave row %d at t=%.2f y=%.0f: zone %v but titleKeepOut disagrees", j, tt, y, in)
			}
			if in {
				cut++
			}
		}
	}
	if cut == 0 {
		t.Error("the grid of the title 12 never crosses the subtitle zone: the test proves nothing")
	}
	if !titleKeepOut(480, titleY+60, 3) || !titleKeepOut(480, titleY+190, 3) || titleKeepOut(100, titleY+190, 3) {
		t.Error("titleKeepOut does not cover the subtitle zone")
	}
}
