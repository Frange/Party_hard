package game

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// medalToasts: the medal (objective) marks of the toast queue, in order (0 = a trophy toast).
func medalToasts(g *Game) []int {
	var out []int
	for _, t := range g.toasts {
		out = append(out, t.medal)
	}
	return out
}

func eqInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// objArm: the shared test game in a campaign party of that icon with its objective armed (as startLevel does).
func objArm(t *testing.T, g *Game, icon string) {
	t.Helper()
	g.loadLevel(campaignIdx(icon))
	g.mode = ModePlay
	g.toasts = nil
	g.objBegin()
	g.lh.closed = true
	if g.obj == nil {
		t.Fatalf("%s: no objective armed", icon)
	}
}

// v1.5.0: one toast when the objective is met, never twice; nothing written into the save.
func TestMedalToastOncePerTier(t *testing.T) {
	g := medalGame(t)
	objArm(t, g, "house")
	before := len(g.progress.Medals)
	g.objBump(objHid, 2)
	g.objTick()
	if len(g.toasts) != 0 {
		t.Fatalf("toast before the objective: %v", medalToasts(g))
	}
	g.objBump(objHid, 1)
	g.objTick()
	g.objTick()
	g.objBump(objHid, 3)
	g.objTick()
	if got := medalToasts(g); !eqInts(got, []int{medalGold}) || g.toasts[0].objFail {
		t.Fatalf("after the objective (several ticks): %v", got)
	}
	if len(g.progress.Medals) != before || g.run.medal != medalNone || g.run.medalNew {
		t.Fatalf("the toast touched the save / the medal of the party: %v %+v", g.progress.Medals, g.run)
	}
	// a new party (the same one retried) announces again
	objArm(t, g, "house")
	g.objBump(objHid, 5)
	g.objTick()
	if got := medalToasts(g); !eqInts(got, []int{medalGold}) {
		t.Fatalf("new party: %v", got)
	}
}

// The objective toast waits behind a trophy toast already queued (never on top of it).
func TestMedalToastQueueAfterTrophy(t *testing.T) {
	g := medalGame(t)
	objArm(t, g, "house")
	g.toasts = []trophyToast{{name: "Primera sangre", reward: "Gorro de novato"}}
	g.objBump(objHid, 5)
	g.objTick()
	if got := medalToasts(g); !eqInts(got, []int{0, medalGold}) {
		t.Fatalf("queue %v, want trophy then the objective", got)
	}
	g.updateToasts(toastLife + 0.1)
	if got := medalToasts(g); !eqInts(got, []int{medalGold}) {
		t.Fatalf("after the trophy toast: %v", got)
	}
}

// Only the parties that give a medal arm an objective (so no toast anywhere else).
func TestMedalToastOnlyWhereMedals(t *testing.T) {
	g := medalGame(t)
	try := func(name string, set func(), want int) {
		t.Helper()
		g.loadLevel(campaignIdx("house"))
		g.toasts, g.mode = nil, ModePlay
		set()
		g.objBegin()
		g.objBump(objHid, 5)
		g.objTick()
		if len(g.toasts) != want {
			t.Errorf("%s: %d toasts, want %d", name, len(g.toasts), want)
		}
		g.challenge, g.stealth, g.fromEditor, g.mode = false, false, false, ModePlay
	}
	try("normal party, frozen progress", func() { progressFrozen = true }, 1)
	try("RETO", func() { g.challenge = true }, 0)
	try("stealth", func() { g.stealth = true }, 0)
	try("editor", func() { g.fromEditor = true }, 0)
	try("random", func() { g.levelIdx = campaignN }, 0)
	try("island", func() { g.levelIdx = specialJurassic }, 0)
}

// Two players: the counters of both add up; a "never" objective fails if either player breaks it.
func TestMedalToastTwoPlayer(t *testing.T) {
	g := hudPlay(t, true)
	snapshotGlobals(t)
	progressFrozen = true
	t.Cleanup(func() { g.toasts, g.run, g.obj = nil, runStats{}, nil; g.loadLevel(0) })
	if !g.is2P() {
		t.Fatal("no 2P party")
	}
	objArm(t, g, "eiffel")
	g.run.cleanKills = [2]int{3, 1}
	g.objTick()
	if len(g.toasts) != 0 {
		t.Fatalf("4 of 5: %v", medalToasts(g))
	}
	g.run.cleanKills[1]++
	g.objTick()
	if got := medalToasts(g); !eqInts(got, []int{medalGold}) {
		t.Fatalf("2P 5 clean kills: %v", got)
	}
	objArm(t, g, "hockey")
	g.run.kills[1][kcTrap] = 1 // J2 used a trap
	g.objTick()
	if g.obj.state != rsFailed || len(g.toasts) != 1 || !g.toasts[0].objFail {
		t.Fatalf("2P trap by J2: state %d toasts %+v", g.obj.state, g.toasts)
	}
}

// The objective toast (two lines; v1.7.0: in the message bar at the bottom, msgbar.go): inside the screen (16 px), at
// the bottom, every line inside the bar with >= 6 px, in Spanish and English, met and failed, for every objective.
func TestMedalToastLayout(t *testing.T) {
	oldCornerHUD(t)
	snapshotLang(t)
	for _, two := range []bool{false, true} {
		g := hudPlay(t, two)
		img := ebiten.NewImage(screenW, screenH)
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for _, o := range levelObjectives {
				objArm(t, g, o.key)
				for _, fail := range []bool{false, true} {
					tt := trophyToast{medal: medalGold, objFail: fail, t: 1, lvl: g.lvl}
					g.toasts = []trophyToast{tt}
					barPlayersAway(t, g) // nobody under the bar
					g.drawHUDPanel(img)
					textRec = &textRecorder{}
					g.drawMsgBar(img)
					rec := textRec
					textRec = nil
					px, py, w, h := g.bar.rect[0], g.bar.rect[1], g.bar.rect[2], g.bar.rect[3]
					if !g.bar.drawn || px < 16 || px+w > screenW-16 || py < screenH/2 || py+h > screenH-16 {
						t.Fatalf("the card is not in the bar at the bottom inside the margins: %v", g.bar.rect)
					}
					if len(rec.texts) != 2 {
						t.Fatalf("%s %s: %d lines", lang, o.key, len(rec.texts))
					}
					for _, tx := range rec.texts {
						if tx.x < px+6 || tx.x+tx.w > px+w-6 || tx.y < py+6 || tx.y+g.barTextH() > py+h-6+1 {
							t.Errorf("%s %s fail=%v: %q (%v,%v %vx%v) not 6 px inside the bar", lang, o.key, fail, tx.s, tx.x, tx.y, tx.w, tx.h)
						}
						if tx.x != float64(int(tx.x)) || tx.y != float64(int(tx.y)) {
							t.Errorf("%q at a fractional position", tx.s)
						}
						if lang == "en" && (tx.s == "¡OBJETIVO CUMPLIDO!" || tx.s == o.goal[0]) {
							t.Errorf("Spanish in English: %q", tx.s)
						}
					}
				}
			}
		}
		img.Deallocate()
		g.toasts, g.obj = nil, nil
		g.loadLevel(0)
	}
}
