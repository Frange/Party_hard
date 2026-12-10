package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// DANCING WITH THE VIPs (trophy "Amigo de los poderosos", key s_vipfriend, stat "vipfriend": the save key is the old
// one, so whoever had it keeps it). A player who dances (the dance key, 4.5 s) less than vipDanceNear px from a live VIP
// of the VIP zone, inside the zone, wins his friendship after vipDanceNeed seconds of dancing: the VIP cheers, +points
// and "danced" for him. The trophy needs vipDanceWant VIPs won over, or all of them when the zone has fewer (most zones have one boss). Different from "Baile de gala" (s_vipdance): that one is just a dance
// started near a VIP, this one is a dance kept up for 2.5 s with him in the zone. The tip with E (vipInteract)
// is still there and still pays, but it does not count for the trophy.
// ---------------------------------------------------------------------------

const (
	vipDanceNear = 44.0 // px from the VIP
	vipDanceNeed = 2.5  // seconds of dancing next to him
	vipDanceWant = 2    // different VIPs in one party
	vipDancePay  = 400  // points per friendly VIP
	vipDanceHint = 90.0 // the hint over the VIP shows from this distance
)

// vipDanceTick: adds the dance time of the players who dance in the zone next to each live VIP.
func (g *Game) vipDanceTick(dt float64) {
	if g.lvl == nil || g.lvl.vip == nil {
		return
	}
	for _, p := range g.players() {
		if p == nil || p.dead || p.hidden || p.danceT <= 0 || !g.vipInZone(p.pos) {
			continue
		}
		for _, gd := range g.guards {
			if gd.vip != vipBoss || gd.dead || gd.vipDanceT < 0 || dist(p.pos, gd.pos) > vipDanceNear {
				continue
			}
			gd.vipDanceT += dt
			if gd.vipDanceT < vipDanceNeed {
				continue
			}
			gd.vipDanceT = -1 // danced: never again with this one
			gd.icon, gd.iconT = "¡Qué ritmo, amigo!", 2.5
			g.snd.Play("spark")
			g.award(gd.pos, vipDancePay, "BAILE CON VIP")
			g.say("Has bailado con un VIP")
			g.burst(Vec{gd.pos.X, gd.pos.Y - 16}, 14, 70, rgb(0xffd860), 0.8, 2, 30)
			if g.vipDanced() == g.vipDanceGoal() {
				g.stat("vipfriend", 1)
			}
		}
	}
}

// vipDanceGoal: VIPs to win over for the trophy: vipDanceWant, but never more than the VIPs this party really has
// (live or already won). Most zones hold a single boss: asking for 2 there made the trophy unreachable (bug 1.8.2).
func (g *Game) vipDanceGoal() int {
	n := 0
	for _, gd := range g.guards {
		if gd.vip == vipBoss && (!gd.dead || gd.vipDanceT < 0) {
			n++
		}
	}
	if n > vipDanceWant {
		n = vipDanceWant
	}
	if n < 1 {
		n = 1
	}
	return n
}

// vipDanced: how many VIPs of this party have danced with a player.
func (g *Game) vipDanced() int {
	n := 0
	for _, gd := range g.guards {
		if gd.vip == vipBoss && gd.vipDanceT < 0 {
			n++
		}
	}
	return n
}

// vipDanceable: a live VIP who has not danced yet.
func vipDanceable(gd *Guard) bool { return gd.vip == vipBoss && !gd.dead && gd.vipDanceT >= 0 }

// drawVIPDanceHint: a little note over every VIP the player can still dance with, when he is close: "[key] Bailar".
func (g *Game) drawVIPDanceHint(dst *ebiten.Image, p *Player) {
	g.vipDanceHints(p, func(gd *Guard, _ string, _, _ float64) {
		if l, ok := g.overPos(ovVIPDance, p, gd); ok { // (overhead.go)
			g.drawTextC(dst, l.txt, l.x, l.y, rgb(0xff90e0), 1)
		}
	})
}

// vipDanceHints: the notes p sees now, each with its VIP and where it would like to be.
func (g *Game) vipDanceHints(p *Player, add func(gd *Guard, s string, x, y float64)) {
	if !g.vipInZone(p.pos) {
		return
	}
	for _, gd := range g.guards {
		if !vipDanceable(gd) || dist(p.pos, gd.pos) > vipDanceHint {
			continue
		}
		x, y := math.Round(g.wx(gd.pos.X)), math.Round(g.wy(gd.pos.Y))-72
		s := "♪ [" + actionHintFor(actDance, p.idx) + "] " + tr("Bailar")
		if p.danceT > 0 && dist(p.pos, gd.pos) <= vipDanceNear {
			s = "♪ " + tr("¡Sigue!") + " " + string(rune('0'+int(math.Min(9, gd.vipDanceT/vipDanceNeed*9)))) + "/9"
		}
		add(gd, s, x, y)
	}
}

func init() {
	for k, v := range map[string]string{
		"¡Qué ritmo, amigo!":     "What a groove, friend!",
		"Has bailado con un VIP": "You danced with a VIP",
		"BAILE CON VIP":          "VIP DANCE",
		"Bailar":                 "Dance",
		"¡Sigue!":                "Keep going!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
