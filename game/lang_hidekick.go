package game

// English of the knock on the toilet door (hidekick.go).
func init() {
	for es, en := range map[string]string{
		"¡TOC, TOC! ¡Abre!":            "KNOCK, KNOCK! Open up!",
		"¡Mi turno!":                   "My turn!",
		"Alguien llama a la puerta...": "Somebody is knocking on the door...",
		"¡Te han sacado del baño!":     "You were pulled out of the toilet!",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
