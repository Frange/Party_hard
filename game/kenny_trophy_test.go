package game

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.1: the trophy "Pobre Keny" (kill Keny 15 times, summed over the parties) and its exact pop-up message.
const kennyMsg = "Oh Dios mío, ¡ has matado a Keny !"

func kennyGame(t *testing.T) (*Game, *Guest) {
	g, gu, _ := albumNearGame(t)
	g.trophyQuiet = false
	g.toasts = nil
	prevName := gu.cs.Spec.Name
	t.Cleanup(func() { gu.cs.Spec.Name = prevName; gu.dead = false; g.toasts = nil })
	gu.cs.Spec.Name = "kenny"
	return g, gu
}

func killKenny(g *Game, gu *Guest, n int) {
	for i := 0; i < n; i++ {
		gu.dead = false
		g.killGuest(gu, true)
	}
}

func kennyToast(g *Game) bool {
	for _, tt := range g.toasts {
		if tt.name == kennyMsg {
			return true
		}
	}
	return false
}

func TestKennyTrophy15Kills(t *testing.T) {
	g, gu := kennyGame(t)
	killKenny(g, gu, 14)
	g.checkTrophies()
	if g.progress.Stats["kill_kenny"] != 14 || g.progress.Trophies["t_kenny"] || kennyToast(g) {
		t.Fatalf("14 kills: stat %d, trophy %v, toast %v", g.progress.Stats["kill_kenny"], g.progress.Trophies["t_kenny"], kennyToast(g))
	}
	killKenny(g, gu, 1)
	g.checkTrophies()
	if g.progress.Stats["kill_kenny"] != 15 || !g.progress.Trophies["t_kenny"] || !kennyToast(g) {
		t.Fatalf("15 kills: stat %d, trophy %v, toast %v (%+v)", g.progress.Stats["kill_kenny"], g.progress.Trophies["t_kenny"], kennyToast(g), g.toasts)
	}
	if kennyMsg != "Oh Dios mío, ¡ has matado a Keny !" || trophyPopupName(Trophy{id: "t_kenny"}) != kennyMsg {
		t.Error("the pop-up message is not the exact text")
	}
}

// a kill that is not by the player (or of another guest) does not count
func TestKennyOnlyPlayerKillsCount(t *testing.T) {
	g, gu := kennyGame(t)
	gu.dead = false
	g.killGuest(gu, false)
	if g.progress.Stats["kill_kenny"] != 0 {
		t.Errorf("a trap/credit kill counted: %d", g.progress.Stats["kill_kenny"])
	}
	gu.cs.Spec.Name = "kyle"
	killKenny(g, gu, 1)
	if g.progress.Stats["kill_kenny"] != 0 {
		t.Errorf("Kile counted as Keny: %d", g.progress.Stats["kill_kenny"])
	}
}

// the counter lives in the old Stats map: an old save without it loads with 0 and keeps counting
func TestKennyOldSaveLoads(t *testing.T) {
	old := `{"unlocked":5,"stats":{"kills":120,"wins":4},"trophies":{"t_first":true}}`
	var p Progress
	if err := json.Unmarshal([]byte(old), &p); err != nil {
		t.Fatal(err)
	}
	if p.Stats["kill_kenny"] != 0 || progressStat(&p, "kill_kenny") != 0 || p.Stats["kills"] != 120 || !p.Trophies["t_first"] {
		t.Fatalf("old save read wrong: %+v", p)
	}
	g, gu := kennyGame(t)
	g.progress = p
	killKenny(g, gu, 1)
	if g.progress.Stats["kill_kenny"] != 1 || g.progress.Stats["kills"] < 121 {
		t.Errorf("counting after an old save: %+v", g.progress.Stats)
	}
}

func TestKennyTrophyRegistered(t *testing.T) {
	n := 0
	for _, tr := range trophyList {
		if tr.id == "t_kenny" {
			n++
			if tr.stat != "kill_kenny" || tr.need != 15 || tr.name == "" || tr.how == "" || tr.reward.id == "" {
				t.Errorf("incomplete: %+v", tr)
			}
		}
	}
	if n != 1 || trophyMainTotal() != 70 || len(trophyList) != 78 {
		t.Errorf("registered %d times, list %d (want 1 / 78, 70 counting)", n, len(trophyList))
	}
	if _, ok := trophyIcons["t_kenny"]; !ok {
		t.Error("no own icon")
	}
	for _, s := range []string{kennyMsg, "Pobre Keny", "Mata a Keny 15 veces."} {
		if langDataEN[s] == "" {
			t.Errorf("no English for %q", s)
		}
	}
}

// the pop-up draws the exact message inside its pill with margin
func TestKennyToastDrawsMessage(t *testing.T) {
	oldCornerHUD(t)
	g, _ := kennyGame(t)
	g.mode = ModePlay
	tt := trophyToast{name: kennyMsg, reward: "Parka naranja", t: 1.5}
	textRec = &textRecorder{}
	g.drawToastItem(ebiten.NewImage(screenW, screenH), tt)
	rec := textRec
	textRec = nil
	found := false
	for _, tx := range rec.texts {
		if tx.s == kennyMsg {
			found = true
			px := float64(screenW/2) - 200
			if tx.x < px+12 || tx.x+tx.w > px+400-12 {
				t.Errorf("the message leaves its pill: x %.0f w %.0f (pill %.0f..%.0f)", tx.x, tx.w, px, px+400)
			}
		}
	}
	if !found {
		t.Error("the exact message was not drawn")
	}
}

// beside the OBJETIVOS panel (narrow column) the message wraps instead of being cut, in both languages
func TestKennyToastSideNotCut(t *testing.T) {
	snapshotLang(t)
	g, _ := kennyGame(t)
	prevMode := g.mode
	t.Cleanup(func() { g.mode = prevMode })
	g.mode = ModeTrophies
	for _, lang := range []string{"es", "en"} {
		gameLang = lang
		textRec = &textRecorder{}
		g.drawToastItem(ebiten.NewImage(screenW, screenH), trophyToast{name: kennyMsg, reward: "Parka naranja", t: 1.5})
		rec := textRec
		textRec = nil
		var got []string
		for _, tx := range rec.texts {
			if tx.y >= toastSideY+50 && tx.y < toastSideY+toastSideH-30 {
				got = append(got, tx.s)
				if tx.x+tx.w > toastSideX+toastSideW-6 || tx.y+tx.h > toastSideY+toastSideH-6 {
					t.Errorf("%s: %q leaves the box", lang, tx.s)
				}
			}
		}
		if j := strings.Join(got, " "); j != tr(kennyMsg) {
			t.Errorf("%s: drawn %q, want %q", lang, j, tr(kennyMsg))
		}
	}
}
