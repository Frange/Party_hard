package game

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// DEBUG mode: the DEBUG row of the main menu is opened with the Konami code (debugprize.go) or with the flags -menudebug / -debugscreen. Everything here is temporary: the real progress is
// copied when the session starts, nothing is written to disk while it lasts,
// and "Salir del DEBUG" puts the real progress back.
// ---------------------------------------------------------------------------

type debugState struct {
	immune, killCops, powers bool
	levels, shop             bool
	trophyMode               int // 0 as they are, 1 all won, 2 none
	bonus                    int // points added to the wallet (temporary)
	speed, noPolice, fastEv  bool
	guestMin, guestMax       int  // fewest / most guests (0 = what is saved)
	album                    int  // 0 as saved, 1 all seen, 2 all eliminated, 3 all won, 4 none (debugApply)
	dailyFree                bool // RETO DE HOY always open (daily.go dailyState); nothing is saved
	tier                     int  // menu colour state shown: 0 as the save says, 1..4 = normal, bronze, silver, gold (menutier.go)
	copMemory                bool // police with memory: a scared witness tells on you when he meets an officer (copmemory.go)
	party                    int  // the row "Jugar una fiesta": index in debugParties()
	hell                     int  // the row "Infierno completado": session value of Progress.HellUnlocked / HellDone (0 as saved, 1 no, 2 yes)
	page                     int  // the page of the DEBUG screen on show (dbgPg...)
	miss                     int  // the row "Faltan por conseguir": index in debugMissNames
	event                    int  // the row "Suceso forzado": index in debugEventList() (0 = none)
	skateAlways              bool // every player starts the party riding a skateboard (skate_core.go)
	goreMsg                  bool // EXPERIMENTAL: the message every 10 kills (gorefx.go); off by default
}

var debugSnap *Progress

// debugPrevFrozen: progressFrozen as it was when the DEBUG menu mode began (restored by debugEnd).
var debugPrevFrozen bool

// debugPrevGroups: dbgPoliceGroups (the -unlocked flag) as it was when the session began (restored by debugEnd).
var debugPrevGroups int

func (g *Game) debugBegin() {
	if debugSnap == nil {
		c := cloneProgress(g.progress)
		debugSnap = &c
		debugPrevFrozen = progressFrozen
		debugPrevGroups = dbgPoliceGroups
		progressFrozen = true
	}
}

// debugApply rebuilds the in-memory progress from the real one plus the active switches.
func (g *Game) debugApply() {
	g.debugBegin()
	p := cloneProgress(*debugSnap)
	p.MenuTier = 0 // the DEBUG switches show the tier they give, not the one kept by the real save (medals.go)
	d := g.dbg
	own := map[string]bool{}
	for _, id := range p.Owned {
		own[id] = true
	}
	add := func(id string) {
		if !own[id] {
			own[id] = true
			p.Owned = append(p.Owned, id)
		}
	}
	if d.levels {
		p.Unlocked = campaignN
	}
	if d.shop {
		for _, list := range shopCatalog {
			for _, it := range list {
				add(it.id)
			}
		}
	}
	switch d.trophyMode {
	case 1:
		for _, t := range trophyList {
			p.Trophies[t.id] = true
			add(t.reward.id)
		}
		for _, r := range legendExtras() {
			add(r.id)
		}
	case 2:
		p.Trophies = map[string]bool{}
		drop := map[string]bool{}
		for _, t := range trophyList {
			drop[t.reward.id] = true
		}
		for _, r := range legendExtras() {
			drop[r.id] = true
		}
		var keep []string
		for _, id := range p.Owned {
			if !drop[id] {
				keep = append(keep, id)
			}
		}
		p.Owned = keep
	}
	debugAlbum(&p, d.album)
	if d.hell > 0 {
		p.HellUnlocked = d.hell == 2
		p.HellDone = d.hell == 2                 // the party selector lists the hell only once it was won (hell_draw.go)
		p.HellSatan = p.HellSatan || d.hell == 2 // unlocked in the session: the two skins of hell are in the wardrobe too (hell_satan_skin.go)
	}
	p.Wallet += d.bonus
	if d.guestMin > 0 {
		p.GuestMin = d.guestMin
	}
	if d.guestMax > 0 {
		p.GuestMax = d.guestMax
	}
	g.progress = p
	g.syncShop()
	g.applyShop()
	fastEv = d.fastEv
}

// debugAlbumNames: the states of the row "Álbum" (OBJETIVOS: PERSONAJES, VIPS, ASESINOS, POLICÍAS).
var debugAlbumNames = []string{"como está", "todo visto", "todo eliminado", "todo conseguido", "nada"}

// debugAlbum rewrites the cards of a COPY of the progress (never the real one): 1 seen, 2 eliminated once,
// 3 won (characters at charKillsNeed kills, VIPs killed, killers and cops beaten), 4 nothing.
func debugAlbum(p *Progress, mode int) {
	if mode == 0 {
		return
	}
	p.Album = map[string]int{}
	p.CharKills = map[string]int{}
	if mode == 4 {
		return
	}
	for _, c := range albumCards() {
		switch mode {
		case 1:
			p.Album[c.key] = albumSeen
		case 2:
			p.Album[c.key] = albumSeen | albumElim
			if c.kind() == cardChar {
				p.CharKills[c.key] = 1
			} else {
				p.Album[c.key] = albumSeen // only the characters have an ELIMINADO step
			}
		case 3:
			p.Album[c.key] = albumSeen | albumElim | albumKilled
			if c.kind() == cardVIP {
				p.Album[c.key] |= albumHelped
			}
			if c.kind() == cardChar {
				p.CharKills[c.key] = charKillsNeed
			}
			if c.kind() == cardCop && c.roleKind > unitPolice { // a police card needs its type open (goalcops.go)
				p.Owned = append(p.Owned, fmt.Sprintf("police:%d", c.roleKind))
			}
		}
	}
}

// debugEnd puts the real progress back and closes the session.
func (g *Game) debugEnd() {
	if debugSnap != nil {
		g.progress = *debugSnap
		debugSnap = nil
	}
	progressFrozen = debugPrevFrozen
	debugPrevFrozen = false
	dbgPoliceGroups = debugPrevGroups
	dbgPartyEvent, g.forceEv = "", 0 // the event forced by the row "Suceso forzado"
	g.dbg = debugState{}
	g.murray.iconForce = false // the icon of Murrey forced by the row of the page MENÚ (menu_murray_debug.go)
	g.debugMenu = false
	g.powerImmune = false
	fastEv = false
	g.syncShop()
	g.applyShop()
}

// debugExit: the row "Salir del DEBUG": back to a normal game. On top of debugEnd (the real progress is back) the DEBUG
// row leaves the main menu and the pause (the secret code, or the Murrey card, opens it again; a debug.flag file stays
// silenced until then) and the switches that live outside the session are off. Nothing of the save is touched. A program
// started with a debug flag keeps its progress frozen, as before: nothing is ever written in such a run.
func (g *Game) debugExit() {
	frozen, had := progressFrozen, debugSnap != nil
	g.debugEnd()
	if !had { // no session was begun: the freeze of a command line flag stays
		progressFrozen = frozen
	}
	g.konamiOn, g.konami, g.debugOff = false, 0, true
	ateamForce.car, ateamForce.van, ateamForce.pass = false, false, false
	hellV2, hellV2Force, dbgFest = false, 0, 0
	g.god, g.bossBack = false, false
	pauseDbgSnap, pauseDbgOwn, g.pauseDbgGodSet = nil, false, false
	g.dbgSel, g.mainSel = 0, 0
	g.mode = ModeMenu
}

// ---- the main menu rows, with the hidden one on top when it is unlocked ----------

func (g *Game) menuList() []int {
	l := []int{menuContinue, menuNewGame, menuPlayers, menuShop, menuTrophies, menuScenes, menuSettings, menuCredits, menuQuit}
	if !g.hasSave() {
		l = l[1:] // the first time: there is nothing to continue
	}
	if g.debugAvail() { // the Konami code, a flag or debug.flag (debugprize.go)
		l = append([]int{menuDebug}, l...)
	}
	return l
}

func menuLabel(id int) string {
	switch id {
	case menuDebug:
		return "DEBUG"
	case menuContinue:
		return "CONTINUAR"
	case menuNewGame:
		return "NUEVO JUEGO"
	case menuPlayers:
		return "JUGADORES"
	case menuShop:
		return "TIENDA"
	case menuTrophies:
		return "OBJETIVOS"
	case menuScenes:
		return "ESCENAS"
	case menuSettings:
		return "AJUSTES"
	case menuCredits:
		return "CRÉDITOS"
	}
	return "SALIR"
}

func menuRowY(i, n int) float64 {
	if n > 9 { // DEBUG with the save: ten rows, the last one must stay above the footer texts (y=474)
		return 150 + float64(i)*31
	}
	if n > 7 {
		return 146 + float64(i)*36
	}
	return 178 + float64(i)*40
}

// ---- the DEBUG screen ---------------------------------------------------------------

type debugRow struct {
	label string
	val   func() string
	act   func()
	page  int // the page it is on (dbgPg...); dbgPgFoot = every page
}

// debugSteps: rows with ◄ ► values (label -> step), filled by debugRows. Left / right change the value of these rows;
// Enter and click run act.
var debugSteps = map[string]func(dir int){}

func stepRow(label string, val func() string, act func(), step func(int)) debugRow {
	debugSteps[label] = step
	return debugRow{label, val, act, 0}
}

// debugTierName: the value of the row "Estado del menú": 0 = what the save says, 1..4 = the mode names of the menu
// (menutier.go, the same words as under the trophy case, in ES and EN).
func debugTierName(t int) string {
	if t <= 0 {
		return "como está"
	}
	return menuModeName(t - 1)
}

func onOff(b bool) string {
	if b {
		return "SÍ"
	}
	return "NO"
}

// The pages of the DEBUG screen (v1.9.0): the rows are grouped so that every group fits with room and a new one is easy to
// find. Up / down go through the rows of the page and, at the ends, to the next / previous page; Tab, PageUp / PageDown
// and a click on a tab change the page too. The footer rows (leave) are on every page.
const (
	dbgPgRules = iota
	dbgPgProg
	dbgPgParty
	dbgPgMenu
	dbgPgHell
	dbgPgAnim  // ESCENAS: every animation of the game ONCE, numbered like the ESCENAS list of the main menu (debug_anims.go)
	dbgPgBoss  // JEFES: the fight of every boss at once, from a list (boss_debug.go)
	dbgPgTitle // TÍTULOS: the 15 opening titles, to see each one (title_debug.go)
	dbgPages
	dbgPgFoot = -1
)

var debugPageNames = []string{"REGLAS", "PROGRESO", "FIESTAS", "MENÚ", "INFIERNO", "ESCENAS", "JEFES", "TÍTULOS"}

// debugMissNames: the kinds of the row "Faltan por conseguir" (the goal albums, goalstats.go careerGot).
var debugMissNames = []string{"personajes", "VIPs", "asesinos", "policías"}
var debugMissKinds = []int{cardChar, cardVIP, cardKiller, cardCop}

func (g *Game) debugRows() []debugRow {
	flip := func(p *bool) func() {
		return func() {
			*p = !*p
			g.debugApply()
		}
	}
	d := &g.dbg
	guestStep := g.guestStep
	R := func(page int, label string, val func() string, act func()) debugRow {
		return debugRow{label, val, act, page}
	}
	S := func(page int, label string, val func() string, act func(), step func(int)) debugRow {
		r := stepRow(label, val, act, step)
		r.page = page
		return r
	}
	noVal := func() string { return "" }
	rows := []debugRow{
		// ---- REGLAS: how the player and the police behave ----
		R(dbgPgRules, "Inmunidad (nada te mata)", func() string { return onOff(d.immune) }, flip(&d.immune)),
		R(dbgPgRules, "Matar policías con la puñalada", func() string { return onOff(d.killCops) }, flip(&d.killCops)),
		R(dbgPgRules, "Poderes de los botones (sucesos, famosos, asesino)", func() string { return onOff(d.powers) }, flip(&d.powers)),
		R(dbgPgRules, "Velocidad x2", func() string { return onOff(d.speed) }, flip(&d.speed)),
		R(dbgPgRules, "Nadie llama a la policía", func() string { return onOff(d.noPolice) }, flip(&d.noPolice)),
		R(dbgPgRules, "Sucesos y llegadas muy rápidos", func() string { return onOff(d.fastEv) }, flip(&d.fastEv)),
		R(dbgPgRules, "Policía con memoria (el testigo asustado delata)", func() string { return onOff(d.copMemory) }, flip(&d.copMemory)),
		R(dbgPgRules, "Ir siempre en patinete", func() string { return onOff(d.skateAlways) }, flip(&d.skateAlways)),
		R(dbgPgRules, "Mensaje cada 10 bajas (experimento)", func() string { return onOff(d.goreMsg) }, flip(&d.goreMsg)),
		S(dbgPgRules, "Grupos de policía desbloqueados", func() string {
			if dbgPoliceGroups == 0 {
				return "◄ " + tr("como están") + " ►"
			}
			return fmt.Sprintf("◄ %d ►", dbgPoliceGroups)
		}, func() {}, func(dir int) { // the same variable as the flag -unlocked N (police_groups.go); never the real save
			g.debugBegin()
			dbgPoliceGroups = clampI(dbgPoliceGroups+dir, 0, len(groupStat))
		}),
		S(dbgPgParty, "Festividad (próxima partida)", func() string { return "◄ " + tr(festDbgName()) + " ►" }, func() {}, func(dir int) {
			g.debugBegin() // festival.go: 0 = random (normal), 1 = never, 2.. = that festival on every party that can have one
			dbgFest = clampI(dbgFest+dir, 0, len(festDefs)+1)
		}),

		// ---- PROGRESO: what is unlocked (a copy of the save, never written) ----
		R(dbgPgProg, "Todas las fiestas desbloqueadas", func() string { return onOff(d.levels) }, flip(&d.levels)),
		R(dbgPgProg, "Toda la tienda desbloqueada", func() string { return onOff(d.shop) }, flip(&d.shop)),
		R(dbgPgProg, "Trofeos", func() string { return []string{"como están", "TODOS ganados", "NINGUNO"}[d.trophyMode] }, func() { d.trophyMode = (d.trophyMode + 1) % 3; g.debugApply() }),
		S(dbgPgProg, "Puntos de la cartera (◄ ► ±10k, Enter +100k)", func() string { return fmt.Sprintf("+%d", d.bonus) }, func() { d.bonus += 100000; g.debugApply() }, func(dir int) {
			d.bonus = maxI(0, d.bonus+dir*10000)
			g.debugApply()
		}),
		S(dbgPgProg, "Álbum de OBJETIVOS (personajes, VIPs, asesinos, policías)", func() string { return "◄ " + tr(debugAlbumNames[d.album]) + " ►" }, func() {}, func(dir int) {
			d.album = (d.album + dir + len(debugAlbumNames)) % len(debugAlbumNames)
			g.debugApply()
		}),
		S(dbgPgProg, "Faltan por conseguir (◄ ► tipo)", func() string {
			got, all := g.careerGot(debugMissKinds[d.miss])
			return fmt.Sprintf("◄ %s: %d / %d ►", tr(debugMissNames[d.miss]), all-got, all)
		}, func() {}, func(dir int) {
			d.miss = (d.miss + dir + len(debugMissNames)) % len(debugMissNames)
		}),
		R(dbgPgProg, "Reto de hoy siempre libre (no gasta el intento)", func() string { return onOff(d.dailyFree) }, flip(&d.dailyFree)),

		// ---- FIESTAS: play and watch ----
		S(dbgPgParty, "Jugar una fiesta (◄ ► elige, Enter empieza)", func() string {
			l := debugParties()
			return fmt.Sprintf("◄ %d/%d %s ►", d.party+1, len(l), tr(debugPartyTitle(l[d.party])))
		}, func() { g.debugPlayParty() }, func(dir int) {
			n := len(debugParties())
			d.party = (d.party + dir + n) % n
		}),
		S(dbgPgParty, "Suceso forzado al empezar la fiesta", func() string {
			return "◄ " + tr(debugEventList()[d.event]) + " ►"
		}, func() {}, func(dir int) {
			n := len(debugEventList())
			d.event = (d.event + dir + n) % n
		}),
		R(dbgPgParty, "Invitados mínimo", func() string { return fmt.Sprintf("◄ %d ►", g.maxStart()) }, func() { guestStep(false)(1) }),
		R(dbgPgParty, "Invitados máximo", func() string { return fmt.Sprintf("◄ %d ►", g.guestMax()) }, func() { guestStep(true)(1) }),
		R(dbgPgParty, "Coche negro: Michael Night llega en él", func() string { return onOff(ateamForce.car) }, func() { ateamForce.car = !ateamForce.car }), // ateam.go
		R(dbgPgParty, "Furgoneta negra: llega el equipo", func() string { return onOff(ateamForce.van) }, func() { ateamForce.van = !ateamForce.van }),       // ateam.go
		R(dbgPgParty, "Furgoneta negra: pasa por la calle", func() string { return onOff(ateamForce.pass) }, func() { ateamForce.pass = !ateamForce.pass }),  // ateam.go
		R(dbgPgParty, stealthMenuLabel, noVal, func() { g.debugBegin(); g.startStealth(0) }),
		R(dbgPgParty, stealth2pMenuLabel, noVal, func() { g.debugBegin(); g.startStealth2P(0) }),

		// ---- MENÚ: the main menu states (the animations of the menu, Murrey and the blood are in ESCENAS) ----
		S(dbgPgMenu, "Estado del menú (◄ ► elige, Enter lo ve)", func() string { return "◄ " + tr(debugTierName(d.tier)) + " ►" }, func() { g.debugShowMenu() }, func(dir int) {
			d.tier = (d.tier + dir + 5) % 5
		}),
		R(dbgPgMenu, "Murrey: propuesta del 110 % o código (ver)", noVal, func() { g.debugPrizePopup() }),
		R(dbgPgMenu, "Aviso 100 % en la partida (ver)", noVal, func() { g.debugDone100Toast() }),
		R(dbgPgMenu, "Icono de Murrey en el menú (ver)", noVal, func() { g.debugMurreyIcon() }),

		// ---- INFIERNO: the secret party (hell_debug.go) ----
		R(dbgPgHell, "Infierno completado: sale en el selector", func() string { return onOff(g.progress.HellDone) }, func() { g.debugHellSwitch() }),
		R(dbgPgHell, "Ir al INFIERNO con 2 jugadores (Satán y Satanasa)", noVal, func() { g.hellDebugTwo() }),
		R(dbgPgHell, "Satán mejorado (prueba)", func() string { return onOff(hellV2) }, func() { hellV2 = !hellV2 }), // hell_v2.go
	}
	for i, name := range hellDebugNames[:hellDebugRows] { // the end of the throne is the scene 11 of ESCENAS, not a row here too
		i := i
		rows = append(rows, R(dbgPgHell, name, noVal, func() { g.hellDebugAct(i) }))
	}
	rows = append(rows, g.debugAnimRows()...)  // ESCENAS: every animation once, numbered (debug_anims.go)
	rows = append(rows, g.titleDebugRows()...) // TÍTULOS: the 15 opening titles (title_debug.go)
	rows = append(rows, g.bossDebugRows()...)  // JEFES: Barcelona's DJ, Satan, the improved Satan (boss_debug.go)
	return append(rows,
		R(dbgPgFoot, "Salir del DEBUG (recupera tu partida real)", noVal, func() { g.debugExit() }),
		R(dbgPgFoot, "Volver al menú", noVal, func() { g.mode = ModeMenu }),
	)
}

// debugVisible: the rows of the page on show, then the footer rows.
func (g *Game) debugVisible() []debugRow {
	var out []debugRow
	for _, pass := range []bool{false, true} {
		for _, r := range g.debugRows() {
			if (r.page == dbgPgFoot) == pass && (pass || r.page == g.dbg.page) {
				out = append(out, r)
			}
		}
	}
	return out
}

// debugPageRows: how many rows the page has (the footer not counted).
func debugPageRows(rows []debugRow, page int) int {
	n := 0
	for _, r := range rows {
		if r.page == page {
			n++
		}
	}
	return n
}

// debugRowYs: the y of row i of the visible list (np rows of the page, then the footer).
func debugRowYs(i, np int) float64 {
	if i < np {
		return debugRow0 + float64(i)*debugPitch(np)
	}
	return debugFoot0 + float64(i-np)*debugRowH
}

func (g *Game) debugSetPage(p int) {
	g.dbg.page = (p + dbgPages) % dbgPages
}

// guestStep: the number of guests of a party (45 to 60 by default) is only changed from here, in
// steps of 5 between 10 and 100, and the minimum never goes above the maximum.
func (g *Game) guestStep(max bool) func(int) {
	return func(dir int) {
		d := &g.dbg
		if max {
			d.guestMax = clampI(g.guestMax()+dir*5, g.maxStart(), 100)
			d.guestMin = g.maxStart()
		} else {
			d.guestMin = clampI(g.maxStart()+dir*5, 10, 100)
			d.guestMax = maxI(g.guestMax(), d.guestMin)
		}
		g.debugApply()
	}
}

const (
	debugTabY        = 92.0  // the tabs of the pages: 13 px under the subtitle (y=70, 9 px high)
	debugTabH        = 18.0  // ends at 110
	debugRow0        = 125.0 // the first row: its highlight starts 14 px under the tabs
	debugRowH        = 24.0
	debugRowHCompact = 19.0                                   // ESCENAS (14 rows) is tighter: its last row still ends above the rule of the footer
	debugMaxCompact  = 14                                     // the most rows the compact page may have (TestDebugRowsFit)
	debugMaxRows     = 11                                     // the most rows a page may have (TestDebugRowsFit)
	debugFoot0       = debugRow0 + (debugMaxRows+1)*debugRowH // the footer rows: after the longest page and a blank row
)

// debugRowHeight: the height of the highlight of row i of the visible list.
func debugRowHeight(i, np int) float64 {
	if i < np {
		return debugPitch(np)
	}
	return debugRowH
}

// debugPitch: the distance between the rows of a page of np rows: the usual one, or a tighter one for the long ESCENAS page.
func debugPitch(np int) float64 {
	if np > debugMaxRows {
		return debugRowHCompact
	}
	return debugRowH
}

// debugTabRect: the tab i of the pages (x, width) over the frame.
func debugTabRect(i int) (x, w float64) {
	w = 612.0 / dbgPages // 24 px each side for the L1 / R1 chips
	return 174 + float64(i)*w, w - 4
}

func (g *Game) updateDebug() {
	d := &g.dbg
	d.page = clampI(d.page, 0, dbgPages-1)
	if x, y := mouseCursorFn(); ebitenClick() && float64(y) >= debugTabY-2 && float64(y) < debugTabY+debugTabH+2 {
		for i := 0; i < dbgPages; i++ {
			if tx, tw := debugTabRect(i); float64(x) >= tx && float64(x) <= tx+tw {
				g.debugSetPage(i)
				g.dbgSel = 0
			}
		}
	}
	step := tabStep(true) // L1 / R1, Q / E, Tab (tabkeys.go)
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		step = 1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		step = -1
	}
	if step != 0 {
		g.debugSetPage(d.page + step)
		g.dbgSel = 0
	}
	rows := g.debugVisible()
	np := debugPageRows(g.debugRows(), d.page)
	n := len(rows)
	g.dbgSel = clampI(g.dbgSel, 0, n-1)
	click := g.mouseMenu(func(mx, my float64) int {
		for i := 0; i < n; i++ {
			if y := debugRowYs(i, np); mx >= 150 && mx <= 810 && my >= y-4 && my < y+debugRowHeight(i, np)-4 {
				return i
			}
		}
		return -1
	}, &g.dbgSel)
	switch {
	case actDown.just(): // the arrows stay in the page
		g.dbgSel = (g.dbgSel + 1) % n
	case actUp.just():
		g.dbgSel = (g.dbgSel + n - 1) % n
	}
	rows = g.debugVisible()
	g.dbgSel = clampI(g.dbgSel, 0, len(rows)-1)
	if st := debugSteps[rows[g.dbgSel].label]; st != nil {
		dir := 0
		switch {
		case actLeft.just():
			dir = -1
		case actRight.just():
			dir = 1
		}
		if dir != 0 {
			st(dir)
		}
		if actConfirm.just() || click {
			rows[g.dbgSel].act()
		}
	} else if lb := rows[g.dbgSel].label; lb == "Invitados mínimo" || lb == "Invitados máximo" {
		// numbers: left and right go down and up, Enter and click go up
		dir := 0
		switch {
		case actLeft.just():
			dir = -1
		case actRight.just() || actConfirm.just() || click:
			dir = 1
		}
		if dir != 0 {
			g.guestStep(lb == "Invitados máximo")(dir)
		}
	} else if actConfirm.just() || actLeft.just() || actRight.just() || click {
		rows[g.dbgSel].act()
	}
	if actBack.just() {
		g.mode = ModeMenu
	}
}

func (g *Game) drawDebug(dst *ebiten.Image) {
	g.drawBedroom(dst)
	fillRect(dst, 0, 0, screenW, screenH, rgba(0x000000, 190))
	fillRect(dst, 132, 28, 696, 504, rgb(0x0a0c14)) // 12 px from the ATRÁS button
	fillRect(dst, 132, 28, 696, 2, rgb(0xffa030))
	fillRect(dst, 132, 530, 696, 2, rgb(0xffa030))
	g.drawTextC(dst, "MODO DEBUG", 480, 36, rgb(0xffa030), 2.2)
	g.drawTextC(dst, "Todo es temporal: no se guarda nada y tu partida real no cambia.", 480, 70, rgb(0xb8b0d0), 1.1)
	page := clampI(g.dbg.page, 0, dbgPages-1)
	for i, nm := range debugPageNames {
		x, w := debugTabRect(i)
		bg, fg := rgb(0x161a2a), rgb(0x8a86a0)
		if i == page {
			bg, fg = rgb(0x6a4ab0), rgb(0xffffff)
		}
		fillRect(dst, x, debugTabY, w, debugTabH, bg)
		if i == page {
			fillRect(dst, x, debugTabY+debugTabH-2, w, 2, rgb(0xffa030))
		}
		g.drawTextC(dst, nm, x+w/2, debugTabY+3, fg, 1.1)
	}
	prevL, nextL := tabLabels()
	g.drawTabChip(dst, prevL, 142, debugTabY+1)
	g.drawTabChip(dst, nextL, 794, debugTabY+1)
	rows := g.debugVisible()
	np := debugPageRows(g.debugRows(), page)
	fillRect(dst, 150, debugFoot0-10, 660, 1, rgba(0xffa030, 120)) // the rule above the footer rows
	for i, r := range rows {
		y := debugRowYs(i, np)
		col := rgb(0x3fb59a)
		if i == g.dbgSel {
			col = rgb(0xff6a8a)
			fillRect(dst, 140, y-3, 680, debugRowHeight(i, np)-2, rgba(0x6a4ab0, 70))
		}
		g.drawText(dst, r.label, 156, y, col, 1.3)
		if v := r.val(); v != "" {
			vc := rgb(0x8a86a0)
			if v == "SÍ" || v[0] == '+' || v == "TODOS ganados" {
				vc = rgb(0x60e090)
			} else if v == "NINGUNO" {
				vc = rgb(0xff8070)
			}
			vx := 700.0
			if w := g.textW(v, 1.3); vx+w > 814 { // a long value (a party title) takes room from the empty end of its row
				vx = math.Round(814 - w)
			}
			g.drawText(dst, v, vx, y, vc, 1.3)
		}
	}
	if debugSnap != nil {
		g.drawTextC(dst, "SESIÓN DEBUG ACTIVA · nada se guarda hasta que salgas", 480, 498, color.RGBA{255, 160, 48, 255}, 1.1)
	}
}

// debugParties: the parties the row "Jugar una fiesta" offers: the list in its order (retired ones left out) and the
// secret island at the end. Values are the level index of startLevel.
func debugParties() []int {
	l := append([]int(nil), campaignSlots()...)
	return append(l, specialJurassic)
}

func debugPartyTitle(idx int) string {
	if idx == specialJurassic {
		return "ISLA NUBLADA"
	}
	if idx >= 0 && idx < len(levelDefs) && levelDefs[idx] != nil {
		return levelDefs[idx].Title
	}
	return "?"
}

// debugEvtNames: the classic set pieces by their event constant (events.go); a new constant needs a name here
// (TestDebugEventListCoversAll).
var debugEvtNames = []string{"plane", "ufo", "superman", "satan", "god", "zombie", "santa", "cow", "meteor", "stars", "bat",
	"rocket", "fireworks", "balloon", "birds", "ghost", "rex", "scooters", "skate", "prank", "f1", "stampede", "parachute",
	"sport", "theme"}

// debugEventList: "ninguno", then the classic events ("ev:ufo": forceEv, like -event N) and then every party event of the
// registry (partyevents.go: dbgPartyEvent, like -pevent id). Entry i >= 1 of the classics is forceEv = i.
func debugEventList() []string {
	l := []string{"ninguno"}
	for _, n := range debugEvtNames {
		l = append(l, "ev:"+n)
	}
	for _, e := range partyEvents() {
		l = append(l, e.ID)
	}
	return l
}

// debugPlayParty: start the chosen party with the chosen event forced (progress frozen until "Salir del DEBUG").
func (g *Game) debugPlayParty() {
	g.debugBegin()
	d := &g.dbg
	dbgPartyEvent, g.forceEv = "", 0
	switch sel := d.event; {
	case sel <= 0:
	case sel <= len(debugEvtNames):
		g.forceEv = sel
	default:
		dbgPartyEvent = debugEventList()[sel]
	}
	l := debugParties()
	g.startLevel(l[clampI(d.party, 0, len(l)-1)])
}
