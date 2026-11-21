package game

// What the sleeper in the menu window says once the party across the street lies dead (menutier.go: bronze, silver,
// gold). There is no noise any more, but somewhere else another party goes on and he still cannot sleep. Every tier has
// its own set, rotating with the counter of the bubble (sleeperTalkState).
var sleeperLinesByTier = map[int][]string{
	tierBronze: {
		"silencio... qué raro", "vecinos fuera de combate", "ni un bajo. qué vacío",
		"zzz... ¿y si vuelven?", "paz. ahora, a roncar",
	},
	tierSilver: {
		"sin bajos: lujo de lunes", "la fiesta acabó. a lo mío", "cinco minutitos más...",
		"soñé que apagaba todo", "hasta oigo ovejas, mira",
	},
	tierGold: {
		"tanta paz da risa", "siesta de oro merecida", "zzz... rey del silencio",
		"bajos jubilados, bien", "viva el colchón, ¡zzz!",
	},
}

// sleeperLinesFor: the complaints of the window by tier (the live party and the quiet ending keep the old ones).
func sleeperLinesFor(tier int, dead bool) []string {
	if dead {
		if l, ok := sleeperLinesByTier[tier]; ok {
			return l
		}
	}
	return sleeperLines
}

func init() {
	m := map[string]string{
		"silencio... qué raro":      "silence... how odd",
		"vecinos fuera de combate":  "neighbours knocked out",
		"ni un bajo. qué vacío":     "no bass. how empty",
		"zzz... ¿y si vuelven?":     "zzz... what if it's back?",
		"paz. ahora, a roncar":      "peace. now, snore time",
		"sin bajos: lujo de lunes":  "no bass: Monday luxury",
		"la fiesta acabó. a lo mío": "party's over. my time",
		"cinco minutitos más...":    "five more minutes...",
		"soñé que apagaba todo":     "I dreamt I switched it off",
		"hasta oigo ovejas, mira":   "I can even hear sheep",
		"tanta paz da risa":         "so much peace is funny",
		"siesta de oro merecida":    "a well-earned golden nap",
		"zzz... rey del silencio":   "zzz... king of silence",
		"bajos jubilados, bien":     "bass retired, good",
		"viva el colchón, ¡zzz!":    "long live the mattress",
		// the normal room: short, so that the balloon keeps clear of the list
		"¡son las 3:47, por favor!": "it's 3:47, for crying out loud!",
		"¡un poco de respeto, ya!":  "a little respect, please!",
		"ni con la almohada encima": "not even with the pillow on",
		"voy a llamar a la poli...": "I'm calling the cops...",
		"hasta mis ovejas bailan":   "even my sheep dance",
	}
	for k, v := range m {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// The same thing for the two beds of the 2 player menu (menu2p.go): [tier][player]. The patient one (0) mutters, the
// nervous one (1) complains out loud; both talk about the other party that goes on somewhere, now that the window is dead.
var menuTwoLinesByTier = map[int][2][]string{
	tierBronze: {
		{"al fin, silencio. buenas noches", "dos camas, cero bajos: perfecto", "zzz... ¿oyes la paz, tú también?", "qué silencio... da hasta miedo"},
		{"¿ya está? ¿se acabó la fiesta?", "silencio... ¿seguro que no es trampa?", "mañana fregamos... zzz", "¡por fin! ya no oigo ni mi rabia"},
	},
	tierSilver: {
		{"somos dos y duermen los dos", "la ciudad entera, en silencio", "zzz... hermano, ni un pío", "el silencio pesa, pero abriga"},
		{"¡a dormir, que se acabó lo bueno!", "¡ni una fiesta más! ...bueno, una", "¡hasta las ovejas roncan ya!", "¡buenas noches, hermano!"},
	},
	tierGold: {
		{"paz total y los dos roncando", "dos en la cama y cero fiestas", "la última fiesta ya es leyenda", "zzz... fin de la historia"},
		{"¡ya no suena nada! ¡a roncar!", "¡campeones del silencio, hermano!", "tanta paz y yo tan feliz", "zzz... ¡soñé que ganábamos!"},
	},
}

// menuLineTier: menuLine for the tier of the menu: a dead window has its own lines, everything else the old ones.
func menuLineTier(i int, t float64, tier int, dead bool) string {
	if dead {
		if l, ok := menuTwoLinesByTier[tier]; ok && i >= 0 && i < 2 {
			if i == 0 {
				return l[0][(int(t/menuSlot1)*3)%len(l[0])]
			}
			return l[1][(int(t/menuSlot2)*3+1)%len(l[1])]
		}
	}
	return menuLine(i, t)
}

func init() {
	m := map[string]string{
		"al fin, silencio. buenas noches":       "at last, silence. good night",
		"dos camas, cero bajos: perfecto":       "two beds, zero bass: perfect",
		"zzz... ¿oyes la paz, tú también?":      "zzz... can you hear the peace too?",
		"qué silencio... da hasta miedo":        "so quiet... it's almost scary",
		"¿ya está? ¿se acabó la fiesta?":        "that's it? the party is over?",
		"silencio... ¿seguro que no es trampa?": "silence... sure it's not a trap?",
		"mañana fregamos... zzz":                "we'll mop up tomorrow... zzz",
		"¡por fin! ya no oigo ni mi rabia":      "at last! I can't even hear my rage",
		"somos dos y duermen los dos":           "there are two of us and both sleep",
		"la ciudad entera, en silencio":         "the whole city, silent",
		"zzz... hermano, ni un pío":             "zzz... bro, not a peep",
		"el silencio pesa, pero abriga":         "silence is heavy, but warm",
		"¡a dormir, que se acabó lo bueno!":     "off to sleep, the fun is over!",
		"¡ni una fiesta más! ...bueno, una":     "no more parties! ...well, one",
		"¡hasta las ovejas roncan ya!":          "even the sheep are snoring!",
		"¡buenas noches, hermano!":              "good night, bro!",
		"paz total y los dos roncando":          "total peace and both of us snoring",
		"dos en la cama y cero fiestas":         "two in bed and zero parties",
		"la última fiesta ya es leyenda":        "the last party is legend now",
		"zzz... fin de la historia":             "zzz... the end of the story",
		"¡ya no suena nada! ¡a roncar!":         "nothing plays now! time to snore!",
		"¡campeones del silencio, hermano!":     "silence champions, bro!",
		"tanta paz y yo tan feliz":              "so much peace and I'm so happy",
		"zzz... ¡soñé que ganábamos!":           "zzz... I dreamt we won!",
	}
	for k, v := range m {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
