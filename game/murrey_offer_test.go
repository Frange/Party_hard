package game

import (
	"strings"
	"testing"
)

// v1.9.1: the offer says EXACTLY the owner's dialogue (ES), one bubble each, then the question; nothing of the old dialogue is left.
var murreyOfferES = []string{
	"Tengo algo que decirte",
	"Primero, enhorabuena trozo de carne con patas",
	"Has completado el 100% del juego",
	"Acabaste con todas las fiestas de este mísero planeta",
	"Pero... ¿ qué te parecería ir a una fiesta que no es de este mundo ?",
	"Complétala y te daré el secreto mejor guardado",
	"Unos lo llaman el One Pice, otros el Big Whoap...",
	"Por aquí lo llaman el modo Dios o Debug",
	"Cosas de programadores, ya sabes...",
	"Una fiesta sólo para valientes ¿ Vienes ?",
}

func TestMurreyOfferIsTheOwnersDialogue(t *testing.T) {
	g := prizeGame(t)
	twoPlayerMode = false
	pages := murrayPagesFor(murProp)
	if len(pages) != len(murreyOfferES) {
		t.Fatalf("%d bubbles, want %d", len(pages), len(murreyOfferES))
	}
	for i, p := range pages {
		if p.line != murreyOfferES[i] {
			t.Errorf("bubble %d: %q, want %q", i+1, p.line, murreyOfferES[i])
		}
		want := pgSay
		if i == len(pages)-1 {
			want = pgAsk
		}
		if p.kind != want {
			t.Errorf("bubble %d has kind %d", i+1, p.kind)
		}
		if langDataEN[p.line] == "" || langDataEN[p.line] == p.line {
			t.Errorf("bubble %d has no English", i+1)
		}
	}
	// no leftover of the old dialogue anywhere Murrey talks
	all := append(murrayAllLines(), murreyChat...)
	for _, p := range all {
		for _, s := range []string{p[0], p[1]} {
			for _, bad := range []string{"110", "Big Whoop", "One Piece", "Murray", "Konami", "Y no, no es"} {
				if strings.Contains(s, bad) {
					t.Errorf("%q still says %q", s, bad)
				}
			}
		}
	}
	_ = g
}

// The offer only comes with EVERYTHING at 100 % and the secret island won.
func TestMurreyOfferNeedsTheIsland(t *testing.T) {
	g := goldMenuGame(t)
	g.progress.DebugPrize = 0
	delete(g.progress.Stats, "won_island")
	delete(g.progress.Stats, "seen_end2")
	g.progress.MenuTier = tierGold
	g.grantDebugPrize()
	if g.progress.DebugPrize != 0 || g.murreyReady() {
		t.Fatal("the island is not won: nothing may be offered")
	}
	g.progress.DebugPrize = debugPrizePending
	frames(t, g, 60*5)
	if g.murray.phase != murrayIdle {
		t.Fatal("Murrey came without the island")
	}
	g.progress.Stats["won_island"] = 1
	g.progress.DebugPrize = 0
	g.grantDebugPrize()
	if g.progress.DebugPrize != debugPrizePending || !g.murreyReady() {
		t.Fatal("everything done and the island won: the offer must be pending")
	}
	g.progress.MenuTier = tierSilver // not everything
	g.progress.Trophies = map[string]bool{}
	g.progress.DebugPrize = 0
	if g.murreyReady() {
		t.Error("ready below gold")
	}
}

// The optional 2-player trophies do not stand in the way of the offer: the gold menu of a save without them is the real gold.
func TestMurreyOfferIgnoresOptionalTrophies(t *testing.T) {
	g := optGame(t)
	for _, tr := range trophyList {
		if !tr.optional() {
			g.progress.Trophies[tr.id] = true
		}
	}
	for _, p := range g.complParts() {
		if p.one == "1 trofeo" && p.got < p.all {
			t.Fatalf("the trophies part is %d/%d without the optional ones", p.got, p.all)
		}
	}
}

// The end of hell, the first time: the card of the code (title, the real arrows) waits for ENTER; then the menu comes with DEBUG on and
// the save remembers it. The second time (and with the code told) there is no card and nothing changes.
func TestHellEndShowsTheCodeOnceAndActivatesDebug(t *testing.T) {
	for _, told := range []bool{false, true} {
		g := hellGame(t)
		g.konamiOn, g.menuMsg, g.menuMsgT = false, "", 0
		t.Cleanup(func() { g.konamiOn = false; navFake = nil })
		g.progress.HellTold = told
		g.progress.HellDone = true
		t.Cleanup(func() { g.progress.HellTold, g.progress.HellDone = false, false })
		g.hellForceFight()
		g.hell.hp = 1
		g.hellHitSatan()
		sawCode := false
		for i := 0; i < 60*80 && g.mode == ModePlay; i++ {
			g.time += 1.0 / 60
			if g.hell != nil && g.hell.phase == hpEnd && g.hell.end.stage == hesCode {
				sawCode = true
				if i%30 == 0 && g.hell.end.t < 0.3 {
					navFake = nil // the guard: nothing leaves before it
				}
			}
			hellCodeEnter(g)
			g.updateHell(1.0 / 60)
		}
		navFake = nil
		if g.mode != ModeMenu {
			t.Fatalf("told=%v: the end never reached the menu", told)
		}
		if sawCode == told {
			t.Errorf("told=%v: card of the code shown=%v", told, sawCode)
		}
		if !told {
			if !g.progress.HellTold || !g.konamiOn || !g.debugAvail() || g.menuMsg == "" {
				t.Errorf("first time: told %v konami %v msg %q", g.progress.HellTold, g.konamiOn, g.menuMsg)
			}
		} else if g.konamiOn {
			t.Error("the second time DEBUG must not be switched on again")
		}
	}
}

// The code card is the real code: konamiSeq is the arrows up up down down left right left right (no B A), the phrases fit both bubbles.
func TestMurreyCodeCardIsTheRealCode(t *testing.T) {
	want := []Action{actUp, actUp, actDown, actDown, actLeft, actRight, actLeft, actRight}
	if len(konamiSeq) != len(want) {
		t.Fatalf("konamiSeq %v", konamiSeq)
	}
	for i := range want {
		if konamiSeq[i] != want[i] {
			t.Fatalf("konamiSeq[%d] differs", i)
		}
	}
	if murreyDebugTitle[0] != "MODO DEBUG" || murreyCodeFull[0] != "Pulsa el código sólo en el menú principal para activarlo cuando quieras" {
		t.Error("the texts of the card are not the owner's")
	}
	// 8 arrows with 16 px of air at both ends inside the bubble of the end of hell and the one of the menu
	span := 7*(2*prizeArrowSize+prizeArrowGap) + 2*prizeArrowSize
	if span+32 > murrayCodeW+2*finBubPad {
		t.Errorf("the arrows (%.0f px) do not fit the menu bubble", span)
	}
}

// The fixed Murrey of the menu: many different quips, each one fits his bubble in 2 lines in 1 and 2 players, both languages; they change by
// themselves and never repeat twice in a row.
func TestMurreyChatVarietyAndFit(t *testing.T) {
	snapshotLang(t)
	if len(murreyChat) < 10 {
		t.Fatalf("only %d quips", len(murreyChat))
	}
	seen := map[string]bool{}
	g := textGame()
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	for _, q := range murreyChat {
		if seen[q[0]] {
			t.Errorf("repeated quip %q", q[0])
		}
		seen[q[0]] = true
		if n := len([]rune(q[0])); n > 38 || len([]rune(q[1])) > 38 {
			t.Errorf("%q: too long", q[0])
		}
		if langDataEN[q[0]] != q[1] {
			t.Errorf("%q: English not registered", q[0])
		}
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for _, two := range []bool{false, true} {
				twoPlayerMode = two
				l := murrayIconLayout()
				lines := g.wrapLines(tr(q[0]), l.bw-20, 2)
				if len(lines) > 2 || strings.Join(lines, " ") != tr(q[0]) {
					t.Errorf("[%s two=%v] %q does not fit his bubble: %v", lang, two, q[0], lines)
				}
			}
		}
	}
	pg := prizeGame(t)
	pg.progress.DebugPrize = debugPrizeSeen
	pg.murray.iconForce = true
	pg.mode = ModeMenu
	pg.murChat = murreyChatSt{}
	prev := pg.murChat.i
	changes := 0
	for i := 0; i < 60*int(murreyChatEvery)*12; i++ {
		pg.murreyChatTick(1.0 / 60)
		if pg.murChat.i != prev {
			changes++
			prev = pg.murChat.i
		}
	}
	if changes < 11 {
		t.Errorf("only %d changes in 12 periods", changes)
	}
	// not shown before the offer: no icon, no chat clock
	pg.murray.iconForce, pg.progress.DebugPrize, pg.progress.HellDone = false, 0, false
	c0 := pg.murChat
	for i := 0; i < 60*20; i++ {
		pg.murreyChatTick(1.0 / 60)
	}
	if pg.murChat != c0 || pg.murrayIconShown() {
		t.Error("Murrey chats before the offer was made")
	}
}

// Nothing of Murrey covers the menu: his skull and bubble (the icon, 1 and 2 players) and his talk (bubble, buttons, hint) stay clear of the
// list of rows, the logo and the title under it (>= 12 px) and of the edges of the screen (>= 16 px).
func TestMurreyNeverCoversTheMenu(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	oTwo := twoPlayerMode
	t.Cleanup(func() { twoPlayerMode = oTwo })
	type rc struct {
		n          string
		x, y, w, h float64
	}
	// the menu: the rows (text x 100..250, y 150..470; the players row reaches x 290), the logo (80..240, 0..120) and the title line of the mode (110..330, 120..146)
	menu := []rc{{"rows", 100, 150, 150, 320}, {"players", 100, 220, 190, 34}, {"logo", 80, 0, 160, 120}, {"title", 110, 120, 220, 26}}
	check := func(what string, r rc) {
		if r.x < 16 || r.y < 16 || r.x+r.w > screenW-16 || r.y+r.h > screenH-16 {
			t.Errorf("%s %v is within 16 px of the screen edge", what, r)
		}
		for _, m := range menu {
			if r.x < m.x+m.w+12 && r.x+r.w+12 > m.x && r.y < m.y+m.h+12 && r.y+r.h+12 > m.y {
				t.Errorf("%s %v is too close to the menu %s %v", what, r, m.n, m)
			}
		}
	}
	for _, two := range []bool{false, true} {
		twoPlayerMode = two
		x, y, w, h := murrayIconRect()
		check("icon", rc{"i", x, y, w, h})
	}
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		maxLines := 1
		for _, s := range murrayAllLines() {
			maxLines = maxI(maxLines, len(g.finBubbleLines(s[0])))
		}
		bx, by, bw, bh := murrayBubble(finBubWrap, maxLines)
		check("bubble", rc{"b", bx - 2, by - 2, bw + 4, bh + 4 + finBubTail})
		cx, cy, cw, ch := murrayCodeBubble()
		check("code bubble", rc{"c", cx - 2, cy - 2, cw + 4, ch + 4 + finBubTail})
		for i := 0; i < 2; i++ {
			x, y, w, h := murrayBtnRect(i)
			check("button", rc{"btn", x - 3, y - 3, w + 6, h + 6})
		}
		t := tr(murrayHint[0])
		check("hint", rc{"hint", murrayHintRight - g.textW(t, 1), murrayHintY, g.textW(t, 1), 10})
	}
	// Murrey himself: the foot in the corner of the room, his sprite (<= 130 px tall, <= 110 wide at 3x) inside the right part
	check("skull", rc{"s", murrayFootX - 60, murrayFootY - 130, 120, 130})
}
