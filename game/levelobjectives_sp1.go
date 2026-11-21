package game

import (
	"fmt"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// LEVEL OBJECTIVES, ESPECIAL COMISARÍA-CEMENTERIO (v1.5.0): the helpers of the objectives of the COMISARÍA (icon
// "festival") and the CEMENTERIO (icon "grave"); their entries are in levelObjectives (levelobjectives.go, block
// "ESPECIAL COMISARIA-CEMENTERIO"). Everything below only acts while the objective of its level is armed (a campaign
// medal party): the random mode, the RETO DE HOY, the stealth mode and the editor are untouched.
//
// COMISARÍA "Un agente de cada cuerpo": one kill of a PLAYER of each of the five units of the staff (comisaria.go:
// the 10 guards, 2 police, 2 FBI, 2 army, 2 SWAT, 2 rangers; gd.staff = unit+1).
//   - Counts: the player's knife (killGuard, game.go) and the player's traps, gas, crane, cake... (trapGuardBy,
//     trapany.go): hook objGuardDown. The officers who come by car when the police is called (g.cops) are NOT the
//     staff and never count (decision: the objective is about the staff that is always there, the cars depend on the
//     stars and on the units the player has unlocked).
//   - Fails (red chip, the tip after 3 failed tries) when a unit has no staff left alive and none of them was a kill
//     of a player (a killer or anything else took both): the objective can no longer be met. The staff is not
//     replaced.
//   - How it is done (TestObjComisariaReachable plays it): the staff only react when they SEE a stab, a body being
//     carried or the police search (comStaffSees): stab them from behind with nobody looking, or lure them onto a
//     trap. A stab in front of guests is a crime like any other (v1.7.0: no phones here: the witness shouts and
//     the officers around come, comisaria_police.go).
//   - Each new unit: a message "CUERPOS n/5 · FBI" (the chip is the usual "OBJ n/5").
//
// CEMENTERIO "Acaba con los 5 asesinos": in the medal party FIVE killers come, besides the zombies and the fog.
//   - They are the killers of killer.go, each one in a slot of its own (slasherSlot, like the second killer of two
//     players): eachSlasher / allSlashers (twoplayers.go) include them, so they hunt, are drawn, are stabbed, fall in
//     traps, are arrested and count in aliveCount like the usual killer. Five DIFFERENT killers (pickKiller, retried;
//     never the endoskeleton, who shoots from afar; a repeated one, if the catalogue has no other, gets another tint).
//   - Staggered: the first at objGraveFirst s (+0..objGraveFirstJit), then one every objGraveGapMin..objGraveGapMax s
//     (own dice): all five by 1:35-2:55 at the latest. They walk in on foot out of the fog at a side of the map
//     (objGraveDoors, the one farthest from the players), never in a hearse.
//   - The usual killer of the party (killerreg.go plan) does not come in that party: the five replace him. They count
//     as "a killer came" (kp.spawned), so the next party has none (the never-two-in-a-row rule holds); the campaign
//     rate test (loadLevel only, no objective) is not touched.
//   - g.total: each one joins it when he arrives (like the usual killer, slasherArrives); their places are reserved
//     from the start (goalReserve, cap.go: objGraveReserve), so the kill target never passes goalMax.
//   - Counts: each of the five that is down: killed by a player (knife, trap, gas, mine) or arrested by the police
//     (slCuffed). The police chase the nearest one they see (copSlashTarget, the hook of copSlashHook in killer.go).
//     A message "ASESINOS n/5" each time.
//   - It does not fail at once: a party won before the five are down (or before all came) just has no medal.
// ---------------------------------------------------------------------------

const (
	objComID   = "com_units"
	objGraveID = "grave_killers"
	objComN    = 5 // the units of the staff
	objGraveN  = 5 // the killers of the cemetery

	objGraveFirst    = 15.0 // the first killer comes at this game time...
	objGraveFirstJit = 10.0 // ... plus up to this much
	objGraveGapMin   = 20.0 // then one every 20-40 s
	objGraveGapMax   = 40.0
)

// objGraveDoors: where the killers of the cemetery walk in (the sides of the map, inside the fence), nearest free cell.
var objGraveDoors = []Vec{{30, 80}, {30, 250}, {30, 400}, {930, 80}, {930, 250}, {930, 400}}

// objGraveTints: another colour for a killer repeated (only when the catalogue has fewer than five allowed).
var objGraveTints = []uint32{0x8a1a1a, 0x1a5a2a, 0x2a2a7a, 0x6a2a7a, 0x7a5a1a}

// objComUnitK: the counter of the player's kills of one unit of the staff.
func objComUnitK(u int) string { return fmt.Sprintf("comunit%d", u) }

// objSP1State: what the cemetery remembers during the party (objRun.sp1).
type objSP1State struct {
	lvl     *Level
	slots   []slasherSlot // one per killer (eachSlasher swaps each one into g.slasher)
	at      []float64     // when each one comes (0 = came)
	killers []*Slasher    // the ones that came
	names   map[string]bool
	said    int // the "ASESINOS n/5" said so far
	rng     *rand.Rand
}

var objSP1Seed int64 // tests: non-zero = deterministic dice of the cemetery

func init() {
	for k, v := range map[string]string{
		"CUERPOS %d/5 · %s":                "UNITS %d/5 · %s",
		"ASESINOS %d/5":                    "KILLERS %d/5",
		"¡Otro asesino sale de la niebla!": "Another killer walks out of the fog!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// objSP1Begin: objBegin of these two objectives (the cemetery plans its five killers).
func (g *Game) objSP1Begin() {
	if g.obj == nil || g.lvl == nil || g.stealth || g.obj.o.id != objGraveID {
		return
	}
	sd := objSP1Seed
	if sd == 0 {
		sd = time.Now().UnixNano() ^ 0x5a17
	}
	r := rand.New(rand.NewSource(sd))
	sp := &objSP1State{lvl: g.lvl, slots: make([]slasherSlot, objGraveN), at: make([]float64, objGraveN), names: map[string]bool{}, rng: r}
	t := objGraveFirst + r.Float64()*objGraveFirstJit
	for i := range sp.at {
		sp.at[i] = t
		t += objGraveGapMin + r.Float64()*(objGraveGapMax-objGraveGapMin)
	}
	g.obj.sp1 = sp
	g.kp = killerPlan{played: g.kp.played} // the five replace the usual killer of the party (killerreg.go)
}

// objGrave: the cemetery's state when it belongs to the level being played (nil otherwise).
func (g *Game) objGrave() *objSP1State {
	if g.obj == nil || g.obj.sp1 == nil || g.obj.sp1.lvl != g.lvl || g.lvl == nil {
		return nil
	}
	return g.obj.sp1
}

// objGraveSlots: the slots of the cemetery's killers (eachSlasher / allSlashers, twoplayers.go).
func (g *Game) objGraveSlots() []slasherSlot {
	if sp := g.objGrave(); sp != nil {
		return sp.slots
	}
	return nil
}

// swapSlotIn swaps a killer slot with the one the old code reads (g.slasher...), like swapSlasherSlot.
func (g *Game) swapSlotIn(sl *slasherSlot) {
	g.slasher, sl.s = sl.s, g.slasher
	g.slasherDone, sl.done = sl.done, g.slasherDone
	g.slasherT, sl.t = sl.t, g.slasherT
	g.slasherN, sl.n = sl.n, g.slasherN
}

// objGraveEach runs fn with each cemetery killer swapped into g.slasher (eachSlasher).
func (g *Game) objGraveEach(fn func()) {
	slots := g.objGraveSlots()
	for i := range slots {
		if slots[i].s == nil {
			continue
		}
		g.swapSlotIn(&slots[i])
		fn()
		g.swapSlotIn(&slots[i])
	}
}

// objGraveReserve: killers of the cemetery still to come (their places in the kill target, goalReserve).
func (g *Game) objGraveReserve() int {
	sp := g.objGrave()
	if sp == nil {
		return 0
	}
	n := 0
	for _, t := range sp.at {
		if t > 0 {
			n++
		}
	}
	return n
}

// objGraveDown: the cemetery's killers that are down (dead or arrested).
func (g *Game) objGraveDown() int {
	sp := g.objGrave()
	if sp == nil {
		return 0
	}
	n := 0
	for _, s := range sp.killers {
		if s.state == slGone || s.state == slCuffed {
			n++
		}
	}
	return n
}

// objSP1Tick: every frame of the party (objTick): the cemetery's killers come on time; the counts are said.
func (g *Game) objSP1Tick() {
	sp := g.objGrave()
	if sp == nil {
		return
	}
	for i, t := range sp.at {
		if t > 0 && g.time >= t {
			sp.at[i] = 0
			g.objGraveSpawn(sp, i)
		}
	}
	if n := g.objGraveDown(); n > sp.said {
		sp.said = n
		g.say(fmt.Sprintf(tr("ASESINOS %d/5"), n))
	}
}

// objGraveSpawn: killer i walks into the cemetery out of the fog.
func (g *Game) objGraveSpawn(sp *objSP1State, i int) {
	sl := &sp.slots[i]
	g.swapSlotIn(sl)
	cs, saw, name := g.objGravePick(sp, i)
	s := &Slasher{cs: cs, state: slArrive, hp: 3, chainsaw: saw, name: name, dir: DirDown, need: 2 + sp.rng.Intn(2)}
	g.termSpawn(s)
	g.plagueSpawn(s)
	g.slasher, g.slasherDone = s, true
	at := g.objGraveDoor()
	// slasherArrives puts him on foot at (x-12, y-24): no vehicle is added
	g.slasherArrives(&Vehicle{kind: 4, x: at.X + 12, y: at.Y + 24, owner: s})
	g.swapSlotIn(sl)
	sp.killers = append(sp.killers, s)
	pevPuff(g, s.pos, 10, sp.rng)
	g.say("¡Otro asesino sale de la niebla!")
	g.kp.spawned++ // a killer came in this party: the next one has none (killerreg.go)
	g.killerArrived()
}

// objGravePick: a killer different from the ones already in the cemetery (never the endoskeleton).
func (g *Game) objGravePick(sp *objSP1State, i int) (*CharSet, bool, string) {
	var cs *CharSet
	var saw bool
	var name string
	for try := 0; try < 24; try++ {
		cs, saw, name = g.pickKiller()
		if name != termSlug && !sp.names[name] {
			sp.names[name] = true
			return cs, saw, name
		}
	}
	if cs != nil && cs.Spec != nil && cs.rig == nil { // a repeated one: another colour
		spec := *cs.Spec
		tintSpec(&spec, objGraveTints[i%len(objGraveTints)])
		cs = newCharSet(&spec)
	}
	return cs, saw, name
}

// objGraveDoor: the side of the map farthest from the players, reachable.
func (g *Game) objGraveDoor() Vec {
	best, bd := Vec{}, -1.0
	for _, d := range objGraveDoors {
		p := g.lvl.NearestFree(d)
		near := 1e9
		for _, pl := range g.players() {
			if pl != nil {
				near = minF(near, dist(pl.pos, p))
			}
		}
		if near > bd {
			best, bd = p, near
		}
	}
	return best
}

// copSlashTarget: the killer an officer goes for (copSlashHook). As always the one killer of the party; in the
// cemetery, the one being cuffed right by him, else the nearest one hunting.
func (g *Game) copSlashTarget(c *Cop) *Slasher {
	if g.objGrave() == nil {
		return g.slasher
	}
	var best *Slasher
	bd := 1e9
	for _, s := range g.allSlashers() {
		d := dist(s.pos, c.pos)
		if s.state == slCuffed && d < 40 {
			return s
		}
		if s.state == slHunt && d < bd {
			best, bd = s, d
		}
	}
	return best
}

// ---- COMISARÍA ----

// objGuardDown: a guard died by a player's hand or trap (killGuard, trapGuardBy). A staff officer of the station
// counts for his unit.
func (g *Game) objGuardDown(gd *Guard) {
	if g.obj == nil || g.obj.o.id != objComID || gd == nil || gd.staff <= 0 || gd.staff > objComN {
		return
	}
	u := gd.staff - 1
	first := g.objCount(objComUnitK(u)) == 0
	g.objBump(objComUnitK(u), 1)
	if first {
		g.say(fmt.Sprintf(tr("CUERPOS %d/5 · %s"), g.objComUnits(), tr(starLabel(u))))
	}
}

// objComUnits: units of the staff with at least one kill of a player.
func (g *Game) objComUnits() int {
	n := 0
	for u := 0; u < objComN; u++ {
		if g.objCount(objComUnitK(u)) > 0 {
			n++
		}
	}
	return n
}

// objComLost: a unit has nobody left alive and none of them was the player's: the objective cannot be met.
func (g *Game) objComLost() bool {
	var alive [objComN]bool
	for _, gd := range g.guards {
		if gd.staff > 0 && gd.staff <= objComN && !gd.dead {
			alive[gd.staff-1] = true
		}
	}
	for u := 0; u < objComN; u++ {
		if !alive[u] && g.objCount(objComUnitK(u)) == 0 {
			return true
		}
	}
	return false
}
