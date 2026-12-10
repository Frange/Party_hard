package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// THE PLAYER HALO IN THE DARK (v1.9.207). In a night party (the darkness layer of drawLighting) and in a blackout it
// was hard to find oneself among sixty silhouettes. Now, ONLY in those frames, each living player gets:
//
//   - a soft glow of his colour (J1 blue, J2 red: playerColor) around his body: the radial glow sprite, added to the
//     picture at a low strength, so it lifts him a little out of the dark without becoming a spotlight (it is small:
//     about his own size, and it never hides whoever stands next to him);
//   - a thin ring of the same colour on the floor around his feet.
//
// Both are FIXED (no pulse, no blinking) and are drawn right after the darkness (drawLighting / drawBlackout), under
// the weather, the bubbles' marks and the HUD. A day or dusk party gets nothing; a blackout brings them in with its
// own fade (blackoutK). A player who is hidden, dead or held in the police car has none.
// ---------------------------------------------------------------------------

const (
	haloGlow  = 0.34 // strength of the glow at its centre (added light, 0..1)
	haloRing  = 0.75 // alpha of the ring
	haloHalfW = 23.0 // half width of the glow, screen px at character scale 1
	haloHalfH = 31.0 // half height
	haloUp    = 19.0 // its centre over the feet
	haloRingW = 13.0 // the ring: half width...
	haloRingH = 5.0  // ...and half height
)

// haloMark: what drawPlayerHalos drew for a player in the last frame (tests cannot read pixels).
type haloMark struct {
	player int
	x, y   float64 // the feet on screen
	col    color.RGBA
	k      float64
}

var haloMarks []haloMark

// playerHaloK: how dark the frame is for the halo: 0 = no halo (day, dusk, menus), 1 = a night party; a blackout
// fades it in and out.
func (g *Game) playerHaloK() float64 {
	if g.mode != ModePlay || g.lvl == nil || g.lvl.Def == nil || thumbMode {
		return 0
	}
	if !g.todDayLook() { // night: the darkness layer is on (drawLighting)
		return 1
	}
	return clampF(g.blackoutK(), 0, 1)
}

// drawPlayerHalos: the glow and the ring of every player, when the frame is dark.
func (g *Game) drawPlayerHalos(dst *ebiten.Image) {
	haloMarks = haloMarks[:0]
	k := g.playerHaloK()
	if k <= 0 {
		return
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	for i, p := range g.players() {
		if p == nil || p.dead || p.hidden || p.jail.held {
			continue
		}
		c := playerColor(i)
		x, y := math.Round(g.wx(p.pos.X)), math.Round(g.wy(p.pos.Y))
		haloMarks = append(haloMarks, haloMark{i, x, y, c, k})
		if g.as != nil && g.as.glow != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(-48, -48) // the glow sprite is 96 px (genGlow)
			op.GeoM.Scale(haloHalfW*sc/48, haloHalfH*sc/48)
			op.GeoM.Translate(x, y-haloUp*sc)
			op.Blend = ebiten.BlendLighter
			a := float32(haloGlow * k)
			op.ColorScale.Scale(float32(c.R)/255*a, float32(c.G)/255*a, float32(c.B)/255*a, a)
			dst.DrawImage(g.as.glow, op)
		}
		ring := fa(c, haloRing*k)
		for a := 0.0; a < 2*math.Pi; a += 0.07 / sc { // close enough for an unbroken line
			fillRect(dst, math.Round(x+math.Cos(a)*haloRingW*sc), math.Round(y-1+math.Sin(a)*haloRingH*sc), 1, 1, ring)
		}
	}
}
