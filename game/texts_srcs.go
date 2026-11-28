package game

import (
	"fmt"
	"strings"
)

// Lista de FUENTES de textos editables: qué tabla del código va a qué sección de qué fichero de assets/text.
// Para añadir una tabla nueva: una entrada aquí (get/set), su fichero en textFileOrder/textFileHelp y regenerar con
// PH_WRITE_TEXT=1 go test -run TestExportText ./game/ (o go run ./tools/mktext).

// textFileOrder: ficheros de assets/text que lee y escribe el juego (en este orden).
func textFileOrder() []string {
	return []string{"invitados.json", "famosos.json", "vips.json", "policia.json", "fbi.json", "power_rangers.json",
		"asesinos.json", "enemigos.json", "duetos.json", "locales.json",
		"animaciones.json", "murrey.json", "infierno.json", "dormitorio.json", "eventos.json", "prensa.json", "nombres.json"}
}

// textFileHelp: cabecera de ayuda de cada fichero (va dentro del propio JSON, en "_ayuda").
var textFileHelp = map[string][]string{
	"invitados.json": {
		"INVITADOS: lo que dice la gente normal de la fiesta (los que no son famosos).",
		"'situaciones' = frases de globo por situación (cada una lleva su comentario con _ justo encima). 'saludos' = lo que dicen al acercarte.",
		"'gritos' = lo que gritan en sucesos concretos (fuego, apagón, cementerio, animadora).",
		"Cada situación es una LISTA: si la cambias, sustituye a la de fábrica entera (no se suma). Para volver a la de fábrica, borra la situación.",
		"Una frase es un texto o {\"es\": \"...\", \"en\": \"...\"}. Recomendado: 48 caracteres o menos.",
	},
	"famosos.json": {
		"FAMOSOS: lo que dicen los personajes con nombre (los de la tarjeta de personajes).",
		"'situaciones' = frases de globo de cualquier famoso. 'muletillas' = frases propias de CADA famoso (clave = su identificador interno, el 'slug').",
		"'manias' = frases de los personajes con tic que las gritan de vez en cuando. 'cuarta_pared' = lo que dice el que rompe la cuarta pared (te habla a ti, el jugador).",
		"Cada grupo es una LISTA: si la cambias, sustituye a la de fábrica entera. Para volver a la de fábrica, borra el grupo.",
	},
	"vips.json": {
		"VIPS: las 3 frases de cada VIP. Siempre TRES: las dos primeras las dice mientras habla, la tercera es la de ALARMA (cuando lo atacan).",
		"Hay que dejar exactamente 3 frases por VIP; si no, se usan las de fábrica.",
	},
	"policia.json": {
		"POLICÍA: lo que dicen los policías (y los militares y los SWAT, que comparten este banco).",
		"'situaciones' = frases por situación. 'radio' = lo que murmuran los refuerzos (están en inglés a propósito, como la radio).",
	},
	"fbi.json": {
		"FBI: lo que dicen los agentes del FBI. Mismas situaciones que la policía.",
	},
	"power_rangers.json": {
		"RANGERS: lo que dicen los Rangers cuando acuden. Mismas situaciones que la policía.",
	},
	"asesinos.json": {
		"ASESINOS: lo que dicen los asesinos (los enemigos que matan) al ser golpeados o capturados.",
	},
	"enemigos.json": {
		"ENEMIGOS: guardias y demás. Los guardias VIP gritan cuando te ven entrar en la zona VIP.",
		"Los zombis, el T-Rex y los demonios no hablan (usan sonidos). Satán y Murrey (Infierno) y los guardias del banco/comisaría tienen sus frases dentro de las escenas: llegarán en otra fase.",
	},
	"duetos.json": {
		"DUETOS: lo que se dicen dos famosos cuando se encuentran (clave = 'personaje1+personaje2').",
		"Se cambia SOLO el texto de cada paso; el orden de quién habla, el gesto y el color de la escena siguen en el código.",
		"Hay que dejar el MISMO número de frases que hay (un dueto de 4 pasos = 4 frases). 'generico_N' son los duetos de cualquier pareja.",
	},
	"locales.json": {
		"LOCALES: frases de cada sitio y de los de allí. 'por_fiesta' = lo que dicen los invitados del lugar (clave = tipo de fiesta).",
		"'charla_por_idioma' y 'gritos_por_idioma' = lo que dicen los locales en SU idioma (fr, it, de, es, en); no se traducen.",
		"'patinadores' = los chavales del skate park y del final; 'trucos' = lo que gritan al hacer un truco; 'alienigenas' = los de la estación espacial.",
	},
	"animaciones.json": {
		"ANIMACIONES: los textos de las escenas cinemáticas: intro, interludios (coche, barca, globo, cohete), preludios de la isla, llegada en helicóptero, fiesta de la isla, finales y la invitación.",
		"Cada grupo es una LISTA en el ORDEN en que salen las frases (un hueco = una frase: no cambies el número de frases). Cada hueco tiene una ventana de tiempo fija en pantalla.",
		"El comentario de cada grupo dice la 'longitud máxima segura' (caracteres que se leen en el tiempo que sale). Si te pasas, el juego avisa en la consola con el tiempo que necesita, pero NO corta ni cambia la animación: la frase puede solaparse con la siguiente.",
		"Quedan fuera por ahora las escenas de 2 jugadores de la intro y de algunos interludios (sus textos van dentro del código).",
	},
	"eventos.json": {
		"EVENTOS: las frases de los sucesos que ocurren en las fiestas: el perro, el mago, el póker, el karaoke, los vendedores, el equipo de limpieza, el detector de metales, las escenas de la calle, los guardias, los animales...",
		"Hay una sección por cada suceso (el nombre es el del fichero del código) y cada grupo es una variable del código. Son frases cortas en globos o iconos: máximo 48 caracteres.",
		"El número de frases de cada grupo es FIJO (el juego elige algunas por posición): cambia el texto de cada una pero no añadas ni quites.",
	},
	"prensa.json": {
		"PRENSA: los titulares y subtítulos de las PORTADAS del periódico que sale al acabar cada fiesta (una sección por fiesta y una de portadas comunes).",
		"Cada portada tiene su condición (qué ha pasado en la fiesta) dentro del código: aquí solo se cambia el texto. Titulares y subtítulos van en grupos separados, en el mismo orden: el nº de frases es fijo.",
		"Se pueden usar HUECOS entre llaves ({TT}, {W}, {T}, {H}, {V}, {F}, {G}, {I}, {N}, {M}); están explicados en cada grupo. Escríbelos exactamente igual. Las noticias interiores, los breves y las fotos no se pueden editar todavía.",
	},
	"nombres.json": {
		"NOMBRES: los nombres graciosos de los invitados corrientes, guardias, policías y médicos (los que salen al pasar el ratón por encima).",
		"No se traducen: son iguales en español e inglés. El número de nombres es fijo. Nombres de personas reales o de personajes: cámbiales UNA letra (política del proyecto). Quedan fuera los nombres de los famosos, que están en el editor de personajes.",
	},
	"murrey.json": {
		"MURREY: lo que dice la calavera en la estaca, su propuesta del 110 %, y lo que suelta en la última tarjeta de los dos finales.",
		"'estaca' y las tarjetas finales son listas que el juego sortea: puedes añadir o quitar frases. 'secuencia_110' son burbujas que avanzan con ENTER: sin límite de tiempo, pero máximo 48 caracteres para que quepan.",
		"Las tarjetas finales muestran cada frase 7 s menos lo que tarda en escribirse a máquina: el comentario de cada grupo da el máximo seguro.",
	},
	"infierno.json": {
		"INFIERNO: Murrey en el combate contra Satán, los pies de la caída y del trono y el final gracioso donde Murrey te da el premio.",
		"Los momentos del combate llevan un hueco fijo cada uno. Las burlas de derrota son una lista que gira. El final gracioso tiene 6 frases con tiempo fijo.",
	},
	"dormitorio.json": {
		"DORMITORIO: lo que dice el durmiente de la ventana del menú principal (con la fiesta viva y con cada premio), los dos de la cama doble en el menú de 2 jugadores, el periquito y los gags de la ventana.",
		"Los globos del durmiente giran en una lista: puedes poner más o menos frases. Los gags (OVNI, cacerola, pizza...) son un hueco por gag, con ventana fija.",
	},
}

// dialogueFiles: categoría del banco de diálogo -> fichero.
var dialogueFiles = map[string]string{
	"people": "invitados.json", "special_people": "famosos.json", "police": "policia.json",
	"killers": "asesinos.json", "fbi": "fbi.json", "power_rangers": "power_rangers.json",
}

var situationDesc = map[string]string{
	"dance_join":     "Se une a la pista de baile.",
	"dance_leave":    "Se cansa y deja de bailar.",
	"dance_annoyed":  "Le molestan o empujan mientras baila.",
	"greet":          "Saluda a alguien.",
	"scared":         "Se asusta (ve algo peligroso).",
	"saw_body":       "Ve un cadáver.",
	"drink":          "Bebe en la barra.",
	"dance_with":     "Baila acompañado.",
	"calling_police": "Llama a la policía.",
	"accused":        "Acusa al asesino.",
	"chatter":        "Charla suelta mientras está de pie (la más frecuente).",
	"understood":     "Acusa recibo de la orden de acudir.",
	"halt":           "Te da el alto.",
	"arrest":         "Te detiene.",
	"tired":          "Está cansado de perseguir.",
	"pain":           "Le han golpeado.",
	"caught":         "Le han atrapado.",
}

func dialogueDesc(g string) string {
	if d, ok := situationDesc[g]; ok {
		return d
	}
	if strings.HasPrefix(g, "chatter_") {
		return "Charla suelta, sólo en la fiesta de tipo '" + strings.TrimPrefix(g, "chatter_") + "' (se mezcla con la general)."
	}
	return ""
}

func buildTextSrcs() []*textSrc {
	var out []*textSrc

	// ---- banco de diálogo (people, special_people, police, fbi, power_rangers, killers) ----
	for _, cat := range dialogueCategories {
		cat := cat
		out = append(out, &textSrc{
			file: dialogueFiles[cat], section: "situaciones", dialogueCat: cat, max: textBubbleRunes, desc: dialogueDesc,
			help: "Frases por situación (globos sobre la cabeza).",
			get: func() map[string][]string {
				m := map[string][]string{}
				for sit, ls := range defaultDialogueBank()[cat] {
					m[sit] = append([]string(nil), ls...)
				}
				return m
			},
		})
	}

	// ---- saludos y gritos de la gente ----
	out = append(out, &textSrc{file: "invitados.json", section: "saludos", max: textBubbleRunes,
		help: "Lo que dice un invitado cuando pasas cerca (uno de cada tres es hablador).",
		desc: func(string) string { return "Saludo genérico de cualquier invitado." },
		get:  func() map[string][]string { return listGroup("generico", greetLines) },
		set:  func(_ string, ps []phrase) { greetLines = esOf(ps) }})

	shouts := []struct {
		name, desc string
		v          *[]string
	}{
		{"fuego", "Gritan cuando hay un incendio.", &fireCries},
		{"animadora", "Gritan cuando una animadora anima la fiesta.", &cheerShouts},
		{"cementerio", "Gritan en el cementerio al ver fantasmas.", &gyScreams},
		{"apagon", "Gritan cuando se va la luz.", &blackoutScreams},
	}
	out = append(out, &textSrc{file: "invitados.json", section: "gritos", max: textBubbleRunes,
		help: "Gritos de sucesos concretos.",
		desc: func(g string) string {
			for _, s := range shouts {
				if s.name == g {
					return s.desc
				}
			}
			return ""
		},
		get: func() map[string][]string {
			m := map[string][]string{}
			for _, s := range shouts {
				m[s.name] = append([]string(nil), (*s.v)...)
			}
			return m
		},
		set: func(g string, ps []phrase) {
			for _, s := range shouts {
				if s.name == g {
					*s.v = esOf(ps)
				}
			}
		}})

	// ---- famosos: muletillas, manías, deadpool ----
	var quirkAlias map[string][]string // slug -> claves de quirkLines que comparten la misma lista
	out = append(out, &textSrc{file: "famosos.json", section: "muletillas", max: textBubbleRunes,
		help: "Muletillas de cada famoso (clave = identificador interno del personaje). Salen al acercarte a él.",
		desc: func(g string) string { return "Muletillas de este personaje." },
		get: func() map[string][]string {
			m := map[string][]string{}
			for k, v := range catchphrases {
				m[k] = append([]string(nil), v...)
			}
			quirkAlias = map[string][]string{}
			for qk, q := range quirkLines {
				for k, c := range catchphrases {
					if len(q) > 0 && len(c) > 0 && &q[0] == &c[0] {
						quirkAlias[k] = append(quirkAlias[k], qk)
					}
				}
			}
			return m
		},
		set: func(g string, ps []phrase) {
			ls := esOf(ps)
			catchphrases[g] = ls
			for _, qk := range quirkAlias[g] {
				quirkLines[qk] = ls
			}
		}})
	out = append(out, &textSrc{file: "famosos.json", section: "manias", max: textBubbleRunes,
		help: "Frases de personajes con tic (los que gritan de vez en cuando por su cuenta).",
		desc: func(g string) string { return "Frases de este personaje con tic." },
		get: func() map[string][]string {
			m := map[string][]string{}
			for k, q := range quirkLines {
				alias := false
				for _, ks := range quirkAlias {
					for _, qk := range ks {
						if qk == k {
							alias = true
						}
					}
				}
				if !alias {
					m[k] = append([]string(nil), q...)
				}
			}
			return m
		},
		set: func(g string, ps []phrase) { quirkLines[g] = esOf(ps) }})
	out = append(out, &textSrc{file: "famosos.json", section: "cuarta_pared", max: textBubbleRunes,
		help: "El personaje que rompe la cuarta pared habla contigo (el jugador).",
		desc: func(string) string { return "Frases dirigidas al jugador." },
		get:  func() map[string][]string { return listGroup("cuarta_pared", deadpoolLines) },
		set:  func(_ string, ps []phrase) { deadpoolLines = esOf(ps) }})

	// ---- VIPs ----
	out = append(out, &textSrc{file: "vips.json", section: "frases", max: textBubbleRunes, fixedLen: true,
		help: "Tres frases por VIP: [0] y [1] las dice hablando, [2] es la de alarma.",
		desc: func(g string) string { return "Las 3 frases de este VIP: hablar, hablar, ALARMA." },
		get: func() map[string][]string {
			m := map[string][]string{}
			for _, d := range vipDefs {
				m[d.id] = pairsES(d.lines)
			}
			return m
		},
		set: func(g string, ps []phrase) {
			for i := range vipDefs {
				if vipDefs[i].id == g {
					vipDefs[i].lines = pairsFrom(ps, vipDefs[i].lines)
				}
			}
		}})

	// ---- policía: radio de los refuerzos ----
	out = append(out, &textSrc{file: "policia.json", section: "radio", raw: true, max: textBubbleRunes,
		help: "Murmullos de radio de los refuerzos (en inglés a propósito).",
		desc: func(string) string { return "Lo que murmuran los agentes de refuerzo." },
		get:  func() map[string][]string { return listGroup("refuerzos", copPhrases) },
		set:  func(_ string, ps []phrase) { copPhrases = esOf(ps) }})

	// ---- enemigos ----
	out = append(out, &textSrc{file: "enemigos.json", section: "guardias", max: textBubbleRunes,
		help: "Guardias.",
		desc: func(string) string {
			return "Gritan al verte entrar en la zona VIP (tres: sale una por guardia, en orden)."
		},
		get: func() map[string][]string { return listGroup("zona_vip", vipGuardShouts[:]) },
		set: func(_ string, ps []phrase) {
			for i := range vipGuardShouts {
				if i < len(ps) {
					vipGuardShouts[i] = ps[i].es
				}
			}
		}, fixedLen: true})

	// ---- duetos ----
	var duetKeys []string // clave de cada duetDefs[i] (igual que la de get)
	out = append(out, &textSrc{file: "duetos.json", section: "duetos", max: textBubbleRunes, fixedLen: true,
		help: "Un dueto = una lista con el texto de cada paso (mismo número de frases que hay).",
		desc: func(g string) string {
			if strings.HasPrefix(g, "generico_") {
				return "Dueto genérico: lo puede hacer cualquier pareja de famosos."
			}
			return "Dueto de esta pareja (un texto por paso; en la clave, el primero es el primer personaje)."
		},
		get: func() map[string][]string {
			m := map[string][]string{}
			duetKeys = duetKeys[:0]
			for _, d := range duetDefs {
				k := d.a + "+" + d.b
				for n := 2; m[k] != nil; n++ {
					k = fmt.Sprintf("%s+%s#%d", d.a, d.b, n)
				}
				duetKeys = append(duetKeys, k)
				m[k] = duetLines(d.steps)
			}
			for i, st := range duetGeneric {
				m[fmt.Sprintf("generico_%d", i+1)] = duetLines(st)
			}
			return m
		},
		set: func(g string, ps []phrase) {
			for i, k := range duetKeys {
				if k == g && i < len(duetDefs) {
					duetDefs[i].steps = withLines(duetDefs[i].steps, ps)
				}
			}
			var n int
			if _, err := fmt.Sscanf(g, "generico_%d", &n); err == nil && n >= 1 && n <= len(duetGeneric) {
				duetGeneric[n-1] = withLines(duetGeneric[n-1], ps)
			}
		}})

	// ---- locales ----
	out = append(out, &textSrc{file: "locales.json", section: "por_fiesta", max: textBubbleRunes,
		help: "Lo que dicen los invitados de cada fiesta sobre el sitio (clave = tipo de fiesta).",
		desc: func(g string) string {
			return "Frases sobre la fiesta de tipo «" + g + "» (a veces sustituyen a la charla normal)."
		},
		get: func() map[string][]string {
			m := map[string][]string{}
			for k, v := range venueLines {
				ls := make([]string, len(v))
				for i, l := range v {
					ls[i] = l.es
				}
				m[k] = ls
			}
			return m
		},
		set: func(g string, ps []phrase) {
			ls := make([]venueLine, len(ps))
			for i, p := range ps {
				en := p.en
				if en == "" {
					en = langDataEN[p.es]
				}
				if en == "" {
					en = p.es
				}
				ls[i] = venueLine{p.es, en}
			}
			venueLines[g] = ls
		}})
	// BATTLE ROYAL: what the ten guests shout at the player who hides in a corner (royale_hide.go)
	out = append(out, &textSrc{file: "locales.json", section: "gallina_battle_royal", max: textBubbleRunes,
		help: "Lo que gritan los invitados del BATTLE ROYAL al jugador que se esconde en una esquina (salen 3 de los 10 que van a por él).",
		desc: func(g string) string { return "Gritos contra el que se esconde («gallina»)." },
		get: func() map[string][]string {
			ls := make([]string, len(royHideLines))
			for i, l := range royHideLines {
				ls[i] = l.es
			}
			return map[string][]string{"gritos": ls}
		},
		set: func(g string, ps []phrase) {
			if g != "gritos" || len(ps) == 0 {
				return
			}
			ls := make([]venueLine, len(ps))
			for i, p := range ps {
				en := p.en
				if en == "" {
					en = langDataEN[p.es]
				}
				if en == "" {
					en = p.es
				}
				ls[i] = venueLine{p.es, en}
			}
			royHideLines = ls
		}})
	for _, sec := range []struct {
		name, help string
		m          *map[string][]string
	}{
		{"charla_por_idioma", "Charla de los locales en su idioma (clave = idioma: fr, it, de, es, en). Sin traducción.", &localChatter},
		{"gritos_por_idioma", "Gritos de los locales ante algo malo, en su idioma. Sin traducción.", &localShouts},
	} {
		sec := sec
		out = append(out, &textSrc{file: "locales.json", section: sec.name, raw: true, max: textBubbleRunes, help: sec.help,
			desc: func(g string) string { return "Idioma «" + g + "»." },
			get: func() map[string][]string {
				m := map[string][]string{}
				for k, v := range *sec.m {
					m[k] = append([]string(nil), v...)
				}
				return m
			},
			set: func(g string, ps []phrase) {
				(*sec.m)[g] = esOf(ps)
				for _, p := range ps {
					localRaw[p.es] = true
				}
			}})
	}
	out = append(out, &textSrc{file: "locales.json", section: "patinadores", max: 28,
		help: "Chavales del skate park y del final (globitos de la tarjeta: máximo 28 caracteres).",
		desc: func(g string) string {
			if g == "todos" {
				return "Frases de cualquiera de los tres."
			}
			return "Frases propias de este chaval (van antes que las de todos)."
		},
		get: func() map[string][]string {
			m := map[string][]string{"todos": pairsES(skaterLinesAll)}
			for k, v := range skaterLinesOwn {
				m[k] = pairsES(v)
			}
			return m
		},
		set: func(g string, ps []phrase) {
			if g == "todos" {
				skaterLinesAll = pairsFrom(ps, skaterLinesAll)
			} else {
				skaterLinesOwn[g] = pairsFrom(ps, skaterLinesOwn[g])
			}
		}})
	tricks := []struct {
		name string
		id   int
	}{{"ollie", trOllie}, {"giro_180", trSpin180}, {"giro_360", trSpin360}, {"agarre", trGrab}, {"kickflip", trKickflip},
		{"mortal_atras", trFlip}, {"caida", trWipeout}, {"pino", trHandplant}, {"giro_540", trSpin540}, {"heelflip", trHeelflip},
		{"tailwhip", trTailwhip}, {"barspin", trBarspin}, {"sin_manos", trNoHander}}
	out = append(out, &textSrc{file: "locales.json", section: "trucos", max: 28, fixedLen: true,
		help: "Grito de cada truco de skate (una sola frase cada uno).",
		desc: func(g string) string { return "Lo que grita al hacer el truco «" + g + "»." },
		get: func() map[string][]string {
			m := map[string][]string{}
			for _, t := range tricks {
				m[t.name] = []string{skaterTrickShout[t.id][0]}
			}
			return m
		},
		set: func(g string, ps []phrase) {
			for _, t := range tricks {
				if t.name == g {
					skaterTrickShout[t.id] = pairsFrom(ps, [][2]string{skaterTrickShout[t.id]})[0]
				}
			}
		}})
	out = append(out, &textSrc{file: "locales.json", section: "alienigenas", max: textBubbleRunes,
		help: "Los extraterrestres de la estación espacial.",
		desc: func(string) string { return "Charla de los alienígenas invitados." },
		get:  func() map[string][]string { return listGroup("charla", pairsES(alienLines)) },
		set:  func(_ string, ps []phrase) { alienLines = pairsFrom(ps, alienLines) }})
	out = append(out, buildAnimSrcs()...)
	return out
}

func duetLines(st []duetStep) []string {
	out := make([]string, len(st))
	for i, s := range st {
		out[i] = s.line
	}
	return out
}

// withLines: copia de los pasos con otro texto (el resto del paso queda igual).
func withLines(st []duetStep, ps []phrase) []duetStep {
	out := append([]duetStep(nil), st...)
	for i := range out {
		if i < len(ps) {
			out[i].line = ps[i].es
		}
	}
	return out
}
