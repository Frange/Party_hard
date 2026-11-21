package game

import (
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// v1.9.1 adjustments of the rare events (events.go, arrivals.go):
//
//  1. THE STREAKER does not cross every party any more: each party decides it when it loads, with its OWN dice
//     (g.rng never moves), 1 in streakerChance. Its window (55-145 s) is the same as before. No trophy or objective
//     depends on him (checked), so he has no pity.
//  2. PITY for the three BIG set pieces that have a trophy (UFO, ghost, T-Rex): after rarePityAfter parties in a row
//     without that one, its chance in each rare roll grows (UFO and ghost x3, T-Rex x4) until it comes out. Same idea as the
//     snakes (snakechance.go) and the tanks (tankchance.go): the counters live in memory only (nothing in progress.json)
//     and the limits of rareBigAfter / rareBigMax still apply, so a party never has more than 2 big ones.
// ---------------------------------------------------------------------------

const (
	streakerChance = 0.5 // share of the parties that have a streaker
	rarePityAfter  = 6   // parties in a row without that big set piece before its chance grows
)

var (
	streakRng  *rand.Rand
	streakSeed int64 // tests: non-zero = deterministic dice

	rareMiss    [evKinds]int  // parties in a row without that kind (session memory, only the pity kinds count)
	rareSeen    [evKinds]bool // kinds that came out in the party rareSeenLvl
	rareSeenLvl *Level
)

// rarePityKinds: the big set pieces that have a trophy, with how many times likelier they get under pity.
var rarePityKinds = []struct {
	kind int
	mult float64
	base float64 // chance of the kind in one rare roll, as rareKind gives it
}{
	{evUFO, 3, 1.0 / evKinds},
	{evGhost, 3, 1.0 / evKinds},
	{evRex, 4, 0.4 / evKinds}, // only 40 % of the T-Rex rolls stay (rareKind)
}

func streakDice() *rand.Rand {
	if streakRng == nil {
		sd := streakSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x57ea4e
		}
		streakRng = rand.New(rand.NewSource(sd))
	}
	return streakRng
}

// streakerToday: does this party have a streaker? (loadLevel, own dice.)
func streakerToday() bool { return streakDice().Float64() < streakerChance }

// rarePityPick: the extra roll of rareKind: a kind in pity takes the place of the rolled one with the probability that
// brings it to mult times its normal one. -1 = none.
func rarePityPick(r *rand.Rand, miss *[evKinds]int) int {
	if miss == nil {
		return -1
	}
	for _, p := range rarePityKinds {
		if miss[p.kind] >= rarePityAfter && r.Float64() < p.base*(p.mult-1) {
			return p.kind
		}
	}
	return -1
}

// rarePityMark: a rare event of this kind started in this party.
func (g *Game) rarePityMark(kind int) {
	if rareSeenLvl != g.lvl {
		rareSeenLvl, rareSeen = g.lvl, [evKinds]bool{}
	}
	rareSeen[kind] = true
}

// rarePityEnd: the party g.lvl is over (loadLevel of the next one): the pity kinds that did not come out add a miss.
// Short parties (restarts, menus), the secret ones, STEALTH and the editor do not count.
func (g *Game) rarePityEnd() {
	if g.lvl == nil || g.time < 90 || g.stealth || g.fromEditor || g.noRandomExtras() {
		return
	}
	seen := rareSeen
	if rareSeenLvl != g.lvl {
		seen = [evKinds]bool{}
	}
	for _, p := range rarePityKinds {
		if seen[p.kind] {
			rareMiss[p.kind] = 0
		} else {
			rareMiss[p.kind]++
		}
	}
	rareSeenLvl, rareSeen = nil, [evKinds]bool{}
}
