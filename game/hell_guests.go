package game

import "math"

// ---------------------------------------------------------------------------
// The guests of EL INFIERNO behave like guards (v1.9.1): the ones who see the player run to him and try to kill him, at
// most hellMaxAtk at the same time; the rest go on with their party until one of the three falls or gives up and there
// is room. The same rhythm as Satan's claw, so it is fair: they are slower than the player, every blow has a telegraph
// (a red ring on the floor where it will land, hellGuestWindT), a recovery after it (hellGuestRecoverT) and the player is
// immune 2 s after a hit. A blow of a guest does what a blow of Satan does (hellHitFrom): the first turns the player
// into a skeleton, the second kills. The player can kill them as always (it is how Satan is unlocked).
// ---------------------------------------------------------------------------

const (
	hellMaxAtk        = 3     // guests attacking at the same time
	hellGuestSee      = 150.0 // how far a guest sees the player
	hellGuestSpeed    = 40.0  // his run (walk() takes the 0.86 pace off; the player walks 46)
	hellGuestReach    = 22.0  // he stops to wind up when the player is this close
	hellGuestWindT    = 0.65  // the telegraph of his blow
	hellGuestStrikeT  = 0.15
	hellGuestRecoverT = 1.4  // after the blow he cannot attack again
	hellGuestHitR     = 17.0 // radius of the ring of his blow
	hellGuestLose     = 4.0  // seconds without seeing the player and he gives up
	hellGuestCool     = 3.0  // after giving up, seconds before he can be enrolled again
)

const (
	haChase = iota
	haWind
	haStrike
	haRecover
)

// hellAtk: a guest that hunts the player.
type hellAtk struct {
	gu     *Guest
	st     int
	t      float64
	lock   Vec
	unseen float64
	repath float64
}

func (h *hellState) atkOf(gu *Guest) *hellAtk {
	for _, a := range h.atkers {
		if a.gu == gu {
			return a
		}
	}
	return nil
}

// hellPruneAtkers: the dead and the gone do not attack (called every frame of the party).
func (g *Game) hellPruneAtkers() {
	h := g.hell
	keep := h.atkers[:0]
	for _, a := range h.atkers {
		if !a.gu.out() {
			keep = append(keep, a)
		}
	}
	h.atkers = keep
}

// hellGuestUpdate: the hook of updateGuest. True = this guest is hunting the player and took the frame.
func (g *Game) hellGuestUpdate(gu *Guest, dt float64) bool {
	h, p := g.hell, g.p
	if h == nil || !g.isHell() || p == nil || h.phase != hpSeated || gu.out() {
		return false
	}
	defer g.hellAs(p)() // two players: the hits of the one he hunts
	a := h.atkOf(gu)
	if a == nil {
		if len(h.atkers) >= hellMaxAtk || p.dead || p.hidden || h.cool[gu] > g.time {
			return false
		}
		if !g.sees(gu.pos, gu.dir, p.pos, hellGuestSee, -0.35) {
			return false
		}
		a = &hellAtk{gu: gu, st: haChase}
		h.atkers = append(h.atkers, a)
		gu.icon, gu.iconT = "!", 1
		g.snd.Play("alert")
	}
	return g.hellAtkStep(a, dt)
}

// hellAtkStep runs one frame of an attacker; false = he gave up and returns to the party.
func (g *Game) hellAtkStep(a *hellAtk, dt float64) bool {
	h, p, gu := g.hell, g.p, a.gu
	a.t += dt
	gu.moving = false
	if p.dead {
		g.hellDropAtk(a)
		return false
	}
	d := dist(gu.pos, p.pos)
	switch a.st {
	case haChase:
		if g.sees(gu.pos, gu.dir, p.pos, hellGuestSee*1.5, -2) && !p.hidden {
			a.unseen = 0
		} else {
			a.unseen += dt
			if a.unseen > hellGuestLose {
				g.hellDropAtk(a)
				return false
			}
		}
		if d < hellGuestReach && h.immT <= 0 {
			a.st, a.t = haWind, 0
			u := Vec{(p.pos.X - gu.pos.X) / math.Max(1, d), (p.pos.Y - gu.pos.Y) / math.Max(1, d)}
			a.lock = Vec{gu.pos.X + u.X*14, gu.pos.Y + u.Y*14}
			gu.icon, gu.iconT = "!", 0.3
			return true
		}
		a.repath -= dt
		if a.repath <= 0 || len(gu.path) == 0 {
			a.repath = 0.4
			gu.path = g.lvl.PathG(gu.pos, p.pos)
		}
		sp := hellGuestSpeed
		if h.immT > 0 { // they give the player room after a hit
			sp *= 0.5
		}
		gu.walk(sp, dt)
		gu.anim += dt * 8
	case haWind:
		gu.icon, gu.iconT = "!", 0.1
		if a.t >= hellGuestWindT {
			a.st, a.t = haStrike, 0
			gu.stabT = 0.3
			g.snd.Play("thud")
			if h.immT <= 0 && dist(p.pos, a.lock) < hellGuestHitR+4 {
				g.hellHitFrom(gu.pos, true)
			}
		}
	case haStrike:
		if a.t >= hellGuestStrikeT {
			a.st, a.t = haRecover, 0
		}
	case haRecover:
		if a.t >= hellGuestRecoverT {
			a.st, a.t = haChase, 0
			gu.path = nil
		}
	}
	return true
}

// hellDropAtk: this guest stops hunting (he goes back to his party and cannot be enrolled again for a moment).
func (g *Game) hellDropAtk(a *hellAtk) {
	h := g.hell
	for i, x := range h.atkers {
		if x == a {
			h.atkers = append(h.atkers[:i], h.atkers[i+1:]...)
			break
		}
	}
	a.gu.state, a.gu.timer, a.gu.path, a.gu.icon = gIdle, 1+g.hellRand()*2, nil, ""
	h.cool[a.gu] = g.time + hellGuestCool
}
