package game

// DEBUG of EL INFIERNO: the rows of the page "INFIERNO" (debugmode.go) and the flag -hell N.
// Nothing is saved (the DEBUG snapshot and the frozen progress take care of it).

// hellDebugRows: the rows of the page INFIERNO; the last name (the end of the throne) is the scene 11 of ESCENAS (hellDebugAct(4)).
const hellDebugRows = 4

var hellDebugNames = []string{"Ir al INFIERNO (empieza el nivel)", "Infierno: Satán se levanta", "Infierno: golpear a Satán (+1)", "Infierno: efecto esqueleto", "Infierno: ver el final del trono"}

// hellDbgPending: what to do to the party of hell once it has loaded (1 rise, 2 blow, 3 skeleton, 4 final animation).
var hellDbgPending int

// hellDbgFinaleAt: the time of the finale the action 5 freezes on (hell_finale.go).
var hellDbgFinaleAt float64

// hellForceListed: the hell row of the party list shows although the offer was not accepted (debug).
var hellForceListed bool

// hellDebugTwo: the DEBUG row "Ir al INFIERNO con 2 jugadores": hell with Satan and Satanasa; the switch goes back to 1 player at the menu.
func (g *Game) hellDebugTwo() {
	if !twoPlayerMode {
		twoPlayerMode, g.hellFromTwo = true, true
		refreshPlayerDevices()
	}
	g.hellDebugAct(0)
}

func (g *Game) hellDebugAct(i int) {
	g.debugBegin()
	hellDbgPending = i // 0 only goes there; 1.. act once there
	g.startHell()
}

// hellFlag: -hell N (frozen progress, like every capture flag).
func (g *Game) hellFlag(n int) {
	progressFrozen = true
	hellForceListed = true
	if n == 6 {
		g.mode = ModeLevelSelect
		g.menuSel = campaignShown() + 1 + boolI(g.jpListed()) // the hell row
		return
	}
	hellDbgPending = n - 1
	g.startHell()
}

// hellDebugTick: runs the pending debug action a moment after the party loaded.
func (g *Game) hellDebugTick() {
	h := g.hell
	if hellDbgPending <= 0 || h == nil || h.t < 0.3 {
		return
	}
	act := hellDbgPending
	hellDbgPending = 0
	switch act {
	case 1: // Satan rises: everybody dies
		g.hellKillAll()
	case 2: // a blow to Satan (he rises first if he sits)
		g.hellForceFight()
		g.hellHitSatan()
	case 3: // the skeleton effect
		g.hellForceFight()
		if h.hits == 0 {
			g.hellHitsPlayer()
		}
	case 5: // the comic finale frozen at hellDbgFinaleAt (a capture)
		g.hellForceFight()
		g.hellEndBegin()
		e := &h.end
		e.stage, e.t, e.hold = hesFinale, hellDbgFinaleAt, true
		if hellDbgFinaleAt >= 100 {
			e.stage, e.t, e.skins = hesCard, hellDbgFinaleAt-100, true
		}
		if hellDbgFinaleAt >= 200 { // the card of the code of DEBUG
			e.stage, e.t, e.skins = hesCode, hellDbgFinaleAt-200, false
		}
		if hellDbgFinaleAt >= 300 { // the card of the totals (records_credits.go)
			e.stage, e.t, e.skins = hesStats, hellDbgFinaleAt-300, false
		}
	case 4: // the final animation: Satan falls at once
		g.hellForceFight()
		h.hp = 1
		if h.b2 != nil { // two players: both fall at once
			h.b2.hp = 1
			g.hellAsBoss(1, g.hellHitSatan)
		}
		g.hellHitSatan()
	}
}

// hellKillAll: every guest dies (the way to make Satan stand up).
func (g *Game) hellKillAll() {
	for _, gu := range g.guests {
		if !gu.out() {
			g.killGuest(gu, true)
		}
	}
}

func (g *Game) hellForceFight() {
	h := g.hell
	if h.phase == hpSeated {
		g.hellKillAll()
	}
	if h.phase <= hpRise {
		h.phase, h.t, h.sb, h.sbT = hpFight, 0, sbChase, 0
		h.pos = hellLow(h.pos) // down from the throne, as after the rise
		if h.b2 != nil {
			h.b2.pos = hellLow(h.b2.pos)
		}
		if h.b2 != nil {
			h.b2.sb, h.b2.sbT = sbChase, 0
		}
	}
}
