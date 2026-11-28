package game

import (
	"image"
	"image/color"
	"testing"
)

// The map is new in every load of the party and the same with -mazeseed N.
func TestMazeFreshEveryLoadAndSeedReproducible(t *testing.T) {
	g := supGame(t, false)
	old := *mazeSeedF
	t.Cleanup(func() { *mazeSeedF = old })
	*mazeSeedF = 0
	seen := map[uint64]bool{}
	for i := 0; i < 6; i++ {
		g.loadLevel(mazeIdx)
		if !g.mazeOn() {
			t.Fatal("no maze")
		}
		seen[mazeHash(g.lvl.Def.maze)] = true
	}
	if len(seen) < 6 {
		t.Errorf("only %d different mazes in 6 loads", len(seen))
	}
	*mazeSeedF = 4242
	g.loadLevel(mazeIdx)
	h1 := mazeHash(g.lvl.Def.maze)
	g.loadLevel(mazeIdx)
	if h2 := mazeHash(g.lvl.Def.maze); h1 != h2 {
		t.Error("-mazeseed 4242 gave two different mazes")
	}
}

// The objective card: it shows on entering from the menu, holds the game, is skipped by the action key (after a first
// moment), and does not show when retrying.
func TestMazeObjectiveCard(t *testing.T) {
	snapshotLang(t)
	g := supGame(t, false)
	old := *mazeSeedF
	t.Cleanup(func() { *mazeSeedF = old })
	*mazeSeedF = 12
	g.mode = ModeMenu
	g.levelIdx = 0
	g.startLevel(mazeIdx)
	if !g.mazeOn() || g.maze.introT <= 0 {
		t.Fatal("no objective card on entering from the menu")
	}
	pos := g.p.pos
	tm := g.time
	for i := 0; i < 60; i++ {
		g.updatePlay(1.0 / 60)
	}
	if g.time != tm || g.p.pos != pos || g.maze.t != 0 {
		t.Errorf("the game moved under the card (time %v->%v)", tm, g.time)
	}
	// the key right at the start does nothing, later it skips
	navFake = map[Action]bool{actInteract: true}
	g.updatePlay(1.0 / 60)
	navFake = nil
	for i := 0; i < 20 && g.maze.introT > 0; i++ {
		navFake = map[Action]bool{actInteract: true}
		g.updatePlay(1.0 / 60)
		navFake = nil
		g.updatePlay(1.0 / 60)
	}
	if g.maze.introT > 0 {
		t.Error("the action key does not skip the card")
	}
	g.updatePlay(1.0 / 60)
	if g.time <= tm {
		t.Error("the game did not start after the card")
	}
	// it ends by itself too
	g.mode = ModeMenu
	g.levelIdx = 0
	g.startLevel(mazeIdx)
	for i := 0; i < int(mazeIntroSecs*60)+5; i++ {
		g.updatePlay(1.0 / 60)
	}
	if g.maze.introT > 0 {
		t.Error("the card never ended")
	}
	// retry after dying / R: no card
	g.mode = ModeLose
	g.startLevel(mazeIdx)
	if g.maze.introT > 0 {
		t.Error("the card showed again on a retry after dying")
	}
	g.mode = ModePlay
	g.startLevel(mazeIdx)
	if g.maze.introT > 0 {
		t.Error("the card showed again on R")
	}
	// the text fits the screen with margins, in both languages
	for _, lang := range []string{"es", "en"} {
		gameLang, uiLang = lang, lang
		r, _, _ := g.mazeIntroRect()
		if r.X < 16 || r.X+r.W > screenW-16 || r.Y < 16 || r.Y+r.H > screenH-16 {
			t.Errorf("%s: the card %v is too near the edge", lang, r)
		}
	}
}

// The picture of the maze in the list is blurred hard: no sharp edges left, the average colour kept.
func TestMazeThumbIsBlurred(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	var sr, sg, sb float64
	for y := 0; y < thumbH; y++ {
		for x := 0; x < thumbW; x++ {
			c := color.RGBA{0x2c, 0x6a, 0x2a, 255}
			if (x/5+y/5)%2 == 0 {
				c = color.RGBA{0xb8, 0x91, 0x5f, 255}
			}
			src.SetRGBA(x, y, c)
			sr, sg, sb = sr+float64(c.R), sg+float64(c.G), sb+float64(c.B)
		}
	}
	out := thumbBlurHeavy(src)
	maxStep := 0
	var or, og, ob float64
	for y := 0; y < thumbH; y++ {
		for x := 0; x < thumbW; x++ {
			c := out.RGBAAt(x, y)
			or, og, ob = or+float64(c.R), og+float64(c.G), ob+float64(c.B)
			if x > 0 {
				d := int(c.R) - int(out.RGBAAt(x-1, y).R)
				if d < 0 {
					d = -d
				}
				if d > maxStep {
					maxStep = d
				}
			}
		}
	}
	if maxStep > 6 {
		t.Errorf("the blurred picture still has an edge of %d levels between neighbours", maxStep)
	}
	n := float64(thumbW * thumbH)
	if abs64(or-sr)/n > 3 || abs64(og-sg)/n > 3 || abs64(ob-sb)/n > 3 {
		t.Error("the blur changed the average colour")
	}
}
