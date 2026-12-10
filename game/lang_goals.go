package game

// English texts of OBJETIVOS (GOALS): the tabs, the hints of the locked cards and the names of the killers. Merged into
// langDataEN without overwriting anything that already exists.
func init() {
	for k, v := range map[string]string{
		"OBJETIVOS":  "GOALS",
		"PERSONAJES": "CHARACTERS",
		"ASESINOS":   "KILLERS",
		"VIPS":       "VIPS",
		"TROFEOS":    "TROPHIES",
		"TROFEO":     "TROPHY",
		"CONSEGUIDO": "GOT IT",

		"Mata a un invitado de este tipo":              "Kill a guest of this kind",
		"Se gana con un trofeo (pestaña TROFEOS)":      "Won with a trophy (TROPHIES tab)",
		"Trofeo (pestaña TROFEOS) o mátalo si aparece": "Trophy (TROPHIES tab) or kill him when he shows up",
		"Derrota a este asesino especial":              "Beat this special killer",
		"Visto: mátalo para conseguirlo":               "Seen: kill him to unlock him",
		"Premio de trofeo":                             "Trophy prize",
		"Flechas mover   Tab: otra pestaña   ":         "Arrows move   Tab: next tab   ",
		"↑/↓ o rueda elegir   Tab: otra pestaña   ":    "Up/down or wheel choose   Tab: next tab   ",
		"Cantante":   "Singer",
		"Guitarra":   "Guitar",
		"Bajo":       "Bass",
		"Batería":    "Drums",
		"Caperucita": "Caperucita",
		"Bailarina":  "Dancer",
		"Rockero":    "Rocker",
		"Rey Fiesta": "Party King",
		"Colón":      "Colón",
		"Ysabel":     "Ysabel",
		"Motosierra": "Chainsaw",
		"Garras":     "Claws",
		"Machete":    "Machete",
		"Antorcha":   "Torch",
		"Maletín":    "Briefcase",
		"Espada":     "Sword",
		"Cuchillo":   "Knife",

		// trophies that had no English text (they only showed when the list was scrolled to them)
		"Llamada al FBI": "Call the FBI",
		"Mata a 500 personas en total: el FBI te ficha.": "Kill 500 people in total: the FBI opens a file on you.",
		"Policía: FBI": "Police: FBI",
		"Molder y Skully, de la fiesta 6 a la 10.":                    "Molder and Skully, from party 6 to 10.",
		"El ejército toma la calle":                                   "The army takes the street",
		"Mata a 1000 personas en total: el ejército te ficha.":        "Kill 1000 people in total: the army opens a file on you.",
		"Policía: Ejército":                                           "Police: Army",
		"Soldados con casco y fusiles, de la fiesta 11 a la 15.":      "Soldiers with helmets and rifles, parties 11 to 15.",
		"Operación SWAT":                                              "Operation SWAT",
		"Mata a 1500 personas en total: el SWAT te ficha.":            "Kill 1500 people in total: SWAT opens a file on you.",
		"Policía: SWAT":                                               "Police: SWAT",
		"Entran por la ventana, de la fiesta 16 a la 20.":             "They come in through the window, parties 16 to 20.",
		"Rangers al rescate":                                          "Rangers to the rescue",
		"Mata a 2000 personas en total: te fichan los Pawer Rangers.": "Kill 2000 people in total: the Pawer Rangers open a file on you.",
		"Policía: Pawer Rangers":                                      "Police: Pawer Rangers",
		"Cinco colores y una coreografía, desde la fiesta 21.":        "Five colours and a choreography, from party 21.",
		"Equipo médico":                                               "Medical team",
		"Cura 2 veces a tu compañero llamando a la ambulancia desde la cabina amarilla.": "Heal your partner 2 times by calling the ambulance from the yellow booth.",
		"Cómplice de fuga": "Getaway accomplice",
		"Ayuda 2 veces a tu compañero a escapar de la policía.": "Help your partner escape from the police 2 times.",
		"Gorra de cómplice": "Accomplice cap",
		"Gris cárcel y con ganzúa en el ala. Nadie sospecha de quien lleva gorra.": "Prison grey with a lockpick in the brim. Nobody suspects a cap wearer.",
		"Bata de médico": "Doctor's coat",
		"Blanca y con estetoscopio imaginario. Confía en mí, soy casi médico.": "White, with an imaginary stethoscope. Trust me, I'm almost a doctor.",
		"Bombero honorario":                                   "Honorary firefighter",
		"Mata a un pirómano.":                                 "Kill an arsonist.",
		"Casco de bombero honorario":                          "Honorary firefighter helmet",
		"Rojo brillante. Apaga lo que quieras, menos tu ego.": "Bright red. Put out whatever you like, except your ego.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, k := range killerCatalog {
		goalName(k)
	}
	for _, k := range killerTrophy {
		goalName(k.killerInfo)
	}
}

func goalName(k killerInfo) {
	if _, ok := langDataEN[k.es]; !ok {
		langDataEN[k.es] = k.en
	}
	if k.cardES != "" {
		if _, ok := langDataEN[k.cardES]; !ok {
			langDataEN[k.cardES] = k.cardEN
		}
	}
}
