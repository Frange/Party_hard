package game

// English texts of the ambulance that brings a dead partner back (revive.go). Merged into langDataEN without
// overwriting anything that already exists.
func init() {
	for k, v := range map[string]string{
		"Llamar a la ambulancia":                           "Call the ambulance",
		"Tu compañero %s está herido":                      "Your partner %s is hurt",
		"Llama a la ambulancia en la cabina amarilla [%s]": "Call the ambulance from the yellow booth [%s]",
		"Le quedan %s":                                     "Time left: %s",
		"%s no aguantó":                                    "%s did not hold on",
		"{a} no ha aguantado: ya no hay vuelta atrás":      "{a} did not hold on: there is no coming back",
		"¡La policía te ha disparado!":                     "The police shot you!",
		"Nadie lo liberó a tiempo":                         "Nobody freed him in time",
		"{a} está herido y {b} detenido: ¡hay 60 s!":       "{a} is hurt and {b} is in custody: 60 s to go!",
		"¡GANZÚAS!":                                        "LOCKPICKS!",
		"Aguanta 20 s":                                     "Hold on 20 s",
		"{a} tiene las ganzúas: las cadenas ceden en 20 s": "{a} has the lockpicks: the chains give way in 20 s",
		"%s DETENIDO":                                      "%s IN CUSTODY",
		"Ganzúas entregadas: las cadenas ceden solas":      "Lockpicks handed over: the chains give way by themselves",
		"¡GANZÚAS DE EMERGENCIA!":                          "EMERGENCY LOCKPICKS!",
		"¡NOS HAN PILLADO!":                                "WE GOT BUSTED!",
		"{a} se libera solo en 20 s: {b} también ha caído": "{a} breaks free alone in 20 s: {b} fell too",
		"Espera a que el otro se libere":                   "Wait for the other one to break free",
		"CAZADO":                                           "BUSTED",
		"MUERTO":                                           "DEAD",
		"AMBULANCIA":                                       "AMBULANCE",
		"Ambulancia: %s %d · %s %d":                        "Ambulance: %s %d · %s %d",
		"Ambulancia en %d s":                               "Ambulance in %d s",
		"Reanimando a %s...":                               "Reviving %s...",
		"%s no se puede reanimar":                          "%s cannot be revived",
		"%s detenido: ¡libéralo!":                          "%s is in custody: free him!",
		"%s ya gastó su ambulancia":                        "%s already used his ambulance",
		"Llamas a la ambulancia: ¡aguanta!":                "You call the ambulance: hang in there!",
		"Llega la ambulancia":                              "The ambulance is here",
		"¿Me oye? ¿Hola?":                                  "Can you hear me? Hello?",
		"¡CARGANDO!":                                       "CHARGING!",
		"¡CLEAR!":                                          "CLEAR!",
		"Nada... otra vez":                                 "Nothing... again",
		"¿QUÉ ME HE PERDIDO?":                              "WHAT DID I MISS?",
		"¡Tu compañero ha vuelto de entre los muertos!":    "Your partner is back from the dead!",
		"¡Respira! ¡Respira!":                              "Breathe! Breathe!",
		"La ambulancia se va sin nadie al que salvar":      "The ambulance leaves with nobody to save",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
