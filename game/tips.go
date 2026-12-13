package game

import (
	"flag"
	"fmt"
)

// ---------------------------------------------------------------------------
// ONE-TIME TIPS (v1.9.207). Until now a newcomer only had the key strip of the first seconds and the "?" window. Five
// short tips now explain the basics, each one the FIRST time its situation really happens in a party:
//
//	tipBody     a player stands next to a body                -> how to carry it and where to hide it
//	tipTrap     a player stands next to a trap not armed yet   -> how to arm it (and that it gets him too)
//	tipWitness  the "!" alert is over a player (suspect.go)    -> kill the witness before he warns, or get away
//	tipCuffs    the handcuffs are over a player (idlemark.go)  -> the police were warned and look for him: NOT an arrest
//	tipDance    a player stands calm among several guests      -> what dancing really does (game.go danceRoll: some
//	            guests come to dance next to him, others walk away; it does NOT hide him from anybody)
//
// RULES
//   - one at a time, in the message bar of the bottom centre (msgbar.go, kind barTip): a box with paper, clear of the
//     HUD and the key strip, never over a player (the bar hides while one walks under it and its clock
//     waits), after the hint plate of the start and the cards and before the news line. tipSecs seconds, the game is
//     never paused, and tipGap seconds pass before another one.
//   - the keys are the real ones of the player it talks to (actionHintFor: his keyboard keys, or the buttons of his
//     pad when he plays on one); with two players the line starts with J1 / J2.
//   - seen = it was really on screen for tipSeenSecs seconds: then its mark goes to the save (g.markSeen, the map of
//     seen_intro: Progress.Stats, keys tipKeys) and it never comes back. A tip that spent its time hidden under a
//     player is not marked: it comes again the next time. A save with tipWins parties won has seen them all (nothing is
//     written for that). The keys do not start with "seen_" on purpose: keepSeen (scenes.go) carries the seen_* marks
//     of the cinematics into a NEW game, and a new game (no party won) should get its tips again.
//   - never in the RETO DE HOY, the stealth mode, the bonus parties (the maze, Battle Royal, Wally, hunted), a boss
//     fight in its arena, the island, hell or a test party of the editor.
//
// Under go test the tips are OFF unless a test asks for them (tipsInTests, tips_test.go): many tests put bodies, traps
// and cuffs next to the player and read the message bar. Production code never asks whether it runs in a test.
// ---------------------------------------------------------------------------

const (
	tipBody = iota
	tipTrap
	tipWitness
	tipCuffs
	tipDance
	tipCount
)

// tipKeys: the mark of each tip in Progress.Stats (g.seen / g.markSeen).
var tipKeys = [tipCount]string{"tip_body", "tip_trap", "tip_witness", "tip_cuffs", "tip_dance"}

const (
	tipSecs       = 5.0          // seconds a tip has the bar
	tipSeenSecs   = 2.0          // really on screen this long = read
	tipGap        = 6.0          // seconds between two tips
	tipGiveUp     = 20.0         // a tip that waited this long for the bar (the hint, cards) is dropped, not marked
	tipWins       = keyStripWins // a save with this many parties won has seen every tip
	tipBodyR      = 30.0         // next to a body (the interact key reaches 22 px, game.go interact)
	tipTrapR      = 22.0         // next to a trap (the interact key reaches 16 px of its foot)
	tipDanceR     = 95.0         // the guests who react to a dance (game.go danceRoll)
	tipDanceN     = 4            // ...this many of them around
	tipDanceAfter = 20.0         // not in the first seconds of the party
	tipEvery      = 6            // the situations are looked at every this many frames
)

// tipText: the two lines of each tip, in Spanish (lang entries below). %s = a key of the player.
var tipText = [tipCount][2]string{
	tipBody:    {"CADÁVER: si alguien lo ve, llamará a la policía", "%s: cargarlo. Suéltalo con %s junto a un armario, arbusto o contenedor"},
	tipTrap:    {"TRAMPA: %s para armarla y ¡aléjate!", "Tarda 2,5 s en cargarse y salta cuando alguien pasa. A ti también te alcanza"},
	tipWitness: {"¡TE HAN VISTO! Un testigo va a avisar a la policía", "Mátalo antes de que llegue a un teléfono o a un agente, o aléjate de aquí"},
	tipCuffs:   {"ESPOSAS: la policía ha sido avisada y te busca", "No te han detenido: huye, escóndete o cámbiate de ropa en un armario"},
	tipDance:   {"BAILAR: pulsa %s sin moverte", "Unos invitados se acercan a bailar contigo y otros se van: sirve para separarlos"},
}

func init() {
	for es, en := range map[string]string{
		tipText[tipBody][0]:    "BODY: if somebody sees it, they will call the police",
		tipText[tipBody][1]:    "%s: carry it. Drop it with %s next to a closet, bush or bin",
		tipText[tipTrap][0]:    "TRAP: %s to arm it, then get away!",
		tipText[tipTrap][1]:    "It takes 2.5 s to load and goes off when someone walks by. It gets you too",
		tipText[tipWitness][0]: "YOU WERE SEEN! A witness is off to warn the police",
		tipText[tipWitness][1]: "Kill him before he reaches a phone or an officer, or get away from here",
		tipText[tipCuffs][0]:   "HANDCUFFS: the police have been warned and are after you",
		tipText[tipCuffs][1]:   "You are not under arrest: run, hide or change clothes in a closet",
		tipText[tipDance][0]:   "DANCE: press %s standing still",
		tipText[tipDance][1]:   "Some guests come to dance with you and others leave: good for splitting them up",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}

// tipsTestsOff: set by the tests' init (ramp_flag_test.go); a test that wants the tips clears it (tipsInTests).
var tipsTestsOff bool

// tipDemo: the debug flag -tip N (captures; the progress is frozen like with every flag): tip N (1..5) is shown once
// the hint plate of the start is gone, whatever the save says, and the players are walked away from the bar.
var tipDemo = flag.Int("tip", 0, "in the party: show the one-time tip N (1 body, 2 trap, 3 witness, 4 handcuffs, 5 dance) after the hint of the start (debug)")

// tipState: the tips of the party in progress (g.tips).
type tipState struct {
	lvl   *Level  // the party this state belongs to (a new party starts clean)
	cur   int     // the tip that has (or waits for) the bar; meaningful while on
	on    bool    // a tip is in progress
	who   int     // the player it talks to (0 / 1)
	t     float64 // seconds it has had the bar
	shown float64 // seconds really on screen
	wait  float64 // seconds it has waited for the bar / until another tip may come
	n     int     // frames (the situations are looked at every tipEvery)
	demo  bool    // the tip in progress is the one of -tip (never marked as seen)
	demod bool    // -tip: already shown in this party
}

// start: tip cur begins for player who.
func (t *tipState) start(cur, who int, demo bool) {
	t.on, t.cur, t.who, t.t, t.shown, t.wait, t.demo = true, cur, who, 0, 0, 0, demo
}

// tipsAllowed: the party in progress may show tips at all.
func (g *Game) tipsAllowed() bool {
	if tipsTestsOff || g.mode != ModePlay || g.lvl == nil || thumbMode || g.walkBot || g.selftest > 0 {
		return false
	}
	return g.dc == nil && !g.challenge && !g.stealth && !g.fromEditor && !g.bonusOn() && !g.mazeOn() && !g.royaleOn() &&
		!g.bossArena && !g.isHell() && !g.isIsland()
}

// tipSeen: this save does not need tip i any more.
func (g *Game) tipSeen(i int) bool {
	return g.partiesWon() >= tipWins || g.seen(tipKeys[i])
}

// tipActive: a tip has the bar or waits for it (the news wait meanwhile, msgbar.go barBusy).
func (g *Game) tipActive() bool { return g.tips.on && g.tips.lvl == g.lvl && g.tipsAllowed() }

// tipLines: the two lines of tip i for player who, in Spanish with his real keys (the bar translates them).
func (g *Game) tipLines(i, who int) (head, body string) {
	use, dance := actionHintFor(actInteract, who), actionHintFor(actDance, who)
	head, body = tipText[i][0], tipText[i][1]
	switch i {
	case tipBody:
		body = fmt.Sprintf(body, use, use)
	case tipTrap:
		head = fmt.Sprintf(head, use)
	case tipDance:
		head = fmt.Sprintf(head, dance)
	}
	return
}

// tipBarItem: what the message bar shows for the tip in progress (msgbar.go barItemNow).
func (g *Game) tipBarItem() (barItem, bool) {
	if !g.tipActive() {
		return barItem{}, false
	}
	head, body := g.tipLines(g.tips.cur, g.tips.who)
	head = tr(head)
	accent := rgb(0x60d0ff)
	if g.is2P() { // whose keys these are, in his colour
		head = g.playerName(g.players()[g.tips.who%len(g.players())]) + " · " + head
		accent = playerColor(g.tips.who)
	}
	return barItem{kind: barTip, accent: accent, lines: g.barFit([]barLine{{head, accent}, {body, rgb(0xf4f6ff)}})}, true
}

// tipBodyNear: p stands next to a body lying on the floor (one he could pick up).
func (g *Game) tipBodyNear(p *Player) bool {
	for _, b := range g.bodies {
		if b != nil && !b.carried && !b.bagged && b.fallT <= 0 && !g.bodyHeld(b) && dist(p.pos, b.pos) < tipBodyR {
			return true
		}
	}
	return false
}

// tipTrapNear: p stands next to a trap he could arm now.
func (g *Game) tipTrapNear(p *Player) bool {
	for _, pr := range g.lvl.Props {
		if trapProp(pr) && !pr.gone && !pr.used && pr.armT == 0 && !pr.armed && !pr.armWait && distRect(p.pos, pr.Foot) < tipTrapR {
			return true
		}
	}
	return false
}

// tipDanceSpot: p is calm (nobody after him, nothing on his shoulder, not dancing) with several guests in sight around.
func (g *Game) tipDanceSpot(p *Player) bool {
	if g.time < tipDanceAfter || g.wanted > 0 || p.danceT > 0 || g.playerAlert(p) {
		return false
	}
	n := 0
	for _, gu := range g.guests {
		if !gu.out() && gu.perf == "" && dist(gu.pos, p.pos) < tipDanceR && g.lvl.LOS(gu.pos, p.pos) {
			if n++; n >= tipDanceN {
				return true
			}
		}
	}
	return false
}

// tipSituation: the tip whose situation is happening now and the player it happens to (-1 = none). The urgent ones first.
func (g *Game) tipSituation() (tip, who int) {
	for _, p := range g.players() {
		if p == nil || p.dead || p.jail.held {
			continue
		}
		free := !p.hidden && p.carrying == nil
		switch {
		case !g.tipSeen(tipCuffs) && g.cuffsShownOver(p):
			return tipCuffs, p.idx
		case !g.tipSeen(tipWitness) && !p.hidden && g.playerAlert(p):
			return tipWitness, p.idx
		case !g.tipSeen(tipBody) && free && g.tipBodyNear(p):
			return tipBody, p.idx
		case !g.tipSeen(tipTrap) && free && g.tipTrapNear(p):
			return tipTrap, p.idx
		case !g.tipSeen(tipDance) && free && g.tipDanceSpot(p):
			return tipDance, p.idx
		}
	}
	return -1, 0
}

// tipsTick: every frame of the party (updatePlay, right after the message bar decided what it shows).
func (g *Game) tipsTick(dt float64) {
	t := &g.tips
	if t.lvl != g.lvl { // a new party
		*t = tipState{lvl: g.lvl}
	}
	if !g.tipsAllowed() {
		t.on = false
		return
	}
	if t.on {
		if g.bar.kind != barTip { // the hint of the start or a card has the bar
			if t.wait += dt; t.wait > tipGiveUp {
				t.on, t.wait = false, tipGap
				return
			}
			if t.n++; t.t == 0 && !t.demo && t.n%tipEvery == 0 { // not shown yet: is its situation still there?
				switch tip, who := g.tipSituation(); {
				case tip < 0:
					t.on = false // it went away while waiting (he left the body): nothing to explain now
				case tip != t.cur || who != t.who:
					wait := t.wait
					t.start(tip, who, false) // something more urgent happens now
					t.wait = wait
				}
			}
			return
		}
		if !g.barPaused() {
			t.t += dt
		}
		if !g.bar.hidden {
			t.shown += dt
			if t.shown >= tipSeenSecs && !t.demo {
				g.markSeen(tipKeys[t.cur]) // read: never again in this save (nothing is written while the progress is frozen)
			}
		}
		if t.t >= tipSecs && g.centreRead() {
			t.on, t.wait = false, tipGap
		}
		return
	}
	if t.wait > 0 {
		t.wait -= dt
		return
	}
	if d := *tipDemo; d >= 1 && d <= tipCount && !t.demod && g.time > 1 && !g.levelHintPending() {
		t.demod = true
		t.start(d-1, 0, true)
		return
	}
	if t.n++; t.n%tipEvery != 0 {
		return
	}
	if tip, who := g.tipSituation(); tip >= 0 {
		t.start(tip, who, false)
	}
}
