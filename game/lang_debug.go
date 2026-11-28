package game

// English texts of the DEBUG screen reorganised in v1.9.0 (debugmode.go pages, menu_murray_debug.go, hell_debug.go).
// Merged into langDataEN without overwriting anything that already exists.
func init() {
	for k, v := range map[string]string{
		"REGLAS":   "RULES",
		"PROGRESO": "PROGRESS",
		"FIESTAS":  "PARTIES",
		"MENÚ":     "MENU",
		"INFIERNO": "HELL",

		"Puntos de la cartera (◄ ► ±10k, Enter +100k)": "Wallet points (◄ ► ±10k, Enter +100k)",
		"Faltan por conseguir (◄ ► tipo)":              "Still missing (◄ ► type)",
		"personajes":                                   "characters",
		"VIPs":                                         "VIPs",
		"asesinos":                                     "killers",
		"policías":                                     "cops",
		"Estado del menú (◄ ► elige, Enter lo ve)": "Menu state (◄ ► picks, Enter shows it)",
		"como está": "as saved",
		"Murrey: propuesta del 110 % o código (ver)":        "Murrey: the 110 % proposal or the code (view)",
		"Aviso 100 % en la partida (ver)":                   "100 % notice inside a party (view)",
		"Icono de Murrey en el menú (ver)":                  "Murrey's icon in the menu (view)",
		"Celebración del último trofeo (ver)":               "Last trophy celebration (view)",
		"Oferta de Murrey (forzar)":                         "Murrey's offer (force)",
		"Transición de sangre (ver)":                        "Blood transition (view)",
		"Infierno completado: sale en el selector":          "Hell completed: listed in the selector",
		"Satán mejorado (prueba)":                           "Improved Satan (test)",
		"Ir al INFIERNO con 2 jugadores (Satán y Satanasa)": "Go to HELL with 2 players (Satan and Satanasa)",
		"Ir al INFIERNO (empieza el nivel)":                 "Go to HELL (starts the level)",
		"Infierno: golpear a Satán (+1)":                    "Hell: hit Satan (+1)",
		"Infierno: ver el final del trono":                  "Hell: watch the throne ending",
		"Infierno: caída al fuego":                          "Hell: the fall into the fire",
		"Infierno: el nuevo Satán":                          "Hell: the new Satan",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
