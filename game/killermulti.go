package game

import "math/rand"

// ---------------------------------------------------------------------------
// v1.9.1 -- HOW OFTEN THE SPECIAL KILLERS COME, second part (the base rule is killerreg.go).
//
//  1. TIME GUARANTEE ("pity timer"): when a party has been going for killerPityAt (150 s of game time, the same clock as
//     killerreg.go) and NO killer has come in it yet, one comes, with the usual pickKiller (the ones the player still
//     lacks first, the Skull King only through his trophy). It ignores the "never two parties in a row" rule (it is
//     the reason of the guarantee) but needs killerExtraMinAlive guests alive. 150 s because the speed bonus tiers are
//     3:00 / 5:00 (levelscore.go): a quick party (< 2:30) is left alone, a party that drags on gets its killer.
//  2. SEVERAL AT ONCE (sometimes): once the first killer is out, with chance killerTwoChance there will be a 2nd
//     (killerXDelayMin..Max s after him) and with chance killerThreeChance a 3rd, never more than killerMaxAtOnce
//     alive, each different from the rest, only with killerExtraMinAlive guests alive and room in the kill target
//     (goalLeft: the places are reserved, goalReserve, so BAJAS x/N never passes the 70 / 95 cap). They are in
//     kp.xSlot (eachSlasher / allSlashers, twoplayers.go) like the killers of the cemetery. Each has his own police
//     quota (slashercops.go: copAt) and they ignore each other (a killer only hunts guests, guards and players).
//  3. Never in STEALTH, in the secret parties (hell, island: noRandomExtras), in the cemetery objective (its own 5).
//  -killers N (main.go) forces N killers with no dice (debug).
// ---------------------------------------------------------------------------

const (
	killerPityAt        = 150.0
	killerExtraMinAlive = 8
	killerTwoChance     = 0.18 // per party that has a killer
	killerThreeChance   = 0.04 // of those, how many also get a third
	killerXDelayMin     = 60.0 // the 2nd comes 60-120 s after the first was sent
	killerXDelayMax     = 120.0
	killerXThirdGapMin  = 30.0 // the 3rd, 30-90 s after the 2nd
	killerXThirdGapMax  = 90.0
	killerMaxAtOnce     = 3
	killerXRetry        = 5.0 // seconds before trying again when there was no room / pad
	killerForcedGap     = 8.0 // -killers: one more every 8 s
)

var (
	killerXRng  *rand.Rand
	killerXSeed int64
	dbgKillers  int // -killers N: N killers (1..3) in every party, no dice (debug)
)

func killerXDice() *rand.Rand {
	if killerXRng == nil {
		sd := killerXSeed
		if sd == 0 {
			sd = killerDice().Int63()
		}
		killerXRng = rand.New(rand.NewSource(sd))
	}
	return killerXRng
}

// killerExtrasOK: a party where extra / guaranteed killers may come.
func (g *Game) killerExtrasOK() bool {
	return killerRegulation && g.lvl != nil && !g.stealth && !g.noRandomExtras() && !g.isHell() && !g.noSlashers() &&
		g.slasherT < 1e8 && g.objGrave() == nil
}

// killerActive: killers of the party that are not gone (arriving or hunting).
func (g *Game) killerActive() int {
	n := 0
	for _, s := range g.allSlashers() {
		if s.state != slGone {
			n++
		}
	}
	return n
}

// killerPityDue: the time guarantee (the first killer of the party, no other came yet).
func (g *Game) killerPityDue() bool {
	if !g.killerExtrasOK() || g.kp.spawned > 0 || g.time < killerPityAt || g.killerActive() > 0 {
		return false
	}
	return g.guestLive() >= killerExtraMinAlive
}

// killerTaken: this killer is already in the party (or was): an extra one must be another.
func (g *Game) killerTaken(name string) bool {
	if g.kp.spawned == 0 && g.kp.xNames[0] == "" {
		return false
	}
	for _, n := range g.kp.xNames {
		if n == name {
			return true
		}
	}
	for _, s := range g.allSlashers() {
		if s.name == name {
			return true
		}
	}
	return false
}

// killerExtraReserve: extra killers still on their way (their place in the target is kept, goalReserve).
func (g *Game) killerExtraReserve() int {
	n := 0
	for i := range g.kp.xSlot {
		if s := g.kp.xSlot[i].s; s != nil && s.state == slArrive {
			n++
		}
	}
	return n
}

// killerExtraEach runs fn with each extra killer swapped into g.slasher (like objGraveEach).
func (g *Game) killerExtraEach(fn func()) {
	for i := range g.kp.xSlot {
		if g.kp.xSlot[i].s == nil {
			continue
		}
		g.swapSlotIn(&g.kp.xSlot[i])
		fn()
		g.swapSlotIn(&g.kp.xSlot[i])
	}
}

// killerExtraTick: every frame of the party (updateSlashers). Rolls the dice for extra killers when the first one
// is out, and sends them when their time comes.
func (g *Game) killerExtraTick() {
	k := &g.kp
	if !g.killerExtrasOK() {
		return
	}
	for _, s := range g.allSlashers() { // remember who came (the dead ones too)
		seen, free := false, -1
		for i, n := range k.xNames {
			seen = seen || n == s.name
			if n == "" && free < 0 {
				free = i
			}
		}
		if !seen && free >= 0 {
			k.xNames[free] = s.name
		}
	}
	if !k.xRolled && (k.spawned > 0 || k.xNames[0] != "") {
		k.xRolled = true
		d := killerXDice()
		r := d.Float64()
		a := d.Float64()
		b := d.Float64()
		if dbgKillers >= 2 {
			k.xAt[0], k.xForce = g.time+killerForcedGap, true
			if dbgKillers >= 3 {
				k.xAt[1] = g.time + 2*killerForcedGap
			}
		} else if r < killerTwoChance {
			k.xAt[0] = g.time + killerXDelayMin + a*(killerXDelayMax-killerXDelayMin)
			if r < killerThreeChance {
				k.xAt[1] = k.xAt[0] + killerXThirdGapMin + b*(killerXThirdGapMax-killerXThirdGapMin)
			}
		}
	}
	for i := range k.xAt {
		if k.xAt[i] <= 0 || g.time < k.xAt[i] || k.xSlot[i].s != nil || k.xSlot[i].done {
			continue
		}
		if i == 1 && k.xAt[0] > 0 && !k.xSlot[0].done {
			continue // the third only after the second
		}
		ok := g.killerActive() < killerMaxAtOnce && g.testVictim == nil && len(g.guests) >= 4
		if ok && !k.xForce {
			ok = g.guestLive() >= killerExtraMinAlive && g.goalLeft() >= 1 && g.total < g.totalCap()
		}
		if ok {
			g.swapSlotIn(&k.xSlot[i])
			ok = g.spawnSlasher() // sets slasherDone: the slot keeps it as "already sent" for good
			g.swapSlotIn(&k.xSlot[i])
			if ok {
				k.xDone++
				continue
			}
		}
		k.xAt[i] = g.time + killerXRetry
	}
}
