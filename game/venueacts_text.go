package game

// ---------------------------------------------------------------------------
// The lines of the venue acts (venueacts.go), Spanish with their English in langDataEN (merged from init so that
// lang_data.go stays untouched). Every bubble <= 48 characters in both languages (tandah_test.go).
// The insult duels are a PARODY of the insult and comeback duels of the pirate adventure games (v1.9.207: they used to be the
// lines of the original game, word for word): the same game of an insult and the comeback that turns it around, our own words.
// No name of a character.
// ---------------------------------------------------------------------------

type insultPair struct{ insult, reply, insultEN, replyEN string }

var insultPairs = []insultPair{
	{"¡Luchas como un pastelero!", "¡Qué oportuno! Tú encajas como un merengue.",
		"You duel like a pastry cook!", "How fitting. You take hits like a meringue."},
	{"Mi loro tiene más conversación que tú.", "Normal: le copias todas las frases.",
		"My parrot makes better conversation than you.", "No wonder: you steal all his lines."},
	{"Verte me revuelve el estómago.", "Y yo que creía que era por tu colonia.",
		"The sight of you turns my stomach.", "And I thought it was your cologne."},
	{"Las multitudes se apartan cuando paso.", "Será que te huelen venir desde lejos.",
		"Crowds step aside when I walk by.", "They must smell you coming from afar."},
	{"No existe palabra para lo torpe que eres.", "Existe, pero tiene más de dos sílabas.",
		"No word exists for how clumsy you are.", "It exists, but it has over two syllables."},
	{"¡Fregaré la cubierta con tus lágrimas!", "¿Así que por fin te ascendieron a grumete?",
		"I'll mop the deck with your tears!", "So they finally promoted you to cabin boy?"},
	{"Dicen por ahí que eres un tramposo.", "De ti, en cambio, no dice nada nadie.",
		"Word is that you are a cheat.", "And about you, no word at all."},
	{"Mi ingenio es demasiado rápido para ti.", "Pues irá en otro barco: aquí no ha llegado.",
		"My wit is far too quick for you.", "Then it sails on another ship: none got here."},
}

var (
	swordStart   = pevTexts("¡En guardia, rufián!", "¡Prepárate a morder el polvo!", "¡Por mi pata de palo!")
	swordLose    = pevTexts("¡Me rindo! ¡Me rindo!", "Vale, vale... tú ganas", "¡Mi espada era de goma!")
	snowHit      = pevTexts("¡Toma bola!", "¡En toda la cara!", "¡Brrr, qué frío!", "¡Esta me la pagas!")
	snowmanLines = pevTexts("Le falta la zanahoria", "Mi muñeco tendrá sombrero", "¡El mejor muñeco de nieve!")
	juggleLines  = pevTexts("¡Tres bolas y ni una al suelo!", "¡Mirad, sin manos! Bueno, con manos", "¡Aplausos, por favor!")
	balloonLines = pevTexts("¡Un perrito de globo!", "¿Quién quiere una jirafa?", "¡Este es una espada!")
	squirtLines  = pevTexts("¡Huele mi flor!", "¡Sorpresa!")
	squirtVictim = pevTexts("¡Eh, que me mojas!", "¡Mi camisa nueva!", "¡Payaso!")
	shotLines    = pevTexts("¡Cañonazo!", "¡Toma disco!", "¡Al ángulo!")
	shotHurt     = pevTexts("¡Ay, mi diente!", "¡Que esto no es la pista!", "¡Ay, ay, ay!")
	shotOops     = pevTexts("Uy... penalti", "Eso no ha sido falta", "¡Árbitro, no he sido yo!")
)

func init() {
	for k, v := range map[string]string{
		"¡En guardia, rufián!":                              "En garde, scoundrel!",
		"¡Prepárate a morder el polvo!":                     "Prepare to bite the dust!",
		"¡Por mi pata de palo!":                             "By my wooden leg!",
		"¡Me rindo! ¡Me rindo!":                             "I give up! I give up!",
		"Vale, vale... tú ganas":                            "Fine, fine... you win",
		"¡Mi espada era de goma!":                           "My sword was made of rubber!",
		"¡Toma bola!":                                       "Snowball, take that!",
		"¡En toda la cara!":                                 "Right in the face!",
		"¡Brrr, qué frío!":                                  "Brrr, that's cold!",
		"¡Esta me la pagas!":                                "You'll pay for that one!",
		"Le falta la zanahoria":                             "It still needs the carrot",
		"Mi muñeco tendrá sombrero":                         "My snowman gets a hat",
		"¡El mejor muñeco de nieve!":                        "The best snowman ever!",
		"¡Tres bolas y ni una al suelo!":                    "Three balls and none on the floor!",
		"¡Mirad, sin manos! Bueno, con manos":               "Look, no hands! Well, with hands",
		"¡Aplausos, por favor!":                             "Applause, please!",
		"¡Un perrito de globo!":                             "A balloon doggie!",
		"¿Quién quiere una jirafa?":                         "Who wants a giraffe?",
		"¡Este es una espada!":                              "This one is a sword!",
		"¡Huele mi flor!":                                   "Smell my flower!",
		"¡Sorpresa!":                                        "Surprise!",
		"¡Eh, que me mojas!":                                "Hey, you're soaking me!",
		"¡Mi camisa nueva!":                                 "My new shirt!",
		"¡Payaso!":                                          "Clown!",
		"¡Cañonazo!":                                        "Slapshot!",
		"¡Toma disco!":                                      "Puck for you!",
		"¡Al ángulo!":                                       "Top corner!",
		"¡Ay, mi diente!":                                   "Ow, my tooth!",
		"¡Que esto no es la pista!":                         "This isn't the rink!",
		"¡Ay, ay, ay!":                                      "Ow, ow, ow!",
		"Uy... penalti":                                     "Oops... penalty",
		"Eso no ha sido falta":                              "That was no foul",
		"¡Árbitro, no he sido yo!":                          "Ref, it wasn't me!",
		"¡MEC MEC!":                                         "HONK HONK!",
		"¡Una bola de nieve gigante baja por la pista!":     "A giant snowball is rolling down the slope!",
		"La bola de nieve se ha llevado a varios invitados": "The snowball took a few guests with it",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, p := range insultPairs {
		for es, en := range map[string]string{p.insult: p.insultEN, p.reply: p.replyEN} {
			if _, ok := langDataEN[es]; !ok {
				langDataEN[es] = en
			}
		}
	}
}
