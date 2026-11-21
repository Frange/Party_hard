package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The SPRINT BAR over the head (v1.5.0, asked by the testers): the stamina is no longer a bar in the left column of
// the HUD but a small pixel-art bar centred over each living player (1 and 2 players, each his own).
//
//   - Size: 20x5 px on screen (1 px dark border, 18x3 fill), whole pixels. The fill goes by steps: green while more
//     than 60 % is left, yellow down to 30 %, red under that. With two players the bottom border is the colour of
//     the player (blue / red, ringColor), so each one knows his bar.
//   - When: only while he runs or recovers (stamina under the maximum) and 1.5 s more after it fills up; the last
//     0.5 s it fades out. A party starts with the bar hidden.
//   - Where: just over the head (where the J1/J2 tag used to be); the tag, its cry and the alert "!" are pushed up by
//     sprintLift while the bar shows, so nothing of the player overlaps it.
//   - Top edge rule: if the bar would leave the screen (or come closer than 4 px to its top), it goes under his
//     feet instead, and nothing is pushed.
//   - Never while he is dead, knocked down or hidden.
// ---------------------------------------------------------------------------

const (
	sprintBarW    = 20.0 // outer width on screen (border included)
	sprintBarH    = 5.0  // outer height on screen (border included)
	sprintBarShow = 1.5  // seconds it stays after the stamina is full again
	sprintBarFade = 0.5  // the last part of those, fading out
	sprintBarTop  = 4.0  // the least room to the top of the screen; with less, under the feet
)

// sprintDemo (-sprintdemo, debug): the players start tired (P1 15 %, P2 50 % of the stamina), so a screenshot shows
// the bar over their heads.
var sprintDemo bool

// sprintTick keeps the timer of the bar: full while the stamina is under the maximum, then it runs out.
func (p *Player) sprintTick(dt, max float64) {
	if p.stamina < max-0.01 {
		p.stamShowT = sprintBarShow
	} else if p.stamShowT > 0 {
		p.stamShowT = math.Max(0, p.stamShowT-dt)
	}
}

// sprintBarRect: where the bar of p goes on screen (outer rectangle) and whether it shows at all.
func (g *Game) sprintBarRect(p *Player) (x, y float64, over, ok bool) {
	if g.mode != ModePlay || p == nil || p.dead || p.knockT > 0 || p.hidden || p.stamShowT <= 0 {
		return 0, 0, false, false
	}
	sc := g.charScOr1()
	cx, foot := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
	x = cx - sprintBarW/2
	y = math.Round(foot - 40*sc - 1) // 2 px over the head (the top of the sprite is ~34*sc over the feet)
	if y < sprintBarTop {
		return x, foot + 4, false, true // stuck to the top: under his feet
	}
	return x, y, true, true
}

// charScOr1: the size of the people on this level (1 before a level is loaded).
func (g *Game) charScOr1() float64 {
	if g.charSc <= 0 {
		return 1
	}
	return g.charSc
}

// sprintLift: how much the marks over the head of p (J1/J2 tag, its cry, the alert) go up while the bar is there.
func (g *Game) sprintLift(p *Player) float64 {
	if _, _, over, ok := g.sprintBarRect(p); ok && over {
		return sprintBarH + 4 // the J1/J2 text (glyphs y+2..y+12) ends 1 px over the bar
	}
	return 0
}

// clearOfSprintBar (one player): the y for a "[E] ..." text of width w centred on x whose top is at ty so that it
// does not sit on the stamina bar over his head (the text is ~13 px tall with its outline); it goes up over it.
func (g *Game) clearOfSprintBar(x, ty, w float64) float64 {
	for _, p := range g.players() {
		bx, by, over, ok := g.sprintBarRect(p)
		if !ok || !over {
			continue
		}
		if math.Abs(x-(bx+sprintBarW/2)) < w/2+sprintBarW/2+2 && ty < by+sprintBarH+2 && ty+13 > by-2 {
			ty = by - 2 - 13
		}
	}
	return ty
}

// sprintBarFrac: the stamina left, 0..1.
func (g *Game) sprintBarFrac(p *Player) float64 {
	max := g.perkStamina
	if max <= 0 {
		max = 6
	}
	return math.Max(0, math.Min(1, p.stamina/max))
}

// sprintBarColor: the step of the fill for what is left.
func sprintBarColor(f float64) color.RGBA {
	switch {
	case f > 0.6:
		return rgb(0x58d060)
	case f > 0.3:
		return rgb(0xf0d040)
	}
	return rgb(0xf04838)
}

// drawSprintBar draws the bar of p (called with his J1/J2 tag, after the sprite).
func (g *Game) drawSprintBar(dst *ebiten.Image, p *Player) {
	x, y, _, ok := g.sprintBarRect(p)
	if !ok {
		return
	}
	a := math.Min(1, p.stamShowT/sprintBarFade)
	a = math.Round(a*8) / 8 // a few steps, never a blur
	if a <= 0 {
		return
	}
	edge := rgb(0x14101e)
	fillRect(dst, x, y, sprintBarW, sprintBarH, premul(edge, a))
	if g.is2P() {
		c := ringColor(p)
		fillRect(dst, x+1, y+sprintBarH-1, sprintBarW-2, 1, premul(color.RGBA{c[0], c[1], c[2], 255}, a))
	}
	inner := sprintBarW - 2
	fillRect(dst, x+1, y+1, inner, sprintBarH-2, premul(rgb(0x3a3448), a))
	f := g.sprintBarFrac(p)
	if w := math.Round(inner * f); w > 0 {
		fillRect(dst, x+1, y+1, w, sprintBarH-2, premul(sprintBarColor(f), a))
	}
}
