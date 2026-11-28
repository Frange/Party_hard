package game

import "github.com/hajimehoshi/ebiten/v2"

// ---------------------------------------------------------------------------
// The bedroom of the endings (v1.9.1): the scenes that put him to bed once the parties are over (the bed with the
// sheep, the scene at home, 1 and 2 players). The window shows the neighbours lying dead (no dance, no jumps, no
// notes, still speakers) and the budgie is in the room: it flies from the window frame to its cage and falls asleep.
// It reuses the room of the menus (drawBedroom: dead guests, budgie, cage); here only the switches are set.
// ---------------------------------------------------------------------------

// windowDead: the party of the window lies dead (a finished save, or a scene of the endings).
func (g *Game) windowDead() bool {
	return bedSceneDead || windowPartyDead(false, g.bedTier(), g.bedQuiet)
}

// bedSceneOn sets the switches of the bedroom of the endings; the first frames of the scene start the budgie over.
func (g *Game) bedSceneOn(e *endState) {
	bedSceneDead, bedSceneBird = true, true
	if e != nil && e.t < 0.1 {
		bedBud.init = false // it starts flying at the beginning of each scene
	}
}

// bedSceneOff gives the room back to the menus.
func (g *Game) bedSceneOff() { bedSceneDead, bedSceneBird = false, false }

// drawSceneBudgie: the bird over the room of a scene (under the vignette, like in the menus).
func (g *Game) drawSceneBudgie(dst *ebiten.Image, t float64) {
	if g.as == nil {
		return
	}
	g.drawBudgie(dst, t)
}
