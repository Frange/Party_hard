package game

// ---------------------------------------------------------------------------
// Texts and per-party tables of the LABERINTONTO (maze_level.go, maze_play.go), merged from init(): the name (the same in
// both languages: it is a proper name), the party type, the genre, the venue lines, the hint, the objective, the names the
// paper uses, the front pages and the news. Every Spanish text has its English twin next to it.
// ---------------------------------------------------------------------------

func init() {
	// three songs of its own (themesongs.go reads themeRecipes from its init, which runs after this one): suspense in the hedges
	themeRecipes[mazeIcon] = [3]thRecipe{
		{name: "Pasos entre setos", bpm: 96, meter: 4, tonic: "D", mode: "minor", progA: "1 6 4 5", progB: "3 6 4 5",
			lead: "celesta", lead2: "flute", busy: 1, comp: "strings", compPat: "arp8", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, seed: 3701},
		{name: "Niebla en el seto", bpm: 84, meter: 4, tonic: "A", mode: "dorian", progA: "1 4 1 5", progB: "6 4 1 5",
			lead: "theremin", lead2: "choir", busy: 0, comp: "epiano", compPat: "comp", pad: "pad", bass: "synbass", bassPat: "root", groove: "spacey", fx: "U", seed: 3702},
		{name: "¡Que se escapa por el laberinto!", bpm: 138, meter: 4, tonic: "E", mode: "harm", progA: "1 4 6 5", progB: "6 4 5 5",
			lead: "brass", lead2: "strings", busy: 2, comp: "strings", compPat: "arp16", bass: "ebass", bassPat: "gallop", groove: "epic", seed: 3703},
	}
	murfxTipIcon = append(murfxTipIcon, mazeIcon) // Murrey's advice on the way in (murfx_tips.go; it is read by icon)
	murfxTipTxt = append(murfxTipTxt, [2]string{"En el laberinto, nadie te espera. Todos sí.", "In the maze, nobody waits. They all do."})
	partyTypeOfTitle[mazeTitle] = "Fiesta en el laberinto"
	genreOfTitle[mazeTitle] = "orquestal"
	genLabels["maze"] = "Laberintonto" // the editor's name of the generator
	paperPlaces[mazeIcon] = paperPlaceInfo{"LABERINTONTO", "LABERINTONTO", "el Laberintonto", "the Laberintonto"}
	hintThemes[mazeIcon] = hintTheme{"Laberintonto: mata al DJ de la salida", "Todos van a por ti: usa esquinas y atajos"}
	venueLines[mazeIcon] = []venueLine{
		{"¿Alguien tiene un mapa? Yo tengo hambre", "Anyone got a map? I have a snack, no map"},
		{"Juraría que por aquí ya pasé tres veces", "I swear I have passed here three times"},
		{"Los setos susurran. Y no son educados", "The hedges whisper. And they are not polite"},
		{"¡Tú, el del cuchillo! ¡Ven aquí!", "You, the one with the knife! Come here!"},
		{"Mi GPS dice: gire a la izquierda. Siempre", "My GPS says: turn left. Always"},
		{"Aquí el DJ no se oye, solo se teme", "Here the DJ is not heard, just feared"},
		{"Este atajo parece un seto con ambiciones", "This shortcut looks like a hedge with ambitions"},
		{"Llevo desde ayer buscando los aseos", "Looking for the toilets since yesterday"},
	}
	paperLevelBank[mazeIcon] = mazeNews()
	paperFrontBank[mazeIcon] = mazeFront()
	for k, v := range map[string]string{
		mazeTitle: mazeTitle,
		"Setos, niebla y todo el mundo contra ti. Mata al DJ de la salida.": "Hedges, fog and everyone against you. Kill the DJ at the exit.",
		"Fiesta en el laberinto":                          "Maze party",
		"Laberintonto":                                    "Laberintonto",
		"Laberintonto: mata al DJ de la salida":           "Laberintonto: kill the DJ at the exit",
		"Todos van a por ti: usa esquinas y atajos":       "Everybody is after you: use corners and shortcuts",
		"Se oyen pasos detrás de los setos...":            "Footsteps behind the hedges...",
		"¡El DJ ha dado la alarma!":                       "The DJ has raised the alarm!",
		"¡El DJ aguanta! Sigue dándole":                   "The DJ takes it! Keep hitting him",
		"Se ha abierto un atajo entre los setos":          "A shortcut has opened between the hedges",
		"¡Linterna! Ves mucho más lejos un rato":          "Flashlight! You see much farther for a while",
		"Botiquín: un corazón más":                        "Medikit: one more heart",
		"Los invitados te han acorralado en el laberinto": "The guests have cornered you in the maze",
		"Atajos":                        "Shortcuts",
		"Abre 2 atajos entre los setos": "Open 2 shortcuts in the hedges",
		"Tres setos-puerta: caen al matar su manada": "Three door hedges: they fall with their pack",
		"Mata a los 4 que vigilan un seto-puerta":    "Kill the 4 who guard a door hedge",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range venueLines[mazeIcon] {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, p := range paperLevelBank[mazeIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
	levelObjectives = append(levelObjectives, levelObjective{
		key: mazeIcon, id: "maze_shortcuts",
		name:    [2]string{"Atajos", "Shortcuts"},
		goal:    [2]string{"Abre 2 atajos entre los setos", "Open 2 shortcuts in the hedges"},
		special: [2]string{"Tres setos-puerta: caen al matar su manada", "Three door hedges: they fall with their pack"},
		tip:     [2]string{"Mata a los 4 que vigilan un seto-puerta", "Kill the 4 who guard a door hedge"},
		kind:    rkCount, need: 2,
		progress: func(g *Game) int { return g.mazeGatesOpen() },
	})
}

// mazeGatesOpen: how many gates the players have opened (the objective of the party).
func (g *Game) mazeGatesOpen() int {
	if g.maze == nil {
		return 0
	}
	n := 0
	for _, gt := range g.maze.gates {
		if gt.open {
			n++
		}
	}
	return n
}

func mazeFront() []paperFrontTpl {
	return []paperFrontTpl{
		pfr("", "LABERINTONTO: ENTRARON {N} Y NADIE SABE POR DÓNDE SALIR", "El seto no da pistas. El DJ, tampoco. Los GPS se han declarado en huelga.",
			"LABERINTONTO: {N} WENT IN AND NOBODY KNOWS THE WAY OUT", "The hedge gives no hints. Neither does the DJ. The GPS devices have gone on strike."),
		pfr("", "EL LABERINTONTO ESTRENA SETOS Y LES SALE UN DÍA MUY LARGO", "Los jardineros juran que ayer el pasillo giraba a la derecha.",
			"THE LABERINTONTO UNVEILS NEW HEDGES AND IT IS A VERY LONG DAY", "The gardeners swear the corridor turned right yesterday."),
		pfr("calm", "LABERINTONTO SIN BAJAS: TODOS DANDO VUELTAS EN EL MISMO SITIO", "{G} asegura que ha visto la salida. Era el mismo seto de siempre.",
			"LABERINTONTO, NO DEATHS: EVERYBODY GOING ROUND IN CIRCLES", "{G} says the exit was in sight. It was the same old hedge."),
		pfr("many", "EL LABERINTONTO SE VACÍA: {N} BAJAS Y LOS SETOS, INTACTOS", "El jardinero solo lamenta las pisadas en el césped. Del resto, ni palabra.",
			"THE LABERINTONTO EMPTIES: {N} DOWN AND THE HEDGES UNTOUCHED", "The gardener only regrets the footprints on the lawn. Nothing about the rest."),
		pfr("famousdead", "{V} SE PERDIÓ EN EL LABERINTONTO PARA SIEMPRE", "Lo buscaron dos horas. Lo encontraron enseguida; estaba donde no miraban.",
			"{V} GOT LOST IN THE LABERINTONTO FOR GOOD", "They searched two hours. Found {V.him} soon enough, right where nobody looked."),
		pfr("police", "LA POLICÍA ENTRA EN EL LABERINTONTO Y SALE POR LA ENTRADA", "Tardaron cuatro horas en dar la vuelta. Cuentan que el seto los miraba.",
			"POLICE ENTER THE LABERINTONTO AND LEAVE BY THE ENTRANCE", "It took four hours to turn round. They say the hedge was watching them."),
		pfr("unseen", "NADIE VIO NADA EN EL LABERINTONTO: LA NIEBLA NO AYUDÓ", "{N} bajas y los testigos solo recuerdan setos. Y más setos.",
			"NOBODY SAW A THING IN THE LABERINTONTO: THE FOG DID NOT HELP", "{N} down and the witnesses only remember hedges. And more hedges."),
		pfr("medal", "EL ASESINO DEL LABERINTONTO ENCUENTRA LA SALIDA Y UNA MEDALLA", "Objetivo cumplido. Dicen que la medalla estaba al final, tras el último seto.",
			"THE LABERINTONTO KILLER FINDS THE EXIT AND A MEDAL", "Objective met. They say the medal was at the end, past the last hedge."),
	}
}

func mazeNews() []paperLevelTpl {
	return []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} tras un seto. Dicen que iba buscando la salida.", "{V} {C} behind a hedge. Said to have been looking for the exit."),
		plv("dead", "SUCESOS", "{V} {C} en un pasillo sin salida. Literalmente.", "{V} {C} in a dead-end corridor. Literally."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} en una esquina del laberinto. Nadie vio nada: había niebla.", "{V} stabbed at a corner of the maze. Nobody saw a thing: it was foggy."),
		plv("dead:poison", "GASTRONOMÍA", "{V} bebió del termo que halló en el camino. No era de nadie.", "{V} drank from a flask found on the path. It belonged to nobody."),
		plv("dead:fire", "SUCESOS", "{V} acabó chamuscad{V.o} junto a un seto. El seto, en cambio, está bien.", "{V} got singed by a hedge. The hedge, however, is fine."),
		plv("famousdead", "FAMOSOS", "{V} entró a perderse un rato. Se perdió algo más.", "{V} went in to get lost for a while. Lost something more."),
		plv("famous", "FAMOSOS", "{F} posó a la entrada del laberinto. Salió borroso: tenía prisa por irse.", "{F} posed at the maze entrance. Came out blurred: in a hurry to leave."),
		plv("famous", "SOCIEDAD", "{F} promete cartografiar el laberinto. Lleva tres hojas en blanco.", "{F} promises to map the maze. Three blank sheets so far."),
		plv("guest", "TESTIGOS", "{G} jura que la salida estaba allí hace un minuto. Allí hay un seto.", "{G} swears the exit was there a minute ago. There is a hedge there."),
		plv("vip", "ESCÁNDALO", "{^I} exigió un atajo con alfombra roja. Le dieron un seto.", "{^I} demanded a shortcut with a red carpet. Was given a hedge."),
		plv("vipdead", "ESQUELAS", "{^I} murió a diez pasos de la salida. Todos dicen que no se veía.", "{^I} died ten steps from the exit. Everybody says it could not be seen."),
		plv("police", "POLICÍA", "La policía rodea el laberinto. Nadie se atreve a entrar, ni los perros.", "The police surround the maze. Nobody dares to go in, not even the dogs."),
		plv("calm", "SOCIEDAD", "Fiesta sin incidentes en el laberinto. Hay quien lleva horas dando vueltas.", "A party with no incidents in the maze. Some have been going round for hours."),
		plv("", "TIEMPO", "Niebla cerrada sobre los setos. Visibilidad: lo que alcance tu linterna.", "Thick fog over the hedges. Visibility: whatever your flashlight reaches."),
		plv("", "SUCESOS", "Un seto ha cambiado de sitio esta noche. El jardinero niega estar implicado.", "A hedge moved tonight. The gardener denies any involvement."),
		plv("", "OPINIÓN", "¿Qué es un laberinto sino un pasillo con mucha imaginación? Columna de opinión.", "What is a maze but a corridor with a lot of imagination? Opinion column."),
		plv("", "ANUNCIOS", "Se vende mapa del laberinto. Algo usado: lo dibujó otro perdido.", "Maze map for sale. Slightly used: drawn by someone else who was lost."),
		plv("", "CULTURA", "Exposición de fotos del laberinto. Todas parecen la misma. Lo son.", "Photo exhibition of the maze. They all look the same. They are."),
		plv("", "MÚSICA", "El DJ pincha desde el fondo del laberinto. Se oye mejor desde lejos.", "The DJ plays from the far end of the maze. Sounds better from afar."),
		plv("", "OBJETOS PERDIDOS", "Encontrada una linterna sin pilas y un bocadillo mordido. Ambos reclamados.", "A flashlight with no batteries and a bitten sandwich were found. Both claimed."),
		plv("", "VECINOS", "Los vecinos del laberinto piden que los gritos cesen antes de las once.", "The maze neighbours ask that the screaming stop before eleven."),
		plv("", "DEPORTES", "Carrera por el laberinto: el ganador sigue sin salir. Se le espera.", "Race through the maze: the winner has still not come out. He is awaited."),
		plv("", "SALUD", "Varios invitados sufren mareo de esquina. Se recomienda ir recto, cosa difícil.", "Several guests suffer corner dizziness. Going straight is advised, which is hard."),
		plv("", "TESTIGOS", "Un testigo asegura que los setos se cierran solos. Nadie lo contradice.", "A witness says the hedges close by themselves. Nobody contradicts him."),
		plv("", "ÚLTIMA HORA", "Se abre un atajo entre los setos y media fiesta cae de golpe en el DJ.", "A shortcut opens in the hedges and half the party falls onto the DJ."),
		plv("", "MISTERIO", "Desaparece una esquina del laberinto. Sospechosos: los que sonríen.", "A corner of the maze disappears. Suspects: those who smile."),
		plv("", "CARTAS", "«Entré a por un helado y llevo dos días. El helado, a salvo.»", "\"I went in for an ice cream and it has been two days. The ice cream is safe.\""),
		plv("", "GASTRONOMÍA", "Tarta con forma de laberinto. Nadie sabe por dónde empezar a comerla.", "Maze-shaped cake. Nobody knows where to begin eating it."),
		plv("", "ESCÁNDALO", "Un invitado marca el camino con migas. Una paloma gestiona la competencia.", "A guest marks the way with crumbs. A pigeon takes care of the competition."),
		plv("", "TURISMO", "Visitas al laberinto: lo más fotografiado es el cartel de SALIDA, que no sirve.", "Maze tours: the most photographed thing is the EXIT sign, which does not work."),
		plv("", "FAUNA", "Un erizo cruza el laberinto en media hora. Hay quien aún no lo logra.", "A hedgehog crosses the maze in half an hour. Some still cannot manage."),
		plv("", "DEPORTES", "El laberinto bate el récord de pasos perdidos. El árbitro pide un mapa.", "The maze breaks the record for lost steps. The referee asks for a map."),
	}
}
