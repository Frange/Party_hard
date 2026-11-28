package game

// ---------------------------------------------------------------------------
// BATTLE ROYAL, the "chicken" rule (v1.9.205): whoever hides (stays in the zone of a corner, or hugs the edge of the
// enclosure, or stands still, without fighting) for royHideSecs gets royHideHunters guests from near him on his back, locked on
// him for royHuntSecs, and three of them shout it in bubbles. After that, royHideCool seconds before it can happen again.
// A player who is fighting (he struck a guest within reach, or a blow landed on him) is not hiding. Not during the duel.
// ---------------------------------------------------------------------------

const (
	royHideSecs    = 4.0  // seconds in the zone without fighting
	royHideCorner  = 80.0 // the zone of a corner
	royHideEdge    = 40.0 // the zone of an edge
	royHideStill   = 8.0  // standing still anywhere, without fighting, for this long also counts
	royHideFight   = 3.0  // a blow of this long ago (given or taken) is "fighting"
	royHideHunters = 10
	royHuntSecs    = 7.0
	royHideCool    = 10.0
	royHideShouts  = 3 // bubbles per activation (never saturate the screen)
	royHideStillR  = 24.0
)

type royHide struct {
	t       [2]float64 // seconds hiding
	fightAt [2]float64 // royaleState.t of the last blow given or taken
	anchor  [2]Vec
	still   [2]float64
	cool    float64
	say     int
	fired   int // activations (tests)
	last    [royHideHunters]*royMem
	lastN   int
	lastBy  int
}

// royHideZone: p is in the zone of a corner or hugging an edge of the enclosure.
func royHideZone(p Vec) bool {
	dx := minF(p.X-royArenaX0, royArenaX1-p.X)
	dy := minF(p.Y-royArenaY0, royArenaY1-p.Y)
	return dx <= royHideEdge || dy <= royHideEdge || (dx <= royHideCorner && dy <= royHideCorner)
}

// royaleHideStab: a blow of the player (the hook of stab): it counts as fighting if a guest is within reach.
func (g *Game) royaleHideStab(p *Player) {
	s := g.royale
	i := minI(maxI(p.idx, 0), 1)
	if s.t-s.hide.fightAt[i] < 0.2 {
		return
	}
	for k := range s.mems {
		m := &s.mems[k]
		if !m.gu.out() && dist(m.gu.pos, p.pos) <= royHitR+16 {
			s.hide.fightAt[i] = s.t
			return
		}
	}
}

func (g *Game) royaleHideTick(dt float64) {
	s := g.royale
	h := &s.hide
	if s.duel.on || royTestNoTargets {
		return
	}
	if h.cool > 0 {
		h.cool -= dt
	}
	for i, p := range g.players() {
		if i > 1 {
			break
		}
		if p == nil || p.dead || p.hidden {
			h.t[i], h.still[i] = 0, 0
			continue
		}
		if dist(p.pos, h.anchor[i]) > royHideStillR {
			h.anchor[i], h.still[i] = p.pos, 0
		} else {
			h.still[i] += dt
		}
		hiding := s.t-h.fightAt[i] >= royHideFight && (royHideZone(p.pos) || h.still[i] >= royHideStill)
		if !hiding {
			h.t[i] = 0
			continue
		}
		h.t[i] += dt
		if h.t[i] >= royHideSecs && h.cool <= 0 {
			g.royaleHideFire(i, p)
		}
	}
}

// royaleHideFire: the ten nearest guests come for p, and three of them say so.
func (g *Game) royaleHideFire(i int, p *Player) {
	s := g.royale
	h := &s.hide
	h.cool, h.t[i] = royHideCool, 0
	var best [royHideHunters]*royMem
	var bd [royHideHunters]float64
	n := 0
	for k := range s.mems {
		m := &s.mems[k]
		if m.gu.out() {
			continue
		}
		d := dist(m.gu.pos, p.pos)
		if n < royHideHunters {
			best[n], bd[n] = m, d
			n++
		} else {
			w := 0
			for j := 1; j < n; j++ {
				if bd[j] > bd[w] {
					w = j
				}
			}
			if d >= bd[w] {
				continue
			}
			best[w], bd[w] = m, d
		}
	}
	// nearest first (the three that shout are the nearest ones)
	for a := 1; a < n; a++ {
		for b := a; b > 0 && bd[b] < bd[b-1]; b-- {
			bd[b], bd[b-1] = bd[b-1], bd[b]
			best[b], best[b-1] = best[b-1], best[b]
		}
	}
	shouted := 0
	for pass := 0; pass < 2; pass++ { // the shouters: the nearest ones whose bubble fits the screen (100..860 px), then the rest
		for k := 0; k < n && shouted < royHideShouts && len(royHideLines) > 0; k++ {
			g2 := best[k].gu
			if g2.iconT > 0 || (pass == 0 && (g2.pos.X < 100 || g2.pos.X > 860)) {
				continue
			}
			g2.icon, g2.iconT = royHideLines[(h.say+shouted)%len(royHideLines)].es, 2.8
			shouted++
		}
	}
	for k := 0; k < n; k++ {
		m := best[k]
		m.tp, m.tgt, m.hunt, m.wander, m.sideN = p, nil, royHuntSecs, 0, 0
	}
	h.say += royHideShouts
	h.fired++
	h.last, h.lastN, h.lastBy = best, n, i
}
