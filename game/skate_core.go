package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

// ---------------------------------------------------------------------------
// ROBAR EL SKATE / EL PATINETE A LOS NIÑOS Y MONTARLO (v1.9.2x).
//
// The three kids on wheels (kids.go) carry a skateboard (MuppetNotFound) or a kick scooter (the other two). When one
// is killed, or stunned (a ram of the board, a cake...), the vehicle falls to the floor where he was (skItem). The
// player takes it with the interact key (E) and rides it. THE RULES (all constants below, tune here):
//
//   - SPEED. Walking 46, sprinting 74 (stamina), police chase 78, a kid on wheels 115 (guestRunSpeed x kidSpeedK). Riding
//     ramps from walking pace to skateBaseSpeed = 92 in ~0.4 s (faster than a sprint, clearly slower than a kid), no
//     stamina. A trick in the air or a grind gives x skateTrickK = 1.12 (103 at the very most, still < 115). A turn
//     (the direction changes) costs skateTurnKeep of the speed: the turn is "wider" (you lose pace). The other
//     multipliers (slow ground, water, carrying) still apply.
//   - ATTACK ON THE BOARD (v1.9.205, replaces the 1.9.204 "step off and stab"). The attack key SWINGS the board WITHOUT getting
//     off: a normal stab() (kills like the knife, same short reach and cooldown) while he keeps riding and moving. To get
//     off on purpose: the DANCE key (F / "/"), the board stays at his feet (take it again with E). Getting hit hard (a knock, a stun, jail, death) drops
//     you off too; so does running into furniture or a wall at speed (skateCrashV): "¡PATAPLUM!", knocked down 1.2 s.
//   - THE RAM. At skateRamV or more, touching a guest stuns him (vipStun stars, skateStunT s) and shoves him. He is not
//     killed, he is not a crime: no witness(), no heat, no stars of the police, no kill statistic. A stunned guest is
//     a live guest (the goal counters and the guest cap are untouched: nobody is added or removed). A stunned kid
//     drops his board. Each guest can be rammed again after skateHitCD.
//   - TRICKS (v1.9.205, skate_tricks.go): "more curiosity than score". E on the ground = ollie (next to a bench, a rail or a
//     curb = a grind of the cycle grind / 50-50 / boardslide / tail slide / nosegrind); RUN + E on the ground = manual
//     (moving) or nose manual (standing). The list of the tricks of the air and of the ground (v1.9.210: more of them, in
//     turn, never the same twice in a row) is in skate_tricks.go. Every trick gives few points
//     (5-20) x a combo of at most x3, and a rider can earn skateTrickCap = 100 points of tricks per party (per rider):
//     the name of the trick still shows after it, with no points. No trophy: nothing is saved.
//   - POLICE (skate_police.go). While a player is on a board, the officers who CHASE him ride electric scooters:
//     skatePoliceSped = 98 (v1.9.205: 1.065 x the board, the same proportion as on foot, 78 vs 74: in a straight line the
//     police scooter catches the rider, a trick (x1.05 = 96.6) or a turn does not outrun it for long).
//   - DEBUG. dbg.skateAlways: every player starts the level already riding (1: skateboard, 2: scooter).
//   - A dropped board disappears after skateItemTTL s (blinking the last seconds) and with the level.
//   - NOTHING is saved: no progress key, no statistic.
// ---------------------------------------------------------------------------

const (
	skateBaseSpeed  = 92.0  // riding pace (px/s before paceK)
	skateMinSpeed   = 46.0  // the walking pace, where a start or a stop begins from
	skateAccel      = 120.0 // px/s per second
	skateBrake      = 260.0
	skateTrickK     = 1.05 // x speed in the air and on a grind (96.6 < 98 of the police scooter, < 115 of the kids)
	skateTurnKeep   = 0.82 // x speed when the direction changes (the wide turn)
	skateCrashV     = 70.0 // at this pace a wall or a piece of furniture knocks you off
	skateRamV       = 68.0 // at this pace the touch stuns a guest
	skateRamR       = 12.0 // reach of the ram
	skateStunT      = 2.8  // seconds a rammed guest sees stars
	skateHitCD      = 4.0  // seconds before the same guest can be rammed again
	skateKnockT     = 1.2  // seconds on the floor after a crash
	skatePickR      = 20.0 // reach to pick a board up
	skateItemTTL    = 75.0 // seconds a dropped board lasts
	skateOllieP     = 5    // points of the base tricks (the rest: skate_tricks.go)
	skateSpinP      = 10
	skateGrindP     = 12
	skateRamP       = 10
	skateComboT     = 3.5 // seconds to chain the next trick
	skateComboMax   = 3   // the multiplier stops here
	skateTrickCap   = 100 // most points the tricks of one rider can give in one party
	skateAirT       = 0.55
	skateSpinT      = 0.4
	skateGrindT     = 0.75
	skatePoliceSped = 98.0 // 1.065 x the board (92), like the chase on foot 78 vs the sprint 74 (1.05)
)

type skItem struct {
	pos  Vec
	kind int // Ride: 1 scooter, 2 skateboard
	col  color.RGBA
	ttl  float64
}

type skRider struct {
	on      bool
	forced  bool // the DEBUG row already put him on the board in this level
	kind    int
	col     color.RGBA
	v       float64
	last    Vec
	lastDir Dir
	airT    float64 // seconds left in the air (0 = on the ground)
	airE    float64 // seconds since the take-off
	airDur  float64 // total length of this jump (each trick adds a bit)
	airN    int     // tricks done in this jump (after the ollie)
	spinT   float64
	spinDir Dir
	spinK   float64 // turns of the spin (1, 1.5, 2)
	spinDur float64
	trick   int     // the trick being drawn now (skate_tricks.go)
	trickT  float64 // seconds left of its animation
	trickD  float64 // its length
	manualT float64
	manualK int // stManual / stNoseManual
	grindT  float64
	grindK  int     // which grind
	grindN  int     // grinds done (the cycle)
	rot     skRot   // the next trick of each list (skate_tricks.go)
	hitT    float64 // the swing of the board (the blow)
	hitDir  Dir
	hintT   float64 // seconds the controls hint shows
	comboN  int
	comboT  float64
	msg     string
	msgT    float64
	tricks  int // tricks done in this level
	pts     int // points the tricks gave in this level
	rams    int
	crashes int
	sparkT  float64
}

type skStolenState struct {
	lvl   *Level
	lastT float64
	items []*skItem
	r     [2]skRider
	hitAt map[*Guest]float64
	freed map[*Guest]bool // kids who already dropped their board
}

// skateRider: the riding state of a player (nil only for a nil player).
func (g *Game) skateRider(p *Player) *skRider {
	if p == nil {
		return nil
	}
	i := 0
	if p.idx == 1 {
		i = 1
	}
	return &g.skate.r[i]
}

// skateOn: is this player on a board.
func (g *Game) skateOn(p *Player) bool {
	r := g.skateRider(p)
	return r != nil && r.on
}

// skateAnyOn: is any player on a board (the police ride then).
func (g *Game) skateAnyOn() bool {
	for _, pl := range g.players() {
		if g.skateOn(pl) {
			return true
		}
	}
	return false
}

func (g *Game) skateSay(r *skRider, txt string) {
	r.msg, r.msgT = txt, 1.3
}

// skateMount puts the player on a board.
func (g *Game) skateMount(p *Player, kind int, col color.RGBA) {
	r := g.skateRider(p)
	if kind != 1 {
		kind = 2
	}
	if col.A == 0 {
		col = hx(0x3a8ae0)
	}
	*r = skRider{on: true, forced: r.forced, kind: kind, col: col, v: skateMinSpeed, last: p.pos, lastDir: p.dir,
		tricks: r.tricks, pts: r.pts, rams: r.rams, crashes: r.crashes, grindN: r.grindN, rot: r.rot, hintT: skateHintT}
}

// skateDrop: the board stays on the floor.
func (g *Game) skateDropAt(pos Vec, kind int, col color.RGBA) {
	if g.lvl != nil && g.lvl.SolidP(pos.X, pos.Y) {
		for _, d := range []Vec{{0, 10}, {0, -10}, {10, 0}, {-10, 0}, {14, 14}, {-14, 14}} {
			if !g.lvl.SolidP(pos.X+d.X, pos.Y+d.Y) {
				pos = Vec{pos.X + d.X, pos.Y + d.Y}
				break
			}
		}
	}
	g.skate.items = append(g.skate.items, &skItem{pos: pos, kind: kind, col: col, ttl: skateItemTTL})
}

// skateDismount: off the board, which stays where he stood.
func (g *Game) skateDismount(p *Player) {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return
	}
	g.skateDropAt(p.pos, r.kind, r.col)
	*r = skRider{tricks: r.tricks, pts: r.pts, rams: r.rams, crashes: r.crashes, forced: r.forced, grindN: r.grindN, rot: r.rot, last: p.pos}
}

// skateDismountKey: the DANCE key on a board gets you off it (v1.9.205). True when he was riding (the key is used up).
func (g *Game) skateDismountKey(p *Player) bool {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return false
	}
	if r.airT <= 0 && r.grindT <= 0 {
		g.skateDismount(p)
		g.say("Te bajas del patinete")
	}
	return true
}

// skateCrash: a fall (furniture, a wall at speed).
func (g *Game) skateCrash(p *Player) {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return
	}
	g.skateDismount(p)
	r.crashes++
	p.knockT = math.Max(p.knockT, skateKnockT)
	p.moving = false
	g.skateSay(r, "¡PATAPLUM!")
	g.snd.Play("thud")
}

// skateMul: the speed of the rider over the walking one (46): the hook of updatePlayer. It ramps the pace up.
func (g *Game) skateMul(p *Player, dt float64) float64 {
	r := g.skateRider(p)
	if r == nil || !r.on {
		return 1
	}
	if !p.moving {
		r.v = math.Max(skateMinSpeed, r.v-skateBrake*dt)
		return r.v / skateMinSpeed
	}
	target := skateBaseSpeed
	if r.airT > 0 || r.grindT > 0 {
		target *= skateTrickK
	}
	if r.v < target {
		r.v = math.Min(target, r.v+skateAccel*dt)
	} else {
		r.v = math.Max(target, r.v-150*dt)
	}
	return r.v / skateMinSpeed
}

// skateInteract: the E key. On foot next to a board: take it. On a board: a trick. It returns true when it used the key.
func (g *Game) skateInteract(p *Player) bool {
	r := g.skateRider(p)
	if r == nil {
		return false
	}
	if r.on {
		g.skateTrick(p, r)
		return true
	}
	if p.dead || p.hidden || p.carrying != nil || p.knockT > 0 || p.stunT > 0 || p.jail.held {
		return false
	}
	best, bd := -1, skatePickR
	for i, it := range g.skate.items {
		if d := dist(p.pos, it.pos); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return false
	}
	it := g.skate.items[best]
	g.skate.items = append(g.skate.items[:best], g.skate.items[best+1:]...)
	g.skateMount(p, it.kind, it.col)
	name := "¡Skate robado!"
	if it.kind == 1 {
		name = "¡Patinete robado!"
	}
	g.say(name)
	return true
}

// skateAttack: the attack key on a board SWINGS it without getting off (v1.9.205): the blow is the normal stab() (same short
// reach, same lethality and cooldown as the knife) and he keeps riding and moving. A ram (riding into a guest) still only
// stuns. True when he was on a board (the caller must not stab a second time).
func (g *Game) skateAttack(p *Player) bool {
	if !g.skateOn(p) {
		return false
	}
	r := g.skateRider(p)
	before := p.cooldown
	g.withPlayer(p, g.stab)
	if before <= 0 && p.cooldown > 0 { // the blow went off: the swing of the board
		r.hitT, r.hitDir = skateHitT, p.dir
		g.snd.Play("thud")
	}
	return true
}

// skateGrindable: a bench or a rail within reach.
func (g *Game) skateGrindable(p *Player) bool {
	if g.lvl == nil {
		return false
	}
	for _, pr := range g.lvl.Props {
		if pr == nil || pr.gone {
			continue
		}
		n := strings.ToLower(pr.Name)
		if !strings.Contains(n, "bench") && !strings.Contains(n, "rail") && !strings.Contains(n, "curb") {
			continue
		}
		if pr.Foot.Grow(14).Has(p.pos.X, p.pos.Y) {
			return true
		}
	}
	return false
}

// skateTrickDo records a trick: the combo, the points (capped per party) and the message.
func (g *Game) skateTrickDo(p *Player, r *skRider, name string, base int) {
	if r.comboT > 0 {
		r.comboN++
	} else {
		r.comboN = 1
	}
	r.comboT = skateComboT
	mul := int(math.Min(float64(r.comboN), skateComboMax))
	pts := base * mul
	if room := skateTrickCap - r.pts; pts > room {
		pts = room
	}
	if pts < 0 {
		pts = 0
	}
	g.points += pts
	r.pts += pts
	r.tricks++
	txt := tr(name)
	if mul > 1 {
		txt += fmt.Sprintf(" x%d", mul)
	}
	if pts > 0 {
		txt += fmt.Sprintf(" +%d", pts)
	}
	r.msg, r.msgT = txt, 1.3
}

// skateTrick: the E key while riding (the rules: skate_tricks.go).
func (g *Game) skateTrick(p *Player, r *skRider) {
	g.skateTrickPick(p, r, actRun.held())
}

// height: the height in px of the jump (for the drawing).
func (r *skRider) height() float64 {
	if r.airT <= 0 {
		return 0
	}
	d := r.airDur
	if d <= 0 {
		d = skateAirT
	}
	t := math.Min(1, r.airE/d)
	return (16 + (d-skateAirT)*14) * 4 * t * (1 - t)
}

// skateRamOK: a guest the board can knock down.
func skateRamOK(gu *Guest) bool {
	if gu.out() || gu.vipStun > 0 || gu.py != nil || gu.perf != "" || gu.inside != nil || gu.queue != nil {
		return false
	}
	switch gu.state {
	case gLift, gToilet, gSleep:
		return false
	}
	return true
}

var skateOuch = []string{"¡AY!", "¡Mi cabeza!", "¡Cuidado!", "¡Mis gafas!"}

// skateUpdate: once per frame, after the players have moved (game.go).
func (g *Game) skateUpdate(dt float64) {
	s := &g.skate
	if g.lvl == nil {
		return
	}
	if s.lvl != g.lvl || g.time < s.lastT {
		*s = skStolenState{lvl: g.lvl, hitAt: map[*Guest]float64{}, freed: map[*Guest]bool{}}
	}
	s.lastT = g.time
	if g.mode != ModePlay {
		return
	}
	if skateDemo != 0 {
		g.skateDemoStep(dt)
	}
	for _, pl := range g.players() {
		r := g.skateRider(pl)
		if g.dbg.skateAlways && !r.on && !r.forced && !pl.dead {
			r.forced = true
			kind, col := 2, hx(0xf0b020)
			if pl.idx == 1 {
				kind, col = 1, hx(0x30c070)
			}
			g.skateMount(pl, kind, col)
		}
		g.skateRiderTick(pl, r, dt)
	}
	// dropped boards: they time out
	out := s.items[:0]
	for _, it := range s.items {
		it.ttl -= dt
		if it.ttl > 0 {
			out = append(out, it)
		}
	}
	s.items = out
	g.skateKidsDrop()
}

func (g *Game) skateRiderTick(p *Player, r *skRider, dt float64) {
	if r.msgT > 0 {
		r.msgT -= dt
	}
	if !r.on {
		r.last = p.pos
		return
	}
	if p.dead || p.hidden || p.knockT > 0 || p.stunT > 0 || p.jail.held { // a hard blow, jail, death: off the board
		g.skateDismount(p)
		return
	}
	if r.comboT > 0 {
		r.comboT -= dt
		if r.comboT <= 0 {
			r.comboN = 0
		}
	}
	if r.hintT > 0 {
		r.hintT -= dt
	}
	if r.hitT > 0 {
		r.hitT -= dt
	}
	if r.airT > 0 {
		r.airT -= dt
		r.airE += dt
		if r.airT <= 0 {
			r.airN, r.airE, r.trickT, r.spinT = 0, 0, 0, 0
		}
	}
	if r.spinT > 0 {
		r.spinT -= dt
	}
	if r.trickT > 0 {
		r.trickT -= dt
	}
	if r.manualT > 0 {
		r.manualT -= dt
		if r.manualT <= 0 || r.airT > 0 {
			r.manualT = 0
		}
	}
	if r.grindT > 0 {
		r.grindT -= dt
		r.sparkT -= dt
		if r.sparkT <= 0 {
			r.sparkT = 0.06
			g.burst(Vec{p.pos.X, p.pos.Y - 1}, 2, 40, rgb(0xffd860), 0.25, 1, 120)
		}
	}
	moved := dist(p.pos, r.last)
	// the wide turn
	if p.moving && p.dir != r.lastDir {
		r.v = math.Max(skateMinSpeed, r.v*skateTurnKeep)
	}
	// a crash: pushing against furniture or a wall at speed, neither flying nor grinding
	if p.moving && r.airT <= 0 && r.grindT <= 0 && r.v >= skateCrashV && moved < 0.3*r.v*paceK*dt {
		g.skateCrash(p)
		return
	}
	r.last, r.lastDir = p.pos, p.dir
	// the ram
	if p.moving && r.v >= skateRamV && r.airT <= 0 {
		for _, gu := range g.guests {
			if !skateRamOK(gu) || dist(gu.pos, p.pos) > skateRamR {
				continue
			}
			if t, ok := g.skate.hitAt[gu]; ok && g.time < t {
				continue
			}
			g.skate.hitAt[gu] = g.time + skateHitCD
			gu.vipStun = skateStunT
			gu.path = nil
			v := dirVec(p.dir)
			for _, k := range []float64{10, 6, 3} {
				if np := (Vec{gu.pos.X + v.X*k, gu.pos.Y + v.Y*k}); !g.lvl.SolidP(np.X, np.Y) {
					gu.pos = np
					break
				}
			}
			gu.icon, gu.iconT = skateOuch[g.rng.Intn(len(skateOuch))], 1.4
			r.v *= 0.88
			r.rams++
			g.skateTrickDo(p, r, "¡ATROPELLO!", skateRamP)
			g.snd.Play("thud")
			break
		}
	}
}

// skateKidsDrop: a kid who is dead or stunned lets go of his board. An alive one is no longer "on wheels": he walks.
func (g *Game) skateKidsDrop() {
	for _, gu := range g.guests {
		if !isKid(gu) || gu.cs == nil || gu.cs.Spec == nil || gu.cs.Spec.Ride == 0 {
			continue
		}
		if (!gu.dead && gu.vipStun <= 0) || g.skate.freed[gu] {
			continue
		}
		g.skate.freed[gu] = true
		spec := gu.cs.Spec
		g.skateDropAt(gu.pos, spec.Ride, spec.RideCol)
		if gu.dead {
			continue // the body keeps what it had; nothing else to change
		}
		delete(kidSessions, gu)
		ns := *spec
		ns.Ride = 0
		gu.cs = newCharSet(&ns)
		gu.quirk, gu.quirkInit, gu.gaitInit, gu.keep = "", true, false, false
	}
}
