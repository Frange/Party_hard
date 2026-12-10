package game

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// goldMenuGame: the real GOLD menu (saved best tier), popup seen, one player, hell locked; in memory only.
func goldMenuGame(t *testing.T) *Game {
	t.Helper()
	g := prizeGame(t)
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	twoPlayerMode = false
	g.progress.MenuTier = tierGold
	g.progress.DebugPrize = debugPrizeSeen
	g.progress.HellUnlocked = false
	g.murray, g.blood = murrayOffer{}, bloodFx{}
	g.mode = ModeMenu
	return g
}

func frames(t *testing.T, g *Game, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
	}
}

// pendingGame: the save reached 100 % this very moment: gold menu, Murrey has not spoken (DebugPrize pending), one player.
func pendingGame(t *testing.T) *Game {
	g := goldMenuGame(t)
	g.progress.DebugPrize = debugPrizePending
	return g
}

// toPage: runs the frames and the ENTER presses until the bubble of this kind is on (the talk must be open).
func toPage(t *testing.T, g *Game, kind int) {
	t.Helper()
	for i := 0; i < 14 && g.murray.pages[g.murray.page].kind != kind; i++ {
		frames(t, g, int((murrayGuard+8)*60))
		pressSeq(t, g, []Action{actConfirm}) // the first ENTER shows the whole bubble, the second goes on
		if g.murray.page < len(g.murray.pages) && g.murray.pages[g.murray.page].kind != kind {
			pressSeq(t, g, []Action{actConfirm})
		}
	}
	if g.murray.pages[g.murray.page].kind != kind {
		t.Fatalf("the bubble of kind %d never came (page %d)", kind, g.murray.page)
	}
}

// askUntilButtons: the first talk, up to the question with its buttons showing.
func askUntilButtons(t *testing.T, g *Game) {
	t.Helper()
	frames(t, g, int(murrayWait*60)+5)
	if g.murray.phase != murrayTalk {
		t.Fatal("Murrey did not come")
	}
	toPage(t, g, pgAsk)
	frames(t, g, int((murrayGuard+8)*60))
	if !g.murrayAsking() {
		t.Fatal("the buttons never came")
	}
}

// Murrey's first talk only comes at 100 % (the pending state), in the real gold menu, with one player and nothing else going on.
func TestMurreyNotBeforeGoldNorPending(t *testing.T) {
	g := goldMenuGame(t) // DebugPrize seen: he already spoke
	frames(t, g, 60*8)
	if g.murray.phase != murrayIdle {
		t.Fatal("the talk came out again after it was seen")
	}
	g = pendingGame(t)
	g.progress.MenuTier = tierSilver
	g.progress.DebugPrize = debugPrizePending // (a pending state with a lower tier cannot happen, but nothing may open)
	frames(t, g, 60*8)
	if g.murray.phase != murrayIdle {
		t.Fatal("the talk came out before GOLD")
	}
	g = pendingGame(t)
	g.dbg.tier = tierGold + 1 // a DEBUG override of the menu is not the real gold
	frames(t, g, 60*8)
	if g.murray.phase != murrayIdle {
		t.Fatal("the talk came out in a DEBUG gold")
	}
	// (v1.9.1: 2 players also get him, see menu_murray2p_test.go; it used to require "nothing with 2 players")
	g = pendingGame(t)
	g.allFx.start()
	frames(t, g, 60*3)
	if g.murray.phase != murrayIdle {
		t.Fatal("the talk came out over the celebration of the last trophy")
	}
}

func TestMurreyComesAfterAFewSeconds(t *testing.T) {
	g := pendingGame(t)
	frames(t, g, int(murrayWait*60)-30)
	if g.murray.phase != murrayIdle {
		t.Fatal("too early")
	}
	frames(t, g, 60)
	if g.murray.phase != murrayTalk {
		t.Fatalf("no talk after %.1f s", murrayWait+0.5)
	}
	if g.progress.DebugPrize != debugPrizeSeen {
		t.Error("he spoke but the state is still pending")
	}
	if murrayWait < 1 || murrayWait > 3 {
		t.Errorf("wait %.1f s", murrayWait)
	}
}

// The first talk (the 110 % proposal, v1.9.1 redesign): short bubbles that congratulate and propose the last party WITHOUT the code, then the
// question. ENTER shows the whole bubble first and goes on with the next press; the guard ignores the keys at the start of every bubble;
// nothing closes by itself.
func TestMurreyFirstTalkSequence(t *testing.T) {
	g := pendingGame(t)
	frames(t, g, int(murrayWait*60)+5)
	n := len(murrayProposal)
	if len(g.murray.pages) != n+1 || g.murray.kind != murProp {
		t.Fatalf("pages %d kind %d", len(g.murray.pages), g.murray.kind)
	}
	for i, pg := range g.murray.pages {
		want := pgSay
		if i == n {
			want = pgAsk
		}
		if pg.kind != want {
			t.Errorf("bubble %d is kind %d, want %d", i, pg.kind, want)
		}
	}
	pressSeq(t, g, []Action{actConfirm}) // inside the guard (the two frames of pressSeq are far from murrayGuard)
	if g.murray.page != 0 {
		t.Fatal("the guard did not ignore the key")
	}
	frames(t, g, 60*60) // a minute of reading: it does not close nor advance by itself
	if g.murray.phase != murrayTalk || g.murray.page != 0 {
		t.Fatal("the bubble moved or closed by itself")
	}
	for i := 0; i < n; i++ {
		pressSeq(t, g, []Action{actConfirm})
		if g.murray.page != i+1 || g.murray.t > 0.1 {
			t.Fatalf("ENTER did not go to bubble %d: page %d t %.2f", i+1, g.murray.page, g.murray.t)
		}
		if g.progress.DebugPrize != debugPrizeSeen {
			t.Error("not marked as said")
		}
		frames(t, g, 60*5)
	}
	frames(t, g, 60*60)
	if g.murray.phase != murrayTalk || !g.murrayAsking() {
		t.Fatal("the question is not waiting for an answer")
	}
}

// ESC closes the talk like CANCELAR at any bubble (after the guard); in the first guard seconds it does nothing.
func TestMurreyEscCloses(t *testing.T) {
	for _, page := range []int{0, 3, len(murrayProposal)} {
		g := pendingGame(t)
		frames(t, g, int(murrayWait*60)+5)
		g.murray.page, g.murray.t = page, 0
		pressSeq(t, g, []Action{actBack})
		if g.murray.phase != murrayTalk {
			t.Fatalf("page %d: ESC inside the guard closed it", page)
		}
		frames(t, g, 60)
		pressSeq(t, g, []Action{actBack})
		if g.murray.phase != murrayIdle || g.progress.HellUnlocked || g.mode != ModeMenu {
			t.Fatalf("page %d: ESC did not close it like CANCELAR (phase %d hell %v)", page, g.murray.phase, g.progress.HellUnlocked)
		}
		if !g.murrayIconShown() {
			t.Fatalf("page %d: the icon is not there after ESC", page)
		}
	}
}

func TestMurreyAcceptSavesAndRunsBlood(t *testing.T) {
	g := pendingGame(t)
	calls := 0
	o := bloodStartHell
	t.Cleanup(func() { bloodStartHell = o })
	bloodStartHell = func(*Game) { calls++ }
	askUntilButtons(t, g)
	pressSeq(t, g, []Action{actConfirm}) // ACEPTAR is the first, selected one
	if !g.progress.HellUnlocked || g.murray.phase != murrayAccept {
		t.Fatalf("accept: hell=%v phase=%d", g.progress.HellUnlocked, g.murray.phase)
	}
	if g.progress.HellDone || g.hellListed() {
		t.Fatal("accepting lists the hell in the selector (only winning it does)")
	}
	tierBefore, saved := g.menuTier(), g.progress.MenuTier
	frames(t, g, int((murrayAccLine+1)*60))
	if !g.blood.on || g.blood.demo {
		t.Fatal("the blood did not start")
	}
	frames(t, g, int(bloodDur*60/2))
	if g.menuTier() != tierBefore || g.progress.MenuTier != saved || g.menuTier() != tierGold {
		t.Fatal("the blood changed the menu tier")
	}
	if calls != 0 {
		t.Fatal("startHell before the end")
	}
	frames(t, g, int(bloodDur*60))
	if calls != 1 {
		t.Fatalf("startHell called %d times", calls)
	}
	if g.menuTier() != tierGold || g.progress.MenuTier != tierGold {
		t.Fatal("tier changed")
	}
	g.mode = ModeMenu // back from the hell (dying or leaving)
	frames(t, g, 60*10)
	if g.murray.phase != murrayIdle {
		t.Fatal("he talked again after accepting")
	}
	if !g.murrayIconShown() {
		t.Fatal("the icon is not in the menu after the hell")
	}
}

// CANCELAR: back to the menu, the hell is not unlocked and the ICON stays; the whole talk can be heard again from it, as many times as wanted
// (the code and the question), answering yes or no.
func TestMurreyIconStaysAndRepeats(t *testing.T) {
	g := pendingGame(t)
	askUntilButtons(t, g)
	pressSeq(t, g, []Action{actRight, actConfirm}) // CANCELAR
	if g.progress.HellUnlocked || g.murray.phase != murrayIdle || g.mode != ModeMenu {
		t.Fatalf("cancel: %+v hell=%v", g.murray, g.progress.HellUnlocked)
	}
	if !g.murrayIconShown() {
		t.Fatal("no icon after CANCELAR")
	}
	frames(t, g, 60*30)
	if g.murray.phase != murrayIdle {
		t.Fatal("he talked again without being asked")
	}
	for round := 0; round < 3; round++ {
		g.mainSel = 0
		pressSeq(t, g, []Action{actRight}) // the icon takes the focus
		if !g.murray.iconSel {
			t.Fatalf("round %d: the icon did not take the focus with RIGHT", round)
		}
		if g.mainSel != 0 {
			t.Fatal("the row selection moved")
		}
		pressSeq(t, g, []Action{actConfirm})
		if g.murray.phase != murrayTalk || !reflect.DeepEqual(g.murray.pages, murrayPagesFor(murProp)) { // before the hell is won: the proposal again, no code
			t.Fatalf("round %d: the icon did not repeat the proposal and the question: %+v", round, g.murray.pages)
		}
		for _, pg := range g.murray.pages {
			if pg.kind == pgCode {
				t.Fatal("the code before winning the hell")
			}
		}
		toPage(t, g, pgAsk)
		frames(t, g, int((murrayGuard+8)*60))
		if round == 2 { // the last time: yes
			pressSeq(t, g, []Action{actConfirm})
			if !g.progress.HellUnlocked || g.murray.phase != murrayAccept {
				t.Fatal("ACEPTAR from the icon did not accept")
			}
			break
		}
		pressSeq(t, g, []Action{actRight, actConfirm}) // no again
		if g.murray.phase != murrayIdle || !g.murrayIconShown() {
			t.Fatalf("round %d: no icon after cancelling again", round)
		}
	}
	// after the blood, the hell, and coming back: still there
	g.murray, g.blood = murrayOffer{}, bloodFx{}
	if !g.murrayIconShown() {
		t.Fatal("no icon after the hell")
	}
}

// The focus travels with the keys: DOWN from the last row and UP from the first go through the icon; it never shows with 2 players.
func TestMurreyIconNavigation(t *testing.T) {
	g := goldMenuGame(t) // seen: icon on
	rows := len(g.menuList())
	g.mainSel = rows - 1
	pressSeq(t, g, []Action{actDown})
	if !g.murray.iconSel {
		t.Fatal("DOWN from the last row did not reach the icon")
	}
	pressSeq(t, g, []Action{actDown})
	if g.murray.iconSel || g.mainSel != 0 {
		t.Fatalf("DOWN from the icon: focus %v row %d", g.murray.iconSel, g.mainSel)
	}
	pressSeq(t, g, []Action{actUp})
	if !g.murray.iconSel {
		t.Fatal("UP from the first row did not reach the icon")
	}
	pressSeq(t, g, []Action{actUp})
	if g.murray.iconSel || g.mainSel != rows-1 {
		t.Fatalf("UP from the icon: focus %v row %d", g.murray.iconSel, g.mainSel)
	}
	pressSeq(t, g, []Action{actDown, actLeft})
	if g.murray.iconSel {
		t.Fatal("LEFT did not leave the icon")
	}
	// the secret code still works with the icon around (it reaches the icon on its way: the sequence ends on the DEBUG row)
	debugFlagForce = -1
	t.Cleanup(func() { debugFlagForce = 0 })
	t.Cleanup(func() { g.konamiOn, g.konami = false, 0 })
	g.progress.HellDone, g.progress.HellTold = true, true // (the code only works once the hell was won)
	g.mainSel, g.murray.iconSel = 0, false
	pressSeq(t, g, konamiSeq)
	if !g.konamiOn || g.murray.iconSel || g.mainSel != 0 {
		t.Fatalf("code with the icon: on %v focus %v sel %d", g.konamiOn, g.murray.iconSel, g.mainSel)
	}
	// 2 players (v1.9.1): the icon is there too and takes the focus the same way (menu_murray2p_test.go)
	twoPlayerMode = true
	g.mainSel, g.murray.iconSel = 0, false
	if !g.murrayIconShown() {
		t.Fatal("no icon with 2 players")
	}
	pressSeq(t, g, []Action{actUp})
	if !g.murray.iconSel {
		t.Fatal("UP from the first row did not reach the icon with 2 players")
	}
}

// A save of an earlier build: DebugPrize seen, the hell accepted but never won: the talk does not repeat, the icon shows, the selector does not list the hell.
func TestMurreyMigrationSeenWithoutHellDone(t *testing.T) {
	g := goldMenuGame(t)
	g.progress.HellUnlocked, g.progress.HellDone = true, false
	frames(t, g, 60*8)
	if g.murray.phase != murrayIdle {
		t.Fatal("the sequence was launched again")
	}
	if !g.murrayIconShown() {
		t.Fatal("no icon")
	}
	shown := campaignShown()
	if g.hellRow(shown) != -1 {
		t.Fatal("the selector lists the hell without HellDone")
	}
	g.progress.HellDone = true
	if g.hellRow(shown) < shown+1 {
		t.Fatal("the selector does not list the hell with HellDone")
	}
}

func TestBloodCoverageAndEnd(t *testing.T) {
	c30, c70 := bloodCoverage(0.3*bloodDur), bloodCoverage(0.7*bloodDur)
	t.Logf("coverage 30%%=%.2f 70%%=%.2f", c30, c70)
	if c30 < 0.05 || c30 > 0.5 || c70 < 0.5 || c70 > 1 || c70 <= c30 {
		t.Errorf("coverage 30%%=%.2f 70%%=%.2f", c30, c70)
	}
	prev := 0.0
	for p := 0.0; p <= 1.0; p += 0.1 {
		c := bloodCoverage(p * bloodDur)
		if c+0.02 < prev {
			t.Errorf("coverage falls at %.1f: %.2f < %.2f", p, c, prev)
		}
		prev = c
	}
	if bloodCoverage(bloodDur) != 1 || bloodSolidAlpha(bloodDur) != 255 || bloodSolidAlpha(bloodSolidE) != 255 {
		t.Error("the screen is not 100 % red at the end")
	}
	if bloodSolidAlpha(0) != 0 || bloodTintAmount(0) != 0 || bloodTintAmount(bloodTintT) != 1 {
		t.Error("start values")
	}
	if bloodDur < 6 || bloodDur > 8 {
		t.Errorf("duration %.1f s", bloodDur)
	}
}

func TestMurreyTextsAndLayout(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	all := append(murrayAllLines(), murrayIconText, murrayHint)
	for _, p := range all {
		if n := len([]rune(p[0])); n > 72 {
			t.Errorf("%q: %d runes", p[0], n)
		}
		if langDataEN[p[0]] == "" {
			t.Errorf("no English for %q", p[0])
		}
		for _, w := range []string{p[0], p[1]} {
			if strings.Contains(w, "Konami") || strings.Contains(w, "Murray") {
				t.Errorf("%q has a banned word", w)
			}
		}
	}
	for _, b := range murrayButtons {
		if langDataEN[b[0]] == "" {
			t.Errorf("no English for %q", b[0])
		}
	}
	// geometry: the widest bubble (3 lines) clear of the buttons (>= 12 px) and everything >= 16 px from the edges
	bx, by, bw, bh := murrayBubble(finBubWrap, 3)
	if bx < 16 || bx+bw+2 > screenW-16 || by < 16 || by+bh+finBubTail > murrayBtnY-12 {
		t.Errorf("bubble %v %v %v %v vs buttons y %v", bx, by, bw, bh, murrayBtnY)
	}
	cx, cy, cw, ch := murrayCodeBubble()
	if cx < 16 || cx+cw+2 > screenW-16 || cy < 16 || cy+ch+finBubTail > murrayHintY-12 {
		t.Errorf("code bubble %v %v %v %v", cx, cy, cw, ch)
	}
	x0, y0, w0, h0 := murrayBtnRect(0)
	x1, _, w1, _ := murrayBtnRect(1)
	if x1-(x0+w0) < 12 || x0 < 16 || x1+w1 > screenW-16 || y0+h0 > screenH-16 {
		t.Errorf("buttons %v %v / %v", x0, w0, x1)
	}
	// the texts fit in both languages: the question and the congratulation in <= 3 lines, the icon text in 2 lines inside its bubble
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, s := range murrayAllLines() {
			if n := len(g.finBubbleLines(s[0])); n > 3 {
				t.Errorf("[%s] %q needs %d lines", lang, s[0], n)
			}
		}
		lines := g.wrapLines(tr(murrayIconText[0]), murrayIconBubW-20, 2)
		for _, l := range lines {
			if g.textW(l, 1.3) > murrayIconBubW-20 {
				t.Errorf("[%s] icon line %q overflows", lang, l)
			}
		}
		if len(lines) > 2 || strings.Join(lines, " ") != tr(murrayIconText[0]) {
			t.Errorf("[%s] icon text %v", lang, lines)
		}
		if w := g.textW(tr(murrayHint[0]), 1); w > screenW-32 {
			t.Errorf("[%s] hint %.0f px", lang, w)
		}
	}
}

// The icon sits clear of everything of the main menu (>= 12 px) and of the screen edges (>= 16 px, the bubble's 2 px border included).
func TestMurreyIconGeometry(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	x, y, w, h := murrayIconRect()
	if x < 16 || y < 16 || x+w+2 > screenW-16 || y+h > screenH-16 {
		t.Errorf("icon block %v %v %v %v is too near the edge", x, y, w, h)
	}
	// the bed ends at x=724, the trophy case at y=188, the COMPLETADO block at y=112 (menu captures); the version lines start at y=497
	if x-2 < 724+12 || y < 188+12 {
		t.Errorf("icon block (%v, %v) touches the bed or the case", x, y)
	}
	if y+h > 497-12 {
		t.Errorf("icon block ends at %v: too near the version lines", y+h)
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for _, l := range []string{menuVersionLine()} {
			if lx := float64(screenW) - menuCornerMargin - g.textW(l, 1); lx < x+w && y+h > 497-12 {
				t.Errorf("[%s] the icon is over the line %q", lang, l)
			}
		}
	}
	// the skull (scale 2, feet at murrayIconFootY) must be under the bubble's tail and inside the block
	if murrayIconFootX < x || murrayIconFootX > x+w {
		t.Error("the skull is out of the block")
	}
}

func TestHellUnlockedSaveCompatible(t *testing.T) {
	js, _ := json.Marshal(Progress{})
	if strings.Contains(string(js), "hellUnlocked") {
		t.Error("an old save must not gain the key")
	}
	var p Progress
	if err := json.Unmarshal([]byte(`{"debugPrize":2}`), &p); err != nil || p.HellUnlocked {
		t.Error("old save")
	}
	js, _ = json.Marshal(Progress{HellUnlocked: true})
	if !strings.Contains(string(js), `"hellUnlocked":true`) {
		t.Error("key missing")
	}
}

func TestMenuVersionLineHasYear(t *testing.T) {
	if !strings.HasSuffix(menuVersionLine(), " - Frange 2k26") {
		t.Errorf("%q", menuVersionLine())
	}
}

// The DEBUG demo plays once and leaves: no loop, nothing started, nothing saved, the DEBUG screen is back.
func TestBloodDemoEndsAndReturnsToDebug(t *testing.T) {
	g := goldMenuGame(t)
	calls := 0
	o := bloodStartHell
	t.Cleanup(func() { bloodStartHell = o })
	bloodStartHell = func(*Game) { calls++ }
	g.debugBegin()
	t.Cleanup(func() { g.debugEnd() })
	g.debugGoldMenu()
	g.startMurray(true, false)
	g.murray.page, g.murray.t = g.murrayAskPage(), 60
	hellBefore := g.progress.HellUnlocked
	pressSeq(t, g, []Action{actConfirm}) // ACEPTAR
	frames(t, g, int((murrayAccLine+bloodDur+1.5)*60))
	if g.blood.on || g.murray.phase != murrayIdle {
		t.Fatalf("the demo is still running: blood=%+v murray=%+v", g.blood.on, g.murray.phase)
	}
	if g.mode != ModeDebug {
		t.Fatalf("mode %v, wanted the DEBUG screen", g.mode)
	}
	if calls != 0 || g.progress.HellUnlocked != hellBefore {
		t.Fatal("the demo started the hell or saved the unlock")
	}
	frames(t, g, 60*10) // it does not come back by itself
	if g.blood.on || g.mode != ModeDebug {
		t.Fatal("the demo looped")
	}
	// the blood row alone, and leaving with ATRÁS
	g.mode = ModeMenu
	g.debugBloodFx()
	frames(t, g, int((bloodDur+1)*60))
	if g.blood.on || g.mode != ModeDebug {
		t.Fatal("the blood demo looped")
	}
	g.debugBloodFx()
	frames(t, g, 30)
	pressSeq(t, g, []Action{actBack})
	if g.blood.on || g.mode != ModeDebug {
		t.Fatal("ATRÁS did not leave the blood demo")
	}
}

// Every pixel of the screen is blood before the last flat layer even starts (no gaps, corners and edges included).
func TestBloodCoversWholeScreen(t *testing.T) {
	for _, tt := range []float64{bloodSolid, bloodSolid + 0.2} {
		miss := 0
		for y := 0.0; y < screenH; y++ {
			for x := 0.0; x < screenW; x++ {
				if !bloodCovered(tt, x+0.5, y+0.5) {
					miss++
				}
			}
		}
		if miss != 0 {
			t.Errorf("t=%.1f: %d pixels without blood", tt, miss)
		}
	}
}
