package game

// clockTime: the party clock the player SEES and the one records read. While the party is on it is g.time; the
// instant the party ends (the player died or was caught, or the party was completed) it is frozen at g.endTime, set
// by lose()/completeLevel(): the seconds of the defeat/arrest/newspaper animation (g.time keeps running there only
// to time those animations) are never shown nor counted. In 2P it is frozen only when the game is over for both
// (lose() only runs then), so a hurt or cuffed player who can still be saved keeps the clock running.
func (g *Game) clockTime() float64 {
	switch g.mode {
	case ModeLose:
		return g.endTime
	case ModeLevelDone:
		if g.endTime > 0 {
			return g.endTime
		}
	}
	return g.time
}
