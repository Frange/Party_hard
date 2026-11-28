package game

// ---------------------------------------------------------------------------
// Texts and per-party tables of the two bonus parties WALLY and ALL AGAINST YOU (bonus_play.go), merged from init() as
// maze_text.go does: the songs, the party type, the venue lines, the hint, the paper names, front pages and news. Every
// Spanish text has its English twin next to it. (The objectives are in bonus_parties.go.)
// ---------------------------------------------------------------------------

func init() {
	themeRecipes[wallyIcon] = [3]thRecipe{
		{name: "¿Dónde está?", bpm: 112, meter: 4, tonic: "C", mode: "major", progA: "1 5 6 4", progB: "1 4 5 5",
			lead: "marimba", lead2: "flute", busy: 1, comp: "epiano", compPat: "comp", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, seed: 3801},
		{name: "Todos igual", bpm: 100, meter: 4, tonic: "G", mode: "dorian", progA: "1 4 1 5", progB: "6 4 1 5",
			lead: "celesta", lead2: "choir", busy: 0, comp: "strings", compPat: "arp8", pad: "pad", bass: "synbass", bassPat: "root", groove: "spacey", seed: 3802},
		{name: "¡Ese no es el mismo!", bpm: 132, meter: 4, tonic: "D", mode: "minor", progA: "1 6 4 5", progB: "3 6 4 5",
			lead: "brass", lead2: "strings", busy: 2, comp: "strings", compPat: "arp16", bass: "ebass", bassPat: "gallop", groove: "epic", seed: 3803},
	}
	themeRecipes[huntedIcon] = [3]thRecipe{
		{name: "Pasos a tu espalda", bpm: 118, meter: 4, tonic: "E", mode: "minor", progA: "1 6 4 5", progB: "3 6 4 5",
			lead: "theremin", lead2: "strings", busy: 1, comp: "strings", compPat: "arp8", bass: "ebass", bassPat: "walk", groove: "swing", swing: 1, seed: 3811},
		{name: "Todo el mundo en contra", bpm: 92, meter: 4, tonic: "A", mode: "harm", progA: "1 4 1 5", progB: "6 4 1 5",
			lead: "choir", lead2: "celesta", busy: 0, comp: "epiano", compPat: "comp", pad: "pad", bass: "synbass", bassPat: "root", groove: "spacey", fx: "U", seed: 3812},
		{name: "¡Que vienen!", bpm: 144, meter: 4, tonic: "B", mode: "minor", progA: "1 4 6 5", progB: "6 4 5 5",
			lead: "brass", lead2: "strings", busy: 2, comp: "strings", compPat: "arp16", bass: "ebass", bassPat: "gallop", groove: "epic", seed: 3813},
	}
	themeRecipes[royaleIcon] = [3]thRecipe{
		{name: "Último en pie", bpm: 128, meter: 4, tonic: "A", mode: "minor", progA: "1 6 4 5", progB: "3 6 4 5",
			lead: "brass", lead2: "strings", busy: 2, comp: "strings", compPat: "arp16", bass: "ebass", bassPat: "gallop", groove: "epic", seed: 3821},
		{name: "Seiscientos y uno", bpm: 104, meter: 4, tonic: "E", mode: "dorian", progA: "1 4 1 5", progB: "6 4 1 5",
			lead: "theremin", lead2: "choir", busy: 1, comp: "epiano", compPat: "comp", pad: "pad", bass: "synbass", bassPat: "root", groove: "spacey", seed: 3822},
		{name: "¡Que se pelean!", bpm: 140, meter: 4, tonic: "D", mode: "harm", progA: "1 4 6 5", progB: "6 4 5 5",
			lead: "celesta", lead2: "brass", busy: 2, comp: "strings", compPat: "arp8", bass: "ebass", bassPat: "walk", groove: "swing", swing: 1, seed: 3823},
	}
	partyTypeOfTitle[royaleTitle] = "Fiesta a puñetazos"
	genreOfTitle[royaleTitle] = "rock"
	genLabels["royale"] = "Battle Royal"
	paperPlaces[royaleIcon] = paperPlaceInfo{"BATTLE ROYAL", "BATTLE ROYAL", "el Battle Royal", "the Battle Royal"}
	hintThemes[royaleIcon] = hintTheme{"Battle Royal: sé el último en pie", "Deja que se peleen entre ellos y remata"}
	venueLines[royaleIcon] = []venueLine{
		{"¡Aquí solo puede quedar uno!", "Only one can be left standing here!"},
		{"Yo me quedo en una esquina, que es más seguro", "I will stay in a corner, it is safer"},
		{"¿Eso era mi pie o el tuyo?", "Was that my foot or yours?"},
		{"Somos seiscientos y ninguno es amigo", "Six hundred of us, no friends"},
		{"Perdón por el codazo. Bueno, no", "Sorry for the elbow. Well, not really"},
		{"¡Que alguien llame a... nadie, no viene nadie!", "Somebody call... nobody, nobody is coming!"},
	}
	paperLevelBank[royaleIcon] = bonusNews("BATTLE ROYAL", "BATTLE ROYAL", "el Battle Royal", "the Battle Royal")
	paperFrontBank[royaleIcon] = bonusFront("EL BATTLE ROYAL", "THE BATTLE ROYAL")
	for k, v := range map[string]string{
		"Fiesta a puñetazos": "Punch-up party", "Battle Royal": "Battle Royal",
		"Battle Royal: sé el último en pie":       "Battle Royal: be the last one standing",
		"Deja que se peleen entre ellos y remata": "Let them fight each other and finish them",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range venueLines[royaleIcon] {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, p := range paperLevelBank[royaleIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
	murfxTipIcon = append(murfxTipIcon, wallyIcon, huntedIcon, royaleIcon)
	murfxTipTxt = append(murfxTipTxt,
		[2]string{"Todos iguales, menos uno. Mira de cerca.", "All alike but one. Look closely."},
		[2]string{"Hoy te quiere todo el mundo. Para mal.", "Everybody wants you today. Not in a good way."},
		[2]string{"De seiscientos, solo uno sale. Espera.", "Of 600, only one leaves. Wait."})
	partyTypeOfTitle[wallyTitle] = "Fiesta de disfraces iguales"
	partyTypeOfTitle[huntedTitle] = "Fiesta de linchamiento"
	genreOfTitle[wallyTitle] = "pop"
	genreOfTitle[huntedTitle] = "orquestal"
	genLabels["wally"] = "Encuentra al distinto"
	genLabels["hunted"] = "Todos contra ti"
	paperPlaces[wallyIcon] = paperPlaceInfo{"ENCUENTRA AL DISTINTO", "FIND THE ODD ONE", "los Iguales", "the Lookalikes"}
	paperPlaces[huntedIcon] = paperPlaceInfo{"TODOS CONTRA TI", "ALL AGAINST YOU", "la Cacería", "the Hunt"}
	hintThemes[wallyIcon] = hintTheme{"Encuentra al distinto: solo él muere", "Fíjate en los detalles: pies, cabeza, cara"}
	hintThemes[huntedIcon] = hintTheme{"Todos contra ti: sobrevive y mátalos", "Usa los muros para romper su vista"}
	venueLines[wallyIcon] = []venueLine{
		{"¿No nos hemos visto antes? A todos?", "Haven't we met before? All of us?"},
		{"Qué casualidad que vayamos iguales", "What a coincidence we all dress alike"},
		{"Yo juraría que antes éramos más distintos", "I swear we used to be more different"},
		{"Cuidado, que aquí hay uno que no es igual", "Careful, one of us is not the same"},
		{"Tengo el mismo sombrero que todos. ¡Genial!", "I have the same hat as everybody. Great!"},
		{"Me han pegado y no me ha dolido. Raro", "Somebody hit me and it did not hurt. Weird"},
	}
	venueLines[huntedIcon] = []venueLine{
		{"¡Ahí está! ¡A por él!", "There he is! Get him!"},
		{"Nos ha tocado el invitado malo", "We got the bad guest"},
		{"¡Que no escape! ¡Rodeadlo!", "Do not let him escape! Surround him!"},
		{"Yo le hago la zancadilla y vosotros el resto", "I trip him, you do the rest"},
		{"Esto sí que es unión de invitados", "Now this is guest solidarity"},
		{"¡Detrás del muro! ¡Se esconde!", "Behind the wall! He is hiding!"},
	}
	paperLevelBank[wallyIcon] = bonusNews("IGUALES", "LOOKALIKES", "la fiesta de los iguales", "the party of lookalikes")
	paperLevelBank[huntedIcon] = bonusNews("CACERÍA", "HUNT", "la fiesta de los furiosos", "the party of the angry")
	paperFrontBank[wallyIcon] = bonusFront("EL DISTINTO", "THE ODD ONE")
	paperFrontBank[huntedIcon] = bonusFront("TODOS CONTRA TI", "ALL AGAINST YOU")
	for k, v := range map[string]string{
		"Todos van igual menos uno. Encuentra al distinto y mátalo.":     "Everybody looks alike but one. Find the odd one and kill him.",
		"Todos los invitados van a por ti. Sobrevive y mátalos a todos.": "Every guest is after you. Survive and kill them all.",
		"Fiesta de disfraces iguales":                                    "Party of identical costumes",
		"Fiesta de linchamiento":                                         "Lynching party",
		"Encuentra al distinto":                                          "Find the odd one",
		"Todos contra ti":                                                "All against you",
		"Encuentra al distinto: solo él muere":                           "Find the odd one: only he dies",
		"Fíjate en los detalles: pies, cabeza, cara":                     "Look at the details: feet, head, face",
		"Todos contra ti: sobrevive y mátalos":                           "All against you: survive and kill them",
		"Usa los muros para romper su vista":                             "Use the walls to break their sight",
		"Todos iguales, menos uno. Mira de cerca.":                       "All alike but one. Look closely.",
		"Hoy te quiere todo el mundo. Para mal.":                         "Everybody wants you today. Not in a good way.",
		"Ojo de lince":                                                   "Eagle eye",
		"Encuentra al distinto antes de 1:30":                            "Find the odd one before 1:30",
		"Todos van igual menos uno":                                      "Everybody looks alike but one",
		"Mira de cerca: un detalle es distinto":                          "Look closely: one detail differs",
		"Última en pie":                                                  "Last one standing",
		"Gana el Battle Royal antes de 5:00":                             "Win the Battle Royal before 5:00",
		"Un montón de gente se pelea entre sí":                           "A huge crowd fights each other",
		"Deja que se maten entre ellos":                                  "Let them kill each other",
		"Cazador cazado":                                                 "Hunter hunted",
		"Sobrevive y gana antes de 6:00":                                 "Survive and win before 6:00",
		"Todos los invitados van a por ti":                               "Every guest is out to get you",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range append(append([]venueLine{}, venueLines[wallyIcon]...), venueLines[huntedIcon]...) {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, ic := range []string{wallyIcon, huntedIcon} {
		for _, p := range paperLevelBank[ic] {
			if _, ok := langDataEN[p.es]; !ok {
				langDataEN[p.es] = p.en
			}
		}
	}
}

func bonusNews(pre, preEn, es, en string) []paperLevelTpl {
	es, en = "la fiesta", "the party" // (the name of the party is the prefix of every line: keeps them short)
	out := []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} en "+es+". Nadie lo reconoció: iba igual que todos.", "{V} {C} at "+en+". Nobody recognised "+"{V.him}: dressed like everybody."),
		plv("dead", "SUCESOS", "{V} {C} y los demás siguen como si nada.", "{V} {C} and the rest carry on as if nothing happened."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} en "+es+". Cientos de sospechosos, todos iguales.", "{V} stabbed at "+en+". Dozens of suspects, all alike."),
		plv("dead:poison", "GASTRONOMÍA", "{V} bebió de la copa equivocada en "+es+".", "{V} drank from the wrong glass at "+en+"."),
		plv("dead:fire", "SUCESOS", "{V} acabó chamuscad{V.o} en "+es+". Los demás, ni se inmutaron.", "{V} got singed at "+en+". The others did not even flinch."),
		plv("famousdead", "FAMOSOS", "{V} se unió a "+es+" y no salió en las fotos.", "{V} joined "+en+" and did not make the photos."),
		plv("famous", "FAMOSOS", "{F} acude a "+es+". Pasó desapercibid{F.o}.", "{F} attends "+en+". Went unnoticed."),
		plv("famous", "SOCIEDAD", "{F} asegura que reconoce a todos. Se equivoca en todos.", "{F} claims to recognise everybody. Wrong about all of them."),
		plv("guest", "TESTIGOS", "{G} jura que vio algo raro en "+es+". Los demás, no.", "{G} swears to have seen something odd at "+en+". The others did not."),
		plv("vip", "ESCÁNDALO", "{^I} exige un traje distinto. Le dan el de todos.", "{^I} demands a different outfit. Gets the same as everybody."),
		plv("vipdead", "ESQUELAS", "{^I} murió con el mismo traje que el resto. Qué tristeza.", "{^I} died in the same outfit as everyone. How sad."),
		plv("police", "POLICÍA", "La policía no sabe a quién buscar: todos van iguales.", "The police do not know whom to look for: everybody looks alike."),
		plv("calm", "SOCIEDAD", "Fiesta sin incidentes en "+es+". Todos felices y parecidos.", "A party with no incidents at "+en+". Everybody happy and alike."),
		plv("", "MODA", "La moda de otoño: lo mismo que el año pasado, pero todos a la vez.", "Autumn fashion: the same as last year, but all at once."),
		plv("", "OPINIÓN", "¿Quién es el que sobra? Columna de opinión de un invitado confundido.", "Who is the odd one out? Opinion column by a confused guest."),
		plv("", "ANUNCIOS", "Se vende zapato suelto. Pregunte a cualquier invitado.", "Single shoe for sale. Ask any guest."),
		plv("", "CULTURA", "Exposición de retratos de grupo: nadie sabe cuál es cuál.", "Group portrait exhibition: nobody knows which is which."),
		plv("", "MÚSICA", "El DJ dedica una canción a «todos esos tan iguales».", "The DJ dedicates a song to \"all those so alike\"."),
		plv("", "OBJETOS PERDIDOS", "Encontrado un sombrero. Lo reclaman ciento diez personas.", "A hat was found. A hundred and ten people claim it."),
		plv("", "VECINOS", "Los vecinos de "+es+" piden que los gritos cesen antes de las once.", "The neighbours of "+en+" ask that the screaming stop before eleven."),
		plv("", "SALUD", "Varios invitados sufren de confusión de identidad. Es contagioso.", "Several guests suffer identity confusion. It is contagious."),
		plv("", "TESTIGOS", "Un testigo afirma que uno llevaba un detalle distinto. Pocos le creen.", "A witness says one wore a different detail. Few believe him."),
		plv("", "TIEMPO", "Cielo despejado y gente idéntica. Se esperan chubascos de sangre.", "Clear skies and identical people. Showers of blood expected."),
		plv("", "DEPORTES", "Partido de «quién es quién» con 65 jugadores. Sin ganador.", "Match of \"guess who\" with 65 players. No winner."),
		plv("", "MODA", "Se lleva el look único: cientos de invitados idénticos en la misma pista.", "The unique look is in: hundreds of identical guests on the same floor."),
		plv("", "ECONOMÍA", "Suben las entradas. Los asistentes, en cambio, bajan a ritmo constante.", "Ticket prices rise. Attendance, on the other hand, drops steadily."),
		plv("", "HORÓSCOPO", "Hoy los astros recomiendan no fiarse de nadie, ni de ti mismo.", "Today the stars advise trusting nobody, not even yourself."),
		plv("", "GASTRONOMÍA", "Receta de hoy: canapés sin reclamaciones. Ingrediente secreto: silencio.", "Today's recipe: canapes with no complaints. Secret ingredient: silence."),
		plv("", "TRÁFICO", "Atasco a la salida: todos quieren irse antes de que acabe la fiesta.", "Traffic jam at the exit: everybody wants to leave before the party ends."),
		plv("", "CARTAS", "«Fui a bailar y ahora tengo muchas preguntas y un zapato menos.»", "\"I went to dance and now I have many questions and one shoe less.\""),
		plv("", "SOCIEDAD", "La anfitriona pide disculpas por la decoración y por lo demás.", "The hostess apologises for the decor and for everything else."),
		plv("", "MISTERIO", "Una aplicación promete reconocer a cualquiera. Fracasa con todos.", "An app promises to recognise anybody. Fails with everybody."),
		plv("", "DEPORTES", "Se calienta el ambiente: el árbitro desaparece a mitad del primer tiempo.", "Things heat up: the referee vanishes halfway through the first half."),
	}
	for i := range out {
		out[i].es = pre + ": " + out[i].es
		out[i].en = preEn + ": " + out[i].en
	}
	return out
}

func bonusFront(es, en string) []paperFrontTpl {
	return []paperFrontTpl{
		pfr("", es+": ENTRARON {N} Y TODOS ERAN IGUALES", "Nadie sabe quién es quién. La policía tampoco.",
			en+": {N} WENT IN AND ALL WERE ALIKE", "Nobody knows who is who. Neither do the police."),
		pfr("", es+" EN LA PORTADA DE HOY", "La fiesta más comentada del año, por motivos inexplicables.",
			en+" ON TODAY'S FRONT PAGE", "The most talked-about party of the year, for unexplained reasons."),
		pfr("calm", es+" SIN BAJAS: LA CALMA ANTES DE LA TORMENTA", "{G} asegura que no ha pasado nada. Se le nota nervioso.",
			en+", NO DEATHS: THE CALM BEFORE THE STORM", "{G} insists nothing happened. Looks nervous."),
		pfr("many", es+": {N} BAJAS Y NADIE SE ACUERDA DE NADA", "Los testigos solo recuerdan caras iguales.",
			en+": {N} DOWN AND NOBODY REMEMBERS A THING", "The witnesses only remember identical faces."),
		pfr("famousdead", "{V} MUERE EN "+es, "Pasó desapercibid{V.o} hasta el último momento.",
			"{V} DIES AT "+en, "Went unnoticed until the last moment."),
		pfr("police", "LA POLICÍA LLEGA A "+es+" Y SE QUEDA PERPLEJA", "Tardaron una hora en saber a quién preguntar.",
			"POLICE ARRIVE AT "+en+" AND ARE PUZZLED", "It took an hour to know whom to ask."),
		pfr("unseen", "NADIE VIO NADA EN "+es, "{N} bajas y todos los testigos dicen lo mismo.",
			"NOBODY SAW A THING AT "+en, "{N} down and all the witnesses say the same."),
		pfr("medal", "EL ASESINO DE "+es+" GANA UNA MEDALLA", "Objetivo cumplido, dicen. Nadie sabe cuál era.",
			"THE KILLER OF "+en+" WINS A MEDAL", "Objective met, they say. Nobody knows which."),
	}
}
