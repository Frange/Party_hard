package game

import (
	"image/color"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// VISITANTES SORPRESA (v1.4.1, idea 7 of the owner): now and then a GROUP of new people walks into the party from its
// edge, does its own thing for a while and then stays as ordinary guests. Four groups, each one a party event of its
// own (own id for its news in the paper and for the capture: -pevent visita:boda[:here]), one party event "visita",
// group "visit" and Big (never two at once, never with the conga or the chairs):
//
//   - visita_baile    a dance crew (4-6, the same tracksuit and cap): they walk to the dance floor, line up in a V
//     and do a synchronised routine (same move, same beat), a few guests watch and clap; then they join the floor.
//   - visita_boda     a wedding: groom, bride (veil and bouquet), photographer and 1-2 guests who throw rice as they
//     walk in; three photos with flash, and the bride throws the bouquet backwards: some women of the party run for it
//     and the first one there catches it.
//   - visita_turistas a guided tour: the guide with a raised umbrella and 4-6 tourists (bucket hats, cameras) walk his
//     steps through two or three stops; at every stop the guide explains and the cameras flash.
//   - visita_famoso   a celebrity (no name: just "una celebridad") with 2-3 bodyguards in black: they walk to the bar or
//     an open spot, fans crowd around asking for autographs and the bodyguards keep them back.
//
// THE COUNT (decided here, coherent with BAJAS x/N, cap.go): the visitors ARE guests, exactly like the ones a limousine
// brings: each one asks guestRoom() (if the party is full or closing there is no visit, or a smaller one: a group
// needs at least its minimum) and adds g.total++. They never leave: after the act they are ordinary guests (they can
// be killed, they see, scream, report and flee like anybody, and the party ends when they are dead too). Nothing is
// saved. The guests they hold are the usual pevMem: anything of the game that takes one of them (a murder seen, the
// police, a fright) simply lets him go; if the leader is taken or the police arrive, the act ends and everybody is
// released (the dancers get their own beat back).
//
// WHEN: "sometimes": ONE event "visita" (14 % of the parties where a group fits) picks one of the groups that fit, from minute 1 to 4, once.
// All the dice are partyDice(); g.rng is never moved.
// ---------------------------------------------------------------------------

const (
	vsWalk = iota // the leader walks to the next stop, the others walk his steps
	vsStop        // a short stop on the way (the tourists)
	vsAct         // the act at the last stop
)

const visitProb = 0.14 // one party in seven, more or less (where at least one group fits)

const (
	visitLegMax   = 40.0 // seconds a leg may take
	visitStopLen  = 5.0  // a stop of the tour
	visitMinGuest = 14   // parties with fewer guests get no visit
)

// visitKind: what makes each group different.
type visitKind struct {
	id, name string
	min, max int
	gap      float64 // distance between two in the line
	actLen   float64
	arrive   string // the line of the news ticker when they come in
}

var visitKinds = map[string]*visitKind{
	"visita_baile":    {id: "visita_baile", name: "Visita: equipo de baile", min: 4, max: 6, gap: 13, actLen: 22, arrive: "¡Llega un equipo de baile!"},
	"visita_boda":     {id: "visita_boda", name: "Visita: una boda", min: 4, max: 5, gap: 13, actLen: 22, arrive: "¡Una boda entra en la fiesta!"},
	"visita_turistas": {id: "visita_turistas", name: "Visita: turistas", min: 4, max: 6, gap: 13, actLen: 9, arrive: "¡Una excursión de turistas!"},
	"visita_famoso":   {id: "visita_famoso", name: "Visita: una celebridad", min: 3, max: 4, gap: 12, actLen: 16, arrive: "¡Llega una celebridad con guardaespaldas!"},
}

var visitArrive = pevTexts("¡Llega un equipo de baile!", "¡Una boda entra en la fiesta!", "¡Una excursión de turistas!", "¡Llega una celebridad con guardaespaldas!")

var (
	visitDanceCount = pevTexts("¡Cinco, seis, siete, ocho!", "¡Al ritmo, equipo!", "¡Y arriba!", "¡Ahora todos!")
	visitDanceFans  = pevTexts("¡Qué nivel!", "¡Otra, otra!", "¡Están sincronizados!", "¡Vaya pasos!")
	visitJoinLines  = pevTexts("¡A la pista!", "¡Ahora bailad vosotros!")
	visitRice       = pevTexts("¡Vivan los novios!", "¡Que se besen!", "¡Arroz, arroz!")
	visitPhoto      = pevTexts("¡Sonreíd!", "¡Patata!", "¡Una más!")
	visitBouquet    = pevTexts("¡Ahí va el ramo!", "¡Lo cogí!", "¡Casi!", "¡Era mío!", "¿Nadie lo quiere?")
	visitGuide      = pevTexts("¡A la derecha, una fiesta típica!", "¡Fotos, pero sin flash!", "¡Seguid el paraguas!",
		"¡Esto es arte moderno!", "¡No os separéis!", "¡Aquí bailan los locales!")
	visitTourist = pevTexts("¡Qué bonito!", "¡Foto, foto!", "¿Esto entra en el precio?", "¡Mira, un local!")
	visitFans    = pevTexts("¡Un autógrafo!", "¡Una foto, por favor!", "¡Te quiero!", "¡Fírmame aquí!")
	visitGuards  = pevTexts("¡Atrás!", "Sin fotos, por favor", "¡Dejad paso!")
	visitCeleb   = pevTexts("¡Hola, hola!", "¡Gracias, gracias!", "¡Os quiero a todos!")
)

// visitIDs: the four groups (their ids name their news in the paper and the capture stage: -pevent visita:boda[:here]).
var visitIDs = []string{"visita_baile", "visita_boda", "visita_turistas", "visita_famoso"}

func init() {
	registerPartyEvent(&partyEvent{ID: "visita", Name: "Visitantes sorpresa", Group: "visit", Big: true,
		Prob: visitProb, AtMin: 60, AtMax: 240, Dur: 60,
		Eligible: func(g *Game, t partyTraits) bool { return len(visitFits(t)) > 0 },
		Start:    visitStartAny,
		Items:    visitItems,
		Update:   pevGuard(visitUpdate, func(g *Game, a *partyAct) { s, _ := a.D.(*visitState); visitEnd(g, s) })})
}

// visitFits: the groups that fit this party.
func visitFits(t partyTraits) []*visitKind {
	var out []*visitKind
	for _, id := range visitIDs {
		if visitEligible(id, t) {
			out = append(out, visitKinds[id])
		}
	}
	return out
}

// visitDemo: the capture stage of -pevent visita:<group>[:here] (group "" = any).
func visitDemo() (kind string, here bool) {
	d := pevDemo("visita")
	k, rest, _ := strings.Cut(d, ":")
	if k == "here" {
		return "", true
	}
	if k != "" {
		k = "visita_" + k
	}
	return k, rest == "here"
}

// visitStartAny: one of the groups that fit, with the party's own dice (or the one the capture asks for).
func visitStartAny(g *Game, a *partyAct) bool {
	fits := visitFits(g.pev.traits)
	if want, _ := visitDemo(); want != "" && visitKinds[want] != nil {
		fits = []*visitKind{visitKinds[want]}
	}
	if len(fits) == 0 {
		return false
	}
	k := fits[partyDice().Intn(len(fits))]
	if !visitStart(g, a, k) {
		return false
	}
	if g.pev.ran == nil {
		g.pev.ran = map[string]bool{}
	}
	g.pev.ran[k.id] = true // the paper tells about this very group (newspaper_events.go)
	g.stat("pev_"+k.id, 1)
	return true
}

// visitEligible: where each group fits (every party with somewhere to walk; the crew needs a dance floor).
func visitEligible(id string, t partyTraits) bool {
	if !t.roam || t.guests < visitMinGuest {
		return false
	}
	switch id {
	case "visita_baile":
		return t.dance
	case "visita_famoso":
		return t.icon != "station" // nobody flies a celebrity to space for a party
	}
	return true
}

type visitFlash struct {
	pos Vec
	t0  float64
}

type visitState struct {
	kind       *visitKind
	mem        []*pevMem          // 0 = the leader
	offs       map[*Guest]float64 // their own beat (the crew dances in step: put back at the end)
	trail      pevTrail
	stops      []Vec
	leg        int
	phase      int
	t0         float64
	nextRepath float64
	nextLine   float64
	last       Vec
	fans       pevCrowd
	step       int
	nextStep   float64
	flashes    []visitFlash
	// the wedding
	bqFrom, bqTo Vec
	bqT0         float64 // 0 = not thrown
	catchers     []*pevMem
	caught       *Guest
	// the dance crew
	anim int
	// the police were already there when they came
	police bool
}

func (s *visitState) pevHas(gu *Guest) bool {
	return pevHasIn(s.mem, gu) || s.fans.pevHas(gu) || pevHasIn(s.catchers, gu)
}

func (s *visitState) is(id string) bool { return s.kind.id == id }

// ---- the people ----------------------------------------------------------------------------------------------------

// visitPerson: a random party-goer of the given sex (own dice), plain, without masks, hats or things in the hands.
func visitPerson(r *rand.Rand, female bool) CharSpec {
	var s CharSpec
	for i := 0; i < 24; i++ {
		s = genericSpec(r)
		if s.Female == female {
			break
		}
	}
	s.Female = female
	s.Hat, s.Glasses, s.Carry, s.MaskKind, s.Weapon, s.Ride, s.Censor = HatNone, GlassNone, HoldNone, 0, 0, 0, false
	s.Mask, s.Cape, s.Pattern = color.RGBA{}, color.RGBA{}, 0
	s.noOverride = true
	return s
}

var visitCrewCols = [][2]uint32{{0xe0306a, 0x1a1a24}, {0x30b0e0, 0xf4f4f4}, {0xf0c020, 0x1a1a24}, {0x40d070, 0x202a20}}

// visitSpecs: the clothes of the group (n people, the leader first).
func visitSpecs(id string, r *rand.Rand, n int) []CharSpec {
	out := make([]CharSpec, 0, n)
	switch id {
	case "visita_baile":
		c := visitCrewCols[r.Intn(len(visitCrewCols))]
		for i := 0; i < n; i++ {
			s := visitPerson(r, r.Intn(2) == 0)
			s.Top, s.Bottom, s.Shirt, s.Shirt2, s.Pants, s.Shoes = TopHoodie, BotPants, hx(c[0]), hx(c[1]), hx(c[1]), hx(0xf4f4f4)
			s.Hat, s.HatCol = HatCap, hx(c[0])
			out = append(out, s)
		}
	case "visita_boda":
		groom := visitPerson(r, false)
		groom.Top, groom.Bottom, groom.Shirt, groom.Shirt2, groom.Pants, groom.Shoes = TopSuit, BotPants, hx(0x22222a), hx(0xf4f4f4), hx(0x22222a), hx(0x101014)
		bride := visitPerson(r, true)
		bride.Top, bride.Bottom, bride.Shirt, bride.Shirt2, bride.Pants, bride.Shoes = TopDress, BotSkirt, hx(0xfafaf4), hx(0xfafaf4), hx(0xfafaf4), hx(0xf0f0f0)
		bride.Hair2, bride.Pattern, bride.Accent = HairLong, 0, hx(0xfafaf4)
		photo := visitPerson(r, r.Intn(2) == 0)
		photo.Top, photo.Shirt, photo.Pants, photo.Carry = TopVest, hx(0x6a6a52), hx(0x3a3a40), HoldCamera
		out = append(out, groom, bride, photo)
		for len(out) < n {
			f := r.Intn(2) == 0
			s := visitPerson(r, f)
			if f {
				s.Top, s.Shirt, s.Shirt2 = TopDress, hx(pick(r, []uint32{0xd06aa0, 0x6a8ad0, 0xe0a040})), hx(0xf4f4f4)
			} else {
				s.Top, s.Shirt, s.Shirt2, s.Pants = TopSuit, hx(0x3a4a6a), hx(0xf4f4f4), hx(0x3a4a6a)
			}
			out = append(out, s)
		}
	case "visita_turistas":
		guide := visitPerson(r, r.Intn(2) == 0)
		guide.Top, guide.Shirt, guide.Shirt2, guide.Hat, guide.HatCol = TopVest, hx(0xf08a20), hx(0xf4f4f4), HatCap, hx(0xf08a20)
		out = append(out, guide)
		for len(out) < n {
			s := visitPerson(r, r.Intn(2) == 0)
			s.Top, s.Bottom, s.Shirt, s.Shirt2 = TopHawaiian, BotShorts, hx(pick(r, []uint32{0x30a0d0, 0xe05050, 0x60c060, 0xf0d040})), hx(0xf4f4f4)
			s.Hat, s.HatCol = HatBucket, hx(pick(r, []uint32{0xf4f0e0, 0xd0c090, 0x90c0e0}))
			if len(out)%2 == 1 {
				s.Carry = HoldCamera
			}
			if r.Intn(3) == 0 {
				s.Glasses = GlassShades
			}
			out = append(out, s)
		}
	case "visita_famoso":
		star := visitPerson(r, r.Intn(2) == 0)
		star.Top, star.Shirt, star.Shirt2, star.Pants, star.Shoes, star.Glasses = TopSuit, hx(0xe8c040), hx(0x1a1a20), hx(0xf4f4f4), hx(0xf4f4f4), GlassShades
		if !star.Female {
			star.Hair2 = HairPompadour
		}
		out = append(out, star)
		for len(out) < n {
			s := visitPerson(r, false)
			s.Top, s.Bottom, s.Shirt, s.Shirt2, s.Pants, s.Shoes = TopSuit, BotPants, hx(0x16161c), hx(0x16161c), hx(0x16161c), hx(0x0a0a0e)
			s.Glasses, s.Hair2, s.Body = GlassShades, HairBald, BodyBig
			out = append(out, s)
		}
	}
	return out
}

// ---- places -------------------------------------------------------------------------------------------------------

// visitPlace: where the act happens (the dance floor for the crew, the bar for the celebrity, else an open spot).
func (g *Game) visitPlace(id string, r *rand.Rand) (Vec, bool) {
	l := g.lvl
	switch id {
	case "visita_baile":
		d := l.Def.Dance
		for i := 0; i < 60 && len(d) > 0; i++ {
			p := l.RandomIn(r, d[r.Intn(len(d))])
			if g.pevClear(p, 26) && (pevDebugOn("visita") || g.pevPlayerFar(p, 60)) {
				return p, true
			}
		}
		return Vec{}, false
	case "visita_famoso":
		for _, pr := range l.Props {
			if pr.gone || pr.Name != "bar" && pr.Name != "minibar" {
				continue
			}
			p := Vec{pr.Foot.X + pr.Foot.W/2, pr.Foot.Y + pr.Foot.H + 30}
			if g.pevClear(p, 22) && g.pevPlayerFar(p, 60) {
				return p, true
			}
		}
	}
	return g.pevSpot(r, 26, false)
}

// visitEntry: where the group comes in: a walkable point near the edge of the level, far from the players, 140-280 px
// from the place, with a way there.
func (g *Game) visitEntry(id string, r *rand.Rand, place Vec) (Vec, bool) {
	l := g.lvl
	W, H := l.Def.W, l.Def.H
	edge := func(p Vec) float64 { return math.Min(math.Min(p.X, W-p.X), math.Min(p.Y, H-p.Y)) }
	var pts []Vec
	for i := 0; i < 200 && len(pts) < 50; i++ {
		p := l.NearestFree(l.RandomRoam(r))
		if !l.Free(p) || l.SolidP(p.X, p.Y) || l.badGround(p) || l.InPool(p) || dist(p, place) < 140 || dist(p, place) > 280 || !g.pevPlayerFar(p, 100) {
			continue
		}
		pts = append(pts, p)
	}
	if _, here := visitDemo(); here { // the capture (-pevent id:here): they come in close to their place
		for i := 0; i < 80; i++ {
			a := r.Float64() * 2 * math.Pi
			p := l.NearestFree(Vec{place.X + math.Cos(a)*60, place.Y + math.Sin(a)*45})
			if l.Free(p) && !l.InPool(p) && l.PathG(p, place) != nil {
				return p, true
			}
		}
		return Vec{}, false
	}
	if len(pts) == 0 {
		return Vec{}, false // no way in from the edge now: they try again in a few seconds
	}
	for k := 0; k < len(pts); k++ { // the nearest to the edge first
		for j := k + 1; j < len(pts); j++ {
			if edge(pts[j]) < edge(pts[k]) {
				pts[j], pts[k] = pts[k], pts[j]
			}
		}
	}
	for _, p := range pts {
		if l.PathG(p, place) != nil {
			return p, true
		}
	}
	return Vec{}, false
}

// ---- start / end --------------------------------------------------------------------------------------------------

func visitStart(g *Game, a *partyAct, k *visitKind) bool {
	r := partyDice()
	if g.policeCalled && !pevDebugOn("visita") {
		return false // nobody walks into a party with the police at the door
	}
	n := k.min + r.Intn(k.max-k.min+1)
	if room := g.guestRoom(); room < n {
		n = room
	}
	if n < k.min {
		return false // the party is full (or closing): they come another day
	}
	place, ok := g.visitPlace(k.id, r)
	if !ok {
		return false
	}
	entry, ok := g.visitEntry(k.id, r, place)
	if !ok {
		return false
	}
	st := &visitState{kind: k, t0: g.time, police: g.policeCalled, offs: map[*Guest]float64{}}
	if k.id == "visita_turistas" { // one or two stops on the way
		for i := 0; i < 50 && len(st.stops) < 2; i++ {
			p := g.lvl.NearestFree(g.lvl.RandomRoam(r))
			from := entry
			if len(st.stops) > 0 {
				from = st.stops[len(st.stops)-1]
			}
			if d := dist(p, from); d > 70 && d < 200 && g.pevClear(p, 18) && g.lvl.PathG(from, p) != nil && g.lvl.PathG(p, place) != nil {
				st.stops = append(st.stops, p)
			}
		}
	}
	st.stops = append(st.stops, place)
	if g.lvl.PathG(entry, st.stops[0]) == nil {
		return false
	}
	// they walk in: the leader first, the others behind him
	specs := visitSpecs(k.id, r, n)
	fwd := faceVec(entry, st.stops[0])
	for i, sp := range specs {
		sp := sp
		p := g.lvl.NearestFree(Vec{entry.X - fwd.X*float64(i)*6, entry.Y - fwd.Y*float64(i)*6})
		gu := &Guest{pos: p, dir: faceTo(entry, st.stops[0]), cs: newCharSet(&sp), style: r.Intn(4), off: r.Float64() * 6,
			state: gIdle, timer: 9999, role: r.Intn(2), keep: true}
		g.guests = append(g.guests, gu)
		g.total++ // one more to count (BAJAS x/N), like every guest a limousine brings
		m := &pevMem{gu: gu, idx: i}
		m.hold(gIdle)
		st.mem = append(st.mem, m)
		st.offs[gu] = gu.off
	}
	st.trail.add(entry)
	st.last = entry
	a.D = st
	if !g.pevSendTo(st.mem[0], st.stops[0]) {
		visitEnd(g, st) // he cannot walk: they are simply guests from now on
		return true
	}
	g.say(k.arrive)
	g.snd.Play("alert")
	st.nextLine = g.time + 2
	a.D = st
	if pevDebugOn("visita") {
		pevDebugLog(g, k.id+" first stop", st.stops[0]) // the capture aims at the first stop (the tourists stop on the way)
	}
	return true
}

// visitEnd: everybody is let go (they stay as guests); the crew gets its own beat back.
func visitEnd(g *Game, st *visitState) {
	if st == nil {
		return
	}
	r := partyDice()
	for gu, off := range st.offs {
		gu.off = off
	}
	pevReleaseAll(st.mem, r)
	st.fans.release(g, r)
	pevReleaseAll(st.catchers, r)
	st.mem, st.catchers = nil, nil
}

// ---- update -------------------------------------------------------------------------------------------------------

func visitIdle(m *pevMem) bool { return m.gu.state == gIdle && m.gu.timer > 1000 }

func visitUpdate(g *Game, a *partyAct, dt float64) bool {
	st, ok := a.D.(*visitState)
	if !ok || st == nil || len(st.mem) == 0 {
		return true
	}
	r := partyDice()
	lead := st.mem[0]
	if !lead.mine() || g.policeCalled && !st.police { // the leader is taken (dead, scared...) or the police came: it is over
		visitEnd(g, st)
		return true
	}
	rest := pevPruneMems(st.mem[1:])
	st.mem = append(st.mem[:1], rest...)
	if len(st.mem) < 2 {
		visitEnd(g, st)
		return true
	}
	switch st.phase {
	case vsWalk:
		lead.want = gGoto
		if visitIdle(lead) { // arrived at a stop
			lead.want = gIdle
			lead.keep()
			if st.leg >= len(st.stops)-1 {
				visitActStart(g, st, r)
				return false
			}
			st.phase, st.t0 = vsStop, g.time
			st.flashes = nil
			lead.gu.icon, lead.gu.iconT = pevPick(r, visitGuide), 2.6
			for _, m := range st.mem[1:] {
				g.pevSendTo(m, g.lvl.NearestFree(Vec{lead.gu.pos.X + (r.Float64()-0.5)*40, lead.gu.pos.Y + 14 + r.Float64()*16}))
			}
			return false
		}
		if g.time-st.t0 > visitLegMax*float64(st.leg+1) {
			visitEnd(g, st)
			return true
		}
		visitFollow(g, st)
		visitWalkLines(g, st, r)
	case vsStop:
		lead.keep()
		for _, m := range st.mem[1:] {
			if visitIdle(m) {
				m.want = gIdle
				m.keep()
				m.gu.dir = faceTo(m.gu.pos, lead.gu.pos)
			}
		}
		visitTouristFlashes(g, st, r)
		if g.time-st.t0 > visitStopLen {
			st.leg++
			st.phase, st.t0 = vsWalk, g.time
			st.trail = pevTrail{}
			st.trail.add(lead.gu.pos)
			if !g.pevSendTo(lead, st.stops[st.leg]) {
				visitEnd(g, st)
				return true
			}
		}
	case vsAct:
		return visitAct(g, st, r)
	}
	return false
}

// visitFollow: the others keep their place in the line behind the leader (the steps he walked).
func visitFollow(g *Game, st *visitState) {
	lead := st.mem[0].gu
	if dist(lead.pos, st.last) > 0.01 {
		st.trail.add(lead.pos)
	}
	st.last = lead.pos
	if g.time >= st.nextRepath {
		st.nextRepath = g.time + 0.45
		for i, m := range st.mem[1:] {
			slot := st.trail.at(float64(i+1) * st.kind.gap)
			if dist(m.gu.pos, slot) > 9 {
				g.pevSendTo(m, slot)
			}
		}
	}
	for _, m := range st.mem[1:] {
		if visitIdle(m) {
			m.want = gIdle
			m.keep()
			m.gu.dir = lead.dir
		}
	}
}

// visitWalkLines: what they say on the way in (the wedding guests cheer, the guide talks).
func visitWalkLines(g *Game, st *visitState, r *rand.Rand) {
	if g.time < st.nextLine {
		return
	}
	st.nextLine = g.time + 2.6 + r.Float64()*1.4
	var lines []string
	who := st.mem[r.Intn(len(st.mem))].gu
	switch st.kind.id {
	case "visita_boda":
		lines = visitRice
		if len(st.mem) > 3 {
			who = st.mem[3+r.Intn(len(st.mem)-3)].gu
		}
	case "visita_turistas":
		lines, who = visitGuide, st.mem[0].gu
	case "visita_famoso":
		lines, who = visitCeleb, st.mem[0].gu
	default:
		return
	}
	if who.icon == "" {
		who.icon, who.iconT = pevPick(r, lines), 2.2
	}
}

// visitTouristFlashes: at a stop the tourists take photos (a flash now and then) and say something.
func visitTouristFlashes(g *Game, st *visitState, r *rand.Rand) {
	if g.time < st.nextStep {
		return
	}
	st.nextStep = g.time + 0.7 + r.Float64()*0.8
	m := st.mem[1+r.Intn(len(st.mem)-1)]
	if !visitIdle(m) {
		return
	}
	st.flashes = append(st.flashes, visitFlash{pos: Vec{m.gu.pos.X + 5, m.gu.pos.Y - 26}, t0: g.time})
	if m.gu.icon == "" && r.Float64() < 0.4 {
		m.gu.icon, m.gu.iconT = pevPick(r, visitTourist), 2
	}
	g.snd.Play("spark")
}

// ---- the acts -----------------------------------------------------------------------------------------------------

var visitChoreo = []int{AnimDance4, AnimDance5, AnimPirouette, AnimDance8, AnimWave, AnimDance9, AnimDance6, AnimCheer}

func visitActStart(g *Game, st *visitState, r *rand.Rand) {
	st.phase, st.t0, st.step, st.nextStep = vsAct, g.time, 0, g.time+1
	st.flashes = nil
	lead := st.mem[0].gu
	c := lead.pos
	switch st.kind.id {
	case "visita_baile": // a V behind the leader, facing the room
		for i, m := range st.mem[1:] {
			row := float64(i/2 + 1)
			side := 1.0
			if i%2 == 1 {
				side = -1
			}
			g.pevSendTo(m, g.lvl.NearestFree(Vec{c.X + side*row*15, c.Y - row*10}))
		}
	case "visita_boda": // the bride beside the groom, the photographer in front of them, the guests at the sides
		for i, m := range st.mem[1:] {
			var p Vec
			switch i {
			case 0:
				p = Vec{c.X + 12, c.Y}
			case 1:
				p = Vec{c.X + 6, c.Y + 34}
			default:
				p = Vec{c.X - 22 + float64(i-2)*56, c.Y + 6}
			}
			g.pevSendTo(m, g.lvl.NearestFree(p))
		}
	case "visita_turistas":
		for _, m := range st.mem[1:] {
			g.pevSendTo(m, g.lvl.NearestFree(Vec{c.X + (r.Float64()-0.5)*44, c.Y + 14 + r.Float64()*16}))
		}
		lead.icon, lead.iconT = pevPick(r, visitGuide), 2.6
	case "visita_famoso": // the bodyguards around him
		n := len(st.mem) - 1
		for i, m := range st.mem[1:] {
			an := math.Pi/2 + float64(i)*2*math.Pi/float64(n)
			g.pevSendTo(m, g.lvl.NearestFree(Vec{c.X + math.Cos(an)*16, c.Y + math.Sin(an)*12}))
		}
		st.fans.gather(g, r, c, 5, 34, 48, func(gu *Guest) bool { return pevHasIn(st.mem, gu) })
	}
}

// visitAct: the act of each group at its place. true = over (everybody released).
func visitAct(g *Game, st *visitState, r *rand.Rand) bool {
	lead := st.mem[0]
	age := g.time - st.t0
	settled := func(m *pevMem) bool {
		if visitIdle(m) {
			m.want = gIdle
			m.keep()
			return true
		}
		return m.want == gFun && m.mine()
	}
	switch st.kind.id {
	case "visita_baile":
		ready := true
		for _, m := range st.mem {
			if !settled(m) {
				ready = false
			}
		}
		if st.step == 0 {
			if ready || age > 7 {
				st.step = 1
				st.nextStep = g.time + 0.1
				lead.gu.icon, lead.gu.iconT = visitDanceCount[0], 2.2
				st.fans.gather(g, r, lead.gu.pos, 4, 44, 60, func(gu *Guest) bool { return pevHasIn(st.mem, gu) })
			}
			return false
		}
		if g.time >= st.nextStep { // a new move, the same for all, on the same beat
			st.nextStep = g.time + 2.4
			st.anim = visitChoreo[(st.step-1)%len(visitChoreo)]
			st.step++
			for _, m := range st.mem {
				if m.mine() {
					m.pose(st.anim)
					m.gu.off, m.gu.dir = 0, DirDown
				}
			}
			if st.step%3 == 0 && lead.gu.icon == "" {
				lead.gu.icon, lead.gu.iconT = pevPick(r, visitDanceCount[1:]), 2
			}
		}
		for _, m := range st.mem {
			if m.mine() {
				m.keep()
			}
		}
		st.fans.update(g, r, nil, 0, nil)
		if st.step%4 == 2 {
			for _, m := range st.fans.mem {
				if m.gu.icon == "" && r.Float64() < 0.02 {
					m.gu.icon, m.gu.iconT = pevPick(r, visitDanceFans), 2
				}
			}
		}
		if age > st.kind.actLen {
			visitDanceJoin(g, st, r)
			return true
		}
	case "visita_boda":
		for _, m := range st.mem {
			settled(m)
		}
		bride := lead
		if len(st.mem) > 1 {
			bride = st.mem[1]
		}
		var photo *pevMem
		if len(st.mem) > 2 && st.mem[2].idx == 2 {
			photo = st.mem[2]
		}
		switch {
		case age < 9: // the photos
			lead.gu.dir, bride.gu.dir = DirDown, DirDown
			if photo != nil && visitIdle(photo) {
				photo.gu.dir = DirUp
				if g.time >= st.nextStep && age > 2.5 && st.step < 3 {
					st.nextStep = g.time + 1.8
					st.step++
					st.flashes = append(st.flashes, visitFlash{pos: Vec{photo.gu.pos.X, photo.gu.pos.Y - 30}, t0: g.time})
					g.snd.Play("spark")
					if photo.gu.icon == "" {
						photo.gu.icon, photo.gu.iconT = pevPick(r, visitPhoto), 1.6
					}
				}
			}
		case st.bqT0 == 0: // she turns round and throws the bouquet backwards
			if bride.idx != 1 {
				return age > st.kind.actLen
			}
			bride.gu.dir = DirUp
			if bride.gu.icon == "" && age < 10 {
				bride.gu.icon, bride.gu.iconT = visitBouquet[0], 1.8
			}
			if age > 10.5 {
				visitThrow(g, st, bride, r)
			}
		default:
			visitCatch(g, st, r)
			if age > st.kind.actLen || st.caught != nil && g.time-st.bqT0 > 5 {
				return visitDone(g, st)
			}
		}
	case "visita_turistas":
		for _, m := range st.mem[1:] {
			if visitIdle(m) {
				m.want = gIdle
				m.keep()
				m.gu.dir = faceTo(m.gu.pos, lead.gu.pos)
			}
		}
		lead.keep()
		visitTouristFlashes(g, st, r)
		if age > st.kind.actLen {
			return visitDone(g, st)
		}
	case "visita_famoso":
		lead.keep()
		if !(lead.want == gFun && lead.mine()) && age > 1 && visitIdle(lead) {
			lead.pose(AnimWave)
		}
		lead.gu.dir = DirDown
		for _, m := range st.mem[1:] {
			if visitIdle(m) {
				m.want = gIdle
				m.keep()
				m.gu.dir = faceTo(lead.gu.pos, m.gu.pos) // looking out, at the fans
			}
		}
		st.fans.update(g, r, nil, 0, nil)
		if g.time >= st.nextStep {
			st.nextStep = g.time + 1.6 + r.Float64()
			if len(st.fans.mem) > 0 {
				f := st.fans.mem[r.Intn(len(st.fans.mem))].gu
				if f.icon == "" {
					f.icon, f.iconT = pevPick(r, visitFans), 2
				}
				if r.Float64() < 0.5 {
					st.flashes = append(st.flashes, visitFlash{pos: Vec{f.pos.X + 4, f.pos.Y - 26}, t0: g.time})
				}
			}
			if gd := st.mem[1+r.Intn(len(st.mem)-1)].gu; gd.icon == "" && r.Float64() < 0.5 {
				gd.icon, gd.iconT = pevPick(r, visitGuards), 2
			} else if lead.gu.icon == "" && r.Float64() < 0.3 {
				lead.gu.icon, lead.gu.iconT = pevPick(r, visitCeleb), 2
			}
		}
		if age > st.kind.actLen {
			return visitDone(g, st)
		}
	}
	return false
}

func visitDone(g *Game, st *visitState) bool {
	visitEnd(g, st)
	return true
}

// visitDanceJoin: the routine is over: the crew joins the dance floor like any dancer; the audience goes.
func visitDanceJoin(g *Game, st *visitState, r *rand.Rand) {
	crew := st.mem
	if len(crew) > 0 && crew[0].gu.icon == "" {
		crew[0].gu.icon, crew[0].gu.iconT = pevPick(r, visitJoinLines), 2
	}
	visitEnd(g, st)
	for _, m := range crew {
		gu := m.gu
		if gu.out() || !lifeFree(gu) || gu.state != gIdle {
			continue
		}
		gu.state, gu.timer, gu.path, gu.moving, gu.dur = gDance, 8+r.Float64()*8, nil, false, 0
	}
}

// visitThrow: the bouquet flies behind the bride; some women of the party run for it.
func visitThrow(g *Game, st *visitState, bride *pevMem, r *rand.Rand) {
	b := bride.gu.pos
	st.bqFrom = Vec{b.X, b.Y - 30}
	st.bqTo = b
	for i := 0; i < 30; i++ {
		p := g.lvl.NearestFree(Vec{b.X + (r.Float64()-0.5)*40, b.Y + 42 + r.Float64()*18})
		if g.lvl.Free(p) && !g.lvl.InPool(p) {
			st.bqTo = p
			break
		}
	}
	st.bqT0 = g.time
	g.snd.Play("spark")
	for _, gu := range g.guests {
		if len(st.catchers) >= 4 {
			break
		}
		if gu.cs == nil || gu.cs.Spec == nil || !gu.cs.Spec.Female || pevHasIn(st.mem, gu) || !g.pevFreeGuest(gu) || dist(gu.pos, st.bqTo) > 170 {
			continue
		}
		m := &pevMem{gu: gu}
		if g.pevSendTo(m, g.lvl.NearestFree(Vec{st.bqTo.X + (r.Float64()-0.5)*6, st.bqTo.Y + (r.Float64()-0.5)*4})) {
			st.catchers = append(st.catchers, m)
		}
	}
}

// visitCatch: the first one to reach the bouquet keeps it; the others complain.
func visitCatch(g *Game, st *visitState, r *rand.Rand) {
	st.catchers = pevPruneMems(st.catchers)
	if st.caught != nil || g.time-st.bqT0 < 1 {
		return
	}
	var best *pevMem
	for _, m := range st.catchers {
		if d := dist(m.gu.pos, st.bqTo); d < 10 && (best == nil || d < dist(best.gu.pos, st.bqTo)) {
			best = m
		}
	}
	if best == nil && g.time-st.bqT0 > 7 && len(st.catchers) > 0 { // nobody quite got there: the nearest one picks it up
		best = st.catchers[0]
		for _, m := range st.catchers {
			if dist(m.gu.pos, st.bqTo) < dist(best.gu.pos, st.bqTo) {
				best = m
			}
		}
	}
	if best == nil {
		if len(st.catchers) == 0 && g.time-st.bqT0 > 2.5 && st.caught == nil && st.mem[0].gu.icon == "" {
			st.mem[0].gu.icon, st.mem[0].gu.iconT = visitBouquet[4], 2
			st.caught = st.mem[0].gu // the groom picks it up himself
		}
		return
	}
	st.caught = best.gu
	best.gu.icon, best.gu.iconT = visitBouquet[1], 2.4
	g.snd.Play("spark")
	for _, m := range st.catchers {
		if m != best {
			m.gu.icon, m.gu.iconT = pevPick(r, visitBouquet[2:4]), 2
		}
		if visitIdle(m) {
			m.keep()
		}
	}
}

// ---- drawing ------------------------------------------------------------------------------------------------------

var (
	visitUmbrella = []color.RGBA{{0xe0, 0x30, 0x40, 255}, {0xf8, 0xf4, 0xea, 255}}
	visitFlower   = []color.RGBA{{0xf0, 0x6a, 0x9a, 255}, {0xf8, 0xf4, 0xea, 255}, {0xf0, 0xd0, 0x40, 255}}
	visitLeaf     = color.RGBA{0x40, 0x9a, 0x40, 255}
	visitRiceCol  = color.RGBA{0xf8, 0xf8, 0xf0, 255}
)

// drawGuideUmbrellaPix: the guide's raised umbrella over a head (top = y of the top of the head).
func drawGuideUmbrellaPix(plot plotFn, cx, top, px int, k func(float64) int) {
	plot(cx+k(5), top-k(12), px, k(16), pevInk)
	w := k(16)
	for i := 0; i < 4; i++ {
		c := visitUmbrella[i%2]
		row := k(float64(i))
		plot(cx+k(5)-w/2+row, top-k(16)+row, w-2*row, maxI(px, k(1)), c)
	}
	plot(cx+k(5)-w/2, top-k(12), w, px, visitUmbrella[0])
	plot(cx+k(5), top-k(18), px, k(2), pevInk)
}

// drawVeilPix: the bride's veil and tiara (as the honoree of the hen party, pe_bachelor.go).
func drawVeilPix(plot plotFn, cx, cy, px int, k func(float64) int) {
	top := cy - k(31)
	plot(cx-5*px, top-px, 10*px, 3*px, baVeil)
	plot(cx-6*px, top+2*px, 12*px, k(14), baVeil)
	plot(cx-3*px, top-3*px, 7*px, px, color.RGBA{0xd8, 0xe8, 0xf8, 255})
}

// drawBouquetPix: a small bunch of flowers centred on (x, y).
func drawBouquetPix(plot plotFn, x, y, px int) {
	plot(x, y+2*px, px, 3*px, visitLeaf)
	for i, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {0, 0}} {
		plot(x+d[0]*2*px-px/2, y+d[1]*2*px, 2*px, 2*px, visitFlower[i%len(visitFlower)])
	}
}

// drawFlashPix: a camera flash (a white star) at (x, y), u in 0..1 of its life.
func drawFlashPix(plot plotFn, x, y, px int, u float64) {
	n := 5 - int(u*4)
	if n < 1 {
		return
	}
	fc := color.RGBA{0xff, 0xfb, 0xe0, 255}
	plot(x-n*px, y, (2*n+1)*px, px, fc)
	plot(x, y-n*px, px, (2*n+1)*px, fc)
	plot(x-px, y-px, 3*px, 3*px, pevWhite)
}

func visitItems(g *Game, dst *ebiten.Image, a *partyAct, items []drawItem) []drawItem {
	st, ok := a.D.(*visitState)
	if !ok || st == nil {
		return items
	}
	plot := g.plotter(dst)
	k := g.pevK()
	px := g.pevPx()
	for i, m := range st.mem {
		i, m := i, m
		gu := m.gu
		if gu.out() {
			continue
		}
		switch {
		case st.is("visita_turistas") && i == 0:
			items = append(items, drawItem{gu.pos.Y + 0.2, func() {
				cx, cy := g.pevXY(gu.pos)
				drawGuideUmbrellaPix(plot, cx, cy-k(31), px, k)
			}})
		case st.is("visita_boda") && m.idx == 1:
			items = append(items, drawItem{gu.pos.Y + 0.2, func() {
				cx, cy := g.pevXY(gu.pos)
				drawVeilPix(plot, cx, cy, px, k)
				if st.bqT0 == 0 {
					drawBouquetPix(plot, cx+k(6), cy-k(20), px)
				}
			}})
		}
	}
	// the rice over the couple while they walk in
	if st.is("visita_boda") && st.phase == vsWalk {
		c := st.mem[0].gu
		items = append(items, drawItem{c.pos.Y + 0.4, func() {
			cx, cy := g.pevXY(c.pos)
			for j := 0; j < 10; j++ {
				ph := math.Mod(g.time*0.9+float64(j)*0.137, 1)
				x := cx + k(6) + int(math.Round(math.Sin(float64(j)*2.3+g.time)*12))*px
				y := cy - k(48) + int(math.Round(ph*30))*px
				plot(x, y, px, px, visitRiceCol)
			}
		}})
	}
	// the bouquet in the air, then on the floor until somebody picks it up
	if st.bqT0 > 0 && st.caught == nil {
		u := math.Min(1, (g.time-st.bqT0)/1.0)
		p := Vec{st.bqFrom.X + (st.bqTo.X-st.bqFrom.X)*u, st.bqFrom.Y + (st.bqTo.Y-st.bqFrom.Y)*u}
		h := 34 * math.Sin(math.Pi*u)
		items = append(items, drawItem{p.Y + 1, func() {
			x, y := g.pevXY(p)
			drawBouquetPix(plot, x, y-k(h)-k(3), px)
		}})
	}
	if st.caught != nil && !st.caught.out() && st.bqT0 > 0 {
		gu := st.caught
		items = append(items, drawItem{gu.pos.Y + 0.3, func() {
			cx, cy := g.pevXY(gu.pos)
			drawBouquetPix(plot, cx+k(6), cy-k(38), px) // held up high
		}})
	}
	// the flashes of the cameras
	keep := st.flashes[:0]
	for _, f := range st.flashes {
		if g.time-f.t0 < 0.3 {
			keep = append(keep, f)
		}
	}
	st.flashes = keep
	for _, f := range st.flashes {
		f := f
		items = append(items, drawItem{f.pos.Y + 30, func() {
			x, y := g.pevXY(f.pos)
			drawFlashPix(plot, x, y, px, (g.time-f.t0)/0.3)
		}})
	}
	// the crew's audience applauds; so do the fans
	for _, m := range st.fans.mem {
		gu := m.gu
		if !visitIdle(m) || !st.is("visita_baile") {
			continue
		}
		items = append(items, drawItem{gu.pos.Y + 0.3, func() {
			cx, cy := g.pevXY(gu.pos)
			drawClapPix(plot, cx, cy-k(34), px, g.time, int(math.Abs(gu.pos.X)))
		}})
	}
	return items
}

func init() {
	for es, en := range map[string]string{
		"¡Llega un equipo de baile!":                "A dance crew arrives!",
		"¡Una boda entra en la fiesta!":             "A wedding walks into the party!",
		"¡Una excursión de turistas!":               "A coach trip of tourists!",
		"¡Llega una celebridad con guardaespaldas!": "A celebrity arrives with bodyguards!",
		"¡Cinco, seis, siete, ocho!":                "Five, six, seven, eight!",
		"¡Al ritmo, equipo!":                        "On the beat, team!",
		"¡Y arriba!":                                "And up!",
		"¡Ahora todos!":                             "All together now!",
		"¡Qué nivel!":                               "What a level!",
		"¡Otra, otra!":                              "Encore, encore!",
		"¡Están sincronizados!":                     "They're in sync!",
		"¡Vaya pasos!":                              "What moves!",
		"¡A la pista!":                              "To the dance floor!",
		"¡Ahora bailad vosotros!":                   "Now you dance!",
		"¡Vivan los novios!":                        "Long live the couple!",
		"¡Que se besen!":                            "Kiss! Kiss!",
		"¡Arroz, arroz!":                            "Rice, rice!",
		"¡Sonreíd!":                                 "Smile!",
		"¡Patata!":                                  "Say cheese!",
		"¡Una más!":                                 "One more!",
		"¡Ahí va el ramo!":                          "Here comes the bouquet!",
		"¡Lo cogí!":                                 "Got it!",
		"¡Casi!":                                    "So close!",
		"¡Era mío!":                                 "That was mine!",
		"¿Nadie lo quiere?":                         "Nobody wants it?",
		"¡A la derecha, una fiesta típica!":         "On your right, a typical party!",
		"¡Fotos, pero sin flash!":                   "Photos, but no flash!",
		"¡Seguid el paraguas!":                      "Follow the umbrella!",
		"¡Esto es arte moderno!":                    "This is modern art!",
		"¡No os separéis!":                          "Stay together!",
		"¡Aquí bailan los locales!":                 "Here is where the locals dance!",
		"¡Qué bonito!":                              "How lovely!",
		"¡Foto, foto!":                              "Photo, photo!",
		"¿Esto entra en el precio?":                 "Is this included in the price?",
		"¡Mira, un local!":                          "Look, a local!",
		"¡Un autógrafo!":                            "An autograph!",
		"¡Una foto, por favor!":                     "A photo, please!",
		"¡Te quiero!":                               "I love you!",
		"¡Fírmame aquí!":                            "Sign here!",
		"¡Atrás!":                                   "Back off!",
		"Sin fotos, por favor":                      "No photos, please",
		"¡Dejad paso!":                              "Make way!",
		"¡Hola, hola!":                              "Hello, hello!",
		"¡Gracias, gracias!":                        "Thank you, thank you!",
		"¡Os quiero a todos!":                       "I love you all!",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	r := registerPaperEvent
	r("visita_baile", "CULTURA", []paperTxt{
		tx("Un equipo de baile se coló en la fiesta y bailó mejor que los anfitriones.", "A dance crew crashed the party and danced better than the hosts."),
		tx("Coreografía sorpresa en la pista: seis pasos, cero ensayos de los invitados.", "Surprise routine on the floor: six moves, zero rehearsal from the guests."),
		tx("Un grupo en chándal a juego dio una lección de baile. Nadie la aprobó.", "A crew in matching tracksuits gave a dance lesson. Nobody passed."),
	})
	r("visita_boda", "SOCIEDAD", []paperTxt{
		tx("Una boda entró por error en la fiesta. El ramo acabó en manos de una invitada.", "A wedding walked into the party by mistake. A guest caught the bouquet."),
		tx("Arroz, fotos y ramo: los novios celebraron su boda en la fiesta equivocada.", "Rice, photos and bouquet: the couple celebrated in the wrong party."),
		tx("El fotógrafo de una boda hizo tres fotos de la fiesta. Salen los novios. Y algo más.", "A wedding photographer took three shots of the party. The couple shows. And more."),
	})
	r("visita_turistas", "VIAJES", []paperTxt{
		tx("Una excursión de turistas visitó la fiesta siguiendo un paraguas rojo.", "A tourist group visited the party following a red umbrella."),
		tx("Los turistas fotografiaron la fiesta como si fuera un monumento.", "The tourists photographed the party as if it were a monument."),
		tx("La guía describió la fiesta como 'típica de la zona'. Los vecinos lo niegan.", "The guide called the party 'typical of the area'. The neighbours deny it."),
	})
	r("visita_famoso", "CORAZÓN", []paperTxt{
		tx("Una celebridad se dejó ver en la fiesta con sus guardaespaldas. No firmó nada.", "A celebrity was seen at the party with bodyguards. Signed nothing."),
		tx("Los guardaespaldas de una estrella pidieron 'sin fotos'. Hubo veinte.", "A star's bodyguards asked for 'no photos'. There were twenty."),
		tx("Visita de una celebridad: gafas de sol de noche y fans por todas partes.", "Celebrity visit: sunglasses at night and fans everywhere."),
	})
}
