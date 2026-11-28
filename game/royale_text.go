package game

// royHideLines: what the guests shout at the player who hides in a corner (royale_hide.go). Short, no real names, no brands.
var royHideLines = []venueLine{
	{"¡Ehhh, ese se esconde!", "Heyyy, that one is hiding!"},
	{"Gallina, no te escapes", "Chicken, don't run away"},
	{"Debilucho, a por ti por ir a esconderte", "Weakling, we are coming for you for hiding"},
	{"No te salvarás en la esquinita", "That little corner won't save you"},
	{"¡Sal de ahí, cobarde!", "Get out of there, coward!"},
	{"¡Se ha metido en la esquina! ¡A por él!", "He is in the corner! Get him!"},
	{"Escondido no se gana, gallina", "You don't win by hiding, chicken"},
	{"¡Que no se esconda, que no se esconda!", "Don't let him hide, don't let him hide!"},
	{"¡Ahí está el miedica!", "There is the scaredy-cat!"},
	{"Nadie se libra en una esquina", "Nobody is safe in a corner"},
	{"¡Aquí se viene a pelear, no a esconderse!", "This is a fight, not hide and seek!"},
	{"Pollito, ven aquí, que te vemos", "Little chick, come here, we can see you"},
}

func init() {
	for k, v := range map[string]string{
		"SOBREVIVE":                            "SURVIVE",
		"%d contra todos: sé el último en pie": "%d against everybody: be the last one standing",
		"QUEDAN %d":                            "%d LEFT",
		"ROUND %d":                             "ROUND %d",
		"¡LUCHA!":                              "FIGHT!",
		"K.O.":                                 "K.O.",
		"GANA J%d":                             "P%d WINS",
		"¡Solo quedáis vosotros dos!":          "Only the two of you are left!",
		"Te han eliminado en el Battle Royal":  "You were eliminated in the Battle Royal",
		"600 personas, todos contra todos. Solo uno queda en pie.": "600 people, everybody against everybody. Only one stays on his feet.",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range royHideLines {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
}
