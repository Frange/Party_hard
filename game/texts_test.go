package game

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// useTextDir: los ficheros dados (nombre -> contenido) como assets/text del juego, con los avisos recogidos.
// Al terminar el test se vuelve a las frases de fábrica y a nada de assets/text.
func useTextDir(t *testing.T, files map[string]string) (warns *[]string) {
	t.Helper()
	snapshotGlobals(t)
	snapshotLang(t)
	old, oldWarn, oldLang := textDirOverride, textWarn, uiLang
	dir := t.TempDir()
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var w []string
	textWarn = func(f string, a ...any) { w = append(w, fmt.Sprintf(f, a...)) }
	textDirOverride = dir
	reloadTexts(dir)
	t.Cleanup(func() {
		textDirOverride, textWarn, uiLang = old, oldWarn, oldLang
		reloadTexts("")
		trEN, trES = nil, nil
	})
	return &w
}

func textTestGame(t *testing.T) *Game {
	t.Helper()
	phraseMem = map[string]float64{}
	g := &Game{rng: rand.New(rand.NewSource(1))}
	g.dialogue = loadDialogueBank()
	return g
}

func liveTables() map[string]map[string][]string {
	initTextSrcs()
	out := map[string]map[string][]string{}
	for _, s := range textSrcs {
		out[s.key()] = s.get()
	}
	return out
}

func TestTextFactoryBankIsBuiltin(t *testing.T) {
	reloadTexts("")
	if !reflect.DeepEqual(loadDialogueBank(), defaultDialogueBank()) {
		t.Fatal("sin ficheros el banco debe ser el de fábrica")
	}
	for k, v := range liveTables() {
		if !reflect.DeepEqual(v, textSrcOfKey(k).builtin) {
			t.Fatalf("%s: la tabla viva no es la de fábrica", k)
		}
	}
}

func textSrcOfKey(k string) *textSrc {
	for _, s := range textSrcs {
		if s.key() == k {
			return s
		}
	}
	return nil
}

// (e) lo exportado y vuelto a cargar da exactamente el banco y las tablas de fábrica.
func TestTextRoundTrip(t *testing.T) {
	initTextSrcs()
	dir := t.TempDir()
	if err := ExportTexts(dir); err != nil {
		t.Fatal(err)
	}
	enBefore := map[string]string{}
	for k, v := range langDataEN {
		enBefore[k] = v
	}
	w := useTextDir(t, nil)
	reloadTexts(dir)
	if len(*w) != 0 {
		t.Fatalf("lo exportado no debe dar avisos al cargarlo: %v", (*w)[:min(5, len(*w))])
	}
	if !reflect.DeepEqual(loadDialogueBank(), defaultDialogueBank()) {
		t.Fatal("el banco cargado desde los JSON exportados no es el embebido")
	}
	for k, v := range liveTables() {
		if !reflect.DeepEqual(v, textSrcOfKey(k).builtin) {
			t.Fatalf("%s: distinto tras cargar lo exportado", k)
		}
	}
	if !reflect.DeepEqual(langDataEN, enBefore) {
		t.Fatal("cargar lo exportado cambió la tabla de inglés")
	}
}

// (a) JSON roto, fichero vacío, situación desconocida, lista vacía, duetos con otro nº de frases: todo vuelve a fábrica.
func TestTextBrokenFilesFallBack(t *testing.T) {
	w := useTextDir(t, map[string]string{
		"invitados.json":     `{ esto no es json`,
		"famosos.json":       ``,
		"policia.json":       `{"situaciones": {"drink_inventada": ["x"], "halt": []}}`,
		"fbi.json":           `{"situaciones": 5, "desconocida": {}}`,
		"duetos.json":        `{"duetos": {"homer+flanders": ["solo una"], "no+existe": ["a"]}}`,
		"asesinos.json":      `{"situaciones": {"pain": [3, null, {"en": "sin es"}, ""]}}`,
		"vips.json":          `{"frases": {"pope": ["a", "b"]}}`,
		"power_rangers.json": `[1,2,3]`,
	})
	if len(*w) < 8 {
		t.Fatalf("se esperaban avisos de cada fallo, hay %d: %v", len(*w), *w)
	}
	for k, v := range liveTables() {
		if !reflect.DeepEqual(v, textSrcOfKey(k).builtin) {
			t.Fatalf("%s: un fichero roto cambió algo", k)
		}
	}
	if !reflect.DeepEqual(loadDialogueBank(), defaultDialogueBank()) {
		t.Fatal("el banco cambió con ficheros rotos")
	}
}

// (b) claves con _ ignoradas, en cualquier nivel; (f) la edición llega a g.line.
func TestTextUserEditReachesTheGame(t *testing.T) {
	w := useTextDir(t, map[string]string{"invitados.json": `{
	  "_ayuda": ["comentario"], "_loquesea": 5,
	  "situaciones": {"_ayuda": "x", "_drink": "otro comentario", "drink": ["Brindo por el test"], "_nada": ["no soy una situación"]}
	}`})
	if len(*w) != 0 {
		t.Fatalf("las claves _ no deben dar avisos: %v", *w)
	}
	g := textTestGame(t)
	if got := g.line("people", "drink"); got != "Brindo por el test" {
		t.Fatalf("g.line(people, drink) = %q", got)
	}
	if got := g.line("people", "greet"); got == "..." || got == "" {
		t.Fatalf("las demás situaciones siguen de fábrica, salió %q", got)
	}
	if _, bad := g.dialogue["people"]["_nada"]; bad {
		t.Fatal("una clave con _ se cargó como situación")
	}
}

// (c) {"es","en"}: el inglés va a la tabla de traducción y sale el del idioma activo.
func TestTextEsEnObjectUsesActiveLanguage(t *testing.T) {
	snapshotLang(t)
	useTextDir(t, map[string]string{"invitados.json": `{"situaciones": {"drink": [{"es": "Por los dados trucados", "en": "To the loaded dice"}, "Salud sin inglés"]}}`})
	g := textTestGame(t)
	found := false
	for _, l := range g.dialogue["people"]["drink"] {
		if l == "Por los dados trucados" {
			found = true
		}
	}
	if !found {
		t.Fatal("la frase con es/en no llegó al banco")
	}
	uiLang = "en"
	if got := tr("Por los dados trucados"); got != "To the loaded dice" {
		t.Fatalf("en inglés salió %q", got)
	}
	uiLang = "es"
	if got := tr("Por los dados trucados"); got != "Por los dados trucados" {
		t.Fatalf("en español salió %q", got)
	}
	// al volver a fábrica el inglés añadido desaparece
	reloadTexts("")
	if _, ok := langDataEN["Por los dados trucados"]; ok {
		t.Fatal("el inglés del usuario no se retiró al volver a fábrica")
	}
}

// (d) los ficheros antiguos (people.json = {situación: [frases]}) siguen valiendo, con MENOS prioridad que los nuevos.
func TestTextLegacyFilesStillWork(t *testing.T) {
	useTextDir(t, map[string]string{
		"people.json":    `{"drink": ["Frase antigua"], "greet": ["Hola antiguo"]}`,
		"police.json":    `{"halt": ["¡ALTO ANTIGUO!"]}`,
		"invitados.json": `{"situaciones": {"greet": ["Hola nuevo"]}}`,
	})
	g := textTestGame(t)
	if got := g.line("people", "drink"); got != "Frase antigua" {
		t.Fatalf("legacy drink = %q", got)
	}
	if got := g.line("people", "greet"); got != "Hola nuevo" {
		t.Fatalf("el fichero nuevo debe ganar al antiguo, salió %q", got)
	}
	if got := g.line("police", "halt"); got != "¡ALTO ANTIGUO!" {
		t.Fatalf("legacy police = %q", got)
	}
}

// (g) una frase larga se avisa pero NO se corta; una de fábrica larga no avisa.
func TestTextLongPhraseWarnsNotCut(t *testing.T) {
	long := strings.Repeat("palabra ", 12) + "fin"
	w := useTextDir(t, map[string]string{"invitados.json": `{"situaciones": {"drink": ["` + long + `"]}}`})
	if len(*w) != 1 || !strings.Contains((*w)[0], "es larga") {
		t.Fatalf("se esperaba un aviso de frase larga: %v", *w)
	}
	g := textTestGame(t)
	if got := g.line("people", "drink"); got != long {
		t.Fatalf("la frase se cortó: %q", got)
	}
}

// otras tablas: saludos, muletillas, duetos, VIPs, locales, patinadores llegan a las variables del juego.
func TestTextOtherTablesApply(t *testing.T) {
	first := duetDefs[0]
	n := len(first.steps)
	steps := make([]string, n)
	for i := range steps {
		steps[i] = fmt.Sprintf(`"paso %d"`, i+1)
	}
	useTextDir(t, map[string]string{
		"invitados.json": `{"saludos": {"generico": ["Buenas tardes, test"]}}`,
		"famosos.json":   `{"muletillas": {"homer": ["¡Mmm, test!"]}}`,
		"duetos.json":    `{"duetos": {"` + first.a + "+" + first.b + `": [` + strings.Join(steps, ",") + `]}}`,
		"vips.json":      `{"frases": {"pope": ["uno", "dos", {"es": "tres", "en": "three"}]}}`,
		"locales.json":   `{"por_fiesta": {"boat": ["¡Qué marea, test!"]}, "patinadores": {"todos": ["Frase corta"]}}`,
		"enemigos.json":  `{"guardias": {"zona_vip": ["a", "b", "c"]}}`,
	})
	if len(greetLines) != 1 || greetLines[0] != "Buenas tardes, test" {
		t.Fatalf("greetLines = %v", greetLines)
	}
	if !reflect.DeepEqual(catchphrases["homer"], []string{"¡Mmm, test!"}) {
		t.Fatalf("catchphrases[homer] = %v", catchphrases["homer"])
	}
	if duetDefs[0].steps[0].line != "paso 1" || duetDefs[0].steps[0].anim != first.steps[0].anim || duetDefs[0].steps[0].who != first.steps[0].who {
		t.Fatal("el dueto debe cambiar el texto y conservar quién habla y el gesto")
	}
	for _, d := range vipDefs {
		if d.id == "pope" && (d.lines[2][0] != "tres" || d.lines[2][1] != "three" || d.lines[0][0] != "uno") {
			t.Fatalf("VIP pope: %v", d.lines)
		}
	}
	if venueLines["boat"][0].es != "¡Qué marea, test!" || len(venueLines["boat"]) != 1 {
		t.Fatalf("venueLines[boat] = %v", venueLines["boat"])
	}
	if len(skaterLinesAll) != 1 || vipGuardShouts[2] != "c" {
		t.Fatal("patinadores o guardias VIP sin aplicar")
	}
	reloadTexts("")
	if len(greetLines) < 20 || len(skaterLinesAll) < 10 || vipGuardShouts[0] != "¡ALTO AHÍ!" || duetDefs[0].steps[0].line == "paso 1" {
		t.Fatal("al volver a fábrica no se restauraron las tablas")
	}
}

// Los ficheros de assets/text del repo = valores de fábrica (si no, hay que regenerarlos).
func TestTextFilesMatchBuiltins(t *testing.T) {
	const how = "ejecuta PH_WRITE_TEXT=1 go test -run TestExportText ./game/  (o: go run ./tools/mktext)"
	initTextSrcs()
	want := renderTextFiles()
	sem := func(path string) (map[string]map[string][]phrase, bool) {
		top, ok := readTextJSON(path)
		if !ok {
			return nil, false
		}
		out := map[string]map[string][]phrase{}
		for sec, raw := range top {
			var body map[string]json.RawMessage
			if json.Unmarshal(raw, &body) != nil {
				return nil, false
			}
			out[sec] = map[string][]phrase{}
			for g, r := range body {
				if strings.HasPrefix(g, "_") {
					continue
				}
				ps, ok := parsePhraseList(r, path, g)
				if !ok {
					return nil, false
				}
				out[sec][g] = ps
			}
		}
		return out, true
	}
	tmp := t.TempDir()
	for name, data := range want {
		os.WriteFile(filepath.Join(tmp, name), data, 0o644)
	}
	for name := range want {
		got, ok := sem(filepath.Join("assets", "text", name))
		if !ok {
			t.Errorf("assets/text/%s falta o no se puede leer: %s", name, how)
			continue
		}
		exp, _ := sem(filepath.Join(tmp, name))
		if !reflect.DeepEqual(got, exp) {
			t.Errorf("assets/text/%s no coincide con las frases de fábrica del código: %s", name, how)
		}
	}
	if _, err := os.Stat(filepath.Join("assets", "text", "LEEME_TEXTOS.txt")); err != nil {
		t.Error("falta assets/text/LEEME_TEXTOS.txt")
	}
}

// Generador: PH_WRITE_TEXT=1 go test -run TestExportText ./game/  escribe assets/text/*.json (valores de fábrica).
func TestExportText(t *testing.T) {
	if os.Getenv("PH_WRITE_TEXT") == "" {
		t.Skip("generador: PH_WRITE_TEXT=1 go test -run TestExportText ./game/")
	}
	if err := ExportTexts(filepath.Join("assets", "text")); err != nil {
		t.Fatal(err)
	}
	t.Log("escrito assets/text/*.json")
}
