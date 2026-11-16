package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LEVEL OBJECTIVES, TANDA 2 (v1.5.0): the counters and the helpers of the objectives of ESTACIÓN DE ESQUÍ, ROOFTOP
// PARTY, AUTOPISTA, ITALIA, ESTACIÓN DE TREN, OKTOBERFEZT (icon "cake"), DISCO SETENTERA, BARCO PIRATA and ESTACIÓN
// ESPACIAL (their entries are in levelObjectives, levelobjectives.go, block "TANDA 2").
//
// Hooks (one line each): objBegin -> objT2Begin, objTick -> objT2Tick, objDeath (levelobjectives_t1.go) ->
// objT2Death, killGuest -> objVictim (who died: dancing?), triggerTrapNow -> objTrapOn (which trap is killing), the
// use key -> objBallInteract (game.go interact), and the giant snowball of venueacts.go (objBallArm / objBallWait /
// objBallKill / objBallPrompt). Everything below only acts while the objective of its level is armed (a campaign medal
// party): the random mode, the RETO DE HOY, the stealth mode and the editor are untouched. No g.rng and no g.total.
//
//   - ESQUÍ: the GIANT SNOWBALL is always there and the PLAYER pushes it: it waits up the slope (objBallY, objBallMinX..objBallMaxX: never under the HUD), drifting
//     slowly towards the most crowded column while no player is near; E within objBallReach pushes it. Its dead are the
//     player's (like a trap's: g.credit, the owner in 2P). objBallNext s after one is gone the next one waits up there.
//     (Without the objective the old dice of venueacts.go decide, as before.)
//   - ROOFTOP (fuse box "electric" by the pool) and BARCO PIRATA (the 3 "pcannon" of the north rail): those traps
//     RELOAD objReloadSecs after going off. (v1.5.x: the birthday's exploding cake objective left with the birthday.)
//   - OKTOBERFEZT (icon "cake", it took the birthday's place): the players' kills of guests who were DRINKING at that
//     moment (objDrinking: gDrink, the state of a guest at a bar, a stall, the buffet, a long table, the waiter's tray
//     or the drinking contest; or the host raising his glass in the toast). The long tables are places to drink in
//     this party (oktoberfest_props.go) and a drink there lasts oktoDrinkSecs, so there are always people drinking.
//     The pirate ship has usable cannons (3 trap cannons, pcannon, plus 4 decorative ones run out on the south rail):
//     the objective counts the kills of the pcannon traps; the dynamite does not count.
//   - AUTOPISTA: fails when the stars pass 1, or when the located kills would give 2 stars even if the police types
//     the player has met cap the stars at 1 (a new player with only the local police could never fail it otherwise).
//   - ITALIA: kills inside the amphitheatre: the inner ellipse of its ring (italyColos, colosRX-colosT x colosRY-colosTY),
//     the named place of the level (the design said "zone by rectangle": the ellipse is the exact one).
//   - ESTACIÓN DE TREN: bodies of the players' kills left on the rails (the "rails" floor, trainRails as fallback), not
//     carried; each body counts once, even if it is moved later.
//   - DISCO SETENTERA: kills of guests that were dancing (gDance, gDanceWith) at that moment.
//   - ESTACIÓN ESPACIAL: the zero gravity (twist_zerog.go) ALWAYS happens, objZgAt (4 episodes of objZgDur s); the
//     kills during an episode (the alarm and the floating) count.
// ---------------------------------------------------------------------------

// counters of the objectives of the tanda 2 (g.objBump / g.objCount)
const (
	objBallK   = "snowball" // ESQUÍ: guests caught by a snowball a player pushed
	objZapK    = "poolzap"  // ROOFTOP: the players' kills of the fuse box in the pool
	objArenaK  = "arena"    // ITALIA: the players' kills inside the amphitheatre
	objRailK   = "rails"    // TREN: bodies of the players' kills left on the tracks
	objDrinkK  = "drink"    // OKTOBERFEZT: the players' kills of guests who were drinking
	objDanceK  = "dance"    // DISCO SETENTERA: the players' kills of dancing guests
	objCannonK = "cannon"   // BARCO PIRATA: kills of the cannons
	objZeroGK  = "zerog"    // ESTACIÓN ESPACIAL: the players' kills during the zero gravity

	objDrinkNeed  = 6     // OKTOBERFEZT: kills of drinking guests for the medal
	objReloadSecs = 30.0  // a fuse box or a cannon of the objective is ready again
	objBallY      = 50.0  // the snowball waits this high up the slope
	objBallMinX   = 260.0 // ... between these x: clear of the HUD panel (top left) and the trophy box (top right)
	objBallMaxX   = 780.0
	objBallReach  = 30.0 // a player this close can push it
	objBallNext   = 15.0 // seconds before the next ball waits up there
	objBallDrift  = 30.0 // px/s it drifts towards the crowd while nobody is near
	objBallNear   = 90.0 // ... "near"
	objZgDur      = 10.0 // seconds of each zero gravity episode of the objective
	objCannonProp = "pcannon"
)

var (
	objZgAt    = []float64{35, 105, 175, 245} // ESTACIÓN ESPACIAL: when each zero gravity alarm sounds
	trainRails = R(0, 262, 960, 64)           // the tracks of genTrainStation (fallback of the "rails" floor)
)

// objReload: the trap props that reload in the party of each objective.
var objReload = map[string]func(pr *Prop) bool{
	"roof_poolzap":   func(pr *Prop) bool { return pr.K != nil && pr.K.Trap == "electric" },
	"pirate_cannons": func(pr *Prop) bool { return pr.Name == objCannonProp },
}

// objT2State: what the TANDA 2 objectives remember during the party (objRun.t2).
type objT2State struct {
	vic      *Guest            // the guest dying right now (killGuest -> objDeath)
	trap     *Prop             // the trap going off right now (triggerTrapNow)
	usedAt   map[*Prop]float64 // traps of the objective that went off, and when
	pend     []Vec             // TREN: where the players' last kills fell (their bodies are spawned right after)
	bodyMine map[*Body]bool    // TREN: bodies already looked at: the players' or not
	onRails  map[*Body]bool    // TREN: bodies already counted
	ballDone float64           // ESQUÍ: when the last ball was gone (0 = none)
}

func init() {
	for k, v := range map[string]string{
		"El cuadro eléctrico vuelve a funcionar": "The fuse box works again",
		"Un cañón está cargado otra vez":         "A cannon is loaded again",
		"Otra bola de nieve espera en lo alto":   "Another snowball waits up the slope",
		"Empujar la bola":                        "Push the ball",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// st: the state of the TANDA 2 (created on demand).
func (r *objRun) st() *objT2State {
	if r.t2 == nil {
		r.t2 = &objT2State{usedAt: map[*Prop]float64{}, bodyMine: map[*Body]bool{}, onRails: map[*Body]bool{}}
	}
	return r.t2
}

func (g *Game) objIs(id string) bool { return g.obj != nil && g.obj.o.id == id }

// objT2Begin: the objective was just armed (objBegin): what its level must always have.
func (g *Game) objT2Begin() {
	if g.obj == nil || g.lvl == nil || g.stealth {
		return
	}
	switch g.obj.o.id {
	case "station_zerog":
		g.objZeroGAlways()
	}
}

// objZeroGAlways: the zero gravity of the station, always, objZgAt (the twist's own dice only start it).
func (g *Game) objZeroGAlways() {
	z := zgLive
	if z == nil || z.lvl != g.lvl || g.twistID() != "zerog" {
		d := twistByID("zerog")
		if d == nil || !d.match(g.lvl.Def) {
			return
		}
		twistCur = twistRun{g: g, def: d}
		twistCur.im = d.start(g, twistDice(), false)
		z = zgLive
	}
	if z == nil {
		return
	}
	z.at = append([]float64(nil), objZgAt...)
	z.dur = nil
	for range z.at {
		z.dur = append(z.dur, objZgDur)
	}
	z.i, z.phase = 0, zgWait
}

// objVictim: killGuest says who is dying, just before objDeath.
func (g *Game) objVictim(gu *Guest) {
	if g.obj != nil {
		g.obj.st().vic = gu
	}
}

// objTrapOn: triggerTrapNow says which trap is going off (nil when it is over); the reloading ones remember when.
func (g *Game) objTrapOn(pr *Prop) {
	if g.obj == nil {
		return
	}
	st := g.obj.st()
	st.trap = pr
	if f := objReload[g.obj.o.id]; pr != nil && f != nil && f(pr) {
		st.usedAt[pr] = g.time
	}
}

// objT2Death: a guest or a guard died at pos (mine: a kill of a player). Called by objDeath.
func (g *Game) objT2Death(pos Vec, mine bool) {
	r := g.obj
	if r == nil {
		return
	}
	st := r.st()
	vic := st.vic
	st.vic = nil
	if !mine {
		return
	}
	switch r.o.id {
	case "roof_poolzap":
		if st.trap != nil && st.trap.K != nil && st.trap.K.Trap == "electric" && g.lvl.InPool(pos) {
			g.objBump(objZapK, 1)
		}
	case "okto_lastround":
		if vic != nil && g.objDrinking(vic) {
			g.objBump(objDrinkK, 1)
		}
	case "pirate_cannons":
		if st.trap != nil && st.trap.Name == objCannonProp {
			g.objBump(objCannonK, 1)
		}
	case "italy_arena":
		if inItalyArena(pos) {
			g.objBump(objArenaK, 1)
		}
	case "disco70_fever":
		if vic != nil && (vic.state == gDance || vic.state == gDanceWith) {
			g.objBump(objDanceK, 1)
		}
	case "station_zerog":
		if zgLive != nil && zgLive.lvl == g.lvl && zgLive.on() {
			g.objBump(objZeroGK, 1)
		}
	case "train_tracks":
		st.pend = append(st.pend, pos)
	}
}

// objDrinking: the guest is drinking right now (OKTOBERFEZT objective): at a place to drink, on the waiter's tray,
// in the drinking contest (all gDrink), or the host raising his glass in the toast (partyevents_demo.go).
func (g *Game) objDrinking(gu *Guest) bool {
	if gu.state == gDrink {
		return true
	}
	for _, a := range g.pev.act {
		if ts, ok := a.D.(*toastState); ok && ts.sp == gu {
			return true
		}
	}
	return false
}

// inItalyArena: inside the ring of the amphitheatre of ITALIA (the sand and the arena).
func inItalyArena(p Vec) bool {
	dx := (p.X - italyColos.X) / (colosRX - colosT)
	dy := (p.Y - italyColos.Y) / (colosRY - colosTY)
	return dx*dx+dy*dy <= 1
}

// objStarsOver: AUTOPISTA, the stars went over 1 (or the located kills would give 2 even under a cap of 1).
func (g *Game) objStarsOver() bool {
	if g.stars > 1 || g.starFloor > 1 || g.starPeak > 1 {
		return true
	}
	if !g.policeCalled {
		return false
	}
	n := g.locatedN - g.caseLocBase
	for _, b := range g.bodies {
		if b.byPlayer && b.reported && !b.counted {
			n++
		}
	}
	return n/g.starStep() >= 2
}

// objT2Tick: every frame of a party with an objective (objTick): the traps that reload, the bodies on the tracks.
func (g *Game) objT2Tick() {
	r := g.obj
	if r == nil || g.lvl == nil {
		return
	}
	st := r.st()
	for pr, t := range st.usedAt {
		if g.time-t < objReloadSecs || g.run.done {
			continue
		}
		delete(st.usedAt, pr)
		if !pr.used || pr.gone {
			continue
		}
		pr.used, pr.armed, pr.armT, pr.armWait = false, false, 0, false
		switch r.o.id {
		case "roof_poolzap":
			g.say("El cuadro eléctrico vuelve a funcionar")
		case "pirate_cannons":
			g.say("Un cañón está cargado otra vez")
		}
	}
	if r.o.id == "train_tracks" {
		rails := g.objFloorRect("rails", trainRails)
		for _, b := range g.bodies {
			mine, seen := st.bodyMine[b]
			if !seen {
				for i, p := range st.pend {
					if dist(p, b.pos) < 0.5 {
						mine = true
						st.pend = append(st.pend[:i], st.pend[i+1:]...)
						break
					}
				}
				st.bodyMine[b] = mine
			}
			if mine && !st.onRails[b] && !b.carried && rails.Has(b.pos.X, b.pos.Y) {
				st.onRails[b] = true
				g.objBump(objRailK, 1)
			}
		}
	}
}

// ---- ESTACIÓN DE ESQUÍ: the giant snowball the player pushes ----------------------------------------------------

func (g *Game) objBallOn(run *vaRun) bool {
	return run != nil && run.kind == "snow" && g.objIs("snow_avalanche") && !g.stealth
}

// objBallArm: vaStart of the ski station: with the objective the ball always waits up the slope.
func (g *Game) objBallArm(run *vaRun) {
	if g.objBallOn(run) {
		run.ball = vaBall{wait: true, at: math.Max(g.time, 0.01), x: objBallClampX(g.lvl.Def.W / 2), y: objBallY, r: 12, owner: -1}
	}
}

// objBallWait: vaBallStep asks first; true = the objective handles the ball this frame (waiting or between balls).
func (g *Game) objBallWait(run *vaRun, dt float64) bool {
	if !g.objBallOn(run) {
		return false
	}
	b := &run.ball
	st := g.obj.st()
	switch {
	case b.wait:
		g.objBallDrift(b, dt)
		return true
	case b.done:
		if st.ballDone == 0 {
			st.ballDone = g.time
		}
		if g.time >= st.ballDone+objBallNext {
			st.ballDone = 0
			x := b.x
			g.objBallArm(run)
			run.ball.x = x
			g.say("Otra bola de nieve espera en lo alto")
		}
		return true
	case !b.on:
		g.objBallArm(run)
		return true
	}
	return false // rolling: the usual code of venueacts.go
}

// objBallDrift: while no player is near, the waiting ball creeps along the top towards the busiest column.
func (g *Game) objBallDrift(b *vaBall, dt float64) {
	for _, p := range g.players() {
		if p != nil && !p.dead && dist(p.pos, Vec{b.x, b.y}) < objBallNear {
			return
		}
	}
	best, bx := -1, b.x
	for x := 80.0; x <= g.lvl.Def.W-80; x += 40 {
		n := 0
		for _, gu := range g.guests {
			if !gu.out() && math.Abs(gu.pos.X-x) < vaBallRadius+6 {
				n++
			}
		}
		if n > best {
			best, bx = n, x
		}
	}
	bx = objBallClampX(bx)
	step := objBallDrift * dt
	switch {
	case bx > b.x+step:
		b.x += step
	case bx < b.x-step:
		b.x -= step
	default:
		b.x = bx
	}
}

func objBallClampX(x float64) float64 { return math.Max(objBallMinX, math.Min(objBallMaxX, x)) }

// objBallCanPush: the ball waits and p can reach it.
func (g *Game) objBallCanPush(run *vaRun, p *Player) bool {
	if !g.objBallOn(run) || !run.ball.wait || p == nil || p.dead || p.hidden || p.carrying != nil {
		return false
	}
	return dist(p.pos, Vec{run.ball.x, run.ball.y}) < objBallReach
}

// objBallInteract: the use key next to the waiting ball pushes it down the slope.
func (g *Game) objBallInteract(p *Player) bool {
	run := g.vaActive()
	if !g.objBallCanPush(run, p) {
		return false
	}
	b := &run.ball
	b.wait, b.on, b.mine, b.done, b.killed, b.at = false, true, true, false, 0, math.Max(g.time, 0.01)
	b.owner = -1
	if g.is2P() {
		b.owner = g.playerIndex(p)
	}
	g.say("¡Una bola de nieve gigante baja por la pista!")
	if g.snd != nil {
		g.snd.Play("alert")
	}
	return true
}

// objBallKill: a guest under a ball a player pushed: his kill, like a trap's (the owner's in 2P).
func (g *Game) objBallKill(b *vaBall, gu *Guest) {
	g.coopCreditOwner(b.owner, func() {
		was := g.credit
		g.credit = true
		g.trapKill(gu)
		g.credit = was
	})
	g.objBump(objBallK, 1)
}

// objBallPrompt: "[E] Empujar la bola" under the waiting ball for every player who can push it.
func (g *Game) objBallPrompt(dst *ebiten.Image, b *vaBall) {
	if !b.wait || g.mode != ModePlay || g.pause.open {
		return
	}
	run := g.vaActive()
	y := math.Round(g.wy(b.y) + b.r + 8)
	for _, pl := range g.players() {
		if !g.objBallCanPush(run, pl) {
			continue
		}
		txt := "[" + actionHintFor(actInteract, g.playerIndex(pl)) + "] " + tr("Empujar la bola")
		g.drawTextC(dst, txt, clampUseTextX(g.wx(b.x), g.textW(txt, 1)), y, rgb(0xffa040), 1)
		y += 14
	}
}
