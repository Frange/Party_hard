package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// METAL DETECTOR (idea 315 of the user): in SOME parties of the casino and the ice hockey rink a doorway between two
// rooms has a row of walk-through metal detector arches (pixel art drawn here, no props). The guests walk through it
// without a sound; a PLAYER (either of the two with 2 players) always carries his knife, so crossing it MAY set the
// alarm off (mdBeepP, its own dice: not every crossing beeps): a short beep and the lights of the arches blink red.
// The answer goes up step by step (2026-11-12, owner: "no debe pitar cada vez ni atraer cada vez más guardias"):
//   1. the first alarm sends ONE security guard to look at the door (gdInvestigate, no chase, no handcuffs mark);
//      with no guard free, the nearest officer on scene comes to look instead;
//   2. only if it goes on (another alarm within mdFollowT s of the last one) the police are called to the place,
//      as a guard would call them (raisePolice, never "informed": no handcuffs), once per party;
//   3. after that the arches only blink and beep: nobody else is sent.
// After an alarm the arches stay quiet for mdCooldown s: no alarm in a loop.
//
// It is NOT a party event (the mean of events per party does not go up): it is an element of the level, rolled with its
// OWN dice (mdDice, never g.rng) the first frame the level is played (mdActive), one party in 2.5 of those venues.
// Nothing solid is added: the arches are drawn in the gap of the door, so the walking map does not change.
//
// Debug: -metaldet on (forces the arches where they fit) or -metaldet trip (also walks the player through at 0.5 s,
// for captures). The progress is frozen like with every debug flag.
// ---------------------------------------------------------------------------

const (
	mdChance   = 0.4
	mdCooldown = 25.0 // seconds of silence after an alarm
	mdAlarmT   = 4.0  // seconds the arches blink red
	mdFollowT  = 75.0 // a second alarm within this many seconds of the last one: the police are called
	mdArchH    = 34.0 // height of an arch (world px)
	mdArchW    = 40.0 // width of one arch: a door gets as many as fit
	mdBand     = 26.0 // the crossing box reaches this far on each side of the door
	mdGuardR   = 560.0
	mdMinW     = 56.0
	mdMaxW     = 130.0

	// BANCO (user 2026-11-18: "todos los detectores tienen que pitar cuando pasen J1 y J2, y los guardias o polis se
	// enterarán"): every crossing of every arch beeps, whatever the player carries; only a short beep cooldown per player
	// and per gate (no loop), and the alert (a guard AND an officer come to look) has its own cooldown per player.
	mdBankBeepCool  = 2.5
	mdBankAlertCool = 6.0
	mdBankCallAt    = 3 // the police are called (never the cuffs) from the 3rd alert on, within mdFollowT
)

// mdVenues: the parties where the arches may come (by Def.Icon). v1.4.0: the club and the cinema were retired
// (campaign_retired.go); the arches went to the ice hockey rink, the indoor venue whose doorway fits them every time.
var mdVenues = map[string]bool{"casino": true, "hockey": true, "neon": true}

var (
	mdRng     *rand.Rand
	mdSeed    int64 // tests: non-zero = deterministic dice
	mdOff     bool  // tests: never
	mdForce   bool  // tests: for sure where they fit
	mdInTests bool  // tests: roll the real dice under `go test`
	mdBeepP   = 0.6 // chance that a crossing out of the cooldown beeps (tests set 1)
	mdFlag    = flag.String("metaldet", "", "debug: metal detector in the level given: on | trip (walks the player through)")
)

var (
	mdGuardLines = pevTexts("¡Alto! ¿Qué llevas ahí?", "¡Eh, tú! ¡Eso ha pitado!", "¡Control! ¡Quieto ahí!")
	mdCopLines   = pevTexts("¿Quién ha hecho pitar eso?")
	mdSayLine    = pevTexts("¡Ha pitado el detector de metales!")
)

func mdDice() *rand.Rand {
	if mdRng == nil {
		sd := mdSeed
		if sd == 0 {
			sd = time.Now().UnixNano() ^ 0x3e7a1d
		}
		mdRng = rand.New(rand.NewSource(sd))
	}
	return mdRng
}

func mdDebug() bool { return mdFlag != nil && *mdFlag != "" }

// mdFits: a venue of the detector with the usual scale.
func mdFits(d *LevelDef) bool {
	return d != nil && d.Title != "" && mdVenues[d.Icon] && (d.CharScale == 0 || d.CharScale == 1)
}

// mdRun: the arches of the level being played.
// mdSideKey: a player and the door he is crossing.
type mdSideKey struct {
	p *Player
	i int
}

type mdRun struct {
	lvl        *Level
	door       Rect   // the gap of the door
	extra      []Rect // more doors with arches (the bank has three: the main door, the security room, the vault)
	n          int    // arches side by side
	coolUntil  float64
	alarmUntil float64
	greenUntil float64
	side       map[mdSideKey]float64 // the side of the door each player was on while in the box (0 = out of it)
	chaser     *Guard
	cop        *Cop
	target     *Player
	markUntil  float64
	trips      int
	staged     int
	step       int                   // alarms answered: 1 = a guard went to look, 2 = the police were called
	lastAlarm  float64               // game time of the last alarm
	called     bool                  // the police were called by the arches in this party (only once)
	bCool      map[mdBeepKey]float64 // the bank: no second beep of a gate for a player before this time
	aCool      map[*Player]float64   // the bank: no second alert for a player before this time
}

// mdBeepKey: a player and the gate he crossed (the bank's arches beep for every player at every gate).
type mdBeepKey struct {
	p    *Player
	door Rect
}

var (
	md       *mdRun
	mdNoneAt *Level // the last level looked at that has no arches
)

// mdActive: the arches of the level being played (nil = none). Decided once per level with the own dice.
func (g *Game) mdActive() *mdRun {
	if g.lvl == nil || g.lvl == mdNoneAt {
		return nil
	}
	if md != nil && md.lvl == g.lvl {
		return md
	}
	md = nil
	roll := mdDice().Float64()
	ok := !mdOff && mdFits(g.lvl.Def) && !g.stealth && g.levelIdx != specialJurassic
	if ok && bankLevel(g.lvl.Def) && g.dc == nil && !g.fromEditor { // BANCO: its arches are part of the building, always
		md = &mdRun{lvl: g.lvl, door: bankGate(bankEntrance, bankFrontY, 12), side: map[mdSideKey]float64{}}
		md.extra = []Rect{bankGate(bankDoorB, bankDivY, 10), bankGate(bankDoorC, bankDivY, 10), bankInnerGate()}
		md.n = mdArches(md.door.W)
		return md
	}
	if ok && !mdDebug() {
		switch {
		case g.dc != nil:
			ok = false
		case mdForce:
		case testing.Testing() && !mdInTests:
			ok = false
		default:
			ok = roll < mdChance
		}
	}
	if ok {
		if dr, found := g.lvl.mdFindDoor(mdDice()); found {
			md = &mdRun{lvl: g.lvl, door: dr, n: mdArches(dr.W), side: map[mdSideKey]float64{}}
			if mdDebug() && !testing.Testing() {
				fmt.Printf("metaldet: door %.0f,%.0f %.0fx%.0f\n", dr.X, dr.Y, dr.W, dr.H)
			}
			return md
		}
	}
	mdNoneAt = g.lvl
	return nil
}

func mdArches(w float64) int { return int(math.Max(1, math.Floor(w/mdArchW))) }

// mdBox: where a crossing is watched (the gap and a strip on each side).
func (r *mdRun) box() Rect {
	if mdVert(r.door) { // a door of a vertical wall (the inner door of the bank's vault): the strips left and right
		return Rect{r.door.X - mdBand, r.door.Y - 2, r.door.W + 2*mdBand, r.door.H + 4}
	}
	return Rect{r.door.X - 2, r.door.Y - mdBand, r.door.W + 4, r.door.H + 2*mdBand}
}

// mdVert: the gap is in a vertical wall (taller than wide): it is crossed left-right.
func mdVert(dr Rect) bool { return dr.H > dr.W }

// mdArchRect: what the arches cover when drawn (world).
func mdArchRect(dr Rect) Rect {
	b := dr.Y + dr.H
	return Rect{dr.X, b - mdArchH - 2, dr.W, mdArchH + 4}
}

// mdFindDoor: a doorway of a horizontal wall, between two reachable floors, away from the start, the dance floor,
// the performers and the VIP zone, with nothing drawn on it. false if none.
func (l *Level) mdFindDoor(r *rand.Rand) (Rect, bool) {
	d := l.Def
	if l.cw == 0 {
		return Rect{}, false
	}
	reach := l.reachFrom(l.NearestFree(d.Start))
	var cands []Rect
	for _, dr := range d.Doors {
		gap := dr.R
		if !dr.Horiz || gap.W < mdMinW || gap.W > mdMaxW {
			continue
		}
		if l.mdDoorOK(gap, reach) {
			cands = append(cands, gap)
		}
	}
	if len(cands) == 0 {
		return Rect{}, false
	}
	return cands[r.Intn(len(cands))], true
}

func (l *Level) mdDoorOK(gap Rect, reach []bool) bool {
	d := l.Def
	cx := gap.X + gap.W/2
	if dist(Vec{cx, gap.Y + gap.H/2}, d.Start) < 140 {
		return false
	}
	open := func(q Vec) bool {
		return l.Free(q) && !l.SolidP(q.X, q.Y) && !l.badGround(q) && !l.InPool(q) && reach[l.navIdx(q)]
	}
	// the middle of the door is open on both sides (the edges may have a prop nearby)
	if !open(Vec{cx, gap.Y - mdBand + 6}) || !open(Vec{cx, gap.Y + gap.H + mdBand - 6}) {
		return false
	}
	box := Rect{gap.X - 2, gap.Y - mdBand, gap.W + 4, gap.H + 2*mdBand}
	near := Rect{gap.X, gap.Y - 10, gap.W, gap.H + 20} // nothing stands in the gap itself
	arch := mdArchRect(gap)
	for _, o := range l.Props {
		if o.gone {
			continue
		}
		if pbOverlap(o.Foot.Grow(1), near) || !overlayKinds[o.Name] && pbOverlap(o.base().Grow(1), arch) {
			return false
		}
	}
	for _, pf := range d.Performers {
		if box.Grow(10).Has(pf.Pos.X, pf.Pos.Y) {
			return false
		}
	}
	for _, dz := range d.Dance {
		if dz.Grow(12).Hits(box) {
			return false
		}
	}
	if z := l.vip; z != nil {
		for _, rc := range []Rect{z.in, z.trig, z.gate} {
			if rc.Grow(20).Hits(box) {
				return false
			}
		}
	}
	return true
}

// ---- play ----------------------------------------------------------------------------------------

// updateMetalDet: the crossings, the alarm and the end of the warning (game.go, right after the roadworks).
func (g *Game) updateMetalDet(dt float64) {
	if g.mode != ModePlay {
		return
	}
	run := g.mdActive()
	if run == nil {
		return
	}
	g.mdStage(run)
	main := run.door
	for gi, dr := range append([]Rect{main}, run.extra...) {
		run.door = dr // the gate being looked at (mdTrip answers at this door)
		box := run.box()
		mid := run.door.Y + run.door.H/2
		vert := mdVert(run.door)
		if vert {
			mid = run.door.X + run.door.W/2
		}
		for _, p := range g.players() {
			key := mdSideKey{p, gi}
			if p == nil || p.dead || p.jail.held || p.hidden || !box.Has(p.pos.X, p.pos.Y) {
				delete(run.side, key)
				continue
			}
			s := 1.0
			if !vert && p.pos.Y < mid || vert && p.pos.X < mid {
				s = -1
			}
			prev := run.side[key]
			run.side[key] = s
			if prev != 0 && prev != s {
				g.mdTrip(run, p)
			}
		}
		// a guest in the gap: the arches only blink green (they carry nothing)
		for _, gu := range g.guests {
			if !gu.out() && run.door.Has(gu.pos.X, gu.pos.Y) {
				run.greenUntil = g.time + 0.35
				break
			}
		}
	}
	run.door = main
	// the guard sent to look is done once he got there (or something else took him)
	if gd := run.chaser; gd != nil && (gd.dead || gd.state != gdInvestigate) {
		run.chaser = nil
	}
	if run.target != nil && (run.target.dead || run.target.jail.held) {
		run.markUntil = g.time
	}
}

// mdTrip: a player walked through the arches. Out of the cooldown it MAY beep (mdBeepP); each alarm answers one step
// more: a guard comes to look, then (if it goes on) the police are called, then nothing else.
func (g *Game) mdTrip(run *mdRun, p *Player) {
	if bankLevel(g.lvl.Def) {
		g.mdTripBank(run, p)
		return
	}
	if g.time < run.coolUntil {
		return
	}
	r := mdDice()
	if r.Float64() >= mdBeepP {
		run.coolUntil = g.time + 3 // a quiet crossing: the next one a little later
		return
	}
	run.trips++
	run.coolUntil, run.alarmUntil = g.time+mdCooldown, g.time+mdAlarmT
	run.target = p
	g.mdSfx()
	if g.snd != nil && g.snd.sfx != nil {
		g.snd.Play("metaldet")
	}
	g.say(mdSayLine[0])
	goesOn := run.step > 0 && g.time-run.lastAlarm <= mdFollowT
	run.lastAlarm = g.time
	switch {
	case run.called:
		return // the police already came for the arches once: they only blink now
	case goesOn && run.step >= 1:
		run.step = 2
		run.called = true
		if !g.dbg.noPolice {
			g.raisePolice(run.door.Center(), false) // like a guard on the phone: the place, never the handcuffs
		}
		return
	}
	run.step = 1
	if gd := run.chaser; gd != nil && !gd.dead && gd.state == gdInvestigate {
		return // the guard sent before is still on his way: nobody else
	}
	run.chaser, run.cop = nil, nil
	if gd := g.mdNearestGuard(p.pos); gd != nil {
		gd.state = gdInvestigate
		gd.path = g.lvl.Path(gd.pos, g.lvl.NearestFree(run.door.Center()))
		gd.icon, gd.iconT = pevPick(r, mdGuardLines), 2
		run.chaser = gd
		return
	}
	if c := g.mdNearestCop(p.pos); c != nil {
		c.state, c.timer = cSearch, 4
		c.path = g.lvl.Path(c.pos, run.door.Center())
		c.icon, c.iconT = mdCopLines[0], 2
		run.cop = c
	}
}

// mdTripBank: in the bank EVERY crossing of an arch beeps and blinks all the arches (no dice, no 25 s silence, nothing
// to do with what the player carries; J1 and J2 each have their own short cooldown per gate). The security is told:
// the nearest guard goes to look at the gate and so does the nearest officer on scene (investigation, no chase, no
// cuffs, no star). If it goes on (the 3rd alert within mdFollowT s) the police are called once, like a guard on the
// phone. Stars and the rest of the suspicion rules are untouched.
func (g *Game) mdTripBank(run *mdRun, p *Player) {
	if run.bCool == nil {
		run.bCool, run.aCool = map[mdBeepKey]float64{}, map[*Player]float64{}
	}
	key := mdBeepKey{p, run.door}
	if g.time < run.bCool[key] {
		return
	}
	run.bCool[key] = g.time + mdBankBeepCool
	run.trips++
	run.alarmUntil = g.time + mdAlarmT
	run.target = p
	g.mdSfx()
	if g.snd != nil && g.snd.sfx != nil {
		g.snd.Play("metaldet")
	}
	if g.time < run.aCool[p] {
		return // beeped again: the alert of this player is still on
	}
	run.aCool[p] = g.time + mdBankAlertCool
	g.say(mdSayLine[0])
	r := mdDice()
	goesOn := run.step > 0 && g.time-run.lastAlarm <= mdFollowT
	run.lastAlarm = g.time
	if run.step == 0 {
		run.step = 1
	}
	if goesOn && !run.called && run.step >= 1 && run.trips >= mdBankCallAt {
		run.step, run.called = 2, true
		if !g.dbg.noPolice {
			g.raisePolice(run.door.Center(), false)
		}
	}
	at := g.lvl.NearestFree(run.door.Center())
	if gd := g.mdNearestGuard(p.pos); gd != nil {
		gd.state = gdInvestigate
		gd.path = g.lvl.Path(gd.pos, at)
		gd.icon, gd.iconT = pevPick(r, mdGuardLines), 2
		run.chaser = gd
	}
	if c := g.mdNearestCop(p.pos); c != nil {
		c.state, c.timer = cSearch, 4
		c.path = g.lvl.Path(c.pos, run.door.Center())
		c.icon, c.iconT = mdCopLines[0], 2
		run.cop = c
	}
}

// mdNearestGuard: the nearest guard who can come (not VIP staff, not asleep, not already chasing).
func (g *Game) mdNearestGuard(at Vec) *Guard {
	var best *Guard
	bd := mdGuardR
	for _, gd := range g.guards {
		if gd.dead || gd.vip != 0 || gd.smogT > 0 || g.guardAsleep(gd) || len(gd.route) == 0 {
			continue
		}
		switch gd.state {
		case gdPatrol, gdWait, gdReturn, gdSearch, gdInvestigate:
		default:
			continue
		}
		if d := dist(gd.pos, at); d < bd {
			best, bd = gd, d
		}
	}
	return best
}

// mdNearestCop: the nearest officer on scene who is free to come and look.
func (g *Game) mdNearestCop(at Vec) *Cop {
	var best *Cop
	bd := 1e18
	for _, c := range g.cops {
		if c.medic || c.smogT > 0 || c.climb > 0 || c.state != cSweep && c.state != cSearch && c.state != cReturn {
			continue
		}
		if d := dist(c.pos, at); d < bd {
			best, bd = c, d
		}
	}
	return best
}

// mdFocus: the guard the alarm sent goes after the player who crossed, not the nearest one (2 players).
func (g *Game) mdFocus(gd *Guard) func() {
	if run := md; run != nil && run.lvl == g.lvl && run.chaser == gd && g.is2P() {
		if p := run.target; p != nil && !p.dead && !p.jail.held {
			old := g.p
			g.p = p
			return func() { g.p = old }
		}
	}
	return g.focus(gd.pos)
}

// mdMarked: the player wears the cuffs mark of the detector now.
func (g *Game) mdMarked(p *Player) bool {
	run := md
	return run != nil && run.lvl == g.lvl && run.target == p && g.time < run.markUntil
}

// mdSfx adds the beep of the arches the first time it is needed.
func (g *Game) mdSfx() {
	if g.snd == nil || g.snd.sfx == nil || g.snd.sfx["metaldet"] != nil {
		return
	}
	g.snd.sfx["metaldet"] = mix(tone(1480, 0.09, 0.4, 9, 1), shift(tone(1480, 0.09, 0.4, 9, 1), 0.15), shift(tone(1480, 0.14, 0.4, 7, 1), 0.30))
}

// mdStage: -metaldet trip walks the player through the arches at 0.5 s (captures).
func (g *Game) mdStage(run *mdRun) {
	if mdFlag == nil || *mdFlag != "trip" || g.p == nil || run.staged >= 2 {
		return
	}
	c := run.door.Center()
	switch {
	case run.staged == 0 && g.time >= 0.5:
		g.p.pos, run.staged = Vec{c.X, run.door.Y - mdBand + 6}, 1
	case run.staged == 1 && g.time >= 0.6:
		g.p.pos, run.staged = Vec{c.X, run.door.Y + run.door.H + 10}, 2
	}
}

// ---- drawing ---------------------------------------------------------------------------------------

// mdItems: the arches, sorted with the people by the foot of the door (draw.go).
func (g *Game) mdItems(dst *ebiten.Image, items []drawItem) []drawItem {
	run := g.mdActive()
	if run == nil {
		return items
	}
	items = append(items, drawItem{run.door.Y + run.door.H, func() { g.mdDraw(dst, run) }})
	for _, dr := range run.extra { // the other gates (the bank): the same arches, each sorted by its own door
		r2 := *run
		r2.door, r2.n, r2.extra = dr, mdArches(dr.W), nil
		if mdVert(dr) { // the inner door of the vault: the arch seen from the side, along the wall
			r2.n = mdArches(dr.H)
			items = append(items, drawItem{dr.Y + dr.H, func() { g.mdDrawSide(dst, &r2) }})
			continue
		}
		items = append(items, drawItem{dr.Y + dr.H, func() { g.mdDraw(dst, &r2) }})
	}
	return items
}

func (g *Game) mdDraw(dst *ebiten.Image, run *mdRun) {
	k := func(v float64) float64 { return math.Round(v * wk) }
	dr := run.door
	alarm := g.time < run.alarmUntil
	blink := alarm && int(g.time*6)%2 == 0
	base := dr.Y + dr.H
	if alarm { // the red glow on the floor
		filledEllipse(dst, g.wx(dr.X+dr.W/2), g.wy(base+2), k(dr.W/2+10), k(9), rgba(0xff2020, 70))
	}
	aw := math.Floor(dr.W / float64(run.n))
	x0 := dr.X + math.Floor((dr.W-aw*float64(run.n))/2)
	frame, frameL, frameD, panel := rgb(0x9aa2ae), rgb(0xd4dae2), rgb(0x4a505c), rgb(0x2a2e38)
	for i := 0; i < run.n; i++ {
		ax := x0 + float64(i)*aw + 1
		w := aw - 2
		for _, px := range []float64{ax, ax + w - 5} {
			X, Y := g.wx(px), g.wy(base-mdArchH)
			fillRect(dst, X, Y, k(5), k(mdArchH), frame)
			fillRect(dst, X, Y, k(1), k(mdArchH), frameL)
			fillRect(dst, X+k(4), Y, k(1), k(mdArchH), frameD)
			fillRect(dst, X+k(1), Y+k(8), k(3), k(18), panel)
			// the LED strip of the post
			for j := 0.0; j < 4; j++ {
				col := rgb(0x2e6e3a)
				if blink {
					col = rgb(0xff3030)
				} else if alarm {
					col = rgb(0x7a1a1a)
				}
				fillRect(dst, X+k(2), Y+k(10+j*4), k(1), k(2), col)
			}
			fillRect(dst, X-k(1), g.wy(base-1), k(7), k(2), frameD) // the foot
		}
		// the top bar with its light
		X, Y := g.wx(ax), g.wy(base-mdArchH-5)
		fillRect(dst, X, Y, k(w), k(6), frame)
		fillRect(dst, X, Y, k(w), k(1), frameL)
		fillRect(dst, X, Y+k(5), k(w), k(1), frameD)
		fillRect(dst, X+k(4), Y+k(2), k(w-8), k(2), panel)
		lc := rgb(0x2a8a3a)
		switch {
		case blink:
			lc = rgb(0xff2a2a)
		case alarm:
			lc = rgb(0x8a1a1a)
		case g.time < run.greenUntil:
			lc = rgb(0x6cff7a)
		}
		fillRect(dst, X+k(w/2-3), Y+k(2), k(6), k(2), lc)
	}
}

// mdDrawSide: the arches of a door in a vertical wall (the inner door of the bank's vault), seen from the side: the
// two posts stand at both ends of the gap and the top bar joins them along the wall, with the same lights.
func (g *Game) mdDrawSide(dst *ebiten.Image, run *mdRun) {
	k := func(v float64) float64 { return math.Round(v * wk) }
	dr := run.door
	alarm := g.time < run.alarmUntil
	blink := alarm && int(g.time*6)%2 == 0
	cx := math.Round(dr.X + dr.W/2)
	if alarm {
		filledEllipse(dst, g.wx(cx), g.wy(dr.Y+dr.H/2), k(12), k(dr.H/2+6), rgba(0xff2020, 70))
	}
	ah := math.Floor(dr.H / float64(run.n))
	frame, frameL, frameD, panel := rgb(0x9aa2ae), rgb(0xd4dae2), rgb(0x4a505c), rgb(0x2a2e38)
	led := rgb(0x2e6e3a)
	if blink {
		led = rgb(0xff3030)
	} else if alarm {
		led = rgb(0x7a1a1a)
	}
	for i := 0; i < run.n; i++ {
		y0 := dr.Y + float64(i)*ah + 1
		y1 := y0 + ah - 2
		// the top bar, along the wall, at the height of the arch
		X, Y := g.wx(cx-3), g.wy(y0-mdArchH)
		fillRect(dst, X, Y, k(6), k(y1-y0), frame)
		fillRect(dst, X, Y, k(1), k(y1-y0), frameL)
		fillRect(dst, X+k(5), Y, k(1), k(y1-y0), frameD)
		fillRect(dst, X+k(2), Y+k(4), k(2), k(y1-y0-8), panel)
		lc := rgb(0x2a8a3a)
		switch {
		case blink:
			lc = rgb(0xff2a2a)
		case alarm:
			lc = rgb(0x8a1a1a)
		case g.time < run.greenUntil:
			lc = rgb(0x6cff7a)
		}
		fillRect(dst, X+k(2), Y+k((y1-y0)/2-3), k(2), k(6), lc)
		// the two posts, from the floor up to the bar
		for _, py := range []float64{y0, y1} {
			X, Y := g.wx(cx-2), g.wy(py-mdArchH)
			fillRect(dst, X, Y, k(5), k(mdArchH), frame)
			fillRect(dst, X, Y, k(1), k(mdArchH), frameL)
			fillRect(dst, X+k(4), Y, k(1), k(mdArchH), frameD)
			fillRect(dst, X+k(1), Y+k(8), k(3), k(18), panel)
			for j := 0.0; j < 4; j++ {
				fillRect(dst, X+k(2), Y+k(10+j*4), k(1), k(2), led)
			}
			fillRect(dst, X-k(1), g.wy(py-1), k(7), k(2), frameD) // the foot
		}
	}
}

// mdDrawMarks: the cuffs over the player the detector marked, while the warning lasts (draw.go, with the suspects').
func (g *Game) mdDrawMarks(dst *ebiten.Image) {
	if g.mode != ModePlay {
		return
	}
	for _, p := range g.players() {
		if g.mdMarked(p) && !p.hidden && !p.dead && !g.isSuspectP(p) {
			g.drawCuffs(dst, p.pos)
		}
	}
}
