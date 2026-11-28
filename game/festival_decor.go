package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// DECOR of the festivals: (1) a few small pieces on free ground (trees, pumpkins, balloons...: not solid, never on a
// road, a door, the start or on top of a prop, kept apart from each other) drawn with the people by their y; (2) a
// light layer over the world made of pure functions of the clock (snow, confetti, hearts, bats, fireworks, a string
// of lights over the top edge): no state, no allocations, nothing that can be hit or stood on.
// ---------------------------------------------------------------------------

// festDecor: one piece on the ground.
type festDecor struct {
	kind string
	pos  Vec // the foot of the piece
	ph   float64
}

// festDecorKinds: the pieces of each festival and how many of each.
var festDecorKinds = map[string][]struct {
	kind string
	n    int
}{
	"navidad":   {{"tree", 5}, {"gift", 4}},
	"halloween": {{"pumpkin", 8}, {"candle", 3}},
	"valentin":  {{"rose", 6}, {"heartsign", 3}},
	"carnaval":  {{"balloons", 6}, {"drum", 2}},
	"nuevo":     {{"balloons", 5}, {"star", 3}},
}

const (
	festDecorGap   = 38.0 // between two pieces
	festDecorStart = 56.0 // from the start of a player
	festDecorEdge  = 30.0 // from the border of the level
)

// festBlocked: ground where a piece must not go: the roads, the rails, the doors, the props.
func festBlocked(d *LevelDef, p Vec) bool {
	if d.Road.W > 0 && d.Road.Grow(14).Has(p.X, p.Y) {
		return true
	}
	for _, s := range d.Roads {
		if s.R.Grow(14).Has(p.X, p.Y) {
			return true
		}
	}
	for _, y := range d.Lanes {
		if math.Abs(p.Y-y) < 24 {
			return true
		}
	}
	for _, y := range d.Tracks {
		if math.Abs(p.Y-y) < 30 {
			return true
		}
	}
	for _, dr := range d.Doors {
		if dr.R.Grow(26).Has(p.X, p.Y) {
			return true
		}
	}
	for _, pr := range d.Props {
		if math.Hypot(pr.X-p.X, pr.Y-p.Y) < 22 {
			return true
		}
	}
	return false
}

// festPlaceDecor: choose the places of the pieces with the festival's own dice.
func (g *Game) festPlaceDecor(rng *rand.Rand) {
	f := &festCur
	l := g.lvl
	d := l.Def
	var starts []Vec
	starts = append(starts, d.Start)
	for _, p := range g.players() {
		if p != nil {
			starts = append(starts, p.pos)
		}
	}
	for _, k := range festDecorKinds[f.def.id] {
		for n := 0; n < k.n; n++ {
			for try := 0; try < 160; try++ {
				p := Vec{math.Round(festDecorEdge + rng.Float64()*(d.W-2*festDecorEdge)), math.Round(festDecorEdge + 20 + rng.Float64()*(d.H-2*festDecorEdge-20))}
				if !twistFree(l, p) || festBlocked(d, p) {
					continue
				}
				ok := true
				for _, s := range starts {
					if dist(s, p) < festDecorStart {
						ok = false
					}
				}
				for _, o := range f.decor {
					if dist(o.pos, p) < festDecorGap {
						ok = false
					}
				}
				if !ok {
					continue
				}
				f.decor = append(f.decor, festDecor{kind: k.kind, pos: p, ph: rng.Float64() * 6})
				break
			}
		}
	}
}

// festDrawItems: the pieces and the NPC, to sort with the people (draw.go).
func (g *Game) festDrawItems(screen *ebiten.Image) []drawItem {
	f := g.festNow()
	if f == nil {
		return nil
	}
	var out []drawItem
	for i := range f.decor {
		dc := f.decor[i]
		out = append(out, drawItem{dc.pos.Y, func() { g.festDrawPiece(screen, f, dc) }})
	}
	if f.npc != nil {
		out = append(out, drawItem{f.npc.pos.Y, func() { g.festDrawNPC(screen, f) }})
	}
	return out
}

// festDecorBack: under everything (nothing yet: the pieces are drawn with the people).
func (g *Game) festDecorBack(dst *ebiten.Image, f *festRun) {}

// fh: a small deterministic hash in [0,1) of (i, k).
func fh(i int, k uint32) float64 {
	x := uint32(i)*2654435761 + k*40503 + 12345
	x ^= x >> 13
	x *= 1274126177
	x ^= x >> 16
	return float64(x&0xffff) / 65536
}

func fa(c color.RGBA, a float64) color.RGBA {
	a = clampF(a, 0, 1)
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(255 * a)}
}

// festDecorFront: over the world, under the bubbles and the HUD.
func (g *Game) festDecorFront(dst *ebiten.Image, f *festRun) {
	t := f.t
	switch f.def.id {
	case "navidad":
		for i := 0; i < 70; i++ { // snow
			x := fh(i, 1)*screenW + math.Sin(t*0.8+float64(i))*12
			y := math.Mod(t*(16+fh(i, 2)*24)+fh(i, 3)*screenH, screenH)
			s := 1.0
			if fh(i, 4) > 0.7 {
				s = 2
			}
			fillRect(dst, math.Round(math.Mod(x+screenW, screenW)), math.Round(y), s, s, fa(color.RGBA{255, 255, 255, 255}, 0.55+0.35*fh(i, 5)))
		}
		g.festLights(dst, t, []uint32{0xe03a3a, 0x40c060, 0xf0d040, 0x40a0f0}, false)
	case "halloween":
		fillRect(dst, 0, 0, screenW, screenH, fa(color.RGBA{60, 16, 104, 255}, 0.17)) // dusk over the whole party
		for i := 0; i < 4; i++ {                                                      // bats
			x := math.Mod(t*(46+float64(i)*11)+fh(i, 6)*screenW, screenW+60) - 30
			y := 40 + fh(i, 7)*160 + math.Sin(t*2+float64(i)*2)*14
			g.festBat(dst, math.Round(x), math.Round(y), int(t*8)+i)
		}
		for i := 0; i < 3; i++ { // ghosts that drift (decor only: nobody can touch them)
			x := screenW*(0.15+0.3*float64(i)) + math.Sin(t*0.4+float64(i)*2)*90
			y := 120 + 130*fh(i, 8) + math.Sin(t*0.9+float64(i))*16
			g.festGhost(dst, math.Round(x), math.Round(y), t, i)
		}
		g.festLights(dst, t, []uint32{0xf08a20, 0x7a3aa8, 0xf08a20, 0x40c060}, true)
	case "valentin":
		for i := 0; i < 22; i++ { // hearts that rise
			x := fh(i, 1)*screenW + math.Sin(t*0.9+float64(i))*14
			y := screenH - math.Mod(t*(20+fh(i, 2)*20)+fh(i, 3)*screenH, screenH)
			festHeart(dst, math.Round(math.Mod(x+screenW, screenW)), math.Round(y), fa(color.RGBA{240, 90, 140, 255}, 0.4+0.35*fh(i, 4)))
		}
		g.festHearts(dst, f, t)
		g.festLights(dst, t, []uint32{0xf06a9a, 0xe8284a, 0xffb0c8, 0xe8284a}, true)
	case "carnaval":
		cols := []uint32{0x9a5ae0, 0x30c0d0, 0xe8c840, 0xe0409a, 0x60d060}
		for i := 0; i < 90; i++ { // confetti
			x := fh(i, 1)*screenW + math.Sin(t*1.6+float64(i))*18
			y := math.Mod(t*(30+fh(i, 2)*34)+fh(i, 3)*screenH, screenH)
			c := rgb(cols[i%len(cols)])
			fillRect(dst, math.Round(math.Mod(x+screenW, screenW)), math.Round(y), 2, 2, fa(c, 0.85))
		}
		g.festLights(dst, t, cols, true)
	case "nuevo":
		g.festFireworks(dst, t)
		for i := 0; i < 40; i++ { // gold and silver glitter
			x := fh(i, 1) * screenW
			y := math.Mod(t*(14+fh(i, 2)*18)+fh(i, 3)*screenH, screenH)
			c := rgb(0xe8c840)
			if i%2 == 0 {
				c = rgb(0xe8e8f4)
			}
			fillRect(dst, math.Round(x), math.Round(y), 1, 1, fa(c, 0.5+0.4*math.Abs(math.Sin(t*3+float64(i)))))
		}
		g.festLights(dst, t, []uint32{0xe8c840, 0xe8e8f4, 0xe8c840, 0xf0a030}, true)
	}
}

// festLights: the string over the top edge: a wire that sags in swags with a bulb (or a pennant) every 30 px.
func (g *Game) festLights(dst *ebiten.Image, t float64, cols []uint32, pennants bool) {
	wire := color.RGBA{18, 14, 24, 200}
	for x := 0; x < screenW; x += 2 {
		y := 1 + 4*math.Abs(math.Sin(float64(x)/screenW*math.Pi*8))
		fillRect(dst, float64(x), math.Round(y), 2, 1, wire)
	}
	for k := 0; k*30+15 < screenW; k++ {
		x := float64(k*30 + 15)
		y := math.Round(1 + 4*math.Abs(math.Sin(x/screenW*math.Pi*8)))
		c := rgb(cols[k%len(cols)])
		if pennants {
			fillRect(dst, x-1, y+1, 4, 1, c)
			fillRect(dst, x, y+2, 2, 1, c)
		} else {
			on := 0.55 + 0.45*math.Abs(math.Sin(t*2.4+float64(k)*0.9))
			fillRect(dst, x-1, y+1, 3, 3, fa(c, on))
		}
	}
}

// festHeart: a 5x4 heart whose top-left is (x, y).
func festHeart(dst *ebiten.Image, x, y float64, c color.RGBA) {
	fillRect(dst, x, y, 2, 1, c)
	fillRect(dst, x+3, y, 2, 1, c)
	fillRect(dst, x, y+1, 5, 1, c)
	fillRect(dst, x+1, y+2, 3, 1, c)
	fillRect(dst, x+2, y+3, 1, 1, c)
}

// festHearts: a heart over each pair of guests who stand close and quiet (decor: nobody changes state), at most 6.
func (g *Game) festHearts(dst *ebiten.Image, f *festRun, t float64) {
	n := 0
	gs := g.guests
	for i := 0; i < len(gs) && n < 6; i++ {
		a := gs[i]
		if a == nil || a.out() {
			continue
		}
		for j := i + 1; j < len(gs) && n < 6; j++ {
			b := gs[j]
			if b == nil || b.out() || dist(a.pos, b.pos) > 22 {
				continue
			}
			mx, my := (a.pos.X+b.pos.X)/2, math.Min(a.pos.Y, b.pos.Y)-40+math.Sin(t*3+float64(i))*2
			festHeart(dst, g.wx(math.Round(mx))-2, g.wy(math.Round(my)), color.RGBA{255, 90, 140, 255})
			n++
			break
		}
	}
}

// festBat: a bat of 9x4 that flaps.
func (g *Game) festBat(dst *ebiten.Image, x, y float64, ph int) {
	c := color.RGBA{14, 10, 20, 255}
	fillRect(dst, x+3, y+1, 3, 2, c)
	if ph%2 == 0 {
		fillRect(dst, x, y, 3, 1, c)
		fillRect(dst, x+6, y, 3, 1, c)
		fillRect(dst, x+1, y+1, 2, 1, c)
		fillRect(dst, x+6, y+1, 2, 1, c)
	} else {
		fillRect(dst, x, y+2, 3, 1, c)
		fillRect(dst, x+6, y+2, 3, 1, c)
		fillRect(dst, x+1, y+1, 2, 1, c)
		fillRect(dst, x+6, y+1, 2, 1, c)
	}
}

// festGhost: a see-through sheet with two eyes and a wavy hem.
func (g *Game) festGhost(dst *ebiten.Image, x, y, t float64, i int) {
	c := color.RGBA{225, 230, 245, 255}
	c = fa(c, 0.42)
	fillRect(dst, x+2, y, 6, 1, c)
	fillRect(dst, x+1, y+1, 8, 1, c)
	fillRect(dst, x, y+2, 10, 8, c)
	for k := 0; k < 5; k++ {
		if (k+int(t*3)+i)%2 == 0 {
			fillRect(dst, x+float64(k*2), y+10, 2, 2, c)
		} else {
			fillRect(dst, x+float64(k*2), y+10, 2, 1, c)
		}
	}
	e := color.RGBA{20, 16, 40, 200}
	fillRect(dst, x+2, y+3, 2, 2, e)
	fillRect(dst, x+6, y+3, 2, 2, e)
	fillRect(dst, x+4, y+6, 2, 2, e)
}

// festFireworks: three bursts high up, each on its own beat (the dots go out and fade).
func (g *Game) festFireworks(dst *ebiten.Image, t float64) {
	cols := []uint32{0xe8c840, 0xff6aa0, 0x60d0ff}
	for k := 0; k < 3; k++ {
		period := 3.4
		ph := math.Mod(t+float64(k)*1.1, period) / period
		if ph > 0.7 {
			continue
		}
		r := 4 + 36*ph/0.7
		a := 1 - ph/0.7
		cx := 150 + float64(k)*330 + math.Sin(float64(k)*3+math.Floor((t+float64(k)*1.1)/period)*5)*60
		cy := 70 + 30*float64(k%2)
		for i := 0; i < 14; i++ {
			an := float64(i) / 14 * 2 * math.Pi
			fillRect(dst, math.Round(cx+math.Cos(an)*r), math.Round(cy+math.Sin(an)*r), 2, 2, fa(rgb(cols[k]), a*0.9))
		}
	}
}

// festDrawPiece: one piece on the ground (base at its pos).
func (g *Game) festDrawPiece(dst *ebiten.Image, f *festRun, dc festDecor) {
	x, y := g.wx(dc.pos.X), g.wy(dc.pos.Y)
	t := f.t + dc.ph
	fillRect(dst, x-5, y-1, 10, 2, color.RGBA{0, 0, 0, 50})
	switch dc.kind {
	case "tree":
		fillRect(dst, x-1, y-4, 3, 4, rgb(0x6a4220))
		fillRect(dst, x-6, y-9, 13, 5, rgb(0x1f7a3a))
		fillRect(dst, x-5, y-14, 11, 5, rgb(0x2a9a48))
		fillRect(dst, x-3, y-18, 7, 4, rgb(0x34b05a))
		fillRect(dst, x-1, y-21, 3, 3, rgb(0xf0d040))
		for k, p := range [][2]float64{{-4, -8}, {3, -10}, {-2, -13}, {2, -16}, {-5, -5}} {
			c := rgb([]uint32{0xe03a3a, 0xf0d040, 0x40a0f0}[k%3])
			fillRect(dst, x+p[0], y+p[1], 2, 2, fa(c, 0.6+0.4*math.Abs(math.Sin(t*2+float64(k)))))
		}
	case "gift":
		cols := []uint32{0xe03a3a, 0x3a7ae0, 0xf0d040, 0x40b060}
		c := rgb(cols[int(dc.pos.X)%len(cols)])
		fillRect(dst, x-5, y-8, 10, 8, c)
		fillRect(dst, x-5, y-8, 10, 1, shade(c, 1.3))
		fillRect(dst, x-1, y-8, 2, 8, rgb(0xf4f4f4))
		fillRect(dst, x-5, y-5, 10, 1, rgb(0xf4f4f4))
		fillRect(dst, x-3, y-10, 3, 2, rgb(0xf4f4f4))
		fillRect(dst, x+1, y-10, 3, 2, rgb(0xf4f4f4))
	case "pumpkin":
		fillRect(dst, x-5, y-8, 11, 8, rgb(0xf08a20))
		fillRect(dst, x-3, y-9, 7, 1, rgb(0xf08a20))
		fillRect(dst, x-1, y-8, 1, 8, rgb(0xd8701a))
		fillRect(dst, x+2, y-8, 1, 8, rgb(0xd8701a))
		fillRect(dst, x-1, y-11, 2, 3, rgb(0x3a8a2a))
		glow := 0.7 + 0.3*math.Sin(t*5)
		e := fa(rgb(0xfff060), glow)
		fillRect(dst, x-4, y-6, 2, 2, e)
		fillRect(dst, x+2, y-6, 2, 2, e)
		fillRect(dst, x-3, y-3, 7, 1, e)
	case "candle":
		fillRect(dst, x-1, y-7, 3, 7, rgb(0xe8e0c8))
		fl := 0.6 + 0.4*math.Abs(math.Sin(t*7))
		fillRect(dst, x, y-10, 1, 3, fa(rgb(0xffd040), fl))
		fillRect(dst, x-3, y-12, 7, 7, fa(rgb(0xffb030), 0.12))
	case "rose":
		fillRect(dst, x, y-6, 1, 6, rgb(0x2a8a3a))
		fillRect(dst, x-3, y-10, 7, 5, rgb(0xe8284a))
		fillRect(dst, x-1, y-9, 3, 3, rgb(0xff6a88))
		fillRect(dst, x-3, y-4, 3, 1, rgb(0x2a8a3a))
	case "heartsign":
		fillRect(dst, x, y-9, 1, 9, rgb(0x6a4220))
		festHeart(dst, x-5, y-17+math.Round(math.Sin(t*2)), rgb(0xf06a9a))
		festHeart(dst, x-3, y-14+math.Round(math.Sin(t*2)), rgb(0xe8284a))
	case "balloons":
		cols := []uint32{0xe03a3a, 0x3a7ae0, 0xe8c840, 0xe0409a, 0x40c0a0}
		if f.def.id == "nuevo" {
			cols = []uint32{0xe8c840, 0xe8e8f4, 0xf0a030}
		}
		fillRect(dst, x, y-12, 1, 12, rgb(0xd0d0d8))
		for k := 0; k < 3; k++ {
			c := rgb(cols[(int(dc.pos.X)+k)%len(cols)])
			bx := x - 6 + float64(k)*5
			by := y - 26 - float64(k%2)*3 + math.Round(math.Sin(t*1.5+float64(k)))
			fillRect(dst, bx, by, 5, 6, c)
			fillRect(dst, bx+1, by-1, 3, 1, c)
			fillRect(dst, bx+1, by+1, 1, 2, fa(color.RGBA{255, 255, 255, 255}, 0.6))
			fillRect(dst, bx+2, by+6, 1, 6, rgb(0xd0d0d8))
		}
	case "drum":
		fillRect(dst, x-5, y-9, 11, 9, rgb(0xe0409a))
		fillRect(dst, x-5, y-10, 11, 2, rgb(0xf4f4f8))
		fillRect(dst, x-5, y-5, 11, 1, rgb(0xe8c840))
	case "star":
		fillRect(dst, x, y-8, 1, 8, rgb(0x6a4220))
		c := rgb(0xe8c840)
		fillRect(dst, x-1, y-16, 3, 8, c)
		fillRect(dst, x-4, y-13, 9, 3, c)
		fillRect(dst, x-3, y-11, 7, 3, c)
		fillRect(dst, x, y-14, 1, 1, rgb(0xffffff))
	}
}
