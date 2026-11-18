package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 58 · OLEAJE (BARCO PIRATA and CRUCERO NOCTURNO). Some parties (swayChance) the sea is rough and the ship
// rocks from side to side (a period of 7-10 s, stronger and calmer by turns):
//   - the view does NOT rock (the sea and the sky stay still; camOff is zero)
//   - the guests stagger: walking or standing they lean to the low side and wobble (drawing only)
//   - when it leans hard, what is loose on the deck slides a little to the low side: the guests standing about,
//     the bodies and the weapons on the floor. Each step checks the place is free (twistFree: inside the level,
//     out of every solid, out of the pools) and on deck (swayArea), so nothing ends in a wall, in the sea or out.
// Walls, doors, props and paths never move.
// ---------------------------------------------------------------------------

const (
	swayChance = 0.7
	swayPush   = 7.0  // px/s of slide at the steepest lean
	swayLoose  = 0.45 // from this lean on things slide
)

type twistSway struct {
	twistNop
	lvl    *Level
	period float64
	ph     float64
	area   Rect
	tiltV  float64 // the lean of the last tick (-1 port .. 1 starboard)
	slid   float64 // px slid in total (tests)
	said   bool
	cols   []swayCol // the deck in columns, for the shading of the lean
}

// swayCol: a column of the deck (inside the outline of the ship).
type swayCol struct{ x, y0, y1 float64 }

const swayColW = 8.0

// deckCols: the columns of the deck inside the ship's outline (built once per party).
func deckCols(d *LevelDef, a Rect) []swayCol {
	var out []swayCol
	for x := a.X; x < a.X+a.W; x += swayColW {
		y0, y1 := -1.0, -1.0
		for y := a.Y; y < a.Y+a.H; y += 4 {
			if d.Shape == nil || d.Shape(x+swayColW/2, y, 0) {
				if y0 < 0 {
					y0 = y
				}
				y1 = y + 4
			}
		}
		if y0 >= 0 {
			out = append(out, swayCol{x, y0, y1})
		}
	}
	return out
}

func shipParty(d *LevelDef) bool {
	return twistIs(d, "pirate", "BARCO PIRATA") || twistIs(d, "boat", "CRUCERO NOCTURNO")
}

// swayArea: the deck that rocks (the hull of the cruise; the biggest "galleon" floor of the pirate ship, not its dock).
func swayArea(d *LevelDef) Rect {
	if d.Hull && d.HullRect.W > 0 {
		return d.HullRect
	}
	var best Rect
	for _, f := range d.Floors {
		if (f.Kind == "galleon" || f.Kind == "deck") && f.R.W*f.R.H > best.W*best.H {
			best = f.R
		}
	}
	if best.W == 0 {
		best = Rect{0, 0, d.W, d.H}
	}
	return best
}

func init() {
	twistRegister(&twistDef{
		id: "sway", chance: swayChance, match: shipParty,
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl {
			s := &twistSway{lvl: g.lvl, period: 7 + rng.Float64()*3, area: swayArea(g.lvl.Def)}
			s.cols = deckCols(g.lvl.Def, s.area)
			s.ph = rng.Float64() * s.period
			if forced {
				s.ph = s.period/4 - 5 // leaning hard to starboard at 5 s (captures)
			}
			return s
		},
	})
}

// tilt: the lean at time now, -1..1. A slow swell changes the strength between 0.55 and 1.
func (s *twistSway) tilt(now float64) float64 {
	t := now + s.ph
	amp := 0.775 + 0.225*math.Cos(2*math.Pi*t/(s.period*4.3))
	return amp * math.Sin(2*math.Pi*t/s.period)
}

func (s *twistSway) on() bool { return math.Abs(s.tiltV) >= swayLoose }

func (s *twistSway) tick(g *Game, dt float64) {
	if s.lvl != g.lvl {
		return
	}
	tl := s.tilt(g.time)
	s.tiltV = tl
	if !s.said && g.time > 4 {
		s.said = true
		g.say("¡Mar picado! El barco se mece.")
	}
	if math.Abs(tl) < swayLoose {
		return
	}
	k := (math.Abs(tl) - swayLoose) / (1 - swayLoose)
	step := Vec{math.Copysign(swayPush*k*dt, tl), 0}
	in := func(p Vec) bool { return s.area.Has(p.X, p.Y) }
	slide := func(p *Vec) {
		if !in(*p) {
			return
		}
		n := *p
		if twistNudge(g.lvl, &n, step) && in(n) {
			s.slid += math.Abs(n.X - p.X)
			*p = n
		}
	}
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.keep || gu.py != nil || len(gu.path) > 0 {
			continue
		}
		if gu.state == gIdle || gu.state == gDance {
			slide(&gu.pos)
		}
	}
	for _, b := range g.bodies {
		if g.twistBodyFree(b) && b.fallT <= 0 {
			slide(&b.pos)
		}
	}
	for _, w := range g.weapons {
		p := Vec{w.X, w.Y}
		slide(&p)
		if dx := p.X - w.X; dx != 0 {
			w.X += dx
			w.Foot.X += dx
		}
	}
}

// camOff: the view stays still (the player found the rocking background sickening): the swell only shows in the
// staggering guests, the sliding things and the shade of the deck, never in the sea, the sky or the camera.
func (s *twistSway) camOff(g *Game) Vec { return Vec{} }

// guestDraw: they lean to the low side and wobble while they walk (drawing only).
func (s *twistSway) guestDraw(g *Game, gu *Guest, pos *Vec, _ *float64, _ *Dir) {
	if !s.area.Has(gu.pos.X, gu.pos.Y) {
		return
	}
	tl := s.tilt(g.time)
	dx := 1.5 * tl
	if gu.moving {
		dx += 1.6 * math.Sin(g.time*5+gu.off*2) * (0.4 + 0.6*math.Abs(tl))
	}
	pos.X += math.Round(dx)
}

// drawBack: the deck darkens on the low side and catches a little light on the high one (under props and people).
func (s *twistSway) drawBack(g *Game, dst *ebiten.Image) {
	if s.lvl != g.lvl || s.area.W <= 0 {
		return
	}
	tl := s.tilt(g.time)
	cx, hw := s.area.X+s.area.W/2, s.area.W/2
	for _, c := range s.cols {
		side := (c.x + swayColW/2 - cx) / hw // -1 left .. 1 right
		k := side * tl                       // > 0: this side is going down
		if k > 0.05 {
			bgRect(dst, g.wx(c.x), g.wy(c.y0), swayColW*wk, (c.y1-c.y0)*wk, rgba(0x000010, uint8(90*k)))
		} else if k < -0.05 {
			bgRect(dst, g.wx(c.x), g.wy(c.y0), swayColW*wk, (c.y1-c.y0)*wk, rgba(0xffe0b0, uint8(-30*k)))
		}
	}
}
