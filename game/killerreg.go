package game

import (
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// HOW OFTEN THE SPECIAL KILLER (the "Slasher": knife / chainsaw, he arrives in a macabre car or helicopter and
// kills guests) COMES TO A PARTY.
//
// Before: EVERY level had one 28-68 s after the start and, after each one was caught, up to two more 70-130 s later.
// Now (killerRegulation):
//   - a level has a killer with probability killerChance (0.85 now, 0.42 since v1.4.1, owner: "voy por la 12 y no he visto
//     ninguno"; 0.30 before, 0.22 until 2026-11-12), at a random moment (killerAtMin..killerAtMax, 30 s - 2:00); never
//     two parties in a row where one CAME: on average about 1 party in 3-4 (0.30). The old slow-player accelerator
//     (3:30, one comes anyway) was REMOVED: it gave a killer to almost every long party;
//   - at most ONE per level, unless the level passes killerSecondAfter (5:00): then one more (two in total at most);
//   - never in STEALTH (those levels never plan one), not in cinematics (they never run updateSlasher);
//   - 2P: the clock is the level's (g.time), and the budget is shared by both killer slots.
// The time is g.time: game time without pauses (the one the speed bonus uses).
// Not part of the rule: the T-Rex / island monsters (level design), and a guest who goes mad for a while
// (murderT in game.go, a guest, not a new arrival).
// After one is killed (goalkillers.go): the next different killer comes at the latest 2 parties later (Progress.KillerWait).
// v1.9.1 (killermulti.go): a party that reaches 2:30 with no killer gets one anyway (time guarantee), and sometimes a
// 2nd / 3rd comes in the same party (up to 3 at once).
// -killer forces one at ~6 s (like -fastevents) in every party; K (debug key) still sends one by hand.
// ---------------------------------------------------------------------------

const (
	killerRegulation  = true
	killerChance      = 0.85 // per party (v1.8.x, 0.42 before: only 3 cards after 25 parties); with no back-to-back parties the real rate is p/(1+p) = ~0.46 (about 1 in 2)
	killerAtMin       = 30.0
	killerAtMax       = 120.0
	killerSecondAfter = 300.0 // 5:00
	killerForcedAt    = 6.0
)

var killerRng *rand.Rand

// killerDice: one own generator for the whole session (a new time-seeded one per level could repeat).
func killerDice() *rand.Rand {
	if killerRng == nil {
		killerRng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return killerRng
}

// dbgKiller: -killer forces a killer in every party (debug).
var dbgKiller bool

type killerPlan struct {
	planned bool
	at      float64
	spawned int  // killers that came in this level
	played  bool // the level was really played (killerDue ran in ModePlay): not a menu backdrop
	// v1.9.1 (killermulti.go): extra killers at once and the time guarantee
	xRolled bool           // the dice for the extra killers were rolled (once, when the first one came)
	xAt     [2]float64     // game time of the 2nd and 3rd killer (0 = none planned)
	xSlot   [2]slasherSlot // their own slots (eachSlasher / allSlashers, twoplayers.go)
	xDone   int            // extra killers sent so far
	xNames  [6]string      // killers of this party (extras are different from each other)
	xForce  bool           // -killers N: ignore the dice, the guests and the delay
}

// killerLastCame: a killer came in the last level that was really played (the "never two in a row" rule).
var killerLastCame bool

// killerPlanFor decides whether a level gets a killer and when (its own rand: the dice of the party are not moved).
func killerPlanFor(r *rand.Rand, stealth bool) killerPlan {
	return killerPlanAfter(r, stealth, false)
}

// killerPlanAfter: prev = the previous party had a killer, so this one never does (no back-to-back killers).
func killerPlanAfter(r *rand.Rand, stealth, prev bool) killerPlan {
	if stealth {
		return killerPlan{}
	}
	if prev {
		r.Float64() // keep the dice stream the same length
		return killerPlan{}
	}
	if r.Float64() >= killerChance {
		return killerPlan{}
	}
	return killerPlan{planned: true, at: killerAtMin + r.Float64()*(killerAtMax-killerAtMin)}
}

// killerAllowed: how many killers may have come by game time t.
func (k killerPlan) allowed(t float64) int {
	n := 0
	if k.planned && t >= k.at {
		n = 1
	}
	if k.planned && t >= killerSecondAfter {
		n = 2 // a party that drags on past 5:00 may get one more (only if it had one already)
	}
	return n
}

// killerLevelReset runs when a level loads.
func (g *Game) killerLevelReset() {
	// v1.4.1: "the previous party had one" = a killer really CAME in the last level played (spawned). It used to be
	// "was planned", and every load that is not a party (the menu and list backdrop, a retry before his moment, the
	// RETO list) rolled the dice too: a plan rolled there blocked the next real party, so far fewer came than planned.
	// A load that was never played keeps the answer of the last party that was.
	if g.kp.played || g.kp.spawned > 0 {
		killerLastCame = g.kp.spawned > 0
	}
	prev := killerLastCame
	g.kp = killerPlan{}
	if !killerRegulation {
		return
	}
	g.slasherT, g.slot2.t = 0, 0 // the plan (kp) decides the moment, not the old random timers
	if g.stealth {
		return
	}
	switch {
	case dbgKiller || fastEv:
		g.kp = killerPlan{planned: true, at: killerForcedAt}
	default:
		g.kp = killerPlanAfter(killerDice(), g.stealth, prev)
		// after a killer was killed, the next one (a different one: goalkillers.go) is guaranteed within
		// killerNextWithin parties; never right after a party that had one (the no-back-to-back rule above)
		if g.killerWaitStep(prev) && !g.kp.planned {
			d := killerDice()
			g.kp = killerPlan{planned: true, at: killerAtMin + d.Float64()*(killerAtMax-killerAtMin)}
		}
	}
}

// killerDue: may a new killer come now?
func (g *Game) killerDue() bool {
	if g.noSlashers() { // (nokillers.go)
		return false
	}
	g.kp.played = true // only the party being played asks (updateSlasher)
	if !killerRegulation {
		return !g.slasherDone && g.time >= g.slasherT
	}
	return !g.stealth && g.time >= g.slasherT && g.kp.spawned < g.kp.allowed(g.time)
}
