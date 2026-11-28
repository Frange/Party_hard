package game

// hellCodeEnter: the tests that play the whole end of hell press ENTER in the card of the code (it waits for the player).
func hellCodeEnter(g *Game) {
	if g.hell != nil && g.hell.phase == hpEnd && (g.hell.end.stage == hesCode || g.hell.end.stage == hesStats) {
		navFake = map[Action]bool{actConfirm: true}
		return
	}
	navFake = nil
}
