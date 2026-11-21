package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// CIRCUITO DE NASHCAR, v1.8.0 (user): "los invitados a veces pueden cruzar el circuito con riesgo de atropello".
//
// Now and then (every 14-30 s, never more than 2 at a time) a free guest of the party walks from the infield to the
// street through the zebra crossing under the oval (the gate of the fence, ovCrossX0..ovCrossX1), has a look at the
// street, strolls there a few seconds and comes back the same way. They are guests of the party (never new people, so the
// cap of the guests is untouched) and they are given back to the normal life at the end (pevRelease).
//
//   - At the kerb the careful ones (about 2 of 3) wait until no race car is near the crossing; the reckless ones go
//     anyway, and even the careful ones can be caught (the cars are fast and the crossing is long). A car that hits
//     them kills them like every road car does: the kill is nobody's (runover.go: no stars, no points).
//   - Warnings: the zebra is painted on the asphalt; while anybody is crossing, the four beacons at its corners flash
//     amber (drawOvalBeacons) and the guest on the track gets the "¡COCHE!" bubble when a car comes (ovalWarn).
//
// The dice are an own *rand.Rand (g.rng is never moved). Capture: -level 17 (the first crossing leaves at ~10 s).
// ---------------------------------------------------------------------------

const (
	ovCrossX0, ovCrossX1 = 590.0, 650.0 // the zebra (x); the gate of the fence is 10 px wider at each side
	ovCrossCurbY         = 392.0        // the infield side (grass, inside the red-white kerb)
	ovCrossFarY          = 481.0        // the pavement under the fence
	ovCrossMax           = 2
	ovCrossFirst         = 10.0 // seconds before the first crossing
	ovCrossGapMin        = 14.0
	ovCrossGapVar        = 16.0
	ovCrossClearDist     = 400.0 // the careful ones go when no car is nearer than this to the crossing
	ovCrossRecklessP     = 0.25
	ovCrossWaitMax       = 7.0 // a careful one that waited this long goes anyway
	ovCrossWalkMax       = 30.0
)

const (
	ocToCurb   = iota // walking to the kerb of the infield
	ocWaitIn          // at that kerb, looking
	ocCrossOut        // on the zebra, to the street
	ocStroll          // strolling in the street
	ocWaitOut         // at the kerb of the street, looking
	ocCrossIn         // on the zebra, back to the infield
)

type ovalCrosser struct {
	m        *pevMem
	phase    int
	t        float64 // time in this phase
	reckless bool
	x        float64 // his column in the crossing
	hold     float64 // seconds he strolls in the street
}

// ovalCrossing: the state of the crossings of the level (reset at every party: game.go loadLevel).
type ovalCrossing struct {
	list []*ovalCrosser
	next float64
	rng  *rand.Rand
	done int // how many went all the way back (statistics for the tests)
}

// active: somebody is on the way between the two kerbs (the beacons flash).
func (o *ovalCrossing) active() bool {
	for _, c := range o.list {
		if c.phase >= ocWaitIn && c.phase <= ocCrossIn {
			return true
		}
	}
	return false
}

// ovalCrossClear: no race car is near the crossing (x) now.
func (g *Game) ovalCrossClear(x float64) bool {
	for _, c := range g.ovalCars {
		if math.Hypot(c.x-x, c.y-(ovCY+ovIn+25)) < ovCrossClearDist {
			return false
		}
	}
	return true
}

func (g *Game) updateOvalCross(dt float64) {
	o := &g.ovalX
	if o.rng == nil {
		o.rng = rand.New(rand.NewSource(int64(len(g.lvl.Def.Title))*131 + 29))
		o.next = g.time + ovCrossFirst
	}
	// the ones that something else took (a murder, a fright, another event) are let go
	live := o.list[:0]
	for _, c := range o.list {
		if c.m.mine() {
			live = append(live, c)
		} else {
			pevForget(c.m)
		}
	}
	o.list = live
	for _, c := range o.list {
		g.ovalCrosserStep(c, dt)
	}
	live = o.list[:0]
	for _, c := range o.list {
		if c.phase < 0 {
			continue // finished and released
		}
		live = append(live, c)
	}
	o.list = live
	if g.time >= o.next && len(o.list) < ovCrossMax && g.mode == ModePlay && g.testVictim == nil {
		o.next = g.time + ovCrossGapMin + o.rng.Float64()*ovCrossGapVar
		g.ovalCrossStart()
	}
}

// ovalCrossStart: a free guest of the party (the nearest ones to the crossing, one of them by lot) goes to the kerb.
func (g *Game) ovalCrossStart() {
	o := &g.ovalX
	x := (ovCrossX0 + ovCrossX1) / 2
	var pool []*Guest
	for _, gu := range g.guests {
		if !g.pevFreeGuest(gu) || dist(gu.pos, Vec{x, ovCrossCurbY}) > 300 || gu.keep || g.ovalCrossHas(gu) {
			continue
		}
		pool = append(pool, gu)
	}
	if len(pool) == 0 {
		return
	}
	gu := pool[o.rng.Intn(len(pool))]
	c := &ovalCrosser{m: &pevMem{gu: gu}, reckless: o.rng.Float64() < ovCrossRecklessP, x: x + (o.rng.Float64()-0.5)*36,
		hold: 2.5 + o.rng.Float64()*3}
	if !g.pevSendTo(c.m, Vec{c.x, ovCrossCurbY}) {
		return
	}
	o.list = append(o.list, c)
}

func (g *Game) ovalCrossHas(gu *Guest) bool {
	for _, c := range g.ovalX.list {
		if c.m.gu == gu {
			return true
		}
	}
	return false
}

// arrived: the guest has reached the place he was sent to (idle and held).
func ovalArrived(m *pevMem) bool {
	gu := m.gu
	return gu.state == gIdle && gu.timer > 1000
}

func (g *Game) ovalCrosserStep(c *ovalCrosser, dt float64) {
	c.t += dt
	next := func(ph int) { c.phase, c.t = ph, 0 }
	release := func() {
		c.m.gu.hurry = false
		pevRelease(c.m, g.ovalX.rng)
		c.phase = -1
	}
	send := func(y float64, ph int) {
		if g.pevSendTo(c.m, Vec{c.x, y}) {
			c.m.gu.hurry, c.m.gu.hurryT = true, 0 // across the street he runs (guestRunSpeed): ~2 s, under the 2.5 s of the stumble
			next(ph)
		} else {
			release()
		}
	}
	if c.t > ovCrossWalkMax && (c.phase == ocToCurb || c.phase == ocCrossOut || c.phase == ocCrossIn) {
		release() // stuck: back to his life
		return
	}
	switch c.phase {
	case ocToCurb:
		if ovalArrived(c.m) {
			next(ocWaitIn)
		}
	case ocWaitIn, ocWaitOut:
		if c.t > 1 && (c.reckless || c.t > ovCrossWaitMax || g.ovalCrossClear(c.x)) {
			if c.phase == ocWaitIn {
				send(ovCrossFarY, ocCrossOut)
			} else {
				send(ovCrossCurbY, ocCrossIn)
			}
		}
	case ocCrossOut:
		if ovalArrived(c.m) {
			next(ocStroll)
		}
	case ocStroll:
		if c.t > c.hold {
			next(ocWaitOut) // enough street: he looks at the traffic from the far kerb
		}
	case ocCrossIn:
		if ovalArrived(c.m) {
			g.ovalX.done++
			release()
		}
	}
}

// ---- the warnings ----------------------------------------------------------------------------------------------

// ovalCrossWarn: the guests on the track with a race car near get the bubble (called by ovalWarn every ovWarnGap s).
func (g *Game) ovalCrossWarn() {
	for _, c := range g.ovalX.list {
		gu := c.m.gu
		if gu.out() || !g.onRaceTrack(gu.pos) {
			continue
		}
		for _, oc := range g.ovalCars {
			if math.Hypot(oc.x-gu.pos.X, oc.y-gu.pos.Y) < 170 {
				g.bubbleAt(Vec{gu.pos.X, gu.pos.Y - 30*g.lifeScale()}, raceWarnText, 1.2)
				break
			}
		}
	}
}

// ovalBeaconPosts: the four posts at the corners of the zebra (x, y of the foot).
func ovalBeaconPosts() [4]Vec {
	y0, y1 := ovCY+ovIn+4, ovCY+ovOut-2
	return [4]Vec{{ovCrossX0 - 6, y0}, {ovCrossX1 + 6, y0}, {ovCrossX0 - 6, y1}, {ovCrossX1 + 6, y1}}
}

// ovalBeaconLit: is lamp i (0..3) lit at time t? Only while somebody crosses; the pairs alternate four times a second.
func ovalBeaconLit(active bool, t float64, i int) bool {
	return active && (int(t*4)+i/2+i)%2 == 0
}

// drawOvalBeacons: the posts and their amber lamps.
func (g *Game) drawOvalBeacons(dst *ebiten.Image) {
	act := g.ovalX.active()
	for i, p := range ovalBeaconPosts() {
		g.ovRect(dst, p.X-1, p.Y-9, 2, 9, rgb(0x6a6a74))
		g.ovRect(dst, p.X-3, p.Y-13, 6, 4, rgb(0x2a2a30))
		if ovalBeaconLit(act, g.time, i) {
			g.ovRect(dst, p.X-6, p.Y-16, 12, 10, color.RGBA{255, 176, 32, 60})
			g.ovRect(dst, p.X-2, p.Y-12, 4, 2, rgb(0xffc040))
			g.ovRect(dst, p.X-3, p.Y-13, 6, 1, rgb(0xfff0a0))
		} else {
			g.ovRect(dst, p.X-2, p.Y-12, 4, 2, rgb(0x6a4a14))
		}
	}
}

// ovalPaintCrosswalk: the zebra across the bottom straight of the asphalt (bars along the cars, 4 px every 8) and the
// stop lines at its ends. rect paints a rectangle of the background.
func ovalPaintCrosswalk(rect func(x0, y0, w, h int, c color.RGBA)) {
	white := rgb(0xe8e8e0)
	y0, y1 := int(ovCY+ovIn+3), int(ovCY+ovOut-3)
	for y := y0 + 1; y+4 <= y1; y += 8 {
		rect(int(ovCrossX0), y, int(ovCrossX1-ovCrossX0), 4, white)
	}
}

// ovalPaintFence: the fence between the oval and the street (it is the wall hw(..., ovFenceY) of genCircuit), open at
// the gate of the zebra.
func ovalPaintFence(rect func(x0, y0, w, h int, c color.RGBA)) {
	rail, post := rgb(0xb8bcc8), rgb(0x6a6e7c)
	gx0, gx1 := int(ovCrossX0)-10, int(ovCrossX1)+10
	for x := 0; x < 960; x += 24 {
		if x+3 > gx0 && x < gx1 {
			continue
		}
		rect(x, int(ovFenceY), 3, 6, post)
	}
	rect(0, int(ovFenceY)+1, gx0, 2, rail)
	rect(gx1, int(ovFenceY)+1, 960-gx1, 2, rail)
	rect(gx0-2, int(ovFenceY), 3, 6, post)
	rect(gx1-1, int(ovFenceY), 3, 6, post)
}
