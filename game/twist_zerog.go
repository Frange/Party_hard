package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 59 · GRAVEDAD CERO (ESTACIÓN ESPACIAL). Some parties on the station (zgChance), once or twice per party, a
// short alarm sounds with a red light at the edges and the line "¡Gravedad cero!"; zgWarn seconds later, for 6-8 s:
//   - the guests float (drawn raised over their shadow, swaying, turning round) and walk slowly and smoothly
//   - the bodies drift slowly (they bounce off what is solid, never leave the station)
//   - the player, the guards, the police and the killers move slower and with inertia too
// The movement is ice.go's machinery (slipAt answers slipZeroG everywhere while it lasts), so the collisions stay
// exactly the same and the paths are followed as on the ice. When it ends everybody walks again (followIce and
// iceMovePlayer clear the speed off the slippery ground) and the line "Vuelve la gravedad." shows.
// ---------------------------------------------------------------------------

const (
	zgChance = 0.7 // share of the station's parties that have it
	zgWarn   = 1.5 // seconds of alarm before floating
	zgRamp   = 0.6 // seconds to rise / to land (drawing)
)

const (
	zgWait = iota
	zgAlarm
	zgFloat
)

type twistZeroG struct {
	twistNop
	lvl   *Level
	rng   *rand.Rand
	at    []float64 // when each alarm starts (g.time)
	dur   []float64 // how long each floating lasts
	i     int       // the episode that comes next / is running
	phase int
	t0    float64 // start of the current phase
	bodyV map[*Body]Vec
	ended int // episodes finished (tests)
}

// zgLive: the zero gravity of the party in play (slipAt has no Game at hand).
var zgLive *twistZeroG

// zeroGOn: everybody is floating in this level right now.
func zeroGOn(l *Level) bool {
	return l != nil && zgLive != nil && zgLive.lvl == l && zgLive.phase == zgFloat
}

func stationParty(d *LevelDef) bool { return twistIs(d, "station", "ESTACIÓN ESPACIAL") }

func init() {
	twistRegister(&twistDef{
		id: "zerog", chance: zgChance, match: stationParty,
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl {
			z := &twistZeroG{lvl: g.lvl, rng: rng, bodyV: map[*Body]Vec{}}
			n := 1
			if rng.Float64() < 0.45 {
				n = 2
			}
			first := 35 + rng.Float64()*75
			if forced {
				n, first = 2, 5 // after the title of the party (captures, tests)
			}
			z.at = append(z.at, first)
			if n == 2 {
				z.at = append(z.at, first+70+rng.Float64()*70)
			}
			for range z.at {
				z.dur = append(z.dur, 6+rng.Float64()*2)
			}
			zgLive = z
			return z
		},
	})
}

func (z *twistZeroG) on() bool { return z.phase != zgWait }

// floatK: 0 on the floor .. 1 fully floating (eases in and out).
func (z *twistZeroG) floatK(now float64) float64 {
	if z.phase != zgFloat {
		return 0
	}
	t := now - z.t0
	return twistSmooth(t/zgRamp) * twistSmooth((z.dur[z.i]-t)/zgRamp)
}

func (z *twistZeroG) tick(g *Game, dt float64) {
	if z.lvl != g.lvl {
		return
	}
	switch z.phase {
	case zgWait:
		if z.i < len(z.at) && g.time >= z.at[z.i] {
			z.phase, z.t0 = zgAlarm, g.time
			if g.snd != nil {
				g.sfxOnce("zerog_alarm", zgAlarmSound)
				g.snd.Play("zerog_alarm")
			}
			g.say("¡Gravedad cero!")
		}
	case zgAlarm:
		if g.time >= z.t0+zgWarn {
			z.phase, z.t0 = zgFloat, g.time
			z.bodyV = map[*Body]Vec{}
		}
	case zgFloat:
		z.driftBodies(g, dt)
		if g.time >= z.t0+z.dur[z.i] {
			z.phase = zgWait
			z.i++
			z.ended++
			g.say("Vuelve la gravedad.")
		}
	}
}

// driftBodies: the bodies nobody holds drift slowly and bounce off the solids.
func (z *twistZeroG) driftBodies(g *Game, dt float64) {
	for _, b := range g.bodies {
		if !g.twistBodyFree(b) || b.fallT > 0 {
			continue
		}
		v, ok := z.bodyV[b]
		if !ok {
			a := z.rng.Float64() * 2 * math.Pi
			s := 6 + z.rng.Float64()*5
			v = Vec{math.Cos(a) * s, math.Sin(a) * s}
		}
		// axis by axis: the component that meets something solid bounces back
		if n := (Vec{b.pos.X + v.X*dt, b.pos.Y}); twistFree(g.lvl, n) {
			b.pos = n
		} else {
			v.X = -v.X
		}
		if n := (Vec{b.pos.X, b.pos.Y + v.Y*dt}); twistFree(g.lvl, n) {
			b.pos = n
		} else {
			v.Y = -v.Y
		}
		z.bodyV[b] = v
	}
}

func (z *twistZeroG) speedMul(*Game, *Player) float64 { return 1 } // the slowness is slipZeroG.speed (ice.go)

// guestDraw: raised over the shadow, a little sway, turning round slowly.
func (z *twistZeroG) guestDraw(g *Game, gu *Guest, pos *Vec, yoff *float64, dir *Dir) {
	f := z.floatK(g.time)
	if f <= 0 {
		return
	}
	*yoff -= math.Round(f * (12 + 4*math.Sin(g.time*2+gu.off)))
	pos.X += math.Round(f * 1.5 * math.Sin(g.time*1.3+gu.off))
	if f > 0.5 {
		*dir = Dir(int(g.time*1.5+gu.off*3) % 4)
	}
}

// drawFront: the alarm (red light pulsing at the edges of the screen, weaker while floating) and the warning
// "¡Gravedad cero!" in a box in the middle of the screen during the alarm and the first seconds afloat.
func (z *twistZeroG) drawFront(g *Game, dst *ebiten.Image) {
	z.drawEdges(g, dst)
	if z.phase == zgAlarm || (z.phase == zgFloat && g.time-z.t0 < zgBanner) {
		z.drawBanner(g, dst)
	}
}

const zgBanner = 2.0 // seconds the warning box stays once floating

// zgBannerRect: the box of the warning (whole pixels, centred, clear of the edges) for a text width tw at scale 2.
func zgBannerRect(sw, sh, tw float64) Rect {
	w, h := math.Round(tw+28), 46.0
	return Rect{math.Round((sw - w) / 2), math.Round(sh*0.42 - h/2), w, h}
}

func (z *twistZeroG) drawBanner(g *Game, dst *ebiten.Image) {
	s := "¡Gravedad cero!"
	sw, sh := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	r := zgBannerRect(sw, sh, g.textW(s, 2))
	fillRect(dst, r.X, r.Y, r.W, r.H, rgba(0x1a0408, 220))
	edge := rgb(0xff4050)
	if z.phase == zgAlarm && int((g.time-z.t0)*4)%2 == 1 {
		edge = rgb(0xffd0d4)
	}
	fillRect(dst, r.X, r.Y, r.W, 2, edge)
	fillRect(dst, r.X, r.Y+r.H-2, r.W, 2, edge)
	fillRect(dst, r.X, r.Y, 2, r.H, edge)
	fillRect(dst, r.X+r.W-2, r.Y, 2, r.H, edge)
	g.drawText(dst, s, r.X+14, r.Y+7, rgb(0xffe0e4), 2)
}

func (z *twistZeroG) drawEdges(g *Game, dst *ebiten.Image) {
	var a float64
	switch z.phase {
	case zgAlarm:
		s := 0.5 + 0.5*math.Sin((g.time-z.t0)*math.Pi*4)
		a = 70 + 90*s
	case zgFloat:
		a = 26 * z.floatK(g.time)
	default:
		return
	}
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	for i := 0.0; i < 4; i++ {
		c := rgba(0xff2030, uint8(a*(1-i/4)))
		d := i * 3
		fillRect(dst, d, d, w-2*d, 3, c)
		fillRect(dst, d, h-d-3, w-2*d, 3, c)
		fillRect(dst, d, d+3, 3, h-2*d-6, c)
		fillRect(dst, w-d-3, d+3, 3, h-2*d-6, c)
	}
}

// zgAlarmSound: two short alternating tones, twice (not looped).
func zgAlarmSound() []byte {
	return mix(tone(880, 0.16, 0.3, 6, 0), shift(tone(620, 0.16, 0.3, 6, 0), 0.2),
		shift(tone(880, 0.16, 0.3, 6, 0), 0.4), shift(tone(620, 0.16, 0.3, 6, 0), 0.6))
}
