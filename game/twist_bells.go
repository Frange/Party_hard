package game

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 65 · LA HORA DE LAS CAMPANAS (v1.4.1): PARÍS, ALCALÁ DE HENARES and GUADALAJARA. Once in some parties
// (bellsChance, own dice of twist.go) the bells of the town's tower ring and the town stops to look at it:
//   - the free guests (rxCalm: nobody held by a party event, a performer, the caller...) that were standing, walking,
//     dancing or drinking stand still bellsHoldMin..bellsHoldMax seconds facing the tower (an idle with a long
//     timer: when it runs out they pick something new by themselves, nothing to undo). Guards and police never stop.
//     A window for the player.
//   - "something more": a flock of doves takes off from the tower and crosses the screen over the square; a few
//     guests say "¡Qué bonito!" or "Amén" and some clap (little sparks over their heads); the bells swing in their
//     openings with sound rings and music notes rising from the tower. No new sound (the game has no bell).
//   - where: the bells already painted on the backdrops, the walls are untouched: ALCALÁ the four bells of the belfry
//     (alcala_backdrop.go alcBelfry), GUADALAJARA the bell of each little tower of the church (gdlChurch), PARÍS the
//     bell tower of the Sacré-Cœur up on Montmartre (paris_backdrop.go).
// Never in the STEALTH mode. `-twist bells -level N` (7 ALCALÁ, 16 GUADALAJARA, PARÍS) rings them at ~3 s.
// ---------------------------------------------------------------------------

const (
	bellsChance  = 0.6
	bellsAtMin   = 40.0 // second of the party they ring, earliest
	bellsAtVar   = 80.0 // ... plus up to this
	bellsHoldMin = 3.0  // seconds the town stands still
	bellsHoldMax = 4.0
	bellsRing    = 4.5 // seconds the bells swing (rings and notes)
	bellsShow    = 9.0 // seconds of the whole show (the doves leave the screen)
	bellsDoves   = 14
	bellsSay     = 3 // guests that speak (the balloons stay few)
	bellsDemoAt  = 3.0
)

var (
	bellsMsg   = "¡Tolón, tolón! Suenan las campanas."
	bellsLines = []string{"¡Qué bonito!", "Amén"}
)

func init() {
	for k, v := range map[string]string{
		bellsMsg:       "Ding, dong! The bells are ringing.",
		"¡Qué bonito!": "How lovely!",
		"Amén":         "Amen",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	twistRegister(&twistDef{
		id: "bells", chance: bellsChance,
		match: func(d *LevelDef) bool { return bellsSpots(d) != nil },
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl { return newTwistBells(g, rng, forced) },
	})
}

// bellSpot: a bell painted on a backdrop: the bell (x, y, w, h) and the dark opening around it that hides the
// painted one while it swings.
type bellSpot struct {
	bx, by, bw, bh int
	ox, oy, ow, oh int
	dark           uint32
}

var (
	bellsAlcala = []bellSpot{
		{680, 34, 4, 5, 677, 33, 10, 8, 0x2e2228}, {700, 34, 4, 5, 697, 33, 10, 8, 0x2e2228},
		{680, 66, 4, 5, 677, 65, 10, 8, 0x2e2228}, {700, 66, 4, 5, 697, 65, 10, 8, 0x2e2228},
	}
	bellsGdl = []bellSpot{
		{567, 38, 6, 6, 565, 36, 10, 9, 0x2e2228}, {685, 38, 6, 6, 683, 36, 10, 9, 0x2e2228},
	}
	bellsParis = []bellSpot{{395, 6, 2, 3, 394, 4, 4, 6, 0x26283a}}
)

// bellsSpots: the bells of the level (nil: a level without the twist).
func bellsSpots(d *LevelDef) []bellSpot {
	switch {
	case twistIs(d, "alcala", alcalaTitle):
		return bellsAlcala
	case twistIs(d, "guadalajara", guadalajaraTitle):
		return bellsGdl
	case twistIs(d, "eiffel", parisTitle):
		return bellsParis
	}
	return nil
}

type twistBells struct {
	twistNop
	rng    *rand.Rand
	spots  []bellSpot
	tower  Vec     // where the town looks (the middle of the bells)
	at     float64 // game time they ring
	rang   bool
	e      float64 // seconds since they rang
	held   []*Guest
	until  []float64 // end of each held guest's stop
	clap   []*Guest  // those who clap
	dovDir float64   // +1 the doves fly right, -1 left
}

func newTwistBells(g *Game, rng *rand.Rand, forced bool) *twistBells {
	b := &twistBells{rng: rng, spots: bellsSpots(g.lvl.Def)}
	var sx, sy float64
	for _, s := range b.spots {
		sx += float64(s.bx) + float64(s.bw)/2
		sy += float64(s.by) + float64(s.bh)/2
	}
	n := float64(len(b.spots))
	b.tower = Vec{sx / n, sy / n}
	b.dovDir = 1
	if b.tower.X > 480 {
		b.dovDir = -1
	}
	b.at = g.time + bellsAtMin + rng.Float64()*bellsAtVar
	if forced {
		b.at = g.time + bellsDemoAt
	}
	return b
}

func (b *twistBells) on() bool { return b.rang && b.e < bellsShow }

func (b *twistBells) tick(g *Game, dt float64) {
	if !b.rang {
		if g.time < b.at {
			return
		}
		b.ring(g)
		return
	}
	b.e += dt
	for i, gu := range b.held { // keep looking at the tower while the stop lasts
		if g.time < b.until[i] && gu.state == gIdle && !gu.out() {
			gu.dir = faceTo(gu.pos, b.tower)
		}
	}
	if b.e >= bellsShow {
		b.held, b.until, b.clap = nil, nil, nil
	}
}

// ring: the bells start; the free guests stop and look at the tower.
func (b *twistBells) ring(g *Game) {
	b.rang, b.e = true, 0
	g.say(bellsMsg)
	said := 0
	for _, gu := range g.guests {
		if !g.rxCalm(gu) {
			continue
		}
		switch gu.state {
		case gIdle, gGoto, gDance, gDrink:
		default:
			continue
		}
		hold := bellsHoldMin + b.rng.Float64()*(bellsHoldMax-bellsHoldMin)
		gu.state, gu.timer, gu.path = gIdle, hold, nil
		gu.lookT = hold + 0.5
		gu.dir = faceTo(gu.pos, b.tower)
		b.held = append(b.held, gu)
		b.until = append(b.until, g.time+hold)
		r := b.rng.Float64()
		switch {
		case said < bellsSay && r < 0.12:
			gu.icon, gu.iconT = bellsLines[b.rng.Intn(len(bellsLines))], 2.2
			said++
		case r < 0.35:
			b.clap = append(b.clap, gu)
		}
	}
}

// ---- drawing ------------------------------------------------------------------------------------------------

var bellsNote = [...]string{
	"..XX.",
	"..X.X",
	"..X..",
	"XXX..",
	"XXX..",
}

func (b *twistBells) drawFront(g *Game, dst *ebiten.Image) {
	if !b.on() {
		return
	}
	e := b.e
	// the bells swing in their openings
	if e < bellsRing+0.6 {
		sw := 0
		if e < bellsRing {
			sw = int(math.Round(math.Sin(e * 2 * math.Pi * 1.4)))
		}
		for _, s := range b.spots {
			ox, oy := g.wx(float64(s.ox)), g.wy(float64(s.oy))
			fillRect(dst, ox, oy, float64(s.ow), float64(s.oh), rgb(s.dark))
			x, y := g.wx(float64(s.bx+sw)), g.wy(float64(s.by))
			bw, bh := float64(s.bw), float64(s.bh)
			fillRect(dst, x+1, y, bw-2, 1, rgb(0x8a6a2c))                  // the crown
			fillRect(dst, x, y+1, bw, bh-2, rgb(0xb08a40))                 // the body
			fillRect(dst, x, y+1, 1, bh-2, rgb(0xd8b464))                  // the shine
			fillRect(dst, x-1, y+bh-2, bw+2, 1, rgb(0x8a6a2c))             // the lip
			fillRect(dst, x+bw/2-float64(sw), y+bh-1, 1, 1, rgb(0x5a4420)) // the clapper, the other way
		}
	}
	// sound rings around each bell (dashed arcs over the top half)
	if e < bellsRing {
		for si, s := range b.spots {
			cx := g.wx(float64(s.bx) + float64(s.bw)/2)
			cy := g.wy(float64(s.by) + float64(s.bh)/2)
			for j := 0; j < 3; j++ {
				ph := math.Mod(e*1.2+float64(j)/3+float64(si)*0.17, 1)
				r := 6 + ph*30
				a := uint8(190 * (1 - ph))
				step := 1.6 / r
				for k, an := 0, -math.Pi-0.6; an <= 0.6; an, k = an+step, k+1 {
					if k%3 == 2 {
						continue
					}
					fillRect(dst, math.Round(cx+math.Cos(an)*r), math.Round(cy+math.Sin(an)*r), 1, 1, rgba(0xfff0c0, a))
				}
			}
		}
	}
	// music notes rising from the tower
	for i := 0; i < 12; i++ {
		born := float64(i) * 0.4
		age := e - born
		if age < 0 || age > 2.2 || born > bellsRing {
			continue
		}
		s := b.spots[i%len(b.spots)]
		x := math.Round(float64(s.bx) + (bgH(i, 41)-0.5)*22 + 3*math.Sin(age*4+float64(i)))
		y := math.Round(float64(s.by) - 8 - 16*age)
		a := uint8(255 * clampF(1.4-age/2.2*1.4, 0, 1))
		for ry, row := range bellsNote {
			for rx, c := range row {
				if c == 'X' {
					fillRect(dst, g.wx(x+float64(rx)), g.wy(y+float64(ry)), 1, 1, rgba(0xffe9a0, a))
				}
			}
		}
	}
	// the guests who clap: two little sparks over the head, on and off
	if e < bellsHoldMax {
		for i, gu := range b.clap {
			if gu.out() || int(e*8+float64(i))%2 == 0 {
				continue
			}
			x, y := g.wx(gu.pos.X), g.wy(gu.pos.Y-24)
			fillRect(dst, x-4, y, 1, 1, rgb(0xfff6c8))
			fillRect(dst, x+3, y-1, 1, 1, rgb(0xfff6c8))
			fillRect(dst, x, y-3, 1, 1, rgb(0xfff6c8))
		}
	}
	// the flock of doves: off the tower and across the square
	for i := 0; i < bellsDoves; i++ {
		age := e - 0.3 - float64(i)*0.07
		if age < 0 {
			continue
		}
		vx := b.dovDir * (95 + 45*bgH(i, 43))
		vy := 18 + 16*bgH(i, 44) // up first, then a long glide down over the square
		x := b.tower.X + (bgH(i, 45)-0.5)*18 + vx*age
		y := b.tower.Y + (bgH(i, 46)-0.5)*8 - 25*age + 0.5*vy*age*age + 2*math.Sin(age*9+float64(i))
		if x < -10 || x > screenW+10 || y > screenH+10 {
			continue
		}
		bellsDove(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), b.dovDir, int(age*12+float64(i))%2 == 0, i%3 == 0)
	}
}

// bellsDove: a dove of 7x6 px at (cx, cy) looking to d (+1 right), wings up or down, grey or white.
func bellsDove(dst *ebiten.Image, cx, cy, d float64, up, white bool) {
	body, wing, head := rgb(0xa4aab8), rgb(0xd8dce4), rgb(0x7a8090)
	if white {
		body, wing, head = rgb(0xeceef2), rgb(0xffffff), rgb(0xc8ccd4)
	}
	fillRect(dst, cx-2, cy, 5, 2, body)
	hx := cx + 3
	if d < 0 {
		hx = cx - 4
	}
	fillRect(dst, hx, cy-1, 2, 2, head)
	bx := hx + 2
	if d < 0 {
		bx = hx - 1
	}
	fillRect(dst, bx, cy, 1, 1, rgb(0xd8a050)) // the beak
	fillRect(dst, cx-2-2*d, cy+1, 2, 1, body)  // the tail
	if up {
		fillRect(dst, cx-1, cy-2, 3, 2, wing)
		fillRect(dst, cx-2*d, cy-3, 2, 1, wing)
	} else {
		fillRect(dst, cx-1, cy+2, 3, 2, wing)
	}
}
