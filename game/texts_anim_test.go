package game

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Fase 2 de los textos editables: animaciones, Murrey, Infierno, dormitorio y sucesos (texts_anim.go).

func animSrc(t *testing.T, file, section string) *textSrc {
	t.Helper()
	initTextSrcs()
	s := textSrcOf(file, section)
	if s == nil {
		t.Fatalf("falta la fuente %s#%s", file, section)
	}
	return s
}

// los ficheros nuevos existen, llevan frases y se reparten como se documenta.
func TestTextAnimFilesExist(t *testing.T) {
	initTextSrcs()
	want := map[string]int{"animaciones.json": 60, "murrey.json": 40, "infierno.json": 10, "dormitorio.json": 40, "eventos.json": 250}
	count := map[string]int{}
	for _, s := range textSrcs {
		for _, ls := range s.builtin {
			count[s.file] += len(ls)
		}
	}
	for f, min := range want {
		if count[f] < min {
			t.Errorf("%s: solo %d frases (se esperaban >= %d)", f, count[f], min)
		}
	}
	files := renderTextFiles()
	for f := range want {
		if len(files[f]) < 500 {
			t.Errorf("%s: el fichero exportado está vacío", f)
		}
	}
}

// la edición del usuario llega a cada animación; el inglés da {"es","en"}; lo demás queda de fábrica.
func TestTextAnimUserEditsReachTheGame(t *testing.T) {
	snapshotLang(t)
	oneOf := func(n int, s string) string { // n frases iguales para los grupos de largo fijo
		ps := make([]string, n)
		for i := range ps {
			ps[i] = fmt.Sprintf("%q", fmt.Sprintf("%s %d", s, i+1))
		}
		return strings.Join(ps, ",")
	}
	w := useTextDir(t, map[string]string{
		"animaciones.json": `{"_ayuda": ["x"],
		  "intro": {"_ayuda": "x", "_pies": "x", "pies": [` + oneOf(11, "Intro") + `]},
		  "interludio_coche": {"murmullos": [{"es": "Murmullo nuevo", "en": "New mutter"}]},
		  "interludio_barco": {"globos_1j": [` + oneOf(7, "Barca") + `]},
		  "interludio_cohete": {"vuelo": [` + oneOf(4, "Vuelo") + `]},
		  "preludios": {"carta_pies": [` + oneOf(4, "Carta") + `], "isla_globos": [` + oneOf(len(preIslandLines), "Isla") + `]},
		  "llegada": {"globos_1j": [` + oneOf(7, "Heli") + `]},
		  "fiesta_isla": {"pies": [` + oneOf(4, "Fiesta") + `], "dj": [` + oneOf(len(djLines), "DJ") + `]},
		  "finales": {"calle_normal_1j": [` + oneOf(3, "Calle") + `], "cama_secreto_2j": [` + oneOf(7, "Cama") + `], "casa": [` + oneOf(6, "Casa") + `]},
		  "invitacion": {"pie_llegada": ["Sobre nuevo"]}}`,
		"murrey.json": `{"estaca": {"frases": [{"es": "Soy Murrey, versión test", "en": "I am Murrey, test version"}]},
		  "secuencia_110": {"propuesta": ["Primera", "Segunda"], "pregunta": ["¿Vienes, test?"]},
		  "tarjeta_final_secreto": {"frases": ["Una sola frase de Murrey"]}}`,
		"infierno.json": `{"murrey_combate": {"momentos": [` + oneOf(5, "Grada") + `]},
		  "final_gracioso": {"frases": [` + oneOf(6, "Gracioso") + `]}}`,
		"dormitorio.json": `{"habitacion": {"durmiente_oro": ["zzz test"], "periquito_ruidoso": ["¡Pío test!"], "gags_ventana": [` + oneOf(7, "Gag") + `]}}`,
		"invitados.json":  `{"excusas": {"testigo": [{"es": "Excusa de test", "en": "Test excuse"}]}}`,
		"eventos.json":    `{"` + pevRegistry[0].file + `": {"` + pevRegistry[0].name + `": [` + oneOf(len(*pevRegistry[0].p), "Suceso") + `]}}`,
	})
	for _, m := range *w {
		if strings.Contains(m, "no es una situación") || strings.Contains(m, "desconocida") || strings.Contains(m, "EXACTAMENTE") || strings.Contains(m, "exactamente") {
			t.Errorf("aviso inesperado: %s", m)
		}
	}
	if got := introCaptionAt(1); got != "Intro 1" {
		t.Errorf("intro: %q", got)
	}
	if got := interMutters; len(got) != 1 || got[0] != "Murmullo nuevo" {
		t.Errorf("murmullos: %v", got)
	}
	if boatSay1P[0].text != "Barca 1" || boatSay1P[0].a != 0.6 {
		t.Errorf("barca: %+v", boatSay1P[0])
	}
	if got := rocketFlightLine(22); got != "Vuelo 2" {
		t.Errorf("vuelo: %q", got)
	}
	if got := preLetterCaption(1); got != "Carta 1" {
		t.Errorf("preludio: %q", got)
	}
	if preIslandLines[0].s != "Isla 1" {
		t.Errorf("preludio isla: %q", preIslandLines[0].s)
	}
	if got := arrLines(1); got[0].text != "Heli 1" || got[6].text != "Heli 7" {
		t.Errorf("llegada: %+v", got)
	}
	if got := partyCaption(0); got != "Fiesta 1" {
		t.Errorf("fiesta: %q", got)
	}
	if djLines[0].s != "DJ 1" || partyLines[0].s == "DJ 1" {
		t.Error("dj / partyLines")
	}
	e := &endState{stage: endWalk}
	if got := (&Game{stealth: true}).walkCaption(e); got != "Calle 1" {
		t.Errorf("final: %q", got)
	}
	if got := homeCaption(0); got != "Casa 1" {
		t.Errorf("casa: %q", got)
	}
	if invCapTxt[0] != "Sobre nuevo" || inviteReadCues()[0].text != "Sobre nuevo" {
		t.Error("invitación")
	}
	if len(murrayLines) != 1 || murrayLines[0] != "Soy Murrey, versión test" {
		t.Errorf("Murrey: %v", murrayLines)
	}
	if len(murrayProposal) != 2 || murrayProposal[1][0] != "Segunda" || murrayAskLine[0] != "¿Vienes, test?" {
		t.Errorf("110 %%: %v %v", murrayProposal, murrayAskLine)
	}
	if len(finMurrayLines) != 1 || finMurrayLines[0][0] != "Una sola frase de Murrey" || finMurrayLine(1, 0) != 0 {
		t.Errorf("tarjeta final: %v", finMurrayLines)
	}
	if hellMurLines[hmRise][0] != "Grada 2" || hellFinaleCaps[3].s[0] != "Gracioso 4" {
		t.Errorf("infierno: %v %v", hellMurLines, hellFinaleCaps[3])
	}
	if got := sleeperLinesByTier[tierGold]; !reflect.DeepEqual(got, []string{"zzz test"}) || budgieLoud[0] != "¡Pío test!" {
		t.Errorf("dormitorio: %v %v", got, budgieLoud)
	}
	if got := sleeperLinesFor(tierGold, true)[0]; got != "zzz test" {
		t.Errorf("sleeperLinesFor: %q", got)
	}
	if bedGags[gagUFO].text != "Gag 1" {
		t.Errorf("gag: %q", bedGags[gagUFO].text)
	}
	if excuseLines[0].es != "Excusa de test" || excuseLines[0].en != "Test excuse" || len(excuseLines) != 1 {
		t.Errorf("excusas: %v", excuseLines)
	}
	if (*pevRegistry[0].p)[0] != "Suceso 1" {
		t.Errorf("suceso: %v", *pevRegistry[0].p)
	}
	// {"es","en"}: el inglés llega a tr() y vuelve a fábrica al recargar
	uiLang = "en"
	if got := tr("Murmullo nuevo"); got != "New mutter" {
		t.Errorf("tr(en) = %q", got)
	}
	if got := tr("Soy Murrey, versión test"); got != "I am Murrey, test version" {
		t.Errorf("tr(en) Murrey = %q", got)
	}
	uiLang = "es"
	reloadTexts("")
	if introCaptionAt(1) == "Intro 1" || len(murrayLines) < 20 || len(excuseLines) < 10 || len(interMutters) != 4 || bedGags[gagUFO].text != "¿Un OVNI? Pues vale." {
		t.Fatal("al volver a fábrica no se restauraron las tablas de las animaciones")
	}
	if _, ok := langDataEN["Murmullo nuevo"]; ok {
		t.Fatal("el inglés del usuario no se retiró")
	}
}

// una frase más larga que la ventana avisa con el tiempo que necesita (readNeed) y NO se corta; la de fábrica no avisa;
// un grupo sin ventana avisa solo si no tiene el nº de frases del juego.
func TestTextAnimLongPhraseWarnsWithReadNeed(t *testing.T) {
	long := strings.Repeat("palabra ", 14) + "fin" // 115 caracteres
	boat := make([]string, len(boatSay1P))
	for i := range boat {
		boat[i] = fmt.Sprintf("%q", boatSay1P[i].text)
	}
	boat[0] = fmt.Sprintf("%q", long)
	w := useTextDir(t, map[string]string{"animaciones.json": `{"interludio_barco": {"globos_1j": [` + strings.Join(boat, ",") + `]}}`,
		"murrey.json": `{"estaca": {"frases": ["` + long + `"]}}`})
	if len(*w) != 2 {
		t.Fatalf("se esperaban 2 avisos (la barca por ventana y la estaca por globo largo): %v", *w)
	}
	msg := (*w)[0]
	if !strings.Contains(msg, "necesita") {
		msg = (*w)[1]
	}
	need := readNeed(long)
	if !strings.Contains(msg, "necesita") || !strings.Contains(msg, fmt.Sprintf("%.1f s", need)) || !strings.Contains(msg, "máximo seguro") {
		t.Errorf("el aviso no dice el tiempo que necesita (%.1f s): %s", need, msg)
	}
	if boatSay1P[0].text != long {
		t.Fatal("la frase larga se cortó o no se aplicó")
	}
	// una que cabe no avisa
	ok := safeChars(1.35 / rateInterBoat)
	short := strings.Repeat("a", ok)
	w = useTextDir(t, map[string]string{"animaciones.json": `{"interludio_barco": {"globos_1j": ["` + short + `"` + strings.Repeat(`,"b"`, len(boatSay1P)-1) + `]}}`})
	for _, m := range *w {
		if strings.Contains(m, "necesita") {
			t.Errorf("una frase que cabe avisó: %s", m)
		}
	}
	// largo fijo: otro nº de frases se rechaza y queda la fábrica
	w = useTextDir(t, map[string]string{"animaciones.json": `{"interludio_barco": {"globos_1j": ["una sola"]}}`})
	if len(*w) != 1 || !strings.Contains((*w)[0], "exactamente") || boatSay1P[0].text != "Qué paz, qué calma..." {
		t.Errorf("largo fijo: %v %q", *w, boatSay1P[0].text)
	}
}

// la ventana de cada hueco coincide con la regla de lectura: lo que dice la ayuda como "máximo seguro" se lee a tiempo y
// un carácter más no.
func TestTextAnimSafeCharsMatchReadNeed(t *testing.T) {
	initTextSrcs()
	checked := 0
	for _, s := range textSrcs {
		if s.win == nil {
			continue
		}
		for g, ls := range s.builtin {
			for i, l := range ls {
				w := s.win(s.key()[:0]+g, i, l)
				if w <= 0 {
					continue
				}
				checked++
				if need := readNeed(l); need > w+1e-6 {
					t.Errorf("%s %s[%d]: la de fábrica %q necesita %.2f s y la ventana es %.2f s", s.key(), g, i, l, need, w)
				}
				n := safeCharsFn(func(x string) float64 { return s.win(g, i, x) })
				if n == 0 {
					continue
				}
				if readNeedLen(n) > s.win(g, i, strings.Repeat("x", n))+1e-9 {
					t.Errorf("%s %s[%d]: safeChars %d no cabe", s.key(), g, i, n)
				}
				if readNeedLen(n+1) <= s.win(g, i, strings.Repeat("x", n+1))+1e-9 {
					t.Errorf("%s %s[%d]: safeChars %d no es el máximo", s.key(), g, i, n)
				}
			}
		}
	}
	if checked < 100 {
		t.Fatalf("solo %d huecos con ventana", checked)
	}
}

// JSON roto en cada fichero nuevo: aviso y fábrica; ningún test lee assets/text del usuario.
func TestTextAnimBrokenFilesFallBack(t *testing.T) {
	w := useTextDir(t, map[string]string{
		"animaciones.json": `{ roto`,
		"murrey.json":      ``,
		"infierno.json":    `{"murrey_combate": {"momentos": ["a"], "inventada": ["b"]}, "no_existe": {}}`,
		"dormitorio.json":  `[1,2]`,
		"eventos.json":     `{"pe_poker": {"pkrBetLines": ["solo una"]}, "pe_inventado": {"x": ["y"]}}`,
	})
	if len(*w) < 5 {
		t.Fatalf("faltan avisos: %v", *w)
	}
	for k, v := range liveTables() {
		if !reflect.DeepEqual(v, textSrcOfKey(k).builtin) {
			t.Fatalf("%s: un fichero roto cambió algo", k)
		}
	}
	if textDirOverride == "-" {
		t.Fatal("useTextDir debe sustituir el aislamiento")
	}
}

func TestTextTestsAreIsolated(t *testing.T) {
	if textDirOverride != "-" || textDir() != "" {
		t.Fatalf("los tests no deben leer assets/text del usuario (override=%q dir=%q)", textDirOverride, textDir())
	}
}

// el registro de sucesos: nombres únicos, tablas con frases y casi todas las pevTexts del código.
func TestPevRegistryComplete(t *testing.T) {
	seen := map[string]bool{}
	texts := map[string]bool{}
	for _, e := range pevRegistry {
		k := e.file + "/" + e.name
		if seen[k] {
			t.Errorf("duplicado %s", k)
		}
		seen[k] = true
		if e.p == nil || len(*e.p) == 0 {
			t.Errorf("%s: tabla vacía", k)
		}
		for _, l := range *e.p {
			texts[l] = true
		}
	}
	if len(pevRegistry) < 250 {
		t.Fatalf("solo %d tablas de sucesos", len(pevRegistry))
	}
	missing := 0
	for _, s := range pevTextES {
		if !texts[s] {
			missing++
		}
	}
	t.Logf("textos de sucesos fuera del registro: %d de %d", missing, len(pevTextES))
	if missing > len(pevTextES)/10 {
		t.Errorf("faltan %d de %d textos de sucesos en pevRegistry", missing, len(pevTextES))
	}
}

// las animaciones aguantan frases de cualquier largo sin romperse (solo se solapan): no hay pánicos.
func TestTextAnimVeryLongPhrasesDoNotPanic(t *testing.T) {
	huge := strings.Repeat("larga ", 60)
	useTextDir(t, map[string]string{"animaciones.json": `{"intro": {"pies": [` + strings.Repeat(`"`+huge+`",`, 10) + `"` + huge + `"]},
	  "finales": {"calle_normal_1j": ["` + huge + `","` + huge + `","` + huge + `"]}}`})
	if introCaptionAt(1) != huge {
		t.Fatal("no se aplicó")
	}
	for _, f := range []func(float64) string{introCaptionAt, homeCaption, rocketFlightLine, partyCaption, preAlarm} {
		for x := 0.0; x < 40; x += 0.5 {
			_ = f(x)
		}
	}
	g := &Game{}
	for _, st := range []int{endWalk, endDoor, endBed} {
		e := &endState{stage: st}
		for x := 0.0; x < 40; x += 0.5 {
			e.t = x
			_ = g.walkCaption(e)
			_ = g.bedCaption(e)
		}
	}
}

// prensa y nombres: la edición llega a las portadas (con su inglés) y a los nombres graciosos.
func TestTextPressAndNamesEdits(t *testing.T) {
	snapshotLang(t)
	n := len(paperFrontShared)
	heads := make([]string, n)
	for i := range heads {
		heads[i] = fmt.Sprintf(`"TITULAR %d de {TT}"`, i+1)
	}
	w := useTextDir(t, map[string]string{
		"prensa.json": `{"comunes": {"titulares": [` + strings.Join(heads, ",") + `],
		  "subtitulos": [{"es": "Sub uno {H}", "en": "Sub one {H}"}` + strings.Repeat(`,"otro"`, n-1) + `]}}`,
		"nombres.json": `{"gente": {"mujeres": [{"es": "Ana Test"}` + strings.Repeat(`,"Eva Test"`, countFunny(true)-1) + `]}}`,
	})
	for _, m := range *w {
		t.Errorf("aviso inesperado: %s", m)
	}
	if paperFrontShared[0].head != "TITULAR 1 de {TT}" || paperFrontShared[0].sub != "Sub uno {H}" || paperFrontShared[0].subEN != "Sub one {H}" {
		t.Errorf("portada: %+v", paperFrontShared[0])
	}
	if paperFrontShared[1].sub != "otro" || paperFrontShared[1].subEN != "otro" || paperFrontShared[1].need != "vipdead" {
		t.Errorf("sin inglés del usuario el inglés cae al español y la condición no cambia: %+v", paperFrontShared[1])
	}
	found := false
	for _, f := range paperFrontAll("house") {
		if f.head == "TITULAR 1 de {TT}" {
			found = true
		}
	}
	if !found {
		t.Error("la portada editada no llega a paperFrontAll")
	}
	first := ""
	for _, f := range funnyNames {
		if f.female {
			first = f.name
			break
		}
	}
	if first != "Ana Test" {
		t.Errorf("nombres: %q", first)
	}
	reloadTexts("")
	if strings.HasPrefix(paperFrontShared[0].head, "TITULAR") || paperFrontShared[0].headEN == paperFrontShared[0].head {
		t.Fatal("no se restauró")
	}
}

func countFunny(female bool) int {
	n := 0
	for _, f := range funnyNames {
		if f.female == female {
			n++
		}
	}
	return n
}
