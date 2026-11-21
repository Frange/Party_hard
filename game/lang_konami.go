package game

// English texts of the DEBUG secret popup and of the mode name of the main menu (debugprize.go, menutier.go).
// Merged into langDataEN without overwriting anything that already exists.
func init() {
	for k, v := range map[string]string{
		"Has completado todos los objetivos y pantallas.": "You have completed every goal and screen.",
		"Ahora te mereces el modo DEBUG.":                 "Now you deserve DEBUG mode.",
		"En el menú principal, pulsa (teclado o mando):":  "On the main menu, press (keyboard or pad):",
		"Dura hasta que cierres el juego.":                "It lasts until you close the game.",
		"MODO BÁSICO":                                     "BASIC MODE",
		"MODO BRONCE":                                     "BRONZE MODE",
		"MODO PLATA":                                      "SILVER MODE",
		"MODO ORO":                                        "GOLD MODE",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
