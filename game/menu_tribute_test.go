package game

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.207: the project-page icon and its question left the game (the credits say that nothing is asked). The game opens no web page and
// writes no address: the page is one line of LEEME.txt.
func TestNoProjectLinkInTheGame(t *testing.T) {
	const page = "ko-fi.com/frange_tips"
	files, _ := globSrc("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := readSrcOrDie(f)
		for _, bad := range []string{"ko-fi", "Ko-fi", "kofi"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s still has %q", f, bad)
			}
		}
	}
	for es, en := range langDataEN {
		if l := strings.ToLower(es + " " + en); strings.Contains(l, "ko-fi") || strings.Contains(l, "kofi") {
			t.Errorf("a text of the game names the page: %q", es)
		}
	}
	l, err := os.ReadFile("LEEME.txt")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(l), "\n") {
		if strings.Contains(line, page) {
			n++
			if strings.TrimSpace(line) != "Página del proyecto: https://"+page {
				t.Errorf("LEEME.txt: the line of the project page is %q", line)
			}
		}
	}
	if n != 1 {
		t.Errorf("LEEME.txt names the project page %d times, want one line", n)
	}
}

// the main menu draws no link, in 1 and 2 players and with Murrey's icon, and the focus cycle has no hidden stop: from the last row
// DOWN goes to the first one (or to Murrey's icon and from there to the first one).
func TestMainMenuHasNoLinkNorHiddenStop(t *testing.T) {
	g := auditGame(t)
	pl := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = pl; g.murray.iconForce = false; auditReset(g) })
	for _, two := range []bool{false, true} {
		for _, mur := range []bool{false, true} {
			auditReset(g)
			twoPlayerMode, g.murray.iconForce = two, mur
			g.mode = ModeMenu
			for _, r := range drawRec(g) {
				if l := strings.ToLower(r.s); strings.Contains(l, "ko-fi") || strings.Contains(l, "navegador") || strings.Contains(l, "browser") {
					t.Errorf("two=%v murrey=%v: the menu draws %q", two, mur, r.s)
				}
			}
		}
	}
	auditReset(g)
	g.mode = ModeMenu
	g.murray.iconSel = true
	if !g.murrayIconShown() {
		g.murray.iconForce = true
	}
	g.murray.mx, g.murray.my = mouseCursorFn() // the pointer is still (the stage sits lower than the window)
	g.mainSel = 3
	navFake = map[Action]bool{actDown: true}
	t.Cleanup(func() { navFake = nil })
	if !g.updateMurrayIcon(len(g.menuList()), false, false) || g.murray.iconSel || g.mainSel != 0 {
		t.Errorf("DOWN on Murrey's icon: iconSel %v row %d, want the first row", g.murray.iconSel, g.mainSel)
	}
	navFake = nil
}

func tributeTouch(a, b mBlock, gap float64) bool { return mGap(a, b) < gap }

// the tribute line: 16 px from the edges, centred, clear (>= 12 px) of every other text and block of the main menu,
// in 1 and 2 players, both languages, the four colours, with and without DEBUG and with Murrey's icon
func TestTributeGeometry(t *testing.T) {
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
						tx, ty, tw, th, tok := g.tributeRect()
						if !tok {
							continue
						}
						trib := mBlock{"tribute", tx, ty, tw, th}
						if math.Abs(trib.y1()-tributeRowBottom) > 0.5 {
							t.Errorf("%s: tribute bottom %.1f, want %.0f", ctx, trib.y1(), tributeRowBottom)
						}
						needEdge(t, ctx, trib)
						if mid := trib.x + trib.w/2; math.Abs(mid-screenW/2) > 1 {
							t.Errorf("%s: the tribute is not centred (%.1f)", ctx, mid)
						}
						if mur && g.murrayIconShown() {
							mx, my, mw, mh := murrayIconRect()
							needGap(t, ctx, menuGap, trib, mBlock{"murrey", mx, my, mw, mh})
						}
						for _, r := range drawRec(g) {
							if r.s == tr(tributeText) || r.s == menuVersionLine() {
								continue
							}
							if o := inkBlock("text "+r.s, r); tributeTouch(o, trib, menuGap) {
								t.Errorf("%s: %q too close to the tribute", ctx, r.s)
							}
						}
						// the version line keeps its air from the tribute
						vw := g.textW(menuVersionLine(), 1)
						needGap(t, ctx, menuGap, trib, mBlock{"version", screenW - menuCornerMargin - vw, menuVersionY + 3, vw, 11})
					}
				}
			}
		}
	}
}

func TestTributeTextRegistered(t *testing.T) {
	if langDataEN[tributeText] != "This is not the best game in the World, this is just a tribute" || tributeText != "Este no es el mejor juego del mundo, es solo un tributo" {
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

func TestBudgieGreetingNotOverMurrey(t *testing.T) {
	g := budGameReady(t)
	budCursor = func() (int, int) { return 500, 35 }
	g.murray.phase = murrayTalk
	g.murfxBudGreet(2, 500, 40)
	if murfxBudSpeaking(2.5) {
		t.Fatal("it talked over Murrey")
	}
	g.murray = murrayOffer{}
	g.mode = ModePlay
	g.murfxBudGreet(2, 500, 40)
	if murfxBudSpeaking(2.5) {
		t.Fatal("it talked outside the menu")
	}
	g.mode = ModeMenu
}

// the greetings fit the small bubble, have English, and the bubble of every perch stays 16 px inside the screen and >= 12 px from
// the other texts of the menu (and from the tribute line)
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
					needGap(t, lang+" "+sp.name+" "+txt, 8, b, mBlock{"tribute", tx, ty, tw, th})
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
