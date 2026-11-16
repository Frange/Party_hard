package main

import (
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// THE HANDS (owner, 2026-11-15, after 1.4.1: "la mano del demonio casi no se ve; la de Dios tampoco, pero que siga
// siendo más rara"). They used to be two of the 25 kinds of the rare set pieces (events.go): 1 roll in 25 each, about
// 3 rolls after the first minute, so ~1 party in 7; and God's hand needs room in the kill target (cap.go), which the
// taxis and the bus fill in the first minute: it almost never came.
//
// Now each party decides them in loadLevel with dice of its own (like the blackout or the killer), outside the
// party events (they never count in the mean of TestPartyEventsFrequencyPerParty) and outside the random rare kinds:
//   - Satan's hand: handSatChance of the parties, between handSatMin and handSatMax s (~1 party in 3-4);
//   - God's hand: handGodChance (rolled in ~1 party in 7, seen in ~1 in 9-10), between handGodMin and handGodMax s: early, before the taxis and the
//     bus fill the kill target, because his new guests only take the room guestRoom() gives (the hard cap of cap.go
//     is never passed; if there is no room he does not come).
// If the hand cannot come at its time (too few guests, the target full) it tries again every handRetry s until
// handGiveUp s after its window. Never in stealth nor on the island. Capture: -event 4 (Satan) / -event 5 (God).
// ---------------------------------------------------------------------------

const (
	handSatChance = 0.30
	handGodChance = 0.15 // ~1 in 7 rolled; the ones without room left (cap.go) drop it to ~1 in 9-10 seen
	handSatMin    = 75.0
	handSatMax    = 230.0
	handGodMin    = 50.0
	handGodMax    = 80.0
	handRetry     = 8.0
	handGiveUp    = 90.0
)

var (
	handsRng  *rand.Rand
	handsSeed int64  // tests: non-zero = deterministic dice
	handsLvl  *Level // the party the plan below is for
	handsPlan struct {
		satAt, godAt float64 // party time when the hand comes (0 = not this party, or it came)
		satEnd       float64
		godEnd       float64
	}
	handsForce int // tests: 1 = both hands this party, -1 = none, 0 = the dice
)

func handsDice() *rand.Rand {
	if handsRng == nil {
		sd := handsSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x4a4d
		}
		handsRng = rand.New(rand.NewSource(sd))
	}
	return handsRng
}

// handsRoll: the hands of a party of these traits (pure, for the tests): the time of each one, 0 = none.
func handsRoll(r *rand.Rand) (sat, god float64) {
	a, b, c, d := r.Float64(), r.Float64(), r.Float64(), r.Float64() // always the four: one does not move the other
	if a < handSatChance {
		sat = handSatMin + b*(handSatMax-handSatMin)
	}
	if c < handGodChance {
		god = handGodMin + d*(handGodMax-handGodMin)
	}
	return sat, god
}

// handsReset: called by loadLevel once the level is built.
func (g *Game) handsReset() {
	handsLvl = g.lvl
	handsPlan.satAt, handsPlan.godAt = 0, 0
	if g.stealth || g.levelIdx == specialJurassic || handsForce < 0 {
		return
	}
	sat, god := handsRoll(handsDice())
	if handsForce > 0 {
		sat, god = handSatMin, handGodMin
	}
	handsPlan.satAt, handsPlan.godAt = sat, god
	handsPlan.satEnd, handsPlan.godEnd = handSatMax+handGiveUp, handGodMax+handGiveUp
}

// handBusy: a hand is in the sky now.
func (g *Game) handBusy() bool {
	for _, e := range g.events {
		if e.kind == evSatan || e.kind == evGod {
			return true
		}
	}
	return false
}

// handsStep: the planned hands come at their time (updateEvents).
func (g *Game) handsStep() {
	if g.lvl == nil || handsLvl != g.lvl || fastEv {
		return
	}
	p := &handsPlan
	if p.satAt > 0 && g.time >= p.satAt && !g.handBusy() {
		switch {
		case g.handSat || g.launchRare(evSatan):
			p.satAt = 0
		case g.time > p.satEnd:
			p.satAt = 0
		default:
			p.satAt = g.time + handRetry
		}
	}
	if p.godAt > 0 && g.time >= p.godAt && !g.handBusy() && (g.handGod || g.handGodRoom() > 0 || g.time > p.godEnd) {
		at := p.godAt
		p.godAt = 0 // from here guestRoom() gives him the places it kept (handGodWaits is false)
		switch {
		case g.handGod || g.launchRare(evGod):
		case g.time > p.godEnd:
		default:
			p.godAt = math.Max(at, g.time) + handRetry
		}
	}
}

// handGodHold: places of the kill target the other arrivals leave free while God's hand is planned and still to come
// (the taxis and the bus used to fill the target before his window, and then he never came: TestHandsComeInTheParty).
const handGodHold = 3

// handGodWaits: God's hand is planned in this party and has not come yet.
func (g *Game) handGodWaits() bool {
	return handsLvl != nil && handsLvl == g.lvl && handsPlan.godAt > 0 && !g.handGod
}

// handGodRoom: the room God's hand would find now (guestRoom without the places kept for him).
func (g *Game) handGodRoom() int {
	r := g.guestRoom()
	if g.handGodWaits() && !g.arrivalsClosed() {
		r = maxI(0, minI(g.guestCap()-g.guestLive(), g.goalLeft()))
	}
	return r
}
