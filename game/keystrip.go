package game

import "flag"

// ---------------------------------------------------------------------------
// THE KEY STRIP OF THE START (v1.9.207). The line of keys at the foot of the screen during the first seconds of a party
// ("W/A/S/D mover · Espacio apuñalar · ..." with one player, draw.go drawHUD; the two lines in blue and red with two
// players, players.go drawControlsHelp) is for the newcomer: once the player has WON keyStripWins parties it is no
// longer shown. The keys stay in the help window ("?" / F1 / Select, help.go).
//
// The screens with controls of their own (the skateboard, the duel of the Battle Royal, the maze...) write them
// themselves and are not touched by this. Everything that kept room for the strip (the message bar, the streak
// counters, the revive notice) asks keyStripOn too, so nothing leaves a hole where the strip used to be.
// ---------------------------------------------------------------------------

// keyStripWins: parties won (stat "wins": any party finished, the same number as "Fiestas ganadas" of the records)
// after which the key strip of the start is not shown any more.
const keyStripWins = 3

// dbgWins: the debug flag -wins N (captures; the progress is frozen like with every flag): the game behaves as if the
// save had won N parties (the key strip of the start, the one-time tips). -1 = what the save says.
var dbgWins = flag.Int("wins", -1, "pretend the save has won N parties: key strip of the start and one-time tips (debug, progress frozen)")

// partiesWon: how many parties the save has won.
func (g *Game) partiesWon() int {
	if *dbgWins >= 0 {
		return *dbgWins
	}
	return g.progress.Stats["wins"]
}

// keyStripOn: the key strip of the start is still shown to this player.
func (g *Game) keyStripOn() bool { return g.partiesWon() < keyStripWins }
