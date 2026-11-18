package main

import (
	"flag"
	"math/rand"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// REACTIONS TO WHAT JUST HAPPENED (v1.4.1, idea 18 of the owner). The guests talk by level all the time but never
// said a word about the party going up in flames. Now, SOMETIMES, one or two calm guests who are close to something
// that just happened say one short line about it, in the usual speech bubbles (gu.icon: the bubble manager keeps
// them under bubMax, never over a player and never on top of another bubble):
//
//	boom       an explosion (the cake, the explosive trap, fireworks, a blown-up car, the smoke grenade)
//	blackout   the lights go out (global: guests near a player)
//	police     a police car / helicopter parks         ambulance  an ambulance / medical helicopter parks
//	firemen    the fire engine (or the crew on foot)   body       a body nearby (the calm ones think he is asleep)
//	fire       a new fire                              famous     a famous guest arrives (2 s after he appears)
//	conga, pogo, wedding, dancecrew                    a party event starts (the visit groups when they do their act)
//	storm      the rain storm starts (global)
//
// RULES: at most rxPer (2) speakers per happening, each guest at most once every rxGuestCool (20 s), the same kind
// not again within rxKindGap s and nothing within rxAnyGap s of the last one (no chains of bubbles); only "calm"
// guests (doing their own thing: no witnesses, no runners, no artists, no kids, nobody a party event, a duet or the
// rivalry holds) inside their sight radius (LOS) or, for the loud ones, a little more. Own dice (reactDice): g.rng is
// never moved. It is not a party event (it adds nothing to the events per party). Cheap: a poll every 0.25 s over
// lists the game already has (vehicles, bodies, fires, party acts, new guests); the explosions are told by a hook.
//
// Debug: -reaction <kind> makes that reaction happen around the player at ~3 s (always, no dice).
// ---------------------------------------------------------------------------

type rxKind uint8

const (
	rxBoom rxKind = iota
	rxBlackout
	rxPolice
	rxAmbulance
	rxFiremen
	rxBody
	rxFire
	rxFamous
	rxConga
	rxPogo
	rxWedding
	rxDanceCrew
	rxStorm
	rxCount
)

var rxNames = [rxCount]string{"boom", "blackout", "police", "ambulance", "firemen", "body", "fire", "famous", "conga", "pogo", "wedding", "dancecrew", "storm"}

const (
	rxPer       = 2     // speakers per happening at most
	rxGuestCool = 20.0  // a guest says one of these at most every 20 s
	rxKindGap   = 10.0  // the same kind of happening is not commented again for a while
	rxAnyGap    = 3.0   // nor anything right after another reaction
	rxSecond    = 0.55  // ...and a second speaker this often
	rxPoll      = 0.25  // seconds between two looks at the lists
	rxLoudR     = 170.0 // explosions, sirens: heard a bit farther than seen
	rxGlobalR   = 210.0 // blackout, storm: guests this close to a player
	rxBodyWait  = 1.5   // the witnesses scream first; the calm ones talk after
	rxFamWait   = 2.0   // the famous guest walks in first
	rxLine      = 2.6   // seconds a reaction bubble lasts
)

var (
	rxChance  = 0.6 // "sometimes": a happening gets a comment this often (a var: the tests set 1)
	reactDice = rand.New(rand.NewSource(time.Now().UnixNano() ^ 0x5eac7))
	reactFlag = flag.String("reaction", "", "a reaction of the guests around the player at ~3 s: "+strings.Join(rxNames[:], ", ")+" (reactions.go, debug)")
)

// rxLines: what they say (Spanish keys; English in the init below). 6-8 per kind, <= 48 bytes each.
var rxLines = [rxCount][]string{
	rxBoom: {"¡¿Eso era la tarta?!", "¡Mis cejas! ¿Dónde están mis cejas?", "¡Pum! Vale, ya estoy despierto.", "¿Fuegos artificiales? ¿Dentro?",
		"¡Mis oídos! ¿Qué? ¿QUÉ?", "Esto no venía en la invitación.", "Juraría que eso no era la música.", "¡Que alguien abra una ventana!"},
	rxBlackout: {"¿Quién ha apagado la luz?", "¡Ay! ¡Eso era mi pie!", "¿Quién me está tocando el codo?", "Ahora todos bailamos igual de mal.",
		"¡Que alguien pague la luz!", "Mi copa estaba aquí... creo.", "¡Modo romántico activado!", "No veo nada. Como siempre."},
	rxPolice: {"Yo no he sido, ¿eh?", "Disimula, disimula...", "¿Vienen por la música alta?", "¡Esconde eso!",
		"Agente, yo solo vine por el ponche.", "¡La poli! ¡Bajad el volumen!", "Qué uniformes tan bonitos..."},
	rxAmbulance: {"¿Alguien se ha atragantado?", "¡Yo también quiero camilla!", "Seguro que es el del ponche.", "¿Me miran la tensión, ya que están?",
		"Qué pronto se ha puesto seria la cosa.", "¡Un médico! Por fin.", "Ni-no ni-no... ¡qué ritmo!"},
	rxFiremen: {"¡Bomberos! La noche mejora.", "¿Vienen a apagar la pista?", "¡Que alguien les ponga música!", "Yo también estoy que ardo.",
		"¡Ojo con la manguera!", "¿Se quedan a la fiesta?", "Qué casco más bonito."},
	rxBody: {"¿Ese está durmiendo?", "Uy, ese ya no aguanta más.", "Que alguien le ponga de lado.", "Pues sí que pegaba fuerte el ponche.",
		"No lo mires, no lo mires...", "¿Eso es parte del espectáculo?", "Luego le pintamos un bigote.", "Mañana no se acuerda de nada."},
	rxFire: {"¿Huele a quemado o soy yo?", "¡Fuego! ¿Traigo malvaviscos?", "Esto ya es una fiesta caliente.", "¡Que alguien sople fuerte!",
		"¿Eso estaba en el menú?", "¡Mi chaqueta! Ah no, es la cortina.", "Tranquilos, es una barbacoa."},
	rxFamous: {"¡Ostras! ¡Es un famoso!", "¡Un selfie, porfa, un selfie!", "En la tele parece más alto.", "Fírmame aquí, en la servilleta.",
		"¡Lo sabía! Esta fiesta es VIP.", "Disimula, que nos ha mirado.", "Mi madre no se lo va a creer."},
	rxConga: {"¡Conga! ¡No me dejéis fuera!", "Yo me apunto al final.", "¿A dónde va esa conga?", "¡Uno, dos, tres... patada!",
		"Es la cola del baño, pero con ritmo.", "¡Esa cintura, esa cintura!"},
	rxPogo: {"¡Pogo! ¡Cuidado con las gafas!", "Yo miro desde aquí, gracias.", "¡Saltad, saltad!", "¿Eso es baile o es pelea?",
		"¡Ahí va mi zapato!", "Mañana me duele todo."},
	rxWedding: {"¿Una boda? ¿Aquí? ¿Ahora?", "¡Que se besen!", "Yo no me caso ni loco.", "¿Hay tarta para todos?",
		"¡Vivan los novios!", "Les doy seis meses.", "¡El ramo es mío!"},
	rxDanceCrew: {"¡Un equipo de baile! ¡Qué nivel!", "Eso lo hago yo... en mi cabeza.", "¡Van todos sincronizados!", "Yo bailo así en la ducha.",
		"¡Otra, otra!", "¿Dan clases? Pregunto por un amigo."},
	rxStorm: {"¡Mi pelo! ¡Con lo que me costó!", "¿Eso ha sido un trueno?", "¡Que no se moje la música!", "Pues yo no me voy, ¿eh?",
		"¡Bailar bajo la lluvia mola!", "Y yo sin paraguas...", "El cielo también quiere fiesta."},
}

var rxLinesEN = map[string]string{
	"¡¿Eso era la tarta?!": "Was that the cake?!", "¡Mis cejas! ¿Dónde están mis cejas?": "My eyebrows! Where are my eyebrows?",
	"¡Pum! Vale, ya estoy despierto.": "Boom! OK, I'm awake now.", "¿Fuegos artificiales? ¿Dentro?": "Fireworks? Indoors?",
	"¡Mis oídos! ¿Qué? ¿QUÉ?": "My ears! What? WHAT?", "Esto no venía en la invitación.": "This wasn't on the invitation.",
	"Juraría que eso no era la música.": "I swear that wasn't the music.", "¡Que alguien abra una ventana!": "Someone open a window!",

	"¿Quién ha apagado la luz?": "Who turned the lights off?", "¡Ay! ¡Eso era mi pie!": "Ow! That was my foot!",
	"¿Quién me está tocando el codo?": "Who's touching my elbow?", "Ahora todos bailamos igual de mal.": "Now we all dance equally badly.",
	"¡Que alguien pague la luz!": "Someone pay the power bill!", "Mi copa estaba aquí... creo.": "My drink was right here... I think.",
	"¡Modo romántico activado!": "Romantic mode: on!", "No veo nada. Como siempre.": "I can't see a thing. As usual.",

	"Yo no he sido, ¿eh?": "It wasn't me, OK?", "Disimula, disimula...": "Act natural, act natural...",
	"¿Vienen por la música alta?": "Is it about the loud music?", "¡Esconde eso!": "Hide that!",
	"Agente, yo solo vine por el ponche.": "Officer, I only came for the punch.", "¡La poli! ¡Bajad el volumen!": "Cops! Turn it down!",
	"Qué uniformes tan bonitos...": "Such nice uniforms...",

	"¿Alguien se ha atragantado?": "Did somebody choke?", "¡Yo también quiero camilla!": "I want a stretcher too!",
	"Seguro que es el del ponche.": "Bet it's the punch guy.", "¿Me miran la tensión, ya que están?": "Can they check my blood pressure too?",
	"Qué pronto se ha puesto seria la cosa.": "That got serious fast.", "¡Un médico! Por fin.": "A doctor! At last.",
	"Ni-no ni-no... ¡qué ritmo!": "Nee-naw nee-naw... nice beat!",

	"¡Bomberos! La noche mejora.": "Firefighters! The night gets better.", "¿Vienen a apagar la pista?": "Here to put out the dance floor?",
	"¡Que alguien les ponga música!": "Somebody play them some music!", "Yo también estoy que ardo.": "I'm on fire too, you know.",
	"¡Ojo con la manguera!": "Watch the hose!", "¿Se quedan a la fiesta?": "Are they staying for the party?",
	"Qué casco más bonito.": "What a nice helmet.",

	"¿Ese está durmiendo?": "Is that one asleep?", "Uy, ese ya no aguanta más.": "Ooh, that one's had enough.",
	"Que alguien le ponga de lado.": "Someone roll them on their side.", "Pues sí que pegaba fuerte el ponche.": "That punch really hits hard.",
	"No lo mires, no lo mires...": "Don't look, don't look...", "¿Eso es parte del espectáculo?": "Is that part of the show?",
	"Luego le pintamos un bigote.": "Later we draw a moustache on them.", "Mañana no se acuerda de nada.": "They won't remember a thing tomorrow.",

	"¿Huele a quemado o soy yo?": "Is something burning or is it me?", "¡Fuego! ¿Traigo malvaviscos?": "Fire! Shall I get marshmallows?",
	"Esto ya es una fiesta caliente.": "Now this is a hot party.", "¡Que alguien sople fuerte!": "Somebody blow really hard!",
	"¿Eso estaba en el menú?": "Was that on the menu?", "¡Mi chaqueta! Ah no, es la cortina.": "My jacket! Oh no, it's the curtain.",
	"Tranquilos, es una barbacoa.": "Relax, it's a barbecue.",

	"¡Ostras! ¡Es un famoso!": "Whoa! A celebrity!", "¡Un selfie, porfa, un selfie!": "A selfie, please, a selfie!",
	"En la tele parece más alto.": "They look taller on TV.", "Fírmame aquí, en la servilleta.": "Sign here, on the napkin.",
	"¡Lo sabía! Esta fiesta es VIP.": "I knew it! This party is VIP.", "Disimula, que nos ha mirado.": "Play it cool, they looked at us.",
	"Mi madre no se lo va a creer.": "My mum won't believe this.",

	"¡Conga! ¡No me dejéis fuera!": "Conga! Don't leave me out!", "Yo me apunto al final.": "I'm joining at the back.",
	"¿A dónde va esa conga?": "Where is that conga going?", "¡Uno, dos, tres... patada!": "One, two, three... kick!",
	"Es la cola del baño, pero con ritmo.": "It's the toilet queue, with rhythm.", "¡Esa cintura, esa cintura!": "Those hips, those hips!",

	"¡Pogo! ¡Cuidado con las gafas!": "Mosh pit! Mind your glasses!", "Yo miro desde aquí, gracias.": "I'll watch from here, thanks.",
	"¡Saltad, saltad!": "Jump, jump!", "¿Eso es baile o es pelea?": "Is that dancing or fighting?",
	"¡Ahí va mi zapato!": "There goes my shoe!", "Mañana me duele todo.": "Everything will hurt tomorrow.",

	"¿Una boda? ¿Aquí? ¿Ahora?": "A wedding? Here? Now?", "¡Que se besen!": "Kiss! Kiss!",
	"Yo no me caso ni loco.": "I'm never getting married.", "¿Hay tarta para todos?": "Is there cake for everyone?",
	"¡Vivan los novios!": "Long live the happy couple!", "Les doy seis meses.": "I give it six months.",
	"¡El ramo es mío!": "That bouquet is mine!",

	"¡Un equipo de baile! ¡Qué nivel!": "A dance crew! What skills!", "Eso lo hago yo... en mi cabeza.": "I can do that... in my head.",
	"¡Van todos sincronizados!": "They're all in sync!", "Yo bailo así en la ducha.": "I dance like that in the shower.",
	"¡Otra, otra!": "Encore, encore!", "¿Dan clases? Pregunto por un amigo.": "Do they teach? Asking for a friend.",

	"¡Mi pelo! ¡Con lo que me costó!": "My hair! It took me ages!", "¿Eso ha sido un trueno?": "Was that thunder?",
	"¡Que no se moje la música!": "Don't let the music get wet!", "Pues yo no me voy, ¿eh?": "Well, I'm not leaving.",
	"¡Bailar bajo la lluvia mola!": "Dancing in the rain rocks!", "Y yo sin paraguas...": "And me without an umbrella...",
	"El cielo también quiere fiesta.": "The sky wants a party too.",
}

func init() {
	for es, en := range rxLinesEN {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// rxNote: one happening waiting to be commented.
type rxNote struct {
	kind   rxKind
	pos    Vec
	at     float64 // game time from which it may be told
	who    *Guest  // the one it is about (the famous guest: he follows his position; he does not comment himself)
	global bool    // around the players, not around pos
	forced bool    // -reaction: no dice, no gaps
}

// reactRun: the reactions of the party on screen (memory only).
type reactRun struct {
	g        *Game
	lvl      *Level
	primed   bool // the first look only learns what is already there
	nextPoll float64
	last     map[*Guest]float64 // game time of each guest's last reaction
	kindT    [rxCount]float64
	anyT     float64
	seenVeh  map[*Vehicle]bool
	seenBody map[*Body]bool
	seenFire map[*Fire]bool
	seenAct  map[*partyAct]bool
	seenGu   map[*Guest]bool
	blk, wet bool
	notes    []rxNote
	said     int // reactions said in this party (tests)
	forceT   float64
}

var reactBook reactRun

// reactLive: the book of this party (a new party, a new book).
func (g *Game) reactLive() *reactRun {
	b := &reactBook
	if g == nil || g.lvl == nil {
		return nil
	}
	if b.g != g || b.lvl != g.lvl {
		*b = reactRun{g: g, lvl: g.lvl, last: map[*Guest]float64{}, seenVeh: map[*Vehicle]bool{}, seenBody: map[*Body]bool{},
			seenFire: map[*Fire]bool{}, seenAct: map[*partyAct]bool{}, seenGu: map[*Guest]bool{}}
		for i := range b.kindT {
			b.kindT[i] = -99
		}
		b.anyT = -99
		if *reactFlag != "" {
			b.forceT = 3
		}
	}
	return b
}

// reactNote: a hook for what the lists do not show (explosions). Cheap; safe outside a party.
func (g *Game) reactNote(k rxKind, pos Vec) {
	if g == nil || g.mode != ModePlay {
		return
	}
	if b := g.reactLive(); b != nil && len(b.notes) < 8 {
		b.notes = append(b.notes, rxNote{kind: k, pos: pos, at: g.time})
	}
}

// reactTick: called every frame of the party (next to personaTick).
func (g *Game) reactTick() {
	if g.mode != ModePlay {
		return
	}
	b := g.reactLive()
	if b == nil {
		return
	}
	g.rivalTick() // the rivalry of two famous guests (rivalry.go)
	if b.forceT > 0 && g.time >= b.forceT {
		b.forceT = 0
		g.reactForce(b)
	}
	if g.time < b.nextPoll {
		return
	}
	b.nextPoll = g.time + rxPoll
	g.reactPoll(b)
	keep := b.notes[:0]
	for _, n := range b.notes {
		if g.time < n.at {
			keep = append(keep, n)
			continue
		}
		g.reactTell(b, n)
	}
	b.notes = keep
}

// reactForce: -reaction <kind>: that reaction around the player, now.
func (g *Game) reactForce(b *reactRun) {
	f := strings.ToLower(*reactFlag)
	for k, n := range rxNames {
		if n == f && g.p != nil {
			g.reactTell(b, rxNote{kind: rxKind(k), pos: g.p.pos, at: g.time, global: true, forced: true})
		}
	}
}

// reactPoll: what changed in the lists since the last look.
func (g *Game) reactPoll(b *reactRun) {
	quiet := !b.primed // the first look: what is already there is no news
	b.primed = true
	add := func(n rxNote) {
		if !quiet && len(b.notes) < 8 {
			b.notes = append(b.notes, n)
		}
	}
	if on := g.blackoutOn(); on != b.blk {
		b.blk = on
		if on {
			add(rxNote{kind: rxBlackout, at: g.time, global: true})
		}
	}
	if wet := g.wth.started && !g.wth.plan.snow; wet != b.wet {
		b.wet = wet
		if wet {
			add(rxNote{kind: rxStorm, at: g.time + 1, global: true})
		}
	}
	for _, v := range g.veh {
		if v.dead || v.state != 1 || b.seenVeh[v] {
			continue
		}
		b.seenVeh[v] = true
		switch v.kind {
		case 0, 2:
			add(rxNote{kind: rxPolice, pos: Vec{v.x, v.y}, at: g.time})
		case 1, 3:
			add(rxNote{kind: rxAmbulance, pos: Vec{v.x, v.y}, at: g.time})
		case 7:
			add(rxNote{kind: rxFiremen, pos: Vec{v.x, v.y}, at: g.time})
		}
	}
	if v := g.fireTruck; v != nil && v.state == 1 && !b.seenVeh[v] { // the crew that runs in on foot
		b.seenVeh[v] = true
		add(rxNote{kind: rxFiremen, pos: Vec{v.x, v.y}, at: g.time + 1})
	}
	for _, bd := range g.bodies {
		if !b.seenBody[bd] {
			b.seenBody[bd] = true
			add(rxNote{kind: rxBody, pos: bd.pos, at: g.time + rxBodyWait})
		}
	}
	for _, f := range g.blaze.fires {
		if !b.seenFire[f] {
			b.seenFire[f] = true
			add(rxNote{kind: rxFire, pos: f.pos, at: g.time})
		}
	}
	for _, a := range g.pev.act {
		if b.seenAct[a] {
			continue
		}
		k, pos, ready, skip := g.reactActOf(a)
		if skip {
			b.seenAct[a] = true
			continue
		}
		if quiet || ready {
			b.seenAct[a] = true
			add(rxNote{kind: k, pos: pos, at: g.time})
		}
	}
	for _, gu := range g.guests {
		if b.seenGu[gu] {
			continue
		}
		b.seenGu[gu] = true
		if !gu.out() && gu.perf == "" && g.isFamous(guestSlug(gu)) {
			add(rxNote{kind: rxFamous, who: gu, at: g.time + rxFamWait})
		}
	}
}

// reactActOf: which reaction a running party event gives, where, and whether it is ready to be seen.
func (g *Game) reactActOf(a *partyAct) (k rxKind, pos Vec, ready, skip bool) {
	age := g.time - a.t0
	switch st := a.D.(type) {
	case *congaState:
		if len(st.line) == 0 || st.line[0].gu == nil {
			return 0, pos, false, false
		}
		return rxConga, st.line[0].gu.pos, age >= 3, false
	case *pogoState:
		return rxPogo, st.center, age >= 3 && (st.center != Vec{}), false
	case *visitState:
		if st.kind == nil || len(st.mem) == 0 || st.mem[0].gu == nil {
			return 0, pos, false, false
		}
		switch st.kind.id {
		case "visita_boda":
			k = rxWedding
		case "visita_baile":
			k = rxDanceCrew
		case "visita_famoso":
			k = rxFamous
		default:
			return 0, pos, false, true
		}
		return k, st.mem[0].gu.pos, st.phase == vsAct, false
	}
	return 0, pos, false, true
}

// rxCalm: a guest who can stop to comment: doing his own thing, nobody else holds him.
func (g *Game) rxCalm(gu *Guest) bool {
	if gu == nil || !lifeFree(gu) || gu.icon != "" || gu.hurry || gu.armed || gu.quirk == "kid" || gu.leader != nil {
		return false
	}
	switch gu.state {
	case gIdle, gDance, gDrink, gLounge, gChat, gGoto, gWaitP:
	default:
		return false
	}
	if !g.canWatch(gu) || gu == g.callerGuest || g.rivalHas(gu) || g.duet != nil && (g.duet.a == gu || g.duet.b == gu) {
		return false
	}
	return !g.pevTaken(gu)
}

// reactTell: picks up to rxPer calm guests close to the happening and gives each a line. true = somebody spoke.
func (g *Game) reactTell(b *reactRun, n rxNote) bool {
	if !n.forced && (g.time-b.kindT[n.kind] < rxKindGap || g.time-b.anyT < rxAnyGap || reactDice.Float64() >= rxChance) {
		return false
	}
	pos, r := n.pos, rxLoudR
	switch n.kind {
	case rxBody, rxFire:
		r = guestRange * g.blackoutSight()
	case rxFamous, rxConga, rxPogo, rxWedding, rxDanceCrew:
		r = 140 * g.blackoutSight()
	}
	if n.who != nil {
		if n.who.out() {
			return false
		}
		pos = n.who.pos
	}
	var near []*Guest
	for _, gu := range g.guests {
		if gu == n.who || gu.out() || gu.perf != "" {
			continue
		}
		if t, ok := b.last[gu]; ok && g.time-t < rxGuestCool {
			continue
		}
		if n.global {
			if !g.rxNearPlayer(gu.pos) {
				continue
			}
		} else if dist(gu.pos, pos) > r || !g.lvl.LOS(gu.pos, pos) {
			continue
		}
		if g.rxCalm(gu) {
			near = append(near, gu)
		}
	}
	if len(near) == 0 {
		return false
	}
	reactDice.Shuffle(len(near), func(i, j int) { near[i], near[j] = near[j], near[i] })
	want := 1
	if len(near) > 1 && (n.forced || reactDice.Float64() < rxSecond) {
		want = rxPer
	}
	spoke := 0
	for _, gu := range near {
		if spoke >= want {
			break
		}
		line := g.freshPhrase("react/"+rxNames[n.kind], rxLines[n.kind], reactDice.Intn)
		if line == "" {
			break // nothing new to say about it
		}
		if ll := g.localShout(gu, n.kind); ll != "" { // locallang.go: a local shouts in his language
			line = ll
		}
		gu.icon, gu.iconT = line, rxLine
		if !n.global && gu.state != gGoto {
			gu.dir = faceTo(gu.pos, pos)
		}
		b.last[gu] = g.time
		spoke++
	}
	if spoke == 0 {
		return false
	}
	b.kindT[n.kind], b.anyT = g.time, g.time
	b.said += spoke
	return true
}

// rxNearPlayer: close enough to a living player to be heard on his screen.
func (g *Game) rxNearPlayer(p Vec) bool {
	for _, pl := range g.players() {
		if pl != nil && !pl.dead && dist(pl.pos, p) < rxGlobalR {
			return true
		}
	}
	return false
}
