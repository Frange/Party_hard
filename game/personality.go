package game

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// PERSONALITIES and the BAD-DAY GUEST (v1.4.1, ideas 13 and 12 of the owner).
//
// PERSONALITIES: about personaRate (20 %, inside the asked 15-25 %) of the ordinary guests of a party get one, decided
// with their OWN dice (personaDice, never g.rng) the first time the game sees them, and a small 9x9 icon floats over
// their head (same place and style as the secret guest's star; a guest with a personality is never the secret guest
// nor the bad-day guest, so the two marks never meet). They are ordinary guests: they can be killed, they count in
// BAJAS x/N and nothing is spawned (the total does not change). They only bend the guest's own free choices
// (guestPick) and his reactions, reusing the existing states; a guest held by a party event, a contest, a selfie, the
// conga, the VIP or the flight AI is never touched (pevFreeGuest). They are not party events: they do not add to the
// mean of events per party. Multipliers:
//
//   - SHY (blue drop):     personaShyP (45 %) of his choices go to the quietest spot around (fewest guests near) and he
//                          hardly dances; when shyCrowdN or more guests stand within shyCrowdR px he walks away; a kill
//                          within shyKillR px (seen or not) makes him run at once (g.scare: he flees, he does not call).
//   - DANCER (disco ball): personaDanceP (35 %) extra choices go to the dance floor, and those dances last x1.6.
//   - GLUTTON (drumstick): personaFoodP (35 %) extra choices go to the bar/food (POI "drink"), staying 5 s instead of 3.
//   - SNITCH (eye):        sees bodies and kills snitchRangeK (x1.35) farther, his alarm before calling/reporting lasts
//                          half (snitchAlarmK) and, among several witnesses, he is the one who runs to the phone.
//
// THE BAD-DAY GUEST: in about 1 party in 4-5 (badDayHits in badDayOdds, own dice badDice) of the campaign (not the
// island, not STEALTH, not the editor) one ordinary guest (never VIP staff, an artist, a famous or named guest, a kid,
// a guest with a personality nor the secret guest) arrives in a bad mood: a grey cloud over his head and one short line
// of his type (drunk, ex, bore). He follows the others and pesters them: some walk away, some put up with it, some
// fight him (he sees stars for a moment). If a player eliminates him (knife, trap...) the party pays badDayPts when it
// is WON (like the secret guest: once, after the x5, never multiplied) and the newspaper may tell it with his name.
// Left alone, nothing bad happens. Everything lives in memory: nothing is saved in the progress.
//
// Debug: -personality shy|dancer|glutton|snitch|all (many guests of that type, for captures), -badday 1 (the bad-day
// guest of the party of -level at ~3 s).
// ---------------------------------------------------------------------------

type persona uint8

const (
	psUndecided persona = iota
	psPlain             // decided: no personality
	psShy
	psDancer
	psGlutton
	psSnitch
)

const (
	personaRate      = 0.20
	personaShyP      = 0.45
	personaDanceP    = 0.35
	personaDanceDurK = 1.6
	personaFoodP     = 0.35
	personaFoodDur   = 5.0
	shyCrowdN        = 4    // this many guests...
	shyCrowdR        = 40.0 // ...this close make him walk away
	shyKillR         = 150.0
	shyCool          = 8.0 // seconds between two walks away from a crowd
	snitchRangeK     = 1.35
	snitchAlarmK     = 0.5

	badDayPts  = 200
	badDayOdds = 9
	badDayHits = 2 // 2 in 9: about 1 party in 4.5
)

var (
	personaDice  = rand.New(rand.NewSource(time.Now().UnixNano() ^ 0x9e75a))
	badDice      = rand.New(rand.NewSource(time.Now().UnixNano() ^ 0xbadda7))
	personaFlag  = flag.String("personality", "", "many guests with this personality: shy, dancer, glutton, snitch or all (personality.go, debug)")
	badDayFlag   = flag.Int("badday", 0, "1 = the bad-day guest in the party of -level at ~3 s (personality.go, debug)")
	personaNames = map[string]persona{"shy": psShy, "timido": psShy, "dancer": psDancer, "bailarin": psDancer,
		"glutton": psGlutton, "gloton": psGlutton, "snitch": psSnitch, "chivato": psSnitch}
)

// personaRun: the personalities of the party on screen.
type personaRun struct {
	g     *Game
	lvl   *Level
	on    bool
	of    map[*Guest]persona
	shyT  map[*Guest]float64 // game time of his last walk away from a crowd
	nextT float64
	n     int // how many got one (forced captures cycle the kinds with it)
}

var personaBook personaRun

// personaBegin: called by startLevel next to secretBegin. Personalities in every party but the island and STEALTH.
func (g *Game) personaBegin() {
	personaBook = personaRun{g: g, lvl: g.lvl, of: map[*Guest]persona{}, shyT: map[*Guest]float64{}}
	personaBook.on = g.lvl != nil && !g.stealth && !g.isIsland()
	g.badBegin()
}

func (g *Game) personaLive() *personaRun {
	b := &personaBook
	if g == nil || !b.on || b.g != g || b.lvl != g.lvl || g.lvl == nil {
		return nil
	}
	return b
}

// personaOf: the personality of gu (psUndecided also means none).
func (g *Game) personaOf(gu *Guest) persona {
	if b := g.personaLive(); b != nil && gu != nil {
		if p := b.of[gu]; p >= psShy {
			return p
		}
	}
	return psUndecided
}

// personaCandidate: an ordinary guest (the secret guest's rules) who is neither the secret nor the bad-day guest.
func (g *Game) personaCandidate(gu *Guest) bool {
	if !g.secretCandidate(gu) {
		return false
	}
	if s := g.secretNow(); s != nil && s.gu == gu {
		return false
	}
	return badBook.gu != gu
}

// personaRoll: the kind for one candidate (forced by -personality for captures).
func personaRoll(b *personaRun, r *rand.Rand) persona {
	rate, kind := personaRate, psUndecided
	if f := strings.ToLower(*personaFlag); f != "" {
		rate = 0.6
		kind = personaNames[f]
	}
	if r.Float64() >= rate {
		return psPlain
	}
	if kind == psUndecided {
		if *personaFlag != "" { // "all": the four in turn
			kind = psShy + persona(b.n%4)
		} else {
			kind = psShy + persona(r.Intn(4))
		}
	}
	b.n++
	return kind
}

// personaTick: called every frame of the party (next to secretGuestTick).
func (g *Game) personaTick() {
	if g.mode != ModePlay {
		return
	}
	g.badTick()
	b := g.personaLive()
	if b == nil || g.time < b.nextT {
		return
	}
	b.nextT = g.time + 0.5
	for _, gu := range g.guests {
		if gu.out() {
			continue
		}
		p, seen := b.of[gu]
		if !seen {
			if !g.personaCandidate(gu) {
				continue // maybe later (a guest who is busy being the suspect, etc.): not marked
			}
			p = personaRoll(b, personaDice)
			b.of[gu] = p
		}
		if p == psShy {
			g.shyCrowdCheck(b, gu)
		}
	}
}

// personaCalm: he is doing nothing anybody else holds him for (his own free time). Like pevFreeGuest, but a partner
// left over from a chat that already ended does not count (the game does not clear it).
func (g *Game) personaCalm(gu *Guest) bool {
	if !lifeFree(gu) || gu.hurry || gu == g.callerGuest || gu.quirk != "" || gu.leader != nil || gu.armed ||
		g.inSelfie(gu) || g.inContest(gu) || g.pevTaken(gu) || starSlugs[guestSlug(gu)] || g.duet != nil && (g.duet.a == gu || g.duet.b == gu) {
		return false
	}
	if p := gu.partner; p != nil && p.partner == gu && !p.out() {
		switch p.state {
		case gChatGo, gWaitP, gChat, gKiss:
			return false
		}
	}
	switch gu.state {
	case gIdle, gDance, gLounge:
		return gu.timer < 1000
	case gGoto:
		return gu.timer < 1000 && gu.dur < 1000
	}
	return false
}

// shyCrowdCheck: too many people around: he walks off to a quiet corner.
func (g *Game) shyCrowdCheck(b *personaRun, gu *Guest) {
	if g.time-b.shyT[gu] < shyCool || !g.personaCalm(gu) || (gu.state != gIdle && gu.state != gDance && gu.state != gLounge) {
		return
	}
	n := 0
	for _, o := range g.guests {
		if o != gu && !o.out() && dist(o.pos, gu.pos) < shyCrowdR {
			n++
		}
	}
	if n < shyCrowdN {
		return
	}
	if g.shyAway(gu) {
		b.shyT[gu] = g.time
		gu.icon, gu.iconT = "...", 1.5
	}
}

// shyQuiet: the walkable spot (of a few random ones) with the fewest guests around.
func (g *Game) shyQuiet(from Vec, r *rand.Rand) Vec {
	best, bn := from, 1<<30
	for i := 0; i < 8; i++ {
		p := g.lvl.RandomRoam(r)
		n := 0
		for _, o := range g.guests {
			if !o.out() && dist(o.pos, p) < 60 {
				n++
			}
		}
		if n < bn {
			best, bn = p, n
		}
	}
	return best
}

// shyAway: walk to a quiet spot and stand there a while. false = no way.
func (g *Game) shyAway(gu *Guest) bool {
	path := g.lvl.PathG(gu.pos, g.shyQuiet(gu.pos, personaDice))
	if path == nil {
		return false
	}
	gu.path = path
	gu.state, gu.next, gu.dur, gu.hurry = gGoto, gIdle, 6+personaDice.Float64()*8, false
	return true
}

// personaPick: guestPick's hook (his free choice). true = the personality (or the bad day) chose.
func (g *Game) personaPick(gu *Guest) bool {
	if g.badPick(gu) {
		return true
	}
	d := g.lvl.Def
	switch g.personaOf(gu) {
	case psShy:
		return personaDice.Float64() < personaShyP && g.shyAway(gu)
	case psDancer:
		if len(d.Dance) == 0 || personaDice.Float64() >= personaDanceP {
			return false
		}
		target := g.lvl.RandomIn(personaDice, d.Dance[personaDice.Intn(len(d.Dance))])
		path := g.lvl.PathG(gu.pos, target)
		if path == nil {
			return false
		}
		gu.path = path
		gu.state, gu.next, gu.dur = gGoto, gDance, (7+personaDice.Float64()*10)*personaDanceDurK
		return true
	case psGlutton:
		l := g.lvl.POIs["drink"]
		if len(l) == 0 || personaDice.Float64() >= personaFoodP {
			return false
		}
		path := g.lvl.PathG(gu.pos, l[personaDice.Intn(len(l))])
		if path == nil {
			return false
		}
		gu.path = path
		gu.state, gu.next, gu.dur = gGoto, gDrink, personaFoodDur
		return true
	}
	return false
}

// guestSight: how far this guest notices a body or a kill (the snitch sees farther).
func (g *Game) guestSight(gu *Guest) float64 {
	if g.personaOf(gu) == psSnitch {
		return guestRange * snitchRangeK
	}
	return guestRange
}

// personaAlarmK: the snitch's alarm (before he calls or reports) is shorter.
func (g *Game) personaAlarmK(gu *Guest) float64 {
	if g.personaOf(gu) == psSnitch {
		return snitchAlarmK
	}
	return 1
}

// snitchFirst: among the witnesses of a kill (nearest first), the first snitch goes to the front: he is the caller.
func (g *Game) snitchFirst(seers []*Guest) {
	for i, gu := range seers {
		if g.personaOf(gu) == psSnitch {
			copy(seers[1:i+1], seers[:i])
			seers[0] = gu
			return
		}
	}
}

// personaKilled: killGuest's hook. The shy ones near the body run; the bad-day guest may pay.
func (g *Game) personaKilled(gu *Guest, credited bool) {
	g.badKilled(gu, credited)
	b := g.personaLive()
	if b == nil {
		return
	}
	for _, o := range g.guests { // in the guests' order: g.scare rolls g.rng
		if b.of[o] == psShy && o != gu && !o.out() && dist(o.pos, gu.pos) < shyKillR && g.personaCalm(o) {
			g.scare(o)
		}
	}
}

// ---- the bad-day guest -------------------------------------------------------------------------------------------

type badKind struct {
	intro string   // over his head when he shows up
	pest  []string // while he pesters someone
}

var badKinds = []badKind{
	{"¡Hip! ¡Esta fiesta es MÍA!", []string{"¡Tú! ¡Sí, tú! ¡Te quiero!", "¡Hip! ¿Tú qué miras?", "¡Otra ronda! ¡Pagas tú!"}},
	{"¿Dónde está mi ex? Solo quiero hablar", []string{"¿Has visto a mi ex? ¿Seguro?", "Le escribí 40 mensajes. Normal.", "¿Esa canción era la nuestra?"}},
	{"¿Os cuento lo de mi cuñado? Dura dos horas", []string{"...y entonces mi cuñado dijo...", "Espera, que no he acabado.", "¿Te enseño mis 300 fotos?"}},
}

var (
	badApart = []string{"Me voy a otro sitio", "Uy, mira, me llaman", "¡Socorro!"}
	badFight = []string{"¡Déjame en paz!", "¡Que te largues!"}
	badBear  = []string{"Ajá... ajá...", "Qué interesante...", "..."}
)

// badRun: the bad-day guest of the party on screen.
type badRun struct {
	g      *Game
	lvl    *Level
	armed  bool
	at     float64 // game time when he shows up
	gu     *Guest
	kind   int
	victim *Guest
	lastV  *Guest
	chaseT float64 // game time the current chase started
	nextT  float64 // no new victim before this
	repath float64 // game time of his next new path to the victim
	got    bool
	lost   bool
	name   string
	fem    bool
	// what happened (tests, newspaper)
	pester, apart, fight int
}

var badBook badRun

// badBegin: the dice of the bad day for this party (campaign only, like the secret guest).
func (g *Game) badBegin() {
	badBook = badRun{g: g, lvl: g.lvl}
	if g.lvl == nil || g.stealth || g.dc != nil || g.fromEditor || g.isIsland() || g.levelIdx < 0 || g.levelIdx >= campaignN {
		return
	}
	switch {
	case *badDayFlag > 0:
		badBook.armed, badBook.at = true, 3
	default:
		badBook.armed = badDice.Intn(badDayOdds) < badDayHits
		badBook.at = 12 + badDice.Float64()*25
	}
}

func (g *Game) badNow() *badRun {
	s := &badBook
	if g == nil || s.g != g || s.lvl != g.lvl || g.lvl == nil || !s.armed {
		return nil
	}
	return s
}

// badActive: he is in the party, alive and in a bad mood.
func (g *Game) badActive() *badRun {
	if s := g.badNow(); s != nil && s.gu != nil && !s.got && !s.lost && !s.gu.out() {
		return s
	}
	return nil
}

// badCandidate: an ordinary guest with no personality (and not the secret guest).
func (g *Game) badCandidate(gu *Guest) bool {
	if !g.secretCandidate(gu) || g.personaOf(gu) != psUndecided {
		return false
	}
	s := g.secretNow()
	return s == nil || s.gu != gu
}

func (g *Game) badPickGuest(r *rand.Rand) *Guest {
	var pool []*Guest
	for _, gu := range g.guests {
		if g.badCandidate(gu) {
			pool = append(pool, gu)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	return pool[r.Intn(len(pool))]
}

// badTick: every frame (from personaTick).
func (g *Game) badTick() {
	s := g.badNow()
	if s == nil || s.got || s.lost {
		return
	}
	if s.gu == nil {
		if g.time < s.at || g.sb.active() || g.levelHintActive() {
			return
		}
		if s.gu = g.badPickGuest(badDice); s.gu == nil {
			s.armed = false
			return
		}
		s.kind = badDice.Intn(len(badKinds))
		s.gu.icon, s.gu.iconT = badKinds[s.kind].intro, 4
		g.say(tr("Alguien ha venido con un mal día (nube gris)"))
		if *badDayFlag > 0 {
			fmt.Printf("badday: %d at %.0f,%.0f\n", s.kind, s.gu.pos.X, s.gu.pos.Y)
		}
	}
	gu := s.gu
	if gu.gone && !gu.dead {
		s.lost = true
		return
	}
	if gu.out() {
		return
	}
	v := s.victim
	if v == nil {
		// between two victims he does not wait for his next free choice: as soon as he is free, he looks for one
		if g.time >= s.nextT && g.personaCalm(gu) && (gu.state == gIdle || gu.state == gDance || gu.state == gLounge || gu.state == gGoto) {
			if !g.badPick(gu) {
				s.nextT = g.time + 1
			}
		}
		return
	}
	if !g.badVictimOK(v) || !lifeFree(gu) || (gu.state != gGoto && gu.state != gIdle) || gu.timer > 1000 || gu.dur > 1000 || g.time-s.chaseT > 14 {
		s.victim = nil // he lost interest (or something else took one of them)
		return
	}
	if dist(gu.pos, v.pos) < 22 {
		g.badPester(s, gu, v)
		return
	}
	if gu.state == gIdle { // arrived where the victim was: follow him
		gu.state, gu.next, gu.dur = gGoto, gIdle, 1
		s.repath = g.time
	}
	if gu.state == gGoto && g.time >= s.repath {
		s.repath = g.time + 0.5
		if p := g.lvl.PathG(gu.pos, v.pos); p != nil {
			gu.path = p
		}
	}
}

// badVictimOK: a guest he may pester (one in his own free time, not held by anything).
func (g *Game) badVictimOK(v *Guest) bool {
	if v == nil || !g.personaCalm(v) || v.vipCard {
		return false
	}
	switch v.state {
	case gIdle, gDance, gLounge, gGoto:
		return true
	}
	return false
}

// badPick: guestPick's hook for him: most of his choices are to go and pester somebody near.
func (g *Game) badPick(gu *Guest) bool {
	s := g.badActive()
	if s == nil || s.gu != gu || g.time < s.nextT || badDice.Float64() >= 0.85 {
		return false
	}
	var best *Guest
	bd := 260.0
	for _, o := range g.guests {
		if o == gu || o == s.lastV || o.out() || o.state == gGoto || !g.badVictimOK(o) { // one standing still: he can catch him
			continue
		}
		if d := dist(o.pos, gu.pos) + badDice.Float64()*40; d < bd {
			best, bd = o, d
		}
	}
	if best == nil {
		return false
	}
	path := g.lvl.PathG(gu.pos, best.pos)
	if path == nil {
		return false
	}
	s.victim, s.chaseT, s.repath = best, g.time, g.time+0.5
	gu.path = path
	gu.state, gu.next, gu.dur, gu.hurry = gGoto, gIdle, 1, false
	return true
}

// badPester: he reached his victim: one line, and the victim walks away, puts up with it or fights him.
func (g *Game) badPester(s *badRun, gu, v *Guest) {
	k := badKinds[s.kind]
	s.pester++
	s.victim, s.lastV, s.nextT = nil, v, g.time+4+badDice.Float64()*4
	gu.path, gu.moving = nil, false
	gu.state, gu.timer = gIdle, 3
	gu.dir, v.dir = faceTo(gu.pos, v.pos), faceTo(v.pos, gu.pos)
	gu.icon, gu.iconT = k.pest[badDice.Intn(len(k.pest))], 2.4
	switch r := badDice.Float64(); {
	case r < 0.45: // walks away
		s.apart++
		v.icon, v.iconT = badApart[badDice.Intn(len(badApart))], 2
		far := v.pos
		for i := 0; i < 10; i++ {
			if far = g.lvl.RandomRoam(badDice); dist(far, v.pos) > 120 {
				break
			}
		}
		if p := g.lvl.PathG(v.pos, far); p != nil {
			v.path = p
			v.state, v.next, v.dur, v.partner = gGoto, gIdle, 4, nil
		}
	case r < 0.70: // a fight: he takes a slap and sees stars
		s.fight++
		v.icon, v.iconT = badFight[badDice.Intn(len(badFight))], 2
		v.state, v.timer, v.path = gIdle, 2.5, nil
		mid := Vec{(gu.pos.X + v.pos.X) / 2, (gu.pos.Y+v.pos.Y)/2 - 16}
		g.burst(mid, 8, 60, rgb(0xffe060), 0.4, 2, 100)
		g.snd.Play("thud")
		gu.vipStun = 2.2
		gu.icon, gu.iconT = "¡Ay!", 1.6
	default: // puts up with it
		v.icon, v.iconT = badBear[badDice.Intn(len(badBear))], 2
		v.state, v.timer, v.path = gIdle, 3, nil
	}
}

// badKilled: killGuest's hook. credited = a player's kill (knife, trap, poison...).
func (g *Game) badKilled(gu *Guest, credited bool) {
	s := g.badNow()
	if s == nil {
		return
	}
	if s.victim == gu {
		s.victim = nil
	}
	if s.gu != gu || s.got || s.lost {
		return
	}
	if !credited {
		s.lost = true
		return
	}
	s.got = true
	s.name = paperFamousName(ensureNick(gu))
	s.fem = gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female
	g.say(fmt.Sprintf(tr("Fin de su mal día: +%d al ganar la fiesta"), badDayPts))
}

// badBonus: the points for the final total (0 when there is none or nobody eliminated him).
func (g *Game) badBonus() int {
	if s := g.badNow(); s != nil && s.got {
		return badDayPts
	}
	return 0
}

// badFound: his name for the newspaper ("" when he was not eliminated, or has no name).
func (g *Game) badFound() ptPerson {
	if s := g.badNow(); s != nil && s.got && s.name != "" {
		return ptPerson{name: s.name, fem: s.fem}
	}
	return ptPerson{}
}

// ---- the newspaper -----------------------------------------------------------------------------------------------

const paperBadHead = "MAL DÍA"

var paperBadTexts = [][2]string{
	{"{^G} vino a la fiesta con un mal día y molestó a medio mundo. Su día no mejoró.",
		"{G} came to the party having a bad day and bothered half the guests. {^G.his} day did not get better."},
	{"Aguafiestas de la noche: {G} no paró de dar la lata. Alguien le puso punto final.",
		"Party pooper of the night: {G} would not stop pestering people. Somebody put an end to it."},
}

// paperBadBriefs: the news of the bad-day guest eliminated (none without the fact or with no room).
func paperBadBriefs(f paperFacts, have int) []paperBrief {
	if f.badGot.name == "" || have >= 2 { // the page keeps at least one news of the place
		return nil
	}
	t := paperBadTexts[int(paperTplHash(f.seed, "badday", 34)>>1)%len(paperBadTexts)]
	v := ptVals{G: f.badGot}
	return []paperBrief{{paperBadHead, ptExpand(t[0], "es", &v), ptExpand(t[1], "en", &v)}}
}

// ---- drawing ------------------------------------------------------------------------------------------------------

// personaMasks: the fills of the icons (7 wide); a dark outline is added around (9x9 image).
var personaMasks = map[persona][]string{
	psShy: { // a blue drop: nervous
		"...o...",
		"..ooo..",
		"..*oo..",
		".*oooo.",
		".ooooo.",
		".ooooo.",
		"..ooo..",
	},
	psDancer: { // a disco ball (not a music note: the dance floors already throw notes around)
		"..www..",
		".wgwcw.",
		"wgwcwgw",
		"cw*wgwc",
		"wgwcwgw",
		".wcwgw.",
		"..www..",
	},
	psGlutton: { // a drumstick
		".....ww",
		"....www",
		"...ww..",
		".oo*...",
		"o*ooo..",
		"ooooo..",
		".ooo...",
	},
	psSnitch: { // an eye: he sees everything
		".......",
		"..www..",
		".wwbww.",
		"wwbkbww",
		".wwbww.",
		"..www..",
		".......",
	},
	psPlain: { // (the bad-day cloud) grey cloud and a yellow bolt
		"..**...",
		".****o.",
		"ooooooo",
		"ooooooo",
		".ooooo.",
		"...y...",
		"..y....",
	},
}

var personaCols = map[persona]map[byte]uint32{
	psShy:     {'o': 0x58b4f0, '*': 0xd8f2ff},
	psDancer:  {'w': 0xf0f4ff, 'g': 0xff60c8, 'c': 0x50d8ff, '*': 0xffffff},
	psGlutton: {'o': 0xb8682a, '*': 0xf0a060, 'w': 0xf4f0e0},
	psSnitch:  {'w': 0xf8f8f8, 'b': 0x3070e0, 'k': 0x101020},
	psPlain:   {'o': 0x8a8f9a, '*': 0xc4c8d0, 'y': 0xf8d030},
}

var personaImgs = map[persona]*ebiten.Image{}

// personaPix: the icon as pixels (fill + 1 px dark outline), also used by the tests.
func personaPix(p persona) *pixBuf {
	m := personaMasks[p]
	w, h := len(m[0])+2, len(m)+2
	b := newPix(w, h)
	filled := func(x, y int) bool {
		x, y = x-1, y-1
		return y >= 0 && y < len(m) && x >= 0 && x < len(m[y]) && m[y][x] != '.'
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if filled(x, y) {
				b.set(x, y, rgb(personaCols[p][m[y-1][x-1]]))
				continue
			}
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if filled(x+dx, y+dy) {
						b.set(x, y, rgb(0x1a1420))
						dy, dx = 2, 2
					}
				}
			}
		}
	}
	return b
}

func personaImage(p persona) *ebiten.Image {
	if im := personaImgs[p]; im != nil {
		return im
	}
	im := personaPix(p).img()
	personaImgs[p] = im
	return im
}

// personaMarkOK: the icon may be drawn over this guest now.
func (g *Game) personaMarkOK(gu *Guest) bool {
	if gu == nil || gu.out() || gu.inside != nil || gu.lift > 0 {
		return false
	}
	lk := g.lastKiller // the cuffs go there: no two marks on one head
	return !(lk.guest == gu && g.policeCalled)
}

// drawPersonas: the small icons over the guests with a personality and the bad-day guest (screen overlay, next to the
// secret guest's star, same height).
func (g *Game) drawPersonas(dst *ebiten.Image) {
	if g.mode != ModePlay {
		return
	}
	at := func(gu *Guest, p persona) {
		im := personaImage(p)
		x := math.Round(g.wx(gu.pos.X)) - float64(im.Bounds().Dx()/2)
		y := math.Round(g.wy(gu.pos.Y)) - 45 + math.Round(math.Sin(g.time*3+float64(p)))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(x, y)
		dst.DrawImage(im, op)
	}
	if b := g.personaLive(); b != nil {
		for _, gu := range g.guests {
			if p := b.of[gu]; p >= psShy && g.personaMarkOK(gu) {
				at(gu, p)
			}
		}
	}
	if s := g.badActive(); s != nil && g.personaMarkOK(s.gu) {
		at(s.gu, psPlain)
	}
}

func init() {
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	en := [][2]string{
		{"¡Hip! ¡Esta fiesta es MÍA!", "Hic! This party is MINE!"},
		{"¡Tú! ¡Sí, tú! ¡Te quiero!", "You! Yes, you! I love you!"},
		{"¡Hip! ¿Tú qué miras?", "Hic! What are you looking at?"},
		{"¡Otra ronda! ¡Pagas tú!", "Another round! You're paying!"},
		{"¿Dónde está mi ex? Solo quiero hablar", "Where's my ex? I just want to talk"},
		{"¿Has visto a mi ex? ¿Seguro?", "Have you seen my ex? Are you sure?"},
		{"Le escribí 40 mensajes. Normal.", "I sent 40 texts. Totally normal."},
		{"¿Esa canción era la nuestra?", "Wasn't that song OUR song?"},
		{"¿Os cuento lo de mi cuñado? Dura dos horas", "Want my brother-in-law story? It's 2 hours"},
		{"...y entonces mi cuñado dijo...", "...and then my brother-in-law said..."},
		{"Espera, que no he acabado.", "Wait, I haven't finished."},
		{"¿Te enseño mis 300 fotos?", "Want to see my 300 photos?"},
		{"Me voy a otro sitio", "I'm going somewhere else"},
		{"Uy, mira, me llaman", "Oh look, someone's calling me"},
		{"¡Socorro!", "Help!"},
		{"¡Déjame en paz!", "Leave me alone!"},
		{"¡Que te largues!", "Get lost!"},
		{"Ajá... ajá...", "Uh-huh... uh-huh..."},
		{"Qué interesante...", "How interesting..."},
		{"¡Ay!", "Ow!"},
		{"Alguien ha venido con un mal día (nube gris)", "Someone came having a bad day (grey cloud)"},
		{"Fin de su mal día: +%d al ganar la fiesta", "Bad day over: +%d if you win the party"},
		{"Invitado con mal día", "Bad-day guest"},
		{paperBadHead, "BAD DAY"},
	}
	for _, p := range en {
		add(p[0], p[1])
	}
	if _, ok := paperBriefHeads[paperBadHead]; !ok {
		paperBriefHeads[paperBadHead] = "BAD DAY"
	}
}
