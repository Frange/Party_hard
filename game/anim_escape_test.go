package game

import (
	"reflect"
	"strings"
	"testing"
)

// ---- ESC leaves every animation (v1.9.1) -------------------------------------------------------------------------

// pressOnce: one frame with the action pressed (navFake), the rest unpressed.
func pressOnce(t *testing.T, g *Game, a Action) {
	t.Helper()
	old := navFake
	navFake = map[Action]bool{a: true}
	err := g.Update()
	navFake = old
	if err != nil {
		t.Fatal(err)
	}
}

// animGame: a game that can run every animation (the party of hell loaded, sound muted, progress frozen, in memory only).
func animGame(t *testing.T) *Game {
	t.Helper()
	g := hellGame(t)
	g.snd = newSounds(true) // the menu music asks for tracks: a real (muted) Sounds, not the bare one of hellGame
	oNav, oBack, oHook := navFake, backInject, testStartLevel
	t.Cleanup(func() {
		navFake, backInject, testStartLevel = oNav, oBack, oHook
		g.mode, g.end, g.intro, g.inter, g.hfall, g.sceneReplay = ModeMenu, nil, nil, nil, nil, false
		g.blood, g.murray, g.allFx = bloodFx{}, murrayOffer{}, allTrophiesFx{}
	})
	navFake, backInject, testStartLevel = nil, false, nil
	g.blood, g.murray, g.allFx, g.sceneReplay = bloodFx{}, murrayOffer{}, allTrophiesFx{}, false // what other tests left behind
	g.end, g.intro, g.inter, g.hfall, g.pause = nil, nil, nil, nil, pauseState{}
	g.introBoot = false // the intro of the program opening goes back to the title: not what is tested here
	oNo := noAssets
	noAssets = true // saveProgress is a no-op in every test of this file: the real progress.json is never written
	t.Cleanup(func() { noAssets = oNo })
	return g
}

// animWarmScene: the frames a scene runs before ESC. The interludes build their flashbacks from the screen (ReadPixels), which a test
// without a window cannot do: ESC is pressed at their very first frame (the check comes before the flashbacks are built).
func animWarmScene(i int) int {
	switch i {
	case sceneInter1, sceneInter2, sceneInter15, sceneInter3:
		return 0
	}
	return 80
}

func animWarm(a debugAnim) int {
	if a.scene >= 0 {
		return animWarmScene(a.scene)
	}
	return 80
}

func animIdle(g *Game) bool {
	return g.end == nil && g.intro == nil && g.inter == nil && g.hfall == nil && !g.blood.on && g.murray.phase == murrayIdle &&
		!g.allFx.on && !g.sceneReplay && !g.hellReplayOn()
}

// ESC takes the player out of EVERY animation of the DEBUG list at once (after a moment of it) and back to the DEBUG screen, and the
// real progress is exactly the same afterwards (DeepEqual).
func TestEscapeLeavesEveryDebugAnimation(t *testing.T) {
	snapshotGlobals(t)
	debugSnap = nil // a leftover snapshot of another test would stop debugBegin from freezing the progress
	g := animGame(t)
	progressFrozen = false
	real := cloneProgress(g.progress)
	for i, a := range debugAnimList() {
		g.mode, g.end, g.intro, g.inter, g.hfall = ModeDebug, nil, nil, nil, nil
		g.blood, g.murray, g.allFx, g.sceneReplay = bloodFx{}, murrayOffer{}, allTrophiesFx{}, false
		g.hell = nil
		g.loadLevel(0)
		g.mode = ModeDebug
		g.debugAnimRows()[i].act()
		if !progressFrozen {
			t.Fatalf("%d. %s: the progress is not frozen while the replay runs", i+1, a.es)
		}
		for f := 0; f < animWarm(a); f++ { // a bit more than a second of it (the hell ones start their party first)
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
		pressOnce(t, g, actBack)
		for f := 0; f < 20 && !(g.mode == ModeDebug && animIdle(g)); f++ {
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
		if g.mode != ModeDebug || !animIdle(g) {
			t.Errorf("%d. %s: ESC did not leave (mode %d)", i+1, a.es, g.mode)
		}
	}
	g.debugEnd()
	if !reflect.DeepEqual(g.progress, real) {
		t.Error("the progress changed after seeing and leaving every animation")
	}
}

// the same from the ESCENAS list of the main menu (every scene, ESC goes back to the list)
func TestEscapeLeavesEveryMenuScene(t *testing.T) {
	g := animGame(t)
	progressFrozen = true
	debugSnap = nil
	g.progress.Stats = map[string]int{}
	for i := 0; i < sceneCount; i++ {
		g.progress.Stats[sceneList[i].key] = 1
	}
	before := cloneProgress(g.progress)
	for i := 0; i < sceneCount; i++ {
		g.hell = nil
		g.loadLevel(0)
		g.mode = ModeScenes
		g.playScene(i, ModeScenes)
		for f := 0; f < animWarmScene(i); f++ {
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
		pressOnce(t, g, actBack)
		for f := 0; f < 20 && !(g.mode == ModeScenes && animIdle(g)); f++ {
			if err := g.Update(); err != nil {
				t.Fatal(err)
			}
		}
		if g.mode != ModeScenes || !animIdle(g) {
			t.Errorf("scene %d (%s): ESC did not go back to the list (mode %d)", i+1, sceneList[i].title, g.mode)
		}
	}
	// what a scene can give (the marks of seen, the island, hell, the prize) is the same; money and counters of the hell party that
	// plays are not part of the replay (the hell level runs in memory)
	if !reflect.DeepEqual(awardsOf(g.progress), awardsOf(before)) {
		t.Errorf("the awards changed: %v -> %v", awardsOf(before), awardsOf(g.progress))
	}
}

// the last card (Murrey and the FIN): it no longer holds the player; ESC or ENTER leave after a very short guard (0.4 s) and not before
func TestFinalCardLeavesAlmostAtOnce(t *testing.T) {
	for _, secret := range []bool{false, true} {
		for _, a := range []Action{actBack, actConfirm} {
			g := animGame(t)
			progressFrozen = true
			g.startEnding(secret)
			g.end.stage, g.end.t = endFinal, 0
			pressOnce(t, g, a) // the very first instant: ignored
			if g.end == nil {
				t.Fatalf("secret %v action %d: left in the first frame", secret, a)
			}
			for i := 0; i < 30; i++ { // 0.5 s
				if err := g.Update(); err != nil {
					t.Fatal(err)
				}
			}
			if g.end == nil {
				t.Fatalf("secret %v: it left by itself", secret)
			}
			pressOnce(t, g, a)
			if g.end != nil || g.mode != ModeMenu {
				t.Errorf("secret %v action %d: still there after 0.5 s (mode %d)", secret, a, g.mode)
			}
		}
	}
}

// Enter is the NEXT step (the stage that is on is skipped, not the whole ending), ESC the way out of everything
func TestEnterSkipsStageEscapeLeavesAll(t *testing.T) {
	g := animGame(t)
	progressFrozen = true
	g.startEnding(true)
	g.end.stage, g.end.t = endCredits, 1
	g.end.skipLock = 0
	pressOnce(t, g, actConfirm)
	if g.end == nil || g.end.stage != endStinger {
		t.Fatalf("Enter did not go to the next step (the stinger): %+v", g.end)
	}
	pressOnce(t, g, actBack)
	if g.end != nil || g.mode != ModeMenu {
		t.Errorf("ESC did not leave the whole ending: mode %d", g.mode)
	}
}

// A real ending grants the same whether it is watched to the end (Enter at every step) or left with ESC; the same for the letter and the
// flight, the interludes, the intro and the fall into hell: the progress is identical and the next screen is the same.
func TestRealFlowEscapeGrantsTheSameAsWatching(t *testing.T) {
	type flow struct {
		name  string
		start func(g *Game)
	}
	flows := []flow{
		{"final normal", func(g *Game) { g.startEndingPre(false) }},
		{"final secreto", func(g *Game) { g.startEndingPre(true) }},
		{"invitación", func(g *Game) { g.startInvitePre() }},
		{"llegada", func(g *Game) { g.startArrival() }},
		{"intro", func(g *Game) { g.startIntro() }},
		{"caída al infierno", func(g *Game) { g.startHellFall(false) }},
	}
	run := func(t *testing.T, f flow, esc bool) (Progress, int, Mode) {
		g := animGame(t)
		oNo := noAssets
		noAssets = true // saveProgress is a no-op: the real progress.json is never written
		t.Cleanup(func() { noAssets = oNo })
		progressFrozen = false
		g.progress = Progress{Unlocked: 3, Stats: map[string]int{"played": 4}}
		started := -1
		testStartLevel = func(_ *Game, i int) {
			started = i
			g.end, g.intro, g.inter, g.hfall = nil, nil, nil, nil
			g.mode = ModePlay
		}
		g.mode = ModeMenu
		f.start(g)
		if esc {
			for i := 0; i < 90; i++ {
				if err := g.Update(); err != nil {
					t.Fatal(err)
				}
			}
			pressOnce(t, g, actBack)
		} else {
			for i := 0; i < 60*60*12 && started < 0 && g.mode != ModeMenu; i++ {
				if i%25 == 0 {
					pressOnce(t, g, actConfirm)
				} else if err := g.Update(); err != nil {
					t.Fatal(err)
				}
			}
		}
		return cloneProgress(g.progress), started, g.mode
	}
	for _, f := range flows {
		a, sa, ma := run(t, f, true)
		b, sb, mb := run(t, f, false)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: ESC leaves the progress different from watching it all:\nESC:   %+v\nwatch: %+v", f.name, a, b)
		}
		if sa != sb || ma != mb {
			t.Errorf("%s: the next screen differs: ESC level %d mode %d, watching level %d mode %d", f.name, sa, ma, sb, mb)
		}
	}
}

// the end of hell, real (not a replay): ESC in the middle of the walk to the throne still gives the two skins "Satán" and leaves
func TestEscapeInHellEndStillUnlocksSkins(t *testing.T) {
	g := animGame(t)
	oNo := noAssets
	noAssets = true
	t.Cleanup(func() { noAssets = oNo })
	progressFrozen = false
	g.progress.HellSatan, g.progress.HellDone = false, false
	g.hellForceFight()
	g.hell.hp = 1
	g.hellHitSatan()
	for i := 0; i < 60*20 && g.hell.phase != hpEnd; i++ {
		g.time += 1.0 / 60
		g.updateHell(1.0 / 60)
	}
	if g.hell.phase != hpEnd {
		t.Fatalf("the final animation did not start: phase %d", g.hell.phase)
	}
	pressOnce(t, g, actBack)
	if !g.progress.HellSatan || g.mode != ModeMenu || g.hell != nil {
		t.Errorf("ESC: skins %v mode %d hell %v", g.progress.HellSatan, g.mode, g.hell != nil)
	}
	if !g.progress.HellDone { // beating Satan lists EL INFIERNO in the party selector (hell_draw.go)
		t.Error("ESC after the victory did not mark HellDone")
	}
}

// ESC closes the celebration of the last trophy (it did not take input) and does not also leave the DEBUG screen
func TestEscapeClosesTrophyCelebration(t *testing.T) {
	snapshotGlobals(t) // the DEBUG row freezes the progress and keeps a snapshot (debugSnap): give both back
	g := animGame(t)
	g.mode = ModeDebug
	g.debugAnimRows()[sceneCount+2].act()
	if !g.allFx.on {
		t.Fatal("the celebration did not start")
	}
	pressOnce(t, g, actBack)
	if g.allFx.on || g.mode != ModeDebug {
		t.Errorf("celebration on %v, mode %d", g.allFx.on, g.mode)
	}
}

// the hints on the screens say Enter = next and ESC = leave, in both languages
func TestSkipHintsMentionEscape(t *testing.T) {
	snapshotLang(t)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for name, s := range map[string]string{"twice": skipTwiceHint(), "rocket": rocketSkipHint()} {
			if !strings.Contains(s, actionHint(actBack)) {
				t.Errorf("[%s] %s hint %q does not name the ESC key", lang, name, s)
			}
		}
	}
	if trENof(": siguiente") != ": next" || trENof(": salir") == ": salir" {
		t.Error("the hint pieces have no English text")
	}
}

// the interludes (their flashbacks need a window, so ESC is pressed at once): leaving goes to the next party, the mark of seen is kept
func TestEscapeInRealInterludeGoesToNextParty(t *testing.T) {
	for _, c := range []struct {
		kind int
		key  string
	}{{interCar, "seen_interlude5"}, {interBoat, "seen_interlude10"}, {interBalloon, "seen_interlude15"}, {interRocket, "seen_interlude20"}} {
		g := animGame(t)
		oNo := noAssets
		noAssets = true
		t.Cleanup(func() { noAssets = oNo })
		progressFrozen = false
		g.progress = Progress{Unlocked: 3, Stats: map[string]int{"played": 4}}
		started := -1
		testStartLevel = func(_ *Game, i int) { started = i; g.inter = nil; g.mode = ModePlay }
		g.startInterlude(c.kind, 7)
		pressOnce(t, g, actBack)
		if started != 7 || g.progress.Stats[c.key] != 1 {
			t.Errorf("kind %d: started %d (want 7), seen mark %d", c.kind, started, g.progress.Stats[c.key])
		}
	}
}

// awardsOf: the part of the progress an animation can grant.
func awardsOf(p Progress) map[string]int {
	m := map[string]int{"unlocked": p.Unlocked, "hellUnlocked": boolI(p.HellUnlocked), "hellSatan": boolI(p.HellSatan), "hellDone": boolI(p.HellDone), "debugPrize": int(p.DebugPrize), "allFx": int(p.AllTrophiesFx)}
	for k, v := range p.Stats {
		if strings.HasPrefix(k, "seen_") || k == "jp_unlocked" {
			m[k] = v
		}
	}
	return m
}
