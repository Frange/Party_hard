package game

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// inkMargins: the paper left above and below the ink of a line drawn with its cell top at textY (scale sc,
// shadow of pxOff when sh) in a box with top boxY and height boxH.
func inkMargins(boxY, boxH, textY, sc float64, sh bool) (above, below float64) {
	top := textY + fontInkTop*sc
	bot := textY + (fontInkTop+fontInkRows)*sc
	if sh {
		bot += pxOff(sc)
	}
	return top - boxY, boxY + boxH - bot
}

func needMargins(t *testing.T, what string, above, below, sc float64) {
	t.Helper()
	if above < 4 || below < 4 {
		t.Errorf("%s: text glued to the box (paper above %v, below %v; want >= 4 on both)", what, above, below)
	}
	if math.Abs(above-below) > math.Max(1, sc) {
		t.Errorf("%s: text not centred vertically (above %v, below %v)", what, above, below)
	}
}

// The balloons of the letter (both players, every line, both languages): the ink is centred in the box with the
// same paper above and below and on both sides, read from what is really drawn (the recorder).
func TestTextCentredInviteBubbles(t *testing.T) {
	g := layerGame(t, true)
	ul := uiLang
	t.Cleanup(func() { uiLang, textRec = ul, nil })
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for phase := invArrive; phase <= invBoom; phase++ {
			for _, a := range invTalks[phase].l {
				for who := 0; who < 2; who++ {
					textRec = &textRecorder{}
					img := ebiten.NewImage(screenW, screenH)
					g.inviteBubble(img, who, a.s)
					rec := textRec
					textRec = nil
					img.Deallocate()
					if len(rec.texts) != 1 {
						t.Fatalf("%q: %d texts drawn", a.s, len(rec.texts))
					}
					tx := rec.texts[0]
					bx, by, bw, bh := g.inviteBubbleRect(who, a.s)
					above, below := inkMargins(by, bh, tx.y, tx.scale, true)
					needMargins(t, lang+" "+a.s, above, below, tx.scale)
					iw, _ := g.textInk(a.s, tx.scale, true)
					left, right := tx.x-bx, bx+bw-(tx.x+iw)
					if left < 8 || math.Abs(left-right) > 2 {
						t.Errorf("%s %q: not centred sideways (left %v, right %v)", lang, a.s, left, right)
					}
					if tx.x != math.Round(tx.x) || tx.y != math.Round(tx.y) || tx.scale != math.Round(tx.scale) {
						t.Errorf("%q: not on whole pixels / whole scale: %v %v x%v", a.s, tx.x, tx.y, tx.scale)
					}
				}
			}
		}
	}
}

// Bubbles sized by hand elsewhere (Murrey and the finale bubbles, the rider's, the bird's): paper above and below.
func TestTextCentredHandSizedBubbles(t *testing.T) {
	// Murrey / finale: text row at by+finBubPad-4, scale finBubScale, no shadow, box height (n-1)*28+2*7+24
	for n := 1; n <= 3; n++ {
		_, _, _, bh := finBubbleRect(false, 100, n)
		above, below := inkMargins(0, bh, float64(n-1)*0+finBubPad-4, finBubScale, false)
		_, below = inkMargins(0, bh, finBubPad-4+float64(n-1)*finBubLH, finBubScale, false)
		needMargins(t, "finale/Murrey bubble last line", above, below, finBubScale)
	}
	// the rider's bubble: row at by+finSayPad-2, scale 1, no shadow
	bh := finSayTxtH + 2*finSayPad
	a, b := inkMargins(0, bh, finSayPad-2, 1, false)
	needMargins(t, "rider bubble", a, b, 1)
}

// The bird's bubble (it was 16 high with the text at by+1 and a shadow: 0 px of paper under the letters).
func TestTextCentredBudgieBubble(t *testing.T) {
	g := textGame()
	_, bh := g.bubbleFor("Tengo sueño", 1, 6, 5, true)
	a, b := inkMargins(0, bh, 5-fontInkTop, 1, true)
	needMargins(t, "bubbleFor helper", a, b, 1)
	// the bird's bubble as C left it: height 20, ink text (no shadow) at by+2
	_, _, _, bh2, _, _ := g.murfxBudBubbleRect(600, 300, "Tengo sueño")
	a2, b2 := inkMargins(0, bh2, 2, 1, false)
	needMargins(t, "bird bubble", a2, b2, 1)
}

// Text is only ever drawn through the common helpers: whole scale (pxScale), whole pixels, nearest filter.
func TestTextCrispSources(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("game", "*.go"))
	allowed := map[string]bool{"draw.go": true, "hitext.go": true, "fin_murray.go": true, "invite.go": true, "locallang.go": true, "skater_lines.go": true, "ui.go": true}
	fn := regexp.MustCompile(`(?m)^func `)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		src := string(b)
		if !strings.Contains(src, "text.Draw(") {
			continue
		}
		base := filepath.Base(f)
		if !allowed[base] {
			t.Errorf("%s draws text with text.Draw: use drawText / drawTextC / drawInkText / textInBox", base)
		}
		for _, body := range fn.Split(src, -1) {
			if !strings.Contains(body, "text.Draw(") {
				continue
			}
			head := strings.SplitN(body, "\n", 2)[0]
			if strings.Contains(body, "FilterLinear") {
				t.Errorf("%s: %q draws text with the linear filter", base, head)
			}
			for _, m := range regexp.MustCompile(`GeoM\.Scale\(([^)]*)\)`).FindAllStringSubmatch(body, -1) {
				if m[1] != "scale, scale" {
					t.Errorf("%s: %q scales text by %q (only the whole 'scale')", base, head, m[1])
				}
			}
			if strings.Contains(body, "GeoM.Scale(") && !strings.Contains(body, "pxScale(") {
				t.Errorf("%s: %q scales text without pxScale", base, head)
			}
		}
	}
}

// The pill of the records (two lines, and three with Murrey's line): the same paper above the first line and below the last.
func TestTextCentredRecordToast(t *testing.T) {
	g := textGame()
	snapshotLang(t)
	if px == nil {
		px = ebiten.NewImage(1, 1)
		px.Fill(rgb(0xffffff))
	}
	t.Cleanup(func() { textRec = nil })
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, mur := range []string{"", "Murrey: bien"} {
			tt := recToast{head: tr(recHeadScore), sub: "999999 · 888888", murrey: mur, t: 1, life: recToastLife}
			x, y, w, h := g.recToastRect(tt)
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.rec.q = []recToast{tt}
			g.drawRecordToast(img)
			g.rec.q = nil
			rec := textRec
			textRec = nil
			img.Deallocate()
			if len(rec.texts) < 2 {
				t.Fatalf("%s: %d texts drawn", lang, len(rec.texts))
			}
			first, last := rec.texts[0], rec.texts[len(rec.texts)-1]
			above, _ := inkMargins(y, h, first.y, first.scale, true)
			_, below := inkMargins(y, h, last.y, last.scale, true)
			needMargins(t, lang+" record pill "+mur, above, below, 1)
			if x < 16 || x+w > screenW-16 {
				t.Errorf("the pill leaves the 16 px margin: %v %v", x, w)
			}
		}
	}
}

// Murrey's advice band of the travel screens: same paper above and below the ink, 16 px from the edges.
func TestTextCentredTipBand(t *testing.T) {
	g := textGame()
	snapshotLang(t)
	if px == nil {
		px = ebiten.NewImage(1, 1)
		px.Fill(rgb(0xffffff))
	}
	t.Cleanup(func() { textRec = nil })
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for i := range campaignLevels {
			p, ok := murfxTipOf(campaignLevels[i].icon)
			if !ok {
				continue
			}
			s := murfxTipLine(p)
			x, y, w, h := g.murfxTipRect(s)
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.murfxTipDraw(img, campaignLevels[i].icon, 1)
			rec := textRec
			textRec = nil
			img.Deallocate()
			if len(rec.texts) != 1 {
				t.Fatalf("%s %d: %d texts", lang, i, len(rec.texts))
			}
			tx := rec.texts[0]
			above, below := inkMargins(y, h, tx.y, tx.scale, true)
			needMargins(t, lang+" tip "+s, above, below, tx.scale)
			if x < 16 || x+w > screenW-16 || y < 16 {
				t.Errorf("the band leaves the 16 px margin: %v %v %v", x, y, w)
			}
			if tx.x < x+4 || tx.x+tx.w > x+w-4 {
				t.Errorf("%s: text outside the band (%v..%v in %v..%v)", s, tx.x, tx.x+tx.w, x, x+w)
			}
		}
	}
}

// v1.9.2: the sleeper's balloon of the menu is sized by the ink and its text centred by textInBox: paper above and
// below the letters, equal sides, whole pixels, in both languages.
func TestTextCentredSleeperBubble(t *testing.T) {
	g := textGame()
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range append(append([]string{}, sleeperLines...), sleeperLinesByTier[tierGold]...) {
			w, h := g.bubbleFor(s, 2, 12, 4, true)
			iw, _ := g.textInk(s, 2, true)
			if w != math.Round(w) || h != math.Round(h) {
				t.Errorf("%s %q: the balloon is %vx%v (not whole pixels)", lang, s, w, h)
			}
			a, b := inkMargins(0, h, (h-float64(fontInkRows)*2-1)/2-fontInkTop*2, 2, true)
			if a < 3 || b < 3 || math.Abs(a-b) > 1 {
				t.Errorf("%s %q: paper above %v, below %v", lang, s, a, b)
			}
			if (w-iw)/2 < 8 {
				t.Errorf("%s %q: side paper %v < 8", lang, s, (w-iw)/2)
			}
		}
	}
}

// v1.9.2: the REAL main menu is drawn (ES/EN, 1P/2P, the four modes, with the long message) and what the recorder saw
// is checked: the name of the mode, its slogan and the menu message hang from ONE axis (menuModeAxis) and stay whole
// inside the screen with 16 px of margin; every text of the menu and the bedroom is on whole pixels at a whole scale.
// (The audit only looked for overlaps: a block hanging from two different axes, or half a pixel, passed.)
func TestTextCentredMenuModeBlock(t *testing.T) {
	snapshotLang(t)
	snapshotGlobals(t)
	g := animGame(t)
	slogan := "Nadie te dejó dormir. Ahora nadie saldrá de la fiesta."
	pmt := g.progress.MenuTier
	t.Cleanup(func() {
		textRec = nil
		g.dbg.tier, g.menuMsgT, g.menuMsg, g.progress.MenuTier = 0, 0, "", pmt
		twoPlayerMode = false
	})
	g.progress.MenuTier = tierBronze // some other mode was reached: the basic one shows its name too (menuModeNameShown)
	scr := ebiten.NewImage(screenW, screenH)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, two := range []bool{false, true} {
			for tier := tierNormal; tier <= tierGold; tier++ {
				twoPlayerMode = two
				g.mode, g.dbg.tier = ModeMenu, tier+1
				g.time = 3
				g.menuMsg, g.menuMsgT = "Termina la fiesta actual antes de empezar otra", 2
				textRec = &textRecorder{}
				g.drawMenu(scr)
				rec := textRec
				textRec = nil
				axis := menuModeAxis(two)
				seen := map[string]bool{}
				for _, tx := range rec.texts {
					if tx.x != math.Round(tx.x) || tx.y != math.Round(tx.y) || tx.scale != math.Round(tx.scale) {
						t.Errorf("%s two=%v tier=%d %q: not on whole pixels / whole scale (%v,%v x%v)", lang, two, tier, tx.s, tx.x, tx.y, tx.scale)
					}
					block := tx.s == tr(slogan) || tx.s == tr(menuModeName(tier)) || tx.s == tr(g.menuMsg)
					if !block {
						continue
					}
					seen[tx.s] = true
					if tx.x < 16 || tx.x+tx.w > screenW-16 {
						t.Errorf("%s two=%v tier=%d %q spans %v..%v: needs 16 px of margin", lang, two, tier, tx.s, tx.x, tx.x+tx.w)
					}
					if c := tx.x + tx.w/2; math.Abs(c-axis) > 1.5 {
						t.Errorf("%s two=%v tier=%d %q is centred on %v, the axis of the block is %v", lang, two, tier, tx.s, c, axis)
					}
				}
				if !seen[tr(menuModeName(tier))] || !seen[tr(g.menuMsg)] || (tier == tierNormal && !seen[tr(slogan)]) {
					t.Errorf("%s two=%v tier=%d: the mode block was not drawn (%v)", lang, two, tier, seen)
				}
			}
		}
	}
}

// v1.9.2: the balloons of the menu / bedroom (sleeper, window guests, the two sleepers of the 2P menu) sit on whole
// pixels: a box on a half pixel is soft and the text inside looks blurry. Source guard on the two drawing functions.
func TestTextCrispBedroomBubblesSource(t *testing.T) {
	body := func(file, fn string) string {
		b, _ := os.ReadFile(file)
		s := string(b)
		i := strings.Index(s, "func (g *Game) "+fn+"(")
		if i < 0 {
			t.Fatalf("%s: %s not found", file, fn)
		}
		j := strings.Index(s[i:], "\n}\n")
		return s[i : i+j]
	}
	db := body("game/draw.go", "drawBubbleBox")
	for _, want := range []string{"w := math.Round(r.w)", "cx := math.Round(r.cx)", "y := math.Round(r.y - r.shift)"} {
		if !strings.Contains(db, want) {
			t.Errorf("drawBubbleBox must keep whole pixels: missing %q", want)
		}
	}
	sb := body("game/bedroom.go", "speechBubble")
	if !strings.Contains(sb, "bubbleFor(") || !strings.Contains(sb, "textInBox(") {
		t.Errorf("speechBubble must be sized by bubbleFor and centred with textInBox")
	}
}
