package game

// Seeing the end of EL INFIERNO again (ESCENAS / DEBUG): the real party of hell is started with its progress frozen and the
// animation of the throne is asked for at once (hellDbgPending, hell_debug.go); when it ends the player goes back to the screen
// the scene was opened from (finishHellToMenu -> leaveScene). If the party is left by any other way (the pause window) the
// progress is given back at once (hellReplayWatch, called every frame): a replay never leaves the save frozen and never
// unlocks anything.

type hellReplay struct {
	active     bool
	of         *hellState // the party of hell the replay runs in: another one (or none) means the replay is over
	prevFrozen bool
}

// startHellEndReplay: begin the replay of the final animation.
func (g *Game) startHellEndReplay() {
	g.hrep = hellReplay{active: true, prevFrozen: progressFrozen}
	progressFrozen = true
	hellDbgPending = 4 // the final animation: Satan falls at once (hell_debug.go)
	g.startHell()
	g.hrep.of = g.hell
}

// hellReplayOn: is the party of hell on screen a replay?
func (g *Game) hellReplayOn() bool { return g.hrep.active && g.hell != nil && g.hell == g.hrep.of }

// hellReplayRelease: the replay is over: the progress is no longer frozen by it.
func (g *Game) hellReplayRelease() {
	if g.hrep.active {
		progressFrozen = g.hrep.prevFrozen
		g.hrep = hellReplay{}
	}
}

// hellReplayWatch: every frame: a replay whose party is gone (left from the pause window) gives the progress back.
func (g *Game) hellReplayWatch() {
	if g.hrep.active && g.hrep.of != nil && g.hell != g.hrep.of {
		g.hellReplayRelease()
	}
}
