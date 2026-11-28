package game

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// v1.9.1 (the user): in every scene that puts him to bed once the parties are over (the sheep, the scene at home; normal and
// secret ending; 1 and 2 players) the window shows the guests DEAD (no dance, no music notes) whatever the save, and the
// budgie is in the room: it flies (a moment of flight) and ends asleep in its cage.
func TestEndingBedScenesDeadWindowAndBudgie(t *testing.T) {
	snapshotGlobals(t)
	type sc struct {
		name   string
		stage  int
		secret bool
	}
	scenes := []sc{{"cama final normal", endBed, false}, {"cama final secreto", endBed, true}, {"casa (secreto)", endHome, true}}
	for _, two := range []bool{false, true} {
		for _, c := range scenes {
			g := layerGame(t, two)
			g.progress.MenuTier = tierNormal // even with a save that has not finished the story
			e := &endState{stage: c.stage, trueEnd: c.secret, two: two, total: 40}
			g.end = e
			dst := ebiten.NewImage(screenW, screenH)
			end := endLenFor(c.stage, c.secret)
			flew, deadSeen := false, 0
			for tt := 0.0; tt < end-0.5; tt += 1.0 / 30 {
				e.t, e.total = tt, 40+tt
				before := bodyDeadDrawn
				if c.stage == endHome {
					g.drawHome(dst, e)
				} else {
					g.drawBedEnd(dst, e)
				}
				if bodyDeadDrawn > before {
					deadSeen++
				} else {
					t.Fatalf("%s 2P=%v t=%.1f: the window does not show dead guests", c.name, two, tt)
				}
				if bedBud.st == bFly {
					flew = true
				}
			}
			dst.Deallocate()
			if !flew {
				t.Errorf("%s 2P=%v: the budgie never flies", c.name, two)
			}
			if bedBud.st != bSleep {
				t.Errorf("%s 2P=%v: the budgie ends %s, not asleep in its cage", c.name, two, budStateNames[bedBud.st])
			}
			if bedSceneDead || bedSceneBird {
				t.Errorf("%s: the switches of the scene leak out", c.name)
			}
		}
	}
	if strings.Contains(homeCaption(6), "de siempre") {
		t.Errorf("the caption of the home scene still says the party goes on: %q", homeCaption(6))
	}
}

// the room of the menu keeps its rules: no cage and no dead guests in the bedroom of a scene that is not an ending
func TestSceneSwitchesOffByDefault(t *testing.T) {
	if bedSceneDead || bedSceneBird {
		t.Fatal("the scene switches are on outside a scene")
	}
}
