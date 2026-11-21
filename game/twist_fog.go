package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 60 · NIEBLA DEL CEMENTERIO (v1.4.1). Some graveyard parties (fogChance, own dice of twist.go) get banks of
// fog now and then: each bank lasts fogDurMin..fogDurMax seconds, the next one comes fogGapMin..fogGapMax later.
//   - warning: fogWarn seconds before a bank a message says it is rising and the first bands of fog slide in; the
//     thick fog then fades in over fogFade seconds, and fades out the same way (with its own message) at the end.
//   - the PLAYER only sees around himself: the fog layer has a clear hole of fogClearR around each living player
//     (TWO PLAYERS: one hole per player, each sees his own circle) that thins out in steps up to fogEdgeR. The rest is
//     covered with a pale blue grey (never black: fogBaseA + the bands stay well under the darkness of the blackout),
//     and the HUD and the minimap are drawn after it, always readable.
//   - EVERYBODY ELSE sees about as far: g.sees (guests, witnesses, guards, police, the killers) cuts every sight
//     range to fogSightR while the fog is thick (twistSighter, twist_hooks.go), with the same fades. When the bank
//     goes the ranges are the usual ones again (the cap reads the fog of this frame, nothing is stored elsewhere).
//   - the low decorative fog of the graveyard (ambient.go bgFog) keeps drifting under it; the banks use the same
//     pale colours.
//   - drawn in pixel art: the hole is a mask in hard steps with an ordered dither, the bands are strips with
//     stepped edges, all at whole pixels (no smoothing).
// Never in the STEALTH mode. `-twist fog -level N` (N = the CEMENTERIO) forces a bank at ~3 s for 30 s.
// The zombies (events.go updateZombie, the graveyard's too) and its ghosts (graveyard.go) notice the player and the
// guests within twistSight of their radii too: in the thick fog a zombie only goes for what is within fogSightR.
// ---------------------------------------------------------------------------

const (
	fogChance  = 0.65  // graveyard parties with fog
	fogFirstAt = 30.0  // the first bank comes fogFirstAt..fogFirstAt+fogFirstVar seconds into the party
	fogFirstV  = 40.0  //
	fogDurMin  = 25.0  // seconds of a bank (fades included)
	fogDurMax  = 40.0  //
	fogGapMin  = 45.0  // seconds between two banks
	fogGapMax  = 80.0  //
	fogWarn    = 3.0   // the message and the first bands come this long before the bank
	fogFade    = 4.0   // seconds of the fade in and of the fade out
	fogClearR  = 72.0  // fully clear around each player
	fogEdgeR   = 128.0 // ... thinning out in steps up to here
	fogSightR  = 95.0  // what everybody else sees at most in the thick fog (between the two radii above)
	fogBaseA   = 212.0 // alpha of the fog layer (0..255) away from the players
	fogBandA   = 0.85  // strength of the moving bands (their texture has its own alpha)
	fogBaseCol = 0x8a94a8
	fogBandCol = 0xc4ccda
	fogBandW   = 240 // the band texture tiles every fogBandW pixels
	fogBandH   = 28
	fogBands   = 6
	fogDemoAt  = 3.0
	fogDemoDur = 30.0
)

var (
	fogWarnMsg  = "Se levanta la niebla entre las tumbas..."
	fogLeaveMsg = "La niebla se retira del camposanto."
)

func init() {
	for k, v := range map[string]string{
		fogWarnMsg:  "Fog creeps in between the graves...",
		fogLeaveMsg: "The fog drifts away from the graveyard.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	twistRegister(&twistDef{
		id: "fog", chance: fogChance,
		match: gyLevel,
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl { return newTwistFog(g, rng, forced) },
	})
}

type twistFog struct {
	twistNop
	rng     *rand.Rand
	nextAt  float64 // when the next bank starts (its fade in)
	dur     float64 // how long it lasts
	start   float64 // start of the bank in course (-1: none)
	warned  bool
	leaving bool
	banks   int
	k       float64 // thickness now (0..1), set by tick
	bandK   float64 // strength of the bands now (they come first, as the warning)
}

func newTwistFog(g *Game, rng *rand.Rand, forced bool) *twistFog {
	f := &twistFog{rng: rng, start: -1}
	if forced {
		f.nextAt, f.dur = g.time+fogDemoAt, fogDemoDur
	} else {
		f.nextAt = g.time + fogFirstAt + rng.Float64()*fogFirstV
		f.dur = fogDurMin + rng.Float64()*(fogDurMax-fogDurMin)
	}
	return f
}

func (f *twistFog) on() bool { return f.k > 0 }

// thick: how thick the bank is at game time t (0..1), with the fades.
func (f *twistFog) thick(t float64) float64 {
	if f.start < 0 || t < f.start {
		return 0
	}
	in := (t - f.start) / fogFade
	out := (f.start + f.dur - t) / fogFade
	return twistSmooth(math.Min(in, out))
}

func (f *twistFog) tick(g *Game, dt float64) {
	t := g.time
	if f.start < 0 {
		if !f.warned && t >= f.nextAt-fogWarn {
			f.warned = true
			g.say(fogWarnMsg)
		}
		if t >= f.nextAt {
			f.start, f.leaving = f.nextAt, false
			f.banks++
		}
	} else {
		if !f.leaving && t >= f.start+f.dur-fogFade {
			f.leaving = true
			g.say(fogLeaveMsg)
		}
		if t >= f.start+f.dur {
			f.start, f.warned = -1, false
			f.nextAt = t + fogGapMin + f.rng.Float64()*(fogGapMax-fogGapMin)
			f.dur = fogDurMin + f.rng.Float64()*(fogDurMax-fogDurMin)
		}
	}
	f.k = f.thick(t)
	f.bandK = f.k
	if f.start < 0 && f.warned { // the warning: the first bands slide in before the bank
		f.bandK = 0.6 * twistSmooth(1-(f.nextAt-t)/fogWarn)
	}
}

// sightCap: in the fog nobody sees further than fogSightR (the reach of the player's circle).
func (f *twistFog) sightCap(_ *Game, r float64) float64 {
	if f.k <= 0 || r <= fogSightR {
		return r
	}
	return r - (r-fogSightR)*f.k
}

// ---- drawing ------------------------------------------------------------------------------------------------

var (
	fogLayer *ebiten.Image   // the whole screen, made once
	fogHole  *ebiten.Image   // the clear circle mask (2*fogEdgeR square)
	fogBandI []*ebiten.Image // the band textures
)

// fogHoleBuf: the mask cut out of the fog around a player: 1 inside fogClearR, then 5 hard steps with an ordered
// dither to 0 at fogEdgeR (premultiplied white).
func fogHoleBuf() *pixBuf {
	n := int(2 * fogEdgeR)
	b := newPix(n, n)
	bayer := [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(x)+0.5-fogEdgeR, float64(y)+0.5-fogEdgeR)
			a := 1.0
			if d >= fogEdgeR {
				a = 0
			} else if d > fogClearR {
				lv := (1 - (d-fogClearR)/(fogEdgeR-fogClearR)) * 5
				a = math.Floor(lv+(bayer[y&3][x&3]+0.5)/16) / 5
			}
			v := uint8(clampF(a, 0, 1) * 255)
			i := (y*n + x) * 4
			b.p[i], b.p[i+1], b.p[i+2], b.p[i+3] = v, v, v, v
		}
	}
	return b
}

// fogBandBuf: one band of fog, tiling every fogBandW pixels: wavy stepped edges, thicker in the middle.
func fogBandBuf(variant int) *pixBuf {
	b := newPix(fogBandW, fogBandH)
	c := rgb(fogBandCol)
	ph := float64(variant) * 1.7
	for x := 0; x < fogBandW; x += 2 { // 2 px columns: chunky pixel edges
		u := float64(x) / fogBandW * 2 * math.Pi
		top := 7 + int(math.Round(4*math.Sin(2*u+ph)+2*math.Sin(5*u+ph*2)))
		bot := fogBandH - 7 + int(math.Round(3*math.Sin(3*u+ph*3)+2*math.Sin(7*u)))
		for y := top; y < bot; y++ {
			a := 70.0
			if y < top+3 || y >= bot-3 {
				a = 38
			}
			for dx := 0; dx < 2; dx++ {
				i := (y*fogBandW + x + dx) * 4
				b.p[i] = uint8(float64(c.R) * a / 255)
				b.p[i+1] = uint8(float64(c.G) * a / 255)
				b.p[i+2] = uint8(float64(c.B) * a / 255)
				b.p[i+3] = uint8(a)
			}
		}
	}
	return b
}

func fogImages() {
	if fogLayer == nil {
		fogLayer = ebiten.NewImage(screenW, screenH)
	}
	if fogHole == nil {
		fogHole = fogHoleBuf().img()
	}
	if fogBandI == nil {
		for v := 0; v < 3; v++ {
			fogBandI = append(fogBandI, fogBandBuf(v).img())
		}
	}
}

func (f *twistFog) drawFront(g *Game, dst *ebiten.Image) {
	if f.bandK <= 0 && f.k <= 0 {
		return
	}
	fogImages()
	fogLayer.Clear()
	if f.k > 0 {
		fogLayer.Fill(rgba(fogBaseCol, uint8(fogBaseA*f.k)))
	}
	t := g.time
	var op ebiten.DrawImageOptions
	bk := float32(f.bandK * fogBandA)
	for i := 0; i < fogBands; i++ {
		img := fogBandI[i%len(fogBandI)]
		speed := 5.0 + float64(i%3)*3
		if i%2 == 1 {
			speed = -speed
		}
		off := math.Mod(t*speed+float64(i)*77, fogBandW)
		if off < 0 {
			off += fogBandW
		}
		y := math.Round(30 + float64(i)*(screenH-60)/fogBands + 3*math.Sin(t*0.4+float64(i)))
		for x := math.Round(off) - fogBandW; x < screenW; x += fogBandW {
			op.GeoM.Reset()
			op.GeoM.Translate(x, y)
			op.ColorScale.Reset()
			op.ColorScale.Scale(bk, bk, bk, bk)
			op.Blend = ebiten.Blend{}
			fogLayer.DrawImage(img, &op)
		}
	}
	for _, p := range g.players() { // each player sees his own circle
		if p == nil || p.dead {
			continue
		}
		op.GeoM.Reset()
		op.GeoM.Translate(math.Round(g.wx(p.pos.X)-fogEdgeR), math.Round(g.wy(p.pos.Y-10)-fogEdgeR))
		op.ColorScale.Reset()
		op.Blend = ebiten.BlendDestinationOut
		fogLayer.DrawImage(fogHole, &op)
	}
	dst.DrawImage(fogLayer, nil)
}
