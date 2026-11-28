package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// pending2P: the save reached 100 % this moment, gold menu, TWO players.
func pending2P(t *testing.T) *Game {
	g := pendingGame(t)
	twoPlayerMode = true
	return g
}

// v1.9.1: Murrey also comes to the menu of 2 players: the three bubbles, then the icon.
func TestMurrey2PComesWithTheWholeSequence(t *testing.T) {
	g := pending2P(t)
	frames(t, g, int(murrayWait*60)+10)
	n := len(murrayProposal)
	if g.murray.phase != murrayTalk || len(g.murray.pages) != n+1 || g.progress.DebugPrize != debugPrizeSeen {
		t.Fatalf("2P: phase %d pages %d prize %d", g.murray.phase, len(g.murray.pages), g.progress.DebugPrize)
	}
	for i, pg := range g.murray.pages {
		if k := map[bool]int{true: pgAsk, false: pgSay}[i == n]; pg.kind != k {
			t.Fatalf("page %d is kind %d", i, pg.kind)
		}
	}
	if g.murray.pages[n].line != murrayAskLine2[0] {
		t.Fatal("the 2P question must say that only one player goes")
	}
	askUntilButtons(t, pending2P(t))
}

// The question tells it is for ONE brave soul, in both languages, within 48 runes; accepting sends only player 1 (the switch goes to 1
// in memory, nothing is saved) and the 2-player switch comes back in the menu.
func TestMurrey2PQuestionAndAcceptAlone(t *testing.T) {
	snapshotLang(t)
	for _, p := range [][2]string{murrayAskLine2, murrayCheer2} {
		if len([]rune(p[0])) > 48 || len([]rune(p[1])) > 48 || langDataEN[p[0]] != p[1] {
			t.Errorf("bad pair %q / %q", p[0], p[1])
		}
	}
	g := pending2P(t)
	o := bloodStartHell
	t.Cleanup(func() { bloodStartHell = o })
	bloodStartHell = func(*Game) {}
	askUntilButtons(t, g)
	pressSeq(t, g, []Action{actConfirm})
	if g.murray.phase != murrayAccept || !g.progress.HellUnlocked {
		t.Fatal("accept did not work in 2P")
	}
	// the hell itself: two players now (Satan and Satanasa, hell_2p.go); the switch stays as it was
	h := layerGame(t, true)
	pinSession(t, h, 11)
	pinDice(t, 11)
	snapshotGlobals(t)
	progressFrozen = true
	h.startHell()
	if !twoPlayerMode || h.hellFromTwo || h.p2 == nil || !h.isHell() || len(h.players()) != 2 || h.hell.b2 == nil {
		t.Fatalf("hell from 2P: two=%v from=%v p2=%v players=%d", twoPlayerMode, h.hellFromTwo, h.p2 != nil, len(h.players()))
	}
	h.mode = ModeMenu
	frames(t, h, 2)
	if !twoPlayerMode {
		t.Fatal("the 2-player switch changed in the menu")
	}
	h.loadLevel(0)
}

// CANCELAR (and ESC) in 2P: nothing unlocked, the icon stays; it can be opened again and again with ENTER.
func TestMurrey2PIconRepeatsWithoutLimit(t *testing.T) {
	g := pending2P(t)
	askUntilButtons(t, g)
	pressSeq(t, g, []Action{actDown, actConfirm}) // CANCELAR
	if g.murray.phase != murrayIdle || g.progress.HellUnlocked || !g.murrayIconShown() {
		t.Fatal("cancel in 2P: not idle, unlocked, or no icon")
	}
	for i := 0; i < 3; i++ {
		g.mainSel = 0
		pressSeq(t, g, []Action{actUp}) // the icon takes the focus
		if !g.murray.iconSel {
			t.Fatalf("round %d: no focus on the icon", i)
		}
		pressSeq(t, g, []Action{actConfirm})
		if g.murray.phase != murrayTalk || len(g.murray.pages) != len(murrayPagesFor(murProp)) || g.murray.pages[0].kind != pgSay {
			t.Fatalf("round %d: the repetition is not the proposal + question (no code before the hell)", i)
		}
		frames(t, g, int((murrayGuard+0.1)*60))
		pressSeq(t, g, []Action{actBack}) // ESC = CANCELAR
		if g.murray.phase != murrayIdle || g.progress.HellUnlocked {
			t.Fatalf("round %d: ESC did not close it", i)
		}
	}
	// the secret code keeps working with the icon and 2 players
	pressSeq(t, g, []Action{actDown})
}

// The icon of the 2-player menu: 16 px from the edges, 12 px under the beds, clear of the list and of the version lines, the text fits
// both languages, and the whole block is clickable.
func TestMurrey2PIconGeometry(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	twoPlayerMode = true
	x, y, w, h := murrayIconRect()
	if x < 16 || y < 16 || x+w > screenW-16 || y+h > screenH-16 {
		t.Errorf("2P icon block %v %v %v %v is too near the edge", x, y, w, h)
	}
	// the beds (and their legs) end at menuBedTop+190 (menubeds_test.go); the list ends at x=250
	if y < menuBedTop+190+12 {
		t.Errorf("2P icon block starts at %v: under 12 px from the beds", y)
	}
	if x < 250+12 {
		t.Errorf("2P icon block at x=%v touches the list", x)
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, l := range []string{menuVersionLine()} {
			if lx := float64(screenW) - menuCornerMargin - g.textW(l, 1); lx < x+w+12 && y+h > 497-12 {
				t.Errorf("[%s] the 2P icon is too close to %q", lang, l)
			}
		}
		lines := g.wrapLines(tr(murrayIconText[0]), murrayIcon2BubW-20, 2)
		if len(lines) > 2 || 8+18*float64(len(lines))+8 > murrayIcon2BubH {
			t.Errorf("[%s] the text does not fit the bubble: %v", lang, lines)
		}
		for _, l := range lines {
			if g.textW(l, 1.3) > murrayIcon2BubW-20 {
				t.Errorf("[%s] line %q too wide", lang, l)
			}
		}
	}
	l := murrayIconLayout()
	if !l.side || l.footX < x || l.footX > x+w {
		t.Error("the skull is out of the block")
	}
	twoPlayerMode = false
	if l1 := murrayIconLayout(); l1.side || l1.bx != murrayIconBubX {
		t.Error("1 player changed")
	}
}

// The corner badge that blinked between "!" and "..." is gone (v1.9.1): no code for it, and the icon draws the same at any time apart
// from the skull's own bob (it draws without panicking in both modes).
func TestMurreyIconHasNoBlinkingBadge(t *testing.T) {
	b, _ := readSrcOrDie("menu_murray.go")
	src := string(b)
	if strings.Contains(src, "badge :=") || strings.Contains(src, `badge = "..."`) || strings.Contains(src, `drawTextC(dst, badge`) {
		t.Error("the blinking badge is still in menu_murray.go")
	}
	if strings.Contains(src, "blink on its corner") {
		t.Error("the comment still describes the badge")
	}
	for _, two := range []bool{false, true} {
		g := goldMenuGame(t)
		twoPlayerMode = two
		dst := ebiten.NewImage(screenW, screenH)
		for _, tm := range []float64{0, 0.4, 0.8, 1.3} {
			g.time = tm
			g.drawMurrayIcon(dst)
		}
	}
}

// Demos (DEBUG rows) work with 2 players and leave progress.json data untouched.
func TestMurrey2PDebugRowsKeepProgress(t *testing.T) {
	g := goldMenuGame(t)
	twoPlayerMode = true
	before := cloneProgress(g.progress)
	for name, f := range map[string]func(){
		"icon":  g.debugMurreyIcon,
		"offer": g.debugMurreyOffer,
		"popup": g.debugPrizePopup,
		"blood": g.debugBloodFx,
	} {
		g.murray, g.blood = murrayOffer{}, bloodFx{}
		f()
		frames(t, g, 5)
		if name == "icon" && !g.murrayIconShown() {
			t.Error("the DEBUG icon does not show in 2P")
		}
		if name == "offer" && (g.murray.phase != murrayTalk || g.murray.pages[g.murray.page].kind != pgAsk) {
			t.Error("the DEBUG question does not open in 2P")
		}
		if name == "popup" && g.murray.phase != murrayTalk {
			t.Error("the DEBUG popup does not open in 2P")
		}
		if name == "blood" && !g.blood.on {
			t.Error("the DEBUG blood does not run in 2P")
		}
		g.endDemoFx()
		g.debugEnd()
		if !reflect.DeepEqual(before, g.progress) {
			t.Errorf("%s: the DEBUG demo changed the progress", name)
		}
	}
	if !reflect.DeepEqual(before, g.progress) {
		t.Error("the DEBUG demos changed the progress")
	}
}
