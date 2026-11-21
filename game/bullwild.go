package game

import (
	"flag"
	"math"
	"math/rand"
	"sort"
)

// ---------------------------------------------------------------------------
// PLAZA DE TOROS: THE WILD BULL (v1.5.0, asked by the user). Only in the campaign party of the bullring (icon "bull",
// not the random mode, the editor or the stealth mode) the bull of the level (gen2.go genBullring) becomes a WILD
// bull: it comes out of the toriles (the west gate, red) and roams the whole plaza, charges the nearest guest it sees
// ("MUUU!" 0,9 s, then a charge) and KILLS him (a body, blood, BAJAS counts it, but it is not the player's kill: no
// stars, no points, nobody calls the police for it: the body is "reported" at once). The guests who see it (and a
// few more, the rumour runs) RUN to the nearest of the 4 gates of the ruedo and LEAVE the party through it: gone, out
// of the kill target (like a taxi, events_street.go taxiBoard), so the party can be WON with no kill at all. No guest
// arrives while the bull is loose (cap.go arrivalsClosed). When no guest is left, the DJ leaves by the north gate,
// the guards go home and a killer still hunting leaves too (they vanish): the party ends.
//
// The player: the bull charges him only when he is the nearest thing it sees and close (bwPlayerSee). The first hit
// knocks him down (3 s, tossed aside, "¡Revolcón!"); the SECOND hit of the party kills him (game over, like any death).
// After a hit the bull leaves that player alone for bwPlayerRest seconds.
// Not done (documented): the capote / lure to steer it (the user said optional).
//
// The objective of the level (levelobjectives.go, block "ESPECIAL TORO"): win the party with NO kill of yours (hands,
// poison and traps count as yours: runStats.killsOf).
// ---------------------------------------------------------------------------

const (
	bwWalk       = 42.0  // wandering speed
	bwCharge     = 150.0 // charging speed (a running guest makes ~55)
	bwSee        = 150.0 // how far it sees a still guest, straight ahead (v1.8.0: no radar)
	bwSeeMove    = 210.0 // ...one that moves or runs in front of it
	bwSense      = 36.0  // anything this close is felt even behind it
	bwConeCos    = 0.35  // cone of sight: cos of the half angle (about 70 degrees each side of where it faces)
	bwRageSee    = 320.0 // ...when it has not charged for bwRageAfter seconds (then it sees all around)
	bwRageAfter  = 20.0
	bwAttention  = 0.6   // chance that a look finds a target at all (the rest of the time it is distracted)
	bwMissP      = 0.25  // chance that a charge goes wide and passes by
	bwPickAmong  = 3     // it picks at random among this many of the nearest visible ones
	bwPlayerSee  = 110.0 // it charges a player only this close (and only if he is the nearest)
	bwPlayerRest = 12.0  // seconds it leaves a player alone after hitting him
	bwRest       = 7.0   // pause after a charge
	bwWarn       = 0.9   // "MUUU!" before the charge
	bwChargeMax  = 2.2   // a charge gives up after this
	bwWitness    = 140.0 // guests this close who see the kill run away
	bwWitnessP   = 0.6   // ...each one with this chance (the rest freeze and stay)
	bwScare      = 70.0  // guests this close to the "MUUU!" run away
	bwFleeMax    = 40.0  // a guest who could not reach his gate in this time slips out anyway
	bwRumour     = 1     // guests anywhere who hear of each kill and leave too
	bwCopDaze    = 4.0   // seconds a policeman or guard stays dazed after the horns
	bwStartT     = 2.5   // the bull waits in the ruedo a moment at the start
)

// objective counters of the bullring (g.objBump / g.objCount, levelobjectives.go)
const (
	objBullK    = "bullkills" // guests the wild bull killed
	objBullFled = "bullfled"  // people who left through the gates
)

// bwGateDeg: the direction of each gate from the centre of the ruedo (east, south, west, north). The exit point of
// each one is bullGateExit (bullring_geo.go): in the esplanade, just outside the stands, at the end of its passage.
var bwGateDeg = [4]float64{0, 90, 180, 270}

// bwToril: where the bull starts: INSIDE the ruedo (the sand), a bit west of the centre (v1.8.0, asked by the user: it
// used to wait in the toriles passage). Fixed, so every seed starts it in the ring.
var bwToril = Vec{bullCX - 90, bullCY + 10}

type bullWild struct {
	lvl      *Level
	armT     float64
	bull     *Animal
	rng      *rand.Rand
	flee     map[*Guest]*bwFlee
	hits     map[*Player]int
	restP    map[*Player]float64 // until when (g.time) it leaves that player alone
	kills    int                 // guests the bull killed
	fled     int                 // people who left through the gates
	calmT    float64             // seconds since the last charge
	lookT    float64
	cool     float64 // seconds before it looks for another victim (after a charge)
	exits    [4]Vec
	end      bool // the guests are all out: the DJ and the guards leave
	demo     bool // -bulldemo done
	tgtGuest *Guest
}

type bwFlee struct {
	gate int
	t    float64
	rep  float64
	far  bool // he has reached the gate's exit and walks on out into the esplanade before he is gone (v1.8.2)
}

func init() {
	for k, v := range map[string]string{
		"¡El toro está suelto! Huyen por las puertas": "The bull is loose! They run for the gates",
		"¡Revolcón! Otra cornada y no lo cuentas":     "Tossed! One more horn and you are done",
		"Un toro te ha embestido":                     "A bull rammed you",
		"Un toro":                                     "A bull",
		"¡Que viene el toro!":                         "The bull is coming!",
		"¡Me largo!":                                  "I'm out of here!",
		"La plaza se vacía: los guardias se van":      "The ring empties: the guards go home",
		"MUUU!": "MOOO!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// bullWildOn: the wild bull runs in this party (the campaign bullring).
func (g *Game) bullWildOn() bool {
	return g.lvl != nil && g.lvl.Def != nil && g.lvl.Def.Icon == "bull" && isBullring(g.lvl.Def) &&
		g.levelIdx >= 0 && g.levelIdx < campaignN && !g.fromEditor && !g.stealth && g.mode == ModePlay
}

// bwActive: the wild bull of THIS party is armed.
func (g *Game) bwActive() bool {
	return g.bw != nil && g.bw.lvl == g.lvl && g.bullWildOn()
}

// bullWildArm: the bull of the level becomes the wild one and starts inside the ruedo.
func (g *Game) bullWildArm() {
	w := &bullWild{lvl: g.lvl, armT: g.time, rng: rand.New(rand.NewSource(g.rng.Int63())),
		flee: map[*Guest]*bwFlee{}, hits: map[*Player]int{}, restP: map[*Player]float64{}}
	for i := range w.exits {
		w.exits[i] = g.lvl.NearestFree(bullGateExit(i))
	}
	for _, a := range g.animals {
		if a.kind == animBull && !a.dead {
			w.bull = a
			break
		}
	}
	if w.bull == nil { // the level always has one, but never without it: a new one (the cap keeps 1 bull, 8 animals)
		w.bull = &Animal{kind: animBull, face: 1, coat: 0}
		if len(g.animals) >= animalMax {
			g.animals = g.animals[:animalMax-1]
		}
		g.animals = append(g.animals, w.bull)
	}
	b := w.bull
	b.pos = g.lvl.NearestFree(bwToril)
	b.face, b.home, b.state, b.timer, b.path, b.victim = 1, false, aIdle, bwStartT, nil, nil
	b.area = Rect{0, 0, g.lvl.Def.W, g.lvl.Def.H}
	g.bw = w
	g.say("¡El toro está suelto! Huyen por las puertas")
}

// bullWildTick: every frame of the party (updatePlay).
func (g *Game) bullWildTick(dt float64) {
	if !g.bullWildOn() {
		return
	}
	if g.bw == nil || g.bw.lvl != g.lvl || g.time < g.bw.armT {
		g.bullWildArm()
	}
	w := g.bw
	w.calmT += dt
	g.bwDemo()
	if w.end {
		g.bwKillersLeave()
		return
	}
	left := 0
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.py == nil {
			left++
		}
	}
	if left > 0 || g.time < 1 {
		return
	}
	// nobody left but the staff: the DJ goes out by the north gate, the guards go home
	w.end = true
	for _, gu := range g.guests {
		if !gu.out() && gu.perf != "" {
			g.bwStartFlee(gu, 3)
		}
	}
	for _, gd := range g.guards {
		if !gd.dead && gd.vip == 0 {
			pevPuff(g, gd.pos, 8, w.rng)
			gd.dead, gd.icon = true, ""
			g.total--
			w.fled++
		}
	}
	g.say("La plaza se vacía: los guardias se van")
	g.bwKillersLeave()
	g.checkDone()
}

// bwKillersLeave: with nobody left to hunt, a killer walking the plaza leaves too (one still on his way leaves as soon
// as he steps out): the party can end without the player killing him.
func (g *Game) bwKillersLeave() {
	for _, s := range g.allSlashers() {
		if s.state == slHunt {
			pevPuff(g, s.pos, 8, g.bw.rng)
			s.state = slGone
			g.total--
			g.bw.fled++
			g.checkDone()
		}
	}
}

// bwOwns: the wild bull is this animal (updateBull hands it over).
func (g *Game) bwOwns(a *Animal) bool { return g.bwActive() && g.bw.bull == a }

// updateBullWild: the wild bull (called by updateBull for it).
func (g *Game) updateBullWild(a *Animal, dt float64) {
	w := g.bw
	a.sprayT = math.Max(0, a.sprayT-dt)
	switch a.state {
	case aWarn:
		a.timer -= dt
		t := g.bwTargetPos(a.victim)
		if t == (Vec{}) {
			a.state, a.timer = aIdle, 0.5
			return
		}
		a.face = 1
		if t.X < a.pos.X {
			a.face = -1
		}
		if a.timer <= 0 {
			a.state, a.timer, a.hit = aCharge, bwChargeMax, false
			a.path = nil
			w.calmT = 0
		}
	case aCharge:
		a.timer -= dt
		t := g.bwTargetPos(a.victim)
		if t == (Vec{}) {
			a.state, a.timer = aIdle, 1
			w.cool = bwRest * 0.5
			return
		}
		a.moving = true
		a.victimRepath(g, t, dt)
		g.animalWalk(a, bwCharge, dt)
		if int(a.anim*8) != int((a.anim-dt)*8) {
			g.burst(Vec{a.pos.X - a.face*10, a.pos.Y - 1}, 2, 28, rgb(0xb8a888), 0.45, 2, -20)
		}
		if dist(a.pos, t) < 16 && w.rng.Float64() < bwMissP { // it goes wide and passes by
			a.state, a.timer, a.path, a.victim = aIdle, 1.5, nil, nil
			w.cool = bwRest
			a.icon, a.iconT = "...", 1
		} else if dist(a.pos, t) < 16 {
			g.bwHit(a, a.victim)
			// whoever stands right in its way falls too (one at most)
			for _, gu := range g.guests {
				if gu != a.victim && !gu.out() && gu.py == nil && dist(gu.pos, a.pos) < 13 {
					g.bwHit(a, gu)
					break
				}
			}
			a.state, a.timer, a.path = aIdle, 1.2, nil
			w.cool = bwRest
		} else if a.timer <= 0 {
			a.state, a.timer, a.path = aIdle, 1, nil
			w.cool = bwRest * 0.5
		}
	default: // idle / walk: wander the whole plaza and look for someone
		if g.time-w.armT < bwStartT {
			a.state = aIdle
			return
		}
		if a.state == aWalk {
			if g.animalWalk(a, bwWalk, dt) {
				a.state, a.timer = aIdle, 0.4+w.rng.Float64()
			}
		} else {
			a.timer -= dt
			if a.timer <= 0 {
				a.path = g.lvl.Path(a.pos, g.lvl.RandomRoam(w.rng))
				a.state = aWalk
			}
		}
		w.cool -= dt
		w.lookT -= dt
		if w.lookT > 0 || w.cool > 0 {
			return
		}
		w.lookT = 0.6
		if v := g.bwPick(a); v != nil {
			a.state, a.timer, a.victim, a.path = aWarn, bwWarn, v, nil
			a.icon, a.iconT = "MUUU!", 1.2
			g.snd.Play("alert")
			for _, gu := range g.guests { // the ones right next to it run before the charge
				if dist(gu.pos, a.pos) < bwScare && gu != v {
					g.bwStartFlee(gu, -1)
				}
			}
		}
	}
}

// bwTargetPos: where the victim is now (zero when it is out of reach: dead, gone, hidden, fled).
func (g *Game) bwTargetPos(v any) Vec {
	switch t := v.(type) {
	case *Player:
		if t.dead || t.hidden {
			return Vec{}
		}
		return t.pos
	case *Guest:
		if t.out() {
			return Vec{}
		}
		return t.pos
	case *Cop:
		for _, c := range g.cops {
			if c == t {
				return t.pos
			}
		}
	case *Guard:
		if !t.dead {
			return t.pos
		}
	}
	return Vec{}
}

// bwCand is something the bull may charge: a guest, the player, a policeman or a guard.
type bwCand struct {
	v any
	d float64
}

// bwSees: can the bull notice a thing at pos (moving or not)? Limited range, a cone in front of it (it faces left or
// right), line of sight; the moving or running ones are seen further; whatever is very close is felt anyway.
func (g *Game) bwSees(a *Animal, pos Vec, moving bool) (float64, bool) {
	w := g.bw
	d := dist(pos, a.pos)
	rage := w.calmT > bwRageAfter
	rng := bwSee
	if moving {
		rng = bwSeeMove
	}
	if rage {
		rng = bwRageSee
	}
	if d >= rng {
		return d, false
	}
	if !rage && d >= bwSense {
		if d < 1 || (pos.X-a.pos.X)*a.face/d < bwConeCos {
			return d, false
		}
	}
	return d, g.lvl.LOS(a.pos, pos)
}

// bwCandidates: everything it can see now, nearest first.
func (g *Game) bwCandidates(a *Animal) []bwCand {
	w := g.bw
	var out []bwCand
	add := func(v any, pos Vec, moving bool) {
		if d, ok := g.bwSees(a, pos, moving); ok {
			out = append(out, bwCand{v, d})
		}
	}
	for _, gu := range g.guests {
		if gu.out() || gu.py != nil || gu.state == gKiller || gu.state == gLift || gu.inside != nil {
			continue
		}
		_, fleeing := w.flee[gu]
		add(gu, gu.pos, gu.moving || fleeing)
	}
	for _, c := range g.cops { // the police on the scene are valid targets too (v1.8.0)
		if c.medic || c.veh != nil || c.climb > 0 {
			continue
		}
		add(c, c.pos, c.moving)
	}
	for _, gd := range g.guards {
		if gd.dead || gd.vip != 0 || g.guardAsleep(gd) {
			continue
		}
		add(gd, gd.pos, gd.moving)
	}
	if p := g.p; p != nil && !p.dead && !p.hidden && g.time >= w.restP[p] {
		if d, ok := g.bwSees(a, p.pos, p.moving); ok && d < bwPlayerSee {
			out = append(out, bwCand{p, d})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].d < out[j].d })
	return out
}

// bwPick: distracted a good part of the time; otherwise one of the nearest few it sees (at random, not always the
// closest), or nothing.
func (g *Game) bwPick(a *Animal) any {
	w := g.bw
	c := g.bwCandidates(a)
	if len(c) == 0 || w.rng.Float64() > bwAttention {
		return nil
	}
	n := minI(len(c), bwPickAmong)
	return c[w.rng.Intn(n)].v
}

// bwHit: the horns reach someone.
func (g *Game) bwHit(a *Animal, v any) {
	w := g.bw
	switch t := v.(type) {
	case *Player:
		if t.dead || t.hidden || t != g.p {
			return
		}
		w.hits[t]++
		w.restP[t] = g.time + bwPlayerRest
		g.snd.Play("thud")
		a.sprayT = 0.7
		if w.hits[t] >= 2 {
			g.die("Un toro te ha embestido")
			return
		}
		t.knockT, t.danceT = 3, 0
		push := Vec{t.pos.X + a.face*26, t.pos.Y}
		if g.lvl.Free(push) {
			t.pos = push
		}
		g.burst(Vec{t.pos.X, t.pos.Y - 20}, 8, 60, rgb(0xffe060), 0.4, 2, 100)
		g.say("¡Revolcón! Otra cornada y no lo cuentas")
	case *Cop, *Guard: // the police are knocked silly: dazed and coughing for a while (smogT), no stars for the player
		var pos Vec
		switch c := t.(type) {
		case *Cop:
			c.smogT, pos = math.Max(c.smogT, bwCopDaze), c.pos
			c.icon, c.iconT = "!", 1
		case *Guard:
			c.smogT, pos = math.Max(c.smogT, bwCopDaze), c.pos
		}
		a.sprayT = 0.7
		g.snd.Play("thud")
		g.burst(Vec{pos.X, pos.Y - 18}, 8, 60, rgb(0xffe060), 0.4, 2, 100)
	case *Guest:
		if t.out() {
			return
		}
		delete(w.flee, t)
		pos := t.pos
		if g.animalKill(t, "", "Un toro") {
			if n := len(g.bodies); n > 0 {
				g.bodies[n-1].reported = true // everybody saw the bull: nobody calls the police for it
				g.bodies[n-1].label = guestLabel(t)
			}
			w.kills++
			g.objBump(objBullK, 1)
			a.sprayT = 0.7
			g.burst(Vec{pos.X, pos.Y - 14}, 10, 80, rgb(0xd8d0c0), 0.4, 2, 100)
			g.bwPanic(pos)
		}
	}
}

// bwPanic: a guest fell to the horns at pos: who sees it runs for a gate, and the rumour sends a few more.
func (g *Game) bwPanic(pos Vec) {
	w := g.bw
	var rest []*Guest
	for _, gu := range g.guests {
		if gu.out() || gu.perf != "" || gu.py != nil {
			continue
		}
		if _, ok := w.flee[gu]; ok {
			continue
		}
		if dist(gu.pos, pos) < bwWitness && g.lvl.LOS(gu.pos, pos) && w.rng.Float64() < bwWitnessP {
			g.bwStartFlee(gu, -1)
		} else {
			rest = append(rest, gu)
		}
	}
	for k := 0; k < bwRumour && len(rest) > 0; k++ { // "¡que viene el toro!": the word runs
		i := w.rng.Intn(len(rest))
		g.bwStartFlee(rest[i], -1)
		rest = append(rest[:i], rest[i+1:]...)
	}
}

// bwStartFlee: the guest runs for a gate (gate -1: the nearest one away from the bull) and leaves the party there.
func (g *Game) bwStartFlee(gu *Guest, gate int) {
	w := g.bw
	if w == nil || gu.out() || gu.py != nil {
		return
	}
	if _, ok := w.flee[gu]; ok {
		return
	}
	switch gu.state {
	case gKiller, gZombie, gLift:
		return
	}
	if gate < 0 {
		best := math.MaxFloat64
		for i, e := range w.exits {
			s := dist(gu.pos, e)
			if w.bull != nil && bwNearSeg(w.bull.pos, gu.pos, e, 50) {
				s += 400 // the bull is in the way
			}
			if s < best {
				best, gate = s, i
			}
		}
	}
	if gu.partner != nil && gu.partner.partner == gu {
		gu.partner.partner = nil
		if gu.partner.state == gChat || gu.partner.state == gKiss || gu.partner.state == gWaitP {
			gu.partner.state, gu.partner.timer = gIdle, 1
		}
	}
	gu.partner = nil
	gu.inside, gu.queue, gu.wcInit = nil, nil, false
	gu.state, gu.path = gFlee, g.lvl.PathG(gu.pos, w.exits[gate])
	gu.icon, gu.iconT = "¡Que viene el toro!", 1.6
	if w.rng.Intn(2) == 0 {
		gu.icon = "¡Me largo!"
	}
	w.flee[gu] = &bwFlee{gate: gate}
}

// bwNearSeg: p is within r of the segment a-b.
func bwNearSeg(p, a, b Vec, r float64) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = clampF(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2, 0, 1)
	}
	return dist(p, Vec{a.X + dx*t, a.Y + dy*t}) < r
}

// bullFleeGuest: the guest is running for a gate (updateGuest hands him over); true = handled this frame.
func (g *Game) bullFleeGuest(gu *Guest, dt float64) bool {
	if g.bw == nil || !g.bwActive() {
		return false
	}
	w := g.bw
	f, ok := w.flee[gu]
	if !ok {
		return false
	}
	f.t += dt
	exit := w.exits[f.gate]
	if f.far {
		exit = g.bwFarExit(f.gate)
	}
	gu.state = gFlee
	f.rep -= dt
	if len(gu.path) == 0 && dist(gu.pos, exit) > 10 && f.rep <= 0 {
		f.rep = 0.5
		gu.path = g.lvl.PathG(gu.pos, exit)
	}
	gu.walk(guestRunSpeed, dt)
	if !f.far && dist(gu.pos, exit) <= 12 && f.t <= bwFleeMax {
		// v1.8.2: he used to vanish right at the gate mouth (7 px past the stands); now he walks on out into the esplanade
		f.far, f.rep = true, 0
		gu.path = g.lvl.PathG(gu.pos, g.bwFarExit(f.gate))
	} else if dist(gu.pos, exit) <= bwFarReach || f.t > bwFleeMax || (f.far && len(gu.path) == 0 && dist(gu.pos, exit) <= 30) {
		g.bwLeave(gu)
	}
	return true
}

// bwFarReach: a guest who walks on past the exit is gone when he is this close to his last point.
const bwFarReach = 6.0

// bwFarExit: the last point of a fleeing guest: bwFarDepth px further out from the gate's exit, on a free spot.
func (g *Game) bwFarExit(gate int) Vec {
	e := g.bw.exits[gate]
	d := [4]Vec{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}[gate]
	return g.lvl.NearestFree(Vec{e.X + d.X*bwFarDepth, e.Y + d.Y*bwFarDepth})
}

const bwFarDepth = 22.0

// bwLeave: the guest goes out through the gate: gone (not dead), out of the kill target.
func (g *Game) bwLeave(gu *Guest) {
	w := g.bw
	delete(w.flee, gu)
	if gu.out() {
		return
	}
	pevPuff(g, gu.pos, 6, w.rng)
	gu.gone, gu.icon, gu.iconT, gu.path, gu.moving = true, "", 0, nil, false
	g.total--
	w.fled++
	g.objBump(objBullFled, 1)
	g.checkDone()
}

// -bulldemo (debug, progress frozen like every flag): 2 s into the bullring the bull charges a guest in the middle of
// the ruedo and six guests run for the east gate, to look at both with -shot / -shotzoom.
var bullDemoF = flag.Bool("bulldemo", false, "PLAZA DE TOROS (-level 5): the wild bull charges and guests run for the east gate at 2 s (debug)")

func (g *Game) bwDemo() {
	w := g.bw
	if !*bullDemoF || g.time < 2 || w.demo {
		return
	}
	w.demo = true
	var pool []*Guest
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && gu.py == nil {
			pool = append(pool, gu)
		}
	}
	if len(pool) < 8 {
		return
	}
	b := w.bull
	b.pos = g.lvl.NearestFree(Vec{bullCX - 70, bullCY + 40})
	v := pool[0]
	v.pos, v.state, v.path = g.lvl.NearestFree(Vec{bullCX + 10, bullCY + 40}), gIdle, nil
	b.state, b.timer, b.victim, b.path = aWarn, 0.3, v, nil
	b.icon, b.iconT = "MUUU!", 1.2
	for k, gu := range pool[1:7] {
		gu.pos = g.lvl.NearestFree(Vec{bullCX + 60 + float64(k%3)*18, bullCY - 20 + float64(k/3)*30})
		g.bwStartFlee(gu, 0)
	}
}
