package game

import (
	"fmt"
	"math"
	"strings"
)

// ---------------------------------------------------------------------------
// TEXTOS EDITABLES, FASE 2 (v1.9.1): animaciones, Murrey, Infierno, dormitorio y sucesos. Las tablas de frases
// de las animaciones (intro, interludios, preludios, llegada, finales...) viven en el código con su ventana de tiempo
// fija; aquí se enlazan con assets/text/{animaciones,murrey,infierno,dormitorio,...}.json con el mismo cargador que
// la fase 1 (texts.go). Cada grupo es una lista en el ORDEN de los huecos de la animación: el número de frases es
// fijo (un hueco = una frase) salvo en las listas que el juego sortea. La ventana de cada hueco (win) sirve para
// avisar si el usuario escribe una frase que no da tiempo a leer (readNeed frente a ventana) y para calcular el
// "máximo seguro" que se escribe en la ayuda del JSON. Nada se corta.
// ---------------------------------------------------------------------------

// animTab: un grupo (una lista de frases) de una sección.
type animTab struct {
	name, desc string
	get        func() []string
	put        func(ps []phrase)
	win        func(i int, text string) float64 // segundos reales que sale la frase i (<= 0: sin ventana)
	fixed      bool                             // el nº de frases es el de los huecos
	en         func(i int) string               // inglés de fábrica de la frase i, si no está en langDataEN
	free       string                           // si no hay ventana: qué decir del largo
}

// animSection: una sección (tablas de una pantalla) como fuente de textos.
func animSection(file, section, help string, tabs ...animTab) *textSrc {
	by := map[string]*animTab{}
	fixedOf := map[string]bool{}
	hasWin := false
	for i := range tabs {
		by[tabs[i].name] = &tabs[i]
		fixedOf[tabs[i].name] = tabs[i].fixed
		if tabs[i].win != nil {
			hasWin = true
		}
	}
	s := &textSrc{file: file, section: section, help: help, fixedOf: fixedOf,
		desc: func(g string) string {
			if t := by[g]; t != nil {
				return t.desc
			}
			return ""
		},
		get: func() map[string][]string {
			m := map[string][]string{}
			for _, t := range tabs {
				m[t.name] = t.get()
			}
			return m
		},
		set: func(g string, ps []phrase) {
			if t := by[g]; t != nil {
				t.put(ps)
			}
		}}
	for _, t := range tabs {
		if t.en != nil {
			if s.enOf == nil {
				m := map[string]*animTab{}
				s.enOf = func(g string, i int) string {
					if x := m[g]; x != nil && x.en != nil {
						return x.en(i)
					}
					return ""
				}
				s.enMap = m
			}
			tt := t
			s.enMap[t.name] = &tt
		}
	}
	s.win = func(g string, i int, text string) float64 {
		if t := by[g]; t != nil && t.win != nil {
			return t.win(i, text)
		}
		return 0
	}
	if !hasWin {
		s.win = nil
	}
	s.freeNote = "Sin ventana de tiempo calculada para este texto: recomendado " + fmt.Sprint(textBubbleRunes) + " caracteres o menos (cabe en un globo)."
	s.freeOf = map[string]string{}
	for _, t := range tabs {
		if t.free != "" {
			s.freeOf[t.name] = t.free
		}
	}
	return s
}

// ---- constructores de grupos --------------------------------------------------------------------------------------

func fixedWin(w float64) func(int, string) float64 { return func(int, string) float64 { return w } }

// strTab: una lista de textos ([]string).
func strTab(name, desc string, p *[]string, fixed bool, win func(int, string) float64) animTab {
	return animTab{name: name, desc: desc, fixed: fixed, win: win,
		get: func() []string { return append([]string(nil), (*p)...) },
		put: func(ps []phrase) { *p = esOf(ps) }}
}

// pairTab: una lista de pares [ES, EN] que se puede alargar o acortar.
func pairTab(name, desc string, p *[][2]string, win func(int, string) float64) animTab {
	orig := append([][2]string(nil), (*p)...)
	return animTab{name: name, desc: desc, win: win,
		get: func() []string { return pairsES(*p) },
		put: func(ps []phrase) { *p = pairsFromOrig(ps, orig) }}
}

// pairFixedTab: un array/lista de pares de largo fijo (se escribe en el sitio).
func pairFixedTab(name, desc string, view func() [][2]string, win func(int, string) float64) animTab {
	orig := append([][2]string(nil), view()...)
	return animTab{name: name, desc: desc, fixed: true, win: win,
		get: func() []string { return pairsES(view()) },
		put: func(ps []phrase) {
			v := view()
			np := pairsFromOrig(ps, orig)
			for i := range v {
				if i < len(np) {
					v[i] = np[i]
				}
			}
		}}
}

// pairVarTab: una sola frase [ES, EN] suelta.
func pairVarTab(name, desc string, p *[2]string) animTab {
	orig := *p
	return animTab{name: name, desc: desc, fixed: true,
		get: func() []string { return []string{p[0]} },
		put: func(ps []phrase) {
			if len(ps) > 0 {
				*p = pairsFromOrig(ps[:1], [][2]string{orig})[0]
			}
		}}
}

// pairsFromOrig: pares a partir de las frases; el inglés es el dado, o el de langDataEN, o el de fábrica de ese hueco.
func pairsFromOrig(ps []phrase, orig [][2]string) [][2]string {
	out := make([][2]string, len(ps))
	for i, p := range ps {
		en := p.en
		if en == "" {
			en = langDataEN[p.es]
		}
		if en == "" && i < len(orig) && orig[i][0] == p.es {
			en = orig[i][1]
		}
		if en == "" {
			en = p.es
		}
		out[i] = [2]string{p.es, en}
	}
	return out
}

// slotTab: una tabla de huecos de cualquier tipo, con el texto y la ventana de cada uno; los huecos con texto vacío
// (que la tabla usa de silencio) no cuentan.
func slotTab[T any](name, desc string, p *[]T, text func(*T) *string, win func(T) float64) animTab {
	var idx []int
	for i := range *p {
		if *text(&(*p)[i]) != "" {
			idx = append(idx, i)
		}
	}
	t := animTab{name: name, desc: desc, fixed: true,
		get: func() []string {
			out := make([]string, len(idx))
			for k, i := range idx {
				out[k] = *text(&(*p)[i])
			}
			return out
		},
		put: func(ps []phrase) {
			for k, i := range idx {
				if k < len(ps) {
					*text(&(*p)[i]) = ps[k].es
				}
			}
		}}
	if win != nil {
		wins := make([]float64, len(idx))
		for k, i := range idx {
			wins[k] = win((*p)[i])
		}
		t.win = func(i int, _ string) float64 {
			if i >= 0 && i < len(wins) {
				return wins[i]
			}
			return 0
		}
	}
	return t
}

// capRow: una línea de pie "hasta el segundo to".
type capRow = struct {
	to   float64
	text string
}

// capTab: pies de pantalla (hasta el segundo `to` de su reloj; end = hasta cuándo dura el último). rate: velocidad del reloj.
func capTab(name, desc string, p *[]capRow, rate, end float64) animTab {
	prev := make([]float64, len(*p))
	last := 0.0
	for i, r := range *p {
		prev[i] = last
		last = r.to
	}
	return slotTab(name, desc, p, func(r *capRow) *string { return &r.text }, func(r capRow) float64 { return 0 }).
		withWins(func() []float64 {
			var w []float64
			for i, r := range *p {
				if r.text == "" {
					continue
				}
				to := math.Min(r.to, end)
				w = append(w, (to-prev[i])/rate)
			}
			return w
		}())
}

func (t animTab) withWins(w []float64) animTab {
	t.win = func(i int, _ string) float64 {
		if i >= 0 && i < len(w) {
			return w[i]
		}
		return 0
	}
	return t
}

// sampledTab: una función de pie por tiempo ("qué frase sale en el segundo t"), con los textos de fábrica en orden. La
// ventana de cada frase se mide una vez, con los textos de fábrica; para cambiar la frase i, la función tiene que
// leerla de la tabla *txt (la función del juego se edita para que lo haga).
func sampledTab(name, desc string, txt *[]string, f func(t float64) string, end, rate float64) animTab {
	return sampledTabC(name, desc, txt, f, end, twoClock{base: rate})
}

// sampledTabC: lo mismo para una escena con reloj propio (las de 2 jugadores, con tramos lentos: readtime.go).
func sampledTabC(name, desc string, txt *[]string, f func(t float64) string, end float64, clk twoClock) animTab {
	fac := append([]string(nil), (*txt)...)
	wins := sampleWindowsC(f, end, clk, fac)
	return strTab(name, desc, txt, true, func(i int, _ string) float64 {
		if i >= 0 && i < len(wins) {
			return wins[i]
		}
		return 0
	})
}

// sampleWindows: para cada texto de fac, la duración REAL (segundos de pantalla) de su tramo más corto en f(t), t en [0,end).
func sampleWindows(f func(t float64) string, end, rate float64, fac []string) []float64 {
	return sampleWindowsC(f, end, twoClock{base: rate}, fac)
}

// sampleWindowsC: igual con un reloj de escena (segundos reales = clk.span).
func sampleWindowsC(f func(t float64) string, end float64, clk twoClock, fac []string) []float64 {
	const step = 1.0 / 120
	out := make([]float64, len(fac))
	for i := range out {
		out[i] = 0
	}
	cur, start := "", 0.0
	flush := func(t float64) {
		if cur == "" {
			return
		}
		for i, s := range fac {
			if s == cur {
				d := clk.span(start, t)
				if out[i] == 0 || d < out[i] {
					out[i] = d
				}
			}
		}
	}
	for t := 0.0; t <= end+step; t += step {
		s := ""
		if t < end {
			s = f(t)
		}
		if s != cur {
			flush(t)
			cur, start = s, t
		}
	}
	return out
}

// ---- las secciones --------------------------------------------------------------------------------------------------

const fixedNote = " Un hueco = una frase: no cambies el nº de frases."

func buildAnimSrcs() []*textSrc {
	var out []*textSrc
	say := func(s saySlot) string { return "" }
	_ = say
	sayText := func(s *saySlot) *string { return &s.text }
	sayWin := func(rate float64) func(saySlot) float64 { return func(s saySlot) float64 { return (s.b - s.a) / rate } }
	sayWinC := func(c twoClock) func(saySlot) float64 { return func(s saySlot) float64 { return c.span(s.a, s.b) } }

	// ===== animaciones.json =====
	out = append(out, animSection("animaciones.json", "intro",
		"La INTRO (el piso del vecino a las 3:47): los pies de pantalla de la escena para 1 jugador.",
		capTab("pies", "Los pies de pantalla de la intro, en orden (salen uno tras otro mientras pasa la escena de 1 jugador).", &introCaps, rateIntro, inCard)))

	out = append(out, animSection("animaciones.json", "interludio_coche",
		"INTERLUDIO del coche (camino a la siguiente fiesta, 1 jugador).",
		capTab("pies", "Pies de pantalla del coche, en orden (abajo del todo).", &interCaps, rateInterCar, itFadeOut-1),
		strTab("murmullos", "Lo que murmura el héroe por la calle, de uno en uno y vuelta a empezar (puedes poner más o menos).", &interMutters, false,
			fixedWin(interMutterShow/rateInterCar)),
		strTab("murmullos_j1_2j", "Con 2 jugadores: lo que murmura el azul (el paciente), por orden.", &interTwoLines[0], true, func(i int, _ string) float64 { // el azul habla en la calle del coche (dos globos)
			if i == 0 || i == 1 {
				sl := carTwoSays()[[]int{0, 4}[i]]
				return interTwoClock.span(sl.a, sl.b)
			}
			return 0
		}),
		strTab("murmullos_j2_2j", "Con 2 jugadores: lo que protesta el rojo (el nervioso), por orden.", &interTwoLines[1], true, func(i int, _ string) float64 { // el rojo protesta en la azotea del cohete (los dos primeros)
			if i == 0 || i == 1 {
				sl := rocketTwoSays()[[]int{1, 3}[i]]
				return rktTwoClock.span(sl.a, sl.b)
			}
			return 0
		})))

	out = append(out, animSection("animaciones.json", "interludio_barco",
		"INTERLUDIO de la barca (sale tras algunas fiestas del mar).",
		slotTab("pies", "Pies de pantalla de la barca.", &boatCaps, sayText, sayWin(rateInterBoat)),
		slotTab("globos_1j", "Globos del héroe con 1 jugador (en orden).", &boatSay1P, sayText, sayWin(rateInterBoat)),
		slotTab("globos_2j", "Globos de los dos jugadores (azul y rojo se alternan, en orden).", &boatSay2P, sayText, sayWinC(boatTwoClock))))

	out = append(out, animSection("animaciones.json", "interludio_globo",
		"INTERLUDIO del globo aerostático.",
		slotTab("pies", "Pies de pantalla del globo.", &balloonCaps, sayText, sayWin(rateInterBal)),
		slotTab("globos_1j", "Globos del héroe con 1 jugador (en orden).", &balloonSay1P, sayText, sayWin(rateInterBal)),
		slotTab("globos_2j", "Globos de los dos jugadores (en orden).", &balloonSay2P, sayText, sayWinC(balTwoClock))))

	out = append(out, animSection("animaciones.json", "interludio_cohete",
		"INTERLUDIO del cohete (la azotea, el guardia del billete y el vuelo a la estación espacial).",
		capTab("pies", "Pies de pantalla de la azotea y la cuenta atrás, en orden.", &rocketCaps, rateInterRkt, rkSpace),
		slotTab("globos", "Globos de la azotea: el héroe y el guardia (en orden).", &rocketSays, sayText, sayWin(rateInterRkt)),
		sampledTab("vuelo", "Pies de pantalla del vuelo hasta el aparcamiento, en orden.", &rocketFlightTxt, rocketFlightFrom, rocketLen, rateInterRkt)))

	out = append(out, animSection("animaciones.json", "preludios",
		"PRELUDIOS de la isla (la carta en gravedad cero, el oxígeno que se acaba y la pista de aterrizaje).",
		slotTab("carta_globos", "Globos del preludio de la carta (en orden).", &preLetterLines, func(l *preLine) *string { return &l.s }, func(l preLine) float64 { return (l.b - l.a) / ratePrelude }),
		sampledTab("carta_pies", "Pies de pantalla del preludio de la carta, en orden.", &preLetterCaps, preLetterCaption, preLetterLen, ratePrelude),
		slotTab("oxigeno_globos", "Globos del preludio del oxígeno (en orden).", &preBadLines, func(l *preLine) *string { return &l.s }, func(l preLine) float64 { return (l.b - l.a) / ratePrelude }),
		sampledTab("oxigeno_pies", "Pies de pantalla del preludio del oxígeno, en orden.", &preBadCaps, preBadCaption, preBadLen, ratePrelude),
		sampledTab("oxigeno_altavoz", "Los carteles de ALERTA del altavoz de la estación (arriba de la pantalla), en orden.", &preAlarmTxt, preAlarm, preBadLen, ratePrelude),
		slotTab("isla_globos", "Globos del preludio de la isla (en orden).", &preIslandLines, func(l *preLine) *string { return &l.s }, func(l preLine) float64 { return (l.b - l.a) / ratePrelude }),
		sampledTab("isla_pies", "Pies de pantalla del preludio de la isla, en orden.", &preIslandCaps, preIslandCaption, preIslandLen, ratePrelude)))

	out = append(out, animSection("animaciones.json", "llegada",
		"LLEGADA en helicóptero a la isla (se ve tras la carta).",
		strTab("globos_1j", "Globos del héroe con 1 jugador, en orden.", &arrSay1P, true, func(i int, _ string) float64 { return arrWin(1, i) }),
		strTab("globos_2j", "Globos con 2 jugadores (azul y rojo), en orden.", &arrSay2P, true, func(i int, _ string) float64 { return arrWin(2, i) })))

	out = append(out, animSection("animaciones.json", "fiesta_isla",
		"La FIESTA de la isla (final secreto): globos de los invitados, del DJ y los pies de pantalla.",
		slotTab("globos", "Globos de la fiesta: héroes, rex y algunos invitados (en orden; las de J2 solo salen con 2 jugadores).", &partyLines, func(l *partyLine) *string { return &l.s }, func(l partyLine) float64 { return (l.b - l.a) / rateParty }),
		slotTab("dj", "Lo que dice el DJ Gabbo (en orden).", &djLines, func(l *partyLine) *string { return &l.s }, func(l partyLine) float64 { return (l.b - l.a) / rateParty }),
		sampledTab("pies", "Pies de pantalla de la fiesta, en orden.", &partyCapTxt, partyCaption, partyFlashAt+0.5, rateParty)))

	out = append(out, animSection("animaciones.json", "finales",
		"FINALES: el paseo a casa, la puerta, la cama (final normal y final secreto, con 1 y con 2 jugadores) y «mientras, en casa».",
		sampledTab("casa", "«Mientras, en casa...»: pies de pantalla de la escena del dormitorio tras el primer final, en orden.", &homeCapTxt, homeCaption, homeLen, rateEndHome),
		sampledTab("calle_normal_1j", "Final normal, 1 jugador: el paseo (calle) a casa, en orden.", &endCapTxt[0], endCapFn(0), endCapEnd(endWalk, false), rateEndWalk),
		sampledTab("puerta_normal_1j", "Final normal, 1 jugador: la puerta, en orden.", &endCapTxt[1], endCapFn(1), endCapEnd(endDoor, false), rateEndWalk),
		sampledTab("cama_normal_1j", "Final normal, 1 jugador: la cama, en orden.", &endCapTxt[2], endCapFn(2), endCapEnd(endBed, false), 1),
		sampledTab("calle_secreto_1j", "Final secreto, 1 jugador: la calle, en orden.", &endCapTxt[3], endCapFn(3), endCapEnd(endWalk, true), 1),
		sampledTab("puerta_secreto_1j", "Final secreto, 1 jugador: la puerta, en orden.", &endCapTxt[4], endCapFn(4), endCapEnd(endDoor, true), rateEndWalk),
		sampledTab("cama_secreto_1j", "Final secreto, 1 jugador: la cama, en orden.", &endCapTxt[5], endCapFn(5), endCapEnd(endBed, true), 1),
		sampledTabC("calle_normal_2j", "Final normal, 2 jugadores: la calle, en orden.", &endCapTxt[6], endCapFn(6), endCapEnd(endWalk, false), endTwoClock(endWalk, false)),
		sampledTabC("puerta_normal_2j", "Final normal, 2 jugadores: la puerta, en orden.", &endCapTxt[7], endCapFn(7), endCapEnd(endDoor, false), endTwoClock(endDoor, false)),
		sampledTabC("cama_normal_2j", "Final normal, 2 jugadores: la cama, en orden.", &endCapTxt[8], endCapFn(8), endCapEnd(endBed, false), endTwoClock(endBed, false)),
		sampledTabC("calle_secreto_2j", "Final secreto, 2 jugadores: la calle, en orden.", &endCapTxt[9], endCapFn(9), endCapEnd(endWalk, true), endTwoClock(endWalk, true)),
		sampledTabC("puerta_secreto_2j", "Final secreto, 2 jugadores: la puerta, en orden.", &endCapTxt[10], endCapFn(10), endCapEnd(endDoor, true), endTwoClock(endDoor, true)),
		sampledTabC("cama_secreto_2j", "Final secreto, 2 jugadores: la cama, en orden.", &endCapTxt[11], endCapFn(11), endCapEnd(endBed, true), endTwoClock(endBed, true))))

	out = append(out, animSection("animaciones.json", "invitacion",
		"La INVITACIÓN a la isla (el sobre que llega a la estación espacial).",
		strTab("pie_llegada", "El pie de pantalla cuando llega el sobre (1 sola frase).", &invCapTxt, true, fixedWin(invArriveLen-invCapAt-invCapFade)),
		strTab("pie_explosion", "El pie tras el «¡BUM!» (1 sola frase).", &invBoomTxt, true, fixedWin(invBlackAt-invBoomTextAt-invBoomFade)),
		invTalkTab("globos_2j_sobre_cerrado", "Con 2 jugadores, mientras esperan al abrir el sobre (se repiten en bucle).", invWait),
		invTalkTab("globos_2j_abrir", "Con 2 jugadores, al abrir el sobre.", invOpen),
		invTalkTab("globos_2j_carta", "Con 2 jugadores, al leer la carta.", invRead),
		invTalkTab("globos_2j_cuenta_atras", "Con 2 jugadores, en la cuenta atrás.", invCount),
		invTalkTab("globos_2j_explosion", "Con 2 jugadores, en la explosión.", invBoom)))

	// ===== murrey.json =====
	out = append(out, animSection("murrey.json", "estaca",
		"Murrey en su estaca (Miami, crucero, cementerio): lo que suelta mientras no deja de hablar. Salen al azar.",
		strTab("frases", "Todo lo que dice Murrey en la estaca, al azar (puedes poner más o menos).", &murrayLines, false, nil)))
	out = append(out, animSection("murrey.json", "secuencia_110",
		"La secuencia del 110 % (Murrey te habla en el menú tras completar el juego). Cada texto es una burbuja con ENTER para seguir.",
		pairTab("propuesta", "La propuesta del 110 %: una burbuja por frase, por orden.", &murrayProposal, nil).freeText(murreyFree),
		pairTab("tras_el_infierno", "La primera vez que vuelves al menú tras el Infierno.", &murrayTold, nil).freeText(murreyFree),
		pairVarTab("codigo_titulo", "El título de la tarjeta del código.", &murreyDebugTitle).freeText(murreyCodeFree),
		pairVarTab("codigo_final_infierno", "Bajo las flechas, al final del Infierno.", &murreyCodeFull).freeText(murreyCodeFree),
		pairVarTab("codigo_menu", "Bajo las flechas, en el menú (más breve).", &murreyCodeShort).freeText(murreyCodeFree),
		pairTab("charla_menu", "Lo que dice solo el Murrey fijo del menú (el globo tiene 2 líneas).", &murreyChat, nil).freeText("Globo del menú: máximo 36 caracteres (2 líneas)."),
		pairVarTab("pregunta", "La pregunta: «una última fiesta, ¿vienes?» (1 jugador).", &murrayAskLine).freeText(murreyFree),
		pairVarTab("pregunta_2j", "La misma pregunta con 2 jugadores.", &murrayAskLine2).freeText(murreyFree),
		pairVarTab("otra_vuelta", "Cuando ya ganaste el Infierno: ¿otra vuelta?", &murrayAgain).freeText(murreyFree),
		pairVarTab("otra_vuelta_2j", "Lo mismo con 2 jugadores.", &murrayAgain2).freeText(murreyFree),
		pairVarTab("animo", "Su respuesta al ACEPTAR.", &murrayCheer).freeText(murreyFree),
		pairVarTab("animo_2j", "Su respuesta al ACEPTAR con 2 jugadores.", &murrayCheer2).freeText(murreyFree),
		pairVarTab("icono", "El texto junto al icono de Murrey en el menú (2 líneas).", &murrayIconText).freeText(murreyFree),
		pairVarTab("ayuda", "La línea de ayuda bajo el diálogo.", &murrayHint).freeText(murreyFree)))
	secWin := func(i int, text string) float64 { return finSayEvery - finTypeLen(text) }
	out = append(out, animSection("murrey.json", "tarjeta_final_secreto",
		"Murrey en la última tarjeta del FINAL SECRETO («FIN»): una frase nueva cada 7 s, en orden aleatorio.",
		pairTab("frases", "Frases de Murrey tras el «FIN» (puedes poner más o menos).", &finMurrayLines, secWin)))
	out = append(out, animSection("murrey.json", "tarjeta_final_normal",
		"Murrey en la última tarjeta del FINAL NORMAL («¿ FINAL ?»): pistas y quejas, una cada 7 s.",
		pairTab("frases", "Frases de Murrey en el final normal (puedes poner más o menos; que no se repitan con las del secreto).", &finMurrayLinesNormal, secWin)))

	out = append(out, murfxTextSections()...) // area C: progress lines, hints, goodbye, trips, budgie, Keny (texts_murfx.go)

	// ===== infierno.json =====
	out = append(out, animSection("infierno.json", "murrey_combate",
		"Murrey en el combate contra Satán: lo que comenta desde la grada en cada momento.",
		pairFixedTab("momentos", "Por orden: inicio, el jefe se levanta, esqueleto, mitad de vida, último golpe.", func() [][2]string { return hellMurLines[:] }, nil),
		pairTab("derrotas", "Las burlas de la pantalla de derrota, una por muerte y vuelta a empezar (puedes poner más o menos).", &hellMurDeath, nil)))
	out = append(out, animSection("infierno.json", "caida_y_trono",
		"Los pies de pantalla de la caída al Infierno y de la escena del trono.",
		pairFixedTab("caida", "La caída al Infierno: pies de pantalla, en orden.", func() [][2]string { return hellFallCaptions }, func(i int, _ string) float64 {
			if i == 0 {
				return 2.7
			}
			return hellFallLand - 0.05 - 3.8
		}),
		pairFixedTab("trono", "La escena del trono (cuando ganas): pies de pantalla, en orden.", func() [][2]string { return hellEndCaptions }, func(i int, _ string) float64 {
			if i == 0 {
				return hellSitT + hellTransformT*0.55
			}
			return hellTransformT*0.45 + hellHoldT + hellFadeT*0.6
		})))
	out = append(out, animSection("infierno.json", "final_gracioso",
		"El FINAL GRACIOSO de Murrey (te entrega el premio): lo que dice en su globo, en orden.",
		slotTab("frases", "Lo que dice Murrey en el final gracioso (una por hueco, en orden; se escribe a máquina).", &hellFinaleCaps,
			func(c *hellCap) *string { return &c.s[0] }, func(c hellCap) float64 { return c.b - c.a }).withPairEN(&hellFinaleCaps)))

	// ===== dormitorio.json =====
	tierNames := []struct {
		name string
		id   int
	}{{"bronce", tierBronze}, {"plata", tierSilver}, {"oro", tierGold}}
	var dorm []animTab
	for _, tn := range tierNames {
		tn := tn
		dorm = append(dorm, animTab{name: "durmiente_" + tn.name, fixed: false,
			desc: "Lo que dice el durmiente de la ventana del menú cuando la fiesta de enfrente ya está apagada (premio " + tn.name + ").",
			get:  func() []string { return append([]string(nil), sleeperLinesByTier[tn.id]...) },
			put:  func(ps []phrase) { sleeperLinesByTier[tn.id] = esOf(ps) }})
	}
	dorm = append(dorm, strTab("durmiente_normal", "Lo que dice el durmiente de la ventana del menú mientras la fiesta sigue viva (y en la intro).", &sleeperLines, false, nil))
	for _, tn := range tierNames {
		tn := tn
		for pl := 0; pl < 2; pl++ {
			pl := pl
			who := "el azul, paciente"
			if pl == 1 {
				who = "el rojo, nervioso"
			}
			dorm = append(dorm, animTab{name: fmt.Sprintf("dos_camas_%s_j%d", tn.name, pl+1),
				desc: "Menú de 2 jugadores con la fiesta apagada (premio " + tn.name + "): lo que dice " + who + ".",
				get:  func() []string { return append([]string(nil), menuTwoLinesByTier[tn.id][pl]...) },
				put: func(ps []phrase) {
					v := menuTwoLinesByTier[tn.id]
					v[pl] = esOf(ps)
					menuTwoLinesByTier[tn.id] = v
				}})
		}
	}
	dorm = append(dorm,
		strTab("dos_camas_normal_j1", "Menú de 2 jugadores con la fiesta viva: lo que murmura el azul (paciente).", &menuLines1, false, nil),
		strTab("dos_camas_normal_j2", "Menú de 2 jugadores con la fiesta viva: lo que grita el rojo (nervioso).", &menuLines2, false, nil),
		strTab("periquito_ruidoso", "El periquito de la habitación con la fiesta viva (por orden).", &budgieLoud, false, nil),
		strTab("periquito_tranquilo", "El periquito con la fiesta apagada (por orden).", &budgieQuiet, false, nil),
		bedGagTab())
	out = append(out, animSection("dormitorio.json", "habitacion", "El durmiente de la ventana (menú principal y menú de 2 jugadores), el periquito y los gags de la ventana de la habitación.", dorm...))

	// ===== invitados.json: excusas =====
	out = append(out, &textSrc{file: "invitados.json", section: "excusas", max: textBubbleRunes,
		help: "Lo que dice un testigo cuando le piden que acuse al asesino y se quiere escaquear.",
		desc: func(string) string {
			return "Excusas de un testigo que no quiere hablar (salen al azar, una por testigo)."
		},
		get: func() map[string][]string {
			ls := make([]string, len(excuseLines))
			for i, l := range excuseLines {
				ls[i] = l.es
			}
			return map[string][]string{"testigo": ls}
		},
		set: func(_ string, ps []phrase) {
			old := append([]excuseLine(nil), excuseLinesFactory...)
			excuseLines = make([]excuseLine, len(ps))
			for i, p := range ps {
				en := p.en
				if en == "" {
					en = langDataEN[p.es]
				}
				if en == "" && i < len(old) && old[i].es == p.es {
					en = old[i].en
				}
				if en == "" {
					en = p.es
				}
				excuseLines[i] = excuseLine{p.es, en}
			}
		}})
	out = append(out, buildPevSrcs()...)
	out = append(out, buildPressSrcs()...)
	out = append(out, namesSrc())
	for _, s := range out { // los globos (no los pies de pantalla) tienen un ancho máximo: 48 caracteres, solo se avisa
		if s.file == "murrey.json" || s.file == "eventos.json" || s.file == "dormitorio.json" || s.section == "murrey_combate" {
			s.max = textBubbleRunes
		}
	}
	return out
}

// buildPevSrcs: las tablas de frases de los sucesos de las fiestas (texts_pev_gen.go), una sección por fichero de código.
// Todas de largo fijo: el juego elige algunas por posición (la primera, la de la victoria...), así que no se pueden
// añadir ni quitar frases, solo cambiarlas.
func buildPevSrcs() []*textSrc {
	var out []*textSrc
	var cur string
	var tabs []animTab
	flush := func() {
		if cur != "" {
			out = append(out, animSection("eventos.json", cur,
				"Frases de los sucesos de fiesta definidos en el fichero de código "+cur+".go (animales, guardias, vendedores, juegos, escenas de la calle...). Cada grupo es una variable del código.", tabs...))
		}
		tabs = nil
	}
	for _, e := range pevRegistry {
		if e.file != cur {
			flush()
			cur = e.file
		}
		tabs = append(tabs, strTab(e.name, "Frases del suceso «"+e.file+"»: salen en globos o iconos sobre los personajes del suceso (variable "+e.name+").",
			e.p, true, nil).freeText("Globo o icono corto: recomendado "+fmt.Sprint(textBubbleRunes)+" caracteres o menos. Sin ventana de tiempo fija."))
	}
	flush()
	return out
}

// ---- piezas de los grupos que no son tablas simples ---------------------------------------------------------------

// hellCap: el tipo de una línea de hellFinaleCaps.
type hellCap = struct {
	a, b float64
	s    [2]string
}

// withPairEN: los textos de hellFinaleCaps llevan su inglés en s[1]: al poner el español nuevo se actualiza (mismo
// criterio que los pares de las otras tablas: el dado, o el de la tabla de traducciones, o el de fábrica).
func (t animTab) withPairEN(p *[]hellCap) animTab {
	orig := append([]hellCap(nil), (*p)...)
	put := t.put
	t.put = func(ps []phrase) {
		put(ps)
		for i := range *p {
			if i < len(ps) {
				en := ps[i].en
				if en == "" {
					en = langDataEN[ps[i].es]
				}
				if en == "" && i < len(orig) && orig[i].s[0] == ps[i].es {
					en = orig[i].s[1]
				}
				if en == "" {
					en = ps[i].es
				}
				(*p)[i].s[1] = en
			}
		}
	}
	return t
}

func bedGagTab() animTab {
	var idx []int
	for i, g := range bedGags {
		if g.text != "" {
			idx = append(idx, i)
		}
	}
	wins := make([]float64, len(idx))
	for k, i := range idx {
		wins[k] = 0.9 * bedGags[i].dur
	}
	return animTab{name: "gags_ventana", fixed: true,
		desc: "Los pies de los gags de la ventana de la habitación (OVNI, cacerola, pizza, fantasma, cuadro, mando, despertador), en el orden del juego. Cuadro estrecho: máximo 30 caracteres para que quepa en la ventana.",
		win: func(i int, _ string) float64 {
			if i >= 0 && i < len(wins) {
				return wins[i]
			}
			return 0
		},
		get: func() []string {
			out := make([]string, len(idx))
			for k, i := range idx {
				out[k] = bedGags[i].text
			}
			return out
		},
		put: func(ps []phrase) {
			for k, i := range idx {
				if k < len(ps) {
					bedGags[i].text = ps[k].es
				}
			}
		}}
}

func invTalkTab(name, desc string, phase int) animTab {
	d := invTalks[phase]
	wins := make([]float64, len(d.l))
	for i, l := range d.l {
		wins[i] = l.to - l.from
	}
	return animTab{name: name, desc: desc, fixed: true,
		win: func(i int, _ string) float64 {
			if i >= 0 && i < len(wins) {
				return wins[i]
			}
			return 0
		},
		get: func() []string {
			out := make([]string, len(invTalks[phase].l))
			for i, l := range invTalks[phase].l {
				out[i] = l.s
			}
			return out
		},
		put: func(ps []phrase) {
			l := invTalks[phase].l
			for i := range l {
				if i < len(ps) {
					l[i].s = ps[i].es
				}
			}
		}}
}

// excuseLinesFactory: las excusas de fábrica (para recuperar su inglés).
var excuseLinesFactory = append([]excuseLine(nil), excuseLines...)

var _ = strings.TrimSpace

// freeText: el texto que se escribe en la ayuda del grupo cuando no hay ventana de tiempo.
func (t animTab) freeText(s string) animTab { t.free = s; return t }

const murreyFree = "Burbuja que espera a ENTER: sin límite de tiempo. Máximo 72 caracteres (3 líneas) para que quepa en el globo."

const murreyCodeFree = "Texto de la tarjeta del código: máximo 72 caracteres (2 líneas)."

// ---- prensa: portadas del periódico ---------------------------------------------------------------------------------

const frontSlots = " HUECOS que puedes usar dentro de la frase: {TT} nombre de la fiesta en mayúsculas, {W} el lugar con su artículo ({^W} con mayúscula), {T} la hora de fin (4:10), {H} el personaje que llevabas, {V} un famoso muerto, {F} un famoso invitado, {G} un invitado vivo, {I} el VIP, {N} nº de bajas, {M} invitados de la fiesta. Escríbelos tal cual, con las llaves."

// buildPressSrcs: los titulares y subtítulos de las portadas (paperFrontBank por fiesta + las comunes). Cada portada lleva
// su condición (need) dentro del código; aquí solo se cambia el texto. Fuera quedan las noticias por plantilla y los breves.
func buildPressSrcs() []*textSrc {
	var out []*textSrc
	keys := sortedKeys(paperFrontBank)
	keys = append([]string{"*"}, keys...)
	bank := func(k string) *[]paperFrontTpl {
		if k == "*" {
			return &paperFrontShared
		}
		v := paperFrontBank[k]
		return &v // las plantillas de una fiesta viven en el mapa: el slice comparte memoria con el original
	}
	for _, k := range keys {
		k := k
		p := bank(k)
		fac := append([]paperFrontTpl(nil), (*p)...) // de fábrica: su inglés se recupera al volver atrás
		cond := make([]string, len(*p))
		for i, t := range *p {
			cond[i] = fmt.Sprintf("%d: %s", i+1, map[bool]string{true: t.need, false: "sin condición"}[t.need != ""])
		}
		name := "fiesta_" + k
		what := "las portadas de la fiesta «" + k + "»"
		if k == paperIslandKey { // (el nombre interno de la isla no se escribe en ficheros públicos)
			name, what = "fiesta_isla", "las portadas de la fiesta secreta de la isla"
		}
		if k == "*" {
			name, what = "comunes", "las portadas comunes a todas las fiestas"
		}
		head := animTab{name: "titulares", fixed: true,
			desc: "Titulares de " + what + " (se escriben en MAYÚSCULAS; la condición de cada portada es: " + strings.Join(cond, "; ") + ")." + frontSlots + " Titular corto: unos 60 caracteres como mucho.",
			en:   func(i int) string { return (*bank(k))[i].headEN },
			get: func() []string {
				out := make([]string, len(*bank(k)))
				for i, t := range *bank(k) {
					out[i] = t.head
				}
				return out
			},
			put: func(ps []phrase) {
				b := *bank(k)
				for i := range b {
					if i < len(ps) {
						b[i].head, b[i].headEN = ps[i].es, enOr(ps[i], fac[i].head, fac[i].headEN)
					}
				}
			}}
		sub := animTab{name: "subtitulos", fixed: true,
			desc: "Subtítulos de " + what + ", en el mismo orden que los titulares (una línea larga: unos 100 caracteres como mucho)." + frontSlots,
			en:   func(i int) string { return (*bank(k))[i].subEN },
			get: func() []string {
				out := make([]string, len(*bank(k)))
				for i, t := range *bank(k) {
					out[i] = t.sub
				}
				return out
			},
			put: func(ps []phrase) {
				b := *bank(k)
				for i := range b {
					if i < len(ps) {
						b[i].sub, b[i].subEN = ps[i].es, enOr(ps[i], fac[i].sub, fac[i].subEN)
					}
				}
			}}
		out = append(out, animSection("prensa.json", name, "Portadas del periódico: "+what+".", head, sub))
	}
	return out
}

// enOr: el inglés de una frase editada: el dado, o el de la tabla de traducciones, o el de fábrica si el español no cambió.
func enOr(p phrase, oldES, oldEN string) string {
	if p.en != "" {
		return p.en
	}
	if en := langDataEN[p.es]; en != "" {
		return en
	}
	if p.es == oldES && oldEN != "" {
		return oldEN
	}
	return p.es
}

// ---- nombres graciosos de la gente (funnynames.go) -------------------------------------------------------------------

func namesTab(name, desc string, female bool) animTab {
	idx := func() []int {
		var ix []int
		for i, n := range funnyNames {
			if n.female == female {
				ix = append(ix, i)
			}
		}
		return ix
	}
	return animTab{name: name, desc: desc, fixed: true,
		get: func() []string {
			var out []string
			for _, i := range idx() {
				out = append(out, funnyNames[i].name)
			}
			return out
		},
		put: func(ps []phrase) {
			for k, i := range idx() {
				if k < len(ps) {
					funnyNames[i].name = ps[k].es
				}
			}
		}}
}

func namesSrc() *textSrc {
	s := animSection("nombres.json", "gente",
		"Los nombres graciosos que se ponen a los invitados, guardias, policías y médicos al pasar el ratón.",
		namesTab("hombres", "Nombres de hombre y neutros, en el orden del juego. El nº de nombres es fijo: cambia cada uno por otro (máx. 32 caracteres). Recuerda: si el nombre se parece a una persona o personaje real, cámbiale una letra.", false),
		namesTab("mujeres", "Nombres de mujer, en el orden del juego. El nº de nombres es fijo (máx. 32 caracteres).", true))
	s.raw = true // los nombres no se traducen: son los mismos en las dos lenguas
	s.max = 32
	return s
}
