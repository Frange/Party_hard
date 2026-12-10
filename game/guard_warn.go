package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// 1.9.212: the FIRST touch of a security guard only PUSHES the player and warns him; the SECOND one is the beating of
// always. The warning is per player and lasts the whole party (Player.guardWarned: the players are made again by every
// loadLevel), shown by a red "!" over his head. After the push he has guardSafeTime seconds in which no guard can see
// or touch him, and the guards around him go back to their post. The push is a short slide made of small steps with the
// walls and solids of the player, so it never goes through them. The VIP staff keep their own ladder (vipwarn.go).
// ---------------------------------------------------------------------------

const (
	guardSafeTime  = 2.0  // seconds without being seen or touched after the push
	guardShoveTime = 0.2  // the slide
	guardShoveDist = 32.0 // ...and how far it goes with nothing in the way
	guardNearCalm  = 90.0 // the guards chasing within this distance of the pushed player give up
	guardCalmWait  = 2.5  // seconds they stand before going on with their round
)

const guardWarnSay = "¡Primer aviso! La próxima vez, paliza"

// guardTouch: a chasing guard has the current player (g.p) at arm's length.
func (g *Game) guardTouch(gd *Guard) {
	p := g.p
	if p.dead || p.guardSafeT > 0 {
		return
	}
	if p.guardWarned || g.safeFrom(p) { // (the immune player: the beating that does nothing, as always)
		gd.state = gdBeat
		g.snd.Play("thud")
		g.die("Los guardias de seguridad te han dado una paliza")
		return
	}
	p.guardWarned, p.guardSafeT = true, guardSafeTime
	dx, dy := p.pos.X-gd.pos.X, p.pos.Y-gd.pos.Y
	d := math.Hypot(dx, dy)
	if d < 0.01 {
		v := dirVec(gd.dir)
		dx, dy, d = v.X, v.Y, 1
	}
	p.shoveT = guardShoveTime
	p.shove = Vec{dx / d * guardShoveDist / guardShoveTime, dy / d * guardShoveDist / guardShoveTime}
	p.danceT = 0
	p.vel = Vec{}
	for _, o := range g.guards {
		if o.dead || (o.state != gdChase && o.state != gdReact) || dist(o.pos, p.pos) > guardNearCalm {
			continue
		}
		o.state, o.timer, o.path, o.sight, o.chaseT, o.lost = gdWait, guardCalmWait, nil, 0, 0, 0
	}
	gd.state, gd.timer, gd.path, gd.sight = gdWait, guardCalmWait, nil, 0
	gd.icon, gd.iconT = "¡Largo de aquí!", 1.8
	g.say(guardWarnSay)
	g.snd.Play("thud")
	g.shake = 0.25
	g.burst(Vec{p.pos.X, p.pos.Y - 14}, 8, 50, rgb(0xd8d0c0), 0.4, 2, 120)
}

// guardShoveTick (top of updatePlayer): the margin runs out and the slide moves him. true = he is still being pushed.
func (g *Game) guardShoveTick(p *Player, dt float64) bool {
	if p.guardSafeT > 0 {
		p.guardSafeT -= dt
	}
	if p.shoveT <= 0 {
		return false
	}
	step := math.Min(dt, p.shoveT)
	p.shoveT -= dt
	dx, dy := p.shove.X*step, p.shove.Y*step
	n := int(math.Ceil(math.Hypot(dx, dy) / 2)) // steps of 2 px at most: no wall is jumped over
	for i := 0; i < n; i++ {
		if nx := p.pos.X + dx/float64(n); !g.lvl.SolidP(nx, p.pos.Y) {
			p.pos.X = nx
		}
		if ny := p.pos.Y + dy/float64(n); !g.lvl.SolidP(p.pos.X, ny) {
			p.pos.Y = ny
		}
	}
	p.moving = false
	return true
}

// drawGuardWarns: the red "!" over every player who has had his warning.
func (g *Game) drawGuardWarns(dst *ebiten.Image) {
	if g.mode != ModePlay || g.lvl == nil {
		return
	}
	sc := g.charSc
	if sc <= 0 {
		sc = 1
	}
	for _, p := range g.players() {
		if p == nil || !p.guardWarned || p.dead || p.hidden {
			continue
		}
		x := math.Round(g.wx(p.pos.X))
		y := math.Round(g.wy(p.pos.Y) - 46*sc - 32) // above the sprint bar and the use labels' feet
		g.bigText(dst, "!", x, math.Max(16, y), rgb(0xff2a1a), rgb(0x20100a), 2)
	}
}
