package game

// ---------------------------------------------------------------------------
// MURREY AGAINST THE DJ BOSSES (boss_core.go). Against a boss Murrey does not come every 3rd death (taunt_murrey.go) but every 5th
// DEFEAT of the run: the same full-screen card (his skull, the big bubble: taunt_murrey.go draws it) with a taunt and a HINT about
// the moves of the boss: the hint of the attack that hurt the player last, or the general one. Phrases ES / EN, one or two
// players ({a|b}, {n} = the defeats: tauntResolve). They never repeat until all have come.
// ---------------------------------------------------------------------------

var bossTaunts = [][2]string{
	{"{Te|Os} ha ganado un DJ con gafas de neón.", "A DJ in neon glasses beat {you|you two}."},
	{"Qué bien {te|os} sienta el afro.", "That afro looks great on {you|you two}."},
	{"Van {n} derrotas y el DJ ni ha sudado.", "That is {n} defeats and the DJ has not even sweated."},
	{"Dicen que a la quinta va la vencida. Mentira.", "They say fifth time lucky. Not true."},
	{"{Pisas|Pisáis} la pista como un pato.", "{You step|You two step} on the floor like a duck."},
	{"El DJ no se enfada: sólo pincha.", "The DJ never gets angry: he just spins."},
	{"{Tu|Vuestro} pelo crece más que {tu|vuestra} puntería.", "Your hair grows faster than your aim."},
	{"Así el afro tapará la pantalla.", "At this rate the afro will cover the screen."},
}

// the label of the hint ("Pista:" / "Hint:")
var bossHintLabel = [2]string{"Pista:", "Hint:"}

// bossTauntText: the whole text of Murrey's card for this defeat (taunt + hint), in the language of the game.
func (g *Game) bossTauntText() string {
	r := &g.bossRun
	en := 0
	if uiLang == "en" {
		en = 1
	}
	taunt := bossTaunts[(r.murreys-1+len(bossTaunts))%len(bossTaunts)][en]
	hint := ""
	if d := bossDefByID(r.id); d != nil {
		hint = d.hint[en]
		if r.lastAtk >= 0 && r.lastAtk < int(baN) && d.hints[r.lastAtk][en] != "" {
			hint = d.hints[r.lastAtk][en]
		}
	}
	if d := bossDefByID(r.id); d != nil && d.twin && r.lastAtk >= int(baN) && r.lastAtk-int(baN) < len(twinHints) {
		hint = twinHints[r.lastAtk-int(baN)][en]
	}
	return tauntResolve(taunt+" "+bossHintLabel[en]+" "+hint, g.is2P(), r.defeats)
}

// bossTauntRetry: the defeat is retried: on every 5th defeat Murrey comes full screen first (true: it is on, then runs).
func (g *Game) bossTauntRetry(then func()) bool {
	r := &g.bossRun
	if !r.on || r.defeats == 0 || r.defeats%bossMurreyEvery != 0 || r.murreyAt == r.defeats {
		return false
	}
	r.murreyAt = r.defeats
	r.murreys++
	t := &g.taunt
	t.pending = false
	t.text = g.bossTauntText()
	t.active, t.t, t.then = true, 0, then
	t.dur = clampF(2.4+0.055*float64(len([]rune(t.text))), 5.0, 8.0)
	return true
}
