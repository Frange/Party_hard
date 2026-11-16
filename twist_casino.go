package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// GIRO 61 · CASINO: FICHAS (v1.4.1). In some casino parties (casChance, own dice of twist.go) the guests who play
// the slot machines and the roulette (propplay.go) now and then WIN or LOSE:
//   - every casGapMin..casGapMax seconds one of the guests who has been playing for casMinPlay seconds gets his result
//     (casWinP to win). The machine lets him go by itself (propplay.go frees a player whose state is not gLounge).
//   - the WINNER shouts "¡He ganado!" with his arms up (AnimCheer) while a rain of coins and a golden flash fall over
//     his head (casShow s); then he goes wild: he dances on the spot casWild s shouting now and then ("¡Invito yo!",
//     "¡Soy rico!") and at the end walks to the bar (a "drink" POI) for one more. He draws the eyes: the free guests
//     (rxCalm: nobody held by a party event, a performer, the caller...) within casLookR, at most casLookN, walk a few
//     steps towards him and stare casLookMin..casLookMax s (an idle with its own timer: nothing to undo).
//   - the LOSER says "¡Lo he perdido todo!", stands head down (AnimTired) under a little grey rain cloud casSad s
//     and then walks away from the machines.
//   - everybody stays an ordinary guest: killable, a witness; if anything else takes him (a fright, an event, a
//     murder) the twist simply forgets him (pevMem.mine). Held poses use the "fun 18" pose of the events, whose own
//     timer runs out in 3 s if nobody keeps it: nobody can stay stuck.
// Never in the STEALTH mode. `-twist casino -level N` (N = the CASINO) gives a result every few seconds from ~3 s
// (the first a win, then a loss...); add -machnow so that guests are at the machines at once.
// ---------------------------------------------------------------------------

const (
	casChance  = 0.7
	casFirstAt = 25.0 // the first result comes casFirstAt..+casFirstV seconds into the party
	casFirstV  = 25.0
	casGapMin  = 16.0 // seconds between two results
	casGapMax  = 30.0
	casMinPlay = 4.0  // seconds at the machine before he may win or lose
	casWinP    = 0.45 // chance of a win
	casShow    = 5.0  // the "¡He ganado!" with the coins (4-6 s)
	casWild    = 10.0 // the dance of the winner
	casSad     = 4.5  // the loser stands head down
	casLookR   = 140.0
	casLookN   = 5
	casLookMin = 3.0
	casLookMax = 4.0
	casDemoAt  = 3.0
	casDemoGap = 7.0
)

var (
	casWinLine  = "¡He ganado!"
	casLoseLine = "¡Lo he perdido todo!"
	casWildL    = []string{"¡Invito yo!", "¡Soy rico!", "¡Hoy no me para nadie!", "¡Champán para todos!"}
	casLookL    = []string{"¡Qué suerte!", "¿Cuánto ha ganado?"}
	casLoseL2   = []string{"Me voy a casa...", "Mi coche..."}
)

func init() {
	for k, v := range map[string]string{
		casWinLine:               "I won!",
		casLoseLine:              "I lost it all!",
		"¡Invito yo!":            "Drinks are on me!",
		"¡Soy rico!":             "I'm rich!",
		"¡Hoy no me para nadie!": "Nobody can stop me tonight!",
		"¡Champán para todos!":   "Champagne for everyone!",
		"¡Qué suerte!":           "Lucky devil!",
		"¿Cuánto ha ganado?":     "How much did he win?",
		"Me voy a casa...":       "I'm going home...",
		"Mi coche...":            "My car...",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	twistRegister(&twistDef{
		id: "casino", chance: casChance,
		match: func(d *LevelDef) bool { return twistIs(d, "casino", vegasTitle) },
		start: func(g *Game, rng *rand.Rand, forced bool) twistImpl { return newTwistCasino(g, rng, forced) },
	})
}

const (
	casPhShow = iota // the winner cheers under the coins / the loser stands head down
	casPhWild        // the winner dances
	casPhAway        // walking away (loser) or to the bar (winner): no longer held
)

type casHand struct {
	m     *pevMem
	win   bool
	t0    float64 // the result
	ph    int
	phT   float64 // game time the phase ends
	nextL float64 // next shout of the wild winner
}

type casLook struct {
	gu    *Guest
	at    *Guest  // the winner he stares at
	until float64 // end of his stare
}

type twistCasino struct {
	twistNop
	rng       *rand.Rand
	forced    bool
	nextAt    float64
	hands     []*casHand
	looks     []casLook
	wins      int // results so far (tests)
	losses    int
	lookers   int
	lastWinGu *Guest
	sendAt    float64 // the demo: next guest sent to play
}

func newTwistCasino(g *Game, rng *rand.Rand, forced bool) *twistCasino {
	c := &twistCasino{rng: rng, forced: forced}
	c.nextAt = g.time + casFirstAt + rng.Float64()*casFirstV
	if forced {
		c.nextAt = g.time + casDemoAt
	}
	return c
}

func (c *twistCasino) on() bool {
	for _, h := range c.hands {
		if h.ph == casPhShow {
			return true
		}
	}
	return false
}

// casCandidates: the guests at a machine for casMinPlay seconds, free of everything else.
func (c *twistCasino) candidates(g *Game) []*Guest {
	var out []*Guest
	for _, gu := range g.guests {
		st := g.machPlaying(gu)
		minPlay := casMinPlay
		if c.forced {
			minPlay = 1.5 // the demo
		}
		if st == nil || g.time-st.at < minPlay || !lifeFree(gu) || gu.armed || g.pevTaken(gu) || c.has(gu) {
			continue
		}
		out = append(out, gu)
	}
	return out
}

func (c *twistCasino) has(gu *Guest) bool {
	for _, h := range c.hands {
		if h.m.gu == gu {
			return true
		}
	}
	return false
}

func (c *twistCasino) tick(g *Game, dt float64) {
	if g.time >= c.nextAt {
		cand := c.candidates(g)
		switch {
		case c.forced && len(cand) >= 2: // the demo: a win and a loss side by side, so one capture shows both
			c.result(g, cand[0], true)
			c.result(g, cand[1], false)
			c.nextAt = g.time + casDemoGap
		case len(cand) > 0 && (!c.forced || g.time-c.nextAt > 8):
			c.result(g, cand[c.rng.Intn(len(cand))], c.rng.Float64() < casWinP)
			c.nextAt = g.time + casGapMin + c.rng.Float64()*(casGapMax-casGapMin)
			if c.forced {
				c.nextAt = g.time + casDemoGap
			}
		case c.forced: // the demo does not wait for the guests to feel like playing: two of them go to play
			if g.time >= c.sendAt {
				c.sendPlayer(g)
				c.sendAt = g.time + 1
			}
		default:
			c.nextAt = g.time + 2 // nobody at the machines yet
		}
	}
	// the hands in course
	out := c.hands[:0]
	for _, h := range c.hands {
		if c.step(g, h) {
			out = append(out, h)
		}
	}
	c.hands = out
	// the lookers turn to the winner while their stare lasts
	lk := c.looks[:0]
	for _, l := range c.looks {
		if g.time >= l.until || l.gu.out() {
			continue
		}
		if l.gu.state == gIdle && !l.at.out() {
			l.gu.dir = faceTo(l.gu.pos, l.at.pos)
		}
		lk = append(lk, l)
	}
	c.looks = lk
}

// sendPlayer (only `-twist casino`): the free guest nearest to a free machine place books it and walks there, as
// machPick does but with the twist's own dice untouched (no roll at all).
func (c *twistCasino) sendPlayer(g *Game) {
	b := g.machBookOf()
	if len(b.who) >= 2 { // two at the machines (or on their way) are enough
		return
	}
	// the closest pair (guest, free place): the demo should not wait for a long walk
	var best *Guest
	var spot *machSpot
	bd := 400.0
	for _, s := range b.spots {
		if s.by != nil || s.prop.gone {
			continue
		}
		for _, gu := range g.guests {
			if d := dist(gu.pos, s.at); d < bd && b.who[gu] == nil && g.pevFreeGuest(gu) {
				best, spot, bd = gu, s, d
			}
		}
	}
	if best == nil {
		return
	}
	path := g.lvl.PathG(best.pos, spot.at)
	if path == nil {
		return
	}
	spot.by = best
	b.who[best] = &machSit{s: spot, t0: g.time}
	best.path, best.state, best.next, best.dur, best.timer = path, gGoto, gLounge, machMax, 0
}

// result: the guest at his machine wins or loses.
func (c *twistCasino) result(g *Game, gu *Guest, win bool) {
	m := &pevMem{gu: gu}
	h := &casHand{m: m, win: win, t0: g.time}
	gu.path, gu.moving = nil, false
	if win {
		c.wins++
		c.lastWinGu = gu
		m.pose(AnimCheer)
		gu.dir = DirDown
		gu.icon, gu.iconT = casWinLine, 2.6
		h.phT = g.time + casShow
		c.gather(g, gu)
	} else {
		c.losses++
		m.pose(AnimTired)
		gu.dir = DirDown
		gu.icon, gu.iconT = casLoseLine, 2.6
		h.phT = g.time + casSad
	}
	g.machFree(gu) // his place is free again (propplay.go would do it next frame anyway)
	c.hands = append(c.hands, h)
}

// gather: the free guests near the winner come a few steps closer and stare at him.
func (c *twistCasino) gather(g *Game, w *Guest) {
	n, said := 0, false
	for _, gu := range g.guests {
		if n >= casLookN {
			break
		}
		if gu == w || dist(gu.pos, w.pos) > casLookR || !g.rxCalm(gu) || g.machPlaying(gu) != nil || g.mach.who[gu] != nil {
			continue
		}
		hold := casLookMin + c.rng.Float64()*(casLookMax-casLookMin)
		d := dist(gu.pos, w.pos)
		walked := false
		if d > 60 { // a few steps closer (about 40 px from him)
			k := (d - 40) / d
			to := g.lvl.NearestFree(Vec{gu.pos.X + (w.pos.X-gu.pos.X)*k, gu.pos.Y + (w.pos.Y-gu.pos.Y)*k})
			if p := g.lvl.PathG(gu.pos, to); p != nil {
				gu.path, gu.state, gu.next, gu.dur, gu.timer, gu.moving = p, gGoto, gIdle, hold, 0, false
				walked = true
			}
		}
		if !walked {
			gu.state, gu.timer, gu.path = gIdle, hold, nil
		}
		gu.lookT = hold + 0.5
		gu.dir = faceTo(gu.pos, w.pos)
		if !said && c.rng.Float64() < 0.5 {
			gu.icon, gu.iconT = casLookL[c.rng.Intn(len(casLookL))], 2.0
			said = true
		}
		until := g.time + hold
		if walked {
			until += 4 // the walk first
		}
		c.looks = append(c.looks, casLook{gu: gu, at: w, until: until})
		n++
	}
	c.lookers += n
}

// step moves one hand along its phases; false = done (or something else took the guest).
func (c *twistCasino) step(g *Game, h *casHand) bool {
	gu := h.m.gu
	if gu.out() {
		return false
	}
	switch h.ph {
	case casPhShow:
		if !h.m.mine() {
			pevForget(h.m)
			return false
		}
		h.m.keep()
		if g.time < h.phT {
			return true
		}
		if h.win { // he goes wild: dances on the spot
			gu.state, gu.timer, gu.path, gu.moving = gDance, casWild, nil, false
			gu.dir = DirDown
			h.ph, h.phT, h.nextL = casPhWild, g.time+casWild, g.time+0.8
			return true
		}
		// the loser walks away from the machines, slowly over his steps
		gu.state, gu.timer = gIdle, 0.5
		if to, ok := c.away(g, gu.pos); ok {
			if p := g.lvl.PathG(gu.pos, to); p != nil {
				gu.path, gu.state, gu.next, gu.dur, gu.timer = p, gGoto, gIdle, 2, 0
				if c.rng.Float64() < 0.5 {
					gu.icon, gu.iconT = casLoseL2[c.rng.Intn(len(casLoseL2))], 2.0
				}
			}
		}
		return false
	case casPhWild:
		if gu.state != gDance {
			return false // something else took him
		}
		if g.time >= h.nextL && gu.icon == "" {
			gu.icon, gu.iconT = casWildL[c.rng.Intn(len(casWildL))], 2.0
			h.nextL = g.time + 3 + c.rng.Float64()*2
		}
		if g.time < h.phT-0.05 {
			return true
		}
		// one more at the bar
		bars := g.lvl.POIs["drink"]
		if len(bars) > 0 {
			best, bd := Vec{}, math.MaxFloat64
			for _, b := range bars {
				if d := dist(b, gu.pos); d < bd {
					best, bd = b, d
				}
			}
			if p := g.lvl.PathG(gu.pos, best); p != nil {
				gu.path, gu.state, gu.next, gu.dur, gu.timer, gu.moving = p, gGoto, gDrink, 4, 0, false
				gu.drunk++
			}
		}
		return false
	}
	return false
}

// away: a free point 120-220 px from p (own dice).
func (c *twistCasino) away(g *Game, p Vec) (Vec, bool) {
	for i := 0; i < 16; i++ {
		a := c.rng.Float64() * 2 * math.Pi
		r := 120 + c.rng.Float64()*100
		q := Vec{p.X + math.Cos(a)*r, p.Y + math.Sin(a)*r}
		if twistFree(g.lvl, q) {
			return g.lvl.NearestFree(q), true
		}
	}
	return Vec{}, false
}

// guestDraw: the winner hops with joy; the loser sags a pixel.
func (c *twistCasino) guestDraw(g *Game, gu *Guest, _ *Vec, yoff *float64, _ *Dir) {
	for _, h := range c.hands {
		if h.m.gu != gu {
			continue
		}
		switch {
		case h.ph == casPhShow && h.win:
			*yoff -= math.Round(3 * math.Abs(math.Sin((g.time-h.t0)*7)))
		case h.ph == casPhShow:
			*yoff++
		}
		return
	}
}

// ---- drawing ------------------------------------------------------------------------------------------------

func (c *twistCasino) drawFront(g *Game, dst *ebiten.Image) {
	plot := g.plotter(dst)
	k := g.pevK()
	px := g.pevPx()
	for _, h := range c.hands {
		gu := h.m.gu
		if gu.out() {
			continue
		}
		x, y := g.pevXY(gu.pos)
		head := y - k(30)
		e := g.time - h.t0
		switch {
		case h.win && h.ph == casPhShow:
			// the golden flash: rays that open and fade in the first second
			if e < 1.0 {
				r := 6 + int(e*22)
				a := uint8(230 * (1 - e))
				for i := 0; i < 8; i++ {
					an := float64(i) * math.Pi / 4
					for s := r - 4; s <= r; s += 2 {
						fillRect(dst, float64(x)+math.Round(math.Cos(an)*float64(s)), float64(head-k(4))+math.Round(math.Sin(an)*float64(s)), float64(px), float64(px), rgba(0xffe070, a))
					}
				}
			}
			// the rain of coins: from over his head down round him to the floor (the bubble sits higher up)
			for i := 0; i < 14; i++ {
				ph := math.Mod(e*0.9+bgH(i, 61), 1)
				cx := x + int(math.Round((bgH(i, 62)-0.5)*float64(k(34))))
				cy := head - k(8) + int(math.Round(ph*float64(y-head+k(8))))
				drawCoinPix(plot, cx, cy, px)
			}
			// sparkles
			if int(e*8)%2 == 0 {
				plot(x-k(9), head-k(6), px, px, pevWhite)
				plot(x+k(8), head-k(10), px, px, pevWhite)
			}
		case h.win && h.ph == casPhWild:
			if int(g.time*5)%3 == 0 { // a coin tossed now and then
				drawCoinPix(plot, x+k(6), head-k(6)-int(math.Mod(g.time*20, 8)), px)
			}
		case !h.win && h.ph == casPhShow:
			// a little grey rain cloud with drops
			cy := head - k(12)
			cl := rgb(0x7c8494)
			fillRect(dst, float64(x-k(7)), float64(cy), float64(k(14)), float64(k(4)), cl)
			fillRect(dst, float64(x-k(4)), float64(cy-k(2)), float64(k(8)), float64(k(2)), cl)
			for i := 0; i < 4; i++ {
				ph := math.Mod(e*1.6+float64(i)*0.27, 1)
				dx := -k(5) + i*k(3)
				fillRect(dst, float64(x+dx), float64(cy+k(5)+int(ph*float64(k(9)))), float64(px), float64(2*px), rgb(0x7ab4f0))
			}
		}
	}
}
