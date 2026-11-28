package game

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// English texts that had none (found by the i18n audit, i18n_audit_test.go): the poison and arsonist lines, the
// fire brigade, the T-Rex, the F1 shouts, the island and oval intros, the 2-player scenes (intro, car and rocket
// interludes, endings and their text file groups) and the feminine colour words of the shop. Merged into langDataEN
// without overwriting anything that already exists. English never uses the inverted ¡ and ¿ (tr() drops them).
var langI18NFixEN = map[string]string{
	// gameplay
	"Tienes veneno: da copas a la gente o échalo en el ponche": "You have poison: hand out drinks or pour it in the punch",
	"¿qué me pasa?":                         "what's happening to me?",
	"¡BLEH!":                                "BLEH!",
	"¡Puaj!":                                "Yuck!",
	"¡Qué asco!":                            "Gross!",
	"Se acabó el veneno":                    "Out of poison",
	"Veneno: 1 dosis":                       "Poison: 1 dose",
	"Veneno: %d dosis":                      "Poison: %d doses",
	"Pirómano":                              "Arsonist",
	"Qué calorcito":                         "It's getting warm",
	"Ardo en deseos":                        "Burning with desire",
	"Fuego, fuego":                          "Fire, fire",
	"¡Que arda Troya!":                      "Let Troy burn!",
	"Hoy toca barbacoa":                     "Barbecue night",
	"Esto necesita ambiente":                "This needs atmosphere",
	"Chispa, chispa":                        "Spark, spark",
	"Un fueguito y me voy":                  "A little fire and I'm off",
	"Yo no he sido":                         "It wasn't me",
	"¡Ay, el agua!":                         "Oh, the water!",
	"¡Que me apagan!":                       "They're putting me out!",
	"Era una vela, lo juro":                 "It was a candle, I swear",
	"Un pirómano se ha colado en la fiesta": "An arsonist has crashed the party",
	"¡Alguien ha llamado a los bomberos!":   "Somebody called the fire brigade!",
	"Los bomberos corren hacia el incendio": "Firefighters rush to the fire",
	"Algo arde y no es la pista de baile":   "Something is burning and it's not the dance floor",
	"Alguien ha llamado a los bomberos por el fuego":                    "Somebody called the fire brigade over the fire",
	"¡Un T-Rex suelto! Dice el cartel que no muerde. El cartel miente.": "A T-Rex on the loose! The sign says it doesn't bite. The sign lies.",
	"Te ha comido el T-Rex":                                             "The T-Rex ate you",
	"¡MI CABEZA!":                                                       "MY HEAD!",
	"¡TÚ!":                                                              "YOU!",
	"¡PERO...!":                                                         "BUT...!",
	"Te has achicharrado":                                               "You got fried",
	"¡ME QUEMO!":                                                        "I'M BURNING!",
	"¡AGUA!":                                                            "WATER!",
	"¡QUE ARDE!":                                                        "IT'S ON FIRE!",
	"¡SOCORRO!":                                                         "HELP!",
	"Jugador %d: pulsa un botón para unirte (una tecla = teclado)":                                                        "Player %d: press a button to join (a key = keyboard)",
	"La última fiesta: una isla, un parque temático y unos invitados con muchos dientes. Hay vallas eléctricas. Estaban.": "The last party: an island, a theme park and guests with lots of teeth. There are electric fences. There were.",
	"Un óvalo de Nashcar convertido en pista de baile. Los coches no van a parar.":                                        "A Nashcar oval turned into a dance floor. The cars will not stop.",
	"¡A TODO GAS!":    "FLAT OUT!",
	"¡BOX, BOX!":      "BOX, BOX!",
	"¡VUELTA RÁPIDA!": "FASTEST LAP!",
	"¡CURVA CERRADA!": "TIGHT CORNER!",
	"¡PIT STOP!":      "PIT STOP!",
	// intro 2P
	"3:47 de la madrugada. Dos camas, dos formas de no dormir.": "3:47 a.m. Two beds, two ways of not sleeping.",
	"El bajo del vecino hace bailar los vasos de la mesilla.":   "The neighbour's bass makes the nightstand glasses dance.",
	"¡Un vaso al vacío! El azul ni abre los ojos.":              "A glass drops! Blue doesn't even open an eye.",
	"Lo caza al vuelo. El rojo no tiene tanta suerte.":          "Catches it mid-air. Red isn't so lucky.",
	"El rojo ya está al borde del ataque de nervios.":           "Red is on the verge of a nervous breakdown.",
	"El azul cuenta ovejas. El rojo cuenta los segundos.":       "Blue counts sheep. Red counts the seconds.",
	"Tapones de papel contra puñetazos a la pared.":             "Paper earplugs versus punches on the wall.",
	"Una zapatilla, una almohada... y un sueño reventado.":      "A slipper, a pillow... and a wrecked night's sleep.",
	"¡PAF! Hasta los sueños se han ido de fiesta.":              "POOF! Even the dreams have gone partying.",
	"Piedra, papel o tijera: el que pierda abre la puerta.":     "Rock, paper or scissors: the loser opens the door.",
	"¡¡Mmmpf!!":                 "Mmmpf!!",
	"¡Así no hay quien duerma!": "Nobody can sleep like this!",
	"¡¡MI VASO!!":               "MY GLASS!!",
	"Resoplo, luego existo":     "I huff, therefore I am",
	"Respira. Ommm.":            "Breathe. Ommm.",
	"¡¡Callaos YA!!":            "Quiet, NOW!!",
	"¡Toma pantufla!":           "Take that, slipper!",
	"¡¡Y TOMA ALMOHADA!!":       "AND TAKE A PILLOW!!",
	"Iba por la cuarta...":      "I was on number four...",
	"Piedra... papel...":        "Rock... paper...",
	"¡¡TIJERA!!":                "SCISSORS!!",
	"¡Mejor de tres!":           "Best of three!",
	"¡¡Abro yo, abro yo!!":      "I'll open it, I'll open it!!",
	"¡No abre!":                 "It won't open!",
	"Tira, no empujes.":         "Pull, don't push.",
	"¡toma!":                    "take that!",
	"¡TOC!":                     "KNOCK!",
	"Con calma.":                "Easy does it.",
	"(no oigo nada)":            "(I can't hear a thing)",
	"...no pasa nada.":          "...it's fine.",
	// interlude 2P
	"Otra fiesta más.":                     "Another party.",
	"Con calma. Siempre hay un siguiente.": "Easy. There's always a next one.",
	"Respira, que es gratis.":              "Breathe, it's free.",
	"Todo se arregla andando.":             "Everything gets fixed by walking.",
	"¡¡Qué harta me tiene!!":               "I'm SO fed up!!",
	"¡Ya vale de fiestas!":                 "Enough with the parties!",
	"¡Yo así no aguanto!":                  "I can't take this!",
	"¡Más rápido, que llegamos tarde!":     "Faster, we're going to be late!",
	"Ni lo miro.":                          "I'm not even looking.",
	"¡Toma lata!":                          "Take that, can!",
	"¿Venís o no venís?":                   "Are you coming or not?",
	"¡¡Yo conduzco!!":                      "I'M driving!!",
	"Yo tengo el mapa.":                    "I've got the map.",
	"¡Quita las manos!":                    "Hands off!",
	"El mapa está del revés":               "The map is upside down",
	"¡Lo tenía por aquí!":                  "I had it around here!",
	"¿Vale un chicle?":                     "Will a chewing gum do?",
	"¡Yo me pido delante!":                 "Shotgun!",
	"¡¡Más deprisa!!":                      "Faster!!",
	"¡¡LO SABÍA!!":                         "I KNEW IT!!",
	// ending 2P
	"Por fin, silencio.":       "Silence at last.",
	"¡¡AAAAAAH!! (bostezo)":    "AAAAAAH!! (yawn)",
	"Qué aire más limpio.":     "What clean air.",
	"¿Eso era un T-Rex?":       "Was that a T-Rex?",
	"Te lo dije.":              "Told you so.",
	"Son los de las fiestas.":  "The party people.",
	"¡AY! ¡Una huella!":        "OUCH! A footprint!",
	"¡Murrey me mira!":         "Murrey is looking at me!",
	"Murrey mira a todos.":     "Murrey looks at everyone.",
	"¿Dónde están las llaves?": "Where are the keys?",
	"Después de ti.":           "After you.",
	"¡¡ESPERADME!!":            "WAIT FOR ME!!",
	"Buenas noches.":           "Good night.",
	"¡Y no ronques!":           "And don't snore!",
	"¡¡QUE RONCAS!!":           "YOU SNORE!!",
	"...zzz... ¿mmm?":          "...zzz... mmm?",
	"¡FOF!":                    "FWUMP!",
	// animaciones.json 2J
	"Después de acabar con todas las fiestas... a casa. El rojo, bostezando.":   "After finishing off every single party... home. Red, yawning.",
	"Un globo desinflándose. El rojo ya estaba a punto de pegar un salto.":      "A balloon deflating. Red was about to jump out of his skin.",
	"Un helicóptero les deja en casa. El piloto se va corriendo.":               "A helicopter drops them off at home. The pilot runs away.",
	"Huellas de T-Rex. El azul las esquiva. El rojo, no tanto.":                 "T-Rex footprints. Blue dodges them. Red, not so much.",
	"Los fantasmas de todas las fiestas hacen la conga. El rojo grita.":         "The ghosts of every party do the conga. Red screams.",
	"Dos camas. Buenas noches. Uno ronca ya; el otro, aún no.":                  "Two beds. Good night. One is snoring already; the other, not yet.",
	"El rojo se sienta a contar ovejitas. En voz alta.":                         "Red sits up to count little sheep. Out loud.",
	"Hasta las ovejas se han puesto el pijama. Y roncan menos que el azul.":     "Even the sheep have put their pyjamas on. And they snore less than Blue.",
	"Una almohada voladora y... silencio. Por fin.":                             "A flying pillow and... silence. At last.",
	"Estrellas. Sólo estrellas. Zzz... zzz...":                                  "Stars. Only stars. Zzz... zzz...",
	"Dos camas. Un T-Rex lejano que ya no ruge. Buenas noches.":                 "Two beds. A distant T-Rex that no longer roars. Good night.",
	"El rojo cuenta ovejitas. El azul ya sueña con ellas.":                      "Red counts little sheep. Blue is already dreaming of them.",
	"Silencio. Sólo estrellas. Zzz... zzz...":                                   "Silence. Only stars. Zzz... zzz...",
	"El azul tiene la llave. El rojo, una lista de excusas.":                    "Blue has the key. Red has a list of excuses.",
	"Se atascan los dos en la puerta. Hasta el vecino apaga la luz.":            "They both jam in the door. Even the neighbour kills the light.",
	"El azul con su llave. El rojo con sus bolsillos. Y los fantasmas, detrás.": "Blue with his key. Red with his pockets. And the ghosts, behind.",
	// award texts ("+50 disfraz") and the things the shop names are made of
	"disfraz": "disguise", "PROPINA": "TIP", "apuesta": "bet", "traje": "suit", "cadáver": "corpse",
	"Túnica ": "Robe ", "Chándal ": "Tracksuit ", "Bañador ": "Swimsuit ", "camuflaje ": "camouflage ", "Ejército": "Army",
	// colour words, feminine and lowercase forms (shop names)
	"Roja": "Red", "Negra": "Black", "Blanca": "White", "Amarilla": "Yellow", "Amarillo": "Yellow", "Morada": "Purple", "Naranja": "Orange",
	"Dorada": "Golden", "Dorado": "Golden", "Rubio": "Blond", "Pálida": "Pale", "Marrón": "Brown", "Turquesa": "Turquoise"}

func init() {
	for k, v := range langI18NFixEN {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// shopColoursEN: the colour words that close the names of the clothes ("Sudadera rojo"), masculine and feminine.
var shopColoursEN = map[string]string{
	"rojo": "red", "roja": "red", "azul": "blue", "verde": "green", "negro": "black", "negra": "black", "blanco": "white",
	"blanca": "white", "rosa": "pink", "amarillo": "yellow", "amarilla": "yellow", "morado": "purple", "morada": "purple",
	"naranja": "orange", "gris": "grey", "dorado": "golden", "dorada": "golden", "marrón": "brown", "turquesa": "turquoise",
	"rubio": "blond", "castaño": "chestnut", "pelirrojo": "ginger",
}

// registerShopNamesEN gives the shop items named "<thing> <colour>" their English name in the English order
// ("Sudadera rojo" -> "Red hoodie", "Local · uniforme marrón" -> "Local · brown uniform"). It runs when the catalogue is
// built; the tables are rebuilt so that the new names also translate inside the descriptions.
func registerShopNamesEN(names []string) {
	initTables()
	added := false
	for _, n := range names {
		if _, ok := langDataEN[n]; ok {
			continue
		}
		head, tail := "", n
		if i := strings.LastIndex(n, " · "); i >= 0 {
			head, tail = n[:i+len(" · ")], n[i+len(" · "):]
		}
		sp := strings.LastIndex(tail, " ")
		if sp <= 0 {
			continue
		}
		col, ok := shopColoursEN[strings.ToLower(tail[sp+1:])]
		if !ok {
			continue
		}
		base := strings.TrimSpace(trEN.translate(tail[:sp]+" ", 0)) // "Sudadera " is the key (the space keeps it a prefix)
		if head != "" {
			head = trEN.translate(head, 0)
		}
		r, size := utf8.DecodeRuneInString(base)
		if size < len(base) {
			if r2, _ := utf8.DecodeRuneInString(base[size:]); unicode.IsLower(r2) {
				base = string(unicode.ToLower(r)) + base[size:]
			}
		}
		col = string(unicode.ToUpper([]rune(col)[0])) + col[1:]
		if head != "" { // "Local · uniforme marrón": the colour goes first, the label stays
			col = strings.ToLower(col)
		}
		langDataEN[n] = head + col + " " + base
		added = true
	}
	if added {
		trEN, trES = nil, nil // rebuilt on the next tr(): the new names become replacer keys
	}
}
