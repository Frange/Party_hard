package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func tauntGame(t *testing.T, two bool) *Game {
	g := helpGame(t, two)
	snapshotLang(t)
	g.fromEditor = false
	g.progress.Stats = map[string]int{}
	g.taunt = tauntState{}
	oldRand, oldSkip, oldStart := tauntRand, tauntSkipFn, testStartLevel
	t.Cleanup(func() {
		tauntRand, tauntSkipFn, testStartLevel = oldRand, oldSkip, oldStart
		g.taunt = tauntState{}
		g.progress.Stats = map[string]int{}
	})
	return g
}

func killOnce(g *Game, why string) {
	g.p.dead, g.p.hidden = false, false
	if g.p2 != nil {
		g.p2.dead = false
	}
	g.die(why)
}

func TestTauntCauseIsRecorded(t *testing.T) {
	cases := map[string]int{
		"¡La policía te ha atrapado!":                      causePolice,
		"¡La policía te ha disparado!":                     causePolice,
		"Los guardias de seguridad te han dado una paliza": causePolice,
		"Un zombi te ha mordido":                           causeZombie,
		"Te ha atropellado un coche":                       causeRunover,
		"Te ha arrollado el tren":                          causeRunover,
		"Te ha explotado una tarta en la cara":             causeTrap,
		"Te ha caído un piano encima":                      causeTrap,
		"Has saltado por los aires con tu propia trampa":   causeTrap,
		"Un asesino te ha dado caza":                       causeKiller,
		"El Exterminador te ha disparado":                  causeKiller,
		"Un toro te ha embestido":                          causeAnimal,
		"Te ha comido el T-Rex":                            causeAnimal,
		"Te ha arrollado una manada de caballos":           causeAnimal,
		"Te has achicharrado":                              causeFire,
		"Satán te ha enviado al más allá":                  causeOther,
		"":                                                 causeOther,
	}
	for why, want := range cases {
		if got := tauntCauseOf(why); got != want {
			t.Errorf("tauntCauseOf(%q)=%d want %d", why, got, want)
		}
	}
	g := tauntGame(t, false)
	killOnce(g, "Un zombi te ha mordido")
	if g.taunt.cause != causeZombie || g.p.deathWhy != "Un zombi te ha mordido" {
		t.Fatalf("die() did not record the cause: %d", g.taunt.cause)
	}
	killOnce(g, "¡La policía te ha atrapado!")
	if g.taunt.cause != causePolice {
		t.Fatalf("the last cause is not kept: %d", g.taunt.cause)
	}
}

// every 3rd death owes a taunt, 1 and 2 do not; the counter is Stats["deaths_total"]
func TestTauntEveryThirdDeath(t *testing.T) {
	g := tauntGame(t, false)
	for i := 1; i <= 9; i++ {
		killOnce(g, "Un zombi te ha mordido")
		if g.progress.Stats["deaths_total"] != i {
			t.Fatalf("deaths_total=%d after %d", g.progress.Stats["deaths_total"], i)
		}
		if want := i%3 == 0; g.taunt.pending != want {
			t.Fatalf("death %d: pending=%v want %v", i, g.taunt.pending, want)
		}
		g.taunt.pending = false
	}
}

func TestTauntNotAfterOneOrTwoDeathsOnRetry(t *testing.T) {
	g := tauntGame(t, false)
	started := 0
	testStartLevel = func(*Game, int) { started++ }
	for i := 1; i <= 2; i++ {
		killOnce(g, "x")
		g.mode = ModeLose
		g.endAt = g.time - 2
		if g.taunt.active {
			t.Fatal("taunt active too early")
		}
		g.mode = ModeLose
		if g.tauntRetry(func() {}) {
			t.Fatalf("death %d: a taunt started", i)
		}
	}
}

// the 3rd death: retrying shows the full-screen taunt first (it holds the game), then the party starts again
func TestTauntShowsThenRestarts(t *testing.T) {
	g := tauntGame(t, false)
	started := 0
	testStartLevel = func(*Game, int) { started++ }
	skip := false
	tauntSkipFn = func() bool { return skip }
	for i := 0; i < 3; i++ {
		killOnce(g, "Un zombi te ha mordido")
	}
	if !g.taunt.pending {
		t.Fatal("no taunt owed after 3 deaths")
	}
	g.mode = ModeLose
	g.endAt = g.time - 2
	idleFrames(g, 1)
	g.tauntRetry(func() { g.startLevel(g.levelIdx) })
	if !g.taunt.active || started != 0 {
		t.Fatalf("active=%v started=%d", g.taunt.active, started)
	}
	if g.taunt.dur < tauntMinT || g.taunt.dur > tauntMaxT {
		t.Fatalf("duration %v out of 3.5..5", g.taunt.dur)
	}
	idleFrames(g, int(tauntSkipAfter*60)-10) // a key is ignored before 1.5 s
	skip = true
	idleFrames(g, 3)
	if !g.taunt.active || started != 0 {
		t.Fatal("a key skipped it before 1.5 s")
	}
	idleFrames(g, 20)
	if g.taunt.active || started != 1 {
		t.Fatalf("a key after 1.5 s did not skip it: active=%v started=%d", g.taunt.active, started)
	}
	// without any key it ends by itself in the time of the phrase
	skip = false
	g.taunt.pending = true
	g.tauntRetry(func() { started++ })
	idleFrames(g, int(g.taunt.dur*60)+5)
	if g.taunt.active || started != 2 {
		t.Fatalf("it did not end by itself: active=%v started=%d", g.taunt.active, started)
	}
}

func idleFrames(g *Game, n int) {
	for i := 0; i < n; i++ {
		if err := g.Update(); err != nil {
			panic(err)
		}
	}
}

// two players: a death of either one counts, and the 2P wording is used
func TestTauntTwoPlayers(t *testing.T) {
	g := tauntGame(t, true)
	if g.p2 == nil {
		t.Fatal("no player 2")
	}
	killOnce(g, "x")
	g.withPlayer(g.p2, func() { g.p2.dead = false; g.die("y") })
	g.withPlayer(g.p2, func() { g.p2.dead = false; g.die("z") })
	if g.progress.Stats["deaths_total"] != 3 || !g.taunt.pending {
		t.Fatalf("2P: total %d pending %v", g.progress.Stats["deaths_total"], g.taunt.pending)
	}
	if g.tauntDeathsHere() != 3 {
		t.Fatalf("2P pause counter %d", g.tauntDeathsHere())
	}
	if a, b := tauntResolve("Si {quieres|queréis} {tu|vuestro} {n}", false, 7), tauntResolve("Si {quieres|queréis} {tu|vuestro} {n}", true, 7); a != "Si quieres tu 7" || b != "Si queréis vuestro 7" {
		t.Fatalf("1J/2J: %q / %q", a, b)
	}
}

// no phrase repeats until the pool it draws from is used up
func TestTauntNoRepeatUntilExhausted(t *testing.T) {
	g := tauntGame(t, false)
	seq := 0.0
	tauntRand = func() float64 { seq += 0.37; seq -= float64(int(seq)); return seq }
	pool := 0
	for _, l := range tauntLines {
		if l.cause == causeOther || l.cause == causeZombie {
			pool++
		}
	}
	seen := map[int]bool{}
	for i := 0; i < pool; i++ {
		k := g.tauntPick(causeZombie)
		if seen[k] {
			t.Fatalf("phrase %d repeated after %d of %d", k, i, pool)
		}
		seen[k] = true
	}
	last := g.taunt.last
	if k := g.tauntPick(causeZombie); k == last { // the pool restarted: not the same one twice in a row
		t.Fatal("the same phrase twice in a row after the restart")
	}
}

// with specific phrases for the cause: ~60 % use one of them; without: only generic ones
func TestTauntCauseChance(t *testing.T) {
	g := tauntGame(t, false)
	spec, n := 0, 3000
	for i := 0; i < n; i++ {
		g.taunt.used = nil
		if tauntLines[g.tauntPick(causePolice)].cause == causePolice {
			spec++
		}
	}
	if r := float64(spec) / float64(n); r < 0.5 || r > 0.7 {
		t.Fatalf("specific ratio %.2f (want about 0.6)", r)
	}
	for i := 0; i < 200; i++ {
		g.taunt.used = nil
		if c := tauntLines[g.tauntPick(causeOther)].cause; c != causeOther {
			t.Fatalf("cause other got a phrase of cause %d", c)
		}
	}
	for c := causePolice; c < causeN; c++ {
		has := false
		for _, l := range tauntLines {
			has = has || l.cause == c
		}
		if !has {
			t.Errorf("cause %d has no phrase", c)
		}
	}
	gen := 0
	for _, l := range tauntLines {
		if l.cause == causeOther {
			gen++
		}
	}
	if gen < 17+14 {
		t.Errorf("only %d generic phrases (17 of the owner + 14 new)", gen)
	}
}

// the owner's phrases keep their one-letter brand changes and the "super fácil" one ends as a joke
func TestTauntTextsPolicy(t *testing.T) {
	all := ""
	for _, l := range tauntLines {
		all += l.es + "\n" + l.en + "\n"
		if strings.Count(l.es, "{") != strings.Count(l.es, "}") || strings.Count(l.en, "{") != strings.Count(l.en, "}") {
			t.Errorf("unbalanced braces: %q / %q", l.es, l.en)
		}
		if l.es == "" || l.en == "" {
			t.Errorf("a phrase without one language: %+v", l)
		}
	}
	for _, bad := range []string{"Patrulla Canina", "Paw Patrol", "GTA", "Tetris", "Fortnite"} {
		if strings.Contains(all, bad) {
			t.Errorf("real brand %q", bad)
		}
	}
	for _, want := range []string{"Fornite", "Insert coint to continue...", "mentira, no existe"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// every phrase (ES and EN, 1 and 2 players, a big number) fits the big bubble in <= 5 lines with no cut text; quit lines in <= 2
func TestTauntPhrasesFitTheBubble(t *testing.T) {
	snapshotLang(t)
	g := tauntGame(t, false)
	fr, ok := g.tauntSprite(false)
	if !ok {
		t.Fatal("no Murrey sprite")
	}
	bd := fr.img.Bounds()
	w, h := float64(bd.Dx()), float64(bd.Dy())
	_, _, _, _, _, _, _, tw := tauntLayout(w, h, 1)
	for _, lang := range []string{"es", "en"} {
		uiLang = lang
		for i := range tauntLines {
			for _, two := range []bool{false, true} {
				s := tauntShow(i, two, 1234)
				if strings.Contains(s, "{") || strings.Contains(s, "}") {
					t.Fatalf("[%s] not resolved: %q", lang, s)
				}
				ls := g.tauntWrap(s, tw)
				if len(ls) > tauntMaxLines {
					t.Errorf("[%s] %d lines: %q", lang, len(ls), s)
				}
				if strings.Join(ls, " ") != s {
					t.Errorf("[%s] the wrap cut the text: %q -> %q", lang, s, ls)
				}
				for _, l := range ls {
					if g.textW(l, tauntTextScale) > tw {
						t.Errorf("[%s] line wider than the bubble: %q", lang, l)
					}
				}
				sc, mx, my, bx, by2, bw, bh, _ := tauntLayout(w, h, len(ls))
				if mx < 16 || my+h*sc > screenH-16 || bx+bw+2 > screenW-16 || by2 < 16 || by2+bh+finBubTail > screenH-16 {
					t.Errorf("[%s] margins: mur %v,%v sc %v bubble %v,%v %vx%v (%d lines)", lang, mx, my, sc, bx, by2, bw, bh, len(ls))
				}
				if d := tauntDuration(s); d < tauntMinT || d > tauntMaxT {
					t.Errorf("duration %v", d)
				}
			}
		}
		for i := range tauntQuitLines {
			s := tauntQuitText(i)
			ls := wrapBubble(s, 300, func(x string) float64 { return g.textW(x, finBubScale) }, 3)
			if len(ls) > 2 {
				t.Errorf("[%s] quit line in %d lines: %q", lang, len(ls), s)
			}
		}
	}
	if len(tauntQuitLines) < 8 {
		t.Fatalf("only %d abandon lines", len(tauntQuitLines))
	}
}

// the pause window counts the deaths of this party and draws the line inside its panel, clear of the rows
func TestTauntPauseCounter(t *testing.T) {
	for _, two := range []bool{false, true} {
		g, f := pauseGame(t, two)
		g.taunt = tauntState{}
		t.Cleanup(func() { g.taunt = tauntState{}; g.progress.Stats = map[string]int{} })
		snapshotLang(t)
		g.progress.Stats = map[string]int{}
		killOnce(g, "x")
		killOnce(g, "y")
		_ = f
		if g.tauntDeathsHere() != 2 {
			t.Fatalf("two=%v: deaths here %d", two, g.tauntDeathsHere())
		}
		g.mode = ModePlay
		g.pause.open = true
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			textRec = &textRecorder{}
			img := ebiten.NewImage(screenW, screenH)
			g.drawPause(img)
			var found *textRect
			for i, r := range textRec.texts {
				if strings.Contains(r.s, "2") && (strings.Contains(r.s, "Muertes en esta pantalla") || strings.Contains(r.s, "Deaths on this screen")) {
					found = &textRec.texts[i]
				}
			}
			textRec = nil
			if found == nil {
				t.Fatalf("two=%v %s: no counter line drawn", two, lang)
			}
			if found.x < pausePanX+16 || found.x+found.w > pausePanX+pausePanW-16 || found.y+found.h > pausePanY+pausePanH-12 ||
				found.y < pauseRowY0+2*pauseRowDY+pauseRowH+8 {
				t.Errorf("two=%v %s: counter at %v,%v %vx%v is not clear inside the panel", two, lang, found.x, found.y, found.w, found.h)
			}
		}
		g.pause = pauseState{}
	}
}

// leaving a party with Esc (the pause row) makes Murrey laugh: a short bubble that does not block anything
func TestTauntQuitLaugh(t *testing.T) {
	g, f := pauseGame(t, false)
	g.taunt = tauntState{}
	t.Cleanup(func() { g.taunt = tauntState{} }) // the shared audit game must not keep the laugh
	idle(g, 2)
	f.press(g, pauseInput{toggle: true})
	g.pause.sel = pauseRowQuit
	g.pauseChoose(pauseRowQuit)
	if g.taunt.quitT <= 0 || g.taunt.quitT > 2.5 || g.mode != ModeLevelSelect {
		t.Fatalf("quitT=%v mode=%d", g.taunt.quitT, g.mode)
	}
	if g.taunt.active {
		t.Fatal("the abandon laugh must not be the full-screen one")
	}
	idle(g, 1)
	if g.updateTaunt() {
		t.Fatal("the laugh blocks the game")
	}
	img := ebiten.NewImage(screenW, screenH)
	g.drawTaunt(img)
	idle(g, int(tauntQuitT*60)+5)
	if g.taunt.quitT > 0 {
		t.Fatal("the laugh does not end")
	}
	seen := map[int]bool{}
	for i := 0; i < 40; i++ {
		g.tauntQuit()
		seen[g.taunt.quitLine] = true
	}
	if len(seen) < 8 {
		t.Fatalf("only %d different lines came out", len(seen))
	}
}
