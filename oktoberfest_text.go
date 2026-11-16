package main

// ---------------------------------------------------------------------------
// Texts and per-party tables of the OKTOBERFEZT (oktoberfest.go), merged from init() like the other new parties. The
// internal icon is "cake" (oktoIcon: the party took the place of the FIESTA DE CUMPLEAÑOS). The title is the same in Spanish and in English (a proper name with one letter changed).
//
// Party events (tables by icon, pe_*.go): the tent joins the ones that suit a beer tent: the waiter with the tray of
// glasses, the conga, the eating contest (pretzels), the megaphone and the photo booth; the host's toast and the
// drinking contest need only a bar (partyTraits); the surprise birthday (pe_cumple.go) comes here too. The birthday's
// entries that do not suit a beer tent (mirror ball, clowns, magician, painter, cloth tables, explosive cake, cone
// hats, musical chairs, fetch, granny, sleeping guard, lost suitcase, TV crew, booth) were removed from their tables.
// Kept OUT on purpose so the campaign mean of TestPartyEventsFrequencyPerParty stays <= 4.45 (it was 4.42 with the
// birthday; 4.43 now): the fist fight (pe_pelea.go, it repeats every 1.5-2.5 min), the wave and the pogo.
// ---------------------------------------------------------------------------

func init() {
	const title = oktoberTitle
	genreOfTitle[title] = "polka"
	genreTable["polka"] = genreInfo{"country", "Música: Polka", false, 112, 104, 120} // the boom-chick of the country synth
	genreKeyShort["polka"] = "Polka"                                                  // the list says Polka, not Country
	genreAliases["polka"] = "polka"                                                   // "24_oktoberfezt_polka.mp3" names its style (musicplan.go)
	partyTypeOfTitle[title] = "Fiesta de la cerveza bávara"
	hintThemes[oktoIcon] = hintTheme{"Oktoberfezt: jarras, polka y cuero", "Todos van de bávaros: tú no pegas ni con cola"}
	venueLines[oktoIcon] = []venueLine{
		{"¡Prosit! ¡Otra ronda de jarras!", "Prost! Another round of steins!"},
		{"Los pantalones de cuero no se lavan", "Leather shorts do not go in the wash"},
		{"El pretzel es más grande que mi cabeza", "That pretzel is bigger than my head"},
		{"La tuba lleva tres horas sin parar", "The tuba has not stopped for three hours"},
		{"Esta salchicha mide un metro", "This sausage is a metre long"},
		{"Bailar polka encima de la mesa, claro", "Dancing polka on the table, of course"},
	}
	pVenue[oktoIcon] = []paperTxt{
		tx("La banda tocó la misma polca once veces. Nadie se quejó.", "The band played the same polka eleven times. Nobody complained."),
		tx("Los pretzels se acabaron antes que las jarras.", "The pretzels ran out before the steins did."),
		tx("La noria giró toda la noche con un solo pasajero dormido.", "The ferris wheel turned all night with one sleeping passenger."),
		tx("En la carpa quedaron cuarenta sombreros tiroleses sin dueño.", "Forty Tyrolean hats were left in the tent with no owner."),
		tx("El corazón de jengibre más grande acabó en la tuba.", "The biggest gingerbread heart ended up inside the tuba."),
	}
	ptPlaces = append(ptPlaces,
		ptNoun{es: "carpa cervecera", fem: true, en: "beer tent", theme: oktoIcon},
		ptNoun{es: "puesto de salchichas", en: "sausage stall", theme: oktoIcon},
		ptNoun{es: "tarima de baile", fem: true, en: "dance platform", theme: oktoIcon},
	)
	paperLevelBank[oktoIcon] = oktoberNews()
	seatThemes[oktoIcon] = seatTheme{0, [kitN]int{1, 0, 2, 0, 0, 0}, false} // a café table and two benches on the fairground
	for _, m := range []map[string]bool{congaIcons, eatIcons, megaIcons, waitersIcons, photoIcons} {
		m[oktoIcon] = true
	}

	for k, v := range map[string]string{
		title: title,
		"Carpa bávara: jarras, polka y pantalones de cuero.": "Bavarian tent: steins, polka and leather shorts.",
		"Fiesta de la cerveza bávara":                        "Bavarian beer festival",
		"Oktoberfezt: jarras, polka y cuero":                 "Oktoberfezt: steins, polka and leather",
		"Todos van de bávaros: tú no pegas ni con cola":      "Everyone is in Bavarian dress: you stand out",
		"Música: Polka": "Music: Polka",
		"Polka":         "Polka",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range venueLines[oktoIcon] {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, p := range paperLevelBank[oktoIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
	for _, p := range pVenue[oktoIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
}

// genreKeyShort: the one-word genre of the party list for a genre key whose synth is another style's (genreName,
// partytypes.go): the OKTOBERFEZT plays its polka on the country synth but the list says "Polka".
var genreKeyShort = map[string]string{}

func oktoberNews() []paperLevelTpl {
	return []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} en la carpa. Se fue entre polcas y sin pagar la jarra.", "{V} {C} in the tent. Left amid polkas and without paying for the stein."),
		plv("dead", "SUCESOS", "{V} {C} bajo una mesa larga. Nadie lo vio: todos cantaban.", "{V} {C} under a long table. Nobody saw: everybody was singing."),
		plv("dead:knife", "SUCESOS", "Apuñalan a {V} junto a los barriles. La espuma ocultó el resto.", "{V} stabbed by the barrels. The foam hid the rest."),
		plv("dead:poison", "GASTRONOMÍA", "{V} bebió de la jarra equivocada. Era la del vecino, y estaba aliñada.", "{V} drank from the wrong stein. The neighbour's, and it was spiked."),
		plv("dead:fire", "SUCESOS", "{V} acabó chamuscad{V.o} junto a la parrilla de salchichas.", "{V} got toasted next to the sausage grill."),
		plv("famousdead", "FAMOSOS", "{V} vino a brindar. Brindó una vez.", "{V} came to raise a glass. Raised it once."),
		plv("famous", "FAMOSOS", "{F} posó con una jarra de litro y un sombrero con pluma.", "{F} posed with a litre stein and a feathered hat."),
		plv("guest", "TESTIGOS", "{G} jura que vio algo. Eso o la quinta jarra.", "{G} swears to have seen something. That or the fifth stein."),
		plv("police", "POLICÍA", "La policía llega a la carpa y la banda toca más fuerte.", "Police arrive at the tent and the band plays louder."),
		plv("calm", "SOCIEDAD", "Fiesta sin incidentes: solo un sombrero en la tuba.", "A party with no incidents: just one hat inside the tuba."),
		plv("", "GASTRONOMÍA", "Récord de pretzels: ni uno para el que llegó tarde.", "Pretzel record: none left for the late arrival."),
		plv("", "MÚSICA", "La banda pide una polca más. Lleva pidiéndola desde las seis.", "The band asks for one more polka. It has been asking since six."),
		plv("", "SOCIEDAD", "Corazones de jengibre con mensaje: la mitad dice \"te quiero\", la otra mitad \"prosit\".", "Gingerbread hearts with messages: half say \"I love you\", half say \"prost\"."),
		plv("", "TIEMPO", "Tarde cálida sobre la feria. La noria brilla.", "A warm afternoon over the fair. The wheel glows."),
		plv("", "VECINOS", "Los vecinos piden bajar la tuba. La tuba no entiende.", "The neighbours ask for the tuba to be turned down. The tuba does not understand."),
		plv("", "ANUNCIOS", "Se vende sombrero tirolés, con pluma y algo de cerveza.", "Tyrolean hat for sale, feather and some beer included."),
		plv("dead:blast", "SUCESOS", "{V} saltó por los aires junto a los barriles. La espuma llegó a la noria.", "{V} was blown sky-high by the barrels. The foam reached the ferris wheel."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} con el cuchillo del codillo. El codillo, intacto.", "{V} stabbed with the pork knuckle knife. The knuckle is untouched."),
		plv("famous", "SOCIEDAD", "{F} bailó la polca encima de una mesa larga. La mesa pide vacaciones.", "{F} danced the polka on a long table. The table wants a holiday."),
		plv("guest", "TESTIGOS", "{G} confundió la tuba con un barril y pidió que se la rellenaran.", "{G} took the tuba for a barrel and asked for a refill."),
		plv("vip", "ESCÁNDALO", "{^I} exigió una jarra de oro. Le dieron una de litro y una pajita.", "{^I} demanded a golden stein. Got a litre one and a straw."),
		plv("vipdead", "ESQUELAS", "{^I} murió en la carpa con el sombrero puesto. La pluma sigue en pie.", "{^I} died in the tent with the hat on. The feather still stands."),
		plv("police", "POLICÍA", "Los agentes piden una salchicha cada uno antes de tomar declaración.", "The officers ask for one sausage each before taking statements."),
		plv("calm", "SOCIEDAD", "Noche tranquila en la carpa. Solo se rompieron nueve jarras y un banco.", "A quiet night in the tent. Only nine steins and one bench were broken."),
		plv("", "DEPORTES", "Concurso de levantar jarras: el ganador sujetó doce. Luego, ninguna.", "Stein-holding contest: the winner held twelve. Then none."),
		plv("", "OBJETOS PERDIDOS", "En la carpa: un tirante verde, media trenza y un pretzel mordido.", "In the tent: one green brace, half a plait and a bitten pretzel."),
		plv("", "SALUD", "Los médicos recuerdan que el pretzel no es una verdura.", "Doctors remind everyone that a pretzel is not a vegetable."),
		plv("", "OPINIÓN", "¿Pantalón de cuero en verano? Columnista sudoroso dice que sí.", "Leather shorts in summer? A sweaty columnist says yes."),
		plv("", "MISTERIO", "Nadie sabe quién pidió la última ronda. Todos la bebieron igual.", "Nobody knows who ordered the last round. Everyone drank it anyway."),
		plv("", "ÚLTIMA HORA", "Se acaba la cerveza de barril. Abren otro barril. Falsa alarma.", "The draught beer runs out. They open another barrel. False alarm."),
		plv("", "CARTAS", "«Pedí una jarra pequeña. Aquí lo pequeño es un litro.»", "\"I asked for a small stein. Here small means a litre.\""),
		plv("", "CULTURA", "La banda estrena una polca nueva. Suena igual que las otras once.", "The band premieres a new polka. It sounds like the other eleven."),
		plv("", "SOCIEDAD", "La noria se para arriba con dos novios y una jarra. Nadie tiene prisa.", "The ferris wheel stops at the top with a couple and a stein. Nobody is in a hurry."),
		plv("", "SOCIEDAD", "Alguien baila sobre una mesa larga. La mesa aguanta; el pretzel, no.", "Somebody dances on a long table. The table holds; the pretzel does not."),
	}
}
