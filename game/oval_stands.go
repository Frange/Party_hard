package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// CIRCUITO DE NASHCAR, v1.8.0 (user): the street, the crossing, the live crowd and the small vehicles.
//
//  - The lower stands are gone: the ordinary street of every level (pavement, asphalt, dashed line) runs under the oval,
//    so the police, the ambulances and the ambient cars drive there and never across the circuit (oval.go sets CarFrom).
//  - The crowd of the stands (the top ones, painted in the background by paintOval) is alive: camera flashes all the time
//    and, now and then, THE WAVE (columns that rise with their arms up, left to right). It is drawn over the picture by
//    drawOvalLife from the clock alone (no state, no dice of the game: ovalFlash / ovalWaveFront / ovalRise).
//  - The crosswalk (oval_cross.go) is painted in the background; its four beacons flash while somebody crosses.
//  - The road vehicles are drawn (and hit) smaller on this level: drawVehSized / vehScaleFoot (Def.VehScale).
// ---------------------------------------------------------------------------

const (
	ovStandX0, ovStandX1 = 70.0, 890.0 // the painted stands (x), see paintOval
	ovStandY0, ovStandY1 = 32.0, 74.0  // ... (y): 7 rows of 6 px
	ovWaveCycle          = 24.0        // seconds between two waves
	ovWaveStart          = 5.0         // seconds into the cycle when the wave leaves
	ovWaveDur            = 7.0         // seconds it takes to cross the stands
	ovWaveHalf           = 22.0        // half the width of the risen band (px)
	ovWaveRise           = 3           // px a person rises at the crest
	ovFlashSlots         = 16
)

// ---- the street ------------------------------------------------------------------------------------------------

// ovalStreetPixel: one pixel of the street under the oval: a grass strip with the fence, the pavement, the kerb and the
// asphalt with its dashed yellow line (the road of every level: gen.go).
func ovalStreetPixel(x, y int, nz func(x, y int, k float64) float64) color.RGBA {
	vary := func(c color.RGBA, v float64) color.RGBA {
		f := func(u uint8) uint8 { return uint8(math.Max(0, math.Min(255, float64(u)+v))) }
		return color.RGBA{f(c.R), f(c.G), f(c.B), 255}
	}
	asphaltTop := int(ovRoadY - ovRoadH/2)
	switch {
	case y < int(ovPaveY):
		return vary(rgb(0x356f33), nz(x, y, 10))
	case y < asphaltTop-2:
		return vary(rgb(0x8c8a80), nz(x, y, 8)) // the pavement
	case y < asphaltTop:
		return rgb(0xc8c4b4) // the kerb
	}
	c := vary(rgb(0x4a4a52), nz(x, y, 9))
	if y >= int(ovRoadY)+1 && y < int(ovRoadY)+3 && (x%27) < 15 {
		c = rgb(0xd8c860) // the dashes
	}
	return c
}

// ---- the crowd of the stands -----------------------------------------------------------------------------------

var ovCrowdCols = []uint32{0xd04040, 0x4060d0, 0xe0c030, 0xf0f0f0, 0x40a050, 0xc060c0, 0xe08030, 0x303040}
var ovCrowdSkin = []uint32{0xf0c8a0, 0xd89c70, 0x9c6a48, 0x6a4430, 0x303030, 0xc8a050}

// ovalSpectator: the person painted in column pc (5 px wide) and row (6 px tall) of the stands, as paintOval puts him.
func ovalSpectator(pc, row int) (present bool, shirt, skin color.RGBA) {
	if jpHash(pc, row, 33) <= 0.22 {
		return false, color.RGBA{}, color.RGBA{}
	}
	return true, rgb(ovCrowdCols[int(jpHash(pc, row, 7)*8)%8]), rgb(ovCrowdSkin[int(jpHash(pc, row, 11)*6)%6])
}

// ovalWaveFront: x of the crest of the wave at game time t (ok=false: no wave now). Every ovWaveCycle seconds, and not
// every cycle: 1 of 5 is skipped, so it is a surprise.
func ovalWaveFront(t float64) (x float64, ok bool) {
	if t < 0 {
		return 0, false
	}
	k := int(t / ovWaveCycle)
	ph := t - float64(k)*ovWaveCycle - ovWaveStart
	if ph < 0 || ph > ovWaveDur || jpHash(k, 3, 77) > 0.8 {
		return 0, false
	}
	return ovStandX0 - ovWaveHalf + ph/ovWaveDur*(ovStandX1-ovStandX0+2*ovWaveHalf), true
}

// ovalRise: how many px the spectator whose centre is at x rises when the crest is at front.
func ovalRise(x, front float64) int {
	h := 1 - math.Abs(x-front)/ovWaveHalf
	if h <= 0 {
		return 0
	}
	return int(math.Round(h * ovWaveRise))
}

// ovalFlash: the camera flashes of the stands at time t: position and brightness (0..1) of every one lit now. Every
// slot flashes once every 1.2..6 s for a tenth of a second, in a different seat each time.
func ovalFlash(t float64) (xs, ys, br []float64) {
	for i := 0; i < ovFlashSlots; i++ {
		period := 1.2 + float64(i)*0.31
		tt := t/period + jpHash(i, 1, 55)
		k := math.Floor(tt)
		fr := (tt - k) * period // seconds into this period
		if fr >= 0.11 {
			continue
		}
		xs = append(xs, ovStandX0+6+jpHash(i, int(k), 56)*(ovStandX1-ovStandX0-12))
		ys = append(ys, ovStandY0+3+jpHash(i, int(k), 57)*(ovStandY1-ovStandY0-8))
		br = append(br, 1-fr/0.11)
	}
	return
}

// drawOvalLife: the stands over the painted picture (flashes and wave). The beacons of the crossing are drawn apart
// (drawOvalBeacons, sorted with the people).
func (g *Game) drawOvalLife(dst *ebiten.Image) {
	t := g.time
	if front, ok := ovalWaveFront(t); ok {
		for pc := int((front - ovWaveHalf - ovStandX0) / 5); pc <= int((front+ovWaveHalf-ovStandX0)/5)+1; pc++ {
			x := ovStandX0 + float64(pc)*5
			if x < ovStandX0 || x+5 > ovStandX1 {
				continue
			}
			rise := ovalRise(x+2.5, front)
			if rise == 0 {
				continue
			}
			for row := 0; row < 7; row++ {
				present, shirt, skin := ovalSpectator(int(x)/5, row)
				if !present {
					continue
				}
				y0 := ovStandY0 + float64(row)*6
				seat := rgb(0x4a5a7a)
				if row%2 == 1 {
					seat = rgb(0x56688c)
				}
				g.ovRect(dst, x, y0, 5, 5, seat) // the seat where he sat
				r := float64(rise)
				g.ovRect(dst, x, y0-r-1, 1, 4, skin) // arms up
				g.ovRect(dst, x+4, y0-r-1, 1, 4, skin)
				g.ovRect(dst, x+1, y0-r, 3, 2, skin) // head
				g.ovRect(dst, x+1, y0+2-r, 3, 3, shirt)
			}
		}
	}
	g.drawOvalBeacons(dst)
	xs, ys, br := ovalFlash(t)
	for i := range xs {
		a := uint8(120 + 135*br[i])
		c := color.RGBA{a, a, uint8(float64(a) * 0.9), a}
		g.ovRect(dst, xs[i], ys[i], 2, 2, c)
		g.ovRect(dst, xs[i]-2, ys[i]+0.5, 6, 1, color.RGBA{a / 2, a / 2, a / 2, a / 2})
		g.ovRect(dst, xs[i]+0.5, ys[i]-2, 1, 6, color.RGBA{a / 2, a / 2, a / 2, a / 2})
	}
}

// ovRect: a rectangle given in level coordinates (integer pixels).
func (g *Game) ovRect(dst *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	fillRect(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), math.Round(w*wk), math.Round(h*wk), c)
}

// ---- the small vehicles ----------------------------------------------------------------------------------------

var ovVehTmp *ebiten.Image

// drawVehSized draws a road vehicle through draw (any drawer that paints onto the image it is given) smaller when the
// level has Def.VehScale: it is drawn apart and shrunk around its anchor (wx, wy), the base of the vehicle. With
// the normal scale it just calls draw.
func (g *Game) drawVehSized(dst *ebiten.Image, wx, wy float64, draw func(*ebiten.Image)) {
	sc := g.vehSc
	if sc <= 0 || sc == 1 {
		draw(dst)
		return
	}
	b := dst.Bounds()
	if ovVehTmp == nil || ovVehTmp.Bounds().Dx() != b.Dx() || ovVehTmp.Bounds().Dy() != b.Dy() {
		ovVehTmp = ebiten.NewImage(b.Dx(), b.Dy())
	}
	ovVehTmp.Clear()
	draw(ovVehTmp)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-wx, -wy)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(math.Round(wx), math.Round(wy))
	dst.DrawImage(ovVehTmp, op)
}

// vehScaleFoot: the ground footprint of a vehicle drawn at scale sc around the middle of its base line.
func vehScaleFoot(f Rect, sc float64) Rect {
	if sc <= 0 || sc == 1 {
		return f
	}
	cx, base := f.X+f.W/2, f.Y+f.H
	w, h := f.W*sc, f.H*sc
	return Rect{cx - w/2, base - h, w, h}
}
