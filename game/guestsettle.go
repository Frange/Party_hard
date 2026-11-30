package game

// ---------------------------------------------------------------------------
// GUESTS NEVER STAND INSIDE A SOLID (v1.8.0)
//
// Spawn spots (RandomRoam, famous, VIPs...) and the idle spots left after an event could fall on a wall or a prop foot
// (the box of a player, Level.SolidP) or on a blocked nav cell. Every guest that is not a performer or held by an event is
// moved to the nearest free spot: once when the party is built (settleGuests) and, for the ones standing still, now and
// then while it runs (settleIdleGuest). Walkers are left alone: they scrape a wall edge for a frame on the way to a use
// point right next to a prop, and moving them would make them fight their own path. No dice are used.
// ---------------------------------------------------------------------------

// guestStuckInSolid: the guest stands inside a wall, a prop foot or a blocked cell.
func (g *Game) guestStuckInSolid(gu *Guest) bool {
	return !g.lvl.Free(gu.pos) || g.lvl.SolidP(gu.pos.X, gu.pos.Y)
}

// settleGuest: moves the guest to the nearest free spot when he stands in a solid. It reports whether it moved him.
func (g *Game) settleGuest(gu *Guest) bool {
	if g.lvl == nil || gu == nil || gu.out() || gu.perf != "" || !g.guestStuckInSolid(gu) {
		return false
	}
	np := g.lvl.NearestFree(gu.pos)
	if np == gu.pos {
		return false
	}
	gu.pos, gu.vel = np, Vec{}
	gu.path = nil
	return true
}

// settleGuests: the whole crowd, once, when the party is built.
func (g *Game) settleGuests() {
	for _, gu := range g.guests {
		g.settleGuest(gu)
	}
}

// settleIdleGuest: a guest who stands idle (not held by a party event) is checked every frame. A WALKER is never moved
// (v1.8.2): his path may graze a prop foot that the navigation grid does not block (SolidP is stricter than the grid), and
// moving him out while he kept the same path put him back in the solid the next frame: a loop that kept guests (and
// whoever queued behind them) stuck for minutes. He walks on along his path and leaves by himself.
func (g *Game) settleIdleGuest(gu *Guest) {
	g.walkWatchdog(gu)
	if gu.perf != "" || gu.timer > 1000 || gu.state != gIdle {
		return
	}
	if g.chaseBusy(gu) { // a hunter of the maze or of ALL AGAINST YOU walks his own way (chase_crowd.go slide)
		return
	}
	if g.guestStuckInSolid(gu) {
		g.settleGuest(gu)
	}
}

// chaseBusy: the guest is a hunter on the chase of ANY chase crowd (the maze, ALL AGAINST YOU). v1.9.206: the settler only
// knew the maze, so in ALL AGAINST YOU it snapped a hunter that grazed a wall corner back to the middle of his cell every
// few frames (wiping his path), and he walked into the same corner again for ever.
func (g *Game) chaseBusy(gu *Guest) bool {
	if g.maze != nil && g.maze.crowd != nil && g.maze.crowd.busy(gu) {
		return true
	}
	return g.bonus != nil && g.bonus.crowd != nil && g.bonus.crowd.busy(gu)
}

// stuckWalk: the progress of a walker, for the watchdog.
type stuckWalk struct {
	at    Vec     // where he was when the clock started
	t     float64 // seconds without leaving a 12 px circle
	tries int     // re-plans already made for this walk
}

const (
	walkStuckSecs = 3.0 // a walker who does not move for this long plans his way again; the second time he gives the walk up
	walkStuckDt   = 1.0 / 60
)

// walkWatchdog (v1.8.2): a guest on his way (gGoto) who does not leave a 12 px circle for 3 s (a prop foot or a wall the
// path grazes, ice that pushes him against it, a goal nobody can reach) plans the way again from where he is; if that
// does not free him either 3 s later, he forgets the walk and stands idle for a moment, so the next pick sends him
// somewhere else. Never a teleport: nothing can loop. Cheap: one distance per walker per frame.
func (g *Game) walkWatchdog(gu *Guest) {
	if gu.state != gGoto || gu.perf != "" || gu.timer > 1000 || gu.out() {
		gu.stuck = stuckWalk{}
		return
	}
	s := &gu.stuck
	if dist(gu.pos, s.at) > 12 {
		*s = stuckWalk{at: gu.pos, tries: s.tries}
		return
	}
	if s.t += walkStuckDt; s.t < walkStuckSecs {
		return
	}
	s.t = 0
	if n := len(gu.path); n > 0 && s.tries == 0 {
		s.tries++
		if np := g.lvl.PathG(gu.pos, gu.path[n-1]); len(np) > 0 {
			gu.path = np
			return
		}
	}
	*s = stuckWalk{at: gu.pos}
	gu.hurry = false
	gu.state, gu.timer, gu.path = gIdle, 1, nil
}
