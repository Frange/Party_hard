package game

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// RETO (v1.4.1): a small challenge that comes every 2 or 3 parties (it replaces the RETO DE HOY button of the party
// list, which nobody used). How it works:
//
//   - every party started from startLevel counts (not STEALTH, not the editor, not the debug RETO DE HOY):
//     Progress.RetoIn = plain parties left before the next one. When it is 0 the party brings a challenge
//     (Progress.RetoCur), picked with its OWN dice (retoDice, never g.rng) from retoBank, never the one of the
//     previous challenge (Progress.RetoLast) and only among the ones the party can offer (traps, hiding places...).
//   - it is shown in a short card at the start (the medal-size toast, after the level hint plate) and as a chip in
//     the HUD (hud.go hudChips): "RETO 1/3", "RETO 2:41", green "RETO OK" once it is safe, red "RETO FALLADO".
//   - when the party is WON the challenge is over: if it was met, its points are added to the total AFTER the x5 of
//     the old RETO (levelscore.go previewFinish) and shown in the newspaper ("Reto cumplido"); then RetoIn = 1 or 2
//     (a challenge every 2 or 3 parties, at random). Lost or left parties keep it armed for the next party.
//   - completing one also counts the old stat "daily" (the secret trophy s_daily, now "Completa un RETO") and a new
//     stat "retos". The RETO DE HOY code (daily.go) stays, inert: only the debug flag -challenge reaches it; its save
//     keys (challengeLock / challengeDone) are kept untouched.
// ---------------------------------------------------------------------------

type retoKind int

const (
	rkNever retoKind = iota // met unless something happens (it fails at once)
	rkCount                 // reach N of something
	rkCalm                  // no kill of yours before retoCalmS seconds (safe after that)
	rkFast                  // finish before retoFastS seconds
)

const (
	retoCalmS = 120.0
	retoFastS = 240.0
)

type retoDef struct {
	id, name, desc string
	pts            int
	kind           retoKind
	need           int
}

// the bank: every condition is read from counters the party already keeps (runStats, policeCalled, stars...).
var retoBank = []retoDef{
	{"calma", "Sangre fría", "Nadie cae por tu mano en 2 minutos", 300, rkCalm, 0},
	{"fantasma", "Fantasma", "Que nadie te vea matar", 600, rkNever, 0},
	{"sincuchillo", "Manos limpias", "Sin cuchillo: trampas, veneno o explosiones", 700, rkNever, 0},
	{"expres", "Exprés", "Termina la fiesta antes de 4:00", 400, rkFast, 0},
	{"sirenas", "Sin sirenas", "Que nadie llame a la policía", 500, rkNever, 0},
	{"pasito", "Paso a paso", "No corras en toda la fiesta", 300, rkNever, 0},
	{"esposas", "Sin esposas", "Que nunca te señalen como sospechoso", 350, rkNever, 0},
	{"estrellas", "Perfil bajo", "Que no hallen 30 de tus cuerpos", 350, rkNever, 0},
	{"cadena", "En cadena", "Encadena 5 bajas seguidas", 350, rkCount, 5},
	{"limpieza", "Limpieza", "Esconde 3 cuerpos", 300, rkCount, 3},
	{"trampero", "Trampero", "Mata a 3 con trampas", 400, rkCount, 3},
	{"sinrastro", "Sin rastro", "Consigue 5 bajas limpias", 350, rkCount, 5},
}

func init() {
	for k, v := range map[string]string{
		"Sangre fría": "Cold blood", "Nadie cae por tu mano en 2 minutos": "Nobody falls by your hand for 2 minutes",
		"Fantasma": "Ghost", "Que nadie te vea matar": "Let nobody see you kill",
		"Manos limpias": "Clean hands", "Sin cuchillo: trampas, veneno o explosiones": "No knife: traps, poison or blasts",
		"Exprés": "Express", "Termina la fiesta antes de 4:00": "Finish the party before 4:00",
		"Sin sirenas": "No sirens", "Que nadie llame a la policía": "Let nobody call the police",
		"Paso a paso": "Step by step", "No corras en toda la fiesta": "No running in the whole party",
		"Sin esposas": "No cuffs", "Que nunca te señalen como sospechoso": "Never be marked as a suspect",
		"Perfil bajo": "Low profile", "Que no hallen 30 de tus cuerpos": "Keep your bodies found under 30",
		"En cadena": "Chain gang", "Encadena 5 bajas seguidas": "Chain 5 kills in a row",
		"Limpieza": "Clean-up", "Esconde 3 cuerpos": "Hide 3 bodies",
		"Trampero": "Trapper", "Mata a 3 con trampas": "Kill 3 with traps",
		"Sin rastro": "No trace", "Consigue 5 bajas limpias": "Get 5 clean kills",
		"RETO": "CHALLENGE", "RETO OK": "CHALLENGE OK", "RETO FALLADO": "CHALLENGE FAILED", "RETO %d/%d": "CHALLENGE %d/%d",
		"RETO %d:%02d": "CHALLENGE %d:%02d", "RETO · %s": "CHALLENGE · %s", "+%d puntos al ganar": "+%d points if you win",
		"¡RETO CUMPLIDO!": "CHALLENGE DONE!", "+%d puntos al terminar la fiesta": "+%d points when the party ends",
		"Reto fallado: %s": "Challenge failed: %s", "Reto cumplido": "Challenge done",
		"RETO: en esta partida": "CHALLENGE: in this party", "RETO pendiente: %s": "CHALLENGE pending: %s",
		"Próximo RETO dentro de %d partidas": "Next CHALLENGE in %d parties", "Próximo RETO en la siguiente partida": "Next CHALLENGE in the next party",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

func retoByID(id string) (int, bool) {
	for i, d := range retoBank {
		if d.id == id {
			return i, true
		}
	}
	return -1, false
}

// retoDice: the own dice of the challenge (tests replace it).
var retoDice = rand.New(rand.NewSource(time.Now().UnixNano()))

// retoForce: the debug flag -reto N (1..len(retoBank)) forces that challenge on the party of -level.
var retoForce int

const (
	rsActive = iota
	rsSafe   // met: the points come when the party is won
	rsFailed
)

// retoRun: the challenge of the party in progress (nil = none).
type retoRun struct {
	idx    int
	state  int
	hid    int  // bodies hidden in this party
	ran    bool // a player ran
	stars  int  // the most stars of the party
	paid   bool // its points went into the final total
	toastd bool // the "done" toast was queued
	carded bool // the start card was queued (after the start marker and the level hint plate)
}

func (r *retoRun) def() retoDef { return retoBank[r.idx] }

// retoFits: can this party offer the challenge?
func (g *Game) retoFits(d retoDef) bool {
	if g.lvl == nil {
		return false
	}
	traps, hides := 0, 0
	for _, pr := range g.lvl.Props {
		if pr.K == nil {
			continue
		}
		if pr.K.Trap != "" {
			traps++
		}
		if pr.K.Hide {
			hides++
		}
	}
	if g.obj != nil && g.obj.o.clashes(d.id) { // the objective of the level asks the same thing (levelobjectives.go)
		return false
	}
	switch d.id {
	case "trampero":
		return traps >= 3
	case "limpieza":
		return hides >= 1
	case "expres":
		return g.crowdExtra == 0 // the big parties take longer
	}
	return true
}

// retoPick: a challenge for this party, never `last`, only among those the party can offer.
func (g *Game) retoPick(r *rand.Rand, last string) int {
	var ok []int
	for i, d := range retoBank {
		if d.id != last && g.retoFits(d) {
			ok = append(ok, i)
		}
	}
	if len(ok) == 0 {
		return -1
	}
	return ok[r.Intn(len(ok))]
}

// retoBegin: called by startLevel after loadLevel. Counts the party and arms the challenge when it is due.
func (g *Game) retoBegin() {
	g.rt = nil
	if g.stealth || g.dc != nil || g.fromEditor || g.lvl == nil {
		return
	}
	p := &g.progress
	idx := -1
	switch {
	case retoForce > 0 && retoForce <= len(retoBank):
		idx = retoForce - 1
	case p.RetoCur != "":
		if i, ok := retoByID(p.RetoCur); ok && g.retoFits(retoBank[i]) {
			idx = i
		} else if i := g.retoPick(retoDice, p.RetoLast); i >= 0 { // this party cannot offer it: another one
			idx = i
		}
	case p.RetoIn > 0:
		p.RetoIn--
		return
	default:
		idx = g.retoPick(retoDice, p.RetoLast)
	}
	if idx < 0 {
		return
	}
	p.RetoCur = retoBank[idx].id
	g.rt = &retoRun{idx: idx} // the card comes in retoTick, once the start marker and the hint plate are gone
}

// retoKills: the kills of the players in this party.
func (g *Game) retoKills() int { return g.run.killsOf(0) + g.run.killsOf(1) }

// retoProgress: how far a counting challenge is (n of need).
func (g *Game) retoProgress() int {
	r := g.rt
	if r == nil {
		return 0
	}
	switch r.def().id {
	case "cadena":
		return maxI(g.run.chainMax[0], g.run.chainMax[1])
	case "limpieza":
		return r.hid
	case "trampero":
		return g.run.total(kcTrap)
	case "sinrastro":
		return g.run.cleanKills[0] + g.run.cleanKills[1]
	}
	return 0
}

// retoBroken: has a "never" challenge been broken?
func (g *Game) retoBroken() bool {
	r := g.rt
	switch r.def().id {
	case "fantasma":
		return g.run.seen[0]+g.run.seen[1] > 0
	case "sincuchillo":
		return g.run.knifed
	case "sirenas":
		return g.policeCalled
	case "pasito":
		return r.ran
	case "esposas":
		return g.run.cuffed[0]+g.run.cuffed[1] > 0
	case "estrellas":
		return g.objStarsOver()
	}
	return false
}

// retoTick: called every frame of the party (updatePlay).
func (g *Game) retoTick() {
	r := g.rt
	if r == nil || g.mode != ModePlay {
		return
	}
	if !r.carded && !g.sb.active() && !g.levelHintActive() { // a toast shown under the plate would be dropped as read
		r.carded = true
		g.toasts = append(g.toasts, trophyToast{reto: r.idx + 1, lvl: g.lvl})
	}
	if r.state == rsFailed {
		return
	}
	for _, pl := range g.players() {
		if pl.running {
			r.ran = true
		}
	}
	r.stars = maxI(r.stars, g.stars)
	d := r.def()
	switch d.kind {
	case rkNever:
		if g.retoBroken() {
			g.retoFail()
		}
	case rkCount:
		if r.state == rsActive && g.retoProgress() >= d.need {
			g.retoSafe()
		}
	case rkCalm:
		if g.retoKills() > 0 && g.time < retoCalmS {
			g.retoFail()
		} else if r.state == rsActive && g.time >= retoCalmS {
			g.retoSafe()
		}
	case rkFast:
		if g.time >= retoFastS {
			g.retoFail()
		}
	}
}

func (g *Game) retoFail() {
	g.rt.state = rsFailed
	g.say(fmt.Sprintf(tr("Reto fallado: %s"), tr(g.rt.def().name)))
}

func (g *Game) retoSafe() {
	r := g.rt
	r.state = rsSafe
	if !r.toastd {
		r.toastd = true
		g.toasts = append(g.toasts, trophyToast{reto: r.idx + 1, retoDone: true, lvl: g.lvl})
	}
}

// retoMet: at the end of a won party, is the challenge met?
func (g *Game) retoMet() bool {
	r := g.rt
	if r == nil || r.state == rsFailed {
		return false
	}
	switch r.def().kind {
	case rkNever:
		return !g.retoBroken()
	case rkCount:
		return g.retoProgress() >= r.def().need
	case rkCalm:
		return g.retoKills() == 0 || g.clockTime() >= retoCalmS || r.state == rsSafe
	case rkFast:
		t := g.endTime
		if t <= 0 {
			t = g.clockTime()
		}
		return t < retoFastS
	}
	return false
}

// retoBonus: the points of the challenge for the final total (0 when there is none or it was not met).
func (g *Game) retoBonus() int {
	if g.retoMet() {
		return g.rt.def().pts
	}
	return 0
}

// retoWin: the party was won (completeLevel, after finishScore): the challenge is over, met or not.
func (g *Game) retoWin() {
	r := g.rt
	if r == nil || r.paid {
		return
	}
	r.paid = true
	if g.run.fin.reto > 0 {
		g.stat("retos", 1)
		g.stat("daily", 1) // the old secret trophy of the RETO DE HOY (trophies3.go) now comes from here
	}
	p := &g.progress
	p.RetoLast, p.RetoCur = r.def().id, ""
	p.RetoIn = 1 + retoDice.Intn(2) // one or two plain parties: a challenge every 2 or 3
}

// retoChip: the text and colour of the HUD chip ("" = no chip).
func (g *Game) retoChip() (string, [3]uint8) {
	r := g.rt
	if r == nil || g.stealth || g.mode != ModePlay {
		return "", [3]uint8{}
	}
	orange, green, red := [3]uint8{0xff, 0x90, 0x30}, [3]uint8{0x60, 0xe0, 0x90}, [3]uint8{0xff, 0x4a, 0x3a}
	switch {
	case r.state == rsFailed:
		return "RETO FALLADO", red
	case r.state == rsSafe:
		return "RETO OK", green
	}
	d := r.def()
	switch d.kind {
	case rkCount:
		return fmt.Sprintf("RETO %d/%d", minI(g.retoProgress(), d.need), d.need), orange
	case rkCalm:
		left := int(retoCalmS - g.clockTime())
		return fmt.Sprintf("RETO %d:%02d", left/60, left%60), orange
	case rkFast:
		left := int(retoFastS - g.clockTime())
		c := orange
		if left < 60 {
			c = red
		}
		return fmt.Sprintf("RETO %d:%02d", left/60, left%60), c
	}
	return "RETO", orange
}

// retoMenuLine: the line of the party list where the RETO DE HOY button was.
func (g *Game) retoMenuLine() string {
	p := &g.progress
	switch {
	case p.RetoCur != "":
		if i, ok := retoByID(p.RetoCur); ok {
			return fmt.Sprintf(tr("RETO pendiente: %s"), tr(retoBank[i].name))
		}
		return tr("RETO: en esta partida")
	case p.RetoIn <= 0:
		return tr("Próximo RETO en la siguiente partida")
	}
	return fmt.Sprintf(tr("Próximo RETO dentro de %d partidas"), p.RetoIn+1)
}

// retoToastLines: the two lines of the card (head, text) for bank index i.
func retoToastLines(i int, done bool) (string, string) {
	d := retoBank[i]
	if done {
		return tr("¡RETO CUMPLIDO!") + "  " + tr(d.name), fmt.Sprintf(tr("+%d puntos al terminar la fiesta"), d.pts)
	}
	return fmt.Sprintf(tr("RETO · %s"), tr(d.name)) + "  " + fmt.Sprintf(tr("+%d puntos al ganar"), d.pts), tr(d.desc)
}

const (
	retoToastPadL = 52.0 // text column (the flag sits in the circle on the left)
	retoToastPadR = 16.0
)

// retoToastW: the card is at least the medal pill and as wide as its longest line needs.
func (g *Game) retoToastW(tt trophyToast) float64 {
	a, b := retoToastLines(tt.reto-1, tt.retoDone)
	w := retoToastPadL + maxF(g.textW(a, 1), g.textW(b, 1)) + retoToastPadR
	return float64(int(maxF(medalToastW, w)+1) &^ 1) // even: centred on whole pixels
}

// drawRetoToast: the flag in its circle and the two lines of the card.
func (g *Game) drawRetoToast(dst *ebiten.Image, tt trophyToast, x, y, h float64) {
	cx, cy := x+26, y+h/2
	col := rgb(0xff9030)
	if tt.retoDone {
		col = rgb(0x60e090)
	}
	filledEllipse(dst, cx, cy, 17, 17, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 14, 14, rgb(0x3a3c4e))
	// the RETO flag at 2x2 pixels (drawChallengeFlag is 6x7)
	fx, fy := cx-6, cy-7
	fillRect(dst, fx, fy, 2, 14, rgb(0xd8d0f0))
	fillRect(dst, fx+2, fy, 10, 8, col)
	fillRect(dst, fx+2, fy+8, 8, 2, rgb(0x1a0c10))
	a, b := retoToastLines(tt.reto-1, tt.retoDone)
	g.drawText(dst, a, x+retoToastPadL, y+7, col, 1)
	g.drawText(dst, b, x+retoToastPadL, y+24, rgb(0xf4f6ff), 1)
}
