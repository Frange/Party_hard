package game

// English of the stolen boards (skate_*.go).
func init() {
	for es, en := range map[string]string{
		"¡Skate robado!":                    "Skateboard stolen!",
		"¡MI PATINETE ECHA HUMO!":           "MY SCOOTER IS SMOKING!",
		"¡Patinete robado!":                 "Scooter stolen!",
		"%s: coger":                         "%s: take",
		"¡OLLIE!":                           "OLLIE!",
		"¡GIRO 360!":                        "360 SPIN!",
		"¡GRIND!":                           "GRIND!",
		"¡KICKFLIP!":                        "KICKFLIP!",
		"¡HEELFLIP!":                        "HEELFLIP!",
		"¡TAILWHIP!":                        "TAILWHIP!",
		"¡BARSPIN!":                         "BARSPIN!",
		"¡GIRO 540!":                        "540 SPIN!",
		"¡GIRO 720!":                        "720 SPIN!",
		"¡GRAB!":                            "GRAB!",
		"¡SIN MANOS!":                       "NO HANDS!",
		"¡MORTAL ATRÁS!":                    "BACKFLIP!",
		"¡MORTAL ADELANTE!":                 "FRONTFLIP!",
		"¡MANUAL!":                          "MANUAL!",
		"¡NOSE MANUAL!":                     "NOSE MANUAL!",
		"¡50-50!":                           "50-50!",
		"¡BOARDSLIDE!":                      "BOARDSLIDE!",
		"¡TAIL SLIDE!":                      "TAIL SLIDE!",
		"¡NOSEGRIND!":                       "NOSEGRIND!",
		"Te bajas del patinete":             "You step off the board",
		"%s: truco · %s: golpe · %s: bajar": "%s: trick · %s: hit · %s: get off",
		"%s: ollie · en el aire: %s giros · CORRER+%s: flips": "%s: ollie · in the air: %s spins · RUN+%s: flips",
		"¡SHOVE-IT!":             "SHOVE-IT!",
		"¡VOLANTE LOCO!":         "BUS DRIVER!",
		"¡IMPOSIBLE!":            "IMPOSSIBLE!",
		"¡FINGERWHIP!":           "FINGERWHIP!",
		"¡AVIÓN!":                "AIRPLANE!",
		"¡PASEO AÉREO!":          "SKY STROLL!",
		"¡TABLETOP!":             "TABLETOP!",
		"¡TONEL!":                "BARREL ROLL!",
		"¡POGO!":                 "POGO!",
		"¡ATROPELLO!":            "RUN OVER!",
		"¡PATAPLUM!":             "WIPEOUT!",
		"¡AY!":                   "OUCH!",
		"¡Mi cabeza!":            "My head!",
		"¡Cuidado!":              "Watch out!",
		"¡Mis gafas!":            "My glasses!",
		"Ir siempre en patinete": "Always ride a skateboard",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
