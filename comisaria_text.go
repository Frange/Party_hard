package main

// ---------------------------------------------------------------------------
// Texts and per-party tables of the COMISARÍA (comisaria.go), merged from init() like BARCELONA. The party keeps the
// internal icon "festival" of the party it replaced (saves, medals, editor key), so every table keyed by the icon uses
// it and gets the station's content here; the festival entries were removed from venuelines.go, levelhint.go,
// seats.go, partystyle.go and the newspaper (its news bank, its nouns and its level news). Tables keyed by the TITLE
// "FESTIVAL" (genres, VIP plan, footprints, ambient, party type) stay: the festival generator still exists for the
// random level of the editor.
//
// Party events (tables by icon, pe_*.go): the station keeps the ones that suit a farewell in a police yard (TV crew,
// megaphone, torch patrol, conga, eating contest of doughnuts, photo booth, granny, magician, fetch with the police
// dog) and loses the open-air festival acts (mechanical bull, sack race, mime, busker, juggler, living statue, street
// vendor, toilet queue, mosh pit, lost suitcase, hen/stag party): fewer events than the festival, so the mean of
// TestPartyEventsFrequencyPerParty does not grow.
//
// Music: "disco" (genres.go): festive and with the air of the funk of the old police series; the neighbours of the
// list (ESTADIO: pop, SKATE PARK: punk) differ. A user mp3 named "12_..." still plays here (musicplan.go: index + 1).
// ---------------------------------------------------------------------------

func init() {
	const title = comisariaTitle
	genreOfTitle[title] = "disco"
	partyTypeOfTitle[title] = "Jubilación del comisario"
	hintThemes[comIcon] = hintTheme{"Comisaría: la jubilación más corta del cuerpo", "Diez agentes de guardia: que no te vean actuar"}
	venueLines[comIcon] = []venueLine{
		{"¡Por el comisario y su pensión!", "To the chief and his pension!"},
		{"Treinta años de servicio y ni una multa", "Thirty years on duty and not one ticket"},
		{"Los dónuts vienen de la sala de pruebas", "The doughnuts come from the evidence room"},
		{"¿Esa sirena es parte de la música?", "Is that siren part of the music?"},
		{"Bailar delante de diez polis da corte", "Dancing in front of ten cops is awkward"},
		{"El comisario llora con cada discurso", "The chief cries at every speech"},
		{"No aparquéis en la plaza del comisario", "Do not park in the chief's space"},
		{"Aquí todos tenemos coartada, ¿verdad?", "We all have an alibi here, right?"},
	}
	pVenue[comIcon] = []paperTxt{
		tx("La tarta de jubilación llevaba una placa de chocolate. Nadie llegó a probarla.", "The retirement cake had a chocolate badge on it. Nobody got to taste it."),
		tx("Los coches patrulla siguieron con las luces puestas toda la noche.", "The patrol cars kept their lights flashing all night long."),
		tx("La barrera de la entrada subió y bajó sola hasta el amanecer.", "The barrier at the gate went up and down on its own until dawn."),
		tx("El discurso del comisario quedó a medias en el atril.", "The chief's speech was left half read on the lectern."),
		tx("La bandera de la comisaría siguió ondeando sobre un patio vacío.", "The station's flag kept waving over an empty yard."),
	}
	ptPlaces = append(ptPlaces,
		ptNoun{es: "garita", fem: true, en: "guard booth", theme: comIcon},
		ptNoun{es: "aparcamiento", en: "car park", theme: comIcon},
		ptNoun{es: "sala de pruebas", fem: true, en: "evidence room", theme: comIcon},
	)
	paperLevelBank[comIcon] = comisariaNews()
	seatThemes[comIcon] = seatTheme{0, [kitN]int{2, 1, 1, 0, 0, 0}, false}
	genLabels["comisaria"] = "Comisaría" // the editor's name of the generator

	for k, v := range map[string]string{
		title: "PRECINCT",
		"Jubilación del comisario: tarta, discursos y diez agentes de guardia.": "The chief retires: cake, speeches and ten officers on duty.",
		"Jubilación del comisario":                       "The chief's farewell",
		"Comisaría: la jubilación más corta del cuerpo":  "Precinct: the shortest retirement on the force",
		"Diez agentes de guardia: que no te vean actuar": "Ten officers on duty: do not let them see you",
		"Comisaría": "Precinct",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range venueLines[comIcon] {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, p := range pVenue[comIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
}

// comisariaNews: the news of the party in the newspaper (newspaper_party.go), with the same mix of needs as the others.
func comisariaNews() []paperLevelTpl {
	return []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} en el patio de la comisaría. Había venido solo a por tarta.", "{V} {C} in the yard of the precinct. Only came for the cake."),
		plv("dead", "SUCESOS", "{V} {C} junto a los coches patrulla. Diez agentes y ningún testigo.", "{V} {C} by the patrol cars. Ten officers and not one witness."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} en la jubilación del comisario. El informe lo firma él, por última vez.", "{V} stabbed at the chief's farewell. He signs the report himself, one last time."),
		plv("dead:poison", "GASTRONOMÍA", "{V} se comió un dónut de la sala de pruebas. Era una prueba.", "{V} ate a doughnut from the evidence room. It was evidence."),
		plv("dead:fire", "SUCESOS", "{V} acabó chamuscad{V.o} en la barbacoa del patio. Los bomberos llegaron antes que las salchichas.", "{V} got toasted at the yard barbecue. The firefighters arrived before the sausages."),
		plv("famousdead", "FAMOSOS", "{V} vino a despedir al comisario. Se despidió antes que él.", "{V} came to see the chief off. Left before he did."),
		plv("famous", "FAMOSOS", "{F} se hizo una foto con el comisario y su placa. El comisario la ha enmarcado.", "{F} posed with the chief and his badge. The chief has framed the photo."),
		plv("famous", "SOCIEDAD", "{F} se sentó en el coche patrulla y encendió la sirena. Tres veces.", "{F} sat in a patrol car and turned the siren on. Three times."),
		plv("guest", "TESTIGOS", "{G} jura que no ha hecho nada. Lo dijo sin que nadie le preguntara.", "{G} swears to have done nothing. Said it before anyone asked."),
		plv("vip", "ESCÁNDALO", "{^I} pidió aparcar en la plaza del comisario. Le pusieron una multa de recuerdo.", "{^I} asked to park in the chief's space. Got a souvenir parking ticket."),
		plv("vipdead", "ESQUELAS", "{^I} murió en una comisaría llena de policías. Nadie sabe cómo.", "{^I} died in a station full of police. Nobody knows how."),
		plv("police", "POLICÍA", "Llegan refuerzos a una comisaría. Los de dentro no sabían que hacían falta.", "Back-up arrives at a police station. The ones inside had no idea it was needed."),
		plv("calm", "SOCIEDAD", "Jubilación sin incidentes. El comisario dice que es lo más raro de su carrera.", "A farewell with no incidents. The chief says it is the oddest thing in his career."),
		plv("", "SOCIEDAD", "El comisario se jubila tras treinta años. Su silla ya tiene la forma exacta.", "The chief retires after thirty years. His chair has taken his exact shape."),
		plv("", "TIEMPO", "Noche despejada sobre el patio. Las sirenas ponen el relámpago.", "A clear night over the yard. The sirens supply the lightning."),
		plv("", "SUCESOS", "La barrera de la entrada baja sola a cada rato. Nadie quiere tocar el botón.", "The gate barrier keeps dropping on its own. Nobody wants to touch the button."),
		plv("", "GASTRONOMÍA", "Bufé de jubilación: café, dónuts y más dónuts. El café, de máquina.", "Retirement buffet: coffee, doughnuts and more doughnuts. Vending machine coffee."),
		plv("", "ANUNCIOS", "Se venden esposas de broma. Las llaves, por separado.", "Novelty handcuffs for sale. Keys sold separately."),
		plv("", "OBJETOS PERDIDOS", "En la garita: un silbato, una gorra y el discurso del comisario.", "In the guard booth: a whistle, a cap and the chief's speech."),
		plv("", "CULTURA", "Exposición de fotos del comisario. En todas sale de perfil.", "Photo exhibition of the chief. He is in profile in every one."),
		plv("", "VECINOS", "Los vecinos de la comisaría piden bajar la música. Nadie se atreve a denunciar.", "The neighbours ask to turn the music down. Nobody dares to report it."),
		plv("", "SALUD", "Un agente se tuerce el tobillo bailando. Se pone una multa a sí mismo.", "An officer sprains an ankle dancing. Gives himself a ticket."),
		plv("", "DEPORTES", "Carrera de sillas de oficina por el pasillo. Gana la de la recepción.", "Office chair race down the corridor. The reception chair wins."),
		plv("", "OPINIÓN", "¿Puede un policía bailar de servicio? La redacción pide un abogado.", "Can an officer dance on duty? The newsroom asks for a lawyer."),
		plv("", "MISTERIO", "Desaparece la tarta de la sala de pruebas. Sospechosos: todos.", "The cake vanishes from the evidence room. Suspects: everyone."),
		plv("", "ÚLTIMA HORA", "Se cae la emisora de la comisaría. Diez agentes se miran sin saber qué hacer.", "The station radio goes down. Ten officers stare at each other, lost."),
		plv("", "ESCÁNDALO", "Un invitado llega disfrazado de policía. Lo saludan tres agentes.", "A guest arrives dressed as a cop. Three officers salute him."),
		plv("", "CARTAS", "«Fui a denunciar un robo y acabé bailando la conga.»", "\"I went to report a theft and ended up in a conga line.\""),
		plv("", "TESTIGOS", "Un testigo jura que el perro policía llevaba gorra. La llevaba.", "A witness swears the police dog wore a cap. It did."),
		plv("", "TURISMO", "Visitas guiadas a la comisaría: el calabozo es lo más fotografiado.", "Guided tours of the precinct: the cell gets the most photos."),
		plv("", "FAUNA", "El perro policía se come el bocadillo del comisario. Lo ascienden.", "The police dog eats the chief's sandwich. It gets promoted."),
		plv("", "MÚSICA", "El DJ pincha la sintonía de una serie de polis. Todos corren a la puerta.", "The DJ plays a cop show theme. Everyone runs to the door."),
	}
}
