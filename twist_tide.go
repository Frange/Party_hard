package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 57 · MAREA (MIAMI BEACH and the random PLAYA: Sky "sea" with no outline). Some parties (tideChance) the
// tide comes and goes in a cycle of 60-90 s: low for a while, rising (~10 s, the line "¡Sube la marea!"), high, and
// going back. The water is painted over the strip of sand next to the sea, with an animated foam line where it ends.
//   - NOTHING becomes solid: the player crosses the water (slower, tideSlowK) and nobody can be trapped
//   - with the tide up, the guests standing about in the water walk out to the dry sand (they crowd in the rest)
//   - a body left in the water while it is up is carried away by the sea: it disappears like a hidden body
//     (it is not evidence any more, nobody can find it), with the points of hiding one if it was the player's.
//     HOW IT COUNTS: it is still a kill. BAJAS x/N is total - alive (hud.go): the dead stay dead and g.total is
//     never touched, so neither number changes when the sea takes the body.
// ---------------------------------------------------------------------------

const (
	tideChance = 0.65 // share of the beach parties with a tide
	tideDepth  = 46.0 // px of sand covered at high tide
	tideSlowK  = 0.62 // the player wading through the water
	tideWet    = 0.55 // from this height on the strip counts as under water (guests leave, bodies go)
)

type twistTide struct {
	twistNop
	lvl       *Level
	rng       *rand.Rand
	shore     float64 // top of the sand (seaShoreY)
	period    float64
	off       float64 // phase offset (s)
	rising    bool    // the warning of this cycle was given
	moveT     float64 // next look at the guests in the water
	washed    []tideWash
	taken     int     // bodies the sea took (tests)
	lastLevel float64 // the height of the last tick
}

// tideWash: a body the sea is carrying away (drawn fading toward the sea for a second and a half).
type tideWash struct {
	cs   *CharSet
	pos  Vec
	born float64
}

func beachParty(d *LevelDef) bool {
	if d == nil || d.Sky != "sea" || d.Shape != nil {
		return false
	}
	for _, f := range d.Floors {
		if f.Kind == "sand" {
			return true
		}
	}
	return false
}

func init() {
	twistRegister(&twistDef{
		id: "tide", chance: tideChance, match: beachParty,
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl {
			t := &twistTide{lvl: g.lvl, rng: rng, shore: seaShoreY(g.lvl.Def), period: 60 + rng.Float64()*30}
			t.off = rng.Float64() * 0.25 * t.period // the first rise comes after 9-36 s
			if forced {
				t.off = 0.55*t.period - 2 // up after 2 s (captures, tests)
			}
			return t
		},
	})
}

// level: 0 low .. 1 high at time now. Cycle: low 40 %, rising 15 %, high 30 %, falling 15 %.
func (t *twistTide) level(now float64) float64 {
	u := math.Mod((now+t.off)/t.period, 1)
	switch {
	case u < 0.40:
		return 0
	case u < 0.55:
		return twistSmooth((u - 0.40) / 0.15)
	case u < 0.85:
		return 1
	}
	return 1 - twistSmooth((u-0.85)/0.15)
}

// waterY: where the water ends now (the foam line, without its little waves).
func (t *twistTide) waterY(now float64) float64 { return t.shore + tideDepth*t.level(now) }

// wet: p is under the water now (and the tide is high enough to count).
func (t *twistTide) wet(now float64, p Vec) bool {
	return t.level(now) >= tideWet && p.Y < t.waterY(now)-2
}

func (t *twistTide) on() bool { return t.lastLevel >= tideWet }

func (t *twistTide) tick(g *Game, dt float64) {
	if t.lvl != g.lvl {
		return
	}
	h := t.level(g.time)
	t.lastLevel = h
	u := math.Mod((g.time+t.off)/t.period, 1)
	if u >= 0.40 && u < 0.55 {
		if !t.rising {
			t.rising = true
			g.say("¡Sube la marea!")
		}
	} else if u < 0.40 {
		t.rising = false
	}
	if h < tideWet {
		return
	}
	// bodies in the water: the sea takes them
	for i := 0; i < len(g.bodies); i++ {
		b := g.bodies[i]
		if !t.wet(g.time, b.pos) || !g.twistBodyFree(b) || b.fallT > 0 {
			continue
		}
		g.removeBody(b)
		i--
		t.taken++
		if b.cs != nil && !b.bagged {
			t.washed = append(t.washed, tideWash{b.cs, b.pos, g.time})
		}
		if b.byPlayer {
			if g.rt != nil {
				g.rt.hid++ // RETO "Limpieza" (reto.go): the sea hid it
			}
			g.objBump(objHid, 1) // the objective of the level too (levelobjectives.go)
			g.award(b.pos, 20, "cadáver")
		}
		g.say("El mar se ha llevado un cuerpo.")
	}
	// guests standing about in the water walk out to the dry sand
	if t.moveT -= dt; t.moveT > 0 {
		return
	}
	t.moveT = 0.5
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.keep || gu.py != nil || !t.wet(g.time, gu.pos) {
			continue
		}
		switch {
		case gu.state == gIdle || gu.state == gDance:
		case gu.state == gGoto && gu.dur < 100 && len(gu.path) > 0 && t.wet(g.time, gu.path[len(gu.path)-1]):
		default:
			continue // busy with something else (an event, a call, a fight...): left alone
		}
		if dst, ok := t.dryPlace(g, gu.pos); ok {
			if p := g.lvl.PathG(gu.pos, dst); p != nil {
				gu.path = p
				gu.state, gu.next, gu.dur = gGoto, gIdle, 1
			}
		}
	}
}

// dryPlace: a roam point clear of the water (the high tide line plus a margin), preferably near.
func (t *twistTide) dryPlace(g *Game, from Vec) (Vec, bool) {
	line := t.shore + tideDepth + 10
	best, bd := Vec{}, math.Inf(1)
	for k := 0; k < 10; k++ {
		p := g.lvl.RandomRoam(t.rng)
		if p.Y < line {
			continue
		}
		if d := dist(p, from); d < bd {
			best, bd = p, d
		}
	}
	if math.IsInf(bd, 1) {
		p := g.lvl.NearestFree(Vec{from.X, line + 16})
		return p, p.Y >= line
	}
	return best, true
}

// speedMul: wading through the water is slow (but always possible).
func (t *twistTide) speedMul(g *Game, p *Player) float64 {
	if t.lvl == g.lvl && t.level(g.time) > 0.2 && p.pos.Y < t.waterY(g.time) {
		return tideSlowK
	}
	return 1
}

// drawBack: the water over the sand, its foam line and the bodies being carried away.
func (t *twistTide) drawBack(g *Game, dst *ebiten.Image) {
	if t.lvl != g.lvl {
		return
	}
	h := t.level(g.time)
	top := t.shore - seaShoreGap - 2
	const col = 8.0
	for x := 0.0; x < g.lvl.Def.W; x += col {
		wv := 1.6*math.Sin(x/23+g.time*1.7) + 1.0*math.Sin(x/9-g.time*2.3)
		y := math.Round(t.shore + tideDepth*h + wv*h)
		if y > top {
			bgRect(dst, g.wx(x), g.wy(top), col*wk, (y-top)*wk, rgba(0x2a4c9c, 190))
			bgRect(dst, g.wx(x), g.wy(top), col*wk, math.Max(1, (y-top)*0.4)*wk, rgba(0x203a80, 150))
			if sh := math.Sin(x/31 + g.time*1.3); sh > 0.55 && y-top > 14 { // a glint on the water
				bgRect(dst, g.wx(x+2), g.wy(math.Round(top+(y-top)*0.6)), 4*wk, 1*wk, rgba(0xbfe0ff, uint8(140*(sh-0.55)/0.45)))
			}
		}
		if h > 0.02 {
			// the wet sand the water leaves, then the foam on the edge (gaps that come and go)
			bgRect(dst, g.wx(x), g.wy(y), col*wk, 5*wk, rgba(0x000000, 55))
			if math.Sin(x/13+g.time*3.1) > -0.6 {
				bgRect(dst, g.wx(x), g.wy(y-1), col*wk, 2*wk, rgba(0xf0f8ff, 230))
			}
			if math.Sin(x/17-g.time*2.2) > 0.1 { // a second, fainter line of foam behind
				bgRect(dst, g.wx(x+1), g.wy(y-5), (col-2)*wk, 1*wk, rgba(0xe0f0ff, 120))
			}
		}
	}
	keep := t.washed[:0]
	for _, w := range t.washed {
		k := (g.time - w.born) / 1.5
		if k >= 1 {
			continue
		}
		keep = append(keep, w)
		im := w.cs.lying(false)
		op := &ebiten.DrawImageOptions{}
		bw, bh := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
		op.GeoM.Translate(math.Round(g.wx(w.pos.X)-bw/2), math.Round(g.wy(w.pos.Y-k*18)-bh+2))
		op.ColorScale.ScaleAlpha(float32(0.8 * (1 - k)))
		dst.DrawImage(im, op)
	}
	t.washed = keep
}
