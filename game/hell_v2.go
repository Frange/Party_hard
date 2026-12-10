package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// "SATÁN MEJORADO" (prueba, v1.9.1). A variant of the fight of hell, OFF by default: the row of the DEBUG page INFIERNO
// ("Satán mejorado (prueba)") or the flag -hellv2 turn it on (hellV2). With it off nothing of this file runs and the fight is
// exactly the old one (every hook is guarded by h.v2.on, which hellSetup copies from hellV2 when the party loads).
//
// What it adds (the same hit rules as ever: first blow of hell = skeleton, second = death, 2 s of immunity):
//   - TELEPORT: every 5 blows he takes he dissolves in smoke and flames, a violet mark shows 0.6 s before where he will
//     appear, and his next attack is a different one (no claw).
//   - SCREAM (atkScream): a white-blue ring grows around him (wind-up 0.9 s); the burst pushes the player away (animated,
//     never through a wall or out of the arena, no damage) and Satan stays STUNNED 2 s: the player's window.
//   - LIGHTNING SHIELD (atkShield): for 3 s he is wrapped in electricity: nothing hurts him. Bolts fall in three rings
//     around him, each with a yellow mark 0.75 s before; afterwards he is stunned 1 s.
//   - SUMMON (atkSummon): 2-3 little imps appear (marks 0.9 s before); one blow kills each, they do not count for the
//     victory and they hit like any guest of hell (a ring on the floor first).
//   - NO CHAINS: the third blow in a row makes him react at once (teleport if it is the 5th, otherwise scream or shield), and
//     until he has reacted the blows bounce off. 15 blows in a row are impossible.
//   - GENTLER after 5 deaths in a row (hellV2Fails): +0.2 s of wind-up and the charge 15 % slower.
// ---------------------------------------------------------------------------

// hellV2: the switch (DEBUG row, flag -hellv2). Session only, like the other debug switches that are not progress.
var hellV2 bool

// hellV2Force: debug/capture: the move to start 0.4 s into the fight (2 teleport, 3 scream, 4 shield, 5 summon); the flag -hellv2 N.
var hellV2Force int

// hellV2Fails: deaths in a row in the fight of hell with the improved Satan (0 when he falls).
var hellV2Fails int

// the new attacks (the old four are 0..3, atkKinds = 4; the arrays of hell_attacks.go stay as they were)
const (
	atkScream = atkKinds + iota
	atkShield
	atkSummon
	atkWhip // Satanasa's own (hell_2p.go)
)

const (
	hellV2TeleEvery  = 5   // blows between two teleports
	hellV2Chain      = 3   // blows in a row before he reacts
	hellV2ChainReset = 3.0 // seconds without a blow and the chain is forgotten
	hellV2DissolveT  = 0.5 // the smoke eats him
	hellV2MarkT      = 0.6 // the mark of where he will appear (the warning)
	hellV2TeleT      = hellV2DissolveT + hellV2MarkT + 0.15
	hellScreamR      = 130.0
	hellScreamPush   = 80.0
	hellShieldT      = 3.0
	hellBoltR        = 15.0
	hellBoltWarn     = 0.75
	hellImpMax       = 3
	hellImpWindT     = 0.7
	hellImpHitR      = 16.0
	hellImpSpeed     = 34.0
)

var (
	hellV2WindDur    = [4]float64{0.9, 0.6, 0.9, 0.95}
	hellV2RecoverDur = [4]float64{2.0, 1.0, 1.3, 1.5}
)

// the states of an imp
const (
	imChase = iota
	imWind
	imRecover
)

// hellPush: a player being pushed away by the scream.
type hellPush struct {
	pl   *Player
	dir  Vec
	left float64
}

type hellBolt struct {
	pos    Vec
	t, t0  float64
	landed bool
	flash  float64
}

type hellImp struct {
	pos  Vec
	st   int
	t    float64
	born float64
	lock Vec
	walk float64
}

type hellV2State struct {
	on        bool
	soft      bool // five deaths in a row: gentler
	streak    int  // blows in a row without his reaction
	maxStreak int
	sinceTp   int
	lastHitT  float64
	tpFrom    Vec
	tpTo      Vec
	postTele  bool
	bolts     []hellBolt
	pulse     int
	spots     []Vec
	imps      []*hellImp
	pushes    []hellPush // the players the scream is pushing
	ring      float64    // seconds of the scream's shock wave on show
	clang     float64    // a blow bounced off the shield
	force     int
	teleCount int // tests: teleports done
}

func (v *hellV2State) windExtra() float64 {
	if v.on && v.soft {
		return 0.2
	}
	return 0
}

func (v *hellV2State) speedK() float64 {
	if v.on && v.soft {
		return 0.85
	}
	return 1
}

// hellWarn: a warning of Satan lasts like those of the DJs (v1.9.210): bossWarnK times its table value, never below bossWarnMin.
func hellWarn(base float64) float64 { return math.Max(bossWarnMin, base*bossWarnK) }

// hellWindOf / hellRecoverOf: the wind-up and the recovery of any attack (the new ones have their own arrays).
func hellWindOf(atk int) float64 {
	if atk >= atkKinds {
		return hellWarn(hellV2WindDur[atk-atkKinds])
	}
	return hellWarn(hellWindDur[atk])
}

func hellRecoverOf(atk int) float64 {
	if atk >= atkKinds {
		return hellV2RecoverDur[atk-atkKinds]
	}
	return hellRecoverDur[atk]
}

// v2Armored: nothing can hurt him now: while he dissolves, wrapped in lightning, or until he has reacted to a chain of blows.
func (h *hellState) v2Armored() bool {
	if !h.v2.on || h.phase != hpFight {
		return false
	}
	if h.sb == sbTele {
		return true
	}
	if (h.sb == sbWind || h.sb == sbStrike) && h.atk == atkShield {
		return true
	}
	return h.v2.streak >= hellV2Chain
}

// v2Absorb: a blow reaches him while armoured: it bounces (true = consumed, no damage).
func (g *Game) v2Absorb() bool {
	h := g.hell
	if !h.v2Armored() {
		return false
	}
	if h.sb != sbTele {
		g.snd.Play("zap")
		g.burst(Vec{h.pos.X, h.pos.Y - 30}, 8, 80, rgb(0xa8e0ff), 0.4, 2, 0)
		g.burst(Vec{h.pos.X, h.pos.Y - 30}, 4, 60, rgb(0xfff060), 0.4, 2, 0)
	}
	h.v2.clang = 0.2
	return true
}

// v2AfterHit: a blow landed: count it and, at the 5th (or the 3rd in a row), make him react.
func (g *Game) v2AfterHit() {
	h := g.hell
	v := &h.v2
	if h.t-v.lastHitT > hellV2ChainReset {
		v.streak = 0
	}
	v.lastHitT = h.t
	v.streak++
	v.sinceTp++
	if v.streak > v.maxStreak {
		v.maxStreak = v.streak
	}
	if v.sinceTp >= hellV2TeleEvery {
		g.v2StartTele()
		return
	}
	if v.streak >= hellV2Chain {
		g.v2React()
	}
}

// v2React: the third blow in a row: a scream or the lightning shield (never the same as the last one).
func (g *Game) v2React() {
	h := g.hell
	at := atkShield
	if h.lastAtk == atkShield || (h.lastAtk != atkScream && g.hellRand() < 0.5) {
		at = atkScream
	}
	h.drops = nil
	g.hellStartAttack(at)
}

// v2StartTele: smoke and flames; he will be somewhere else in a moment.
func (g *Game) v2StartTele() {
	h := g.hell
	v := &h.v2
	v.sinceTp, v.streak = 0, 0
	v.tpFrom = h.pos
	v.tpTo = g.v2PickSpot()
	v.postTele = true
	v.teleCount++
	h.sb, h.sbT, h.path = sbTele, 0, nil
	h.drops = nil
	g.snd.Play("crackle")
	g.hellFire(Vec{h.pos.X, h.pos.Y - 16}, 10)
	g.burst(Vec{h.pos.X, h.pos.Y - 24}, 18, 50, rgb(0x6a6470), 1.0, 3, -30)
}

// v2PickSpot: where he will appear: free, inside the arena, not on top of the player.
func (g *Game) v2PickSpot() Vec {
	h, p := g.hell, g.p
	if h.b2 != nil && g.hellRand() < 0.5 { // two players: he goes back to his throne (when nobody stands in front of it)
		seat := hellSeatRed()
		if h.kind == 1 {
			seat = hellSeat2
		}
		front := hellLow(Vec{seat.X, seat.Y + 10}) // below the top quarter
		ok := dist(front, h.pos) > 40
		for _, pl := range g.players() {
			if dist(pl.pos, front) < 50 {
				ok = false
			}
		}
		if ok && g.lvl.Free(front) {
			return front
		}
	}
	best, bd := h.pos, -1.0
	for i := 0; i < 80; i++ {
		q := Vec{hellFloor.X + 70 + g.hellRand()*(hellFloor.W-140), hellMinY + g.hellRand()*(hellFloor.Y+hellFloor.H-50-hellMinY)}
		if !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) {
			continue
		}
		dp, dh := dist(q, p.pos), dist(q, h.pos)
		if dp < 90 || dp > 230 || dh < 70 {
			continue
		}
		return q
	}
	for i := 0; i < 80; i++ { // nothing ideal: the farthest free spot from the player that is not close to him
		q := Vec{hellFloor.X + 70 + g.hellRand()*(hellFloor.W-140), hellMinY + g.hellRand()*(hellFloor.Y+hellFloor.H-50-hellMinY)}
		if g.lvl.Free(q) && !g.lvl.SolidP(q.X, q.Y) && dist(q, p.pos) > bd && dist(q, p.pos) >= 60 {
			best, bd = q, dist(q, p.pos)
		}
	}
	return best
}

// v2TeleUpdate: the teleport in course.
func (g *Game) v2TeleUpdate(dt float64) {
	h := g.hell
	v := &h.v2
	switch {
	case h.sbT < hellV2DissolveT:
		g.burst(Vec{v.tpFrom.X + (g.rng.Float64()-0.5)*20, v.tpFrom.Y - 20 - g.rng.Float64()*30}, 2, 40, rgb(0x6a6470), 0.8, 3, -30)
		g.hellFire(Vec{v.tpFrom.X, v.tpFrom.Y - 20}, 1)
	case h.sbT < hellV2TeleT-0.15:
		h.pos = v.tpTo // he is already there, unseen
	default:
	}
	if h.sbT >= hellV2TeleT {
		h.pos = v.tpTo
		h.sb, h.sbT = sbChase, 0
		h.gap = 0.9
		h.path = nil
		v.streak = 0
		g.hellFaceTo(g.p.pos)
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.25)
		g.hellFire(Vec{h.pos.X, h.pos.Y - 10}, 12)
		g.burst(Vec{h.pos.X, h.pos.Y - 24}, 16, 70, rgb(0x6a6470), 0.8, 3, -20)
	}
}

// v2Pick: the attack to start now (the old distances, plus the new attacks; never the last one; after a teleport the claw is out).
func (g *Game) v2Pick() (int, bool) {
	h, p := g.hell, g.p
	v := &h.v2
	d := dist(h.pos, p.pos)
	var cand []int
	switch {
	case d < hellReach+4:
		cand = []int{atkClaw, atkFan, atkScream, atkShield}
	case d < 110:
		cand = []int{atkFan, atkCharge, atkRain, atkScream, atkShield, atkSummon}
	case d < 260 && g.lvl.LOS(h.pos, p.pos):
		cand = []int{atkCharge, atkRain, atkSummon}
	default:
		return 0, false
	}
	if h.kind == 1 {
		cand = satanessCands(cand)
	}
	var out []int
	for _, c := range cand {
		if c == h.lastAtk || (c == atkSummon && len(v.imps) > 0) || (v.postTele && c == atkClaw) {
			continue
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return 0, false
	}
	v.postTele = false
	return out[int(g.hellRand()*float64(len(out)))%len(out)], true
}

// v2StartSpecial: the wind-up of a new attack fixes what it needs (called by hellStartAttack).
func (g *Game) v2StartSpecial(at int) {
	h, p := g.hell, g.p
	v := &h.v2
	h.lock = h.pos
	if at != atkSummon {
		return
	}
	v.spots = v.spots[:0]
	n := 3
	if v.soft {
		n = 2
	}
	n = minI(n, hellImpMax-len(v.imps))
	for try := 0; try < 60 && len(v.spots) < n; try++ {
		a := g.hellRand() * 2 * math.Pi
		r := 44 + g.hellRand()*34
		q := Vec{h.pos.X + math.Cos(a)*r, h.pos.Y + math.Sin(a)*r*0.7}
		if !hellInArena(q, 12) || !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || dist(q, p.pos) < 40 {
			continue
		}
		ok := true
		for _, s := range v.spots {
			if dist(s, q) < 30 {
				ok = false
			}
		}
		if ok {
			v.spots = append(v.spots, q)
		}
	}
}

// hellInArena: is the point inside the floor of hell with this margin?
func hellInArena(q Vec, m float64) bool {
	return q.X >= hellFloor.X+m && q.X <= hellFloor.X+hellFloor.W-m && q.Y >= hellFloor.Y+m && q.Y <= hellFloor.Y+hellFloor.H-m
}

// v2BeginStrike: the wind-up of a new attack is over.
func (g *Game) v2BeginStrike() {
	h := g.hell
	v := &h.v2
	switch h.atk {
	case atkScream:
		g.snd.Play("rex_roar")
		g.snd.Play("boom")
		g.shake = math.Max(g.shake, 0.6)
		g.flash = math.Max(g.flash, 0.1)
		v.ring = 0.55
		v.streak = 0
		g.hellEach(func(p *Player) {
			if !p.dead && dist(p.pos, h.pos) < hellScreamR {
				d := math.Max(1, dist(p.pos, h.pos))
				dir := Vec{(p.pos.X - h.pos.X) / d, (p.pos.Y - h.pos.Y) / d}
				if d < 2 {
					dir = Vec{h.face, 0}
				}
				v.pushes = append(v.pushes, hellPush{pl: p, dir: dir, left: hellScreamPush})
				p.knockT = 0.45
			}
		})
	case atkShield:
		g.snd.Play("thunder")
		v.pulse = 0
	case atkWhip:
		g.snd.Play("crackle")
		g.snd.Play("thud")
	case atkSummon:
		g.snd.Play("rex_roar")
		for _, s := range v.spots {
			v.imps = append(v.imps, &hellImp{pos: s, st: imChase, born: 0.4})
			g.hellFire(Vec{s.X, s.Y - 6}, 8)
		}
		v.spots = v.spots[:0]
	}
}

// v2StrikeUpdate: the strike of a new attack; true when it is over.
func (g *Game) v2StrikeUpdate(dt float64) bool {
	h := g.hell
	v := &h.v2
	switch h.atk {
	case atkScream:
		return h.sbT >= 0.4
	case atkShield:
		for v.pulse < 3 && h.sbT >= 0.15+0.9*float64(v.pulse) {
			g.v2ShieldPulse(v.pulse)
			v.pulse++
		}
		if int(h.sbT*30)%2 == 0 {
			a := g.hellRand() * 2 * math.Pi
			g.burst(Vec{h.pos.X + math.Cos(a)*18, h.pos.Y - 30 + math.Sin(a)*22}, 1, 30, rgb(0xa8e0ff), 0.25, 2, 0)
		}
		if h.sbT >= hellShieldT {
			v.streak = 0
			return true
		}
	case atkSummon:
		return h.sbT >= 0.3
	case atkWhip:
		return g.hellWhipStrike()
	}
	return false
}

// v2ShieldPulse: a ring of five bolts around him, each with its own warning.
func (g *Game) v2ShieldPulse(k int) {
	h := g.hell
	r := 44 + 30*float64(k)
	base := g.hellRand() * 2 * math.Pi
	for i := 0; i < 5; i++ {
		a := base + float64(i)*2*math.Pi/5
		q := Vec{h.pos.X + math.Cos(a)*r, h.pos.Y + math.Sin(a)*r*0.7}
		if !hellInArena(q, 8) || !g.lvl.Free(q) {
			continue
		}
		h.v2.bolts = append(h.v2.bolts, hellBolt{pos: q, t: hellWarn(hellBoltWarn), t0: hellWarn(hellBoltWarn)})
	}
	g.snd.Play("alert")
}

// v2Tick: what runs every frame of the fight besides the state machine: bolts, imps, the push of the scream, the debug move.
func (g *Game) v2Tick(dt float64) {
	h, p := g.hell, g.p
	v := &h.v2
	if v.ring > 0 {
		v.ring -= dt
	}
	if v.clang > 0 {
		v.clang -= dt
	}
	if v.force > 0 && h.t >= 0.4 && h.sb == sbChase {
		f := v.force
		v.force = 0
		if f >= 3 && !p.dead { // the player right next to him (a capture)
			for _, o := range []Vec{{70, 24}, {-70, 24}, {60, -20}, {0, 60}} {
				q := Vec{h.pos.X + o.X, h.pos.Y + o.Y}
				if hellInArena(q, 12) && g.lvl.Free(q) && !g.lvl.SolidP(q.X, q.Y) {
					p.pos = q
					break
				}
			}
		}
		switch f {
		case 2:
			g.v2StartTele()
		case 3:
			g.hellStartAttack(atkScream)
		case 4:
			g.hellStartAttack(atkShield)
		case 5:
			g.hellStartAttack(atkSummon)
		case 7:
			g.hellStartAttack(atkWhip)
		}
	}
	// the scream pushes the player away, a few pixels at a time, stopping at any wall or at the edge of the arena
	keepP := v.pushes[:0]
	for i := range v.pushes {
		ps := &v.pushes[i]
		pl := ps.pl
		if pl.dead {
			continue
		}
		total := math.Min(ps.left, 230*dt)
		for moved := 0.0; moved < total; {
			s := math.Min(2, total-moved)
			np := Vec{pl.pos.X + ps.dir.X*s, pl.pos.Y + ps.dir.Y*s}
			if !hellInArena(np, 8) || !g.lvl.Free(np) || g.lvl.SolidP(np.X, np.Y) {
				ps.left = 0
				break
			}
			pl.pos = np
			moved += s
			ps.left -= s
		}
		if ps.left > 0 {
			keepP = append(keepP, *ps)
		}
	}
	v.pushes = keepP
	// the bolts
	keep := v.bolts[:0]
	for _, b := range v.bolts {
		if !b.landed {
			b.t -= dt
			if b.t <= 0 {
				b.landed, b.flash = true, 0.3
				g.snd.Play("zap")
				g.shake = math.Max(g.shake, 0.1)
				g.burst(Vec{b.pos.X, b.pos.Y - 4}, 8, 70, rgb(0xfff060), 0.4, 2, 100)
				g.burst(Vec{b.pos.X, b.pos.Y - 4}, 5, 50, rgb(0xa8e0ff), 0.4, 2, 100)
				if !p.dead && dist(p.pos, b.pos) < hellBoltR {
					g.hellHitFrom(b.pos, false)
				}
			}
		} else {
			b.flash -= dt
			if b.flash <= 0 {
				continue
			}
		}
		keep = append(keep, b)
	}
	v.bolts = keep
	for _, im := range v.imps {
		g.v2ImpStep(im, dt)
	}
}

// v2ImpStep: an imp walks to the player, winds up (a ring on the floor) and strikes like any guest of hell.
func (g *Game) v2ImpStep(im *hellImp, dt float64) {
	p := g.hellNearestLive(im.pos)
	if p == nil {
		p = g.p
	}
	g.withPlayer(p, func() {
		defer g.hellAs(p)()
		g.v2ImpStep1(im, dt)
	})
}

// v2ImpStep1: one frame of an imp whose target is g.p.
func (g *Game) v2ImpStep1(im *hellImp, dt float64) {
	h, p := g.hell, g.p
	im.t += dt
	if im.born > 0 {
		im.born -= dt
		return
	}
	if p.dead {
		return
	}
	d := math.Max(1, dist(im.pos, p.pos))
	switch im.st {
	case imChase:
		if d < 18 && h.immT <= 0 {
			im.st, im.t = imWind, 0
			im.lock = Vec{im.pos.X + (p.pos.X-im.pos.X)/d*10, im.pos.Y + (p.pos.Y-im.pos.Y)/d*10}
			g.snd.Play("alert")
			return
		}
		sp := hellImpSpeed
		if h.immT > 0 {
			sp *= 0.5
		}
		dx, dy := (p.pos.X-im.pos.X)/d, (p.pos.Y-im.pos.Y)/d
		for _, np := range []Vec{{im.pos.X + dx*sp*dt, im.pos.Y + dy*sp*dt}, {im.pos.X + dx*sp*dt, im.pos.Y}, {im.pos.X, im.pos.Y + dy*sp*dt}} {
			if g.lvl.Free(np) && hellInArena(np, 8) {
				im.pos = np
				break
			}
		}
		im.walk += dt * 9
	case imWind:
		if im.t >= hellWarn(hellImpWindT) {
			if dist(p.pos, im.lock) < hellImpHitR {
				g.hellHitFrom(im.lock, true)
			}
			g.burst(Vec{im.lock.X, im.lock.Y - 2}, 6, 50, rgb(0xff8a1c), 0.4, 2, 120)
			im.st, im.t = imRecover, 0
		}
	case imRecover:
		if im.t >= 1.5 {
			im.st, im.t = imChase, 0
		}
	}
}

// v2StabImp: the player's blow kills the imp that is closest (true = it did, and nothing else is hit).
func (g *Game) v2StabImp(p *Player) bool {
	h := g.hell
	v := &h.v2
	best, bd := -1, 26.0
	for i, im := range v.imps {
		if d := dist(p.pos, im.pos); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return false
	}
	if ds := dist(p.pos, h.pos); ds < hellPlayerHit && ds < bd {
		return false // Satan is nearer
	}
	im := v.imps[best]
	v.imps = append(v.imps[:best], v.imps[best+1:]...)
	g.snd.Play("stab")
	g.burst(Vec{im.pos.X, im.pos.Y - 8}, 14, 80, rgb(0xd02a1c), 0.5, 2, 200)
	g.hellFire(Vec{im.pos.X, im.pos.Y - 6}, 4)
	g.points += g.killVal(20)
	return true
}

// ---- drawing ----------------------------------------------------------------------------------------------

// v2Hash: a stable pseudo-random number in 0..1 for the drawing (no use of the dice of the game).
func v2Hash(a, b int) float64 {
	n := math.Sin(float64(a)*12.9898+float64(b)*78.233) * 43758.5453
	return n - math.Floor(n)
}

// v2Ring: a ring of any colour on the floor (k from 0 to 1 fills it). The yellow warnings of hell go through here (hell_warn.go);
// the lightning rings pass their own line colour but keep the same look: dark shade under the line, flashing line, solid filling.
func (g *Game) v2Ring(dst *ebiten.Image, at Vec, rad, t, k float64, line, fill color.RGBA) {
	x, y := g.wx(at.X), g.wy(at.Y)
	rx, ry := rad, rad*0.7
	col := alphaCol(line, hellWarnEdgeA(k))
	if line == hellWarnEdge {
		col = hellWarnEdgeCol(t, k)
	} else if int(t*(6+10*k))%2 == 0 {
		col = alphaCol(line, 255)
	}
	// the base disc (seen from the first frame) and, over it, the filling that grows from the centre with k
	for _, d := range [2]struct{ r, a float64 }{{rx, float64(hellWarnFillA(0)) * 0.8}, {rx * k, float64(hellWarnFillA(k)) * 0.8}} {
		if d.r < 1 {
			continue
		}
		dr := d.r * 0.7
		for yy := -dr; yy <= dr; yy += 2 {
			hw := d.r * math.Sqrt(math.Max(0, 1-(yy/dr)*(yy/dr)))
			fillRect(dst, math.Round(x-hw), math.Round(y+yy), math.Round(2*hw), 2, alphaCol(fill, uint8(d.a)))
		}
	}
	for ang := 0.0; ang < 2*math.Pi; ang += 0.12 {
		hellWarnDot(dst, math.Round(x+math.Cos(ang)*rx), math.Round(y+math.Sin(ang)*ry), col)
	}
}

// v2Telegraph: the wind-up marks of the new attacks (drawHellTelegraph's default).
func (g *Game) v2Telegraph(dst *ebiten.Image, k float64) {
	h := g.hell
	switch h.atk {
	case atkScream:
		g.v2Ring(dst, h.pos, hellScreamR, h.sbT, k, rgb(0xa8e0ff), rgb(0xe8f4ff))
	case atkShield:
		g.v2Ring(dst, h.pos, 36, h.sbT, k, rgb(0xfff060), rgb(0xa8e0ff))
	case atkWhip:
		g.drawV2Whip(dst, k)
	case atkSummon:
		for _, s := range h.v2.spots {
			g.v2Ring(dst, s, 14, h.sbT, k, rgb(0xb060ff), rgb(0x8030d0))
		}
		for i := 0; i < 3; i++ {
			g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*50, h.pos.Y - 56 - g.rng.Float64()*10}, 1)
		}
	}
}

// hellV2Items adds the drawings of the improved fight: marks on the floor, imps, shield and stars, lightning.
func (g *Game) hellV2Items(screen *ebiten.Image, items []drawItem) []drawItem {
	h := g.hell
	v := &h.v2
	if !v.on {
		return items
	}
	if h.sb == sbTele && h.phase == hpFight && h.sbT >= hellV2DissolveT-0.05 { // the mark of where he will appear
		items = append(items, drawItem{-40, func() { g.drawV2Mark(screen) }})
	}
	if len(v.bolts) > 0 || len(v.imps) > 0 || v.ring > 0 {
		items = append(items, drawItem{-39, func() { g.drawV2Floor(screen) }})
	}
	for _, im := range v.imps {
		im := im
		items = append(items, drawItem{im.pos.Y, func() { g.drawV2Imp(screen, im) }})
	}
	if h.phase == hpFight {
		items = append(items, drawItem{h.pos.Y + 0.1, func() { g.drawV2Over(screen) }})
	}
	return items
}

// drawV2Mark: the violet mark and the column of flames where he will appear.
func (g *Game) drawV2Mark(dst *ebiten.Image) {
	h := g.hell
	v := &h.v2
	k := math.Min(1, (h.sbT-hellV2DissolveT+0.05)/(hellV2MarkT+0.05))
	g.v2Ring(dst, v.tpTo, 26, h.sbT, math.Max(0, k), rgb(0xc070ff), rgb(0x8030d0))
	x, y := g.wx(v.tpTo.X), g.wy(v.tpTo.Y)
	for i := 0; i < 5; i++ {
		hh := 6 + 14*v2Hash(int(h.sbT*18), i)*k
		fillRect(dst, math.Round(x-10+float64(i)*5), math.Round(y-hh), 3, math.Round(hh), alphaCol(rgb(0xc070ff), uint8(120+100*k)))
	}
}

// drawV2Floor: the marks of the bolts, the lightning, the shock wave of the scream.
func (g *Game) drawV2Floor(dst *ebiten.Image) {
	h := g.hell
	v := &h.v2
	for _, b := range v.bolts {
		if !b.landed {
			g.v2Ring(dst, b.pos, hellBoltR, b.t, 1-b.t/b.t0, rgb(0xfff060), rgb(0xa8e0ff))
			continue
		}
		x, y := g.wx(b.pos.X), g.wy(b.pos.Y)
		k := math.Max(0, b.flash/0.3)
		cx := x
		for yy := y - 110; yy < y; yy += 5 { // a zigzag from the sky
			cx = x + math.Round((v2Hash(int(yy), int(b.pos.X))-0.5)*10)
			fillRect(dst, math.Round(cx)-1, yy, 4, 6, alphaCol(rgb(0xa8e0ff), uint8(120+120*k)))
			fillRect(dst, math.Round(cx), yy, 2, 6, alphaCol(rgb(0xffffff), uint8(160+90*k)))
		}
		fillRect(dst, x-8, y-2, 16, 4, alphaCol(rgb(0xfff060), uint8(100+120*k)))
	}
	for _, im := range v.imps {
		if im.st == imWind {
			g.drawHellRing(dst, im.lock, hellImpHitR, im.t, math.Min(1, im.t/hellWarn(hellImpWindT)))
		}
	}
	if v.ring > 0 { // the shock wave grows
		r := hellScreamR * (1 - v.ring/0.55)
		x, y := g.wx(h.pos.X), g.wy(h.pos.Y)
		for ang := 0.0; ang < 2*math.Pi; ang += 0.08 {
			fillRect(dst, math.Round(x+math.Cos(ang)*r), math.Round(y+math.Sin(ang)*r*0.7), 3, 3, alphaCol(rgb(0xe8f4ff), uint8(230*v.ring/0.55)))
		}
	}
}

// drawV2Imp: a little devil (10 x 14 px).
func (g *Game) drawV2Imp(dst *ebiten.Image, im *hellImp) {
	x, y := math.Round(g.wx(im.pos.X)), math.Round(g.wy(im.pos.Y))
	bob := -float64(int(im.walk) % 2)
	if im.born > 0 {
		bob -= math.Round(im.born * 10)
	}
	body := rgb(0xc02818)
	if im.st == imWind && int(im.t*14)%2 == 0 {
		body = rgb(0xff6a4a)
	}
	dark := rgb(0x4a0e0a)
	fillRect(dst, x-6, y-1, 12, 2, rgba(0x000000, 90))
	fillRect(dst, x-3, y-6+bob, 2, 5, dark) // legs
	fillRect(dst, x+1, y-6+bob, 2, 5, dark)
	fillRect(dst, x-4, y-11+bob, 8, 6, body) // body
	fillRect(dst, x-5, y-10+bob, 1, 4, body) // arms
	fillRect(dst, x+4, y-10+bob, 1, 4, body)
	fillRect(dst, x-4, y-16+bob, 8, 5, body) // head
	fillRect(dst, x-5, y-18+bob, 2, 3, dark) // horns
	fillRect(dst, x+3, y-18+bob, 2, 3, dark)
	fillRect(dst, x-3, y-14+bob, 2, 1, rgb(0xfff060)) // eyes
	fillRect(dst, x+1, y-14+bob, 2, 1, rgb(0xfff060))
	fillRect(dst, x+4, y-7+bob, 4, 1, dark) // tail
	fillRect(dst, x+7, y-8+bob, 1, 2, dark)
}

// drawV2Over: over Satan: the electric shield, the stars of the stun, the smoke of the teleport.
func (g *Game) drawV2Over(dst *ebiten.Image) {
	h := g.hell
	v := &h.v2
	x, y := math.Round(g.wx(h.pos.X)), math.Round(g.wy(h.pos.Y))
	armored := h.v2Armored() && h.sb != sbTele
	if armored {
		f := int(g.time * 24)
		for i := 0; i < 16; i++ { // arcs of electricity from the body outwards
			a := v2Hash(f, i) * 2 * math.Pi
			r0, r1 := 14.0, 24+v2Hash(f+3, i)*14
			cx, cy := x, y-30
			for s := 0; s < 4; s++ {
				rr := r0 + (r1-r0)*float64(s)/3
				px := cx + math.Cos(a)*rr + math.Round((v2Hash(f+s, i+9)-0.5)*5)
				py := cy + math.Sin(a)*rr*1.2
				fillRect(dst, math.Round(px)-1, math.Round(py), 4, 3, rgba(0x7ad0ff, 160))
				fillRect(dst, math.Round(px), math.Round(py), 2, 2, rgb(0xfff8a0))
			}
		}
		for ang := 0.0; ang < 2*math.Pi; ang += 0.35 { // the soft halo
			fillRect(dst, math.Round(x+math.Cos(ang)*26), math.Round(y-30+math.Sin(ang)*34), 2, 2, alphaCol(rgb(0xa8e0ff), uint8(100+40*math.Sin(g.time*20+ang*3))))
		}
	}
	if h.sb == sbRecover && (h.atk == atkScream || h.atk == atkShield) { // stunned: three stars go round his head
		for i := 0; i < 3; i++ {
			a := g.time*5 + float64(i)*2*math.Pi/3
			sx, sy := x+math.Cos(a)*16, y-74+math.Sin(a)*5
			fillRect(dst, math.Round(sx)-1, math.Round(sy), 5, 1, rgb(0xfff060))
			fillRect(dst, math.Round(sx), math.Round(sy)-2, 1, 5, rgb(0xfff060))
		}
	}
	if h.sb == sbTele && h.sbT < hellV2DissolveT { // the smoke covers him
		k := h.sbT / hellV2DissolveT
		for i := 0; i < 10; i++ {
			sx := x + (v2Hash(i, 1)-0.5)*40
			sy := y - 6 - v2Hash(i, 2)*60*math.Min(1, k*2)
			fillRect(dst, math.Round(sx), math.Round(sy), 6, 6, rgba(0x6a6470, uint8(80+120*k)))
		}
	}
	if v.clang > 0 {
		fillRect(dst, x-20, y-62, 40, 3, rgba(0xfff8a0, uint8(255*v.clang/0.2)))
	}
}

// v2Alpha: how much of Satan is seen (fades into the smoke while he dissolves, appears again when he arrives).
func (h *hellState) v2Alpha() float32 {
	if !h.v2.on || h.sb != sbTele || h.phase != hpFight {
		return 1
	}
	if h.sbT < hellV2DissolveT {
		return float32(1 - h.sbT/hellV2DissolveT)
	}
	return 0
}
