package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// POLICE ON ELECTRIC SCOOTERS: while a player rides a board, the officers who CHASE him ride police electric
// scooters (skatePoliceSped 98: 1.065 x the board (92) as on foot 78 vs 74, so a rider in a straight line is always caught). With
// nobody on a board nothing changes. Instead of tiring on foot (same times: maxChase, then 5 s stopped) a riding
// officer's scooter starts to smoke and stops, and the player gets away (v1.9.212).

// skateCopRides: this officer rides a scooter now.
func (g *Game) skateCopRides(c *Cop) bool {
	return c != nil && !c.medic && c.state == cChase && g.skateAnyOn()
}

// scootBrokeLine: what the officer says when his scooter gives up.
const scootBrokeLine = "¡MI PATINETE ECHA HUMO!"

// skateCopBroken: stopped on a smoking scooter.
func skateCopBroken(c *Cop) bool { return c != nil && c.state == cTired && c.scootBroke }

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
	broken := skateCopBroken(c)
	if !broken && !g.skateCopRides(c) {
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
	if broken {
		siren = hx(0x50545e) // dead
	} else if int(g.time*6)%2 == 0 {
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
	if broken {
		scootSmoke(dst, cx, cy, flip, g.time)
	}
}

// scootSmoke: dark puffs rising from the back of the deck.
func scootSmoke(dst *ebiten.Image, cx, cy float64, flip bool, t float64) {
	back := -10.0
	if flip {
		back = 10
	}
	for i := 0; i < 6; i++ {
		k := math.Mod(t*0.7+float64(i)/6, 1)
		x := math.Round(cx + back*(1+k*0.8) + math.Sin(t*3+float64(i)*2)*3)
		y := math.Round(cy - 2 - k*32)
		r := math.Round(3 + k*4)
		a := uint8(245 * (1 - k*0.7))
		v := uint8(float64(165+60*k) * float64(a) / 255)
		col := color.RGBA{v, v, v, a}
		fillRect(dst, x-r, y-r+1, 2*r, 2*r-2, col)
		fillRect(dst, x-r+1, y-r, 2*r-2, 1, col)
		fillRect(dst, x-r+1, y+r-1, 2*r-2, 1, col)
	}
}
