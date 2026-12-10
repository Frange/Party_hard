package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// The four attacks of Satan (v1.9.1). Every one has its wind-up with a yellow mark on the floor (so the player can see where
// it will land and walk out of it) and a recovery in which he is helpless (the player's window to hit him):
//   claw   (atkClaw)   : the blow of always, close by: a red ring where the claw will fall.
//   charge (atkCharge) : he bows his head and dashes in a straight line (a red lane shows the way, fixed at the start).
//   fan    (atkFan)    : he breathes a fan of fire (a red cone shows the angle and the range, fixed at the start).
//   rain   (atkRain)   : he raises his arms and balls of fire fall around the player (one red ring per ball, each with its
//                        own countdown).
// He never repeats the previous attack and picks among the ones that make sense for the distance. A hit does what any
// hit of hell does: skeleton the first time, death the second, 2 s of immunity in between (hellHitFrom).
// ---------------------------------------------------------------------------

const (
	atkClaw = iota
	atkCharge
	atkFan
	atkRain
	atkKinds
)

const (
	hellChargeLen   = 190.0 // the longest dash
	hellChargeSpeed = 210.0
	hellChargeHitR  = 20.0
	hellChargeLane  = 13.0 // half width of the red lane
	hellFanR        = 96.0 // range of the fan of fire
	hellFanHalf     = 0.5  // half angle of the fan (radians)
	hellFanT        = 0.8  // how long the fire lasts
	hellDropR       = 22.0 // radius of a ball of fire
	hellDropN       = 6    // balls per rain
	hellRainT       = 0.4  // the cast of the rain (the balls fall on their own afterwards)
)

// the wind-up (telegraph) and the recovery (the player's window) of each attack
var (
	hellWindDur    = [atkKinds]float64{hellWindT, 0.95, 0.85, 0.95}
	hellRecoverDur = [atkKinds]float64{hellRecoverT, 1.7, 1.4, 1.5}
)

type hellDrop struct {
	pos   Vec
	t, t0 float64 // countdown to the impact / how long it started with
}

func (g *Game) hellRand() float64 { return hellDice().Float64() }

// hellPickAttack: which attack to start now (none when he is too far or sees nothing).
func (g *Game) hellPickAttack() (int, bool) {
	h, p := g.hell, g.p
	if h.v2.on {
		return g.v2Pick()
	}
	d := dist(h.pos, p.pos)
	var cand []int
	switch {
	case d < hellReach+4:
		cand = []int{atkClaw, atkFan}
	case d < 110:
		cand = []int{atkFan, atkCharge, atkRain}
	case d < 260 && g.lvl.LOS(h.pos, p.pos):
		cand = []int{atkCharge, atkRain}
	default:
		return 0, false
	}
	if h.kind == 1 {
		cand = satanessCands(cand)
	}
	if len(cand) > 1 {
		k := 0
		for _, c := range cand {
			if c != h.lastAtk {
				cand[k] = c
				k++
			}
		}
		cand = cand[:k]
	}
	return cand[int(g.hellRand()*float64(len(cand)))%len(cand)], true
}

// hellStartAttack begins the wind-up of attack at: it fixes where it will land.
func (g *Game) hellStartAttack(at int) {
	h, p := g.hell, g.p
	h.atk, h.lastAtk = at, at
	if g.hell.b2 != nil { // two players: now it is the other one's turn
		g.hell.atkTurn, g.hell.atkTurnT = 1-h.kind, 0
	}
	h.sb, h.sbT = sbWind, 0
	d := math.Max(1, dist(p.pos, h.pos))
	u := Vec{(p.pos.X - h.pos.X) / d, (p.pos.Y - h.pos.Y) / d}
	h.aim = u
	g.hellFaceTo(p.pos)
	switch at {
	case atkClaw:
		h.lock = Vec{h.pos.X + u.X*22, h.pos.Y + u.Y*22}
	case atkCharge:
		h.lock = h.pos
		for i := 4.0; i <= hellChargeLen; i += 4 {
			np := Vec{h.pos.X + u.X*i, h.pos.Y + u.Y*i}
			if !g.lvl.Free(np) || np.Y < hellMinY { // the lane ends where he will stop
				break
			}
			h.lock = np
		}
	case atkFan:
		h.lock = Vec{h.pos.X + u.X*hellFanR*0.5, h.pos.Y + u.Y*hellFanR*0.5}
	case atkRain:
		h.lock = p.pos
	default: // the attacks of the improved Satan (hell_v2.go)
		g.v2StartSpecial(at)
	}
	g.snd.Play("alert")
}

// hellBeginStrike: the wind-up is over.
func (g *Game) hellBeginStrike() {
	h := g.hell
	h.sb, h.sbT = sbStrike, 0
	h.lunge0 = h.pos
	if h.v2.on && h.atk < atkKinds {
		h.v2.streak = 0 // he got his turn: the chain of blows is over
	}
	switch h.atk {
	case atkClaw:
		g.snd.Play("thud")
		// the blow lands now, where the ring was
		g.hellEach(func(p *Player) {
			if h.immT <= 0 && !p.dead && dist(p.pos, h.lock) < hellHitR+4 {
				g.hellHitsPlayer()
			}
		})
	case atkCharge:
		g.snd.Play("rex_roar")
	case atkFan:
		g.snd.Play("boom")
	case atkRain:
		g.snd.Play("rex_roar")
		g.hellRainSpawn()
	default:
		g.v2BeginStrike()
	}
}

// hellStrikeUpdate runs the strike of the attack in course; true when it is over.
func (g *Game) hellStrikeUpdate(dt float64) bool {
	h := g.hell
	switch h.atk {
	case atkClaw:
		t := math.Min(1, h.sbT/hellStrikeT)
		k := math.Sin(t * math.Pi)
		np := Vec{h.lunge0.X + (h.lock.X-h.lunge0.X)*0.5*k, h.lunge0.Y + (h.lock.Y-h.lunge0.Y)*0.5*k}
		if g.lvl.Free(np) {
			h.pos = np
		}
		if h.sbT >= hellStrikeT {
			g.shake = math.Max(g.shake, 0.18)
			g.burst(Vec{h.lock.X, h.lock.Y - 2}, 10, 70, rgb(0xff8a1c), 0.5, 2, 200)
			return true
		}
	case atkCharge:
		d := dist(h.pos, h.lock)
		step := hellChargeSpeed * h.v2.speedK() * dt
		if d <= step || h.sbT > 1.3 {
			h.pos = h.lock
			g.shake = math.Max(g.shake, 0.25)
			g.burst(Vec{h.pos.X, h.pos.Y - 4}, 12, 80, rgb(0xff8a1c), 0.5, 2, 200)
			return true
		}
		np := Vec{h.pos.X + h.aim.X*step, h.pos.Y + h.aim.Y*step}
		if g.lvl.Free(np) {
			h.pos = np
		} else {
			h.pos = h.lock
			return true
		}
		h.walk += dt * 14
		g.hellFire(Vec{h.pos.X, h.pos.Y - 6}, 1)
		g.hellEach(func(p *Player) {
			if !p.dead && dist(p.pos, h.pos) < hellChargeHitR {
				g.hellHitFrom(h.pos, false)
			}
		})
	case atkFan:
		// flames along the fan, and the damage of anything inside it
		for i := 0; i < 2; i++ {
			a := math.Atan2(h.aim.Y, h.aim.X) + (g.hellRand()*2-1)*hellFanHalf
			r := 14 + g.hellRand()*(hellFanR-14)
			g.hellFire(Vec{h.pos.X + math.Cos(a)*r, h.pos.Y - 14 + math.Sin(a)*r*0.8}, 2)
		}
		g.hellEach(func(p *Player) {
			if !p.dead && g.hellInFan(p.pos) {
				g.hellHitFrom(h.pos, false)
			}
		})
		if h.sbT >= hellFanT {
			return true
		}
	case atkRain:
		g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*40, h.pos.Y - 50}, 2)
		if h.sbT >= hellRainT {
			return true
		}
	default:
		return g.v2StrikeUpdate(dt)
	}
	return false
}

// hellInFan: is the point inside the fan of fire (range and angle)?
func (g *Game) hellInFan(q Vec) bool {
	h := g.hell
	d := dist(h.pos, q)
	if d > hellFanR || d < 1 {
		return d < 1
	}
	cos := ((q.X-h.pos.X)*h.aim.X + (q.Y-h.pos.Y)*h.aim.Y) / d
	return math.Acos(math.Max(-1, math.Min(1, cos))) <= hellFanHalf
}

// hellRainSpawn: the balls of fire: the first right over the player, the others scattered around; each lands later.
func (g *Game) hellRainSpawn() {
	h, p := g.hell, g.p
	h.drops = h.drops[:0]
	for i := 0; i < hellDropN; i++ {
		pos := p.pos
		if i > 0 {
			a := g.hellRand() * 2 * math.Pi
			r := 26 + g.hellRand()*50
			pos = Vec{p.pos.X + math.Cos(a)*r, p.pos.Y + math.Sin(a)*r*0.7}
			if !g.lvl.Free(pos) {
				pos = Vec{p.pos.X + math.Cos(a)*18, p.pos.Y + math.Sin(a)*14}
				if !g.lvl.Free(pos) {
					continue
				}
			}
		}
		t := hellWarn(1.0 + float64(i)*0.15)
		h.drops = append(h.drops, hellDrop{pos: pos, t: t, t0: t})
	}
}

// hellDropsUpdate: the countdowns of the balls; one that reaches 0 explodes (and hurts whoever is under it).
func (g *Game) hellDropsUpdate(dt float64) {
	h := g.hell
	keep := h.drops[:0]
	for _, d := range h.drops {
		d.t -= dt
		if d.t > 0 {
			keep = append(keep, d)
			continue
		}
		g.snd.Play("thud")
		g.shake = math.Max(g.shake, 0.12)
		g.hellFire(Vec{d.pos.X, d.pos.Y - 4}, 8)
		g.hellEach(func(p *Player) {
			if !p.dead && dist(p.pos, d.pos) < hellDropR {
				g.hellHitFrom(d.pos, false)
			}
		})
	}
	h.drops = keep
}

// ---- drawing: the yellow marks on the floor ---------------------------------------------------------------

// drawHellTelegraph: the mark of the attack that is winding up.
func (g *Game) drawHellTelegraph(dst *ebiten.Image) {
	h := g.hell
	k := math.Min(1, h.sbT/(hellWindOf(h.atk)+h.v2.windExtra()))
	switch h.atk {
	case atkClaw:
		g.drawHellRing(dst, h.lock, hellHitR, h.sbT, k)
	case atkCharge:
		g.drawHellLane(dst, k)
	case atkFan:
		g.drawHellCone(dst, k)
	case atkRain: // the fire gathers over his raised arms; the rings come when the balls are cast
		for i := 0; i < 3; i++ {
			g.hellFire(Vec{h.pos.X + (g.rng.Float64()-0.5)*50, h.pos.Y - 56 - g.rng.Float64()*10}, 1)
		}
	default:
		g.v2Telegraph(dst, k)
	}
}

func (g *Game) drawHellLane(dst *ebiten.Image, k float64) {
	h := g.hell
	n := dist(h.pos, h.lock)
	g.hellWarnLane(dst, h.pos, h.aim, n, hellChargeLane, 0.7, 6, k, h.sbT)
}

// hellWarnLane: a yellow lane from at along u (unit), n long and 2*half wide: base fill, the part that has filled so far,
// and the two edges (dashed, with the dark shade under them); the end line closes it.
func (g *Game) hellWarnLane(dst *ebiten.Image, at, u Vec, n, half, yk, s0, k, t float64) {
	px, py := -u.Y, u.X // perpendicular
	edge := hellWarnEdgeCol(t, k)
	for s := s0; s <= n; s += 3 {
		cx, cy := at.X+u.X*s, at.Y+u.Y*s
		fa := hellWarnFillA(0) * 4 / 5
		if s <= n*k+6 {
			fa = hellWarnFillA(k)
		}
		x0, y0 := math.Round(g.wx(cx-px*half)), math.Round(g.wy(cy-py*half*yk))
		x1, y1 := math.Round(g.wx(cx+px*half)), math.Round(g.wy(cy+py*half*yk))
		for w := 0.0; w <= 1.001; w += 0.125 {
			fillRect(dst, math.Round(x0+(x1-x0)*w), math.Round(y0+(y1-y0)*w), 3, 3, alphaCol(hellWarnFill, fa))
		}
		if int(s/6)%2 == 0 {
			hellWarnDot(dst, x0, y0, edge)
			hellWarnDot(dst, x1, y1, edge)
		}
	}
}

func (g *Game) drawHellCone(dst *ebiten.Image, k float64) {
	h := g.hell
	a0 := math.Atan2(h.aim.Y, h.aim.X)
	edge := hellWarnEdgeCol(h.sbT, k)
	for r := 6.0; r <= hellFanR; r += 3 {
		fa := hellWarnFillA(0) * 4 / 5
		if r <= hellFanR*k+6 {
			fa = hellWarnFillA(k)
		}
		for da := -hellFanHalf; da <= hellFanHalf; da += 0.06 {
			x, y := h.pos.X+math.Cos(a0+da)*r, h.pos.Y+math.Sin(a0+da)*r*0.8
			fillRect(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), 3, 3, alphaCol(hellWarnFill, fa))
		}
	}
	for r := 6.0; r <= hellFanR; r += 3 { // the two sides
		for _, da := range []float64{-hellFanHalf, hellFanHalf} {
			x, y := h.pos.X+math.Cos(a0+da)*r, h.pos.Y+math.Sin(a0+da)*r*0.8
			hellWarnDot(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), edge)
		}
	}
	for da := -hellFanHalf; da <= hellFanHalf; da += 0.05 { // the arc at the end
		x, y := h.pos.X+math.Cos(a0+da)*hellFanR, h.pos.Y+math.Sin(a0+da)*hellFanR*0.8
		hellWarnDot(dst, math.Round(g.wx(x)), math.Round(g.wy(y)), edge)
	}
}

// drawHellMarks: the rings of the falling balls of fire and the rings of the guests' blows.
func (g *Game) drawHellMarks(dst *ebiten.Image) {
	h := g.hell
	for _, d := range h.drops {
		g.drawHellRing(dst, d.pos, hellDropR, d.t, 1-d.t/d.t0)
	}
	for _, a := range h.atkers {
		if h.kind == 0 && a.st == haWind {
			g.drawHellRing(dst, a.lock, hellGuestHitR, a.t, math.Min(1, a.t/hellGuestWindT))
		}
	}
}
