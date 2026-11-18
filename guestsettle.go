package main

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

// settleIdleGuest: a guest who stands idle (not held by a party event), or walks far from his goal, is checked every frame. A walker close to his goal is left alone: that goal may be a use point right next to a prop.
func (g *Game) settleIdleGuest(gu *Guest) {
	if gu.perf != "" || gu.timer > 1000 {
		return
	}
	switch gu.state {
	case gIdle:
	case gGoto:
		if n := len(gu.path); n == 0 || dist(gu.pos, gu.path[n-1]) < 24 {
			return
		}
	default:
		return
	}
	if g.guestStuckInSolid(gu) {
		path := gu.path
		if g.settleGuest(gu) && gu.state == gGoto {
			gu.path = path // keeps walking to the same goal
		}
	}
}
