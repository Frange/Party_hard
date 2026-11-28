package game

import (
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- v1.9.2: clouds inside the window, the budgie in the intro and over the case, the bookcase on the floor ----------

// The sky of the window (the drifting clouds, the birds, the gags behind the glass) is clipped to the glass: the rectangle it
// is drawn into is exactly the glass, so a cloud never shows in front of the picture, the curtain or the wall.
func TestBedCloudsStayInsideTheWindow(t *testing.T) {
	g := animGame(t)
	snapshotGlobals(t)
	scr := ebiten.NewImage(screenW, screenH)
	for _, tier := range []int{tierNormal, tierBronze, tierSilver, tierGold} {
		g.dbg.tier = tier + 1
		for _, tm := range []float64{0, 5, 40} {
			g.time = tm
			bedSkyClip = image.Rectangle{}
			g.drawBedroom(scr)
			want := image.Rect(354, 36, 354+328, 36+162)
			if bedSkyClip != want {
				t.Fatalf("tier %d: the sky is drawn into %v, it must be clipped to the glass %v", tier, bedSkyClip, want)
			}
		}
	}
	g.dbg.tier = 0
}

// The intro uses the new room (the budgie included) from its very first frame.
func TestIntroUsesTheNewRoomWithTheBudgie(t *testing.T) {
	g := animGame(t)
	snapshotGlobals(t)
	for _, two := range []bool{false, true} {
		old := dbgTwoPlayers
		dbgTwoPlayers = two
		g.startIntro()
		g.mode = ModeIntro
		if !g.bedRich() {
			t.Fatalf("two=%v: the intro is not drawn with the new room", two)
		}
		scr := ebiten.NewImage(screenW, screenH)
		bedBud = budgie{}
		g.intro.t = 0.4
		g.introRoom(scr, g.intro)
		if !bedBud.init || bedBud.last != 0.4 {
			t.Fatalf("two=%v: the budgie is not in the first scene of the intro (init=%v last=%v)", two, bedBud.init, bedBud.last)
		}
		if g.bedTier() != tierNormal {
			t.Fatal("the intro must stay in the normal tier (the neighbours alive)")
		}
		g.intro, g.mode = nil, ModeMenu
		dbgTwoPlayers = old
	}
}

// The budgie is painted after the trophy case of the menu (never behind a frame) and the room leaves it to the menu.
func TestBudgieIsDrawnOverTheCase(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(testSrcDir(), "draw.go"))
	if err != nil {
		t.Skip(err)
	}
	s := string(b)
	c, l := strings.Index(s, "g.drawMenuCase(dst, tier, twoPlayerMode"), strings.Index(s, "g.drawBudgieLate(dst)")
	if c < 0 || l < c {
		t.Fatal("the budgie must be drawn after the trophy case in the menu")
	}
	g := animGame(t)
	snapshotGlobals(t)
	scr := ebiten.NewImage(screenW, screenH)
	bedBud = budgie{}
	g.time = 3
	bedBudLate = true
	g.drawBedroom(scr)
	bedBudLate = false
	if bedBud.init {
		t.Fatal("with bedBudLate the room must not draw the budgie")
	}
}

// The bookcase stands on the floor (its feet below the skirting board) and keeps its distance from the shelf above it.
func TestBookcaseStandsOnTheFloor(t *testing.T) {
	b := decBookcase
	if b.y+b.h < 300 || b.y+b.h > 312 {
		t.Fatalf("the bookcase floats: its feet are at y=%v (the floor starts at 300)", b.y+b.h)
	}
	if b.y < decShelf.y+decShelf.h+12 {
		t.Fatalf("the bookcase is too close to the shelf above it (%v)", b.y-(decShelf.y+decShelf.h))
	}
}

// testSrcDir: the folder of the package sources, whatever the working directory of the test is.
func testSrcDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}
