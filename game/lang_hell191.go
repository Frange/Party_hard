package game

// English texts of v1.9.1: the fall into hell, the new Satan, the two skins of hell and the kids of the party of the secret ending.
// Merged into langDataEN without overwriting anything that already exists.
func init() {
	for k, v := range map[string]string{
		"CAÍDA AL INFIERNO": "FALL INTO HELL",
		"La sangre del menú, un tobogán de roca al rojo vivo, lenguas de fuego y un aterrizaje justo encima del pentagrama. Sin paracaídas.": "The menu's blood, a slide of red-hot rock, tongues of fire and a landing right on the pentagram. No parachute.",
		"¿A DÓNDE VA ESTA SANGRE?":                         "WHERE IS THIS BLOOD GOING?",
		"Se ve al bajar al Infierno desde el menú dorado.": "Seen when you go down to Hell from the gold menu.",
		"EL NUEVO SATÁN":                                   "THE NEW SATAN",
		"El trono vacío, un inquilino nuevo con alas, cuernos, espada y fuego, y dos trajes de diablo para el vestuario. El jefe cambió de dueño.": "The empty throne, a new tenant with wings, horns, a sword and fire, and two devil suits for the wardrobe. The boss changed hands.",
		"EL TRONO ESTÁ VACÍO":                                "THE THRONE IS EMPTY",
		"Derrota a Satán en el Infierno.":                    "Defeat Satan in Hell.",
		"La sangre sólo era la entrada.":                     "The blood was only the entrance.",
		"Bienvenido al Infierno. Se ruega no tocar al jefe.": "Welcome to Hell. Please do not touch the boss.",
		"ESC / ENTER: saltar":                                "ESC / ENTER: skip",
		"Satán rojo":                                         "Red Satan",
		"Satán morado":                                       "Purple Satan",
		"El nuevo jefe del Infierno, versión rojo clásico. Cuernos negros, ojos de soldador.": "The new boss of Hell, classic red edition. Black horns, welder's eyes.",
		"El nuevo jefe del Infierno, versión morada. Cuernos azules y mucho estilo.":          "The new boss of Hell, purple edition. Blue horns and a lot of style.",
		"¡Nuevos personajes en el VESTUARIO!":                                                 "New characters in the WARDROBE!",
		"Satán rojo y Satán morado":                                                           "Red Satan and Purple Satan",
		"¡Hola, mamá! ¡Mírame!":                                                               "Hi, mum! Look at me!",
		"¡Saludo a la cámara!":                                                                "Waving at the camera!",
		"¡Yo también salgo!":                                                                  "I'm in it too!",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
