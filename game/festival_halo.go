package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE HALO OF THE FESTIVAL NPC (v1.9.213): the five special characters are good and cannot be hurt, so they carry a
// halo nobody else has: a golden glow, a wide pulsing gold aureole on the floor with rainbow beads that turn, and
// small twinkles that rise at both sides of the body (never over it, never up to the name tag). Guards, police and
// the J1/J2 signs are thin rings of one flat colour.
//
// It is drawn twice: under the character (day and dusk: it reads on light floors thanks to its dark rim) and again
// over the darkness in a night party or a blackout. When no living player can get another gift of him in this party
// the halo goes dim: a faint gold ring only, without glow of colour, beads or twinkles.
// ---------------------------------------------------------------------------

const (
	festHaloRX     = 19.0 // the aureole: half width (screen px at character scale 1; the body is 12)
	festHaloRY     = 8.0
	festHaloSparks = 6
	festHaloDim    = 0.4 // strength of the spent halo
)

var festHaloCols = []color.RGBA{
	{255, 70, 90, 255}, {255, 150, 40, 255}, {90, 220, 90, 255}, {60, 190, 255, 255}, {190, 110, 255, 255}, {255, 110, 200, 255},
}

// festHaloMark: what the last drawFestHalo drew (tests cannot read pixels).
type festHaloMark struct {
	x, y   float64 // the feet on screen
	dim    bool
	over   bool // the pass over the darkness
	beads  int
	sparks []Vec // twinkle centres, relative to the feet
}

var festHaloLast festHaloMark

// festSpent: no living player can receive another gift in this party.
func (g *Game) festSpent(f *festRun) bool {
	any := false
	for i, p := range g.players() {
		if p == nil || p.dead || i > 1 {
			continue
		}
		any = true
		if f.gifts[i] < festGiftMax {
			return false
		}
	}
	return any
}

// drawFestHalo: the halo of the NPC. over: the pass above the darkness, with strength k.
func (g *Game) drawFestHalo(dst *ebiten.Image, f *festRun, k float64, over bool) {
	n := f.npc
	if n == nil || k <= 0 || thumbMode {
		return
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	x, y := math.Round(g.wx(n.pos.X)), math.Round(g.wy(n.pos.Y))
	dim := g.festSpent(f)
	pulse := 0.5 + 0.5*math.Sin(f.t*3.2)
	str := k
	if dim {
		str, pulse = k*festHaloDim, 0
	}
	m := festHaloMark{x: x, y: y, dim: dim, over: over}

	if !dim && g.as != nil && g.as.glow != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-48, -48) // the glow sprite is 96 px (genGlow)
		op.GeoM.Scale(25*sc/48, 36*sc/48)
		op.GeoM.Translate(x, y-20*sc)
		a := float32((0.34 + 0.16*pulse) * str)
		if over { // a little added light lifts him out of the dark without washing out his colours
			op.Blend = ebiten.BlendLighter
			a *= 0.4
		}
		op.ColorScale.Scale(a, a*0.82, a*0.25, a) // gold, premultiplied
		dst.DrawImage(g.as.glow, op)
	}

	rx, ry := (festHaloRX+1.5*pulse)*sc, (festHaloRY+0.8*pulse)*sc
	at := func(a float64) (float64, float64) {
		return math.Round(x + math.Cos(a)*rx), math.Round(y - 1 + math.Sin(a)*ry)
	}
	step := 0.06 / sc
	hides := func(a float64) bool { // over him, the back of the aureole stays behind his legs
		return over && math.Sin(a) < 0 && math.Abs(math.Cos(a))*rx < 11*sc
	}
	for a := 0.0; a < 2*math.Pi; a += step { // dark rim first: it reads on snow and on white floors
		if hides(a) {
			continue
		}
		px, py := at(a)
		fillRect(dst, px-2, py-2, 5, 5, fa(color.RGBA{60, 36, 8, 255}, 0.8*str))
	}
	gold := color.RGBA{255, 208 + uint8(40*pulse), 50 + uint8(120*pulse), 255}
	for a := 0.0; a < 2*math.Pi; a += step {
		if hides(a) {
			continue
		}
		px, py := at(a)
		fillRect(dst, px-1, py-1, 3, 3, fa(gold, str))
	}
	if dim {
		festHaloLast = m
		return
	}
	for i := 0; i < 2*len(festHaloCols); i++ { // the rainbow beads
		a := f.t*1.3 + float64(i)*math.Pi/float64(len(festHaloCols))
		if hides(a) {
			continue
		}
		px, py := at(a)
		fillRect(dst, px-2, py-2, 4, 4, fa(festHaloCols[i%len(festHaloCols)], str))
		m.beads++
	}
	for i := 0; i < festHaloSparks; i++ { // twinkles rising at both sides
		u := math.Mod(f.t*0.45+float64(i)/festHaloSparks, 1)
		side := float64(i%2*2 - 1)
		ox := math.Round(side * (17 + 4*math.Sin(f.t*2+float64(i)*1.9)) * sc)
		oy := math.Round(-(4 + u*34) * sc)
		arm := 2.0
		if u > 0.15 && u < 0.7 {
			arm = 3
		}
		sa := str * math.Min(1, math.Min(u, 1-u)*6)
		cx, cy := x+ox, y+oy
		edge := fa(color.RGBA{90, 55, 10, 255}, sa)
		fillRect(dst, cx-arm-1, cy-1, 2*arm+3, 3, edge)
		fillRect(dst, cx-1, cy-arm-1, 3, 2*arm+3, edge)
		core := fa(color.RGBA{255, 236, 120, 255}, sa)
		fillRect(dst, cx-arm, cy, 2*arm+1, 1, core)
		fillRect(dst, cx, cy-arm, 1, 2*arm+1, core)
		fillRect(dst, cx, cy, 1, 1, fa(color.RGBA{255, 255, 255, 255}, sa))
		m.sparks = append(m.sparks, Vec{ox, oy})
	}
	festHaloLast = m
}

// drawFestHaloDark: the halo again, over the darkness of a night party or a blackout.
func (g *Game) drawFestHaloDark(dst *ebiten.Image) {
	if f := g.festNow(); f != nil {
		g.drawFestHalo(dst, f, g.playerHaloK(), true)
	}
}
