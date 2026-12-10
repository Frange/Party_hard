package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// keyStripTexts: what drawHUD writes at the foot of the screen (y >= screenH-70) with the news bar empty.
func keyStripTexts(g *Game) []string {
	img := ebiten.NewImage(screenW, screenH)
	defer img.Deallocate()
	textRec = &textRecorder{}
	defer func() { textRec = nil }()
	g.drawHUD(img)
	var out []string
	for _, tx := range textRec.texts {
		if tx.y >= screenH-70 {
			out = append(out, tx.s)
		}
	}
	return out
}

// v1.9.207: the key strip of the first seconds of a party is shown while the save has won fewer than keyStripWins (3)
// parties and never after; with it gone the message bar, the streak counters and the revive notice no longer keep its
// room. One and two players. The keys stay in the help window.
func TestKeyStripOnlyForTheFirstParties(t *testing.T) {
	for _, two := range []bool{false, true} {
		g := hudPlay(t, two)
		prevT, prevMsgs, prevToasts, prevLh, prevTitle := g.time, g.msgs, g.toasts, g.lh, g.titleT
		t.Cleanup(func() { g.time, g.msgs, g.toasts, g.lh, g.titleT = prevT, prevMsgs, prevToasts, prevLh, prevTitle })
		g.msgs, g.toasts, g.titleT = nil, nil, 0
		g.lh.closed = true
		g.time = 2
		barPlayersAway(t, g)
		if g.progress.Stats == nil {
			g.progress.Stats = map[string]int{}
		}
		stripH := 26.0
		if two {
			stripH = 64
		}
		for wins := 0; wins <= keyStripWins+2; wins++ {
			g.progress.Stats["wins"] = wins
			texts := strings.Join(keyStripTexts(g), " | ")
			shown := strings.Contains(texts, tr("mover"))
			want := wins < keyStripWins
			if shown != want {
				t.Errorf("two=%v wins=%d: key strip shown=%v, want %v (%q)", two, wins, shown, want, texts)
			}
			if g.keyStripOn() != want {
				t.Errorf("two=%v wins=%d: keyStripOn=%v", two, wins, g.keyStripOn())
			}
			wantBar, wantFree := float64(screenH)-barEdge, float64(screenH)
			if want {
				wantBar, wantFree = screenH-stripH-barGap, screenH-stripH
			}
			if got := g.barBottom(); got != wantBar {
				t.Errorf("two=%v wins=%d: the message bar ends at %.0f, want %.0f", two, wins, got, wantBar)
			}
			if got := g.streakBottomFree(); got != wantFree {
				t.Errorf("two=%v wins=%d: the streak counters stop at %.0f, want %.0f", two, wins, got, wantFree)
			}
			reserved := false
			for _, r := range g.reviveNoteReserved() {
				reserved = reserved || (r.Y >= screenH-64 && r.W >= screenW)
			}
			if reserved != want {
				t.Errorf("two=%v wins=%d: the revive notice keeps the room of the strip=%v, want %v", two, wins, reserved, want)
			}
		}
		// after its seconds the strip goes as always, whatever the wins
		g.progress.Stats["wins"] = 0
		g.time = keyStripT + 1
		if texts := strings.Join(keyStripTexts(g), " | "); strings.Contains(texts, tr("mover")) {
			t.Errorf("two=%v: key strip still on after its seconds (%q)", two, texts)
		}
	}
	// the keys are still in the help window ("?" / F1)
	for p := 0; p < 2; p++ {
		rows := helpKeyboardRows(p)
		if len(rows) < 5 || len(rows[0].caps) == 0 {
			t.Errorf("player %d: the help window lost its keys (%v)", p+1, rows)
		}
	}
}

// The debug flag -wins N stands in for the wins of the save (captures) and -1 leaves the save alone.
func TestKeyStripWinsFlag(t *testing.T) {
	g := hudPlay(t, false)
	prev := *dbgWins
	t.Cleanup(func() { *dbgWins = prev })
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats["wins"] = 1
	*dbgWins = -1
	if g.partiesWon() != 1 || !g.keyStripOn() {
		t.Errorf("save with 1 win: partiesWon %d, strip %v", g.partiesWon(), g.keyStripOn())
	}
	*dbgWins = 7
	if g.partiesWon() != 7 || g.keyStripOn() {
		t.Errorf("-wins 7: partiesWon %d, strip %v", g.partiesWon(), g.keyStripOn())
	}
}
