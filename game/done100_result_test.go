package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The last thing missing can arrive with the win of a party: the check of the party (ModePlay) never sees it. The result screen
// (fireworks / newspaper) shows the 100 % notification then: once, for toastLife seconds, and the prize is granted only once.
func TestDone100NotificationOnResultScreen(t *testing.T) {
	g := prizeGame(t)
	g.mode = ModeLevelDone
	g.done100Res = 0
	t.Cleanup(func() { g.done100Res, g.mode = 0, ModeMenu })
	g.progress.MenuTier = tierSilver
	for i := 0; i < 90; i++ { // not at 100 % yet: nothing
		g.updateDone100Result(1.0 / 60)
	}
	if g.done100Res != 0 || g.progress.DebugPrize != 0 {
		t.Fatalf("before the 100 %%: res %.2f prize %d", g.done100Res, g.progress.DebugPrize)
	}
	g.progress.MenuTier = tierGold // the win just made the save complete
	for i := 0; i < 60 && g.done100Res == 0; i++ {
		g.updateDone100Result(1.0 / 60)
	}
	if g.progress.DebugPrize != debugPrizePending || g.done100Res <= 0 {
		t.Fatalf("100 %% reached on the result screen: prize %d res %.2f", g.progress.DebugPrize, g.done100Res)
	}
	if len(g.toasts) != 0 {
		t.Error("the party queue must stay empty (it is held on this screen)")
	}
	// it is on the screen: the pill with its heading (drawn through the text recorder: pixels cannot be read in a test)
	for i := 0; i < 120; i++ {
		g.updateDone100Result(1.0 / 60)
	}
	textRec = &textRecorder{}
	t.Cleanup(func() { textRec = nil })
	img := ebiten.NewImage(screenW, screenH)
	g.drawToast(img)
	rec := textRec
	textRec = nil
	img.Deallocate()
	found := false
	for _, tx := range rec.texts {
		if strings.Contains(tx.s, "COMPLETADO") {
			found = true
		}
	}
	if !found {
		t.Error("the notification was not drawn on the result screen")
	}
	// it goes away after done100Life (toastLife + 4 s, v1.9.1) and never comes back
	if done100Life < toastLife+4 {
		t.Fatalf("the 100 %% pop-up lasts %.1f s: it must stay 4 s more than the others (%.1f)", done100Life, toastLife)
	}
	for i := 0; i < int((toastLife+1)*60); i++ { // after the old life it is still there
		g.updateDone100Result(1.0 / 60)
	}
	if g.done100Res <= 0 {
		t.Fatalf("the pop-up left after the old life (%.2f)", g.done100Res)
	}
	for i := 0; i < int((done100Life+1)*60); i++ {
		g.updateDone100Result(1.0 / 60)
	}
	if g.done100Res >= 0 {
		t.Fatalf("it never went away: %.2f", g.done100Res)
	}
	g.progress.DebugPrize = 0 // even if the save were checked again, this screen does not repeat it
	for i := 0; i < 300; i++ {
		g.updateDone100Result(1.0 / 60)
	}
	if g.done100Res >= 0 || g.progress.DebugPrize != 0 {
		t.Errorf("the notification came back: res %.2f prize %d", g.done100Res, g.progress.DebugPrize)
	}
	// a new result screen starts clean (levelDoneContinue resets it)
	g.done100Res = 0
	g.progress.DebugPrize = debugPrizeSeen
	for i := 0; i < 120; i++ {
		g.updateDone100Result(1.0 / 60)
	}
	if g.done100Res != 0 {
		t.Error("shown although Murrey had already spoken")
	}
}
