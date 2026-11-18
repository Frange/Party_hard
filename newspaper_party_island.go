package main

// The news of the secret island (Isla Nublada, no party of the list) and the shared news about the RESULTS of any party
// (the place is named through {W}: newspaper_front.go). Same rules as newspaper_party_news*.go.

func init() {
	paperLevelBank[paperIslandKey] = []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} en la isla. El parque ofrece un descuento para la próxima visita. A la familia.", "{V} {C} on the island. The park offers a discount on the next visit. To the family."),
		plv("dead", "SUCESOS", "{V} {C} junto a la valla eléctrica. La valla, por una vez, no tuvo la culpa.", "{V} {C} by the electric fence. For once, the fence was not to blame."),
		plv("dead:animal", "SUCESOS", "{V} quiso acariciar a un dinosaurio. El dinosaurio quiso otra cosa.", "{V} wanted to pet a dinosaur. The dinosaur wanted something else."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} en el centro de visitantes. El folleto decía «zona segura».", "{V} stabbed in the visitor centre. The leaflet said \"safe area\"."),
		plv("dead:poison", "GASTRONOMÍA", "{V} probó el batido de la cafetería del parque. Llevaba algo más que fresa.", "{V} tried the park cafe's milkshake. It had more than strawberry in it."),
		plv("dead:elec", "SUCESOS", "{V} se apoyó en la valla para hacerse un selfi. Salió con el pelo de punta.", "{V} leaned on the fence for a selfie. Came out with hair on end."),
		plv("famousdead", "FAMOSOS", "A {V} se le cayó un diente delante del T-Rex. Ya no lo busca: está muert{V.o}.", "{V} dropped a tooth in front of the T-Rex. Not looking for it now: dead."),
		plv("famous", "FAMOSOS", "{F} pidió un autógrafo al T-Rex. El T-Rex no llega con los brazos al papel.", "{F} asked the T-Rex for an autograph. Its arms do not reach the paper."),
		plv("famous", "SOCIEDAD", "{F} visitó el parque de incógnito. Lo reconocieron hasta los velocirraptores.", "{F} visited the park incognito. Even the raptors recognised the face."),
		plv("guest", "TURISMO", "{G} salió viv{G.o} de la isla. Pide que le devuelvan la entrada: «faltaban dinosaurios».", "{G} left the island alive. Wants a refund: \"not enough dinosaurs\"."),
		plv("vip", "ESCÁNDALO", "{^I} exigió un dinosaurio en exclusiva. Le dieron uno de peluche.", "{^I} demanded a private dinosaur. Got a cuddly one."),
		plv("vipdead", "ESQUELAS", "{^I} murió en la isla. Su agencia lo llama «experiencia prehistórica premium».", "{^I} died on the island. The agency calls it a \"premium prehistoric experience\"."),
		plv("police", "POLICÍA", "La policía llegó en lancha, vio una huella de dos metros y volvió a la lancha.", "The police came by boat, saw a two-metre footprint and got back in the boat."),
		plv("calm", "SOCIEDAD", "Noche tranquila en la isla. El único susto, un pollo. Era un pollo de verdad.", "A quiet night on the island. The only scare was a chicken. A real chicken."),
		plv("many", "SUCESOS", "El parque cierra con más dinosaurios que visitantes. Los dinosaurios celebran.", "The park closes with more dinosaurs than visitors. The dinosaurs celebrate."),
		plv("animal", "FAUNA", "Los dinosaurios de la isla se niegan a posar. Dicen que salen gordos en las fotos.", "The island's dinosaurs refuse to pose. They say photos make them look fat."),
		plv("", "TURISMO", "La isla abre una tienda de regalos. Lo más vendido: cascos y zapatillas de correr.", "The island opens a gift shop. Best sellers: helmets and running shoes."),
		plv("", "CIENCIA", "Un científico del parque asegura que todo está bajo control. Lo dice desde un árbol.", "A park scientist says everything is under control. Says it from up a tree."),
		plv("", "TIEMPO", "Lluvia tropical y temblores cada pocos segundos. No son terremotos: son pasos.", "Tropical rain and tremors every few seconds. Not earthquakes: footsteps."),
		plv("", "ANUNCIOS", "Se busca guía para el parque. Imprescindible: correr rápido. Valorable: saber trepar.", "Park guide wanted. Essential: running fast. A plus: climbing."),
		plv("", "OBJETOS PERDIDOS", "Hallados en la selva: un zapato, unas gafas y un vaso de agua que tiembla solo.", "Found in the jungle: a shoe, some glasses and a glass of water that trembles on its own."),
		plv("", "GASTRONOMÍA", "La cafetería del parque estrena hamburguesa de dinosaurio. Es de pollo. Casi lo mismo.", "The park cafe launches a dinosaur burger. It is chicken. Close enough."),
		plv("", "CULTURA", "El vídeo de bienvenida del parque dura veinte minutos. Nadie lo ve entero: hay prisa.", "The park's welcome video lasts twenty minutes. Nobody watches it all: no time."),
		plv("", "OPINIÓN", "¿De verdad hacía falta resucitar a los dinosaurios para una fiesta? Respondan.", "Did we really need to bring dinosaurs back for a party? Discuss."),
		plv("", "DEPORTES", "Récord de los cien metros en la isla. El corredor no lo celebra: aún le persiguen.", "Island 100-metre record. The runner is not celebrating: still being chased."),
		plv("", "MISTERIO", "Las vallas eléctricas estaban apagadas. Nadie sabe quién las apagó. Los raptores sonríen.", "The electric fences were off. Nobody knows who switched them off. The raptors smile."),
		plv("", "VECINOS", "Los vecinos de la isla de al lado piden que el T-Rex no ruja después de las once.", "The next island over asks that the T-Rex stop roaring after eleven."),
		plv("", "SALUD", "Los médicos del parque recomiendan no quedarse quieto. Dicen que «no les ve».", "The park doctors advise not to stand still. They say \"it can't see you\"."),
		plv("", "CARTAS", "«Fui a la isla de luna de miel. Volví sin luna y sin miel.» Una lectora.", "\"Went to the island on honeymoon. Came back with neither honey nor moon.\" A reader."),
		plv("", "ÚLTIMA HORA", "El jeep del parque sigue su ruta automática. Sin pasajeros, pero muy puntual.", "The park jeep keeps its automatic route. No passengers, but very punctual."),
		plv("", "ESCÁNDALO", "El dueño del parque jura que «no se ha reparado en gastos». Las vallas son de alambre.", "The park owner swears \"no expense was spared\". The fences are chicken wire."),
	}
}

// paperLevelResults: news about how the party went (the result, the player's character, the police...), shared by every
// party; {W} names its place. The party's own bank goes first: these only fill the room it leaves.
var paperLevelResults = []paperLevelTpl{
	plv("hero", "TESTIGOS", "Varios testigos de {W} describen al sospechoso: «clavadito a {H}».", "Several witnesses at {W} describe the suspect: \"the spitting image of {H}\"."),
	plv("hero", "FAMOSOS", "{H} niega haber estado en {W}. Tiene una coartada: «estaba en otra fiesta, también muy callada».", "{H} denies being at {W}. Alibi: \"I was at another party, also very quiet\"."),
	plv("hero", "MODA", "El disfraz de {H} se agota en las tiendas tras lo de {W}. Nadie sabe por qué.", "The {H} costume sells out after what happened at {W}. Nobody knows why."),
	plv("fast", "CRONÓMETRO", "La fiesta de {W} duró {T}. Hay huevos pasados por agua que tardan más.", "The party at {W} lasted {T}. Some boiled eggs take longer."),
	plv("fast", "DEPORTES", "Récord en {W}: todo terminado en {T}. El juez de la carrera aún busca el cronómetro.", "Record at {W}: all over in {T}. The race judge is still looking for the stopwatch."),
	plv("slow", "CRONÓMETRO", "La fiesta de {W} duró {T}. Algunos invitados cumplieron años dentro.", "The party at {W} lasted {T}. Some guests had birthdays inside."),
	plv("slow", "OPINIÓN", "{T} de fiesta en {W}. ¿No tenía el asesino otra cosa que hacer?", "{T} of party at {W}. Did the killer have nothing else to do?"),
	plv("medal", "PREMIOS", "{^W} entrega su medalla al asesino. El jurado destaca «la limpieza del trabajo».", "{^W} awards its medal to the killer. The jury praises \"the tidy work\"."),
	plv("medal", "BALANCE", "Objetivo cumplido en {W}. La medalla ya brilla en una estantería sin quitar el polvo.", "Objective met at {W}. The medal already shines on a dusty shelf."),
	plv("nomedal", "BALANCE", "{^W} cierra sin medalla: el objetivo se quedó en el tintero. Y el tintero, sin dueño.", "{^W} closes with no medal: the objective stayed in the inkwell. The inkwell has no owner now."),
	plv("unseen", "TESTIGOS", "Nadie vio nada en {W}. Los expertos hablan del «crimen más tímido del año».", "Nobody saw a thing at {W}. Experts call it \"the shyest crime of the year\"."),
	plv("seenmany", "TESTIGOS", "Media fiesta vio al asesino en {W}. Lo describen como «normal, con ganas de fiesta».", "Half the party saw the killer at {W}. They describe him as \"normal, keen to party\"."),
	plv("two", "DÚO DINÁMICO", "Dos sospechosos en {W}. Uno sujetaba la puerta; el otro, todo lo demás.", "Two suspects at {W}. One held the door; the other, everything else."),
	plv("stars", "POLICÍA", "La policía llegó a {W} con todas sus estrellas. El asesino pidió un deseo.", "The police reached {W} with every star. The killer made a wish."),
	plv("few", "RECUENTO", "El asesino de {W} solo firma {N}. Lo demás lo hicieron la mala suerte y las trampas.", "The killer at {W} signs only {N}. Bad luck and traps did the rest."),
	plv("bloody", "RECUENTO", "{N} bajas en {W}, de {M} invitados. La lista de la fiesta se lee ahora con pañuelo.", "{N} down at {W}, out of {M} guests. The party list is now read with a hanky."),
}

func init() {
	for k, v := range map[string]string{"FAUNA": "WILDLIFE", "CIENCIA": "SCIENCE", "MODA": "FASHION", "PREMIOS": "AWARDS",
		"RECUENTO": "HEAD COUNT"} {
		if _, ok := paperBriefHeads[k]; !ok {
			paperBriefHeads[k] = v
		}
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
