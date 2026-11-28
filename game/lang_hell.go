package game

// ES -> EN of EL INFIERNO (hell*.go).
func init() {
	for k, v := range map[string]string{
		"EL INFIERNO": "HELL",
		"El infierno: demonios, huesos y lava. Y en el trono, alguien que no te quiere nada bien.": "Hell: demons, bones and lava. And on the throne, someone who does not wish you well at all.",
		"¡SATÁN SE LEVANTA!":                          "SATAN RISES!",
		"Golpéale hasta que caiga":                    "Hit him until he falls",
		"¡SATÁN HA CAÍDO!":                            "SATAN HAS FALLEN!",
		"¡SATÁN TE HA CONVERTIDO EN ESQUELETO!":       "SATAN TURNED YOU INTO A SKELETON!",
		"Otro golpe y se acabó":                       "One more hit and it is over",
		"ESQUELETO: otro golpe y caes":                "SKELETON: one more hit and you fall",
		"¡EL INFIERNO TE HA CONVERTIDO EN ESQUELETO!": "HELL TURNED YOU INTO A SKELETON!",
		"El infierno te ha enviado al más allá":       "Hell sent you to the great beyond",
		"SATÁN":                                        "SATAN",
		"SATANASA":                                     "SATANASA",
		"¡SATÁN Y SATANASA SE LEVANTAN!":               "SATAN AND SATANASA RISE!",
		"Golpéalos hasta que caigan":                   "Hit them until they fall",
		"¡SATANASA HA CAÍDO!":                          "SATANASA HAS FALLEN!",
		"¡SATANASA TE HA CONVERTIDO EN ESQUELETO!":     "SATANASA TURNED YOU INTO A SKELETON!",
		"Satanasa te ha enviado al más allá":           "Satanasa sent you to the great beyond",
		"Quédate junto a tu compañero para levantarle": "Stay beside your partner to lift him up",
		"...y ahora tiene dos dueños.":                 "...and now it has two owners.",
		"Satán te ha enviado al más allá":              "Satan sent you to the great beyond",
		"El trono estaba vacío...":                     "The throne was empty...",
		"...y ahora tiene nuevo dueño.":                "...and now it has a new owner.",
		"Fiesta secreta · música infernal":             "Secret party · infernal music",
		"Ir al Infierno":                               "Go to Hell",
		"Infierno: Satán se levanta":                   "Hell: Satan rises",
		"Infierno: golpear a Satán":                    "Hell: hit Satan",
		"Infierno: efecto esqueleto":                   "Hell: skeleton effect",
		"Infierno: ver el final":                       "Hell: watch the ending",
		"Réquiem de azufre":                            "Sulphur requiem",
		"Metal de las calderas":                        "Cauldron metal",
		"Marcha de los condenados":                     "March of the damned",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
