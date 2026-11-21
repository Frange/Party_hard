package game

import "fmt"

// ---------------------------------------------------------------------------
// DEBUG > ESCENAS (v1.9.1): ONE tab with EVERY animation of the game once, numbered. The first rows are the scenes of the
// ESCENAS list of the main menu (scenes.go), with the SAME numbers and in the same order; after them come the animations of the
// menu that the list does not have (the blood, Murrey's offer, the celebration of the last trophy). An animation is never twice:
// the secret ending is ONE row (its party, newspaper, home and FIN are inside it; -ending 2 -endstage N shows a piece alone),
// and the acts of the fight of hell are rows of the tab INFIERNO. The session is DEBUG's: progress.json never changes
// (g.debugBegin freezes the progress before anything starts). A new animation is ONE LINE in debugAnimList; the tests
// (debug_anims_test.go, anim191_test.go) check the numbers, that no two rows play the same thing, that every scene of scenes.go
// is in the list in its own place, that every row has its English text and that ESC leaves each one.
// ---------------------------------------------------------------------------

// debugAnim: one animation. es / en: the name in both languages (names of people and places stay as they are).
type debugAnim struct {
	es, en string
	scene  int // the scene of scenes.go it plays, or -1 for the animations of the menu
	play   func(g *Game)
}

// debugAnimList: the animations. Rows 1..sceneCount are the scenes in the order and with the numbers of the menu list; the
// names come from sceneList (the title of the menu), so the two lists cannot drift apart.
func debugAnimList() []debugAnim {
	en := [sceneCount]string{
		sceneIntro:    "Intro: nobody lets you sleep",
		sceneInter1:   "Interlude: car",
		sceneInter2:   "Interlude: boat",
		sceneInter15:  "Interlude: balloon",
		sceneInter3:   "Interlude: rocket",
		sceneEnd1:     "Ending: ¿ FINAL ?",
		sceneInvite:   "Invitation to the island",
		sceneArrival:  "Arrival at the island",
		sceneEnd2:     "Secret ending",
		sceneHellFall: "Hell: the fall into the fire",
		sceneHellEnd:  "Hell: the new Satan on the throne",
	}
	es := [sceneCount]string{
		sceneIntro:    "Intro: nadie te deja dormir",
		sceneInter1:   "Interludio: coche",
		sceneInter2:   "Interludio: barco",
		sceneInter15:  "Interludio: globo",
		sceneInter3:   "Interludio: cohete",
		sceneEnd1:     "Final: ¿ FINAL ?",
		sceneInvite:   "Invitación a la isla",
		sceneArrival:  "Llegada a la isla",
		sceneEnd2:     "Final secreto",
		sceneHellFall: "Infierno: caída al fuego",
		sceneHellEnd:  "Infierno: el nuevo Satán en el trono",
	}
	var l []debugAnim
	for i := 0; i < sceneCount; i++ {
		i := i
		l = append(l, debugAnim{es[i], en[i], i, func(g *Game) { g.playScene(i, ModeDebug) }})
	}
	return append(l,
		debugAnim{"Menú: transición de sangre", "Menu: blood transition", -1, func(g *Game) { g.debugBloodFx() }},
		debugAnim{"Menú: oferta de Murrey", "Menu: Murrey's offer", -1, func(g *Game) { g.debugMurreyOffer() }},
		debugAnim{"Menú: celebración del último trofeo", "Menu: last trophy celebration", -1, func(g *Game) { g.debugAllTrophiesFx() }},
	)
}

// debugAnimLabel: the label of the row of animation i (0-based): "N. name".
func debugAnimLabel(i int, es string) string { return fmt.Sprintf("%d. %s", i+1, es) }

// debugAnimRows: the rows of the tab ESCENAS.
func (g *Game) debugAnimRows() []debugRow {
	var rows []debugRow
	for i, a := range debugAnimList() {
		a := a
		rows = append(rows, debugRow{label: debugAnimLabel(i, a.es), val: func() string { return "" }, act: func() {
			g.debugBegin() // the progress is frozen before anything starts: a replay never writes the save
			a.play(g)
		}, page: dbgPgAnim})
	}
	return rows
}

func init() {
	for i, a := range debugAnimList() {
		langDataEN[debugAnimLabel(i, a.es)] = debugAnimLabel(i, a.en)
	}
	for k, v := range map[string]string{
		"MENÚ":        "MENU",
		"ESCENAS":     "SCENES",
		": siguiente": ": next",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
