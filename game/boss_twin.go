package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// DOBLE DJ (v1.9.204): the boss of the ESTACIÓN DE ESQUÍ (boss_ski.go, bossDef.twin) is a pair of TWINS: DJ VENTISCA (white
// parka) and DJ CELLISCA (red parka). The frame of boss_core.go keeps running ONE state machine (b: the DJ on the floor); this
// file adds what the pair needs (a bossState.tw that is nil for every other boss).
//
//   PHASE 1  Each has TWICE the life of a single boss (8 blows each, v1.9.210; 14 with two players). They take turns: one is on the floor
//            (all the usual attacks) while the other stays in the booth playing: spotlights that sweep the floor (a pale
//            warning first, then a bright disc that hurts like any blow of the boss), lasers with a blinking warning line and
//            coloured lights (harmless). The one on the floor changes after twinSwapHits blows taken or twinSwapT seconds
//            (he dissolves in smoke, like a teleport, and the other takes his place). A DJ with 0 life stays slumped in the
//            booth; when the second one reaches 0 too, both "fall": the music stops (twinFallT s).
//   PHASE 2  Both stand up with half the life of phase 1 each (hardstyle song) and never go back to the booth. The first
//            one keeps all his attacks; the other charges at you (red line and circle first, then the charge, then he is
//            dizzy): when the first one winds up an attack the twin charges at the same time (the combined attack). You win
//            when both are down. Dying restarts the fight (all the life back), the rest of the rules are those of boss_core.go.
// Two bars at the top (one per DJ). DEBUG: the page JEFES has a row "(fase 2)" that goes straight to phase 2.
// ---------------------------------------------------------------------------

const (
	twinSwapHits = 4    // blows taken by the one on the floor before they swap
	twinSwapT    = 18.0 // ...or seconds on the floor
	twinFallT    = 3.4  // both "dead": silence
	twinRiseT    = 1.3  // the leap of the one that comes from the booth
	twinLifeK    = 0.8  // life of each one in phase 1, of the life of a single boss (1P 8, 2P 14)
	twinP2Frac   = 0.5  // life of each one in phase 2, of the life of phase 1
	twinFxGap    = 3.8  // seconds between two effects of the booth
	twinSpotR    = 18.0 // the spotlight hurts this close
	twinSpotWarm = 2.1  // pale: it only shows where it comes from
	twinSpotV    = 70.0 // px/s
	twinLaserW   = 2.2  // warning of a booth laser
	twinLaserHit = 0.55 // the beam is on this long
	twinLaserR   = 7.0  // half width
	twinDashWarn = 1.7  // warning of the charge
	twinDashT    = 0.42 // the charge
	twinDashLock = 0.5  // share of the warning when the charge stops following
	twinDashStun = 1.8  // dizzy after it
	twinDashR    = 16.0 // the charge hurts this close
	twinDashSpd  = 36.0 // overshoot past the target
	twinFadeT    = 1.2  // a fallen DJ of phase 2 fades
)

// the extra "attacks" the hits of the twins are blamed on (Murrey's hint); they live beyond baN: they are not in the table
const (
	twAtkSpot  = baN + iota // spotlight
	twAtkLaser              // laser of the booth
	twAtkDash               // charge of the twin
)

var twinHints = [3][2]string{
	{"Los focos de la cabina barren el suelo: salte de su fila antes de que se enciendan.", "The booth spotlights sweep the floor: step out of their row before they light up."},
	{"Una línea parpadea antes del láser de la cabina: apártate de ella.", "A line blinks before the booth laser: step away from it."},
	{"El gemelo marca dónde embiste: sal del círculo rojo antes de que corra.", "The twin marks where he charges: leave the red circle before he runs."},
}

var twinNames = [2]string{"DJ VENTISCA", "DJ CELLISCA"}

var twinPhaseNames = [3]string{"FASE 1: PISTA AZUL", "FASE 1: VENTISCA", "FASE 2: LOS DOS A LA VEZ"}

func init() {
	for k, v := range map[string]string{
		"FASE 2: LOS DOS A LA VEZ":                      "PHASE 2: BOTH AT ONCE",
		"¡LOS GEMELOS HAN CAÍDO!":                       "THE TWINS HAVE FALLEN!",
		"¿Se acabó?":                                    "Is it over?",
		"Los dos DJ han caído...":                       "Both DJs have fallen...",
		"¡Se turnan! Uno ataca, el otro pone la música": "They take turns! One attacks, the other plays the music",
		"EN PISTA":            "ON THE FLOOR",
		"EN CABINA":           "IN THE BOOTH",
		"K.O.":                "K.O.",
		"¡Quedan los dos!":    "Both are back!",
		"Ahora atacan juntos": "Now they attack together",
		"Queda su gemelo":     "His twin is left",
	} {
		langDataEN[k] = v
	}
	for i, h := range twinHints {
		langDataEN[h[0]] = h[1]
		_ = i
	}
}

// the parts
const (
	ptMove = iota
	ptWind
	ptDash
	ptStun
	ptFlee // he runs to another place (a reaction)
)

type twinPartner struct {
	pos, from, to, tgt Vec
	face               float64
	st                 int
	stT, gap           float64
	walk               float64
	moving             bool
	path               []Vec
	vel                Vec // momentum on ice (followIce)
	rep                float64
	flash, prot, armor float64
	hurt               [2]bool
	deadT              float64
	hits               int // blows it took (tests)
	taken              int // blows since his last reaction
	owe                bool
}

// twinFx: one effect of the booth. kind 0: spotlight sweeping the floor; 1: laser.
type twinFx struct {
	kind     int
	pos, vel Vec
	t        float64
	vertical bool
	at       float64
}

type twinState struct {
	act      int    // the DJ the machine of the boss drives (the one on the floor)
	fase     int    // 1 or 2
	hp, max  [2]int // life of each
	total0   int
	cs       [2]*CharSet
	down     [2]bool
	hitsSwap int
	actT     float64
	swapping bool
	flipped  bool
	swaps    int
	fall     float64
	rise     float64
	deadT    float64 // seconds since the one the machine drives fell (phase 2)
	fxT      float64
	fxN      int
	fx       []*twinFx
	pt       twinPartner
}

func (t *twinState) canHit() bool { return t.fall <= 0 && t.rise <= 0 }

// mainDead: phase 2 and the one the machine drives is down.
func (t *twinState) mainDead() bool { return t.fase == 2 && t.down[t.act] }

func (t *twinState) other() int { return 1 - t.act }

func (t *twinState) sum() int { return t.hp[0] + t.hp[1] }

// skiTwinLook: DJ CELLISCA (sleet): the same build as VENTISCA in a red parka.
func skiTwinLook(r *rand.Rand) CharSpec {
	s := skiBossLook(r)
	s.Hair = hx(0x30343c)
	s.Beard = BeardMustache
	s.HatCol = hx(0xff6a50)
	s.Shirt, s.Shirt2 = hx(0xd83a3a), hx(0xffb060)
	s.Pants, s.Shoes = hx(0x2a3a58), hx(0x40a0e0)
	return s
}

// newTwin: the pair of a new try: all the life, DJ VENTISCA on the floor first.
func newTwin(g *Game, b *bossState) *twinState {
	d := b.def
	tw := &twinState{fase: 1}
	h := maxI(1, int(math.Round(float64(b.maxHP)*twinLifeK)))
	tw.hp, tw.max, tw.total0 = [2]int{h, h}, [2]int{h, h}, 2*h
	s0 := d.look(rand.New(rand.NewSource(7001)))
	s1 := d.look2(rand.New(rand.NewSource(7002)))
	s0.noOverride, s1.noOverride = true, true
	tw.cs = [2]*CharSet{newCharSet(&s0), newCharSet(&s1)}
	if b.dj != nil {
		b.dj.cs = tw.cs[0]
	}
	b.maxHP, b.hp = tw.max[0], tw.hp[0]
	tw.fxT = 2.5
	return tw
}

// ---- the blows --------------------------------------------------------------------------------------------------------

func (g *Game) twinHitFx(at Vec) {
	g.snd.Play("stab")
	g.snd.Play("thud")
	g.burst(Vec{at.X, at.Y - 36}, 14, 90, rgb(0xf0e040), 0.6, 2, 220)
	g.burst(Vec{at.X, at.Y - 36}, 6, 60, rgb(0xe040a0), 0.6, 2, 220)
	g.shake = math.Max(g.shake, 0.12)
	g.points += g.killVal(g.boss.def.pts)
}

// twinHit: a blow of a player lands on the DJ the machine drives (replaces bossHit).
func (g *Game) twinHit(p *Player) {
	b := g.boss
	tw := b.tw
	b.hp--
	tw.hp[tw.act] = b.hp
	b.hitsDone++
	b.flash = 0.16
	g.twinHitFx(b.pos)
	if b.hp <= 0 {
		g.twinMainDown()
		return
	}
	if tw.fase == 1 && b.ph == 0 && tw.sum()*2 <= tw.total0 { // half way: the second song
		b.ph = 1
		b.st, b.stT = bsPhase, 0
		b.clearFx(true)
		b.taken, b.owe, b.shieldT, b.prot = 0, false, 0, 0
		g.bossBanner(twinPhaseNames[1], "", 2.4)
		g.bossSong(1)
		g.shake = math.Max(g.shake, 0.3)
		g.flash = math.Max(g.flash, 0.25)
		g.snd.Play("boom")
		return
	}
	if b.st == bsMove {
		b.st, b.stT, b.stDur = bsStun, 0, bossStunHit
		b.path = nil
	} else if b.st == bsStun {
		b.stDur = math.Min(b.stDur+0.2, b.stT+bossStunHit+0.6)
	}
	b.prot = bossProtHit
	g.twinAfterHit()
}

// twinAfterHit: the reactions of boss_react.go, but in phase 1 his teleport is the swap with the twin (never in the middle
// of an attack: it waits for it to end).
func (g *Game) twinAfterHit() {
	b := g.boss
	tw := b.tw
	tw.hitsSwap++
	if tw.fase == 1 && tw.hitsSwap >= twinSwapHits && !tw.down[tw.other()] && (b.st == bsMove || b.st == bsStun || b.st == bsFlee) {
		g.twinSwap()
		return
	}
	g.bossAfterHit()
}

// twinSwap: the one on the floor dissolves, the other takes his place (the teleport machinery; the identity changes while he
// is hidden). The one who leaves is in the booth.
func (g *Game) twinSwap() {
	b := g.boss
	tw := b.tw
	g.bossStartTele()
	b.owe, b.prevKind, b.lastKind = false, b.lastKind, rkTele
	tw.swapping, tw.flipped = true, false
	tw.hitsSwap, tw.actT = 0, 0
	tw.fx = nil
	tw.fxT = 2.2
	g.burst(Vec{b.def.home.X, b.def.home.Y - 24}, 16, 70, rgb(0x8cd8ff), 0.7, 3, -20)
}

// twinTeleHook: called by bossTeleTick: the identity flips at the middle of the smoke.
func (g *Game) twinTeleHook() {
	b := g.boss
	tw := b.tw
	if tw.swapping && !tw.flipped && b.stT >= bossTeleDis {
		tw.flipped = true
		tw.act = 1 - tw.act
		b.hp, b.maxHP = tw.hp[tw.act], tw.max[tw.act]
		if b.dj != nil {
			b.dj.cs = tw.cs[tw.act]
		}
		tw.swaps++
		g.bossBanner(twinNames[tw.act]+" SALE A PISTA", "", 2)
	}
	if tw.swapping && b.st != bsTele {
		tw.swapping = false
	}
}

// twinMainDown: the DJ the machine drives has no life left.
func (g *Game) twinMainDown() {
	b := g.boss
	tw := b.tw
	tw.down[tw.act] = true
	tw.hp[tw.act] = 0
	g.points += g.killVal(200)
	if tw.fase == 1 {
		if !tw.down[tw.other()] {
			g.twinSwap() // his twin takes over; he stays slumped in the booth
			g.bossBanner(twinNames[tw.act]+" CAE", "Queda su gemelo", 2.6)
			return
		}
		g.twinFall()
		return
	}
	if tw.down[tw.other()] {
		g.twinWin()
		return
	}
	tw.deadT = 0
	b.clearFx(true)
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.4)
	g.burst(Vec{b.pos.X, b.pos.Y - 30}, 30, 110, rgb(0xf0e040), 0.8, 2, 40)
	g.bossBanner(twinNames[tw.act]+" CAE", "Queda su gemelo", 2.6)
}

// twinWin: both are down in phase 2: the party is won.
func (g *Game) twinWin() {
	b := g.boss
	g.bossDown()
	g.bossBanner("¡LOS GEMELOS HAN CAÍDO!", "", 2.8)
	_ = b
}

// twinFall: both are down in phase 1: it looks like the end (the song stops).
func (g *Game) twinFall() {
	b := g.boss
	tw := b.tw
	tw.fall = twinFallT
	tw.fx = nil
	b.clearFx(true)
	b.st, b.stT, b.stDur = bsStun, 0, 99
	b.shieldT, b.prot = 0, 0
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.6)
	g.flash = math.Max(g.flash, 0.4)
	g.bossBanner("¿Se acabó?", "Los dos DJ han caído...", 3)
}

// twinRise: they stand up: phase 2 (the life of each is a share of the life of phase 1).
func (g *Game) twinRise() {
	b := g.boss
	tw := b.tw
	h := int(math.Round(float64(tw.total0/2) * twinP2Frac))
	if h < 1 {
		h = 1
	}
	tw.fase = 2
	tw.fall, tw.rise = 0, twinRiseT
	tw.hp, tw.max, tw.down = [2]int{h, h}, [2]int{h, h}, [2]bool{}
	tw.fx = nil
	tw.pt = twinPartner{from: b.def.home, face: 1, st: ptMove, gap: 2.4}
	spot := g.bossPickSpot()
	tw.pt.to, tw.pt.pos = spot, b.def.home
	b.hp, b.maxHP = tw.hp[tw.act], tw.max[tw.act]
	b.ph = 2
	b.st, b.stT, b.gap = bsMove, 0, 1.4
	b.path = nil
	b.taken, b.owe = 0, false
	g.bossSong(2)
	g.bossBanner(twinPhaseNames[2], "Ahora atacan juntos", 3)
	g.snd.Play("boom")
	g.shake = math.Max(g.shake, 0.4)
	g.flash = math.Max(g.flash, 0.3)
	g.burst(Vec{b.pos.X, b.pos.Y - 20}, 24, 100, rgb(0xf0e6d0), 0.7, 2, 60)
}

// twinJumpPhase2: straight to phase 2 (DEBUG, the demo and the tests): the fall is skipped.
func (g *Game) twinJumpPhase2() {
	b := g.boss
	tw := b.tw
	tw.down = [2]bool{true, true}
	tw.hp = [2]int{}
	b.phase, b.air = bpFight, false
	if b.pos == (Vec{}) || dist(b.pos, b.def.home) < 4 {
		b.pos = b.def.land
	}
	g.twinRise()
}

// ---- every frame ------------------------------------------------------------------------------------------------------

// twinTick: called by bossFight after the projectiles; true when the machine of the boss must not run this frame.
func (g *Game) twinTick(dt float64) bool {
	b := g.boss
	tw := b.tw
	g.twinTeleHook()
	if tw.fall > 0 {
		tw.fall -= dt
		b.st, b.stT = bsStun, 0
		if tw.fall <= 0 {
			g.twinRise()
		}
		return true
	}
	if tw.rise > 0 {
		tw.rise -= dt
		u := math.Min(1, 1-tw.rise/twinRiseT)
		tw.pt.pos = Vec{tw.pt.from.X + (tw.pt.to.X-tw.pt.from.X)*u, tw.pt.from.Y + (tw.pt.to.Y-tw.pt.from.Y)*u}
		if tw.rise <= 0 {
			tw.pt.pos = tw.pt.to
			g.snd.Play("thud")
			g.burst(Vec{tw.pt.pos.X, tw.pt.pos.Y - 2}, 22, 100, rgb(0xf0e6d0), 0.6, 2, 60)
			for _, pl := range g.players() {
				if !pl.dead && dist(pl.pos, tw.pt.pos) < 36 {
					g.bossPush(pl, tw.pt.pos, 30)
				}
			}
		}
		b.st, b.stT = bsMove, 0
		b.gap = math.Max(b.gap, 1.2)
		return true
	}
	tw.actT += dt
	if tw.fase == 1 {
		// the swap is due (time, or the blows taken in the middle of an attack): as soon as he is free
		if b.st == bsMove && (tw.actT >= twinSwapT || tw.hitsSwap >= twinSwapHits) && !tw.down[tw.other()] && !tw.swapping {
			g.twinSwap()
			return true
		}
		if !tw.down[tw.other()] && !tw.swapping {
			g.twinBoothTick(dt)
		}
		return false
	}
	g.twinPartnerTick(dt)
	if tw.down[tw.act] {
		tw.deadT += dt
		return true
	}
	return false
}

// twinBoothTick: the DJ in the booth plays: a spotlight or a laser every twinFxGap s, and the effects that are on.
func (g *Game) twinBoothTick(dt float64) {
	b := g.boss
	tw := b.tw
	a := b.def.arena
	k := g.bossSpeedK()
	tw.fxT -= dt
	if tw.fxT <= 0 && len(tw.fx) < 3 {
		gap := twinFxGap
		if b.ph >= 1 {
			gap = 3.2
		}
		tw.fxT = gap
		tw.fxN++
		tg := g.bossNearTarget(b.def.home)
		if tg != nil {
			if tw.fxN%2 == 1 { // a spotlight enters from the side of the arena along the row of a player
				side := 1.0
				if tg.pos.X > a.X+a.W/2 {
					side = -1
				}
				x := a.X + 4
				if side < 0 {
					x = a.X + a.W - 4
				}
				tw.fx = append(tw.fx, &twinFx{kind: 0, pos: Vec{x, clampF(tg.pos.Y, a.Y+20, a.Y+a.H-10)}, vel: Vec{side * twinSpotV * k, 0}})
			} else { // a laser through the line where a player stands now
				v := tw.fxN%4 == 0
				at := tg.pos.Y
				if v {
					at = tg.pos.X
				}
				tw.fx = append(tw.fx, &twinFx{kind: 1, vertical: v, at: at})
			}
			g.snd.Play("whoosh")
		}
	}
	keep := tw.fx[:0]
	for _, f := range tw.fx {
		f.t += dt
		live := true
		switch f.kind {
		case 0:
			if f.t >= twinSpotWarm {
				f.pos.X += f.vel.X * dt
				f.pos.Y += f.vel.Y * dt
				for _, pl := range g.bossTargets() {
					if dist(pl.pos, f.pos) < twinSpotR {
						g.bossHurt(pl, f.pos, twAtkSpot)
					}
				}
			}
			live = f.pos.X > a.X-30 && f.pos.X < a.X+a.W+30
		case 1:
			warn := twinLaserW + func() float64 {
				if g.bossEasy() {
					return bossEasyWarn
				}
				return 0
			}()
			if f.t >= warn && f.t < warn+twinLaserHit {
				for _, pl := range g.bossTargets() {
					c := pl.pos.Y
					if f.vertical {
						c = pl.pos.X
					}
					if math.Abs(c-f.at) < twinLaserR {
						g.bossHurt(pl, pl.pos, twAtkLaser)
					}
				}
			}
			live = f.t < warn+twinLaserHit+0.1
		}
		if live {
			keep = append(keep, f)
		}
	}
	tw.fx = keep
}

// twinLaserWarn: the warning of a booth laser (seconds).
func (g *Game) twinLaserWarn() float64 {
	if g.bossEasy() {
		return twinLaserW + bossEasyWarn
	}
	return twinLaserW
}

// ---- the twin on the floor (phase 2) ---------------------------------------------------------------------------------

func (g *Game) twinPartnerTick(dt float64) {
	b := g.boss
	tw := b.tw
	pt := &tw.pt
	if tw.down[tw.other()] {
		pt.deadT += dt
		return
	}
	for _, f := range []*float64{&pt.flash, &pt.prot, &pt.armor} {
		if *f > 0 {
			*f -= dt
		}
	}
	pt.moving = false
	// the combined attack: he winds up his own charge when the other one winds up an attack
	if b.st == bsWind && b.stT < 0.1 && pt.st == ptMove && !tw.down[tw.act] {
		g.twinPartnerWind()
	}
	if p := g.nearestPlayer(pt.pos); p != nil && pt.st != ptDash {
		if p.pos.X > pt.pos.X+2 {
			pt.face = 1
		} else if p.pos.X < pt.pos.X-2 {
			pt.face = -1
		}
	}
	switch pt.st {
	case ptMove:
		pt.gap -= dt
		if pt.gap <= 0 {
			g.twinPartnerWind()
			return
		}
		g.twinChase(dt)
	case ptWind:
		pt.stT += dt
		w := g.twinDashWarn()
		if pt.stT < w*twinDashLock {
			if p := g.bossNearTarget(pt.pos); p != nil {
				pt.tgt = bossLow(p.pos)
			}
		}
		if pt.stT >= w {
			pt.st, pt.stT = ptDash, 0
			pt.from = pt.pos
			dir := Vec{pt.tgt.X - pt.pos.X, pt.tgt.Y - pt.pos.Y}
			n := math.Max(1, math.Hypot(dir.X, dir.Y))
			dir = Vec{dir.X / n, dir.Y / n}
			to := pt.pos
			for s := 4.0; s <= n+twinDashSpd; s += 4 {
				q := Vec{pt.pos.X + dir.X*s, pt.pos.Y + dir.Y*s}
				if !g.lvl.Free(q) || g.lvl.SolidP(q.X, q.Y) || !b.def.arena.Has(q.X, q.Y) || q.Y < bossMinY-0.5 {
					break
				}
				to = q
			}
			pt.to = to
			pt.hurt = [2]bool{}
			g.snd.Play("whoosh")
		}
	case ptDash:
		pt.stT += dt
		u := math.Min(1, pt.stT/twinDashT)
		pt.pos = Vec{pt.from.X + (pt.to.X-pt.from.X)*u, pt.from.Y + (pt.to.Y-pt.from.Y)*u}
		for _, pl := range g.bossTargets() {
			i := g.playerIndex(pl)
			if !pt.hurt[i] && dist(pl.pos, pt.pos) < twinDashR {
				pt.hurt[i] = true
				g.bossHurt(pl, pt.pos, twAtkDash)
			}
		}
		if u >= 1 {
			pt.st, pt.stT = ptStun, 0
			g.snd.Play("thud")
			g.burst(Vec{pt.pos.X, pt.pos.Y - 4}, 14, 80, rgb(0xf0e6d0), 0.5, 2, 60)
		}
	case ptStun:
		pt.stT += dt
		if pt.stT >= twinDashStun {
			pt.st, pt.stT, pt.gap = ptMove, 0, 2.4
			pt.path = nil
			if pt.owe {
				g.twinPartnerRun()
			}
		}
	case ptFlee:
		pt.stT += dt
		moved := false
		if len(pt.path) > 0 {
			moved, _ = follow(&pt.pos, new(Dir), &pt.path, bossFleeSpeed, dt)
		}
		if moved {
			pt.walk += dt * 9
			pt.moving = true
		}
		if !moved || pt.stT >= bossFleeMax || dist(pt.pos, pt.to) < 6 {
			pt.st, pt.stT, pt.gap = ptMove, 0, math.Max(pt.gap, 1.2)
			pt.path = nil
		}
	}
}

func (g *Game) twinDashWarn() float64 {
	if g.bossEasy() {
		return twinDashWarn + bossEasyWarn
	}
	return twinDashWarn
}

func (g *Game) twinPartnerWind() {
	pt := &g.boss.tw.pt
	pt.st, pt.stT = ptWind, 0
	pt.path = nil
	if p := g.bossNearTarget(pt.pos); p != nil {
		pt.tgt = bossLow(p.pos)
	}
	g.snd.Play("whoosh")
}

func (g *Game) twinChase(dt float64) {
	pt := &g.boss.tw.pt
	p := g.nearestPlayer(pt.pos)
	if p == nil || p.dead {
		return
	}
	if len(pt.path) == 0 {
		pt.vel = Vec{}
	}
	pt.rep -= dt
	if pt.rep <= 0 || len(pt.path) == 0 {
		pt.rep = 0.4
		pt.path = g.lvl.Path(pt.pos, bossLow(p.pos))
		for i := range pt.path {
			pt.path[i] = bossLow(pt.path[i])
		}
	}
	if dist(pt.pos, p.pos) < 22 {
		return
	}
	if m, _ := followIce(&pt.pos, &pt.vel, new(Dir), &pt.path, bossSpeed, dt); m {
		pt.walk += dt * 5
		pt.moving = true
	}
}

// twinVulnerable: the twin on the floor can be hit now.
func (t *twinState) partnerVulnerable() bool {
	return t.fase == 2 && t.canHit() && !t.down[t.other()] && t.pt.prot <= 0
}

// twinPartnerRun: the twin of phase 2 runs to another place (he never teleports: one of the two can always be reached).
func (g *Game) twinPartnerRun() {
	pt := &g.boss.tw.pt
	pt.owe = false
	pt.to = g.bossFleeSpot(pt.pos)
	pt.path = g.lvl.Path(pt.pos, pt.to)
	for i := range pt.path {
		pt.path[i] = bossLow(pt.path[i])
	}
	pt.st, pt.stT = ptFlee, 0
}

// twinPartnerReact: every few blows the twin shoves and runs (in the middle of his charge he shoves and runs later).
func (g *Game) twinPartnerReact() {
	pt := &g.boss.tw.pt
	pt.taken = 0
	g.bossShove(pt.pos)
	switch pt.st {
	case ptWind, ptDash:
		pt.owe, pt.prot = true, bossShoveProt
	case ptFlee:
	default:
		g.twinPartnerRun()
	}
}

// twinStab: a blow on the twin on the floor (called by bossStab); true when it landed on him (or sparked on his armour).
func (g *Game) twinStab(p *Player) bool {
	b := g.boss
	tw := b.tw
	if tw.fase != 2 || tw.down[tw.other()] || dist(p.pos, tw.pt.pos) >= bossHitR || b.phase != bpFight {
		return false
	}
	pt := &tw.pt
	if !tw.partnerVulnerable() {
		pt.armor = 0.25
		g.snd.Play("thud")
		g.burst(Vec{pt.pos.X, pt.pos.Y - 36}, 5, 50, rgb(0xb0e0ff), 0.3, 2, 0)
		return true
	}
	o := tw.other()
	tw.hp[o]--
	pt.hits++
	pt.flash = 0.16
	b.hitsDone++
	g.twinHitFx(pt.pos)
	if tw.hp[o] <= 0 {
		tw.hp[o], tw.down[o] = 0, true
		pt.deadT = 0
		g.points += g.killVal(200)
		if tw.down[tw.act] {
			// the last one is the twin: the boss body (b.pos) takes his place for the fall
			tw.act = o
			b.pos = pt.pos
			if b.dj != nil {
				b.dj.cs = tw.cs[o]
			}
			g.twinWin()
			return true
		}
		g.snd.Play("boom")
		g.burst(Vec{pt.pos.X, pt.pos.Y - 30}, 30, 110, rgb(0xf0e040), 0.8, 2, 40)
		g.bossBanner(twinNames[o]+" CAE", "Queda su gemelo", 2.6)
		return true
	}
	if pt.st == ptMove {
		pt.st, pt.stT = ptStun, twinDashStun-bossStunHit
		pt.path = nil
	}
	pt.prot = bossProtHit
	pt.taken++
	need := bossNeedMin
	if g.is2P() {
		need++
	}
	if pt.taken >= need && pt.st != ptFlee {
		g.twinPartnerReact()
	}
	return true
}

// ---- drawing ----------------------------------------------------------------------------------------------------------

// twinBody: a DJ of the pair at scale 2 (the same look as drawBossBody).
func (g *Game) twinBody(dst *ebiten.Image, cs *CharSet, pos Vec, face float64, anim int, ph float64, lift float64, flash, armor bool, alpha float64) {
	const sc = 2.0
	x, y := g.wx(pos.X), g.wy(pos.Y)
	fillShadow(dst, x, y, sc*(1-0.25*math.Min(1, lift/70)))
	dir := DirDown
	if anim == AnimWalk {
		dir = DirRight
		if face < 0 {
			dir = DirLeft
		}
	}
	img, flip := cs.img(anim, dir, ph)
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(math.Round(x), math.Round(y-lift))
	switch {
	case flash:
		op.ColorScale.Scale(2.2, 1.9, 1.8, 1)
	case armor:
		op.ColorScale.Scale(0.7, 1.0, 1.5, 1)
	}
	op.ColorScale.ScaleAlpha(float32(math.Max(0, math.Min(1, alpha))))
	dst.DrawImage(img, op)
	g.hudTouch(x-26, y-92, x+26, y)
	if alpha > 0.5 {
		g.drawBossHeadphones(dst, x, y-lift, anim)
	}
}

// twinBooth: the DJ in the booth, at scale 1 (like the seated one).
func (g *Game) twinBooth(dst *ebiten.Image, idx int, x float64, slump bool) {
	tw := g.boss.tw
	pos := g.boss.def.home
	anim, ph := AnimDJ, g.time*4
	if slump {
		anim, ph = AnimTired, g.time*1.5
	}
	img, flip := tw.cs[idx].img(anim, DirDown, ph)
	op := &ebiten.DrawImageOptions{}
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(charW, 0)
	}
	op.GeoM.Translate(-charCX, -charBase)
	if slump {
		op.ColorScale.Scale(0.6, 0.6, 0.7, 1)
	}
	op.GeoM.Translate(math.Round(g.wx(x)), math.Round(g.wy(pos.Y)))
	dst.DrawImage(img, op)
}

// twinItems: what the pair draws among the people (called by skiItems).
func (g *Game) twinItems(screen *ebiten.Image, items []drawItem) []drawItem {
	b := g.boss
	tw := b.tw
	home := b.def.home
	switch {
	case b.phase == bpSeated:
		items = append(items, drawItem{home.Y + 0.05, func() { g.twinBooth(screen, 1, home.X+26, false) }})
		return items
	case b.phase < bpJump || b.phase >= bpDone:
		return items
	}
	if tw.fase == 1 || tw.fall > 0 {
		o := tw.other()
		if tw.fall > 0 {
			o = 1 - tw.act // the other one is slumped on the desk
		}
		items = append(items, drawItem{home.Y + 0.05, func() { g.twinBooth(screen, o, home.X, tw.down[o]) }})
	}
	if tw.fase == 2 && (!tw.down[tw.other()] || tw.pt.deadT < twinFadeT) {
		pt := &tw.pt
		items = append(items, drawItem{pt.pos.Y + 0.05, func() {
			anim, ph := AnimIdle, g.time*1.3
			lift, alpha := 0.0, 1.0
			switch {
			case tw.rise > 0:
				anim, ph = AnimCheer, g.time*6
				lift = 70 * math.Sin(math.Pi*math.Min(1, 1-tw.rise/twinRiseT))
			case tw.down[tw.other()]:
				anim, ph = AnimTired, g.time*2
				alpha = 1 - pt.deadT/twinFadeT
			case pt.st == ptWind:
				anim, ph = AnimCrouch, g.time*3
			case pt.st == ptDash:
				anim, ph = AnimPunch, g.time*9
			case pt.st == ptStun:
				anim, ph = AnimTired, g.time*2
			case pt.st == ptFlee || pt.moving:
				anim, ph = AnimWalk, pt.walk
			}
			g.twinBody(screen, tw.cs[tw.other()], pt.pos, pt.face, anim, ph, bossLift(pt.pos.Y, lift), pt.flash > 0, pt.armor > 0, alpha)
			if pt.st == ptStun && !tw.down[tw.other()] {
				x, y := g.wx(pt.pos.X), g.wy(pt.pos.Y)
				for i := 0; i < 3; i++ {
					a := g.time*5 + float64(i)*2*math.Pi/3
					fillRect(screen, math.Round(x+math.Cos(a)*16-2), math.Round(y-86+math.Sin(a)*5), 4, 4, bossGold)
				}
			}
		}})
	}
	items = append(items, drawItem{13, func() { g.twinFloor(screen) }})
	if len(tw.fx) > 0 {
		items = append(items, drawItem{9000, func() { g.twinBeams(screen) }})
	}
	return items
}

// twinFloor: the warnings (spotlight entry, laser line, charge) and the coloured lights, on the floor under the people.
func (g *Game) twinFloor(dst *ebiten.Image) {
	b := g.boss
	tw := b.tw
	a := b.def.arena
	if tw.fase == 1 && !tw.down[tw.other()] && tw.fall <= 0 && !tw.swapping { // harmless coloured lights
		cols := []uint32{0xe83aa8, 0x18d8e8, 0xf0c030, 0x3aff6a}
		for i := 0; i < 4; i++ {
			c := cols[(int(g.time*2)+i)%4]
			fillRect(dst, g.wx(a.X)+float64(i)*a.W/4, g.wy(a.Y), a.W/4, a.H, rgba(c, 16))
		}
	}
	for _, f := range tw.fx {
		switch f.kind {
		case 0:
			if f.t < twinSpotWarm { // pale ring and an arrow: where it comes in and where it goes
				al := uint8(70 + 60*math.Abs(math.Sin(g.time*10)))
				for ang := 0.0; ang < 2*math.Pi; ang += 0.2 {
					g.bossDot(dst, f.pos.X+math.Cos(ang)*twinSpotR, f.pos.Y+math.Sin(ang)*twinSpotR*0.8, rgba(0xfff0a0, al))
				}
				dirx := 1.0
				if f.vel.X < 0 {
					dirx = -1
				}
				for k := 1; k <= 6; k++ {
					g.bossDot(dst, f.pos.X+dirx*float64(k)*14, f.pos.Y, rgba(0xfff0a0, al))
				}
			}
		case 1:
			warn := g.twinLaserWarn()
			if f.t < warn && int(f.t*10)%2 == 0 { // blinking line
				if f.vertical {
					for y := a.Y; y < a.Y+a.H; y += 6 {
						g.bossDot(dst, f.at, y, rgba(0xff3a2a, 220))
					}
				} else {
					for x := a.X; x < a.X+a.W; x += 6 {
						g.bossDot(dst, x, f.at, rgba(0xff3a2a, 220))
					}
				}
			}
		}
	}
	pt := &tw.pt
	if tw.fase == 2 && pt.st == ptWind && !tw.down[tw.other()] {
		w := g.twinDashWarn()
		k := math.Min(1, pt.stT/w)
		n := math.Max(1, dist(pt.pos, pt.tgt))
		for s := 0.0; s < n; s += 6 {
			g.bossDot(dst, pt.pos.X+(pt.tgt.X-pt.pos.X)*s/n, pt.pos.Y+(pt.tgt.Y-pt.pos.Y)*s/n, rgba(0xff3a2a, 150))
		}
		g.bossRing(dst, pt.tgt, 22, k, pt.stT >= w*twinDashLock)
	}
}

// twinBeams: the bright part (over everybody): spotlights and the beams of the lasers, and the cone of light from the booth.
func (g *Game) twinBeams(dst *ebiten.Image) {
	b := g.boss
	tw := b.tw
	a := b.def.arena
	for _, f := range tw.fx {
		switch f.kind {
		case 0:
			if f.t < twinSpotWarm {
				continue
			}
			hx0, hy0 := g.wx(b.def.home.X), g.wy(b.def.home.Y)-50
			x, y := g.wx(f.pos.X), g.wy(f.pos.Y)
			for s := 0.0; s < 1; s += 0.04 { // the beam from the booth
				fillRect(dst, math.Round(hx0+(x-hx0)*s)-1, math.Round(hy0+(y-hy0)*s)-1, 3, 3, rgba(0xfff0a0, 70))
			}
			r := twinSpotR
			for dy := -r * 0.8; dy <= r*0.8; dy++ {
				w := math.Floor(math.Sqrt(math.Max(0, 1-dy*dy/(r*r*0.64))) * r)
				fillRect(dst, x-w, y+dy, 2*w+1, 1, rgba(0xfff0a0, 150))
			}
			g.hudTouch(x-r, y-r, x+r, y+r)
		case 1:
			warn := g.twinLaserWarn()
			if f.t < warn || f.t >= warn+twinLaserHit {
				continue
			}
			if f.vertical {
				fillRect(dst, g.wx(f.at)-4, g.wy(a.Y), 8, a.H, rgba(0xff2a3a, 150))
				fillRect(dst, g.wx(f.at)-1, g.wy(a.Y), 3, a.H, rgb(0xffffff))
			} else {
				fillRect(dst, g.wx(a.X), g.wy(f.at)-4, a.W, 8, rgba(0xff2a3a, 150))
				fillRect(dst, g.wx(a.X), g.wy(f.at)-1, a.W, 3, rgb(0xffffff))
			}
		}
	}
}

// drawTwinBar: one bar per DJ, side by side, centred at the top.
func (g *Game) drawTwinBar(dst *ebiten.Image) {
	b := g.boss
	tw := b.tw
	const bw, gap = 236.0, 16.0
	x0 := math.Round((screenW - (2*bw + gap)) / 2)
	fillRect(dst, x0-12, bossBarY, 2*bw+gap+24, 62, rgba(0x05070e, 215))
	fillRect(dst, x0-12, bossBarY, 2*bw+gap+24, 1, rgba(0xe83aa8, 220))
	cols := [2][2]color.RGBA{{rgb(0x3aa8e8), rgb(0x8cd8ff)}, {rgb(0xd83a3a), rgb(0xff8a70)}}
	for i := 0; i < 2; i++ {
		x := x0 + float64(i)*(bw+gap)
		n := maxI(tw.max[i], 1)
		sg := 2.0
		if n > 20 {
			sg = 1
		}
		sw := math.Floor((bw - sg*float64(n-1)) / float64(n))
		g.drawText(dst, twinNames[i], x, bossBarY+6, rgb(0xf8c8f0), 1)
		cnt := itoa(maxI(tw.hp[i], 0)) + "/" + itoa(n)
		g.drawText(dst, cnt, x+bw-g.textW(cnt, 1), bossBarY+6, rgb(0xf0e0a0), 1)
		for k := 0; k < n; k++ {
			c := rgb(0x2a1238)
			if k < tw.hp[i] {
				c = cols[i][0]
				if i == tw.act && b.flash > 0 {
					c = rgb(0xfff0c0)
				}
			}
			fillRect(dst, x+float64(k)*(sw+sg), bossBarY+22, sw, 12, c)
			if k < tw.hp[i] {
				fillRect(dst, x+float64(k)*(sw+sg), bossBarY+22, sw, 3, cols[i][1])
			}
		}
		st := "EN CABINA"
		switch {
		case tw.down[i]:
			st = "K.O."
		case tw.fase == 2 || i == tw.act:
			st = "EN PISTA"
		}
		s := tr(st)
		g.drawText(dst, s, x+math.Round((bw-g.textW(s, 1))/2), bossBarY+38, rgb(0xd8d0e8), 1)
	}
	for i := 0; i < 2; i++ { // the phase: two pips
		c := rgb(0x3a2a48)
		if i < tw.fase {
			c = bossGold
		}
		fillRect(dst, math.Round(screenW/2-15)+float64(i)*16, bossBarY+52, 14, 4, c)
	}
}
