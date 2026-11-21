package game

import (
	"flag"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// v1.4.1 (owner: "hay personajes a los que no se puede matar: cantante, payaso... que se puedan matar"):
// every artist and extra of a party can be stabbed with the normal attack. The guests (stage band, DJ, the clowns and
// hockey players of the venue acts, the statue, the photographer, the vendor, the granny...) already were; the ones
// that are actors of their own (pevPerf: the street musicians, the juggler, the mime, the waiters, the driver of the
// stalled car) and the two decorative entertainers of the birthday party (prop "entertainer": the clown/animator and the
// magician) were not. Now:
//
//   - the blow is the same as the pizza boy's and the TV crew's (pevKillPerf): a body with his clothes and blood, the
//     player's kill (witnesses, stars, streak, points); they never counted for the level, so the count of guests, the
//     BAJAS x/N and the end of the party do not change;
//   - his act ends cleanly: the audience is released, the coins/hat/balls/tray go, a partner left alive walks out;
//   - a decorative entertainer killed: the prop goes and his body lies there; the magic show of that party is over.
//
// Kept on purpose (decisions of the owner): the painter up his ladder (only by knocking the ladder, pe_painter.go) and
// the drones (pe_drone.go), which are not people.
// ---------------------------------------------------------------------------

// pevStabPerf: the knife on the nearest living one of pfs within reach (label for the body). true = someone died.
func (g *Game) pevStabPerf(p *Player, maxD float64, label string, pfs ...*pevPerf) bool {
	if p == nil {
		return false
	}
	var best *pevPerf
	bd := math.Min(maxD, tvReach)
	for _, pf := range pfs {
		if pf == nil || pf.dead {
			continue
		}
		if d := dist(p.pos, pf.pos); d <= bd {
			best, bd = pf, d
		}
	}
	if best == nil {
		return false
	}
	g.pevKillPerf(best, label)
	return true
}

// ---- the street musicians, the juggler, the mime ------------------------------------------------------------------

func (b *buskerState) pevStab(g *Game, p *Player, maxD float64) bool {
	return g.pevStabPerf(p, maxD, "Músico callejero", b.show.pf, b.second)
}

func (j *jugglerState) pevStab(g *Game, p *Player, maxD float64) bool {
	return g.pevStabPerf(p, maxD, "Malabarista", j.show.pf)
}

func (m *mimeState) pevStab(g *Game, p *Player, maxD float64) bool {
	return g.pevStabPerf(p, maxD, "Mimo", m.show.pf)
}

// buskerFlee: one of the duo was stabbed: the audience goes and the other one runs back the way he came. true = over.
func buskerFlee(g *Game, st *buskerState, dt float64) bool {
	s := &st.show
	if !st.fled {
		st.fled = true
		s.crowd.release(g, partyDice())
		s.coins = nil
		s.phase, s.t0 = showLeave, g.time
		for _, pf := range []*pevPerf{s.pf, st.second} {
			if pf != nil && !pf.dead {
				pf.path = g.lvl.PathG(pf.pos, pf.entry)
				if pf.path == nil {
					return true
				}
			}
		}
	}
	arrived := true
	for _, pf := range []*pevPerf{s.pf, st.second} {
		if pf != nil && !pf.dead && !pf.step(dt) {
			arrived = false
		}
	}
	return arrived || g.time-s.t0 > 22
}

// ---- the waiters ---------------------------------------------------------------------------------------------------

func (s *waitersState) pevStab(g *Game, p *Player, maxD float64) bool {
	var pfs []*pevPerf
	for _, w := range s.w {
		if w.phase != wDone {
			pfs = append(pfs, w.pf)
		}
	}
	if !g.pevStabPerf(p, maxD, "Camarero", pfs...) {
		return false
	}
	r := partyDice()
	s.late = 0 // the second waiter does not come any more
	alive := 0
	for _, w := range s.w {
		if w.pf.dead && w.phase != wDone {
			if len(w.tray) > 0 { // the tray falls with him
				s.shards = append(s.shards, wShard{pos: Vec{w.pf.pos.X + (r.Float64()-0.5)*20, w.pf.pos.Y + 4}, n: 3 + r.Intn(3), seed: r.Intn(97), t0: g.time})
			}
			w.phase, w.tray, w.pf.path = wDone, nil, nil
		}
		if w.phase != wDone {
			alive++
		}
	}
	if alive == 0 { // nobody left to serve: the ones walking up for a glass are free
		waitersEnd(g, s)
	}
	return true
}

// ---- the driver of the stalled car ---------------------------------------------------------------------------------

func (s *averiaState) pevStab(g *Game, p *Player, maxD float64) bool {
	if s.drv == nil || s.phase < avOut || s.phase >= avDone {
		return false
	}
	if !g.pevStabPerf(p, maxD, "Conductor", s.drv) {
		return false
	}
	s.say, s.sayT = "", 0
	return true
}

// ---- the decorative entertainers of the birthday party ---------------------------------------------------------------

// entertainerLabel: what his body is called (variant 1 is the magician, 0 the clown with the balloon).
func entertainerLabel(v int) string {
	if v == 1 {
		return "Mago"
	}
	return "Payaso"
}

// entertainerCS: the clothes of his body, like the drawing of the prop (own dice: g.rng is never moved).
func entertainerCS(pr *Prop) *CharSet {
	if pr.Var == 1 {
		sp := magicSpec(true)
		sp.noOverride = true
		return newCharSet(&sp)
	}
	sp := clownSpec(rand.New(rand.NewSource(int64(pr.X)*31+int64(pr.Y))), 1)
	sp.Shirt, sp.Shirt2, sp.Pants, sp.HatCol = hx(0xe04a5a), hx(0xf0d030), hx(0x40a0e0), hx(0x40a0e0)
	sp.noOverride = true
	return newCharSet(&sp)
}

// entertainerStab: the knife on a decorative entertainer (the magic show running at him is ended by the magician).
func (g *Game) entertainerStab(p *Player, maxD float64) bool {
	if g.lvl == nil || p == nil || g.mode != ModePlay {
		return false
	}
	var best *Prop
	bd := math.Min(maxD, tvReach)
	for _, pr := range g.lvl.Props {
		if pr.Name != "entertainer" || pr.gone {
			continue
		}
		if d := dist(p.pos, Vec{pr.X, pr.Y}); d <= bd {
			best, bd = pr, d
		}
	}
	if best == nil {
		return false
	}
	if g.pev.ready {
		for _, a := range g.pev.act {
			if m, ok := a.D.(*magicState); ok && m.prop == best && !m.dead {
				return m.pevStab(g, p, maxD)
			}
		}
	}
	g.entertainerKill(best)
	return true
}

func (g *Game) entertainerKill(pr *Prop) {
	pr.gone = true
	pf := &pevPerf{pos: Vec{pr.X, pr.Y}, dir: DirDown, cs: entertainerCS(pr)}
	g.pevKillPerf(pf, entertainerLabel(pr.Var))
}

// ---- debug: -killartnow (captures) ---------------------------------------------------------------------------------

var killArtNowF = flag.Bool("killartnow", false, "at ~2 s the decorative entertainers die, and the artist of a forced -pevent show once he performs (pe_killperf.go, debug)")

var killArtDone struct {
	lvl       *Level
	ents, act bool
}

// killArtDebug: called each frame of the party (partyevents.go) only with -killartnow.
func (g *Game) killArtDebug() {
	if !*killArtNowF || g.lvl == nil || g.time < 2 {
		return
	}
	if killArtDone.lvl != g.lvl {
		killArtDone.lvl, killArtDone.ents, killArtDone.act = g.lvl, false, false
	}
	if !killArtDone.ents {
		killArtDone.ents = true
		for _, pr := range g.lvl.Props {
			if pr.Name == "entertainer" && !pr.gone {
				g.entertainerKill(pr)
			}
		}
	}
	if killArtDone.act {
		return
	}
	for _, a := range g.pev.act {
		var s *pevShow
		label := "Músico callejero"
		switch st := a.D.(type) {
		case *buskerState:
			s = &st.show
		case *jugglerState:
			s, label = &st.show, "Malabarista"
		case *mimeState:
			s, label = &st.show, "Mimo"
		}
		if s != nil && s.phase == showAct && g.time-s.t0 > 3 && !s.pf.dead {
			killArtDone.act = true
			println("killartnow:", label, "at", int(s.pf.pos.X), int(s.pf.pos.Y), "t", int(g.time))
			g.pevKillPerf(s.pf, label)
			return
		}
	}
}

func init() {
	for es, en := range map[string]string{
		"Músico callejero": "Street musician",
		"Malabarista":      "Juggler",
		"Mimo":             "Mime",
		"Camarero":         "Waiter",
		"Conductor":        "Driver",
		"Mago":             "Magician",
		"Payaso":           "Clown",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
