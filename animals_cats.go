package main

// ---------------------------------------------------------------------------
// CATS (trophy "Séptima vida", stat an_cat: kill 20 cats). Until v1.7.0 only a handful of parties carried a cat in their
// own animal list (0.2 cats per party in the measurement of 2026-11-18, so the trophy was out of reach). Now, besides the
// cats the level defines, every party where a pet fits gets about one cat (two sometimes), placed outdoors on a free spot.
// They are added right after the animals of the level and before the wild ones and the critters, so capAnimals
// (cap.go: 8 animals per party) trims the scattered extras and not the cats. Cats are not guests: the guest cap
// (cap.go) is not touched.
// ---------------------------------------------------------------------------

const (
	catFirstChance  = 0.8  // a party has at least one cat
	catSecondChance = 0.25 // ...and a second one
)

// catNoParty: the parties where a pet cat makes no sense (ice, space).
func catNoParty(icon string) bool { return icon == "snow" || icon == "hockey" || icon == "station" }

func (g *Game) scatterCats() {
	if g.lvl == nil || catNoParty(g.lvl.Def.Icon) {
		return
	}
	have := 0
	for _, a := range g.animals {
		if a.kind == animCat {
			have++
		}
	}
	want := 0
	if g.rng.Float64() < catFirstChance {
		want = 1
		if g.rng.Float64() < catSecondChance {
			want = 2
		}
	}
	for ; have < want; have++ {
		var pos Vec
		ok := false
		for i := 0; i < 8 && !ok; i++ {
			if pos, ok = g.outdoorSpot(); ok && (g.lvl.InPool(pos) || g.lvl.badGround(pos)) {
				ok = false
			}
		}
		if !ok {
			return
		}
		a := &Animal{kind: animCat, pos: g.lvl.NearestFree(pos), face: -1, area: Rect{pos.X - 80, pos.Y - 50, 160, 100}, seed: g.rng.Float64() * 10, timer: g.rng.Float64() * 3, coat: g.rng.Intn(3)}
		if g.rng.Intn(2) == 0 {
			a.face = 1
		}
		g.animals = append(g.animals, a)
	}
}
