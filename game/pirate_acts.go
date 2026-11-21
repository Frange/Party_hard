package game

import (
	"image/color"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// THE ACTS OF THE GALLEON (v1.7.0, BARCO PIRATA rebuilt). Like the venue acts (venueacts.go: the insult duels and the
// sword duels of this party) they are part of the level, not party events, and roll their OWN dice (pirDice, never
// g.rng). Nobody is ever added to the party (the caps of cap.go are untouched).
//
//   - THE TREASURE WHEEL (pwheelfort): the player spins it (E, pirWheelSpins times per party): after a couple of
//     seconds it stops on doubloons, a chest, the jackpot or the skull (nothing). Now and then a guest standing by it
//     spins it too (just for fun: no points).
//   - THE TALKING PARROT (pparrot): when a player is near it croaks pirate lines, and it gives away the bodies left
//     near it ("¡Cuerpo a bordo!"), only a bubble: it calls nobody.
//   - THE KRAKEN: some parties (pirKrakenChance), once, a minute or more in, the tentacles of a kraken rise out of the
//     sea beside the north rail. They grab the guests standing at the rail (pirKrakenMax at most, never the last
//     ones of the party) and drag them under: they die, the body sinks. Never the players. Its kills are nobody's.
//   - THE PLANK (pplank): a player carrying a body throws it off the end of the plank: the body sinks (like hiding
//     it: the points and the count of hidden bodies).
//
// Hooks: venueacts.go updateVenueActs (pirStep), game.go interact (pirInteract), items.go useLabel (pirLabel),
// pirate_props.go pirateAnimVar (the frames of the wheel) and pirate_sea.go drawPirateSea (the kraken).
// ---------------------------------------------------------------------------

const (
	pirWheelSpins   = 3    // spins of the treasure wheel for the players in a party
	pirWheelSecs    = 2.4  // how long the wheel turns
	pirKrakenChance = 0.6  // parties with a kraken
	pirKrakenMax    = 2    // guests it takes at most
	pirKrakenLeave  = 10   // it never takes a guest when this many or fewer are left
	pirKrakenRise   = 3.0  // seconds rising before it grabs
	pirKrakenGrab   = 7.0  // seconds with the tentacles over the rail
	pirKrakenSink   = 2.5  // seconds going down
	pirKrakenReach  = 44.0 // how far from the tip of a tentacle a guest is grabbed
)

var (
	pirRng  *rand.Rand
	pirSeed int64 // tests: non-zero = deterministic dice
)

func pirDice() *rand.Rand {
	if pirRng == nil {
		sd := pirSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x9a1e0
		}
		pirRng = rand.New(rand.NewSource(sd))
	}
	return pirRng
}

// pirTentacle: one arm of the kraken: where it comes out of the water (base), the spot of the deck it reaches over
// the rail (reach) and the guest it holds.
type pirTentacle struct {
	base, reach Vec
	victim      *Guest
	grabT       float64 // when it grabbed (game time)
	took        bool
}

type pirRun struct {
	lvl     *Level
	started bool
	// the treasure wheel
	wheel             *Prop
	spinT0, spinUntil float64
	spinRest          int  // the frame it stops on (the slice of the prize under the pointer)
	spinPrize         int  // the prize of this spin (pirWheelPrizes)
	spinMine          bool // spun by a player (pays) or by a guest
	spinsLeft         int
	nextGuestSpin     float64
	// the parrot
	parrot     *Prop
	nextParrot float64
	// the kraken
	krakenAt  float64 // 0 = this party has none
	krakenOn  bool
	krakenT0  float64
	krakenOut bool // it has come and gone
	tent      []pirTentacle
	taken     int
	// the plank
	plank *Prop
}

var pirCur *pirRun

// pirActive: the run of the pirate party being played (nil on any other level).
func (g *Game) pirActive() *pirRun {
	if g.lvl == nil || !pirateBay(g.lvl.Def) {
		return nil
	}
	if pirCur == nil || pirCur.lvl != g.lvl {
		pirCur = &pirRun{lvl: g.lvl, spinsLeft: pirWheelSpins}
		for _, pr := range g.lvl.Props {
			switch pr.Name {
			case pirWheelName:
				pirCur.wheel = pr
			case "pparrot":
				pirCur.parrot = pr
			case pirPlankName:
				pirCur.plank = pr
			}
		}
	}
	return pirCur
}

// pirWheelFrame: the frame of the treasure wheel at time t (draw.go through pirateAnimVar).
func pirWheelFrame(v int, t float64) int {
	run := pirCur
	if run == nil || run.spinUntil == 0 {
		return v
	}
	if t >= run.spinUntil || t < run.spinT0 {
		return run.spinRest
	}
	// it slows down: the angle runs like a braking wheel
	k := (t - run.spinT0) / pirWheelSecs
	turns := 9 * (1 - (1-k)*(1-k))
	return (run.spinRest + int(turns*pwheelFrames*2)) % pwheelFrames
}

// pirStep: every frame of the party (venueacts.go updateVenueActs, only while playing).
func (g *Game) pirStep(dt float64) {
	run := g.pirActive()
	if run == nil {
		return
	}
	r := pirDice()
	if !run.started {
		run.started = true
		run.nextParrot = g.time + 6 + r.Float64()*6
		run.nextGuestSpin = g.time + 20 + r.Float64()*20
		if r.Float64() < pirKrakenChance || fastEv {
			run.krakenAt = g.time + 70 + r.Float64()*110
			if fastEv {
				run.krakenAt = g.time + 8
			}
		}
	}
	g.pirWheelStep(run, r)
	g.pirParrotStep(run, r)
	g.pirKrakenStep(run, r, dt)
}

// ---- the treasure wheel ----------------------------------------------------------------------------------------

// pirWheelPrizes: what the wheel may stop on (its frame at rest), what it pays and what is said.
var pirWheelPrizes = []struct {
	pts  int
	odds float64
	txt  string
}{
	{25, 0.4, "¡Doblones!"},
	{50, 0.25, "¡Un cofre de oro!"},
	{100, 0.1, "¡El gran tesoro!"},
	{0, 0.25, "¡Calavera! Mala suerte, grumete"},
}

func (g *Game) pirSpin(run *pirRun, r *rand.Rand, mine bool) {
	u, pick := r.Float64(), len(pirWheelPrizes)-1
	for i, p := range pirWheelPrizes {
		if u < p.odds {
			pick = i
			break
		}
		u -= p.odds
	}
	var frames []int // the frames that bring a slice of that prize under the pointer
	for f := 0; f < pwheelFrames; f++ {
		if pirWheelTop(f) == pick {
			frames = append(frames, f)
		}
	}
	run.spinT0, run.spinUntil = g.time, g.time+pirWheelSecs
	run.spinRest, run.spinPrize, run.spinMine = frames[r.Intn(len(frames))], pick, mine
	if mine {
		run.spinsLeft--
	}
}

func (g *Game) pirWheelStep(run *pirRun, r *rand.Rand) {
	if run.wheel == nil {
		return
	}
	w := run.wheel
	at := Vec{w.X, w.Y - 64}
	if run.spinUntil > 0 && g.time >= run.spinUntil && run.spinT0 > 0 {
		p := pirWheelPrizes[run.spinPrize]
		if run.spinMine {
			if p.pts > 0 {
				g.award(Vec{w.X, w.Y}, p.pts, "ruleta")
			}
			g.say(p.txt)
		} else {
			g.bubbleAt(at, p.txt, 2.2)
		}
		run.spinT0 = 0 // said: the wheel stays on its prize until the next spin
	}
	if g.time < run.nextGuestSpin || g.pirSpinning(run) {
		return
	}
	run.nextGuestSpin = g.time + 25 + r.Float64()*20
	for _, gu := range g.guests {
		if lifeFree(gu) && distRect(gu.pos, w.Foot) < 40 {
			g.bubbleAt(Vec{gu.pos.X, gu.pos.Y - 30}, "¡A ver mi suerte!", 1.6)
			g.pirSpin(run, r, false)
			return
		}
	}
}

func (g *Game) pirSpinning(run *pirRun) bool { return run.spinT0 > 0 && g.time < run.spinUntil+0.1 }

// ---- the talking parrot ----------------------------------------------------------------------------------------

// pirParrotLines: what the parrot croaks (<= 48 runes; English in pirate_text.go).
var pirParrotLines = []string{
	"¡Rrrron! ¡Más rrron!",
	"¡Doblones! ¡Doblones!",
	"¡Al abordaje! ¡Rrraaak!",
	"¡El capitán no sabe nadar!",
	"¡Grumete guapo! ¡Grumete guapo!",
	"¡Cuidado con el krrraken!",
	"¡Galleta! ¡Quiero galleta!",
	"¡Por la plancha! ¡Por la plancha!",
}

const pirParrotBody = "¡Cuerpo a bordo! ¡Cuerpo a bordo!"

func (g *Game) pirParrotStep(run *pirRun, r *rand.Rand) {
	if run.parrot == nil || g.time < run.nextParrot {
		return
	}
	pp := run.parrot
	at := Vec{pp.X, pp.Y - 44}
	near := false
	for _, pl := range g.players() {
		if pl != nil && !pl.dead && dist(pl.pos, Vec{pp.X, pp.Y}) < 240 {
			near = true
		}
	}
	run.nextParrot = g.time + 3
	if !near {
		return
	}
	run.nextParrot = g.time + 9 + r.Float64()*8
	for _, b := range g.bodies {
		if dist(b.pos, Vec{pp.X, pp.Y}) < 170 {
			g.bubbleAt(at, pirParrotBody, 2.4)
			return
		}
	}
	g.bubbleAt(at, pirParrotLines[r.Intn(len(pirParrotLines))], 2.4)
}

// ---- the kraken ------------------------------------------------------------------------------------------------

// pirKrakenXs: where its arms come out along the north side of the waist (one of the sets, by the dice).
var pirKrakenXs = [][]float64{{330, 420, 520}, {440, 540, 640}}

func (g *Game) pirKrakenStep(run *pirRun, r *rand.Rand, dt float64) {
	if run.krakenAt == 0 || run.krakenOut {
		return
	}
	if !run.krakenOn {
		if g.time < run.krakenAt {
			return
		}
		run.krakenOn, run.krakenT0 = true, g.time
		xs := pirKrakenXs[r.Intn(len(pirKrakenXs))]
		run.tent = run.tent[:0]
		for _, x := range xs {
			yn := pirateMid - pirateHalf(x)
			run.tent = append(run.tent, pirTentacle{base: Vec{x, yn - 22}, reach: Vec{x, yn + 16}})
		}
		g.say("¡El KRAKEN! ¡Lejos de la borda!")
		return
	}
	el := g.time - run.krakenT0
	if el > pirKrakenRise+pirKrakenGrab+pirKrakenSink {
		run.krakenOn, run.krakenOut = false, true
		return
	}
	if el < pirKrakenRise || el > pirKrakenRise+pirKrakenGrab {
		return
	}
	for i := range run.tent {
		tn := &run.tent[i]
		if tn.victim != nil {
			if !tn.took && g.time-tn.grabT > 0.8 { // dragged over the rail and under
				tn.took = true
				g.pirKrakenTake(tn.victim, tn.base)
			}
			continue
		}
		if run.taken >= pirKrakenMax || g.aliveCount() <= pirKrakenLeave {
			continue
		}
		var best *Guest
		bd := pirKrakenReach
		for _, gu := range g.guests {
			if !lifeFree(gu) {
				continue
			}
			if d := dist(gu.pos, tn.reach); d < bd {
				best, bd = gu, d
			}
		}
		if best != nil {
			tn.victim, tn.grabT = best, g.time
			run.taken++
			best.timer = 9999 // held: he does not walk away while the arm pulls him
			best.path = nil
			g.bubbleAt(Vec{best.pos.X, best.pos.Y - 30}, "¡Socorro!", 1.2)
		}
	}
	// the guests near the rail scream (only a bubble: nobody calls the police for a sea monster)
	if int(el*2) != int((el-dt)*2) && r.Intn(3) == 0 {
		for _, gu := range g.guests {
			if lifeFree(gu) && gu.pos.Y < pirateMid-60 && r.Intn(6) == 0 {
				g.bubbleAt(Vec{gu.pos.X, gu.pos.Y - 30}, "¡Un monstruo!", 1.4)
				break
			}
		}
	}
}

// pirKrakenTake: the guest is dragged under: he dies (nobody's kill) and his body sinks with a splash.
func (g *Game) pirKrakenTake(gu *Guest, at Vec) {
	if gu.out() {
		return
	}
	n := len(g.bodies)
	g.killCause = kcNone
	g.killGuest(gu, false)
	if len(g.bodies) > n {
		g.removeBody(g.bodies[len(g.bodies)-1])
	}
	g.pirSplash(at)
	g.snd.Play("splash")
	g.checkDone()
}

// pirSplash: a splash of white water (own dice: g.rng is never touched).
func (g *Game) pirSplash(at Vec) {
	r := pirDice()
	for i := 0; i < 16; i++ {
		a := r.Float64() * 2 * math.Pi
		s := 60 * (0.3 + r.Float64()*0.7)
		l := 0.5 * (0.6 + r.Float64()*0.4)
		g.parts = append(g.parts, Particle{pos: at, vel: Vec{math.Cos(a) * s, math.Sin(a)*s - 18}, life: l, max: l,
			col: color.RGBA{0xc8, 0xd8, 0xf0, 0xff}, size: 2, grav: 160})
	}
}

// pirKrakenView: what the kraken looks like at time t (pirate_night.go draws it): how far its arms are up (0..1),
// and whether it is there at all.
func (run *pirRun) krakenView(t float64) (up float64, on bool) {
	if run == nil || !run.krakenOn {
		return 0, false
	}
	el := t - run.krakenT0
	switch {
	case el < pirKrakenRise:
		return el / pirKrakenRise, true
	case el < pirKrakenRise+pirKrakenGrab:
		return 1, true
	}
	return math.Max(0, 1-(el-pirKrakenRise-pirKrakenGrab)/pirKrakenSink), true
}

// ---- the player: the wheel and the plank -----------------------------------------------------------------------

// pirLabel: the "[E] ..." text of the wheel and the plank (items.go useLabel).
func (g *Game) pirLabel(pr *Prop) (string, color.RGBA) {
	run := g.pirActive()
	if run == nil {
		return "", color.RGBA{}
	}
	switch pr.Name {
	case pirWheelName:
		if run.spinsLeft > 0 && !g.pirSpinning(run) && g.p.carrying == nil {
			return "Girar la ruleta", rgb(0xffd860)
		}
	case pirPlankName:
		if g.p.carrying != nil {
			return "Tirar por la plancha", rgb(0x70e0ff)
		}
	}
	return "", color.RGBA{}
}

// pirInteract: E by the wheel or the plank (game.go interact), only when it is the nearest usable thing.
func (g *Game) pirInteract(p *Player) bool {
	run := g.pirActive()
	if run == nil || p == nil || p.hidden {
		return false
	}
	pr := g.useTextProp()
	if pr == nil || (pr != run.wheel && pr != run.plank) {
		return false
	}
	if lab, _ := g.pirLabel(pr); lab == "" {
		return false
	}
	if pr == run.wheel {
		g.pirSpin(run, pirDice(), true)
		g.snd.Play("spark")
		return true
	}
	g.dispose(true) // over the side: it sinks (the splash of the pool)
	g.pirSplash(Vec{pr.X, pr.Y - 60})
	return true
}
