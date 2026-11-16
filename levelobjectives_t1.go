package main

import "math"

// ---------------------------------------------------------------------------
// LEVEL OBJECTIVES, TANDA 1 (v1.5.0): the counters and the helpers of the objectives of MIAMI BEACH, GLOW NEON,
// BARCELONA, ALCALÁ DE HENARES, CRUCERO NOCTURNO, PARQUE DE ATRACCIONES, ESTADIO, GUADALAJARA and CIRCUITO (their
// entries are in levelObjectives, levelobjectives.go, block "TANDA 1").
//
//   - objDeath: called when a guest or a guard dies (killGuest / killGuard in game.go, trapGuardBy in trapany.go). The
//     objectives that count kills "somewhere" or "at some moment" bump their counter here. "mine" = a kill of a player
//     (his hands, his poison, his traps: byPlayer || g.credit), the same kills the BAJAS of the newspaper count.
//   - GLOW NEON: in its campaign medal party the BLACKOUT happens ALWAYS, objBlackN times (objBlackDur seconds each,
//     the first at objBlackFirst s, the next objBlackGap s after the light comes back). It is planned by
//     updateBlackout (blackout.go) from the armed objective, with no dice: g.rng and g.total do not move and it is not
//     a party event (it never counts in the average of events per party).
//   - PARQUE DE ATRACCIONES: the petting zoo (funFarm) is part of the level (genFunfair, gen2.go): 2 hens and 4 chicks
//     in funFarmPen, placed FIRST in the animals of the level so the animal cap (capAnimals, 8) never drops them.
//     Hens and chicks are never locked in the shop (animalAllowed), so the 6 are always there.
// ---------------------------------------------------------------------------

// counters of the objectives of the tanda 1 (g.objBump / g.objCount)
const (
	objBlackK     = "blackout" // GLOW NEON: kills of the players while the power is out
	objTerraceK   = "terrace"  // ALCALÁ: kills of the players on the café terraces under the arcade
	objPitchK     = "pitch"    // ESTADIO: kills of the players on the pitch
	objOffK       = "offpitch" // ESTADIO: a kill of the players off the pitch before the 8th on it
	objLifeNeed   = 3          // MIAMI BEACH: the lifeguards
	objLifeIn     = 5          // ... among the first 5 kills of the players
	objPitchN     = 8          // ESTADIO: the first 8 kills, on the pitch
	objFastSecs   = 6 * 60.0   // CIRCUITO: win the party before 6:00
	objBlackN     = 4          // GLOW NEON: blackouts in the party
	objBlackDur   = 15.0       // ... seconds each
	objBlackFirst = 40.0       // ... the first one at this second of the party
	objBlackGap   = 75.0       // ... the next one this long after the light comes back
)

// the terraces under the arcade of ALCALÁ (the "cobble" floor of genAlcala) and the pitch of the ESTADIO (genStadium):
// the fallbacks when the level has no floor of that kind (an edited level)
var (
	alcTerraceRect = R(16, 166, 244, 128)
	stadiumPitch   = R(70, 96, 820, 300)
	funFarmPen     = R(44, 336, 196, 72) // the petting zoo of the PARQUE DE ATRACCIONES (bottom left of the park)
)

// funFarm: the 6 animals of the petting zoo, first in the animals of the funfair (genFunfair).
func funFarm() []AnimalSpawn {
	a := funFarmPen
	at := func(fx, fy float64) Vec { return Vec{math.Round(a.X + a.W*fx), math.Round(a.Y + a.H*fy)} }
	return []AnimalSpawn{
		{"hen", at(0.25, 0.35), a}, {"chick", at(0.35, 0.6), a}, {"chick", at(0.15, 0.65), a},
		{"hen", at(0.7, 0.4), a}, {"chick", at(0.8, 0.7), a}, {"chick", at(0.6, 0.65), a},
	}
}

// objFloorRect: the first floor of that kind of the level loaded (fallback when there is none).
func (g *Game) objFloorRect(kind string, fallback Rect) Rect {
	if g.lvl != nil && g.lvl.Def != nil {
		for _, f := range g.lvl.Def.Floors {
			if f.Kind == kind {
				return f.R
			}
		}
	}
	return fallback
}

// objDeath: a guest or a guard died at pos (mine: a kill of a player). Safe without an objective.
func (g *Game) objDeath(pos Vec, mine bool) {
	g.objT2Death(pos, mine) // the TANDA 2 counters (levelobjectives_t2.go)
	if g.obj == nil || !mine {
		return
	}
	switch g.obj.o.id {
	case "neon_blackout":
		if g.blackoutOn() {
			g.objBump(objBlackK, 1)
		}
	case "alcala_terrace":
		if g.objFloorRect("cobble", alcTerraceRect).Has(pos.X, pos.Y) {
			g.objBump(objTerraceK, 1)
		}
	case "stadium_pitch":
		switch {
		case g.objFloorRect("pitch", stadiumPitch).Has(pos.X, pos.Y):
			g.objBump(objPitchK, 1)
		case g.objCount(objPitchK) < objPitchN:
			g.objBump(objOffK, 1)
		}
	}
}

// objLifeguards: the lifeguards of the party and how many of them are dead (by anybody).
func (g *Game) objLifeguards() (n, dead int) {
	for _, gu := range g.guests {
		if gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Name == "lifeguard" {
			n++
			if gu.dead {
				dead++
			}
		}
	}
	return n, dead
}

// objFarm: the animals of the petting zoo and how many are dead (by anybody).
func (g *Game) objFarm() (n, dead int) {
	for _, a := range g.animals {
		if a.home && a.area == funFarmPen {
			n++
			if a.dead {
				dead++
			}
		}
	}
	return n, dead
}

// objDJDown: the DJ of the bandstand is dead.
func (g *Game) objDJDown() bool {
	for _, gu := range g.guests {
		if gu.perf == "dj" && gu.dead {
			return true
		}
	}
	return false
}

// objBlackoutPlan: GLOW NEON, the blackouts of the objective (called by updateBlackout every frame; plans once).
func (g *Game) objBlackoutPlan() {
	if g.obj == nil || g.obj.o.id != "neon_blackout" || g.blk.obj || g.stealth {
		return
	}
	g.blk = blackoutState{planned: true, at: math.Max(objBlackFirst, g.time+5), dur: objBlackDur, left: objBlackN - 1, obj: true}
}
