package game

// English text of the experimental effects (gorefx.go): the DEBUG rows and the little message every 10 kills.
func init() {
	for es, en := range map[string]string{
		"Sangre ambiental (experimento)":      "Ambient blood (experiment)",
		"Mensaje cada 10 bajas (experimento)": "Message every 10 kills (experiment)",
		"¡10!":                                "10!",
		"¡20, qué barbaridad!":                "20, what a mess!",
		"¡30! Esto se pone feo":               "30! This is getting ugly",
		"¡40! Sin piedad":                     "40! No mercy",
		"¡50! Medio centenar":                 "50! Half a hundred",
		"¡60! La fiesta es tuya":              "60! The party is yours",
		"¡70! Ya vale, ¿no?":                  "70! Enough already, no?",
		"¡80! Qué sangre fría":                "80! Cold-blooded",
		"¡90! Casi no queda nadie":            "90! Almost nobody left",
		"¡100! Leyenda de la fiesta":          "100! Party legend",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
