package game

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// v1.9.1: the flow of the 100 % COMPLETADO (debugprize.go, menu_murray.go): the measure, the notification inside a party, the
// persistence of the state and the party selector row.

// The 100 % is the measure of the COMPLETADO block: it only shows when EVERY part is complete (rounded down before that).
func TestDone100Measure(t *testing.T) {
	parts := []complPart{{"1 fiesta", "%d fiestas", 50, 50}, {"1 VIP", "%d VIPs", 10, 10}, {"1 trofeo", "%d trofeos", 71, 72}}
	if p := complPercent(parts); p != 99 {
		t.Errorf("one trophy missing: %d %%", p)
	}
	parts[2].got = 72
	if p := complPercent(parts); p != 100 {
		t.Errorf("everything done: %d %%", p)
	}
}

// Inside a party the pending state is set once and ONE notification joins the queue; it never repeats.
func TestDone100NotificationInPartyOnce(t *testing.T) {
	g := prizeGame(t)
	g.progress.MenuTier = tierGold // the real state: the whole thing is done
	g.mode = ModePlay
	g.checkDone100() // the counter is not at a multiple of 30 yet
	if len(g.toasts) != 0 {
		t.Fatal("the check ran on the first frame")
	}
	for i := 0; i < 90; i++ {
		g.checkDone100()
	}
	if g.progress.DebugPrize != debugPrizePending {
		t.Fatalf("state %d", g.progress.DebugPrize)
	}
	n := 0
	for _, tt := range g.toasts {
		if tt.done100 {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d notifications in the queue, want 1", n)
	}
	if !trophyPill(g.toasts[0]) { // it slides from the top like a trophy, in the party too
		t.Error("the notification is not drawn as a top pop-up")
	}
	for i := 0; i < 300; i++ {
		g.checkDone100()
	}
	if len(g.toasts) != 1 {
		t.Errorf("the notification repeated: %d", len(g.toasts))
	}
	// already seen: never again, not even on a later 100 % check
	g.toasts, g.progress.DebugPrize = nil, debugPrizeSeen
	for i := 0; i < 120; i++ {
		g.checkDone100()
	}
	if len(g.toasts) != 0 {
		t.Error("a save that already saw Murrey got the notification again")
	}
}

// A DEBUG session or a mode override never raises it; the pop-up does not interrupt the party (it is only a toast, no pause).
func TestDone100NotInSessionNorBelow(t *testing.T) {
	g := prizeGame(t)
	g.mode = ModePlay
	g.progress.MenuTier = tierSilver
	for i := 0; i < 90; i++ {
		g.checkDone100()
	}
	if g.progress.DebugPrize != 0 || len(g.toasts) != 0 {
		t.Fatal("raised below 100 %")
	}
	g.progress.MenuTier = tierGold
	g.debugBegin()
	for i := 0; i < 90; i++ {
		g.checkDone100()
	}
	g.debugEnd()
	if g.progress.DebugPrize != 0 || len(g.toasts) != 0 {
		t.Fatal("raised inside a DEBUG session")
	}
}

// The pop-up text fits its pill (400 wide, 72 px of medal) and the left column variant, in both languages.
func TestDone100ToastTextFits(t *testing.T) {
	snapshotLang(t)
	g := textGame()
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		if w := g.textW(g.fitText(tr(done100Head), 1.6, 400-72-16), 1.6); w > 400-72-16 {
			t.Errorf("[%s] head %.0f px", lang, w)
		}
		if w := g.textW(tr(done100Sub), 1); w > 400-72-16 {
			t.Errorf("[%s] sub %.0f px (it would be cut)", lang, w)
		}
		if lines := g.wrapLines(tr(done100Head), toastSideW-72, 2); len(lines) > 2 || strings.Join(lines, " ") != tr(done100Head) {
			t.Errorf("[%s] side head %v", lang, lines)
		}
		if lines := g.wrapLines(tr(done100Sub), toastSideW-24, 2); strings.Join(lines, " ") != tr(done100Sub) {
			t.Errorf("[%s] side sub %v", lang, lines)
		}
		if strings.Contains(tr(done100Head)+tr(done100Sub), "Konami") {
			t.Error("names the code")
		}
	}
	if langDataEN[done100Head] == "" || langDataEN[done100Sub] == "" {
		t.Error("no English text")
	}
}

// The new fields are omitted from the save until they are set (the signed save of the user does not change) and round-trip.
func TestHellDoneSaveCompat(t *testing.T) {
	js, _ := json.Marshal(Progress{})
	if strings.Contains(string(js), "hellDone") {
		t.Error("hellDone written while false")
	}
	data, err := encodeProgress(Progress{HellDone: true, DebugPrize: debugPrizeSeen, HellUnlocked: true})
	if err != nil {
		t.Fatal(err)
	}
	back, signed, err := decodeProgress(data, false)
	if err != nil || !signed || !back.HellDone || back.DebugPrize != debugPrizeSeen || !back.HellUnlocked {
		t.Fatalf("round trip: %v %v %+v", err, signed, back)
	}
	if c := cloneProgress(Progress{HellDone: true}); !c.HellDone {
		t.Error("cloneProgress loses HellDone")
	}
}

// The party selector lists EL INFIERNO only after it was won (not after accepting the offer); 2 players never.
func TestHellRowOnlyWithHellDone(t *testing.T) {
	g := hellGame(t)
	hellForceListed = false
	shown := campaignShown()
	g.progress.HellUnlocked, g.progress.HellDone = true, false
	if g.hellRow(shown) != -1 || g.listRows(shown) != shown+1+boolI(g.jpListed()) {
		t.Fatal("hell listed after accepting only")
	}
	g.progress.HellDone = true
	if r := g.hellRow(shown); r != g.listRows(shown)-1 || r < shown+1 {
		t.Fatalf("hell row %d of %d with HellDone", r, g.listRows(shown))
	}
	g.progress.HellUnlocked = false // (HellDone alone is enough)
	if g.hellRow(shown) < 0 {
		t.Fatal("HellDone alone does not list it")
	}
	pm := twoPlayerMode
	twoPlayerMode = true
	t.Cleanup(func() { twoPlayerMode = pm })
	if g.hellRow(shown) < 0 { // v1.9.1 (2 players): hell is for two as well (Satan and Satanasa)
		t.Fatal("not listed with 2 players")
	}
}

// Winning hell marks HellDone in a real game; a replay (ESCENAS / DEBUG) or frozen progress does not.
func TestHellEndMarksHellDone(t *testing.T) {
	g := animGame(t)
	oNo := noAssets
	noAssets = true
	t.Cleanup(func() { noAssets = oNo })
	g.progress.HellDone, g.progress.HellSatan = false, false
	progressFrozen = true // a frozen progress counts as a replay
	g.hellForceFight()
	g.hellEndUnlock()
	if g.progress.HellDone {
		t.Error("a frozen progress marked HellDone")
	}
	progressFrozen = false
	g.hellEndUnlock()
	if !g.progress.HellDone || !g.progress.HellSatan {
		t.Errorf("real win: done %v skins %v", g.progress.HellDone, g.progress.HellSatan)
	}
	g.progress.HellSatan = true // skins already there: it still marks the selector row
	g.progress.HellDone = false
	g.hellEndUnlock()
	if !g.progress.HellDone {
		t.Error("a second win with the skins already owned did not mark HellDone")
	}
}

// The DEBUG demos of Murrey (first talk, question, icon) and the 100 % notice change nothing of the saved progress.
func TestMurreyDemosNeverTouchProgress(t *testing.T) {
	g := goldMenuGame(t)
	progressFrozen = false
	old := testStartLevel
	t.Cleanup(func() { testStartLevel = old })
	testStartLevel = func(*Game, int) {}
	before := cloneProgress(g.progress)
	g.debugPrizePopup()
	frames(t, g, 60)
	pressSeq(t, g, []Action{actBack})
	g.debugMurreyOffer()
	frames(t, g, 60*3)
	g.murrayAnswer(true) // ACEPTAR in a forced talk: only the demo
	g.murray = murrayOffer{}
	g.blood = bloodFx{}
	g.debugMurreyIcon()
	g.debugDone100Toast()
	g.toasts = nil
	g.debugEnd()
	if !reflect.DeepEqual(g.progress, before) {
		t.Errorf("the demos changed the progress: %+v -> %+v", before, g.progress)
	}
}
