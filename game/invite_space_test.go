package game

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The cabin of the station (invite_space.go): at every phase and moment of the arrival, the wait and the opening, in both
// languages and for one and two players, every text stays inside the screen with margin and no two texts touch.
func TestInviteSpaceTextsClear(t *testing.T) {
	g := layerGame(t, false)
	ul, ptwo, pdbg := uiLang, twoPlayerMode, dbgTwoPlayers
	t.Cleanup(func() { uiLang, textRec, twoPlayerMode, dbgTwoPlayers = ul, nil, ptwo, pdbg })
	g.sceneReplay = true
	drawn := 0
	for _, two := range []bool{false, true} {
		twoPlayerMode, dbgTwoPlayers = two, two
		for _, lang := range []string{"es", "en"} {
			uiLang = lang
			for _, c := range []struct {
				phase int
				t     float64
			}{{invArrive, 0.2}, {invArrive, 0.7}, {invArrive, 2.5}, {invArrive, 4.6}, {invWait, 1}, {invWait, 6}, {invOpen, 0.3}, {invOpen, 1.0}, {invOpen, 1.7}, {invOpen, 2.4}, {invOpen, 3.3}, {invOpen, 4.5}} {
				e := &endState{stage: endInvite, total: 30 + c.t}
				e.x.inv = inviteState{phase: c.phase, t: c.t, fly: c.t + float64(c.phase)*invArriveLen, openFly: 3}
				g.end = e
				textRec = &textRecorder{}
				img := ebiten.NewImage(screenW, screenH)
				g.drawInvite(img, e)
				rec := textRec
				textRec = nil
				img.Deallocate()
				for i, a := range rec.texts {
					drawn++
					if a.x < 16 || a.x+a.w > screenW-16 || a.y < 8 || a.y+a.h > screenH-8 {
						t.Errorf("2P=%v %s phase %d t=%.1f: %q leaves the margin of the screen (%.0f,%.0f %.0fx%.0f)", two, lang, c.phase, c.t, a.s, a.x, a.y, a.w, a.h)
					}
					for _, b := range rec.texts[i+1:] {
						if a.x < b.x+b.w+4 && b.x < a.x+a.w+4 && a.y < b.y+b.h+4 && b.y < a.y+a.h+4 {
							t.Errorf("2P=%v %s phase %d t=%.1f: %q and %q touch", two, lang, c.phase, c.t, a.s, b.s)
						}
					}
				}
			}
		}
	}
	if drawn < 20 {
		t.Fatalf("only %d texts were drawn", drawn)
	}
}

// the flight of the envelope never leaves the cabin and it really bounces off the walls
func TestInviteEnvelopeFloatsInsideTheCabin(t *testing.T) {
	var minX, maxX, minY, maxY = 1e9, -1e9, 1e9, -1e9
	for f := 0.0; f < 120; f += 1.0 / 30 {
		x, y, _ := invFloatPos(f)
		minX, maxX, minY, maxY = min(minX, x), max(maxX, x), min(minY, y), max(maxY, y)
	}
	if minX < invRoomX0-1e-9 || maxX > invRoomX1+1e-9 || minY < invRoomY0-1e-9 || maxY > invRoomY1+1e-9 {
		t.Fatalf("it leaves the cabin: x %.0f..%.0f y %.0f..%.0f", minX, maxX, minY, maxY)
	}
	if maxX-minX < 0.95*(invRoomX1-invRoomX0) || maxY-minY < 0.95*(invRoomY1-invRoomY0) {
		t.Errorf("it does not reach the walls: x %.0f..%.0f y %.0f..%.0f", minX, maxX, minY, maxY)
	}
}

// The cabin is a station: the drawing code of the invitation never names household or office furniture (v1.9.1: the user
// wants only space-station things in it). "cargo" crates, tanks, pipes, hatches and consoles are fine.
func TestInviteCabinHasNoHouseholdObjects(t *testing.T) {
	banned := regexp.MustCompile(`(?i)\b(armario|closet|wardrobe|locker|lockers|shelf|shelves|bookcase|curtain|curtains|plant|plants|flower|bed|beds|desk|desks|sofa|couch|picture frame|framed picture|painting|cuadro|cortina|estanteria|taquilla|mesa|silla|chair|table|stage|tarima|lamp|fridge|carpet|rug)\b`)
	for _, f := range []string{"invite.go", "invite_space.go", "invite2p.go"} {
		b, err := readSrcOrDie(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := banned.FindString(line); m != "" {
				t.Errorf("%s:%d names a household object %q: %s", f, i+1, m, strings.TrimSpace(line))
			}
		}
	}
}
