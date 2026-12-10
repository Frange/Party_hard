package game

// ---------------------------------------------------------------------------
// MURREY AGAINST THE DJ BOSSES (boss_core.go). Against a boss Murrey does not come every 3rd death (taunt_murrey.go) but every 5th
// DEFEAT of the run: the same full-screen card (his skull, the big bubble: taunt_murrey.go draws it) with a taunt and a HINT about
// the moves of the boss: the hint of the attack that hurt the player last, or the general one. Phrases ES / EN, one or two
// players ({a|b}, {n} = the defeats: tauntResolve). They never repeat until all have come.
// ---------------------------------------------------------------------------

var bossTaunts = [][2]string{
	{}, // the first card names the boss who won (bossFirstTaunt)
	{"Qué bien {te|os} sienta perder.", "Losing suits {you|you two} well."},
	{"Van {n} derrotas y el DJ ni ha sudado.", "That is {n} defeats and the DJ has not even sweated."},
	{"Dicen que a la quinta va la vencida. Mentira.", "They say fifth time lucky. Not true."},
	{"{Pisas|Pisáis} la pista como un pato.", "{You step|You two step} on the floor like a duck."},
	{"El DJ no se enfada: sólo pincha.", "The DJ never gets angry: he just spins."},
	{"{Tu|Vuestra} puntería mejora más despacio que el DJ.", "Your aim improves slower than the DJ does."},
	{"A este paso el DJ se jubila antes de caer.", "At this rate the DJ retires before he falls."},
}

// bossFirstTaunt: the first card of each boss (bossDef.id).
var bossFirstTaunt = map[string][2]string{
	bossBcnID:   {"{Te|Os} ha ganado DJ TRENCADÍS a golpe de azulejo.", "DJ TRENCADÍS beat {you|you two} tile by tile."},
	bossSkiID:   {"{Te|Os} han ganado VENTISCA y CELLISCA, el dúo bajo cero.", "VENTISCA and CELLISCA, the sub-zero duo, beat {you|you two}."},
	bossTrainID: {"{Te|Os} ha arrollado DJ EXPRESO, y encima puntual.", "DJ EXPRESO ran {you|you two} over, and right on time."},
	bossSpaceID: {"DJ SUPERNOVA {te|os} ha mandado a ver las estrellas.", "DJ SUPERNOVA sent {you|you two} to see the stars."},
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
	k := (r.murreys - 1 + len(bossTaunts)) % len(bossTaunts)
	taunt := bossTaunts[k][en]
	if k == 0 {
		taunt = bossFirstTaunt[r.id][en]
	}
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
