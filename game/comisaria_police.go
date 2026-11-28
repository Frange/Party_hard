package game

import "math"

// ---------------------------------------------------------------------------
// COMISARÍA WITHOUT PHONES (v1.7.0, owner point 7). In the police station nobody phones the police: they are already
// here. So, in this level only:
//   - there are no phone booths (neither the red ones nor the yellow one of the technicians): the generator places
//     none and buildLevel neither keeps one from an old editor correction nor adds the usual ones (ensurePhones).
//   - no police car ever comes: every call of the party (a witness, a guard who finds a body, a camera, the metal
//     detector, the VIP...) goes through raisePolice, which here becomes a LOCAL alarm (comLocalAlarm): only the staff
//     officers on screen hear it (comShoutR around the spot, or in sight of it) and react: to the shout of a witness
//     who saw the kill they come for the player (the cuffs go on, as when a witness warns), to a body they go and
//     look. The ones far away do not know anything.
//   - a witness who saw something does not look for a phone: he shouts (comWitnessShout) and the staff around
//     react; nobody around, he just runs away. Killing him before he shouts still saves you (the gAlarm seconds).
//   - the officers CAN be killed here (they are the staff guards; the objective "Un agente de cada cuerpo" is about
//     them), and the start plate says so before the party starts (hintThemes["festival"], levelhint.go).
// Nothing else changes: the staff rules of comisaria.go (they only care about a crime) and the objective.
// ---------------------------------------------------------------------------

const (
	comShoutR = 240.0 // how far a shout carries in the yard (about half a screen)
	comSeeR   = 330.0 // an officer farther away still reacts when he has the spot in sight
)

// comisariaNow: the current party is the police station.
func (g *Game) comisariaNow() bool { return g.lvl != nil && comisariaLevel(g.lvl.Def) }

// comNoPhones: a level that must have no phone booths at all.
func comNoPhones(def *LevelDef) bool {
	return comisariaLevel(def) || def.maze != nil || (def != nil && isBonusIcon(def.Icon))
} // (the LABERINTONTO: no phone to call anybody, maze_level.go)

// comHears: does this staff officer hear (or see) what happens at `at`?
func (g *Game) comHears(gd *Guard, at Vec) bool {
	if gd.dead || gd.staff == 0 || gd.vip != 0 {
		return false
	}
	d := dist(gd.pos, at)
	return d < comShoutR || (d < comSeeR && g.lvl.LOS(gd.pos, at))
}

// comLocalAlarm: the station's replacement for a police call. informed = somebody saw the player kill: the staff who
// hear it come for him and the cuffs go on; otherwise they go to the spot. True when at least one officer heard it.
func (g *Game) comLocalAlarm(at Vec, informed bool) bool {
	heard := false
	target := g.nearestPlayer(at)
	for _, gd := range g.guards {
		if !g.comHears(gd, at) {
			continue
		}
		heard = true
		if informed && target != nil && !target.dead {
			if gd.state != gdChase && gd.state != gdBeat {
				gd.state, gd.timer = gdReact, 0.5
				gd.lastSeen, gd.chaseT, gd.lost = target.pos, 0, 0
				gd.sight = comStaffReact
				gd.icon, gd.iconT = "¡ALTO, POLICÍA!", 1.6
			}
			continue
		}
		if gd.state == gdPatrol || gd.state == gdWait || gd.state == gdReturn {
			gd.state = gdInvestigate
			gd.path = g.lvl.Path(gd.pos, at)
			gd.icon, gd.iconT = "?!", 1.5
		}
	}
	if informed && heard && !g.playerCleared() {
		g.wanted = math.Max(g.wanted, 45)
		g.ensureSuspect()
	}
	if heard {
		g.snd.Play("alert")
	}
	return heard
}

// comWitnessShout: a witness of the station shouts instead of phoning. The staff around react; then he runs away.
func (g *Game) comWitnessShout(gu *Guest) {
	if g.callerGuest == gu {
		g.callerGuest = nil
	}
	if g.comLocalAlarm(gu.pos, gu.sawKiller) {
		g.guestWarned(gu) // the warning is given: the alert becomes the cuffs (only the player he saw, 2P)
		g.deliver(gu)
	}
	g.scare(gu)
	gu.icon, gu.iconT = "¡¡AGENTE!!", 2
}

func init() {
	for es, en := range map[string]string{
		"¡ALTO, POLICÍA!": "STOP, POLICE!",
		"¡¡AGENTE!!":      "OFFICER!!",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
