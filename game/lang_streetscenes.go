package game

// English text of the street scenes (streetscenes*.go). TestPevTexts checks that every Spanish text they can show is
// here and fits (48 bytes); TestStreetScenesTextsInEnglish checks the lists of the scenes one by one.
func init() {
	for es, en := range map[string]string{
		// 28 the tow truck
		"¡Eh! ¡Que es mi coche!": "Hey! That's my car!", "¡Pare, pare!": "Stop, stop!",
		"¡Solo fueron cinco minutos!": "It was only five minutes!", "¡Que lo iba a quitar ya!": "I was just about to move it!",
		"¡Mi coche!": "My car!", "Esto me lo cobran seguro...": "They'll make me pay for this...",
		"¡Pues ahora vuelvo andando!": "Guess I'm walking home now!",
		// 29 the removal van
		"¡Uy! ¡El sofá!": "Oops! The sofa!", "¿Quién ha atado esto?": "Who tied this down?",
		"¡Se ha caído el sofá!": "The sofa fell off!", "¡A la de tres!": "On three!",
		"Uno, dos... ¡y tres!": "One, two... and three!", "¡Cuidado con la espalda!": "Mind your back!",
		"¡Arriba con él!": "Up it goes!", "Ahora sí que está atado": "Now it's properly tied",
		"¡Perdón por el atasco!": "Sorry about the jam!",
		// 30 the street sweeper
		"¡Qué guarros!": "What pigs!", "Esto es un no parar": "It never ends",
		"Ni que fuera Nochevieja": "You'd think it was New Year's", "¡Vasos por todas partes!": "Cups everywhere!",
		// 31 the pizza moped
		"¡Ay, ay, ay!": "Ow, ow, ow!", "¡Mi pizza!": "My pizza!", "¡Que alguien pare esa pizza!": "Somebody stop that pizza!",
		"¡Eh, esa pizza es de otro!": "Hey, that pizza's for someone else!", "Hoy no cobro propina...": "No tip for me today...",
		"¡Me van a echar!": "I'm getting fired!", "¡Pizza gratis!": "Free pizza!",
		"¿Es de jamón? ¡Me la quedo!": "Ham? I'm keeping it!", "¡Gracias, señor del cielo!": "Thank you, sky man!",
		// 32 the driving school
		"¡Embrague, embrague!": "Clutch, clutch!", "¡Que se te cala!": "You're stalling it!",
		"¡Ay, mi corazón!": "Oh, my heart!", "¿Quién te dio el carné?": "Who gave you a licence?",
		"Perdón, perdón...": "Sorry, sorry...", "¡Es que se ha calado solo!": "It stalled all by itself!",
		"¿Cuál era el freno?": "Which one was the brake?",
		// 33 the wedding car
		"¡PIII, PIII, PIII!": "BEEP, BEEP, BEEP!", "¡Vivan los novios!": "Long live the newlyweds!",
		"¡Que se besen!": "Kiss! Kiss!", "¡Recién casados!": "Just married!",
		// 34 the ice cream van
		"¡Helados! ¡Ricos helados!": "Ice cream! Lovely ice cream!", "¡Hay de fresa y de chocolate!": "Strawberry and chocolate!",
		"¡Uno de fresa!": "One strawberry!", "¡De chocolate, por favor!": "Chocolate, please!",
		"¡Qué rico!": "Yummy!", "¡Con dos bolas!": "Two scoops!", "¡Se acabó el helado!": "We're out of ice cream!",
		"¡Nooo!": "Nooo!", "Hoy nadie quiere helado...": "Nobody wants ice cream today...",
		// 35 the ducks
		"¡Oooh, patitos!": "Aww, ducklings!", "Tranquilos, que pasen": "Easy, let them cross",
		"¡Paso de patos!": "Duck crossing!", "¡Cuac!": "Quack!", "¡Cuac, cuac!": "Quack, quack!", "¡Cuiii!": "Peep!",
		// 36 the peloton
		"¡Relevo!": "Take a turn!", "¡Vamos, vamos, vamos!": "Go, go, go!", "¡A rueda!": "Stay on my wheel!",
		"¡Hay que coger el pelotón!": "Catch the peloton!", "¡Esperadme!": "Wait for me!",
		"¡Que voy en monociclo!": "I'm on a unicycle here!",
		// 37 the speed camera
		"¡Patata!": "Cheese!", "¡Hola, mamá!": "Hi, mum!", "¿Salgo guapo?": "Do I look good?",
		"¡Mándamela por correo!": "Post me a copy!", "¡Multa al canto!": "Ticket coming right up!",
		"¡Cazado!": "Gotcha!", "Otro más para la colección": "Another one for the collection",
		// 38 the limousine
		"¡Sin fotos, por favor!": "No photos, please!", "¡Hola, fans!": "Hello, fans!",
		"¿Ya se acabó la alfombra?": "Is that the whole carpet?", "¡Soy famosísimo!": "I'm super famous!",
		"¿Fiesta llena? Pues me voy": "Party's full? I'm off then",
	} {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
}
