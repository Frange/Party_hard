package game

import "math"

// ---------------------------------------------------------------------------
// THE TRICKS OF THE STOLEN BOARD (v1.9.205). "More curiosity than score": many tricks, each one with its own animation and
// its name in a small sign over the head, but few points (5-20), a combo of at most x3 and a cap of skateTrickCap (100)
// points of tricks per rider and party (skate_core.go). THE CONTROLS (shown in the help screen and in a hint on mounting):
//
//   - E on the ground: ollie. Next to a bench, a rail or a curb while moving: a grind (they come round in turn:
//     grind, 50-50, boardslide, tail slide, nosegrind).
//   - RUN + E on the ground: manual (moving) or nose manual (standing still): a wheelie on the back / front wheels.
//   - E in the air, one after the other: 360 spin, grab, 540 spin, 720 spin.
//   - RUN + E in the air, one after the other: kickflip, heelflip, backflip, frontflip.
//     (scooter: the same slots are tailwhip, barspin, backflip, frontflip; the grab is "no hands".)
//   - Each trick of the air stretches the jump (skateAirMore x its length) up to skateAirMax and must end before the next one starts.
//   - Attack: swing the board (kills like the knife, without getting off). Dance key (F): get off the board.
// ---------------------------------------------------------------------------

// The tricks.
const (
	stNone = iota
	stOllie
	stKickflip // scooter: tailwhip
	stHeelflip // scooter: barspin
	stSpin360
	stSpin540
	stSpin720
	stGrab // scooter: no hands
	stBackflip
	stFrontflip
	stManual
	stNoseManual
	stGrind
	st5050
	stBoardslide
	stTailslide
	stNosegrind
	stCount
)

const (
	skateAirMore = 0.9 // each trick of the air stretches the jump by this x its length (so it fits in it)
	skateAirMax  = 2.6
	skateManualT = 0.9
	skateHitT    = 0.24
	skateHintT   = 7.0
)

type skTrickDef struct {
	name   string // Spanish (the key of the English table)
	scoot  string // the name on a scooter ("" = the same)
	points int
	dur    float64 // seconds the animation lasts
}

var skTricks = [stCount]skTrickDef{
	stOllie:      {"¡OLLIE!", "", skateOllieP, 0},
	stKickflip:   {"¡KICKFLIP!", "¡TAILWHIP!", 10, 0.4},
	stHeelflip:   {"¡HEELFLIP!", "¡BARSPIN!", 10, 0.4},
	stSpin360:    {"¡GIRO 360!", "", skateSpinP, 0.4},
	stSpin540:    {"¡GIRO 540!", "", 15, 0.6},
	stSpin720:    {"¡GIRO 720!", "", 20, 0.8},
	stGrab:       {"¡GRAB!", "¡SIN MANOS!", 8, 0.45},
	stBackflip:   {"¡MORTAL ATRÁS!", "", 15, 0.55},
	stFrontflip:  {"¡MORTAL ADELANTE!", "", 15, 0.55},
	stManual:     {"¡MANUAL!", "", 6, skateManualT},
	stNoseManual: {"¡NOSE MANUAL!", "", 6, skateManualT},
	stGrind:      {"¡GRIND!", "", skateGrindP, skateGrindT},
	st5050:       {"¡50-50!", "", skateGrindP, skateGrindT},
	stBoardslide: {"¡BOARDSLIDE!", "", 15, skateGrindT},
	stTailslide:  {"¡TAIL SLIDE!", "", 15, skateGrindT},
	stNosegrind:  {"¡NOSEGRIND!", "", 15, skateGrindT},
}

// skateGrindCycle: the grinds in the order they come.
var skateGrindCycle = [5]int{stGrind, st5050, stBoardslide, stTailslide, stNosegrind}

// skateAirChain / skateAirChainRun: the tricks of the air, in order (E / RUN + E).
var (
	skateAirChain    = [4]int{stSpin360, stGrab, stSpin540, stSpin720}
	skateAirChainRun = [4]int{stKickflip, stHeelflip, stBackflip, stFrontflip}
)

// skateTrickName: the Spanish name of a trick on a kind of board (1 scooter, 2 skateboard).
func skateTrickName(kind, id int) string {
	d := skTricks[id]
	if kind == 1 && d.scoot != "" {
		return d.scoot
	}
	return d.name
}

// skateDoTrick records trick id and starts its animation.
func (g *Game) skateDoTrick(p *Player, r *skRider, id int) {
	d := skTricks[id]
	g.skateTrickDo(p, r, skateTrickName(r.kind, id), d.points)
	r.trick, r.trickD, r.trickT = id, d.dur, d.dur
}

// skateTrickPick: the E key on a board: which trick, by where he is and whether RUN is held. run is the modifier.
func (g *Game) skateTrickPick(p *Player, r *skRider, run bool) {
	switch {
	case r.grindT > 0:
		return
	case r.airT > 0:
		if r.airN >= len(skateAirChain) || r.trickT > 0 || r.airDur >= skateAirMax {
			return
		}
		id := skateAirChain[r.airN]
		if run {
			id = skateAirChainRun[r.airN]
		}
		r.airN++
		g.skateDoTrick(p, r, id)
		r.airDur = math.Min(skateAirMax, r.airDur+skTricks[id].dur*skateAirMore)
		r.airT = r.airDur - r.airE
		switch id {
		case stSpin360, stSpin540, stSpin720:
			r.spinT, r.spinDir = skTricks[id].dur, p.dir
			r.spinDur = skTricks[id].dur
			r.spinK = map[int]float64{stSpin360: 1, stSpin540: 1.5, stSpin720: 2}[id]
		}
	case p.moving && g.skateGrindable(p):
		r.grindK = skateGrindCycle[r.grindN%len(skateGrindCycle)]
		r.grindN++
		r.grindT = skateGrindT
		g.skateDoTrick(p, r, r.grindK)
	case run:
		if r.manualT > 0 {
			return
		}
		r.manualK = stManual
		if !p.moving {
			r.manualK = stNoseManual
		}
		r.manualT = skateManualT
		g.skateDoTrick(p, r, r.manualK)
	default:
		r.airT, r.airE, r.airDur, r.airN = skateAirT, 0, skateAirT, 0
		g.skateDoTrick(p, r, stOllie)
		r.trickT = 0 // the ollie is the jump itself
	}
}
