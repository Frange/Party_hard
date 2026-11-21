package game

import "math"

// ---------------------------------------------------------------------------
// RUN OVER (v1.6.1, two bugs of the user):
//  1. "iba más abajo de un coche, sin tocarlo visualmente, y me ha atropellado": the deadly zone of a vehicle was a
//     fixed box around its anchor (±10..14 px in y), bigger than the car and reaching below its wheels. Now the zone
//     is the GROUND FOOTPRINT of the sprite: the road cars are drawn with the middle of their base on the anchor, so
//     the footprint is the bottom band of the sprite (its prop FW x FH, e.g. 62 x 16 for a car) and one is hit only
//     when the foot box of a person (the same 8 x 5 box as the player's collision, SolidP) touches it. The oval of
//     NASHCAR draws its cars from above, centred and turned: there the footprint is the turned 20 x 12 car.
//  2. "los Pawer Rangers no mueren atropellados": only the guests and the players died under a car. Now EVERYBODY in
//     the footprint dies: guests (famous, groups, singer, clown...: killGuest has no exception), players, guards,
//     police of every unit (Pawer Rangers, SWAT, army, FBI, medics) and the special killers. It is never the player's
//     kill: no stars, no points, no card (like a guest run over before).
// ---------------------------------------------------------------------------

// runFootBox: the foot box of a person at p (the player's collision box, level.go SolidP).
func runFootBox(p Vec) Rect { return Rect{p.X - 4, p.Y - 3, 8, 5} }

// vehFootprint: the ground footprint of a road vehicle of the street (ambient.go / streetscenes: cars, motorbikes and
// the props that drive, monster truck included). ok=false: it hits nobody (in the air).
func vehFootprint(a *Ambient) (Rect, bool) {
	if ambAirborne(a) || a.hop > 8 {
		return Rect{}, false
	}
	name := a.name
	switch a.kind {
	case ambCar:
		name = "car"
	case ambBike:
		name = "motorbike"
	case ambObj:
	default:
		return Rect{}, false
	}
	fw, fh := 60.0, 14.0
	if k := propKinds[name]; k != nil {
		fw, fh = float64(k.FW), float64(k.FH)
	}
	return vehBaseFoot(a.x, a.y, fw, fh), true
}

// vehBaseFoot: the footprint of a side-view vehicle whose base is centred on (x, baseY): fw wide (3 px spared at
// each end, the rounded bumpers), fh deep (between 6 and 18 px), ending at the base line.
func vehBaseFoot(x, baseY, fw, fh float64) Rect {
	fw = math.Max(10, fw-6)
	fh = clampF(fh, 6, 18)
	return Rect{x - fw/2, baseY - fh, fw, fh}
}

// runOverAll: everybody whose feet touch the footprint (hit) dies: guests, players, guards, police and the special
// killers. actor: the news ("Un coche"); death: the line of the player's game over. It returns how many died.
func (g *Game) runOverAll(hit func(Vec) bool, actor, death string) (n int) {
	for _, gu := range g.guests {
		if gu.out() || gu.state == gLift {
			continue
		}
		if hit(gu.pos) {
			g.killGuest(gu, false)
			g.sayNews("kill", map[string]string{"actor": actor, "victim": guestLabel(gu)})
			g.snd.Play("thud")
			n++
		}
	}
	g.eachPlayer(func(p *Player) {
		if !p.dead && !p.hidden && hit(p.pos) {
			g.die(death)
		}
	})
	for _, gd := range g.guards {
		if !gd.dead && hit(gd.pos) {
			g.runOverGuard(gd)
			n++
		}
	}
	for _, c := range append([]*Cop(nil), g.cops...) {
		if c.climbPh == ladNone && hit(c.pos) {
			g.runOverCop(c)
			n++
		}
	}
	for _, s := range g.allSlashers() {
		if (s.state == slHunt || s.state == slCuffed) && hit(s.pos) {
			g.runOverSlasher(s)
			n++
		}
	}
	g.runOverAnimals(hit) // the animals die too, but they are not counted in n (people only)
	return n
}

// runOverAnimals (v1.7.0, user 2026-11-17: "los animales pueden ser atropellados, trenes incluidos"): every small
// animal whose feet touch the footprint (dogs, hens, chicks, cats... and the stray dog of the event) is squashed
// flat with a stain. Never the player's: no kill, no points, no stat, no streak, no line. The big ones (horse,
// bull, elephant, giraffe, Quijote, Sancho: killableAnimal) are not run over. A squashed animal is marked
// (Animal.squashed), so the goals that count the player's dead animals leave it out (objFarm).
func (g *Game) runOverAnimals(hit func(Vec) bool) {
	for _, a := range g.animals {
		if a.dead || a.gone || !killableAnimal(a.kind) || !hit(a.pos) {
			continue
		}
		g.squashAnimal(a)
	}
	if g.partyActive() {
		if act := g.partyRunning("dog"); act != nil {
			if s, ok := act.D.(*dogState); ok && !s.dead && s.dog != nil && hit(s.dog.pos) {
				s.dead, s.fade = true, 1.2
				if s.took {
					dogFree(g, s)
				}
				g.squashAnimal(s.dog)
			}
		}
	}
}

// squashAnimal: the animal is flattened where it stood (drawDeadAnimal draws it as a pancake) with a blood stain.
func (g *Game) squashAnimal(a *Animal) {
	a.dead, a.squashed = true, true
	a.moving, a.path, a.icon, a.iconT, a.state = false, nil, "", 0, aIdle
	a.victim = nil
	g.decals = append(g.decals, Decal{pos: a.pos, kind: 0, r: 6})
	g.burst(Vec{a.pos.X, a.pos.Y - 3}, 6, 50, rgb(0xb01818), 0.4, 2, 200)
	g.snd.Play("thud")
}

// runOverGuard: a guard under a vehicle: a body, not the player's (no kill, no points, nobody looks for him).
func (g *Game) runOverGuard(gd *Guard) {
	gd.dead, gd.icon = true, ""
	g.objDeath(gd.pos, false)
	g.spawnBody(gd.pos, gd.cs, gd.dir)
	g.bodies[len(g.bodies)-1].label = "Guardia " + g.personalName(gd, gd.cs)
	g.snd.Play("thud")
	g.checkDone()
}

// runOverCop: an officer (any unit, the medics too) under a vehicle: a body, not the player's.
func (g *Game) runOverCop(c *Cop) {
	label := "Agente "
	if c.medic {
		label = "Sanitario "
	}
	g.spawnBody(c.pos, g.copCSFor(c), c.dir)
	g.bodies[len(g.bodies)-1].label = label + g.personalName(c, g.copCSFor(c))
	g.removeCop(c)
	g.snd.Play("thud")
}

// runOverSlasher: the special killer under a vehicle: gone, a body, not the player's.
func (g *Game) runOverSlasher(s *Slasher) {
	s.hp, s.state = 0, slGone
	g.killerDefeated(s.name) // run over: his card unlocks too
	g.spawnBody(s.pos, s.cs, s.dir)
	g.bodies[len(g.bodies)-1].label = slasherActorName(s)
	g.snd.Play("thud")
	g.checkDone()
}
