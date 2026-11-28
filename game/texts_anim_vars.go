package game

// Textos de fábrica de los pies de pantalla de las animaciones que antes eran literales dentro de un switch por tiempo.
// Las funciones (rocketFlightLine, preLetterCaption, walkCaption...) leen de aquí; así assets/text/animaciones.json
// puede sustituirlos (texts_anim.go). El ORDEN es el de aparición en cada función.

var rocketFlightTxt = []string{
	"Primera regla del espacio: no mirar abajo.",
	"Sin manos y sin cinturón.",
	"Atención: aparcamiento a la vista.",
	"Aparcamiento: nivel experto.",
}

var preLetterCaps = []string{
	"Última fiesta ganada. Gravedad cero, resaca máxima.",
	"Algo brilla en el suelo. Todos lo miran. Todos lo quieren.",
	"En gravedad cero, hasta una carta se da a la fuga.",
	"El sobre huele a selva. Y a problemas con dientes.",
}

var preBadCaps = []string{
	"La fiesta ha gastado todo el oxígeno de la estación.",
	"Sálvese quien pueda... y quien tenga cápsula.",
	"Despegue de emergencia. Plaza para uno (o dos).",
}

var preAlarmTxt = []string{
	"ALERTA: OXÍGENO AL 3%",
	"PRÓXIMA PARADA: LA TIERRA",
}

var preIslandCaps = []string{
	"Última parada: la pista de aterrizaje de la isla.",
	"La fauna local ha preparado un recibimiento.",
	"Y el recibimiento viene con confeti.",
}

var partyCapTxt = []string{
	"¡Todos los trofeos! Hasta los dinosaurios llevan sombrero.",
	"La conga más larga de la historia, con gato, perro y cerdo.",
	"Fuegos artificiales. Dinosaurios y vecinos, encantados.",
	"Foto de familia. Digan 'patata'... o 'RAWR'.",
}

var homeCapTxt = []string{
	"Mientras, en casa: llave, puerta y pijama.",
	"La ventana: los de la fiesta ya no bailan. Silencio.",
	"Ahora es el vecino el que pide silencio.",
	"Una luciérnaga parpadea. Sin ruido, por educación.",
	"El despertador lo intenta. Hoy no, amigo.",
	"Silencio total. Zzz...",
}

// endCapTxt: [0..5] 1 jugador (calle, puerta, cama del final normal; luego los tres del secreto) y [6..11] con 2 jugadores.
var endCapTxt = [12][]string{
	0: {
		"Aterrizaje de emergencia. En su calle, casi.",
		"Los fantasmas de las fiestas le siguen, flotando y sin pagar.",
		"Un gato callejero se ha apuntado a la comitiva. Todos queremos dormir.",
	},
	1: {
		"Llave, puerta, luz de la entrada... Qué silencio más bonito.",
		"Hasta el vecino ha apagado la luz.",
		"Ni un bajo. Ni una voz. Ni un solo 'otra más'.",
	},
	2: {
		"Cama. Almohada. Mantita. Ni un solo bajo de graves.",
		"A ver... voy a contar ovejitas.",
		"Hasta las ovejas se han puesto el pijama.",
		"...tres mil... cuatro mil... ¡qué sueño!",
		"Estrellas. Sólo estrellas. Zzz...",
	},
	3: {
		"Un helicóptero le deja en casa y se va corriendo. Con razón.",
		"Huellas de T-Rex por toda la calle. El barrio está de lo más animado.",
		"Los invitados de todas las fiestas le siguen en forma de fantasma. Hacen la conga.",
		"Hasta Murrey viene en su estaca, hablando sin parar.",
	},
	4: {
		"Llave, puerta... y detrás de él, la mitad de la fiesta.",
		"¡Portazo! Los invitados fantasma se quedan fuera.",
		"El vecino pone la Música Fiestásica a todo volumen...",
		"...y alguien muy grande ha oído el bajo.",
		"Silencio. Un altavoz menos en el barrio.",
	},
	5: {
		"Cama. Almohada. Mantita. Y un T-Rex lejano que ya no ruge.",
		"A contar ovejitas... una... dos...",
		"¡Esa oveja tiene dientes! Y la siguiente es verde.",
		"La última oveja es un T-Rex. Por supuesto.",
		"¿Pum... pum...? Otra vez no. Otra vez no.",
		"¡RAAAWR! ...y se acabó el altavoz del vecino.",
		"Silencio. Sólo estrellas. Zzz...",
	},
	6: {
		"Después de acabar con todas las fiestas... a casa. El rojo, bostezando.",
		"Un globo desinflándose. El rojo ya estaba a punto de pegar un salto.",
		"Los fantasmas de las fiestas les siguen. El azul saluda; el rojo huye.",
	},
	7: {
		"El azul tiene la llave. El rojo, una lista de excusas.",
		"Se atascan los dos en la puerta. Hasta el vecino apaga la luz.",
		"Ni un bajo. Ni una voz. Ni un solo 'otra más'.",
	},
	8: {
		"Dos camas. Buenas noches. Uno ronca ya; el otro, aún no.",
		"El rojo se sienta a contar ovejitas. En voz alta.",
		"Hasta las ovejas se han puesto el pijama. Y roncan menos que el azul.",
		"Una almohada voladora y... silencio. Por fin.",
		"Estrellas. Sólo estrellas. Zzz... zzz...",
	},
	9: {
		"Un helicóptero les deja en casa. El piloto se va corriendo.",
		"Huellas de T-Rex. El azul las esquiva. El rojo, no tanto.",
		"Los fantasmas de todas las fiestas hacen la conga. El rojo grita.",
		"Hasta Murrey viene en su estaca, hablando sin parar.",
	},
	10: {
		"El azul con su llave. El rojo con sus bolsillos. Y los fantasmas, detrás.",
		"¡Portazo! Los invitados fantasma se quedan fuera.",
		"El vecino pone la Música Fiestásica a todo volumen...",
		"...y alguien muy grande ha oído el bajo.",
		"Silencio. Un altavoz menos en el barrio.",
	},
	11: {
		"Dos camas. Un T-Rex lejano que ya no ruge. Buenas noches.",
		"El rojo cuenta ovejitas. El azul ya sueña con ellas.",
		"¡Esa oveja tiene dientes! Y la siguiente es verde.",
		"La última oveja es un T-Rex. Por supuesto.",
		"¿Pum... pum...? Otra vez no. Otra vez no.",
		"¡RAAAWR! ...y se acabó el altavoz del vecino.",
		"Silencio. Sólo estrellas. Zzz... zzz...",
	},
}

// arrSay1P / arrSay2P: los globos de la llegada en helicóptero (arrLines los lee por orden; ver arrival.go).
var arrSay1P = []string{
	"¡Taxi! ¡A Isla Nublada!", "Qué vistas, ¿eh?", "Aterrizaje de diez.",
	"¿Este trasto vuela?", "Qué sitio tan tranquilo.", "Eso no sonaba bien.", "Y era alquilado...",
}

var arrSay2P = []string{
	"¡Taxi! ¡A Isla Nublada!", "Qué vistas, ¿eh?", "Aterrizaje de diez.",
	"¿Este trasto vuela?", "¿Huele a quemado? ¡Me mareo!", "¡Suelo! ¡Cómo te echaba de menos!", "Eso no sonaba bien.", "¡Era alquilado!",
}

// arrWin: segundos reales que sale el globo i de la llegada (n = nº de jugadores).
func arrWin(n, i int) float64 {
	ls := arrLines(n)
	if i < 0 || i >= len(ls) {
		return 0
	}
	return (ls[i].to - ls[i].from) / rateArrival
}

// invCapTxt / invBoomTxt: los dos pies de la invitación (una frase cada uno).
var (
	invCapTxt  = []string{"Sin sello, sin remitente y sin gravedad. Huele a selva."}
	invBoomTxt = []string{"¡BUM! Y ahora, a la isla..."}
)

// endCapFn: la función de pie de pantalla de cada grupo de endCapTxt (para medir su ventana con los textos de fábrica).
func endCapFn(k int) func(t float64) string {
	two := k >= 6
	k %= 6
	stage := []int{endWalk, endDoor, endBed}[k%3]
	secret := k >= 3
	g := &Game{stealth: true, stealth2: two} // stealth decide solo el nº de jugadores (twoplayers.go): no depende del ajuste real
	e := &endState{stage: stage, trueEnd: secret, two: two}
	return func(t float64) string {
		e.t = t
		if stage == endBed {
			return g.bedCaption(e)
		}
		return g.walkCaption(e)
	}
}

// endCapEnd: hasta cuándo dura la parte del final (segundos de su reloj).
func endCapEnd(stage int, secret bool) float64 { return endLenFor(stage, secret) }

// rocketFlightFrom: el pie del vuelo solo cuenta desde que el cohete llega al espacio (rkSpace).
func rocketFlightFrom(t float64) string {
	if t < rkSpace {
		return ""
	}
	return rocketFlightLine(t)
}
