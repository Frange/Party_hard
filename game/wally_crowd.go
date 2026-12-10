package game

import (
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// THE CROWD OF "ENCUENTRA AL DISTINTO" (v1.9.208).
//
// EXPLICIT EXCEPTION OF THE USER (2026-11-30) to the guest cap of 65-70 (cap.go totalCapOne / totalCapTwo): "+30 invitados
// más, siempre separados entre sí para poder distinguirlos". Like the BATTLE ROYAL (royaleCount, royale_level.go) this party,
// and ONLY this one, takes wallyExtra more guests than the cap allows: wallyCrowdSetup adds them after the normal start trim,
// enforceGuestCap leaves the party alone (cap.go) and the test of the cap knows the exception (cap_total_test.go, wallyCapMax).
// Nobody else arrives in a bonus party (arrivalsClosed), so the crowd only shrinks.
//
//   - wallyPlace: Poisson-disk placement (dart throwing) of EVERYBODY on the free ground, at least wallySepMin apart, never on the
//     players.
//   - wallySeparate (every frame, per guest): the ones who walk or dance push each other apart, so nobody piles up.
//   - wallyFace: when a guest stands still he faces DOWN (to the front, to tell them apart) in wallyFacePct % of the cases and
//     to a random side in the rest. The share is fixed per guest by a shuffled list made at the start (stable: it does not
//     flicker) and the odd one is in the same list: his direction never gives him away.
// ---------------------------------------------------------------------------

const (
	wallyExtra   = 30   // the guests added to the normal start (the user's exception)
	wallySepMin  = 26.0 // px: nobody starts nearer than this to another one
	wallySepKeep = 22.0 // px: while moving they are pushed apart below this distance
	wallySepSpd  = 50.0 // px/s of that push
	wallyFacePct = 70   // % of the standing guests that face down
)

// wallyCrowdMax: the most guests of the party (the test of the cap, cap_total_test.go): 90 with one player, 100 with two (the
// two-player party already starts with 20-30 more, so the extra is clipped to keep it playable).
func wallyCrowdMax(two bool) int {
	if two {
		return 100
	}
	return 90
}

// wallyCrowdSetup adds the extra guests, spreads everybody and fixes the directions. Called by wallySetup before the odd one
// is chosen (so the odd one is a guest like any other of the spread crowd).
func (g *Game) wallyCrowdSetup(s *bonusState, r *rand.Rand) {
	n0 := len(g.guests)
	for k := 0; k < minI(wallyExtra, maxI(0, wallyCrowdMax(g.is2P())-n0)); k++ {
		g.guests = append(g.guests, &Guest{dir: DirDown, style: r.Intn(4), off: r.Float64() * 6, state: gIdle, timer: r.Float64() * 3, role: len(g.guests) % 2})
	}
	g.total += len(g.guests) - n0
	var crowd []*Guest
	for _, gu := range g.guests {
		if gu.perf == "" && gu.py == nil {
			crowd = append(crowd, gu)
		}
	}
	g.wallyPlace(crowd, r)
	// the faces: a shuffled list, the first wallyFacePct % look down
	perm := r.Perm(len(crowd))
	s.face = map[*Guest]Dir{}
	down := (len(crowd)*wallyFacePct + 50) / 100
	for i, k := range perm {
		d := DirDown
		if i >= down {
			d = []Dir{DirUp, DirLeft, DirRight}[r.Intn(3)]
		}
		s.face[crowd[k]] = d
		crowd[k].dir = d
	}
}

// wallyPlace puts everybody on free ground, at least wallySepMin apart from each other and 60 px from the players
// (dart throwing; when a spot cannot be found the distance shrinks a little, never below 16).
func (g *Game) wallyPlace(crowd []*Guest, r *rand.Rand) {
	var placed []Vec
	var avoid []Vec
	for _, p := range g.players() {
		if p != nil {
			avoid = append(avoid, p.pos)
		}
	}
	avoid = append(avoid, g.lvl.Def.Start)
	sep := wallySepMin
	for _, gu := range crowd {
		var pos Vec
		ok := false
		for !ok && sep >= 16 {
			for tries := 0; tries < 80 && !ok; tries++ {
				pos = g.lvl.RandomRoam(r)
				ok = g.lvl.Free(pos) && !g.lvl.SolidP(pos.X, pos.Y)
				for _, a := range avoid {
					ok = ok && dist(pos, a) > 60
				}
				for _, q := range placed {
					if !ok {
						break
					}
					ok = dist(pos, q) >= sep
				}
			}
			if !ok {
				sep -= 2
			}
		}
		if !ok {
			pos = g.lvl.NearestFree(g.lvl.RandomRoam(r))
		}
		gu.pos, gu.path, gu.vel = pos, nil, Vec{}
		placed = append(placed, pos)
	}
}

// bonusGuestAfter: the hook after a guest has been updated (game.go): in WALLY he is pushed away from his neighbours and, if he
// stands still, turned to the direction fixed for him.
func (g *Game) bonusGuestAfter(gu *Guest, dt float64) {
	s := g.bonus
	if s == nil || s.kind != wallyIcon || g.mode != ModePlay || gu.out() || gu.perf != "" {
		return
	}
	g.wallySeparate(gu, dt)
	if d, ok := s.face[gu]; ok && !gu.moving && wallyStillState(gu.state) {
		gu.dir = d
	}
}

// wallySeparate moves the guest away from the ones nearer than wallySepKeep (never into a solid).
func (g *Game) wallySeparate(gu *Guest, dt float64) {
	var push Vec
	for _, o := range g.guests {
		if o == gu || o.out() || o.py != nil {
			continue
		}
		dx, dy := gu.pos.X-o.pos.X, gu.pos.Y-o.pos.Y
		if math.Abs(dx) >= wallySepKeep || math.Abs(dy) >= wallySepKeep {
			continue
		}
		d := math.Hypot(dx, dy)
		if d >= wallySepKeep {
			continue
		}
		if d < 0.5 { // exactly on top: a fixed direction by the order
			dx, dy, d = 1, 0, 1
		}
		k := (wallySepKeep - d) / wallySepKeep
		push.X += dx / d * k
		push.Y += dy / d * k
	}
	if push.X == 0 && push.Y == 0 {
		return
	}
	step := math.Min(wallySepSpd*dt, 3)
	for _, np := range []Vec{{gu.pos.X + push.X*step, gu.pos.Y + push.Y*step}, {gu.pos.X + push.X*step, gu.pos.Y}, {gu.pos.X, gu.pos.Y + push.Y*step}} { // (then sliding along a wall)
		if g.lvl.Free(np) && !g.lvl.SolidP(np.X, np.Y) {
			gu.pos = np
			return
		}
	}
}

// wallyStillState: the calm states in which a guest has finished moving (standing, chatting, drinking, resting): he takes his
// fixed direction. (Dancing already faces front; the walkers and the scared ones keep the direction they move in.)
func wallyStillState(st gState) bool {
	switch st {
	case gIdle, gDrink, gLounge, gFun, gChat, gWaitP, gKiss:
		return true
	}
	return false
}
