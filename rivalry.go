package main

import (
	"flag"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// THE RIVALRY OF TWO FAMOUS GUESTS (v1.4.1, idea 21 of the owner). When two famous rivals of rivalPairs are in the
// same party, SOMETIMES (own dice rivalDice, at most one per party) they dare each other: they walk to a spot between
// them, face each other with two lines ("¡Esta pista es mía!" / "¡Ni lo sueñes!") and dance a duel for rivalDuel
// seconds, face to face, while the calm guests around turn to them and cheer. It ends with one of them in a victory
// pose (arms up and confetti) and the other one with a "whatever" line (there is no shrug drawing: he just stands
// and says it). Never violent. Only when both are alive and free, with no police in the party and nobody panicking
// near them; it is not a party event (it adds nothing to the events per party).
//
// CLEAN CUT: if either of the two dies or is taken by anything (a kill seen, the police, a fright...) or the police
// arrive or people panic, everything stops at once: the other one and the onlookers go back to their own business.
// If it ended well the newspaper may tell it (paperRivalBriefs, two variants; the special news are 3 at most).
//
// Debug: -rivalry 1 starts it ~1 s after the two are in the party (no dice); with -with slug,slug for the pair.
// ---------------------------------------------------------------------------

// rivalPair: two famous rivals and their dare.
type rivalPair struct {
	a, b        string // slugs
	dare, reply string
}

var rivalPairs = []rivalPair{
	{"cristiano_ronaldo", "lionel_messi", "¡Esta pista es mía!", "¡Ni lo sueñes!"},
	{"kylian_mbappe", "lamine_yamal", "¡Soy más rápido que tú!", "¡Y yo más joven! ¡A bailar!"},
	{"elvis", "michael_jackson", "¡Aquí el único rey soy yo!", "¿Rey del rock? Mira esto."},
	{"mario", "sonic", "¡Este nivel es mío!", "¡Demasiado lento, fontanero!"},
	{"goku", "vegeta", "¡Duelo de baile, príncipe!", "¡Un Sayan no pierde ni bailando!"},
}

var (
	rivalWin   = []string{"¡Lo sabía! ¡Soy el mejor!", "¡Y eso que no calenté!", "¡Toma ya! ¡Campeón!"}
	rivalLose  = []string{"Bah, me dejé ganar.", "El suelo resbalaba.", "La próxima vez..."}
	rivalCheer = []string{"¡Duelo! ¡Duelo!", "¡Vamos, vamos!", "¡Qué pasos!"}
)

const (
	rivalChance  = 0.45 // a party with a pair: this often there is a duel
	rivalWalkMax = 14.0 // seconds to meet; more = it is called off
	rivalTaunt   = 5.2  // the two lines
	rivalDuel    = 9.0  // the dance itself (8-10 s asked)
	rivalEnd     = 3.0  // victory pose / "whatever"
	rivalGap     = 16.0 // half the distance between the two dancers
	rivalCrowdR  = 110.0
	rivalCrowdN  = 6
	rivalCheerN  = 2 // onlookers that say something
	rivalPanicR  = 160.0
	rivalPanicN  = 2
)

const (
	rivWalk = iota
	rivTaunt
	rivDuel
	rivEnd
)

var (
	rivalDice = rand.New(rand.NewSource(time.Now().UnixNano() ^ 0x71a1))
	rivalFlag = flag.Int("rivalry", 0, "1 = the dance duel of two famous rivals as soon as both are in the party (rivalry.go, debug; use -with for the pair)")
)

// rivalRun: the rivalry of the party on screen (memory only).
type rivalRun struct {
	g        *Game
	lvl      *Level
	rolled   map[int]bool // pairs already rolled in this party
	at       float64      // game time of the duel to come (0 = none)
	until    float64      // give up waiting after this
	pair     int
	a, b     *Guest // a = the one who dares
	phase    int
	t0       float64
	mid      Vec
	crowd    []*Guest
	winner   *Guest
	done     bool // one per party: started (ended or cut)
	finished bool // it ended well (the newspaper)
	cut      bool
	winName  ptPerson
	loseName ptPerson
	nextLook float64
	step     int
}

var rivalBook rivalRun

func (g *Game) rivalLive() *rivalRun {
	b := &rivalBook
	if g == nil || g.lvl == nil {
		return nil
	}
	if b.g != g || b.lvl != g.lvl {
		*b = rivalRun{g: g, lvl: g.lvl, rolled: map[int]bool{}}
	}
	return b
}

// rivalOn: a duel walking or dancing now.
func (b *rivalRun) rivalOn() bool { return b.a != nil && !b.done }

// rivalHas: gu is one of the two rivals or an onlooker of the duel.
func (g *Game) rivalHas(gu *Guest) bool {
	b := &rivalBook
	if b.g != g || b.lvl != g.lvl || !b.rivalOn() {
		return false
	}
	if gu == b.a || gu == b.b {
		return true
	}
	for _, o := range b.crowd {
		if o == gu {
			return true
		}
	}
	return false
}

// rivalFree: he can be taken for the duel.
func (g *Game) rivalFree(gu *Guest) bool {
	if gu == nil || !lifeFree(gu) || gu.starT < 0 || gu.leader != nil || gu.hurry || gu.quirk == "kid" || gu.armed {
		return false
	}
	switch gu.state { // a chat may be broken off: a dare is more important (rivalStart lets the partner go)
	case gIdle, gDance, gLounge, gDrink, gChatGo, gWaitP, gChat:
	default:
		return false
	}
	if g.duet != nil && (g.duet.a == gu || g.duet.b == gu) || g.inSelfie(gu) || g.inContest(gu) || g.pevTaken(gu) {
		return false
	}
	return true
}

// rivalCalmAround: no police in the party and no panic near p (rivalPanicN guests scared, running or calling within
// rivalPanicR px; one guest shooed by the bad-day guest is not a panic).
func (g *Game) rivalCalmAround(p Vec) bool {
	if len(g.cops) > 0 {
		return false
	}
	for _, v := range g.veh {
		if !v.dead && v.state != 2 && (v.kind == 0 || v.kind == 2) {
			return false
		}
	}
	n := 0
	for _, gu := range g.guests {
		if gu.out() || dist(gu.pos, p) > rivalPanicR {
			continue
		}
		switch gu.state {
		case gAlarm, gScared, gRun, gFlee, gToPhone, gCall, gReport:
			if n++; n >= rivalPanicN {
				return false
			}
		}
	}
	return true
}

// rivalFind: the first pair of rivals both alive in the party (index, a, b) or -1.
func (g *Game) rivalFind(skip map[int]bool) (int, *Guest, *Guest) {
	for i, p := range rivalPairs {
		if skip != nil && skip[i] {
			continue
		}
		var a, b *Guest
		for _, gu := range g.guests {
			if gu.out() || gu.perf != "" {
				continue
			}
			switch guestSlug(gu) {
			case p.a:
				a = gu
			case p.b:
				b = gu
			}
		}
		if a != nil && b != nil {
			return i, a, b
		}
	}
	return -1, nil, nil
}

// rivalTick: called every frame of the party (from reactTick).
func (g *Game) rivalTick() {
	b := g.rivalLive()
	if b == nil || g.isIsland() || g.stealth {
		return
	}
	if b.rivalOn() {
		g.rivalStep(b)
		return
	}
	if b.done || g.time < b.nextLook {
		return
	}
	b.nextLook = g.time + 1
	if *rivalFlag > 0 && g.time < 1 { // debug: after -with has put its pair in
		return
	}
	if b.at == 0 { // waiting for a pair to be in the party: roll it once
		i, _, _ := g.rivalFind(b.rolled)
		if i < 0 {
			return
		}
		b.rolled[i] = true
		if *rivalFlag > 0 {
			b.pair, b.at, b.until = i, g.time+1, g.time+120
			return
		}
		if rivalDice.Float64() < rivalChance {
			b.pair, b.at = i, g.time+15+rivalDice.Float64()*35
			b.until = b.at + 150
		}
		return
	}
	if g.time < b.at {
		return
	}
	if g.time > b.until {
		b.at = 0 // not this time (another pair may still come)
		return
	}
	g.rivalTryStart(b)
}

// rivalTryStart: both free, no police, nobody panicking, a way to meet: they go. Otherwise it waits a little.
func (g *Game) rivalTryStart(b *rivalRun) bool {
	p := rivalPairs[b.pair]
	var a, c *Guest
	for _, gu := range g.guests {
		if gu.out() {
			continue
		}
		switch guestSlug(gu) {
		case p.a:
			a = gu
		case p.b:
			c = gu
		}
	}
	if a == nil || c == nil {
		b.at = 0 // one of them is gone: no duel
		return false
	}
	b.nextLook = g.time + 2
	if *rivalFlag > 0 { // debug: the two are pulled out of whatever free thing they do, for the captures
		for _, gu := range []*Guest{a, c} {
			if !g.rivalFree(gu) && lifeFree(gu) && !g.pevTaken(gu) && gu.state != gFun {
				gu.state, gu.timer, gu.path, gu.hurry, gu.leader = gIdle, 5, nil, false, nil
			}
		}
	}
	if !g.rivalFree(a) || !g.rivalFree(c) || dist(a.pos, c.pos) > 420 {
		if fastEv || *rivalFlag > 0 {
			println("rivalry wait: busy", a.state, c.state, int(dist(a.pos, c.pos)))
		}
		return false
	}
	mid := g.lvl.NearestFree(Vec{(a.pos.X + c.pos.X) / 2, (a.pos.Y + c.pos.Y) / 2})
	if !g.rivalCalmAround(mid) {
		if fastEv || *rivalFlag > 0 {
			println("rivalry wait: police or panic")
		}
		return false
	}
	sa := g.lvl.NearestFree(Vec{mid.X - rivalGap, mid.Y})
	sc := g.lvl.NearestFree(Vec{mid.X + rivalGap, mid.Y})
	pa, pc := g.lvl.PathG(a.pos, sa), g.lvl.PathG(c.pos, sc)
	if pa == nil || pc == nil || dist(sa, sc) < 12 {
		return false
	}
	if rivalDice.Intn(2) == 1 { // who dares
		a, c, pa, pc = c, a, pc, pa
	}
	b.a, b.b, b.mid, b.phase, b.t0, b.crowd, b.winner, b.step = a, c, mid, rivWalk, g.time, nil, nil, 0
	for i, gu := range []*Guest{a, c} {
		if p := gu.partner; p != nil && p != a && p != c && p.partner == gu { // his chat ends here
			p.partner = nil
			switch p.state {
			case gChatGo, gWaitP, gChat:
				p.state, p.timer, p.path = gIdle, 1, nil
			}
		}
		gu.partner = nil
		gu.path = [][]Vec{pa, pc}[i]
		gu.state, gu.next, gu.dur, gu.fun, gu.dAnim = gGoto, gFun, 30, 18, AnimIdle
		gu.timer = 9999 // nobody takes a guest walking to his duel (pevFreeGuest, personaCalm)
		gu.hurry, gu.hurryT = false, -99
	}
	if fastEv || *rivalFlag > 0 {
		println("rivalry start", guestSlug(a), guestSlug(c), int(g.time))
	}
	return true
}

// rivalMine: he is still doing what the duel gave him.
func rivalMine(gu *Guest) bool {
	return gu != nil && !gu.out() && gu.fun == 18 && (gu.state == gFun || gu.state == gGoto && gu.next == gFun)
}

// rivalStep: one frame of the duel.
func (g *Game) rivalStep(b *rivalRun) {
	if !rivalMine(b.a) || !rivalMine(b.b) || !g.rivalCalmAround(b.mid) {
		if fastEv || *rivalFlag > 0 {
			println("rivalry cut: a", b.a.state, b.a.fun, b.a.out(), "b", b.b.state, b.b.fun, b.b.out(), "calm", g.rivalCalmAround(b.mid), len(g.cops))
		}
		g.rivalCut(b)
		return
	}
	el := g.time - b.t0
	switch b.phase {
	case rivWalk:
		if b.a.state == gFun && b.b.state == gFun {
			b.phase, b.t0 = rivTaunt, g.time
			b.a.dir, b.b.dir = faceTo(b.a.pos, b.b.pos), faceTo(b.b.pos, b.a.pos)
			b.a.icon, b.a.iconT, b.a.dAnim, b.b.dAnim = rivalPairs[b.pair].dare, 2.6, AnimPoint, AnimIdle
		} else if el > rivalWalkMax {
			g.rivalCut(b)
			return
		}
	case rivTaunt:
		if el > 2.6 && b.step == 0 {
			b.step = 1
			b.b.icon, b.b.iconT, b.b.dAnim, b.a.dAnim = rivalPairs[b.pair].reply, 2.6, AnimPoint, AnimIdle
		}
		if el > rivalTaunt {
			b.phase, b.t0, b.step = rivDuel, g.time, 0
			g.rivalGather(b)
			if fastEv || *rivalFlag > 0 {
				println("rivalry duel at screen", int(g.wx(b.mid.X)), int(g.wy(b.mid.Y)), "t", int(g.time), "crowd", len(b.crowd))
			}
		}
	case rivDuel:
		// face to face, each with his own moves; they change every 1.5 s
		beat := int(el / 1.5)
		b.a.dAnim = []int{AnimDance3, AnimDance6, AnimPirouette, AnimDance8}[beat%4]
		b.b.dAnim = []int{AnimDance4, AnimDance10, AnimDance5, AnimPirouette}[beat%4]
		b.a.dir, b.b.dir = faceTo(b.a.pos, b.b.pos), faceTo(b.b.pos, b.a.pos)
		if beat != b.step {
			b.step = beat
			g.burst(Vec{b.mid.X, b.mid.Y - 26}, 6, 50, rgb(0xffe060), 0.4, 2, 40)
		}
		g.rivalKeepCrowd(b)
		if el > rivalDuel {
			b.phase, b.t0 = rivEnd, g.time
			w, l := b.a, b.b
			if rivalDice.Intn(2) == 1 {
				w, l = l, w
			}
			b.winner = w
			w.dAnim, l.dAnim = AnimCheer, AnimIdle
			w.icon, w.iconT = g.freshPhrase("rival/win", rivalWin, rivalDice.Intn), 2.8
			l.icon, l.iconT = g.freshPhrase("rival/lose", rivalLose, rivalDice.Intn), 2.8
			l.dir = DirDown
			g.burst(Vec{w.pos.X, w.pos.Y - 30}, 22, 90, rgb(0xff60c0), 0.9, 2, 60)
			g.burst(Vec{w.pos.X, w.pos.Y - 30}, 16, 80, rgb(0x60e0ff), 0.9, 2, 60)
		}
	case rivEnd:
		g.rivalKeepCrowd(b)
		if el > rivalEnd {
			l := b.a
			if l == b.winner {
				l = b.b
			}
			b.winName, b.loseName = rivalPerson(b.winner), rivalPerson(l)
			b.finished = true
			g.rivalRelease(b)
		}
	}
	if b.done {
		return
	}
	for _, gu := range []*Guest{b.a, b.b} { // held: 3 s left in his act every frame (9999 while he walks: nobody takes him)
		if gu.state == gFun {
			gu.timer = 3
		} else {
			gu.timer = 9999
		}
	}
}

// rivalPerson: his name as the newspaper writes it.
func rivalPerson(gu *Guest) ptPerson {
	return ptPerson{name: paperFamousName(ensureNick(gu)), fem: gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female}
}

// rivalGather: the calm guests around turn to the duel and cheer (in place: nobody walks across the floor).
func (g *Game) rivalGather(b *rivalRun) {
	said := 0
	for _, gu := range g.guests {
		if len(b.crowd) >= rivalCrowdN {
			break
		}
		if gu == b.a || gu == b.b || gu.out() || gu.perf != "" || dist(gu.pos, b.mid) > rivalCrowdR || dist(gu.pos, b.mid) < 20 {
			continue
		}
		if !g.rivalFree(gu) || !g.freeToTalk(gu) || !g.lvl.LOS(gu.pos, b.mid) { // onlookers: no chat is broken off
			continue
		}
		gu.path, gu.moving = nil, false
		gu.state, gu.fun, gu.timer = gFun, 18, 3
		gu.dAnim = AnimCheer
		if rivalDice.Intn(2) == 0 {
			gu.dAnim = AnimWave
		}
		gu.dir = faceTo(gu.pos, b.mid)
		if said < rivalCheerN && gu.icon == "" && rivalDice.Intn(2) == 0 {
			if l := g.freshPhrase("rival/cheer", rivalCheer, rivalDice.Intn); l != "" {
				gu.icon, gu.iconT = l, 2.4
				said++
			}
		}
		b.crowd = append(b.crowd, gu)
	}
}

// rivalKeepCrowd: the onlookers keep watching; one taken by anything else is simply let go.
func (g *Game) rivalKeepCrowd(b *rivalRun) {
	keep := b.crowd[:0]
	for _, gu := range b.crowd {
		if rivalMine(gu) && gu.state == gFun {
			gu.timer = 3
			keep = append(keep, gu)
		}
	}
	b.crowd = keep
}

// rivalRelease: everybody back to his own business.
func (g *Game) rivalRelease(b *rivalRun) {
	for _, gu := range append([]*Guest{b.a, b.b}, b.crowd...) {
		if gu == nil || gu.out() || gu.fun != 18 {
			continue
		}
		if gu.state == gFun || gu.state == gGoto && gu.next == gFun {
			gu.state, gu.timer, gu.fun, gu.path, gu.dAnim = gIdle, 1, 0, nil, AnimIdle
		}
	}
	b.crowd = nil
	b.done = true
	b.at = 0
	if fastEv || *rivalFlag > 0 {
		println("rivalry end", b.finished, int(g.time))
	}
}

// rivalCut: the clean cut (a death, the police, panic, a guest taken): no winner, no news.
func (g *Game) rivalCut(b *rivalRun) {
	b.cut, b.finished = true, false
	for _, gu := range []*Guest{b.a, b.b} {
		if gu != nil && !gu.out() && rivalMine(gu) && (gu.icon == rivalPairs[b.pair].dare || gu.icon == rivalPairs[b.pair].reply) {
			gu.icon, gu.iconT = "", 0
		}
	}
	g.rivalRelease(b)
}

// ---- the newspaper ---------------------------------------------------------------------------------------------

const paperRivalHead = "DUELO DE BAILE"

// paperRivalTexts: {P} won, {Q} lost.
var paperRivalTexts = [][2]string{
	{"Duelo de baile en la fiesta: {P} venció a {Q}, que dijo que el suelo resbalaba.",
		"Dance-off at the party: {P} beat {Q}, who blamed the slippery floor."},
	{"{^P} y {Q} se retaron en la pista. Ganó {P}; el público pidió la revancha.",
		"{P} and {Q} faced off on the dance floor. {P} won; the crowd wants a rematch."},
}

// paperRivalNow: the duel of this party, if it ended well (winner, loser; empty names = none).
func (g *Game) paperRivalNow() [2]ptPerson {
	b := &rivalBook
	if b.g != g || b.lvl != g.lvl || !b.finished || b.winName.name == "" || b.loseName.name == "" {
		return [2]ptPerson{}
	}
	return [2]ptPerson{b.winName, b.loseName}
}

// paperRivalBriefs: the news of the duel (nightwinner.go joins it to the special news; 3 at most).
func paperRivalBriefs(f paperFacts) []paperBrief {
	if f.rival[0].name == "" {
		return nil
	}
	t := paperRivalTexts[int(paperTplHash(f.seed, "rival", 35)>>1)%len(paperRivalTexts)]
	v := ptVals{P: f.rival[0], Q: f.rival[1]}
	return []paperBrief{{paperRivalHead, ptExpand(t[0], "es", &v), ptExpand(t[1], "en", &v)}}
}

func init() {
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	for _, p := range [][2]string{
		{"¡Esta pista es mía!", "This dance floor is mine!"}, {"¡Ni lo sueñes!", "In your dreams!"},
		{"¡Soy más rápido que tú!", "I'm faster than you!"}, {"¡Y yo más joven! ¡A bailar!", "And I'm younger! Let's dance!"},
		{"¡Aquí el único rey soy yo!", "There's only one king here: me!"}, {"¿Rey del rock? Mira esto.", "King of rock? Watch this."},
		{"¡Este nivel es mío!", "This level is mine!"}, {"¡Demasiado lento, fontanero!", "Too slow, plumber!"},
		{"¡Duelo de baile, príncipe!", "Dance-off, prince!"}, {"¡Un Sayan no pierde ni bailando!", "A Sayan never loses, not even dancing!"},
		{"¡Lo sabía! ¡Soy el mejor!", "I knew it! I'm the best!"}, {"¡Y eso que no calenté!", "And I didn't even warm up!"},
		{"¡Toma ya! ¡Campeón!", "Oh yeah! Champion!"}, {"Bah, me dejé ganar.", "Meh, I let you win."},
		{"El suelo resbalaba.", "The floor was slippery."}, {"La próxima vez...", "Next time..."},
		{"¡Duelo! ¡Duelo!", "Dance-off! Dance-off!"}, {"¡Vamos, vamos!", "Come on, come on!"}, {"¡Qué pasos!", "What moves!"},
		{paperRivalHead, "DANCE-OFF"},
	} {
		add(p[0], p[1])
	}
	if _, ok := paperBriefHeads[paperRivalHead]; !ok {
		paperBriefHeads[paperRivalHead] = "DANCE-OFF"
	}
}
