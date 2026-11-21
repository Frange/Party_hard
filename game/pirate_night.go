package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The stormy night of the BARCO PIRATA, drawn every frame behind everybody (pirate_sea.go drawPirateSea, from
// drawBackAnim): the lightning in the storm clouds (a bolt and a flash of the sky, now and then), the GHOST SHIP that
// glides along the horizon and fades into the fog, banks of fog drifting over the water (never over the ship, the
// dock or the island) and the KRAKEN when it comes (pirate_acts.go decides when; its arms rise beside the north rail
// and reach over it). Everything is a function of the time (no dice, nothing allocated per frame but the ghost ship's
// two pictures, made once).
// ---------------------------------------------------------------------------

const (
	pirBoltEvery  = 13.0 // about how often a bolt strikes (the gaps vary with pirBoltGap)
	pirBoltLen    = 0.28 // seconds a bolt is seen
	pirGhostEvery = 75.0 // a crossing of the ghost ship
	pirGhostFrom  = 20.0 // the first one starts 20 s into the party
	pirGhostDur   = 55.0 // seconds on screen
	pirGhostX0    = 990.0
	pirGhostX1    = 420.0 // it fades into the fog before the skull island
)

// pirateNotSea: is (x,y), grown by g, something that is not open water (the ship and its painted hull, the beakhead,
// the gangplank, the dock, the rowboat, the island or the sky)? The sea animations keep off it.
func pirateNotSea(x, y, g float64) bool {
	switch {
	case y < pirHor+4-g:
		return true
	case pirateShape(x, y, g), pirateDeck(x, y+16, g): // the deck, the north bulwark and the guns poking out of it
		return true
	case x >= pirX0-30-g && x <= pirTip+2 && pirateDeck(clampF(x, pirX0, pirTip), y-pirateDepth(x)-4, g):
		return true // the hull side (and the stern lanterns)
	case x > pirTip-12-g && x < pirTip+84+g && y > pirateMid-44-g && y < pirateMid+18+g:
		return true // the beakhead, the figurehead and the bowsprit
	case x > 226-g && x < 374+g && y < pirHor+46+g:
		return true // the skull island
	case x > 214-g && x < 260+g && y > 464-g && y < 484+g:
		return true // the rowboat
	}
	return false
}

// pirBoltAt: the bolt in the air at time t, if any: its x in the sky and how far into it we are (0..1).
func pirBoltAt(t float64) (x, k float64, ok bool) {
	n := int(t / pirBoltEvery)
	start := float64(n)*pirBoltEvery + float64(phHash(n, 91)%7)
	if t < start || t > start+pirBoltLen {
		return 0, 0, false
	}
	return 40 + float64(phHash(n, 17)%420), (t - start) / pirBoltLen, true
}

// pirGhostPos: the top-left of the ghost ship at time t, its opacity (0..1), and whether it is out.
func pirGhostPos(t float64) (x, y, a float64, ok bool) {
	if t < pirGhostFrom {
		return 0, 0, 0, false
	}
	u := math.Mod(t-pirGhostFrom, pirGhostEvery)
	if u > pirGhostDur {
		return 0, 0, 0, false
	}
	k := u / pirGhostDur
	x = math.Round(pirGhostX0 + (pirGhostX1-pirGhostX0)*k)
	y = pirHor + 12 - 49 + math.Round(math.Sin(t*0.9))
	a = math.Min(1, math.Min(k*6, (1-k)*4)) * 0.6
	return x, y, a, true
}

var pirGhostImgs [2]*ebiten.Image

// drawPirateSky: the bolt and the flash of the storm, and the ghost ship on the horizon.
func (g *Game) drawPirateSky(dst *ebiten.Image, t, ox, oy float64) {
	if x, k, ok := pirBoltAt(t); ok {
		bgRect(dst, ox, oy, screenW, pirHor, bgCol(0xb0, 0xb8, 0xe0, 46*(1-k)))
		y, bx := 4.0, x
		for i := 0; y < pirHor-12; i++ { // a jagged bolt down to the sea
			step := 4 + float64(phHash(int(x), i)%5)
			dx := float64(phHash(int(x)+i, 5)%7) - 3
			bgRect(dst, bx+ox, y+oy, 2, step, bgCol(0xf0, 0xf4, 0xff, 230*(1-k*0.6)))
			bx += dx
			y += step
		}
		pirSeaCount++
	}
	x, y, a, ok := pirGhostPos(t)
	if !ok || a <= 0 {
		return
	}
	f := int(t*2) % 2
	if pirGhostImgs[f] == nil {
		b := genPirateShip(f)
		for i := 0; i < len(b.p); i += 4 { // a ghost: pale green, the darks see-through
			if b.p[i+3] == 0 {
				continue
			}
			l := 0.3*float64(b.p[i]) + 0.59*float64(b.p[i+1]) + 0.11*float64(b.p[i+2])
			c := mixc(rgb(0x1a3a2e), rgb(0xb8f0d0), clampF(l/180, 0, 1))
			b.p[i], b.p[i+1], b.p[i+2] = c.R, c.G, c.B
		}
		pirGhostImgs[f] = b.img()
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(-1, 1) // bow to the left, the way it sails
	op.GeoM.Translate(x+float64(pirGhostImgs[f].Bounds().Dx())+ox, y+oy)
	op.ColorScale.ScaleAlpha(float32(a))
	dst.DrawImage(pirGhostImgs[f], op)
	pirSeaCount++
}

// the fog: banks drifting slowly to the left over the water, cut out round the ship (rows of 2 px: the open-water
// segments of each row are worked out once per level).
type pirFogRow struct {
	y   float64
	seg [][2]float64
}

var (
	pirFogRows []pirFogRow
	pirFogDef  *LevelDef
)

func pirFogFor(def *LevelDef) []pirFogRow {
	if pirFogDef == def && pirFogRows != nil {
		return pirFogRows
	}
	pirFogRows = pirFogRows[:0]
	for y := pirHor + 8; y < 540; y += 2 {
		row := pirFogRow{y: y}
		in, x0 := false, 0.0
		for x := 0.0; x <= 960; x += 4 {
			sea := x < 960 && !pirateNotSea(x, y, 6)
			if sea && !in {
				in, x0 = true, x
			} else if !sea && in {
				in = false
				row.seg = append(row.seg, [2]float64{x0, x})
			}
		}
		pirFogRows = append(pirFogRows, row)
	}
	pirFogDef = def
	return pirFogRows
}

// pirFogBanks: y of the centre, half height, width, speed (px/s, leftwards), phase.
var pirFogBanks = [][5]float64{{96, 8, 300, 7, 0}, {132, 7, 240, 5, 400}, {430, 10, 340, 6, 150}, {492, 9, 300, 8, 620},
	{520, 8, 260, 5, 300}}

func (g *Game) drawPirateFog(dst *ebiten.Image, t, ox, oy float64) {
	rows := pirFogFor(g.lvl.Def)
	for _, fb := range pirFogBanks {
		cy, hh, w, sp, ph := fb[0], fb[1], fb[2], fb[3], fb[4]
		span := 960 + w
		x0 := 960 - math.Mod(t*sp+ph, span) // its left end
		for _, row := range rows {
			dy := math.Abs(row.y - cy)
			if dy > hh {
				continue
			}
			for _, sg := range row.seg {
				l, r := math.Max(sg[0], x0), math.Min(sg[1], x0+w)
				if r <= l {
					continue
				}
				// soft ends: thinner near the ends of the bank
				edge := math.Min((l-x0)/60, (x0+w-r)/60)
				a := 34 * (1 - dy/hh) * clampF(0.4+edge, 0.4, 1)
				bgRect(dst, math.Round(l)+ox, row.y+oy, math.Round(r-l), 2, bgCol(0xa8, 0xb4, 0xcc, a))
			}
		}
	}
}

// drawPirateKraken: the arms of the kraken rising beside the north rail, swaying, and the ones that hold a guest
// reaching for him over the rail; its eye rolls in the water between them.
func (g *Game) drawPirateKraken(dst *ebiten.Image, t, ox, oy float64) {
	run := pirCur
	if run == nil || run.lvl != g.lvl {
		return
	}
	up, on := run.krakenView(t)
	if !on || up <= 0 {
		return
	}
	skin, skinD, sucker := color.RGBA{0x6a, 0x2a, 0x4a, 0xff}, color.RGBA{0x3a, 0x14, 0x2a, 0xff}, color.RGBA{0xd8, 0xa0, 0xb0, 0xff}
	// the eye and the dome of the head in the water between the arms
	if len(run.tent) >= 2 {
		hx := (run.tent[0].base.X + run.tent[1].base.X) / 2
		hy := run.tent[0].base.Y + 4
		r := 14 * up
		for yy := -r; yy <= 0; yy++ {
			w := math.Sqrt(math.Max(0, r*r-yy*yy)) * 1.4
			bgRect(dst, math.Round(hx-w)+ox, math.Round(hy+yy)+oy, math.Round(2*w), 1, skinD)
		}
		if up > 0.5 {
			bgRect(dst, hx-5+ox, hy-8*up+oy, 10, 4, color.RGBA{0xe8, 0xc0, 0x30, 0xff})
			bgRect(dst, hx-1+math.Round(2*math.Sin(t*2))+ox, hy-8*up+oy, 2, 4, color.RGBA{0x10, 0x08, 0x0c, 0xff})
		}
		pirSeaCount++
	}
	for i, tn := range run.tent {
		// the tip: straight up out of the water, swaying; bent over the rail to its victim while it holds one
		tip := Vec{tn.base.X + 10*math.Sin(t*2.2+float64(i)), tn.base.Y - 56*up}
		ctrl := Vec{tn.base.X - 18*math.Sin(t*1.6+float64(i)*2), tn.base.Y - 40*up}
		if tn.victim != nil && !tn.took {
			k := clampF((t-tn.grabT)/0.5, 0, 1)
			tip = Vec{tip.X + (tn.victim.pos.X-tip.X)*k, tip.Y + (tn.victim.pos.Y-12-tip.Y)*k}
			ctrl = Vec{ctrl.X, ctrl.Y - 20*k}
		}
		const n = 22
		for s := 0; s <= n; s++ {
			k := float64(s) / n
			// a quadratic curve from the base to the tip
			px := (1-k)*(1-k)*tn.base.X + 2*(1-k)*k*ctrl.X + k*k*tip.X
			py := (1-k)*(1-k)*tn.base.Y + 2*(1-k)*k*ctrl.Y + k*k*tip.Y
			w := math.Round(9 - 7*k)
			bgRect(dst, math.Round(px-w/2)+ox, math.Round(py)+oy, w, 3, skin)
			bgRect(dst, math.Round(px+w/2-1)+ox, math.Round(py)+oy, 1, 3, skinD)
			if s%3 == 1 && w > 3 {
				bgRect(dst, math.Round(px-w/2)+ox, math.Round(py)+1+oy, 2, 1, sucker)
			}
		}
		bgRect(dst, tn.base.X-8+ox, tn.base.Y+2+oy, 16, 1, bgWhite(150)) // the foam round the arm
		pirSeaCount++
	}
}
