package game

import "math"

// ---------------------------------------------------------------------------
// Reading time of the animations (v1.9.1). The rule of the owner: "no da tiempo a leer los comentarios".
//
// Every timed phrase of an animation (caption, speech bubble, banner) must stay on the screen, COMPLETE, at least
// readBase + readPerChar * letters seconds (about 18 letters a second at most), and never less than readMin.
// The scenes whose own timeline is faster than that run their story clock slower: sceneRate gives the speed of the
// clock of each one (1 = real time). Real seconds on the screen = seconds of the timeline / rate.
// readtime_test.go walks the tables and the caption functions of all of them and fails if a phrase is too short.
// ---------------------------------------------------------------------------

const (
	readBase    = 0.9   // seconds before the letters count
	readPerChar = 0.055 // seconds per letter
	readMin     = 2.2   // no phrase stays less than this
)

// readNeed: the seconds a phrase needs to be read (the longer of its two languages is the one that counts).
func readNeed(s string) float64 {
	n := len([]rune(s))
	if en := readEN(s); len([]rune(en)) > n {
		n = len([]rune(en))
	}
	need := readBase + readPerChar*float64(n)
	if need < readMin {
		need = readMin
	}
	return need
}

// readEN: the English text of a Spanish phrase ("" when the table does not know it).
func readEN(s string) string {
	initTables()
	if r, ok := trEN.exact[s]; ok {
		return r
	}
	return s
}

// the speed of the story clock of each animation (1 = real time). Slower = more time to read.
const (
	rateIntro     = 0.8
	rateInterCar  = 0.7
	rateInterBoat = 0.6
	rateInterBal  = 0.6
	rateInterRkt  = 0.7
	rateArrival   = 0.55
	rateParty     = 0.62
	ratePrelude   = 0.62
	rateEndWalk   = 0.7
	rateEndHome   = 0.7
)

// endRate: the speed of the story clock of the part of the ending that is on (e.t runs at this speed; e.total is real time).
func endRate(e *endState) float64 {
	if e.two {
		switch e.stage {
		case endWalk, endDoor, endBed:
			return endTwoClock(e.stage, e.trueEnd).rate(e.t)
		}
	}
	switch e.stage {
	case endPrelude:
		return ratePrelude
	case endParty:
		return rateParty
	case endHome:
		return rateEndHome
	case endDoor:
		return rateEndWalk
	case endWalk:
		if !e.trueEnd { // the secret walk (21 s) is already long enough for every line
			return rateEndWalk
		}
	}
	return 1
}

// arrivalRate: the speed of the clock of the helicopter ride.
func arrivalRate() float64 { return rateArrival }

// ---------------------------------------------------------------------------
// The scenes of TWO players (v1.9.1). Their bubbles come in short windows of the scene's own timeline, so each of
// those scenes has a twoClock: the base speed of its story clock and some slow stretches (rateSeg: from second a to
// second b of the timeline the clock runs at base*f). A bubble stays on the screen the real time of its window.
// ---------------------------------------------------------------------------

// rateSeg: from second a to second b of the timeline the clock runs at f times its base speed (f <= 1).
type rateSeg struct{ a, b, f float64 }

type twoClock struct {
	base float64
	segs []rateSeg // sorted, never overlapping
}

// rate: the speed of the clock at second t of the timeline.
func (c twoClock) rate(t float64) float64 {
	for _, s := range c.segs {
		if t >= s.a && t < s.b {
			return c.base * s.f
		}
	}
	return c.base
}

// real: the real seconds that pass while the timeline goes from 0 to t.
func (c twoClock) real(t float64) float64 {
	r := t / c.base
	for _, s := range c.segs {
		if ov := math.Min(t, s.b) - s.a; ov > 0 {
			r += ov * (1/(c.base*s.f) - 1/c.base)
		}
	}
	return r
}

// span: the real seconds of the window [a,b) of the timeline.
func (c twoClock) span(a, b float64) float64 { return c.real(b) - c.real(a) }
