package game

// ---------------------------------------------------------------------------
// TEXTS of the records, the most killed victims and the stats card (v1.9.1, area A). Built-in text in Go (not an editable
// file): Spanish is the key, the English one goes to langDataEN by init(). Murrey's lines are <= 46 characters so they fit
// the pill of the pop-up (records_toast.go) in both languages.
// ---------------------------------------------------------------------------

// recMurreyLines: Murrey celebrates the first record beaten of a party (sarcastic, a little proud). {es, en}.
var recMurreyLines = [][2]string{
	{"Mira tú, el chaval promete. Qué susto.", "Look at you, the kid delivers. Scary."},
	{"Récord nuevo. No se lo cuentes a nadie.", "New record. Don't tell anyone."},
	{"Por fin algo bien. Casi me emociono.", "Finally, something right. I almost cried."},
	{"No está mal. Para ser tú, claro.", "Not bad. For you, I mean."},
	{"El mérito es mío, por enseñarte.", "The credit is mine, for teaching you."},
	{"Vaya, el alumno supera al maestro.", "Well, the student beats the master."},
	{"Aplausos... lentos, pero sinceros.", "Applause... slow, but sincere."},
	{"Eso sí que es una fiesta, jefe.", "Now that's a party, boss."},
}

// the pill of the pop-up
const (
	recHeadStreak = "¡RÉCORD DE RACHA!"
	recHeadScore  = "¡NUEVO MEJOR MARCADOR!"
)

// the card of the selector (records_selector.go)
const (
	recLblScore  = "Mejor puntuación"
	recLblStreak = "Mejor racha"
)

// victims (CARRERA, records_victims.go): the heading and the tails of Murrey by number of times. {es, en}; the
// "%s: %d veces." part is built apart (singular for 1).
const (
	victimsHead = "Víctimas más matadas"
)

var victimTails = [][][2]string{
	{{"Un aperitivo.", "A snack."}, {"Solo calentando.", "Just warming up."}},                   // 1-4
	{{"Ya es costumbre.", "It's a habit now."}, {"Qué bien se te da.", "You're good at this."}}, // 5-14
	{{"Qué rencor.", "Such a grudge."}, {"Eso es personal.", "That's personal."}},               // 15-29
	{{"Vergüenza.", "Shameful."}, {"Pobre criatura.", "Poor creature."}},                        // 30-59
	{{"Es una obsesión.", "It's an obsession."}, {"Necesitas ayuda.", "You need help."}},        // 60+
}

// the stats card after hell (records_credits.go)
const (
	statsCardTitle = "TU FIESTA EN NÚMEROS"
)

var statsCardMurrey = [][2]string{ // by invitados eliminados: < 100, < 500, < 1500, more
	{"Aún quedaba gente. Qué descuido.", "There were still people left. Sloppy."},
	{"Un buen currículum, sí señor.", "A fine résumé, I must say."},
	{"Los invitados te temen. Con razón.", "Guests fear you. With reason."},
	{"Ya no queda nadie con vida. Gracias.", "Nobody's left alive. Thanks."},
}

func init() {
	add := func(es, en string) {
		if _, ok := langDataEN[es]; !ok {
			langDataEN[es] = en
		}
	}
	for _, l := range recMurreyLines {
		add(l[0], l[1])
	}
	for _, tier := range victimTails {
		for _, l := range tier {
			add(l[0], l[1])
		}
	}
	for _, l := range statsCardMurrey {
		add(l[0], l[1])
	}
	for es, en := range map[string]string{
		recHeadStreak:                            "STREAK RECORD!",
		recHeadScore:                             "NEW HIGH SCORE!",
		"%d bajas seguidas":                      "%d kills in a row",
		"%d bajas seguidas · antes: %d":          "%d kills in a row · before: %d",
		"%d seguidas en esta fiesta · antes: %d": "%d in a row in this party · before: %d",
		"%d puntos · antes: %d":                  "%d points · before: %d",
		"Murrey":                                 "Murrey",
		recLblScore:                              "Best score",
		recLblStreak:                             "Best streak",
		victimsHead:                              "Most killed victims",
		"%s: %d veces. %s":                       "%s: %d times. %s",
		"%s: %d vez. %s":                         "%s: %d time. %s",
		statsCardTitle:                           "YOUR PARTY IN NUMBERS",
		"Invitados eliminados":                   "Guests eliminated",
		"Tiempo jugado":                          "Time played",
		"Trofeos":                                "Trophies",
		"Fiestas ganadas":                        "Parties won",
		"ENTER: continuar":                       "ENTER: continue",
	} {
		add(es, en)
	}
}
