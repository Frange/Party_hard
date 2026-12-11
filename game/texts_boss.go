package game

// English texts of the DJ bosses (boss_*.go): the banners, the tags, the rows of DEBUG. The phrases of Murrey's card (boss_murrey.go) and the
// hints of every boss (bossDef.hints) are pairs ES / EN of their own: they are resolved before they are drawn. The proper names (DJ TRENCADÍS)
// are never translated.
func init() {
	for k, v := range map[string]string{
		"Dale siempre que puedas y persíguele":                             "Hit him whenever you can and chase him",
		"¡TE HA DADO!":                                                     "HE HIT YOU!",
		"Otro golpe y te quedas fuera":                                     "One more blow and you are out",
		"El DJ está protegido: elimina primero a todos los invitados":      "The DJ is protected: take out every guest first",
		"Su cabina está protegida: acaba con todos los invitados primero.": "His booth is protected: finish off every guest first.",
		"El DJ te ha mandado a la cola del guardarropa":                    "The DJ sent you to the cloakroom queue",
		bossRowSatan:   "Boss: Satan (Hell)",
		bossRowSatanV2: "Boss: improved Satan (test)",
		"JEFES":        "BOSSES",
		"ESCUDO":       "SHIELD",
	} {
		langDataEN[k] = v
	}
	for _, d := range bossDefs {
		langDataEN[bossRowPrefix+d.name] = "DJ boss: " + d.name
		langDataEN[bossRowPrefix+d.name+bossRowNew] = "DJ boss: " + d.name + " (new attacks)"
		if d.twin {
			langDataEN[bossRowPrefix+d.name+bossRowPhase2] = "DJ boss: " + d.name + " (phase 2)"
		}
		langDataEN[d.name+" SALTA DE LA CABINA"] = d.name + " JUMPS OUT OF THE BOOTH"
		langDataEN[d.name+" HA CAÍDO"] = d.name + " HAS FALLEN"
	}
	langDataEN["FASE 1: CALENTAMIENTO"] = "PHASE 1: WARM-UP"
	langDataEN["FASE 2: HORA PUNTA"] = "PHASE 2: RUSH HOUR"
	langDataEN["FASE 3: EL DROP"] = "PHASE 3: THE DROP"
}
