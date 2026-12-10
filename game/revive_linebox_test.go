package game

import "testing"

// v1.9.208: the ambulance row of the 2P HUD sits in a dark box (it got lost over the map); the box is
// centred around its text, is clear of the next block and of the screen edge, in Spanish and in English.
func TestReviveHudLineHasBox(t *testing.T) {
	snapshotLang(t)
	for _, lg := range []string{"es", "en"} {
		setLang(t, lg)
		g := reviveGame()
		_, ry, jail := g.hudSide()
		line := g.reviveHudLine()
		b := g.reviveLineBox(line, ry)
		if b.W < g.textW(line, 1)+2*reviveLinePadX-1 {
			t.Errorf("%s: box %.0f px too narrow for %q", lg, b.W, line)
		}
		if b.X < 16 || b.X+b.W > screenW-16 {
			t.Errorf("%s: box out of the 16 px margin: %+v", lg, b)
		}
		if b.Y+b.H+2 > jail {
			t.Errorf("%s: box bottom %.0f touches the next block at %.0f", lg, b.Y+b.H, jail)
		}
		if b.H != float64(int(b.H)) || b.W != float64(int(b.W)) || b.Y != float64(int(b.Y)) {
			t.Errorf("%s: box not on whole pixels: %+v", lg, b)
		}
	}
}
