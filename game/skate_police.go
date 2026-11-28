package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// POLICE ON ELECTRIC SCOOTERS: while a player rides a board, the officers who CHASE him ride police electric
// scooters (skatePoliceSped 98: 1.065 x the board (92) as on foot 78 vs 74, so a rider in a straight line is always caught). With
// nobody on a board nothing changes.

// skateCopRides: this officer rides a scooter now.
func (g *Game) skateCopRides(c *Cop) bool {
	return c != nil && !c.medic && c.state == cChase && g.skateAnyOn()
}

// skateCopSpeed: the hook of the chase walk.
func (g *Game) skateCopSpeed(c *Cop, speed float64) float64 {
	if g.skateCopRides(c) {
		return math.Max(speed, skatePoliceSped)
	}
	return speed
}

// skateCopPose: standing on the scooter, no stride.
func (g *Game) skateCopPose(c *Cop, anim int, phase float64) (int, float64) {
	if g.skateCopRides(c) {
		return AnimIdle, 0
	}
	return anim, phase
}

// skateCopDraw: the scooter under the officer (over=false) and its handlebar in front of him (over=true).
func (g *Game) skateCopDraw(dst *ebiten.Image, c *Cop, cp Vec, over bool) {
	if !g.skateCopRides(c) {
		return
	}
	cx, cy := g.wx(cp.X), g.wy(cp.Y)
	view := skView(c.dir)
	flip := c.dir == DirLeft
	if !over {
		skateDrawPiece(dst, skateSprite(skKindElec, view, skPartBase, hx(0x4a4a58)), cx, cy+2, flip)
		if c.dir == DirUp {
			skateDrawPiece(dst, skateSprite(skKindElec, skViewFront, skPartMast, hx(0x4a4a58)), cx, cy-9, false)
		}
		return
	}
	siren := hx(0xe03030) // the little light on the handlebar flashes red and blue
	if int(g.time*6)%2 == 0 {
		siren = hx(0x3a7ae8)
	}
	switch c.dir {
	case DirDown:
		skateDrawPiece(dst, skateSprite(skKindElec, skViewFront, skPartMast, hx(0x4a4a58)), cx, cy-9, false)
		fillRect(dst, cx-1, cy-27, 3, 2, siren)
	case DirLeft, DirRight:
		dx := 9.5
		if flip {
			dx = -9.5
		}
		skateDrawPiece(dst, skateSprite(skKindElec, skViewSide, skPartMast, hx(0x4a4a58)), cx+dx, cy-1, flip)
		fillRect(dst, math.Round(cx+dx)-1, cy-29, 3, 2, siren)
	}
}
