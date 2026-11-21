package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// "WHERE AM I": a player who stands still for idleShowAfter seconds (no movement, no stab, no dance) gets a
// bobbing gold arrow over his head, the same one that marks the last guests. It goes away as soon as he moves
// or acts. Each player has his own timer (two players). The state is the idle time of the Player; no allocation.
// ---------------------------------------------------------------------------

const idleShowAfter = 10.0

// updateIdle runs once per frame in play for every player.
func (g *Game) updateIdle(dt float64) {
	for _, p := range g.players() {
		if p == nil {
			continue
		}
		p.idleT = idleStep(p.idleT, dt, dist(p.pos, p.idlePos) > 0.01 || p.stabT > 0 || p.danceT > 0 || p.knockT > 0 || p.dead || p.hidden)
		p.idlePos = p.pos
	}
}

// idleStep: the idle timer after one frame; any activity resets it.
func idleStep(t, dt float64, active bool) float64 {
	if active {
		return 0
	}
	return t + dt
}

// idleMarkShown: does p get the arrow now? Never a prisoner: his cuffs, bars and clock already sit over his head.
func (g *Game) idleMarkShown(p *Player) bool {
	return p.idleT >= idleShowAfter && !p.dead && !p.hidden && !p.jail.held && g.mode == ModePlay
}

// drawIdleMark paints the arrow over p when he has been idle long enough.
func (g *Game) drawIdleMark(dst *ebiten.Image, p *Player) {
	if !g.idleMarkShown(p) {
		return
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	bob := math.Floor(math.Mod(g.time*3, 2)) * 2 // whole pixels, no flicker
	tip := math.Round(g.wy(p.pos.Y)) - 44*sc - 8 + bob
	if g.cuffsShownOver(p) { // the handcuffs sit over his head: the arrow goes above them with a gap (v1.8.0)
		_, ch := cuffsSize(cuffsSmall)
		tip = math.Round(g.wy(p.pos.Y)) - 50 - float64(ch) - 8 - 2 + bob
	}
	drawDownArrow(dst, math.Round(g.wx(p.pos.X)), tip, 6, 1)
}

// cuffsShownOver: does drawSuspectCuffs paint the handcuffs over this player right now?
func (g *Game) cuffsShownOver(p *Player) bool {
	return g.mode == ModePlay && !g.otherCuffed() && g.isSuspectP(p) && !p.hidden && !p.dead
}
