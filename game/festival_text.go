package game

// Texts of the festivals (festival*.go): Spanish -> English, added to langDataEN when the package starts. Proper names
// (the NPCs) are the same in both languages.
func init() {
	for k, v := range map[string]string{
		// the message of the start
		"¡Es Navidad!":      "It's Christmas!",
		"¡Es Halloween!":    "It's Halloween!",
		"¡Es San Valentín!": "It's Valentine's Day!",
		"¡Es Carnaval!":     "It's Carnival!",
		"¡Feliz Año Nuevo!": "Happy New Year!",
		// the NPCs (names are proper: the same in English)
		"Papá Noer":     "Papá Noer",
		"Bruja Pirula":  "Bruja Pirula",
		"Cupito":        "Cupito",
		"Doña Comparsa": "Doña Comparsa",
		"Don Campanada": "Don Campanada",
		// what they say
		"¡Jo, jo, jo! ¡Un regalo!":  "Ho, ho, ho! A gift!",
		"¿Truco o trato?":           "Trick or treat?",
		"¡Flechazo! Toma un regalo": "Bullseye! Have a gift",
		"¡Baila con la comparsa!":   "Dance with the band!",
		"¡Doce uvas para ti!":       "Twelve grapes for you!",
		"¡Feliz Navidad!":           "Merry Christmas!",
		"¡Buuu! ¡Disfruta!":         "Boo! Enjoy!",
		"¡Amor para todos!":         "Love for everyone!",
		"¡Viva el Carnaval!":        "Long live Carnival!",
		"¡Feliz Año!":               "Happy New Year!",
		// the gifts
		"+20 caramelos": "+20 candies",
		"+40 caramelos": "+40 candies",
		"+60 caramelos": "+60 candies",
		"¡Impunidad!":   "Impunity!",
		"¡Disfraz! +30": "Costume! +30",
		// the DEBUG row
		"Festividad (próxima partida)": "Festival (next parties)",
		"al azar":                      "random",
		"ninguna":                      "none",
		"Navidad":                      "Christmas",
		"Halloween":                    "Halloween",
		"San Valentín":                 "Valentine's Day",
		"Carnaval":                     "Carnival",
		"Año Nuevo":                    "New Year",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
