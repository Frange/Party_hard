package game

import "testing"

// v1.9.213: no player starts under the party card or the scoreboard, in any party of the list, with one and two
// players; and nobody who arrests or kills stands next to him.
func TestStartSpotNotCovered(t *testing.T) {
	for _, idx := range campaignSlots() {
		for _, two := range []bool{false, true} {
			g := peLoad(t, idx, two)
			g.mode = ModePlay
			d := g.lvl.Def
			x, y, w, h := g.startCardRect()
			boxes := []Rect{{x, y, w, h}}
			if g.bandOn() {
				boxes = append(boxes, Rect{0, 0, screenW, bandH})
			} else {
				boxes = append(boxes, Rect{hudX, hudY, hudW, hudPanelH(g.hudRows(0))})
			}
			for _, p := range g.players() {
				body := Rect{g.wx(p.pos.X) - barTagW/2, g.wy(p.pos.Y) - 46, barTagW, 46}
				for _, b := range boxes {
					if rectsOverlap(body, b) {
						t.Errorf("%s two=%v: player at %v under %v", d.Icon, two, p.pos, b)
					}
				}
				for _, gd := range g.guards {
					if !gd.dead && dist(gd.pos, p.pos) < 60 {
						t.Errorf("%s two=%v: guard at %v by the player at %v", d.Icon, two, gd.pos, p.pos)
					}
				}
				for _, c := range g.cops {
					if dist(c.pos, p.pos) < 100 {
						t.Errorf("%s two=%v: cop at %v by the player", d.Icon, two, c.pos)
					}
				}
				for _, ly := range d.Lanes {
					if ly > p.pos.Y-14 && ly < p.pos.Y+14 {
						t.Errorf("%s two=%v: the player starts on a lane (%v)", d.Icon, two, p.pos)
					}
				}
			}
		}
	}
}
