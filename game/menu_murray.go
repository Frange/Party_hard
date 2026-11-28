package game

import (
	"math"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// Murrey's talk (v1.9.1). The OFFER only comes with EVERYTHING at 100 % (the gold menu: every party, every trophy that counts -the
// optional 2-player ones do not-, characters, VIPs, killers, cops, the whole shop) AND the secret island won (murreyReady,
// debugprize.go; Progress.DebugPrize = 1, the player is told in the party and goes back to the menu). The main menu then shows
// Murrey, the talking skull of the endings (fin_murray.go), in the bottom right corner of the room (nothing of the menu is covered)
// with speech bubbles (ENTER / click for the next one): the owner's dialogue of 9 bubbles, then the question with ACEPTAR / CANCELAR.
// ACEPTAR saves Progress.HellUnlocked and starts the blood transition (menu_blood.go) that ends in the fall and EL INFIERNO; CANCELAR
// (or ESC at any moment) closes it. DebugPrize = 2 from the moment he starts; from then on his ICON stays fixed in the main menu
// (1 or 2 players), chatting by himself with varied quips (murreyChat); clicking it shows the code card (title MODO DEBUG, the arrows,
// a short phrase) and asks "¿Volver al Infierno?". The card of the code is also shown, in full, at the end of EL INFIERNO (hell_end.go,
// hesCode) the first time: that turns DEBUG on for the session and sets Progress.HellTold; the fallback talk of the menu (murTold)
// only comes when that card was skipped with ESC. EL INFIERNO is listed in the party selector only after it was won (Progress.HellDone).
// ---------------------------------------------------------------------------

const (
	murrayIdle = iota
	murrayTalk
	murrayAccept
)

// the kinds of bubble
const (
	pgSay  = iota // typed text
	pgCode        // the secret code: a lead line, the arrows, a closing line
	pgAsk         // the question; the buttons answer it
)

// the kinds of talk
const (
	murProp = iota // the proposal of the 110 % (no code): before the hell is won
	murTold        // the first time back in the menu after winning the hell: comments, the code, the offer to repeat
	murCode        // the icon after the hell: the code and the offer to repeat
)

const (
	murrayWait    = 1.5  // seconds in the quiet menu before he shows up (first time)
	murrayGuard   = 0.35 // a bubble ignores the keys this long after it opens (the key that opened it, a held key)
	murrayAccLine = 1.8  // how long he cheers after ACEPTAR before the blood starts
)

// murrayPage: one bubble.
type murrayPage struct {
	kind int
	line string // Spanish; tr() translates it
}

// murrayOffer: the talk's state (only in memory).
type murrayOffer struct {
	phase     int
	kind      int // murProp, murTold or murCode
	pages     []murrayPage
	page      int
	wait, t   float64 // t: seconds since the bubble opened
	sel       int     // 0 ACEPTAR, 1 CANCELAR
	forced    bool    // DEBUG / capture: no save, the accept shows the blood demo
	iconForce bool    // DEBUG / capture: the icon shows although the save has not reached 100 %
	iconSel   bool    // the keyboard / pad focus is on the icon of the menu
	mx, my    int     // the mouse as the icon saw it last (movement moves the focus)
}

// What he says (ES -> EN), <= 48 runes each.
var (
	// the offer (v1.9.1, the owner's exact dialogue; the last bubble is the question). "One Pice" / "Big Whoap": names of other
	// works, one letter changed (the naming policy)
	murrayProposal = [][2]string{
		{"Tengo algo que decirte", "I have something to tell you"},
		{"Primero, enhorabuena trozo de carne con patas", "First of all, congratulations, you chunk of meat with legs"},
		{"Has completado el 100% del juego", "You have completed 100% of the game"},
		{"Acabaste con todas las fiestas de este mísero planeta", "You ended all the parties of this miserable planet"},
		{"Pero... ¿ qué te parecería ir a una fiesta que no es de este mundo ?", "But... how would you like to go to a party that is not of this world ?"},
		{"Complétala y te daré el secreto mejor guardado", "Complete it and I will give you the best kept secret"},
		{"Unos lo llaman el One Pice, otros el Big Whoap...", "Some call it the One Pice, others the Big Whoap..."},
		{"Por aquí lo llaman el modo Dios o Debug", "Around here it is called God mode or Debug"},
		{"Cosas de programadores, ya sabes...", "Programmer stuff, you know..."},
	}
	// the first time back in the menu after the hell, when the code screen of the end was skipped with ESC
	murrayTold = [][2]string{
		{"¡Menudo trono! El Infierno tiene nuevo jefe.", "What a throne! Hell has a new boss."},
		{"Prometido es prometido: toma el secreto.", "A promise is a promise: take the secret."},
	}
	// the code card (the end of hell and the icon of the menu): title, the phrase of the end of hell, the shorter one of the menu
	murreyDebugTitle = [2]string{"MODO DEBUG", "DEBUG MODE"}
	murreyCodeFull   = [2]string{"Pulsa el código sólo en el menú principal para activarlo cuando quieras", "Enter the code only in the main menu to turn it on whenever you like"}
	murreyCodeShort  = [2]string{"Pulsa el código en el menú principal", "Enter the code in the main menu"}
	murrayAskLine    = [2]string{"Una fiesta sólo para valientes ¿ Vienes ?", "A party only for the brave. Coming ?"}
	// 2 players (v1.9.1): the last party fits ONE brave soul (player 1): the question says so, and the answer too.
	murrayAskLine2 = [2]string{"Última fiesta: un solo valiente (J1). ¿Vienes?", "Last party: one brave soul only (P1). Coming?"}
	// the question once the hell was won: to do it again
	murrayAgain  = [2]string{"¿Volver al Infierno?", "Back to Hell?"}
	murrayAgain2 = [2]string{"Infierno otra vez: solo J1 baja. ¿Vienes?", "Hell again: only P1 goes down. Coming?"}
	murrayCheer2 = [2]string{"¡Solo uno! J1 baja solo, J2 te espera...", "Just one! P1 goes down alone, P2 waits..."}
	// murrayCheer: his answer to ACEPTAR.
	murrayCheer = [2]string{"¡Esa es la actitud! Agárrate fuerte...", "That's the spirit! Hold on tight..."}
	// the icon of the menu: the first text next to him (2 lines); then he chats (murreyChat)
	murrayIconText = [2]string{"Tengo algo que decirte", "I have something to tell you"}
	// the closing hint under the dialogue (a line of the screen, not of the bubble)
	murrayHint = [2]string{"ENTER: seguir · ESC: cerrar", "ENTER: next · ESC: close"}
	// what the fixed Murrey of the menu says by himself, one at a time (<= 36 runes: 2 lines of his bubble)
	murreyChat = [][2]string{
		{"Tengo algo que decirte", "I have something to tell you"},
		{"¿Aburrido? Yo tengo un Infierno.", "Bored? I have a Hell."},
		{"Hoy la fiesta la monto yo.", "Tonight I throw the party."},
		{"El DEBUG: cosas de programadores.", "DEBUG: programmer stuff."},
		{"Un cráneo que habla. Lo normal.", "A talking skull. Perfectly normal."},
		{"Púlsame. Si te atreves.", "Click me. If you dare."},
		{"Demonios con conga. Te lo dije.", "Demons doing a conga. Told you."},
		{"Aquí abajo se cena a las 666.", "Down here dinner is at 666."},
		{"Tranquilo, no muerdo. Mucho.", "Relax, I don't bite. Much."},
		{"¿Recuerdas el código de flechas?", "Remember the arrow code?"},
		{"Soy el único que no pierde la cabeza.", "I'm the only one who keeps his head."},
		{"He visto cosas. Sobre todo fiestas.", "I've seen things. Mostly parties."},
		{"¿Otra vuelta por mi casa?", "Another round at my place?"},
		{"Ese trono te sentaba bien.", "That throne suited you."},
	}
)

// murrayAllLines: every bubble text (for the tests of length and translation).
func murrayAllLines() [][2]string {
	out := append([][2]string{}, murrayProposal...)
	out = append(out, murrayTold...)
	return append(out, murreyDebugTitle, murreyCodeFull, murreyCodeShort, murrayAskLine, murrayAskLine2, murrayAgain, murrayAgain2, murrayCheer, murrayCheer2)
}

var murrayButtons = [][2]string{{"ACEPTAR", "ACCEPT"}, {"CANCELAR", "CANCEL"}}

func init() {
	add := func(p [2]string) {
		if _, ok := langDataEN[p[0]]; !ok {
			langDataEN[p[0]] = p[1]
		}
	}
	for _, p := range append(append(murrayAllLines(), murreyChat...), [][2]string{murrayIconText, murrayHint, {"ENTER: continuar", "ENTER: continue"},
		{"¡100 % COMPLETADO!", "100 % COMPLETED!"}, {"Vuelve al menú: alguien te espera...", "Back to the menu: someone is waiting..."},
		{"Vuelve al menú", "Back to the menu"}}...) {
		add(p)
	}
	for _, p := range murrayButtons {
		add(p)
	}
}

// murrayKind: which talk the save asks for: the proposal until the hell is won, the code after it (first: the first time).
func (g *Game) murrayKind(first bool) int {
	switch {
	case !g.progress.HellDone:
		return murProp
	case first:
		return murTold
	}
	return murCode
}

// murrayPagesFor: the bubbles of a talk of that kind.
func murrayPagesFor(kind int) []murrayPage {
	var p []murrayPage
	ask := murrayAskLine[0]
	if twoPlayerMode {
		ask = murrayAskLine2[0]
	}
	switch kind {
	case murProp:
		for _, l := range murrayProposal {
			p = append(p, murrayPage{pgSay, l[0]})
		}
	case murTold, murCode:
		if kind == murTold {
			for _, l := range murrayTold {
				p = append(p, murrayPage{pgSay, l[0]})
			}
		}
		p = append(p, murrayPage{pgCode, murreyCodeShort[0]})
		ask = murrayAgain[0]
		if twoPlayerMode {
			ask = murrayAgain2[0]
		}
	}
	return append(p, murrayPage{pgAsk, ask})
}

// murrayAutoOK: may a talk come out by itself now? The save reached 100 % for real (the pending state: the proposal) or the hell was
// won and he has not told the code yet (HellTold); the menu is the real GOLD one, and nothing else (DEBUG, a celebration, the
// blood) is going on. One or two players (v1.9.1).
func (g *Game) murrayAutoOK() bool {
	if g.mode != ModeMenu || debugSnap != nil || g.dbg.tier != 0 || g.allFx.on || g.blood.on {
		return false
	}
	if g.progress.HellDone {
		return !g.progress.HellTold
	}
	return g.progress.DebugPrize == debugPrizePending && g.murreyReady()
}

// murrayIconShown: is the icon of Murrey in the main menu (1 or 2 players)? Once he has spoken (DebugPrize seen), and in the real
// menu (a DEBUG session shows it only when the row of the page MENÚ forces it).
func (g *Game) murrayIconShown() bool {
	if g.mode != ModeMenu {
		return false
	}
	return g.murray.iconForce || ((g.progress.DebugPrize == debugPrizeSeen || g.progress.HellDone) && debugSnap == nil && g.dbg.tier == 0)
}

// murrayType: how long page p takes to be typed (the lead line of the code page).
func (g *Game) murrayTypeLen(p murrayPage) float64 { return finTypeLen(tr(p.line)) }

// murrayPageDone: the bubble is fully typed (the buttons and the next-bubble key work after it).
func (g *Game) murrayPageDone() bool {
	m := &g.murray
	return m.t >= g.murrayTypeLen(m.pages[m.page])+0.2
}

// murrayAsking: the question is fully typed and the buttons answer to the keys.
func (g *Game) murrayAsking() bool {
	m := &g.murray
	return m.phase == murrayTalk && m.pages[m.page].kind == pgAsk && g.murrayPageDone()
}

// startMurray opens a talk. first: the sequence of the first time (the proposal, or after the hell the comments and the code), which
// is marked as heard: DebugPrize becomes "seen", HellTold true. forced: DEBUG and captures, nothing is saved.
func (g *Game) startMurray(forced, first bool) {
	kind := g.murrayKind(first)
	g.murray = murrayOffer{phase: murrayTalk, forced: forced, kind: kind, pages: murrayPagesFor(kind), iconForce: g.murray.iconForce, mx: g.murray.mx, my: g.murray.my}
	if !first || forced {
		return
	}
	changed := false
	if g.progress.DebugPrize == debugPrizePending {
		g.progress.DebugPrize, changed = debugPrizeSeen, true
	}
	if kind == murTold && !g.progress.HellTold {
		g.progress.HellTold, changed = true, true
		g.konamiOn = true // the code was shown here (the end of hell was skipped): DEBUG is on, as after the card of the end
	}
	if changed {
		saveProgress(g.progress)
	}
}

// murrayAskPage: the index of the question (always the last bubble).
func (g *Game) murrayAskPage() int { return len(g.murray.pages) - 1 }

// murrayClose: the talk ends (nothing else changes: the icon stays).
func (g *Game) murrayClose() {
	m := &g.murray
	forced := m.forced
	*m = murrayOffer{iconForce: m.iconForce, mx: m.mx, my: m.my}
	if forced {
		g.endDemoFx() // DEBUG: back to the DEBUG screen
	}
}

// updateMurray runs the talk and the blood transition; true when they own this frame (the menu is frozen).
func (g *Game) updateMurray() bool {
	g.murfxMenuTick(1.0 / 60) // the clock of the last time played (murfx_chat.go)
	if g.updateBlood() {
		return true
	}
	m := &g.murray
	switch m.phase {
	case murrayTalk:
		m.t += 1.0 / 60
		ready := m.t >= murrayGuard
		pg := m.pages[m.page]
		if ready && actBack.just() { // ESC at any moment: the talk is closed like CANCELAR (the code can be read again from the icon)
			g.murrayAnswer(false)
			return true
		}
		if pg.kind != pgAsk {
			if ready && (actConfirm.just() || ebitenClick()) {
				if !g.murrayPageDone() {
					m.t = g.murrayTypeLen(pg) + 0.2 // the first key shows the whole bubble...
				} else { // ...the next one goes on
					m.page++
					m.t = 0
				}
			}
			return true
		}
		cx, cy := ebiten.CursorPosition()
		hit := -1
		for i := range murrayButtons {
			if x, y, w, h := murrayBtnRect(i); float64(cx) >= x && float64(cx) < x+w && float64(cy) >= y && float64(cy) < y+h {
				hit = i
			}
		}
		if cx != g.lastMX || cy != g.lastMY {
			if hit >= 0 {
				m.sel = hit
			}
		}
		g.lastMX, g.lastMY = cx, cy
		if !ready {
			return true
		}
		if !g.murrayPageDone() {
			if actConfirm.just() || ebitenClick() {
				m.t = g.murrayTypeLen(pg) + 0.2
			}
			return true
		}
		if actLeft.just() || actRight.just() || actUp.just() || actDown.just() {
			m.sel = 1 - m.sel
		}
		switch {
		case actConfirm.just():
			g.murrayAnswer(m.sel == 0)
		case ebitenClick() && hit >= 0:
			g.murrayAnswer(hit == 0)
		}
		return true
	case murrayAccept:
		m.t += 1.0 / 60
		if actBack.just() { // ESC: the answer line is skipped
			m.t = murrayAccLine
		}
		if m.t >= murrayAccLine {
			forced := m.forced
			m.phase, m.t = murrayIdle, 0
			g.startBlood(forced) // forced: the DEBUG demo (never starts the hell)
		}
		return true
	}
	g.murreyChatTick(1.0 / 60)
	if !g.murrayAutoOK() {
		m.wait = 0
		return false
	}
	if m.wait += 1.0 / 60; m.wait >= murrayWait {
		g.startMurray(false, true)
	}
	return false
}

// murrayAnswer: ACEPTAR (yes) saves the unlock and goes to the blood; CANCELAR closes the talk (the icon stays).
func (g *Game) murrayAnswer(yes bool) {
	m := &g.murray
	if !yes {
		g.murrayClose()
		return
	}
	if !m.forced {
		g.progress.HellUnlocked = true
		saveProgress(g.progress)
		hellFallWarm() // the metal of the fall renders while he cheers and the blood runs (hell_music.go)
	}
	m.phase, m.t = murrayAccept, 0
	g.snd.Play("win")
}

// ---- the icon of the main menu ----------------------------------------------------------------------------------------

// The icon lives on the floor to the right of the bed: nothing else is there (the bed ends at x=724, the trophy case at y=188
// and the version lines start at y=497). Its bubble sits above the skull, both clear of the screen edge by >= 16 px.
const (
	murrayIconBubX, murrayIconBubY, murrayIconBubW, murrayIconBubH = 774.0, 332.0, 168.0, 56.0
	murrayIconFootX, murrayIconFootY                               = 904.0, 476.0
	murrayIconScale                                                = 2.0
)

// 2 players (v1.9.1): the beds fill the right side down to y~455, so the icon goes on the floor under them: a smaller skull
// (scale 1) facing a bubble on its right, in the strip between the list (x<250) and the version lines (x>650), y 470-524.
const (
	murrayIcon2BubX, murrayIcon2BubY, murrayIcon2BubW, murrayIcon2BubH = 332.0, 468.0, 240.0, 54.0
	murrayIcon2FootX, murrayIcon2FootY                                 = 300.0, 522.0
	murrayIcon2Scale                                                   = 1.0
)

// murrayIconLay: where the icon is (the players switch decides).
type murrayIconLay struct {
	bx, by, bw, bh, footX, footY, scale float64
	side                                bool // 2 players: the bubble is to the right of the skull (its tail points left)
}

func murrayIconLayout() murrayIconLay {
	if twoPlayerMode {
		return murrayIconLay{murrayIcon2BubX, murrayIcon2BubY, murrayIcon2BubW, murrayIcon2BubH, murrayIcon2FootX, murrayIcon2FootY, murrayIcon2Scale, true}
	}
	return murrayIconLay{murrayIconBubX, murrayIconBubY, murrayIconBubW, murrayIconBubH, murrayIconFootX, murrayIconFootY, murrayIconScale, false}
}

// murrayIconRect: the clickable block: the bubble and the skull (under it with 1 player, at its left with 2).
func murrayIconRect() (x, y, w, h float64) {
	l := murrayIconLayout()
	if l.side {
		return l.footX - 16, l.by - 2, l.bx + l.bw + 2 - (l.footX - 16), l.footY + 2 - (l.by - 2)
	}
	return l.bx, l.by, l.bw, l.footY + 2 - l.by
}

// updateMurrayIcon: the focus and the keys of the icon in the main menu; true when it took this frame (the rows must not move).
// rows: how many rows the list has; kon: the secret code of DEBUG was completed this frame.
func (g *Game) updateMurrayIcon(rows int, kon bool, onPlayers bool) bool {
	m := &g.murray
	if kon || !g.murrayIconShown() {
		m.iconSel = false
		return false
	}
	cx, cy := ebiten.CursorPosition()
	moved := cx != m.mx || cy != m.my
	m.mx, m.my = cx, cy
	x, y, w, h := murrayIconRect()
	over := float64(cx) >= x && float64(cx) < x+w && float64(cy) >= y && float64(cy) < y+h
	if moved {
		m.iconSel = over
	}
	open := func() { g.startMurray(false, false) }
	if over && ebitenClick() {
		open()
		return true
	}
	if m.iconSel {
		switch {
		case actConfirm.just():
			open()
		case actUp.just() || actLeft.just():
			m.iconSel = false
			g.mainSel = rows - 1
			if actLeft.just() {
				g.mainSel = clampI(g.mainSel, 0, rows-1)
			}
		case actDown.just(): // the cycle goes on to the Ko-fi icon (kofi.go)
			m.iconSel, g.mainSel, g.kofi.sel = false, 0, true
		}
		return true
	}
	switch {
	case actRight.just() && !onPlayers: // the players row uses ◄ ► for its switch
		m.iconSel = true
	case actDown.just() && g.mainSel == rows-1: // the cycle of the menu passes through the icon
		m.iconSel = true
		return true
	case actUp.just() && g.mainSel == 0:
		m.iconSel = true
		return true
	}
	return false
}

// drawMurrayIcon: his skull (a little bob) with a bubble that says he has something to tell (no blinking badge: removed in v1.9.1).
func (g *Game) drawMurrayIcon(dst *ebiten.Image) {
	if !g.murrayIconShown() || g.as == nil {
		return
	}
	imgs := g.as.props["murray"]
	if len(imgs) == 0 {
		return
	}
	sel := g.murray.iconSel
	talk := g.murray.phase != murrayIdle
	fr := finMurrayFrame(imgs[0], 0)
	if int(g.time*2.2)%7 == 0 && len(imgs) >= 3 { // now and then his jaw moves: he is dying to tell
		fr = finMurrayFrame(imgs[2], 2)
	}
	bob := math.Round(math.Sin(g.time*2.4) * 1.0)
	l := murrayIconLayout()
	sc := l.scale
	op := &ebiten.DrawImageOptions{}
	if l.side { // facing the bubble (to the right)
		op.GeoM.Scale(-sc, sc)
		op.GeoM.Translate(math.Round(l.footX+fr.ox*sc), math.Round(l.footY-fr.oy*sc+bob))
	} else { // the sprite faces left: towards the menu
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(math.Round(l.footX-fr.ox*sc), math.Round(l.footY-fr.oy*sc+bob))
	}
	dst.DrawImage(fr.img, op)
	if murfxBudSpeaking(g.time) { // one bubble at a time: the budgie is talking now (murfx_budgie.go)
		return
	}
	ink, paper := rgb(0x0a0a0c), rgb(0xf6f2e6)
	frame := ink
	if sel && !talk {
		paper, frame = rgb(0xfff0a0), rgb(0xffffff)
	}
	bx, by, bw, bh := l.bx, l.by, l.bw, l.bh
	fillRect(dst, bx-2, by-2, bw+4, bh+4, frame)
	fillRect(dst, bx, by, bw, bh, paper)
	if l.side {
		yc := by + bh - 14
		for c := 0.0; c < 9; c++ { // the tail, to the left, towards his head
			hh := 9 - c
			fillRect(dst, bx-2-c, yc-math.Floor(hh/2)-2, 1, hh+4, frame)
		}
		for c := -1.0; c < 9; c++ { // (c = -1 opens the 2 px border of the bubble)
			hh := 9 - math.Max(c, 0)
			fillRect(dst, bx-2-c, yc-math.Floor(hh/2), 1, hh, paper)
		}
	} else {
		for r := 0.0; r < 9; r++ { // the tail, towards his head
			x0 := l.footX - 22 + math.Floor(r/2)
			wd := 9 - r
			fillRect(dst, x0-2, by+bh+r, wd+4, 1, frame)
			fillRect(dst, x0, by+bh+r, wd, 1, paper)
		}
	}
	// the lines are centred in the box by their ink (one line of a box made for two sat on its top edge): same paper above and below
	lines := g.wrapLines(g.murreyChatText(), bw-20, 2)
	inkH := float64(len(lines)-1)*18 + fontInkRows
	y0 := math.Round(by+(bh-inkH)/2) - fontInkTop
	for i, t := range lines {
		g.drawInkText(dst, t, bx+10, y0+float64(i)*18, ink, 1.3)
	}
}

// Geometry (960x540). v1.9.1: nothing of the talk covers the menu: the list of rows (x < 430), the title and the logo stay free. Murrey
// stands in the bottom right corner of the room (16 px from the edges, over the rug and the wall), his bubble hangs over him with its
// bottom at murrayBubBottom, and the buttons and the hint sit to his right, all in the free right part (x >= 470).
const (
	murrayFootX, murrayFootY = 520.0, 524.0
	murrayScale              = 3.0
	murrayBubX               = 470.0
	murrayBubBottom          = 372.0 // the bottom of the paper of every bubble
	murrayBtnW, murrayBtnH   = 152.0, 44.0
	murrayBtnY               = 404.0
	murrayBtnGap             = 24.0
	murrayBtnX0              = 596.0
	murrayCodeW              = 440.0 // the code bubble's text area
	murrayCodeH              = 156.0
	murrayHintY              = 468.0
	murrayHintRight          = 928.0 // the hint is right aligned here
)

func murrayBtnRect(i int) (x, y, w, h float64) {
	return murrayBtnX0 + float64(i)*(murrayBtnW+murrayBtnGap), murrayBtnY, murrayBtnW, murrayBtnH
}

// murrayBubble: the bubble's rectangle (without its 2 px ink border) for text of width w and n lines. Pure.
func murrayBubble(w float64, n int) (bx, by, bw, bh float64) {
	bh = float64(n-1)*finBubLH + 2*finBubPad + 24
	return murrayBubX, murrayBubBottom - bh, math.Ceil(w) + 2*finBubPad, bh
}

// murrayCodeBubble: the bubble of the secret code (the title, the arrows, the phrase). Pure.
func murrayCodeBubble() (bx, by, bw, bh float64) {
	return murrayBubX, murrayBubBottom - murrayCodeH, murrayCodeW + 2*finBubPad, murrayCodeH
}

// the end of hell has a black screen of its own: Murrey on the left, the card in the middle (nothing under it to cover)
const (
	murreyStageFootX, murreyStageFootY = 150.0, 330.0
	murreyStageBubX, murreyStageBubY   = 235.0, 108.0
	murreyStageScale                   = 4.0
	murreyStageCodeW                   = 560.0 // the text area of the card of the end of hell (the long phrase fits 2 lines)
)

// murrayHintDraw: the closing hint of the dialogue, right aligned in the free part of the room.
func (g *Game) murrayHintDraw(dst *ebiten.Image, s string) {
	t := tr(s)
	g.drawText(dst, t, murrayHintRight-g.textW(t, 1), murrayHintY, rgb(0xb8b0d0), 1)
}

// drawMurrayBubble: the paper, the ink border and the tail towards his head (as the secret card of the endings).
func drawMurrayBubble(dst *ebiten.Image, bx, by, bw, bh float64) {
	ink, paper := rgb(0x0a0a0c), rgb(0xf6f2e6)
	fillRect(dst, bx-2, by-2, bw+4, bh+4, ink)
	fillRect(dst, bx, by, bw, bh, paper)
	for r := -2.0; r < finBubTail-1; r++ {
		x0 := bx + 12 - math.Floor((r+2)*1.5)
		wd := finBubTail - 1 - r
		if r >= 0 {
			fillRect(dst, x0-2, by+bh+r, wd+4, 1, ink)
		}
		fillRect(dst, x0, by+bh+r, wd, 1, paper)
	}
	tip := bx + 12 - math.Floor((finBubTail+1)*1.5) - 2
	fillRect(dst, tip, by+bh+finBubTail-1, 4, 1, ink)
}

// drawMurray: Murrey, his bubble and the buttons over the dimmed menu.
func (g *Game) drawMurray(dst *ebiten.Image) {
	m := &g.murray
	if m.phase == murrayIdle || g.as == nil {
		return
	}
	imgs := g.as.props["murray"]
	if len(imgs) == 0 {
		return
	}
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, 150))
	pg := murrayPage{pgSay, murrayCheer[0]}
	if twoPlayerMode {
		pg.line = murrayCheer2[0]
	}
	if m.phase == murrayTalk {
		pg = m.pages[m.page]
	}
	if pg.kind == pgCode { // the code card: Murrey, the title, the arrows and the phrase (the same as the end of hell)
		g.drawMurreyCodeCard(dst, m.t, pg.line, false)
		if m.phase == murrayTalk && m.t >= murrayGuard && g.murrayPageDone() && int(g.time*2)%2 == 0 {
			bx, by, bw, bh := murrayCodeBubble()
			_ = bx
			g.drawText(dst, "▶", bx+bw-finBubPad-8, by+bh-14, rgb(0xd07010), 1.3)
		}
		g.murrayHintDraw(dst, murrayHint[0])
		return
	}
	lines := g.finBubbleLines(pg.line)
	vis, open := finTypeAt(m.t, strings.Join(lines, " "))
	fr := finMurrayFrame(imgs[0], 0)
	if open && len(imgs) >= 3 {
		fr = finMurrayFrame(imgs[2], 2)
	}
	const sc = murrayScale
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(sc, sc) // the sprite faces left: towards the menu
	op.GeoM.Translate(math.Round(murrayFootX-fr.ox*sc), math.Round(murrayFootY-fr.oy*sc))
	dst.DrawImage(fr.img, op)
	ink := rgb(0x0a0a0c)
	w := 0.0
	for _, l := range lines { // the bubble has its final size from the first letter
		w = math.Max(w, g.textW(l, finBubScale))
	}
	bx, by, bw, bh := murrayBubble(w, len(lines))
	drawMurrayBubble(dst, bx, by, bw, bh)
	rest := vis
	for i, l := range lines {
		rs := []rune(l)
		n := minI(rest, len(rs))
		rest -= n + 1
		if n <= 0 {
			break
		}
		g.drawInkText(dst, string(rs[:n]), bx+finBubPad, by+finBubPad-4+float64(i)*finBubLH, ink, finBubScale)
	}
	if m.phase == murrayTalk && m.t >= murrayGuard && g.murrayPageDone() && pg.kind != pgAsk && int(g.time*2)%2 == 0 {
		g.drawText(dst, "▶", bx+bw-finBubPad-8, by+bh-14, rgb(0xd07010), 1.3) // there is more: ENTER
	}
	if m.phase == murrayTalk {
		g.murrayHintDraw(dst, murrayHint[0])
	}
	if !g.murrayAsking() {
		return
	}
	for i, b := range murrayButtons {
		x, y, bw2, bh2 := murrayBtnRect(i)
		base := rgb(0x2aa060)
		if i == 1 {
			base = rgb(0xb02838)
		}
		sel := i == m.sel
		fillRect(dst, x, y, bw2, bh2, shade(base, 0.45))
		frame := rgb(0x5a5a68)
		if sel {
			frame = rgb(0xffffff)
			fillRect(dst, x, y, bw2, bh2, shade(base, 0.75))
		}
		fillRect(dst, x-3, y-3, bw2+6, 3, frame)
		fillRect(dst, x-3, y+bh2, bw2+6, 3, frame)
		fillRect(dst, x-3, y, 3, bh2, frame)
		fillRect(dst, x+bw2, y, 3, bh2, frame)
		g.drawTextC(dst, b[0], x+bw2/2, y+14, rgb(0xf4f4f4), 1.6)
	}
}

// inside the code card (from the top of its bubble): the title, the middle of the arrows and the first line of the phrase
const (
	murrayCodeTitleY = 10.0
	murrayCodeArrowY = 62.0
	murrayCodeTextY  = 92.0
)

// drawMurreyCodeCard: Murrey (as in his talk: left, mirrored) and his bubble with the secret code: "MODO DEBUG" on top, the arrows of
// the code (konamiSeq, the same sequence konamiStep accepts) and the phrase typed under them. t: seconds since it opened.
func (g *Game) drawMurreyCodeCard(dst *ebiten.Image, t float64, phrase string, stage bool) {
	if g.as == nil {
		return
	}
	imgs := g.as.props["murray"]
	if len(imgs) == 0 {
		return
	}
	cw := murrayCodeW
	if stage {
		cw = murreyStageCodeW
	}
	lines := g.murreyCodeLines(phrase, cw)
	vis, open := finTypeAt(t, strings.Join(lines, " "))
	fr := finMurrayFrame(imgs[0], 0)
	if open && len(imgs) >= 3 {
		fr = finMurrayFrame(imgs[2], 2)
	}
	sc := murrayScale
	op := &ebiten.DrawImageOptions{}
	bx, by, bw, bh := murrayCodeBubble()
	if stage { // the black screen of the end of hell: Murrey bottom left, mirrored (he faces the card)
		sc = murreyStageScale
		bx, by, bw = murreyStageBubX, murreyStageBubY, cw+2*finBubPad
		op.GeoM.Scale(-sc, sc)
		op.GeoM.Translate(math.Round(murreyStageFootX+fr.ox*sc), math.Round(murreyStageFootY-fr.oy*sc))
	} else {
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(math.Round(murrayFootX-fr.ox*sc), math.Round(murrayFootY-fr.oy*sc))
	}
	dst.DrawImage(fr.img, op)
	ink := rgb(0x0a0a0c)
	drawMurrayBubble(dst, bx, by, bw, bh)
	g.drawInkText(dst, tr(murreyDebugTitle[0]), bx+math.Round((bw-g.textW(tr(murreyDebugTitle[0]), 2.6))/2), by+murrayCodeTitleY, rgb(0xb04800), 2.6)
	n := len(konamiSeq)
	step := float64(2*prizeArrowSize) + prizeArrowGap
	for i, a := range konamiSeq {
		dir := map[Action]int{actUp: 0, actDown: 1, actLeft: 2, actRight: 3}[a]
		cx := bx + bw/2 + (float64(i)-float64(n-1)/2)*step
		drawArrowDir(dst, cx, by+murrayCodeArrowY, prizeArrowSize, dir, rgb(0xd07010))
	}
	rest := vis
	for i, l := range lines {
		rs := []rune(l)
		k := minI(rest, len(rs))
		rest -= k + 1
		if k <= 0 {
			break
		}
		g.drawInkText(dst, string(rs[:k]), bx+finBubPad, by+murrayCodeTextY+float64(i)*finBubLH, ink, finBubScale)
	}
}

// murrayCodeTyped: the seconds a code card needs to type its phrase (and a little more).
func (g *Game) murrayCodeTyped(phrase string, stage bool) float64 {
	cw := murrayCodeW
	if stage {
		cw = murreyStageCodeW
	}
	lines := g.murreyCodeLines(phrase, cw)
	return finTypeLen(strings.Join(lines, " ")) + 0.2
}

// ---- what the fixed Murrey of the menu says -------------------------------------------------------------------

const murreyChatEvery = 7.0 // seconds each quip stays in his bubble

// murreyChatSt: the quip in his bubble and its clock (only in memory).
type murreyChatSt struct {
	i    int
	t    float64
	seed uint32
	// area C (murfx_chat.go): a line of the progress instead of the quip i, the clock of the last time played, the goodbye
	cur      [2]string
	has      bool
	lastKind string
	prev     int64
	stamped  bool
	stampT   float64
	greeted  bool
	forced   bool // debug: PH_MURFX_CHAT already applied
	bye      bool
	byeT     float64
}

// murreyChatNow: the pair (ES, EN) he says now.
func (g *Game) murreyChatNow() [2]string {
	if g.murChat.has {
		return g.murChat.cur
	}
	if len(murreyChat) == 0 {
		return murrayIconText
	}
	return murreyChat[clampI(g.murChat.i, 0, len(murreyChat)-1)]
}

// murreyChatTick: every murreyChatEvery seconds (while the icon is on) he says another one, never the same twice in a row.
func (g *Game) murreyChatTick(dt float64) {
	c := &g.murChat
	if !g.murrayIconShown() || g.murray.phase != murrayIdle || len(murreyChat) < 2 || c.bye {
		return
	}
	if !c.greeted { // coming back after a day or more: he greets you first (murfx_chat.go)
		c.greeted = true
		if g.murfxGreet() {
			c.t = 0
			return
		}
	}
	if c.t += dt; c.t < murreyChatEvery {
		return
	}
	c.t = 0
	if c.seed == 0 {
		c.seed = uint32(time.Now().UnixNano()) | 1
	}
	c.seed = c.seed*1664525 + 1013904223
	n := int(c.seed>>16) % (len(murreyChat) - 1)
	if n >= c.i {
		n++ // skip the one he just said
	}
	c.i = n
	g.murfxPickChat() // now and then a line that depends on your progress or a hint (murfx_chat.go)
}

// murreyCodeLines: the phrase of the code card in the lines of its bubble (the letters of finBubScale, at most 3 lines).
func (g *Game) murreyCodeLines(phrase string, w float64) []string {
	return wrapBubble(tr(phrase), w, func(s string) float64 { return g.textW(s, finBubScale) }, 3)
}
