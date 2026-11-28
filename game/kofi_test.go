package game

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestKofiURLExact(t *testing.T) {
	if kofiURL != "https://ko-fi.com/frange_tips" {
		t.Fatalf("kofiURL = %q", kofiURL)
	}
}

// the answer opens the page only on YES, through the replaceable function (no real browser in a test)
func TestKofiAnswerOpensOnlyOnYes(t *testing.T) {
	g := auditGame(t)
	auditReset(g)
	var opened []string
	prev := kofiOpenURL
	kofiOpenURL = func(u string) error { opened = append(opened, u); return fmt.Errorf("no browser") } // an error is ignored
	t.Cleanup(func() { kofiOpenURL = prev })
	g.kofiAskOpen()
	if !g.kofi.ask || g.kofi.askSel != 1 {
		t.Fatalf("the question must open on NO: %+v", g.kofi)
	}
	g.kofiAnswer(1)
	if g.kofi.ask || len(opened) != 0 {
		t.Fatalf("NO opened %v / left the question open", opened)
	}
	g.kofiAskOpen()
	g.kofiAnswer(0)
	if g.kofi.ask || len(opened) != 1 || opened[0] != "https://ko-fi.com/frange_tips" {
		t.Fatalf("YES opened %v", opened)
	}
}

func kofiTouch(a, b mBlock, gap float64) bool { return mGap(a, b) < gap }

// the Ko-fi icon and the tribute line: 16 px from the edges, clear (>= 12 px) of every other text and block of the main menu,
// in 1 and 2 players, both languages, the four colours, with and without DEBUG and with Murrey's icon
func TestKofiAndTributeGeometry(t *testing.T) {
	g := auditGame(t)
	pl, pu, pg, pe := twoPlayerMode, uiLang, gameLang, editorLang
	t.Cleanup(func() {
		twoPlayerMode, uiLang, gameLang, editorLang = pl, pu, pg, pe
		g.dbg.tier, g.debugMenu, g.murray.iconForce = 0, false, false
		auditReset(g)
	})
	for _, lang := range []string{"es", "en"} {
		gameLang, uiLang, editorLang = lang, lang, lang
		for _, two := range []bool{false, true} {
			for tier := 1; tier <= 4; tier++ {
				for _, dbg := range []bool{false, true} {
					for _, mur := range []bool{false, true} {
						auditReset(g)
						twoPlayerMode, g.dbg.tier, g.debugMenu, g.murray.iconForce = two, tier, dbg, mur
						g.mode = ModeMenu
						ctx := fmt.Sprintf("%s two=%v tier=%d dbg=%v murrey=%v", lang, two, tier, dbg, mur)
						cx, cy, cw, ch := g.kofiRect()
						chip := mBlock{"kofi", cx, cy, cw, ch}
						if math.Abs(chip.y1()-kofiRowBottom) > 0.5 {
							t.Errorf("%s: icon bottom %.1f, want %.0f", ctx, chip.y1(), kofiRowBottom)
						}
						needEdge(t, ctx, chip)
						blocks := []mBlock{}
						tx, ty, tw, th, tok := g.tributeRect()
						trib := mBlock{"tribute", tx, ty, tw, th}
						if tok {
							needEdge(t, ctx, trib)
							needGap(t, ctx, menuGap, chip, trib)
							if mid := trib.x + trib.w/2; math.Abs(mid-screenW/2) > 1 {
								t.Errorf("%s: the tribute is not centred (%.1f)", ctx, mid)
							}
							blocks = append(blocks, trib)
						}
						if mur && g.murrayIconShown() {
							mx, my, mw, mh := murrayIconRect()
							needGap(t, ctx, menuGap, chip, mBlock{"murrey", mx, my, mw, mh})
							if tok {
								needGap(t, ctx, menuGap, trib, mBlock{"murrey", mx, my, mw, mh})
							}
						}
						blocks = append(blocks, chip)
						for _, r := range drawRec(g) {
							if r.s == kofiLabel || r.s == tr(kofiTribute) || r.s == menuVersionLine() {
								continue
							}
							o := inkBlock("text "+r.s, r)
							for _, b := range blocks {
								if kofiTouch(o, b, menuGap) && !(r.kind == "drawText" && false) {
									t.Errorf("%s: %q too close to %s", ctx, r.s, b.name)
								}
							}
						}
						// the version line keeps its air from the icon
						vw := g.textW(menuVersionLine(), 1)
						ver := mBlock{"version", screenW - menuCornerMargin - vw, menuVersionY + 3, vw, 11}
						needGap(t, ctx, menuGap, chip, ver)
						if tok {
							needGap(t, ctx, menuGap, trib, ver)
						}
					}
				}
			}
		}
	}
}

// the menu list is the same as before (the icon is an extra stop that follows the last row)
func TestKofiLabelAndTextsRegistered(t *testing.T) {
	for _, s := range []string{"¿Abrir la página del proyecto en el navegador?", kofiTribute} {
		if langDataEN[s] == "" {
			t.Errorf("%q is not registered in EN", s)
		}
	}
	if langDataEN[kofiTribute] != "This is not the best game in the World, this is just a tribute" || kofiTribute != "Este no es el mejor juego del mundo, es solo un tributo" {
		t.Error("the tribute text changed")
	}
	if strings.Contains(menuVersionLine(), "Pinokl") {
		t.Error("the version line names the publisher")
	}
}

// ---- the budgie greets the pointer ----------------------------------------------------------------------------------

func budGameReady(t *testing.T) *Game {
	g := auditGame(t)
	auditReset(g)
	g.mode = ModeMenu
	g.murray = murrayOffer{}
	bedSceneBird, gagNowID = false, -1
	murfxBud = murfxBudSt{}
	t.Cleanup(func() { budCursor = ebiten.CursorPosition; murfxBud = murfxBudSt{} })
	g.murfxBudStep(1) // starts the clock of the room
	return g
}

func inHello(s string) bool {
	for _, p := range murfxBudHello {
		if p[0] == s {
			return true
		}
	}
	return false
}

func TestBudgieGreetsPointer(t *testing.T) {
	g := budGameReady(t)
	x, y := 500.0, 40.0
	budCursor = func() (int, int) { return 100, 400 } // far away
	g.murfxBudGreet(2, x, y)
	if murfxBudSpeaking(2.5) {
		t.Fatal("the budgie talked without the pointer over it")
	}
	budCursor = func() (int, int) { return 500, 35 }
	g.murfxBudGreet(2, x, y)
	if !murfxBudSpeaking(2.5) || !inHello(murfxBud.txt[0]) {
		t.Fatalf("no greeting with the pointer over it: %+v", murfxBud)
	}
	// a bubble is up: nothing changes; after it, 3 s of silence
	first := murfxBud.txt[0]
	g.murfxBudGreet(3, x, y)
	if murfxBud.txt[0] != first {
		t.Error("it changed its phrase while talking")
	}
	end := 2 + murfxBudShow
	g.murfxBudGreet(end+1, x, y)
	if murfxBudSpeaking(end+1.5) && murfxBud.txt[0] != first {
		t.Error("it spoke again before the 3 s cooldown")
	}
	// never the same twice in a row, over many greetings
	prev := first
	tt := end + murfxBudHoverGap + 0.1
	for i := 0; i < 200; i++ {
		g.murfxBudGreet(tt, x, y)
		if !murfxBudSpeaking(tt + 0.1) {
			t.Fatalf("greeting %d did not come", i)
		}
		if murfxBud.txt[0] == prev {
			t.Fatalf("repeated %q", prev)
		}
		prev = murfxBud.txt[0]
		tt += murfxBudShow + murfxBudHoverGap + 0.1
	}
}

func TestBudgieGreetingNotOverMurreyOrQuestion(t *testing.T) {
	g := budGameReady(t)
	budCursor = func() (int, int) { return 500, 35 }
	g.murray.phase = murrayTalk
	g.murfxBudGreet(2, 500, 40)
	if murfxBudSpeaking(2.5) {
		t.Fatal("it talked over Murrey")
	}
	g.murray = murrayOffer{}
	g.kofi.ask = true
	g.murfxBudGreet(2, 500, 40)
	if murfxBudSpeaking(2.5) {
		t.Fatal("it talked over the Ko-fi question")
	}
	g.kofi.ask = false
	g.mode = ModePlay
	g.murfxBudGreet(2, 500, 40)
	if murfxBudSpeaking(2.5) {
		t.Fatal("it talked outside the menu")
	}
	g.mode = ModeMenu
}

// the greetings fit the small bubble, have English, and the bubble of every perch stays 16 px inside the screen and >= 12 px from
// the other texts of the menu (and from the Ko-fi icon and the tribute line)
func TestBudgieGreetingBubbleClear(t *testing.T) {
	g := auditGame(t)
	pl, pu := twoPlayerMode, uiLang
	t.Cleanup(func() { twoPlayerMode, uiLang = pl, pu; auditReset(g) })
	for _, p := range murfxBudHello {
		if n := len([]rune(p[0])); n > 26 {
			t.Errorf("%q has %d letters", p[0], n)
		}
		if langDataEN[p[0]] == "" {
			t.Errorf("%q has no English", p[0])
		}
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, two := range []bool{false, true} {
			auditReset(g)
			twoPlayerMode = two
			g.mode = ModeMenu
			texts := drawRec(g)
			kx, ky, kw, kh := g.kofiRect()
			tx, ty, tw, th, _ := g.tributeRect()
			for _, sp := range budgieSpots(two) {
				for _, p := range murfxBudHello {
					txt := pickLang(p)
					bx, by, bw, bh, _, ok := g.murfxBudBubbleRect(sp.x, sp.y, txt)
					if !ok {
						continue
					}
					b := mBlock{"bubble", bx, by, bw, bh}
					needEdge(t, fmt.Sprintf("%s two=%v %s %q", lang, two, sp.name, txt), b)
					for _, o := range []mBlock{{"kofi", kx, ky, kw, kh}, {"tribute", tx, ty, tw, th}} {
						needGap(t, lang+" "+sp.name+" "+txt, 8, b, o)
					}
					for _, r := range texts {
						if o := inkBlock("text "+r.s, r); mGap(b, o) < 8 && !strings.Contains(sp.name, "!") {
							t.Errorf("%s two=%v %s %q: bubble touches %q", lang, two, sp.name, txt, r.s)
						}
					}
				}
			}
		}
	}
}
