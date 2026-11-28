package game

// ---------------------------------------------------------------------------
// SIX NEW OPTIONAL 2-PLAYER TROPHIES (v1.9.1, trophies_opt.go): they can be won with the companion only, never count for the
// 100 % and sit in the OPCIONALES section of the grid. Counters in Progress.Stats (an absent key is 0: old saves are untouched):
//
//	t2_duet      duo_secs       seconds of a dance duet (the two dancing close, coop.go coopDance)            30
//	t2_five      duo_fives      high fives with the companion (coopHighFive)                                   5
//	t2_distract  duo_distracts  officers distracted by the one while the other is free (coopTryDistract)       3
//	t2_heal3     duo_heal3      3 revivals of the companion in ONE party (reviveNow, g.rev.done)               1
//	t2_clean     duo_clean      a party won by two players of whom NOBODY died (die() sets run.duoDown)        1
//	t2_tired     duo_tired      both with the sprint bar empty at the same time (coopUpdate)                   1
// The reward of each one is a "medal" (an event, tab -1) like the secret ones: nothing in the shop.
// ---------------------------------------------------------------------------

const duoTiredEps = 0.05 // the stamina (seconds of sprint) that still counts as an empty bar

// duoMedal: the prize of each of the six is a COSMETIC for the budgie of the room (v1.9.1, area C: murfx_budgie.go): it shows in the
// menu and in the bedroom scenes while the trophy is won. k indexes murfxCosmeticNames / murfxCosmeticDescs.
func duoMedal(id string, k int) trophyReward {
	return evr("opt2p:"+id, murfxCosmeticNames[k][0], murfxCosmeticDescs[k][0])
}

func init() {
	list := []Trophy{
		{"t2_duet", "Pareja de baile", "Baila 30 segundos en dúo con tu compañero (pegados, los dos bailando).", "duo_secs", 30, duoMedal("duet", 0)},
		{"t2_five", "Choca esos cinco", "Choca los cinco con tu compañero 5 veces.", "duo_fives", 5, duoMedal("five", 1)},
		{"t2_distract", "Agente despistado", "Distrae a 3 policías que os persiguen para que tu compañero se libre.", "duo_distracts", 3, duoMedal("distract", 2)},
		{"t2_heal3", "Médico de guardia", "Revive 3 veces a tu compañero en una misma fiesta.", "duo_heal3", 1, duoMedal("heal3", 3)},
		{"t2_clean", "Ni un rasguño", "Gana una fiesta de 2 jugadores sin que muera ninguno de los dos.", "duo_clean", 1, duoMedal("clean", 4)},
		{"t2_tired", "Sin aliento", "Dejad la barra de correr vacía los dos a la vez.", "duo_tired", 1, duoMedal("tired", 5)},
	}
	at := len(trophyList) // before the legend (it stays the last one, like the secret ones)
	for i, t := range trophyList {
		if t.id == legendTrophy {
			at = i
		}
	}
	rest := append([]Trophy(nil), trophyList[at:]...)
	trophyList = append(append(trophyList[:at:at], list...), rest...)
	for _, t := range list {
		optional2P[t.id] = true
	}
	for k, v := range map[string]string{
		"Pareja de baile": "Dancing duo",
		"Baila 30 segundos en dúo con tu compañero (pegados, los dos bailando).": "Dance a duet with your companion for 30 seconds (close together, both dancing).",
		"Choca esos cinco":                          "Give me five",
		"Choca los cinco con tu compañero 5 veces.": "High-five your companion 5 times.",
		"Agente despistado":                         "Distracted officer",
		"Distrae a 3 policías que os persiguen para que tu compañero se libre.": "Distract 3 officers who are chasing you so that your companion gets away.",
		"Médico de guardia": "Doctor on call",
		"Revive 3 veces a tu compañero en una misma fiesta.": "Revive your companion 3 times in a single party.",
		"Ni un rasguño": "Not a scratch",
		"Gana una fiesta de 2 jugadores sin que muera ninguno de los dos.": "Win a 2-player party without either of you dying.",
		"Sin aliento": "Out of breath",
		"Dejad la barra de correr vacía los dos a la vez.": "Both of you run until the sprint bar is empty at the same time.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for id, ic := range map[string]tIcon{
		"t2_duet":     {[]tLayer{tl("sneaker", 6, 15), tl("heart", 4, 5), tl("note", 14, 4)}, "30", 1},
		"t2_five":     {[]tLayer{tl("fist", 3, 9), tl("fist", 12, 9), tl("sparkle", 9, 2), tl("starxs", 10, 15)}, "5", 1},
		"t2_distract": {[]tLayer{tl("copcap", 3, 12), tl("duck", 13, 4), tl("note", 3, 3)}, "3", 1},
		"t2_heal3":    {[]tLayer{tl("heart", 8, 3), tl("bandage", 3, 13), tl("bandage", 17, 13), tl("sparkle", 17, 4)}, "3", 2},
		"t2_clean":    {[]tLayer{tl("halo", 8, 3), tl("shades", 8, 9), tl("sparkle", 3, 14), tl("sparkle", 18, 14)}, "", 2},
		"t2_tired":    {[]tLayer{tl("sneaker", 5, 14), tl("zzz", 8, 3), tl("cdrop", 17, 9)}, "", 1},
	} {
		trophyIcons[id] = ic
	}
}

// duoCountSecs adds dt to the seconds of the duet and writes the whole ones to the stat.
func (g *Game) duoCountSecs(dt float64) {
	g.coop.duoFrac += dt
	for g.coop.duoFrac >= 1 {
		g.coop.duoFrac--
		g.stat("duo_secs", 1)
	}
}

// duoTiredCheck: both players alive with the sprint bar empty at the same moment.
func (g *Game) duoTiredCheck() {
	if g.perkStamina <= 0 {
		return
	}
	for _, p := range g.players() {
		if p == nil || p.dead || p.stamina > duoTiredEps {
			return
		}
	}
	g.statMax("duo_tired", 1)
}

// duoWinStats: a party was won: with two players and nobody dead during it, the optional trophy "Ni un rasguño".
func (g *Game) duoWinStats() {
	if g.is2P() && !g.run.duoDown {
		g.stat("duo_clean", 1)
	}
}
