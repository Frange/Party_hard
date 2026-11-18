package main

import "testing"

// RUN OVER ANIMALS (runover.go, v1.7.0, user 2026-11-17): cars, motorbikes, the monster truck and trains squash the
// small animals in their footprint (dogs, hens, chicks, cats...), never the ones 6-10 px outside it. Never the
// player's: no kills, no points, no stars, no animal stat; a squashed animal never counts for the petting zoo goal.

// roAnimal: a fresh small animal of that kind at p, added to the party (removed again by the caller's cleanup).
func roAnimal(g *Game, kind int, p Vec) *Animal {
	a := &Animal{kind: kind, pos: p, face: 1, area: R(p.X-20, p.Y-20, 40, 40)}
	g.animals = append(g.animals, a)
	return a
}

func roAnimalKinds() []int { return []int{animDog, animHen, animChick, animCat} }

func TestRunOverAnimalsVehicles(t *testing.T) {
	g := roGame(t)
	prevAn := g.animals
	t.Cleanup(func() { g.animals = prevAn })
	const x, y = 500.0, 300.0
	g.p.pos = Vec{x + 300, y + 150}
	vehs := []*Ambient{
		{kind: ambCar, name: "car", x: x, y: y, v0: -100, vx: -100},
		{kind: ambBike, name: "motorbike", x: x, y: y, v0: 120, vx: 120},
		{kind: ambObj, name: "monstertruck", x: x, y: y, v0: 80, vx: 80},
	}
	for _, v := range vehs {
		foot, ok := vehFootprint(v)
		if !ok {
			t.Fatalf("%s: no footprint", v.name)
		}
		for _, kind := range roAnimalKinds() {
			g.animals = nil
			in := []*Animal{roAnimal(g, kind, Vec{x - 5, y}), roAnimal(g, kind, Vec{x + 8, y - 4})}
			var out []*Animal
			for _, d := range []float64{6, 8, 10} {
				out = append(out,
					roAnimal(g, kind, Vec{x, y + d}),                       // below the wheels
					roAnimal(g, kind, Vec{x, foot.Y - 2 - d}),              // above the footprint
					roAnimal(g, kind, Vec{foot.X + foot.W + 4 + d, y - 2}), // past the front bumper
					roAnimal(g, kind, Vec{foot.X - 4 - d, y - 2}))          // past the back bumper
			}
			kills, points, stars, stat, nd := g.kills, g.points, g.stars, g.progress.Stats["animals"], len(g.decals)
			rk := g.run.killsOf(0)
			g.runOver(v)
			for _, a := range in {
				if !a.dead || !a.squashed {
					t.Errorf("%s: %s in the footprint at %v not run over", v.name, animalKinds[a.kind], a.pos)
				}
			}
			for _, a := range out {
				if a.dead {
					t.Errorf("%s: %s outside the footprint at %v run over (foot %v)", v.name, animalKinds[a.kind], a.pos, foot)
				}
			}
			if g.kills != kills || g.points != points || g.stars != stars || g.progress.Stats["animals"] != stat || g.run.killsOf(0) != rk {
				t.Errorf("%s: credited to the player (kills %d->%d points %d->%d stars %d->%d stat %d->%d)", v.name,
					kills, g.kills, points, g.points, stars, g.stars, stat, g.progress.Stats["animals"])
			}
			if len(g.decals) < nd+len(in) {
				t.Errorf("%s: no stain left", v.name)
			}
		}
	}
	// the big ones (the bull, a horse) are never run over
	g.animals = nil
	big := []*Animal{roAnimal(g, animBull, Vec{x, y}), roAnimal(g, animHorse, Vec{x + 6, y})}
	g.runOver(vehs[0])
	for _, a := range big {
		if a.dead {
			t.Errorf("%s run over", animalKinds[a.kind])
		}
	}
}

func TestRunOverAnimalsTrain(t *testing.T) {
	// any party will do: stepTrain only needs the train itself (the station's own index moves with the campaign order)
	g := roGame(t)
	prevAn, prevTr := g.animals, g.trains
	t.Cleanup(func() { g.animals, g.trains = prevAn, prevTr })
	ty := 300.0
	for _, gu := range g.guests { // nobody else on the tracks
		if !gu.out() && gu.pos.Y > ty-40 && gu.pos.Y < ty+40 {
			gu.pos.Y = ty - 120
		}
	}
	g.p.pos = Vec{60, ty - 120}
	tr := &Train{trackY: ty, track: 0, x: 600, dir: 1, vx: 340, state: trExpress, t: 2, cars: 3}
	x1, x0 := tr.x, tr.x-tr.length() // the train covers x0..x1 (after a tiny step)
	for _, kind := range roAnimalKinds() {
		g.animals = nil
		in := []*Animal{roAnimal(g, kind, Vec{x0 + 40, ty}), roAnimal(g, kind, Vec{x1 - 30, ty + 10}), roAnimal(g, kind, Vec{x0 + 150, ty - 12})}
		var out []*Animal
		for _, d := range []float64{6, 8, 10} {
			out = append(out,
				roAnimal(g, kind, Vec{x0 + 100, ty + 16 + d}), // below the rails
				roAnimal(g, kind, Vec{x0 + 100, ty - 16 - d}), // above the rails
				roAnimal(g, kind, Vec{x1 + 6 + d, ty}),        // ahead of the engine
				roAnimal(g, kind, Vec{x0 - d, ty}))            // behind the last car
		}
		kills, points, stars, stat := g.kills, g.points, g.stars, g.progress.Stats["animals"]
		t0 := *tr
		g.stepTrain(&t0, 0.001) // the head moves 0.34 px
		for _, a := range in {
			if !a.dead || !a.squashed {
				t.Errorf("train: %s on the track at %v not run over", animalKinds[a.kind], a.pos)
			}
		}
		for _, a := range out {
			if a.dead {
				t.Errorf("train: %s off the track at %v run over (train %v..%v, track %v)", animalKinds[a.kind], a.pos, x0, x1, ty)
			}
		}
		if g.kills != kills || g.points != points || g.stars != stars || g.progress.Stats["animals"] != stat || t0.n != 0 {
			t.Errorf("train: the animals were counted (kills %d->%d, victims %d)", kills, g.kills, t0.n)
		}
	}
}

// A hen of the petting zoo squashed by a vehicle is not one of the player's: objFarm leaves it out.
func TestRunOverAnimalsNotTheFarmGoal(t *testing.T) {
	g := roGame(t)
	prevAn := g.animals
	t.Cleanup(func() { g.animals = prevAn })
	g.animals = nil
	a := roAnimal(g, animHen, Vec{100, 100})
	b := roAnimal(g, animHen, Vec{140, 100})
	a.home, a.area, b.home, b.area = true, funFarmPen, true, funFarmPen
	g.squashAnimal(a)
	g.killAnimal(b)
	if n, dead := g.objFarm(); n != 2 || dead != 1 {
		t.Errorf("farm %d animals, %d dead by the player (want 2, 1)", n, dead)
	}
}
