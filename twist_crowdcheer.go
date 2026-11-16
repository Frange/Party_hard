package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 62 · MARCADOR DE LA AFICIÓN (v1.4.1): ESTADIO and CIRCUITO. In some parties (ccrChance, own dice of twist.go)
// once or twice (ccrMin..ccrMax) the crowd goes wild:
//   - ESTADIO: a GOAL. A ball flies from the pitch into one of the two goals (the net shakes), the scoreboard over
//     the top wall changes its number (blinking) and the public address says it ("Megafonía: ¡¡GOOOL...!!").
//   - CIRCUITO: the fastest race car crosses the finish line (x = ccrFinishX, in the gap of the fences): a white flash
//     on the car, a chequered line painted across the asphalt and a chequered flag waving over the north fence; the
//     public address says "¡Gana el piloto!". If no race car comes in ccrCarWait s it is called anyway.
//   - EUPHORIA: every free guest (rxCalm: nobody held by a party event — the stadium wave included — a performer, the
//     caller...) stands ccrHoldMin..ccrHoldMax s facing the goal / the finish line, arms up (AnimCheer) and jumping;
//     a few shout "¡¡GOOOL!!" / "¡Gana el piloto!".
//   - THE STEALTH WINDOW: while a guest celebrates, his sight is cut to ccrSightK (40 %) of its range: g.sees asks
//     twistSightAt (the eyes of a guest standing exactly where a celebrating guest stands). So he hardly witnesses
//     anything; guards and police see as usual. When he stops celebrating his range is the usual one again (nothing
//     is stored: the cut is read from the running euphoria).
//   - the STADIUM WAVE (pe_ola.go) and the euphoria never overlap: the goal waits while the wave runs, and the wave
//     does not start during the euphoria (waveStart asks twistCrowdBusy).
// Never in the STEALTH mode. `-twist cheer -level N` (N = ESTADIO or CIRCUITO) calls the first one at ~3 s.
// ---------------------------------------------------------------------------

const (
	ccrChance  = 0.7
	ccrFirstAt = 50.0 // the first one comes ccrFirstAt..+ccrFirstV seconds into the party
	ccrFirstV  = 60.0
	ccrGapMin  = 60.0 // the second one this long after the first
	ccrGapMax  = 120.0
	ccrMax     = 2
	ccrBall    = 0.8 // seconds the ball flies
	ccrHoldMin = 4.0
	ccrHoldMax = 5.0
	ccrShow    = 8.0  // seconds of the whole show (scoreboard, flag)
	ccrSightK  = 0.4  // the sight of a celebrating guest
	ccrSay     = 4    // guests that shout (the balloons stay few)
	ccrCarWait = 15.0 // circuit: seconds waiting for a race car
	ccrFinishX = 480.0
	ccrDemoAt  = 3.0
)

var (
	ccrGoalMsg  = "Megafonía: ¡¡GOOOL del equipo local!!"
	ccrGoalMsg2 = "Megafonía: ¡¡GOOOL del visitante!!"
	ccrRaceMsg  = "¡Bandera a cuadros! ¡Gana el piloto!"
	ccrGoalL    = []string{"¡¡GOOOL!!", "¡Golazo!", "¡Toma ya!"}
	ccrRaceL    = []string{"¡Gana el piloto!", "¡Campeón!", "¡Toma ya!"}
)

func init() {
	for k, v := range map[string]string{
		ccrGoalMsg:         "Speakers: GOOOAL for the home team!!",
		ccrGoalMsg2:        "Speakers: GOOOAL for the visitors!!",
		ccrRaceMsg:         "Chequered flag! The driver wins!",
		"¡¡GOOOL!!":        "GOOOAL!!",
		"¡Golazo!":         "What a goal!",
		"¡Toma ya!":        "Get in!",
		"¡Gana el piloto!": "The driver wins!",
		"¡Campeón!":        "Champion!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	twistRegister(&twistDef{
		id: "cheer", chance: ccrChance,
		match: func(d *LevelDef) bool { return ccrKind(d) != "" },
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl { return newTwistCheer(g, rng, forced) },
	})
}

// ccrKind: "goal" in the stadium, "race" in the circuit, "" elsewhere.
func ccrKind(d *LevelDef) string {
	switch {
	case twistIs(d, "stadium", "ESTADIO"):
		return "goal"
	case twistIs(d, "circuit", "CIRCUITO"):
		return "race"
	}
	return ""
}

type ccrFan struct {
	m     *pevMem
	until float64
}

type twistCheer struct {
	twistNop
	rng    *rand.Rand
	kind   string
	forced bool
	at     float64 // game time the next one is due
	done   int     // how many so far
	// the one in course (start < 0: none)
	start   float64 // the ball is kicked / the car crosses
	burst   float64 // the euphoria begins (the ball is in)
	target  Vec     // what everybody looks at
	from    Vec     // the ball's kick point
	flash   Vec     // the car's flash (circuit)
	fans    []ccrFan
	score   [2]int // the scoreboard (home, visitors)
	side    int    // the side that scored
	armed   float64
	prevX   map[*Ambient]float64
	fansN   int  // fans of the last one (tests)
	cheered bool // the euphoria of the one in course has begun
}

func newTwistCheer(g *Game, rng *rand.Rand, forced bool) *twistCheer {
	c := &twistCheer{rng: rng, kind: ccrKind(g.lvl.Def), forced: forced, start: -1, armed: -1, prevX: map[*Ambient]float64{}}
	c.at = g.time + ccrFirstAt + rng.Float64()*ccrFirstV
	if forced {
		c.at = g.time + ccrDemoAt
	}
	return c
}

// euphoric: the crowd is celebrating right now.
func (c *twistCheer) euphoric(g *Game) bool {
	return c.start >= 0 && g.time >= c.burst && len(c.fans) > 0
}

func (c *twistCheer) on() bool { return c.start >= 0 }

// waveRunning: the stadium wave (pe_ola.go) is in course.
func (g *Game) waveRunning() bool {
	for _, a := range g.pev.act {
		if a.ev != nil && a.ev.ID == "ola" {
			return true
		}
	}
	return false
}

// twistCrowdBusy: the euphoria of the crowd is in course (the stadium wave waits for it).
func (g *Game) twistCrowdBusy() bool {
	c, ok := g.twistNow().(*twistCheer)
	return ok && c.start >= 0
}

func (c *twistCheer) tick(g *Game, dt float64) {
	if c.start < 0 {
		if c.done >= ccrMax || g.time < c.at {
			return
		}
		if g.waveRunning() { // never during the wave
			c.at = g.time + 3
			return
		}
		switch c.kind {
		case "goal":
			c.kickOff(g)
		case "race":
			c.watchCars(g)
		}
		return
	}
	// the euphoria begins when the ball is in
	if !c.cheered && g.time >= c.burst {
		c.celebrate(g)
	}
	out := c.fans[:0]
	for _, f := range c.fans {
		if !f.m.mine() {
			pevForget(f.m)
			continue
		}
		if g.time >= f.until {
			pevRelease(f.m, c.rng)
			continue
		}
		f.m.keep()
		f.m.gu.dir = faceTo(f.m.gu.pos, c.target)
		out = append(out, f)
	}
	c.fans = out
	if g.time-c.start >= ccrShow {
		for _, f := range c.fans {
			pevRelease(f.m, c.rng)
		}
		c.fans, c.start = nil, -1
		c.at = g.time + ccrGapMin + c.rng.Float64()*(ccrGapMax-ccrGapMin)
	}
}

// kickOff: the stadium: a ball flies into one of the goals.
func (c *twistCheer) kickOff(g *Game) {
	var goals []*Prop
	for _, pr := range g.lvl.Props {
		if pr.Name == "goalv" && !pr.gone {
			goals = append(goals, pr)
		}
	}
	mid := Vec{g.lvl.Def.W / 2, g.lvl.Def.H / 2}
	var mouth Vec
	if len(goals) > 0 {
		gp := goals[c.rng.Intn(len(goals))]
		mouth = Vec{gp.X, gp.Y - 38}
	} else {
		mouth = Vec{90, mid.Y}
	}
	dir := 1.0
	if mouth.X < mid.X {
		dir = -1
	}
	c.side = 0
	if dir > 0 { // the goal on the right is the visitors'
		c.side = 1
	}
	c.from = Vec{mouth.X - dir*(110+c.rng.Float64()*60), mouth.Y + (c.rng.Float64()-0.5)*80}
	c.target = Vec{mouth.X + dir*6, mouth.Y + (c.rng.Float64()-0.5)*24}
	c.start, c.burst, c.cheered = g.time, g.time+ccrBall, false
	c.score[c.side]++
	c.done++
	if c.side == 0 {
		g.say(ccrGoalMsg)
	} else {
		g.say(ccrGoalMsg2)
	}
}

// watchCars: the circuit: waits for a race car to cross the finish line (or calls it after ccrCarWait).
func (c *twistCheer) watchCars(g *Game) {
	if c.armed < 0 {
		c.armed = g.time
	}
	y := g.lvl.Def.CarFrom.Y
	var hit *Ambient
	best := 0.0
	for _, a := range g.amb {
		if a.dead || a.kind != ambCar {
			continue
		}
		px, ok := c.prevX[a]
		c.prevX[a] = a.x
		if !ok || math.Abs(a.vx) < raceSpeedMin*0.9 {
			continue
		}
		if (px-ccrFinishX)*(a.x-ccrFinishX) <= 0 && math.Abs(a.vx) > best {
			hit, best = a, math.Abs(a.vx)
		}
	}
	if len(c.prevX) > 64 { // the cars that left
		for a := range c.prevX {
			if a.dead {
				delete(c.prevX, a)
			}
		}
	}
	if hit != nil {
		y = hit.y
	} else if g.time-c.armed < ccrCarWait {
		return
	}
	c.armed = -1
	c.flash = Vec{ccrFinishX, y}
	c.target = Vec{ccrFinishX, g.lvl.Def.CarFrom.Y}
	c.start, c.burst, c.cheered = g.time, g.time, false
	c.done++
	g.say(ccrRaceMsg)
	c.celebrate(g)
}

// celebrate: every free guest stops, faces the goal / the line and cheers.
func (c *twistCheer) celebrate(g *Game) {
	said := 0
	for _, gu := range g.guests {
		if !g.rxCalm(gu) || g.inSelfie(gu) || g.inContest(gu) {
			continue
		}
		switch gu.state {
		case gIdle, gGoto, gDance, gDrink, gLounge:
		default:
			continue
		}
		m := &pevMem{gu: gu}
		m.pose(AnimCheer)
		gu.dir = faceTo(gu.pos, c.target)
		c.fans = append(c.fans, ccrFan{m: m, until: g.time + ccrHoldMin + c.rng.Float64()*(ccrHoldMax-ccrHoldMin)})
		if said < ccrSay && c.rng.Float64() < 0.15 {
			lines := ccrGoalL
			if c.kind == "race" {
				lines = ccrRaceL
			}
			gu.icon, gu.iconT = lines[c.rng.Intn(len(lines))], 2.2
			said++
		}
	}
	c.fansN, c.cheered = len(c.fans), true
}

// sightAt: the eyes of a celebrating guest reach only ccrSightK of their range.
func (c *twistCheer) sightAt(g *Game, from Vec, r float64) float64 {
	if c.start < 0 {
		return r
	}
	for _, f := range c.fans {
		if f.m.gu.pos == from && g.time < f.until {
			return r * ccrSightK
		}
	}
	return r
}

// guestDraw: the fans jump.
func (c *twistCheer) guestDraw(g *Game, gu *Guest, _ *Vec, yoff *float64, _ *Dir) {
	if c.start < 0 {
		return
	}
	for _, f := range c.fans {
		if f.m.gu == gu {
			*yoff -= math.Round(4 * math.Abs(math.Sin(g.time*6+gu.off*7)))
			return
		}
	}
}

// ---- drawing ------------------------------------------------------------------------------------------------

func (c *twistCheer) drawFront(g *Game, dst *ebiten.Image) {
	if c.start < 0 {
		return
	}
	e := g.time - c.start
	plot := g.plotter(dst)
	if c.kind == "goal" {
		c.drawGoal(g, dst, plot, e)
	} else {
		c.drawRace(g, dst, plot, e)
	}
}

func (c *twistCheer) drawGoal(g *Game, dst *ebiten.Image, plot plotFn, e float64) {
	// the ball: a flight with a little arc, then it rests in the net
	k := math.Min(1, e/ccrBall)
	bx := c.from.X + (c.target.X-c.from.X)*k
	by := c.from.Y + (c.target.Y-c.from.Y)*k - 18*math.Sin(k*math.Pi)
	x, y := math.Round(g.wx(bx)), math.Round(g.wy(by))
	fillRect(dst, x-2, y-1, 5, 3, rgb(0xf4f4f4))
	fillRect(dst, x-1, y-2, 3, 5, rgb(0xf4f4f4))
	fillRect(dst, x, y, 1, 1, rgb(0x202020))
	fillRect(dst, x-2, y+1, 1, 1, rgb(0x404040))
	// the net shakes
	if e >= ccrBall && e < ccrBall+1.2 {
		sh := float64(int((e-ccrBall)*16)%2*2 - 1)
		nx, ny := math.Round(g.wx(c.target.X)), math.Round(g.wy(c.target.Y))
		for i := -3; i <= 3; i++ {
			fillRect(dst, nx+sh, ny+float64(i*5), 1, 3, rgba(0xffffff, 200))
		}
	}
	// the scoreboard over the top wall: home - visitors, the new number blinks
	sx, sy := math.Round(g.wx(g.lvl.Def.W/2))-19, math.Round(g.wy(2))
	fillRect(dst, sx-1, sy-1, 40, 14, rgb(0x0c0c12))
	fillRect(dst, sx, sy, 38, 12, rgb(0x1c2030))
	fillRect(dst, sx, sy, 38, 1, rgb(0x3a4260))
	blink := e < 3 && int(e*6)%2 == 0
	for s := 0; s < 2; s++ {
		v := c.score[s]
		if s == c.side && e < ccrBall {
			v-- // the old number until the ball is in
		}
		if s == c.side && blink && e >= ccrBall {
			continue
		}
		col := pevGold
		if s == 1 {
			col = pevWhite
		}
		dx := int(sx) + 5 + s*22
		if v > 9 {
			drawDigitPix(plot, dx-4, int(sy)+3, 1, (v/10)%10, col)
		}
		drawDigitPix(plot, dx, int(sy)+3, 1, v%10, col)
	}
	fillRect(dst, sx+17, sy+5, 4, 1, rgb(0xb0b4c0)) // the dash
	// the lights of the board flash for the goal
	if e >= ccrBall && e < ccrBall+2 && int(e*8)%2 == 0 {
		fillRect(dst, sx-4, sy+2, 2, 2, rgb(0xffe070))
		fillRect(dst, sx+40, sy+2, 2, 2, rgb(0xffe070))
	}
}

func (c *twistCheer) drawRace(g *Game, dst *ebiten.Image, plot plotFn, e float64) {
	def := g.lvl.Def
	// the chequered finish line across the asphalt
	y0, y1 := def.CarFrom.Y-raceTrackH, def.CarFrom.Y+raceTrackH
	for y := y0; y < y1; y += 4 {
		for i := 0; i < 2; i++ {
			col := rgb(0xf0f0f0)
			if (int((y-y0)/4)+i)%2 == 1 {
				col = rgb(0x181818)
			}
			fillRect(dst, math.Round(g.wx(ccrFinishX-4+float64(i*4))), math.Round(g.wy(y)), 4, 4, col)
		}
	}
	// the flash on the winning car
	if e < 0.8 {
		fx, fy := math.Round(g.wx(c.flash.X)), math.Round(g.wy(c.flash.Y))
		r := 6 + e*40
		a := uint8(240 * (1 - e/0.8))
		for i := 0; i < 12; i++ {
			an := float64(i) * math.Pi / 6
			fillRect(dst, fx+math.Round(math.Cos(an)*r), fy+math.Round(math.Sin(an)*r*0.6), 2, 2, rgba(0xffffff, a))
		}
		fillRect(dst, fx-3, fy-3, 7, 7, rgba(0xffffff, a))
	}
	// the chequered flag waving over the north fence, by the gap
	px, py := math.Round(g.wx(ccrFinishX+18)), math.Round(g.wy(y0-12))
	fillRect(dst, px, py-26, 1, 28, rgb(0xc0c0c8)) // the pole
	wave := e * 9
	for cy := 0; cy < 4; cy++ {
		for cx := 0; cx < 6; cx++ {
			col := rgb(0xf4f4f4)
			if (cx+cy)%2 == 1 {
				col = rgb(0x141414)
			}
			off := math.Round(1.5 * math.Sin(wave-float64(cx)*0.9))
			fillRect(dst, px+1+float64(cx*3), py-26+float64(cy*3)+off, 3, 3, col)
		}
	}
}

// ---- optional sight hook by the watcher's position (also used by the queues, twist_queues.go) -----------------

type twistSighterAt interface {
	sightAt(g *Game, from Vec, r float64) float64
}

// twistSightAt: the sight range r of whoever looks from `from`, after the running twist.
func (g *Game) twistSightAt(from Vec, r float64) float64 {
	if t, ok := g.twistNow().(twistSighterAt); ok {
		return t.sightAt(g, from, r)
	}
	return r
}
