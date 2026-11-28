package game

// ---------------------------------------------------------------------------
// TEXTS OF AREA C (Murrey in the menu and on the way to the party, the budgie, Keny's friends). Every table is a list of
// [ES, EN] pairs (the English is written next to the Spanish, in the same style as menu_murray.go) and is registered in the
// editable text system (murfxTextSections -> assets/text/murrey.json, dormitorio-like sections of the same file; the build
// regenerates the JSON). Names of real people / brands: none here (the policy of one changed letter does not apply).
// Placeholders: {N} a number, {T} a total, {P} a percentage, {NAME} the name of a trophy.
// Bubble rules: Murrey's menu bubble holds 2 lines of ~17 letters (<= 34 runes, tests measure it); the budgie's one is small.
// ---------------------------------------------------------------------------

var (
	// C1: what he says about your progress (one of each group is picked now and then, see murfx_chat.go)
	murfxTrophies = [][2]string{
		{"Llevas {N} trofeos. No está mal.", "You have {N} trophies. Not bad."},
		{"{N} trofeos de {T}. Sigo mirando.", "{N} trophies of {T}. I'm watching."},
		{"Con {N} trofeos ya das miedo.", "With {N} trophies you're scary."},
		{"{N} trofeos... y yo sin ninguno.", "{N} trophies... and I have none."},
	}
	murfxPercent = [][2]string{
		{"Vas por el {P} % del juego.", "You are at {P} % of the game."},
		{"Un {P} % hecho. Sigue así.", "{P} % done. Keep going."},
		{"El {P} %. Lo huelo desde aquí.", "{P} %. I can smell it from here."},
	}
	murfxMissing = [][2]string{
		{"Te faltan {N} fiestas. Ánimo.", "{N} parties to go. Cheer up."},
		{"Quedan {N} fiestas por pisar.", "{N} parties left to crash."},
		{"{N} fiestas esperan. Sin prisa.", "{N} parties wait. No hurry."},
	}
	murfxIslandPending = [][2]string{
		{"La Isla Nublada te espera.", "The Cloudy Island awaits you."},
		{"¿Y la Isla Nublada? Cobarde.", "And the Cloudy Island? Coward."},
	}
	murfxIslandWon = [][2]string{
		{"La Isla Nublada ya es tuya.", "The Cloudy Island is yours now."},
		{"Sobreviviste a la isla. Raro.", "You survived the island. Odd."},
	}
	// each mode with its own tone: from distrust (bronze) to respect (gold)
	murfxBronze = [][2]string{
		{"Bronce... aún no me fío de ti.", "Bronze... I don't trust you yet."},
		{"Modo bronce: apenas calientas.", "Bronze mode: barely warming up."},
		{"Bronce. Demuestra algo más.", "Bronze. Show me more."},
	}
	murfxSilver = [][2]string{
		{"Plata. Empiezo a respetarte.", "Silver. I'm starting to respect you."},
		{"Modo plata: vas en serio.", "Silver mode: you mean business."},
		{"Plata... casi me caes bien.", "Silver... I almost like you."},
	}
	murfxGold = [][2]string{
		{"Oro. Me quito el cráneo ante ti.", "Gold. I take my skull off to you."},
		{"Modo oro: eres de los míos.", "Gold mode: you're one of us."},
		{"Oro puro. Te debo una fiesta.", "Pure gold. I owe you a party."},
	}
	// the time away (the last close is kept in Progress.Stats["last_played_unix"]): 1 day, 3 days, 7 days, 30 days
	murfxAway1 = [][2]string{
		{"¡Un día sin verte! Qué silencio.", "A day without you! So quiet."},
		{"Ayer no viniste. Lo noté.", "You skipped yesterday. I noticed."},
	}
	murfxAway3 = [][2]string{
		{"¡Tres días! Creí que te fuiste.", "Three days! I thought you left."},
		{"Cuánto tiempo. Se acumula polvo.", "Long time. Dust is piling up."},
	}
	murfxAway7 = [][2]string{
		{"¡Una semana! Ya te daba por muerto.", "A week! I had you down as dead."},
		{"Una semana sin fiesta. Qué tristeza.", "A week without a party. Sad."},
	}
	murfxAway30 = [][2]string{
		{"¡Un mes! Me salieron telarañas.", "A month! I grew cobwebs."},
		{"Vuelves tras un mes. Bienvenido.", "Back after a month. Welcome."},
	}
	// C2: when nothing in the trophy hints list fits: the name of the missing trophy
	murfxHintGeneric = [2]string{"Aún te falta: {NAME}.", "Still missing: {NAME}."}
	// C3: the farewell when you leave from the main menu (at most 1.5 s on screen); tier groups add to the general one
	murfxBye = [][2]string{
		{"Vuelve cuando tengas ganas de sufrir.", "Come back when you feel like suffering."},
		{"Te espero.", "I'll be waiting."},
		{"Que no se apague la fiesta.", "Don't let the party die."},
		{"Hasta la próxima, trozo de carne.", "See you, chunk of meat."},
		{"Cierra al salir. Yo me quedo.", "Lock up on your way out. I stay."},
		{"Aquí abajo siempre hay sitio.", "Down here there's always room."},
	}
	murfxByeBronze = [][2]string{
		{"Aún te queda camino. Vuelve.", "You've still a long way. Come back."},
	}
	murfxByeSilver = [][2]string{
		{"Casi eres de los míos. Vuelve.", "Almost one of mine. Come back."},
	}
	murfxByeGold = [][2]string{
		{"Leyenda, la puerta siempre abierta.", "Legend, the door is always open."},
		{"Descansa, campeón. Yo vigilo.", "Rest, champion. I'll keep watch."},
	}
	// C5: the budgie talks in the menu, now and then (a small bubble)
	murfxBudgie = [][2]string{
		{"¡A dormir!", "Time for bed!"},
		{"Tengo sueño", "I'm sleepy"},
		{"Quiero dormir", "I want to sleep"},
		{"Odio la música alta", "I hate loud music"},
		{"¡Pío, pío!", "Tweet, tweet!"},
		{"Dame una semilla", "Give me a seed"},
		{"¿Quién apagó la luz?", "Who turned off the light?"},
		{"Bonito sombrero, ¿eh?", "Nice hat, huh?"},
		{"Los vecinos son ruidosos", "The neighbours are noisy"},
		{"¡Cierra la ventana!", "Close the window!"},
		{"Un poquito de silencio...", "A little silence..."},
		{"¿Es de día ya?", "Is it daytime yet?"},
	}
	// v1.9.1: what the budgie says when the pointer is over it (greetings; he still wants to sleep). <= 26 letters.
	murfxBudHello = [][2]string{
		{"¡Hola, soy Kike!", "Hi, I'm Kike!"},
		{"Tengo hambre", "I'm hungry"},
		{"Ven aquí", "Come here"},
		{"Periquito bonito", "Pretty birdie"},
		{"Pío pío", "Tweet tweet"},
		{"¿Tienes pipas?", "Got any seeds?"},
		{"Baja esa música", "Turn that music down"},
		{"Shh, que me duermo", "Shh, I'm falling asleep"},
		{"¡Más bajito, porfa!", "Quieter, please!"},
		{"Cuéntame un chiste", "Tell me a joke"},
		{"¿Me rascas la cabeza?", "Scratch my head?"},
		{"¡Hola, humano!", "Hello, human!"},
		{"¿Hoy no hay mijo?", "No millet today?"},
		{"Soy un pájaro serio", "I'm a serious bird"},
	}
	// C8: the guests near Keny when he dies (no swearing)
	murfxKeny = [][2]string{
		{"¡Han matado a Keny!", "They killed Keny!"},
		{"¡Keny ha caído otra vez!", "Keny has fallen again!"},
		{"¡Pobre Keny!", "Poor Keny!"},
		{"¡No! ¡Keny!", "No! Keny!"},
		{"¡Han liquidado a Keny!", "They got Keny!"},
	}
	// the cosmetics of the budgie (the prizes of the six optional 2-player trophies, trophies2p.go)
	murfxCosmeticNames = [][2]string{
		{"Sombrero de fiesta del periquito", "Budgie's party hat"},
		{"Gafas de sol del periquito", "Budgie's sunglasses"},
		{"Antifaz del periquito", "Budgie's eye mask"},
		{"Corbata del periquito", "Budgie's tie"},
		{"Corona del periquito", "Budgie's crown"},
		{"Sombrero de copa del periquito", "Budgie's top hat"},
	}
	murfxCosmeticDescs = [][2]string{
		{"El periquito del cuarto se pone un sombrero de fiesta. Se ve en el menú.", "The room's budgie puts on a party hat. You see it in the menu."},
		{"El periquito presume de gafas de sol en el menú.", "The budgie shows off sunglasses in the menu."},
		{"El periquito se pone un antifaz en el menú. Misterio.", "The budgie wears an eye mask in the menu. Mystery."},
		{"El periquito se pone corbata en el menú. Muy formal.", "The budgie wears a tie in the menu. Very formal."},
		{"El periquito se corona rey del cuarto en el menú.", "The budgie crowns itself king of the room in the menu."},
		{"El periquito se pone un sombrero de copa en el menú.", "The budgie puts on a top hat in the menu."},
	}
	// C2: Murrey's hints for the missing trophies: id -> his own words (2 lines of his bubble). A trophy without one falls back
	// to murfxHintGeneric. The two parallel lists have the same length (the editor keeps it fixed).
	murfxHintID = []string{
		"t_first", "t_k25", "t_k100", "t_k500", "t_k2000", "t_w5", "t_w15", "t_w100", "t_nopolice", "t_fast", "t_long",
		"t_s4", "t_s5", "t_ki1", "t_ki5", "t_cop1", "t_cop2", "t_cop3", "t_cop4", "t_d20", "t_d100", "t_h10", "t_p5", "t_tr5",
		"t_a10", "t_g10", "t_e5", "t_ufo", "t_rex", "t_ghost", "t_m10k", "t_m100k", "t_b5", "t_b30", "t_dead10", "t_world8",
		"t_world15", "t_pts3k", "t_pts8k", "t_pig", "t_cat", "t_dog", "t_bird", "t_cut10", "t_pyro", "t_tech3", "t_kenny",
		"t_sam", "t_cesar", "t_diego", "s_noknife", "s_dark", "s_shopall", "s_daily", "s_lastone", "s_chain3", "s_vippass",
	}
	murfxHintTxt = [][2]string{
		{"Todos empiezan con una. ¿Y tú?", "Everyone starts with one. You?"},
		{"Un cuarto de cien. Cuenta.", "A quarter of a hundred. Count."},
		{"Cien. Una cifra redonda y roja.", "A hundred. Round and red."},
		{"Medio millar de bajas. Cuenta.", "Half a thousand. Count them."},
		{"Dos mil. Eso ya es leyenda.", "Two thousand. That's legend."},
		{"Cinco fiestas y ya eres de casa.", "Five parties and you're family."},
		{"Quince fiestas: ya eres anfitrión.", "Fifteen parties: you're the host."},
		{"Todas las fiestas. Todas.", "Every party. Every single one."},
		{"Que nadie llame. Ni un teléfono.", "Nobody calls. Not one phone."},
		{"Menos de tres minutos. Corre.", "Under three minutes. Run."},
		{"Más de diez minutos... paciencia.", "Over ten minutes... patience."},
		{"Cuatro estrellas: pica a la poli.", "Four stars: poke the cops."},
		{"Cinco estrellas. Sin vuelta atrás.", "Five stars. No way back."},
		{"Hay asesinos sueltos. Cázalos.", "Killers on the loose. Hunt them."},
		{"Cinco monstruos. Ni uno menos.", "Five monsters. Not one less."},
		{"Quinientos y llega el FBI.", "Five hundred and the FBI shows."},
		{"Mata mil y sale el ejército.", "Kill a thousand: the army comes."},
		{"Mil quinientos: llega el SWAT.", "Fifteen hundred: SWAT arrives."},
		{"Dos mil: llegan los Rangers.", "Two thousand: the Rangers come."},
		{"Mueve el esqueleto. Veinte veces.", "Shake that skeleton. Twenty times."},
		{"Cien bailes. Tus rodillas, aparte.", "A hundred dances. Knees extra."},
		{"Escóndete. Diez veces. Sin llorar.", "Hide. Ten times. No crying."},
		{"El veneno no tiene prisa.", "Poison is in no hurry."},
		{"Pon trampas. Y apártate.", "Set traps. Then step back."},
		{"Hay más animales de los que ves.", "More animals than you see."},
		{"Los guardias no se matan solos.", "Guards don't kill themselves."},
		{"Mira bien: pasan cosas raras.", "Look closely: weird things happen."},
		{"Mira al cielo. A veces pasan.", "Look up. They sometimes pass."},
		{"Algo grande y viejo aparece.", "Something big and old shows up."},
		{"A quién llamar... ya lo sabes.", "Who to call... you know."},
		{"Diez mil puntos. Poca cosa.", "Ten thousand points. Peanuts."},
		{"Cien mil. Piensa en grande.", "A hundred thousand. Think big."},
		{"La tienda te echa de menos.", "The shop misses you."},
		{"Treinta compras. Tu cartera llora.", "Thirty buys. Your wallet cries."},
		{"Morir diez veces es un talento.", "Dying ten times is a talent."},
		{"Ocho fiestas distintas. Viaja.", "Eight different parties. Travel."},
		{"Las quince de la campaña. Todas.", "All fifteen of the campaign."},
		{"Tres mil puntos en una sola noche.", "Three thousand in a single night."},
		{"Una noche de récord, ya verás.", "A record night, you'll see."},
		{"Compra los cerdos. Luego, a ellos.", "Buy the pigs. Then, them."},
		{"Siete vidas y tú llevas la cuenta.", "Seven lives and you keep count."},
		{"Treinta perros. Sin remordimientos.", "Thirty dogs. No remorse."},
		{"Plumas. Muchas plumas.", "Feathers. Lots of feathers."},
		{"Los teléfonos tienen cable. Córtalo.", "Phones have cables. Cut them."},
		{"Un pirómano anda suelto. Búscalo.", "An arsonist is loose. Find him."},
		{"Corta el cable y espera al técnico.", "Cut the cable, wait for the tech."},
		{"A Keny le va fatal. Insiste.", "Keny has it rough. Keep at it."},
		{"Uno huye en patinete. Por detrás.", "One flees on a scooter. From behind."},
		{"Un travieso te debe cinco muertes.", "A prankster owes you five deaths."},
		{"Un patinador te debe cinco muertes.", "A skater owes you five deaths."},
		{"Una fiesta sin cuchillo. Se puede.", "A party with no knife. Doable."},
		{"Si se apaga la luz, manos quietas.", "If the lights go out, hands off."},
		{"La tienda entera. Entera.", "The whole shop. The whole thing."},
		{"Un reto al día... y uno ya vale.", "A challenge a day... one will do."},
		{"Cuando falta uno... no mueras.", "When one is left... don't die."},
		{"Tres seguidos y sin pestañear.", "Three in a row, no blinking."},
		{"Una invitación robada abre puertas.", "A stolen invite opens doors."},
	}
	// C4: the advice of Murrey on the way to a party, by the icon of the party (campaign.go); one per playable party
	murfxTipIcon = []string{
		"house", "boat", "ranch", "stadium", "circuit", "beach", "guadalajara", "bull", "neon", "casino", "snow", "alcala",
		"highway", "italy", "skate", "hockey", "eiffel", "train", "cake", "roof", "pirate", "grave", "disco70", "festival",
		"station", "jurassic",
	}
	murfxTipTxt = [][2]string{
		{"En casa, cuidado con los vecinos.", "At home, mind the neighbours."},
		{"En el crucero, el mar no perdona.", "On the cruise, the sea won't forgive."},
		{"En Barcelona, no te fíes del que baila.", "In Barcelona, don't trust the dancer."},
		{"En el estadio hay mucho aforo. Mucho.", "The stadium is packed. Very packed."},
		{"En el óvalo, ojo con los coches.", "On the oval, watch out for the cars."},
		{"En Miami, la arena delata tus pasos.", "In Miami, the sand shows your steps."},
		{"En Guadalajara, el mariachi lo ve todo.", "In Guadalajara, the mariachi sees all."},
		{"En esta no te acerques a los toros.", "In this one, stay away from the bulls."},
		{"En el banco, la caja fuerte manda.", "At the bank, the vault rules."},
		{"En Las Vegas, los VIP salen caros.", "In Las Vegas, VIPs cost a lot."},
		{"En la nieve, el hielo no perdona.", "On the snow, ice is unforgiving."},
		{"En Alcalá hay más ojos que adoquines.", "In Alcalá there are more eyes than stones."},
		{"En la autopista, mira antes de cruzar.", "On the highway, look before crossing."},
		{"En Italia, cuidado con la cocina.", "In Italy, mind the kitchen."},
		{"En el skate park, los chavales corren.", "At the skate park, the kids run fast."},
		{"En el hielo, resbalas tú también.", "On the ice, you slip too."},
		{"En París, la torre no se mueve. Tú sí.", "In Paris, the tower stays. You move."},
		{"En la estación, el tren no espera.", "At the station, the train won't wait."},
		{"En Oktoberfezt, las jarras pesan.", "At Oktoberfezt, the steins are heavy."},
		{"En la azotea, no mires abajo.", "On the roof, don't look down."},
		{"En el barco, todo llega en lancha.", "On the ship, everything comes by boat."},
		{"En el cementerio, nadie descansa.", "In the graveyard, nobody rests."},
		{"En la disco, el suelo manda.", "In the disco, the floor rules."},
		{"En la comisaría hay diez polis. Diez.", "At the station there are ten cops. Ten."},
		{"En el espacio, nadie oye tu cuchillo.", "In space, nobody hears your knife."},
		{"En la isla, lo que muerde, muerde fuerte.", "On the island, what bites bites hard."},
	}
)

// murfxTextTables: every table of this file, to register the English pairs and to check them in the tests.
func murfxTextTables() [][][2]string {
	return [][][2]string{murfxTrophies, murfxPercent, murfxMissing, murfxIslandPending, murfxIslandWon, murfxBronze, murfxSilver,
		murfxGold, murfxAway1, murfxAway3, murfxAway7, murfxAway30, murfxBye, murfxByeBronze, murfxByeSilver, murfxByeGold,
		murfxBudgie, murfxBudHello, murfxKeny, murfxCosmeticNames, murfxCosmeticDescs, murfxHintTxt, murfxTipTxt, {murfxHintGeneric}}
}

func init() {
	for _, tb := range murfxTextTables() {
		for _, p := range tb {
			if _, ok := langDataEN[p[0]]; !ok {
				langDataEN[p[0]] = p[1]
			}
		}
	}
}

// murfxTextSections: the editable sections of area C (appended to the text sources of texts_anim.go).
func murfxTextSections() []*textSrc {
	const free = "Globo de Murrey en el menú: máximo 34 caracteres (2 líneas)."
	return []*textSrc{
		animSection("murrey.json", "progreso_menu",
			"Lo que dice el Murrey fijo del menú según tu progreso real. Huecos entre llaves: {N} número, {T} total, {P} porcentaje. Globo de 2 líneas: máximo 34 caracteres.",
			pairTab("trofeos", "Según los trofeos que llevas ({N} de {T}).", &murfxTrophies, nil).freeText(free),
			pairTab("porcentaje", "Según el % completado ({P}).", &murfxPercent, nil).freeText(free),
			pairTab("fiestas_que_faltan", "Cuando aún faltan fiestas ({N}).", &murfxMissing, nil).freeText(free),
			pairTab("isla_pendiente", "Con la Isla Nublada sin ganar.", &murfxIslandPending, nil).freeText(free),
			pairTab("isla_ganada", "Con la Isla Nublada ganada.", &murfxIslandWon, nil).freeText(free),
			pairTab("modo_bronce", "En modo bronce: desconfiado.", &murfxBronze, nil).freeText(free),
			pairTab("modo_plata", "En modo plata: empieza a respetarte.", &murfxSilver, nil).freeText(free),
			pairTab("modo_oro", "En modo oro: respetuoso.", &murfxGold, nil).freeText(free),
			pairTab("ausente_1_dia", "Al volver tras 1 día o más sin jugar.", &murfxAway1, nil).freeText(free),
			pairTab("ausente_3_dias", "Tras 3 días o más.", &murfxAway3, nil).freeText(free),
			pairTab("ausente_7_dias", "Tras 7 días o más.", &murfxAway7, nil).freeText(free),
			pairTab("ausente_30_dias", "Tras 30 días o más.", &murfxAway30, nil).freeText(free)),
		animSection("murrey.json", "pistas_trofeos",
			"Pistas de Murrey sobre los trofeos que te faltan (el menú elige uno pendiente). Un trofeo sin pista usa la frase genérica. El orden de la lista es fijo (el trofeo de cada hueco lo decide el código).",
			pairFixedTab("pistas", "Una pista vaga por trofeo, en el orden del código.", func() [][2]string { return murfxHintTxt }, nil).freeText(free),
			pairVarTab("generica", "Si el trofeo no tiene pista propia: {NAME} es su nombre.", &murfxHintGeneric).freeText(free)),
		animSection("murrey.json", "despedida",
			"Lo que suelta Murrey al salir del juego desde el menú principal (se ve 1,5 s como mucho).",
			pairTab("general", "Despedidas para cualquier modo.", &murfxBye, nil).freeText(free),
			pairTab("bronce", "Solo en modo bronce.", &murfxByeBronze, nil).freeText(free),
			pairTab("plata", "Solo en modo plata.", &murfxByeSilver, nil).freeText(free),
			pairTab("oro", "Solo en modo oro.", &murfxByeGold, nil).freeText(free)),
		animSection("murrey.json", "consejos_llegada",
			"El consejo de Murrey en las pantallas de viaje a la fiesta (interludios y llegada a la isla): uno por fiesta, en el orden del código.",
			pairFixedTab("consejos", "Un consejo por fiesta jugable (una línea).", func() [][2]string { return murfxTipTxt }, nil).freeText("Una línea corta: máximo 44 caracteres.")),
		animSection("dormitorio.json", "periquito",
			"Lo que dice el periquito en el menú, de vez en cuando (globo pequeño).",
			pairTab("frases", "Frases del periquito (máximo 26 caracteres).", &murfxBudgie, nil).freeText("Globo pequeño: máximo 26 caracteres."),
			pairTab("saludos", "Lo que dice el periquito cuando pones el ratón encima (máximo 26 caracteres).", &murfxBudHello, nil).freeText("Globo pequeño: máximo 26 caracteres."),
			pairFixedTab("premios_nombres", "Los 6 premios cosméticos del periquito (trofeos opcionales de 2 jugadores), en orden.", func() [][2]string { return murfxCosmeticNames }, nil).freeText("Nombre del premio."),
			pairFixedTab("premios_descripciones", "Su descripción, en el mismo orden.", func() [][2]string { return murfxCosmeticDescs }, nil).freeText("Una frase.")),
		animSection("invitados.json", "keny_muerto",
			"Lo que gritan los invitados de alrededor cuando matas a Keny (2 o 3 de ellos).",
			pairTab("frases", "Frases de reacción (sin tacos).", &murfxKeny, nil).freeText("Globo de invitado: máximo 48 caracteres.")),
	}
}
