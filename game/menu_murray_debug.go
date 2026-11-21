package game

// DEBUG and capture helpers of Murray's offer and the blood transition (menu_murray.go, menu_blood.go). Nothing is saved.

// The DEBUG rows of the page "MENÚ" and of "INFIERNO" (debugmode.go). Nothing is saved: the session works on a copy
// of the progress and the real one comes back with "Salir del DEBUG".

// debugShowMenu: Enter on "Estado del menú": the main menu in the chosen mode (the row's ◄ ► sets g.dbg.tier).
func (g *Game) debugShowMenu() {
	g.debugBegin()
	g.mode = ModeMenu
}

// debugGoldMenu: the gold menu of this session (the offer and the blood live there).
func (g *Game) debugGoldMenu() {
	g.debugBegin()
	g.dbg.tier = tierGold + 1 // always the gold menu, whatever the row "Estado del menú" said
	g.mode = ModeMenu
}

// debugMurreyOffer: only the QUESTION of the last party (the page of the buttons) forced on the gold menu (ATRÁS or ESC leave it;
// accepting only shows the blood).
func (g *Game) debugMurreyOffer() {
	g.debugGoldMenu()
	g.startMurray(true, false)
	g.murray.page = g.murrayAskPage() // the question is the last bubble
	g.murray.t = 0
}

// debugBloodFx: the blood transition, in a loop (ATRÁS leaves it).
func (g *Game) debugBloodFx() {
	g.debugGoldMenu()
	g.startBlood(true)
}

// debugHellSwitch: Progress.HellDone (and HellUnlocked) of this session (debugState.hell); the party selector lists the hell row
// only with it.
func (g *Game) debugHellSwitch() {
	g.debugBegin()
	if g.progress.HellDone {
		g.dbg.hell = 1
	} else {
		g.dbg.hell = 2
	}
	g.debugApply()
}

// debugAllTrophiesFx: the celebration of the last trophy (alltrophiesfx.go), over the DEBUG screen. It takes no input.
func (g *Game) debugAllTrophiesFx() {
	g.debugBegin()
	g.allFx.start()
}

// debugPrizePopup: Murrey's whole first talk (the proposal of the 110 %; after the hell, his comments and the secret code) on the gold menu of
// this session; closing it comes back to the DEBUG screen. Nothing is saved.
func (g *Game) debugPrizePopup() {
	g.debugGoldMenu()
	g.startMurray(true, true)
}

// debugDone100Toast: a party starts (the one of the row "Jugar una fiesta") and the notification of the 100 % joins its queue of
// pop-ups, as when the player completes the game inside a party. Nothing is saved.
func (g *Game) debugDone100Toast() {
	g.debugPlayParty()
	g.queueDone100Toast()
}

// debugMurreyIcon: the gold menu with Murrey's icon forced on (it shows without the saved state); select it to hear him again.
func (g *Game) debugMurreyIcon() {
	g.debugGoldMenu()
	g.murray.iconForce = true
}

// applyMurrayFlags: -murrayshot (the offer with the buttons showing) and -bloodshot P (the blood frozen at P %), both on the
// gold menu, in memory only.
func (g *Game) applyMurrayFlags(offer bool, bloodPct int) {
	if !offer && bloodPct < 0 {
		return
	}
	g.dbg.tier = tierGold + 1
	progressFrozen = true
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats["played"] = maxI(g.progress.Stats["played"], 1)
	if offer {
		g.startMurray(true, false)
		g.murray.page, g.murray.t = g.murrayAskPage(), 60 // the question, everything typed: the buttons show
	}
	if bloodPct >= 0 {
		g.blood = bloodFx{on: true, demo: true, frozen: true, t: float64(clampI(bloodPct, 0, 100)) / 100 * bloodDur}
	}
}
