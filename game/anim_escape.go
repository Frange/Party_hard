package game

// ---------------------------------------------------------------------------
// ESC leaves EVERY animation at once (v1.9.1). ENTER = the next step (or skip the current one); ESC = out of the whole thing.
//
// What a real ending / letter / interlude gives (the "seen_*" marks, jp_unlocked, the skins of hell, HellUnlocked...) is granted
// when the animation STARTS or at its own milestones, never at its last frame; the exits below only take the shortest way to the
// next screen of the story and call the same finishing function a skip already used, so leaving early saves exactly the same.
// A replay (ESCENAS, DEBUG) goes back to where it came from and writes nothing (the progress is frozen by debugBegin).
// ---------------------------------------------------------------------------

// endLeaveGuard: seconds of the last card (Murrey and the FIN) during which a press does not leave yet: it is the guard against
// the accidental press of the one that skipped the stage before. Before v1.9.1 the card held the player 8 s / 20 s.
const endLeaveGuard = 0.4

// escapeEnding: ESC during the ending / letter / arrival. True when it was taken care of (the caller returns).
func (g *Game) escapeEnding(e *endState) bool {
	if e.stage == endFinal && e.t < endLeaveGuard {
		return true // too soon after the stage before: ignored, nothing else reacts to this press
	}
	if g.sceneReplay {
		g.leaveEnding()
		return true
	}
	switch {
	case e.stage == endInvite || (e.stage == endPrelude && e.x.pre.kind == preLetter):
		// the real story: the letter and the flight are skipped, but what they give is kept (island unlocked, both marks seen)
		g.unlockJP()
		g.markSeen("seen_invite")
		g.markSeen("seen_arrival")
		g.snd.StopScene()
		g.end = nil
		g.startLevel(specialJurassic)
	case e.stage == endArrival:
		g.finishArrival(e)
	default:
		g.leaveEnding()
	}
	return true
}

// escapeHellEnd: ESC during the final animation of hell. The skins are given first (the same call the animation makes at the
// end of the transformation), then it goes to the menu (or back to ESCENAS / DEBUG in a replay).
func (g *Game) escapeHellEnd() bool {
	h := g.hell
	if g.hellReplayOn() { // seen again from ESCENAS / DEBUG (at any moment of the fight): back to where it came from, nothing unlocked
		g.finishHellToMenu()
		return true
	}
	if h == nil || h.phase != hpEnd || h.end.done {
		return false
	}
	if h.end.stage < hesHold {
		g.hellEndUnlock()
	}
	if h.end.stage == hesCode { // he was showing the code: it counts as told
		g.hellCodeGiven()
	}
	h.end.done = true
	g.finishHellToMenu()
	return true
}
