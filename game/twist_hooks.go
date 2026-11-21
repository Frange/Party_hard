package game

// ---------------------------------------------------------------------------
// Optional hook of the level twists (twist.go): sightCap, the sight range of everybody who watches through g.sees
// (guests and witnesses, guards, police, the killers). A twist answers it only if its impl has the method, so the
// common twistImpl interface and the other twists stay untouched. The fog of the graveyard (twist_fog.go) cuts it
// to the short reach the player has in it.
// ---------------------------------------------------------------------------

type twistSighter interface {
	sightCap(g *Game, r float64) float64
}

// twistSight: the sight range r after the running twist (r itself when there is none).
func (g *Game) twistSight(r float64) float64 {
	if t, ok := g.twistNow().(twistSighter); ok {
		return t.sightCap(g, r)
	}
	return r
}
