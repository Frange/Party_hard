package main

import "sort"

// ---------------------------------------------------------------------------
// The GOLD of the vault of the BANCO (user 2026-11-17): each of the two stacks of gold bars (bank_gold, bank.go) can
// be taken with the use key (items.go: Item "bankgold", like the pirates' treasure). It pays bankGoldPts at once, but
// the alarm of the vault goes off: the nearest guards of the bank (bankGoldChasers) go for the thief with the ORDINARY
// chase (gdReact -> gdChase: the same leash, endurance and beating as any guard, never harder) and the rest of the
// guards near enough come to look (gdInvestigate). The medal objective (the two VIPs) does not change, nor the ceiling
// of the guests (nobody is added). No dice is used.
// ---------------------------------------------------------------------------

const (
	bankGoldPts     = 150   // what a stack of gold is worth
	bankGoldChasers = 3     // the nearest guards that go for the thief
	bankGoldChaseR  = 520.0 // ...if they are this near
	bankGoldLookR   = 700.0 // the others this near come to look
)

func init() {
	for k, v := range map[string]string{
		"Coger el oro":                    "Grab the gold",
		"oro":                             "gold",
		"¡Oro! Pero ha saltado la alarma": "Gold! But the alarm went off",
		"¡AL LADRÓN!":                     "STOP, THIEF!",
		"¡Ese oro es del banco!":          "That gold belongs to the bank!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// bankGoldTake: the player takes a stack of gold (items.go pickItem; the prop is already gone): the points, the alarm
// and the guards.
func (g *Game) bankGoldTake(p *Player, pr *Prop) {
	if p == nil || pr == nil {
		return
	}
	g.award(Vec{pr.X, pr.Y}, bankGoldPts, "oro")
	g.say("¡Oro! Pero ha saltado la alarma")
	g.stat("gold", 1)
	g.bankGoldAlarm(p)
}

// bankGoldAlarm: the nearest guards chase the thief, the others near enough come to the vault to look.
func (g *Game) bankGoldAlarm(p *Player) {
	var gs []*Guard
	for _, gd := range g.guards {
		if gd.dead || gd.vip != 0 || gd.smogT > 0 || g.guardAsleep(gd) || gd.state == gdBeat {
			continue
		}
		gs = append(gs, gd)
	}
	sort.SliceStable(gs, func(i, j int) bool { return dist(gs[i].pos, p.pos) < dist(gs[j].pos, p.pos) })
	sent := 0
	for i, gd := range gs {
		d := dist(gd.pos, p.pos)
		switch {
		case gd.state == gdChase || gd.state == gdReact:
			sent++ // already after somebody: he stays on it
		case i < bankGoldChasers && d <= bankGoldChaseR:
			gd.state, gd.timer = gdReact, 0.4
			gd.lastSeen = p.pos
			gd.chaseT, gd.lost, gd.sight = 0, 0, 1.6
			gd.path = g.lvl.Path(gd.pos, p.pos)
			gd.icon, gd.iconT = "¡AL LADRÓN!", 1.8
			sent++
		case d <= bankGoldLookR:
			gd.state = gdInvestigate
			gd.path = g.lvl.Path(gd.pos, g.lvl.NearestFree(p.pos))
			if gd.icon == "" {
				gd.icon, gd.iconT = "¡Ese oro es del banco!", 1.8
			}
		}
	}
	if sent > 0 && g.snd != nil {
		g.snd.Play("alert")
	}
}
