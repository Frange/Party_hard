package game

// ---------------------------------------------------------------------------
// lightsoft.go: LUZ SUAVE (v1.7.0, feedback del usuario con una captura de MIAMI BEACH: "demasiado brillo, los halos
// hacen daño a la vista"). Every glow of the game (the lamps, neons, stages and dance floors of the levels, the
// halos of cops, guards, the punch, the cars...) goes through glowAt (draw.go), so the whole look is tuned here:
//
//   - ONE KNOB: glowGain scales the colour of every glow. Lower it to dim everything, raise it to brighten.
//   - NO HOT CENTRE: one light never pushes a channel above glowChanCap (the hue is kept, the colour is only
//     scaled down), and the falloff is a wide gaussian (genSoftGlow), not the old sharp (1-d)^2 peak.
//   - NO WHITE SPOTS: glows are SCREEN-blended (src + dst*(1-src)) instead of added: a light over a bright floor adds
//     less, and the sum never clips to white.
//   - NO SUM THAT SATURATES: the lights of the level (drawLighting) are first added in an off-screen buffer, which
//     is clamped to glowBufCap per channel, and only then screened onto the frame: ten lamps over the same spot are
//     no brighter than glowBufCap.
//   - WIDE: the level lights reach glowLevelR times their nominal radius (it was 1.6), so the light is broad and
//     diffuse, never a spot.
//
// Tests: lightsoft_test.go (the model of the pass over every level).
// ---------------------------------------------------------------------------

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	glowGain     = 0.36 // global intensity of every glow (the one knob)
	glowChanCap  = 80   // max channel of one glow after the gain (0..255)
	glowBufCap   = 80   // max channel of the summed level lights (0..255)
	glowLevelR   = 1.9  // reach of the level lights over their nominal radius
	glowTexN     = 128  // size of the soft glow texture
	charGlowPeak = 170  // v1.8: max channel of a character halo (cops, guards, killers): its own cap, above glowChanCap
)

// glowScreen: screen blend for premultiplied colours, c = src + dst*(1-src). Never clips to white.
var glowScreen = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorOne,
	BlendFactorSourceAlpha:      ebiten.BlendFactorZero,
	BlendFactorDestinationRGB:   ebiten.BlendFactorOneMinusSourceColor,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// glowClamp: per-channel minimum (the factors are not used by BlendOperationMin).
var glowClamp = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorOne,
	BlendFactorSourceAlpha:      ebiten.BlendFactorOne,
	BlendFactorDestinationRGB:   ebiten.BlendFactorOne,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationMin,
	BlendOperationAlpha:         ebiten.BlendOperationMin,
}

var (
	softGlowImg *ebiten.Image // genSoftGlow, made on first use
	lightBuf    *ebiten.Image // the summed level lights of a frame
	whitePx     *ebiten.Image // 1x1 white, for the clamp
)

// softGlowCol: the colour a glow really paints: the gain, then the channel cap (hue kept). The alpha is not used
// by the screen blend; it is kept proportional for the callers that read it.
func softGlowCol(c color.RGBA) color.RGBA {
	k := glowGain
	if m := float64(max(c.R, c.G, c.B)) * k; m > glowChanCap {
		k *= glowChanCap / m
	}
	return color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), uint8(float64(c.A) * k)}
}

// softGlowA: the falloff of the soft glow at distance d (0 centre .. 1 edge): a wide gaussian that fades to zero at
// the edge, with a flat top (no hot point in the middle).
func softGlowA(d float64) float64 {
	if d >= 1 {
		return 0
	}
	return math.Exp(-3*d*d) * (1 - d*d)
}

// genSoftGlow: the radial texture of glowAt (premultiplied white).
func genSoftGlow(n int) *pixBuf {
	b := newPix(n, n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx := (float64(x) + 0.5 - float64(n)/2) / (float64(n) / 2)
			dy := (float64(y) + 0.5 - float64(n)/2) / (float64(n) / 2)
			v := uint8(math.Round(softGlowA(math.Sqrt(dx*dx+dy*dy)) * 255))
			i := (y*n + x) * 4
			b.p[i], b.p[i+1], b.p[i+2], b.p[i+3] = v, v, v, v
		}
	}
	return b
}

func softGlow() *ebiten.Image {
	if softGlowImg == nil {
		softGlowImg = genSoftGlow(glowTexN).img()
	}
	return softGlowImg
}

// glowOp: the geometry of a glow of radius r (world units) at wp.
func (g *Game) glowOp(wp Vec, r float64) *ebiten.DrawImageOptions {
	op := &ebiten.DrawImageOptions{}
	h := float64(glowTexN) / 2
	s := r * wk / h
	op.GeoM.Translate(-h, -h)
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(g.wx(wp.X), g.wy(wp.Y))
	return op
}

// drawLevelLights: the level lights of drawLighting, summed in lightBuf, clamped to glowBufCap and screened onto dst.
func (g *Game) drawLevelLights(dst *ebiten.Image, lights []lightSrc) {
	if len(lights) == 0 {
		return
	}
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	if lightBuf == nil || lightBuf.Bounds().Dx() != w || lightBuf.Bounds().Dy() != h {
		if lightBuf != nil {
			lightBuf.Deallocate()
		}
		lightBuf = ebiten.NewImage(w, h)
	}
	if whitePx == nil {
		whitePx = ebiten.NewImage(1, 1)
		whitePx.Fill(color.White)
	}
	lightBuf.Clear()
	tex := softGlow()
	for _, ls := range lights {
		op := g.glowOp(ls.pos, ls.r)
		op.Blend = ebiten.BlendLighter
		op.ColorScale.ScaleWithColor(softGlowCol(ls.col))
		lightBuf.DrawImage(tex, op)
	}
	cl := &ebiten.DrawImageOptions{Blend: glowClamp}
	cl.GeoM.Scale(float64(w), float64(h))
	c := float32(glowBufCap) / 255
	cl.ColorScale.Scale(c, c, c, 1)
	lightBuf.DrawImage(whitePx, cl)
	dst.DrawImage(lightBuf, &ebiten.DrawImageOptions{Blend: glowScreen})
}

// floorLumCap: the brightest a cell of a dance floor may be (luma 0..255): the floor moves and shines, but never
// blinds nor hides the dancers on it.
const floorLumCap = 170

// lum255: the luma (Rec. 601) of c, 0..255.
func lum255(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

// capLum scales c down (hue kept) so that its luma is at most m.
func capLum(c color.RGBA, m float64) color.RGBA {
	l := lum255(c)
	if l <= m {
		return c
	}
	k := m / l
	return color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), c.A}
}

// charGlowCol: the colour of a character halo. Every type is normalised to the same peak (charGlowPeak) with its hue
// kept, so a dark blue cop and a bright yellow SWAT read equally; no channel passes charGlowPeak (no dazzle).
func charGlowCol(c color.RGBA) color.RGBA {
	m := float64(max(c.R, c.G, c.B))
	if m == 0 {
		return color.RGBA{}
	}
	k := charGlowPeak / m
	return color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), uint8(charGlowPeak)}
}

// glowChar: a tall halo that follows the silhouette of a character standing at feet (head to toe: a vertical
// ellipse), in the colour of its type.
func (g *Game) glowChar(dst *ebiten.Image, feet Vec, col color.RGBA) {
	g.glowCharSized(dst, feet, col, charHaloRX, charHaloRY, 1)
}

// glowWatcher: the halo of the ones who watch (guards, police, soldiers): 1.9.212 wider, longer and a bit brighter.
func (g *Game) glowWatcher(dst *ebiten.Image, feet Vec, col color.RGBA) {
	g.glowCharSized(dst, feet, col, charHaloRX*watchHaloW, charHaloRY*watchHaloH, watchHaloK)
}

func (g *Game) glowCharSized(dst *ebiten.Image, feet Vec, col color.RGBA, brx, bry float64, k float32) {
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	rx, ry := brx*sc, bry*sc
	op := &ebiten.DrawImageOptions{}
	h := float64(glowTexN) / 2
	op.GeoM.Translate(-h, -h)
	op.GeoM.Scale(rx*wk/h, ry*wk/h)
	op.GeoM.Translate(g.wx(feet.X), g.wy(feet.Y-22*sc))
	op.Blend = glowScreen
	op.ColorScale.ScaleWithColor(charGlowCol(col))
	op.ColorScale.Scale(k, k, k, k)
	dst.DrawImage(softGlow(), op)
}

const (
	charHaloRX, charHaloRY = 20.0, 38.0
	watchHaloW, watchHaloH = 1.3, 1.2
	watchHaloK             = 1.3
)
