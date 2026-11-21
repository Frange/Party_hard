package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// ---------------------------------------------------------------------------
// TEXTOS EDITABLES (v1.9.1). Las frases de la gente viven en el código (greetings.go, duets.go, venuelines.go...) y
// TAMBIÉN en ficheros JSON de assets/text/ (en español, uno por "quién habla"). El juego lee esos ficheros al arrancar y
// los usa como FUENTE; las constantes del código son el RESPALDO (valores de fábrica): si falta el fichero, o una
// situación, o está mal escrita, se usa la del código. Formato y guía para el usuario: assets/text/LEEME_TEXTOS.txt.
//
// Cada "fuente" (textSrc) = una tabla del código <-> una sección de un fichero. La lista está en texts_srcs.go; el
// exportador (texts_export.go) vuelca los valores de fábrica a los JSON y TestTextFilesMatchBuiltins avisa si los JSON
// de assets/text se quedan desfasados respecto al código.
//
// Una frase en el JSON es un texto ("¡Hola!") o un objeto {"es": "...", "en": "..."}. El inglés se guarda en la tabla
// de traducción (langDataEN) con la frase española como clave, así que tr() sigue siendo la única puerta de salida y
// cambiar de idioma en pleno juego funciona. Sin "en", el inglés sale de lang_data.go si existe, o se ve en español.
// Claves que empiezan por "_" (en cualquier nivel): comentarios, se ignoran.
// ---------------------------------------------------------------------------

type phrase struct{ es, en string }

const (
	textMaxFileBytes = 2 << 20 // un fichero de textos no pasa de 2 MB (más es un error, no frases)
	textMaxGroupLen  = 2000    // frases por situación
	textBubbleRunes  = 48      // largo recomendado de un globo (LECCIONES.md); sólo se avisa
)

// textDirOverride: los tests lo ponen a "-" (nada de assets/text: frases de fábrica) o a una carpeta temporal.
var textDirOverride string

// textWarn: avisos al cargar (JSON roto, situación desconocida, frase larga...). Los tests lo sustituyen.
var textWarn = func(format string, a ...any) { log.Printf("textos: "+format, a...) }

// textSrc: una tabla del código enlazada con una sección de un fichero de assets/text.
type textSrc struct {
	file, section string
	help          string                          // qué es esta sección (se escribe en el JSON)
	desc          func(group string) string       // cuándo sale cada grupo ("" = sin comentario)
	max           int                             // largo recomendado en caracteres (0 = sin aviso)
	raw           bool                            // sin traducción (idiomas locales, radio en inglés): no hay "en"
	fixedLen      bool                            // el nº de frases de cada grupo es fijo (pasos de un dueto, 3 frases de un VIP)
	get           func() map[string][]string      // valores ACTUALES de la tabla, en español
	set           func(group string, ps []phrase) // aplica un grupo a la tabla viva (nil: se consulta con textOver)
	builtin       map[string][]string             // valores de fábrica (se copian la primera vez, antes de aplicar nada)
	dialogueCat   string                          // categoría del banco de diálogo ("" = no es del banco)
	// win: segundos REALES que la animación enseña la frase i del grupo (<= 0 o nil: sin ventana fija, cualquier largo).
	// Sirve para avisar al cargar (readNeed frente a ventana) y para calcular el "máximo seguro" de la ayuda.
	win      func(group string, i int, text string) float64
	fixedOf  map[string]bool                  // grupos de largo fijo (además de fixedLen para todos)
	note     string                           // frase extra de ayuda para el fichero (p. ej. dónde sale)
	freeNote string                           // texto del límite cuando no hay ventana (si win == nil)
	freeOf   map[string]string                // idem, por grupo
	enOf     func(group string, i int) string // inglés de fábrica de la frase i cuando no está en langDataEN (portadas)
	enMap    map[string]*animTab
}

func (s *textSrc) key() string { return s.file + "#" + s.section }

var (
	textSrcs  []*textSrc
	textOver  = map[string]map[string][]string{} // fuente -> grupo -> frases (ES) que vienen de los ficheros
	textsInit bool
	textsLive bool // ya se han leído (o descartado) los ficheros
	enSaved   = map[string]struct {
		val string
		had bool
	}{}
	enDirty bool
)

func initTextSrcs() {
	if textsInit {
		return
	}
	textsInit = true
	textSrcs = buildTextSrcs()
	for _, s := range textSrcs {
		s.builtin = s.get()
	}
}

func textSrcOf(file, section string) *textSrc {
	for _, s := range textSrcs {
		if s.file == file && s.section == section {
			return s
		}
	}
	return nil
}

// textDir: la carpeta assets/text que se lee ("" = ninguna).
func textDir() string {
	switch textDirOverride {
	case "-":
		return ""
	case "":
	default:
		return textDirOverride
	}
	if noAssets {
		return ""
	}
	root := assetsRoot(false)
	if root == "" {
		return ""
	}
	return filepath.Join(root, "text")
}

// ensureTexts lee los ficheros una sola vez (la primera partida que se crea).
func ensureTexts() {
	if !textsLive {
		reloadTexts(textDir())
	}
}

func registerEN(es, en string) {
	if en == "" || en == es {
		return
	}
	cur, had := langDataEN[es]
	if had && cur == en {
		return
	}
	if _, saved := enSaved[es]; !saved {
		enSaved[es] = struct {
			val string
			had bool
		}{cur, had}
	}
	langDataEN[es] = en
	enDirty = true
}

func restoreEN() {
	for es, st := range enSaved {
		if st.had {
			langDataEN[es] = st.val
		} else {
			delete(langDataEN, es)
		}
		enDirty = true
	}
	enSaved = map[string]struct {
		val string
		had bool
	}{}
}

func esOf(ps []phrase) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.es
	}
	return out
}

func phrasesOf(ls []string) []phrase {
	out := make([]phrase, len(ls))
	for i, l := range ls {
		out[i] = phrase{es: l}
	}
	return out
}

// reloadTexts: vuelve a los valores de fábrica y aplica encima lo que haya en dir ("" = nada, sólo fábrica).
// Orden de prioridad (de menor a mayor): código < ficheros antiguos (people.json...) < ficheros nuevos en español.
func reloadTexts(dir string) {
	initTextSrcs()
	restoreEN()
	textOver = map[string]map[string][]string{}
	for _, s := range textSrcs {
		if s.set == nil {
			continue
		}
		for g, ls := range s.builtin {
			s.set(g, phrasesOf(ls))
		}
	}
	textsLive = true
	if dir != "" {
		// 1) formato antiguo: assets/text/<categoria>.json = {situación: [frases]}
		for _, cat := range dialogueCategories {
			s := dialogueSrcOf(cat)
			if s == nil {
				continue
			}
			p := filepath.Join(dir, cat+".json")
			top, ok := readTextJSON(p)
			if !ok {
				continue
			}
			if !isLegacyTextFile(top) {
				continue // es el fichero nuevo del mismo nombre (fbi.json, power_rangers.json)
			}
			groups := map[string][]phrase{}
			for g, raw := range top {
				if ps, ok := parsePhraseList(raw, p, g); ok {
					groups[g] = ps
				}
			}
			applyTextGroups(s, groups, p)
		}
		// 2) ficheros nuevos: {"seccion": {"grupo": [frases]}}
		for _, f := range textFileOrder() {
			p := filepath.Join(dir, f)
			top, ok := readTextJSON(p)
			if !ok {
				continue
			}
			if isLegacyTextFile(top) {
				continue // formato antiguo {situación: [frases]}: ya se leyó arriba
			}
			for sec, raw := range top {
				s := textSrcOf(f, sec)
				if s == nil {
					textWarn("%s: sección desconocida %q (se ignora)", f, sec)
					continue
				}
				var body map[string]json.RawMessage
				if json.Unmarshal(raw, &body) != nil {
					textWarn("%s: la sección %q debe ser un objeto {grupo: [frases]} (se ignora)", f, sec)
					continue
				}
				groups := map[string][]phrase{}
				for g, r := range body {
					if strings.HasPrefix(g, "_") {
						continue
					}
					if ps, ok := parsePhraseList(r, p, g); ok {
						groups[g] = ps
					}
				}
				applyTextGroups(s, groups, p)
			}
		}
	}
	if enDirty {
		trEN, trES = nil, nil // tr() reconstruye sus tablas con el inglés nuevo
		enDirty = false
	}
}

// readTextJSON: lee un fichero y devuelve sus claves de primer nivel sin las que empiezan por "_".
func readTextJSON(path string) (map[string]json.RawMessage, bool) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, false // no existe: valores de fábrica, sin ruido
	}
	if st.Size() > textMaxFileBytes {
		textWarn("%s: demasiado grande (%d bytes; máximo %d), se ignora", path, st.Size(), textMaxFileBytes)
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		textWarn("%s: no se puede leer (%v), se usan las frases de fábrica", path, err)
		return nil, false
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) // BOM de Windows
	if len(bytes.TrimSpace(data)) == 0 {
		textWarn("%s: está vacío, se usan las frases de fábrica", path)
		return nil, false
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		textWarn("%s: JSON inválido (%v), se usan las frases de fábrica", path, err)
		return nil, false
	}
	for k := range top {
		if strings.HasPrefix(k, "_") {
			delete(top, k)
		}
	}
	return top, true
}

// isLegacyTextFile: formato antiguo = todas las claves son listas ({"drink": [...]}); el nuevo = secciones (objetos).
func isLegacyTextFile(top map[string]json.RawMessage) bool {
	if len(top) == 0 {
		return false
	}
	for _, raw := range top {
		if t := bytes.TrimSpace(raw); len(t) == 0 || t[0] != '[' {
			return false
		}
	}
	return true
}

// parsePhraseList: ["texto", {"es": "...", "en": "..."}, ...] -> frases.
func parsePhraseList(raw json.RawMessage, path, group string) ([]phrase, bool) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		textWarn("%s: %q debe ser una lista de frases (se ignora)", path, group)
		return nil, false
	}
	if len(items) > textMaxGroupLen {
		textWarn("%s: %q tiene demasiadas frases (%d), se ignora", path, group, len(items))
		return nil, false
	}
	var out []phrase
	for i, it := range items {
		var s string
		if json.Unmarshal(it, &s) == nil {
			if strings.TrimSpace(s) == "" {
				textWarn("%s: %q frase %d vacía, se salta", path, group, i+1)
				continue
			}
			out = append(out, phrase{es: s})
			continue
		}
		var o struct{ ES, EN string }
		var m map[string]string
		if json.Unmarshal(it, &m) == nil {
			o.ES, o.EN = m["es"], m["en"]
			if strings.TrimSpace(o.ES) != "" {
				out = append(out, phrase{es: o.ES, en: o.EN})
				continue
			}
		}
		textWarn("%s: %q frase %d no es un texto ni {\"es\":...}, se salta", path, group, i+1)
	}
	return out, true
}

// applyTextGroups valida y aplica los grupos de un fichero a su fuente.
func applyTextGroups(s *textSrc, groups map[string][]phrase, path string) {
	names := make([]string, 0, len(groups))
	for g := range groups {
		names = append(names, g)
	}
	sort.Strings(names)
	for _, g := range names {
		ps := groups[g]
		b, known := s.builtin[g]
		if !known && s.dialogueCat != "" {
			// cualquier categoría puede tener las situaciones de "people" (si le falta una, el juego usa la de people)
			if ps0 := dialogueSrcOf("people"); ps0 != nil {
				b, known = ps0.builtin[g]
			}
		}
		switch {
		case !known:
			textWarn("%s: %q no es una situación que use el juego (se ignora)", path, g)
			continue
		case len(ps) == 0:
			textWarn("%s: %q está vacía, se usan las frases de fábrica", path, g)
			continue
		case (s.fixedLen || s.fixedOf[g]) && len(ps) != len(b):
			textWarn("%s: %q necesita exactamente %d frases (tiene %d), se usan las de fábrica", path, g, len(b), len(ps))
			continue
		}
		fac := map[string]bool{}
		for _, l := range b {
			fac[l] = true
		}
		for _, p := range ps {
			if s.enOf == nil { // las portadas guardan su inglés en la propia plantilla, no en la tabla de traducciones
				registerEN(p.es, p.en)
			}
			if s.max > 0 && utf8.RuneCountInString(p.es) > s.max && !fac[p.es] {
				textWarn("%s: %q es larga (%d caracteres, recomendado %d): %q", path, g, utf8.RuneCountInString(p.es), s.max, p.es)
			}
		}
		warnWindows(s, g, ps, fac, path)
		if textOver[s.key()] == nil {
			textOver[s.key()] = map[string][]string{}
		}
		textOver[s.key()][g] = esOf(ps)
		if s.set != nil {
			s.set(g, ps)
		}
	}
}

func dialogueSrcOf(cat string) *textSrc {
	for _, s := range textSrcs {
		if s.dialogueCat == cat {
			return s
		}
	}
	return nil
}

// ---- helpers para las fuentes -------------------------------------------------------------------------------------

func listGroup(name string, v []string) map[string][]string {
	return map[string][]string{name: append([]string(nil), v...)}
}

func pairsES(v [][2]string) []string {
	out := make([]string, len(v))
	for i, p := range v {
		out[i] = p[0]
	}
	return out
}

// pairsFrom: [][2]string a partir de las frases; el inglés es el dado, o el de langDataEN, o el anterior.
func pairsFrom(ps []phrase, old [][2]string) [][2]string {
	out := make([][2]string, len(ps))
	for i, p := range ps {
		en := p.en
		if en == "" {
			en = langDataEN[p.es]
		}
		if en == "" && i < len(old) {
			en = old[i][1]
		}
		if en == "" {
			en = p.es
		}
		out[i] = [2]string{p.es, en}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func textErrorf(format string, a ...any) error { return fmt.Errorf("textos: "+format, a...) }

// ---- ventanas de tiempo (animaciones) ------------------------------------------------------------------------------

// readNeedPair: lo que tarda en leerse una frase (la lengua más larga manda), con el inglés que dé el usuario.
func readNeedPair(es, en string) float64 {
	n := utf8.RuneCountInString(es)
	if en == "" {
		en = langDataEN[es]
	}
	if m := utf8.RuneCountInString(en); m > n {
		n = m
	}
	return readNeedLen(n)
}

// readNeedLen: segundos para leer n caracteres (la regla de readtime.go).
func readNeedLen(n int) float64 {
	need := readBase + readPerChar*float64(n)
	if need < readMin {
		need = readMin
	}
	return need
}

// safeChars: el mayor número de caracteres que se lee dentro de win segundos (0 si ni la frase mínima cabe).
func safeChars(win float64) int {
	n := 0
	for readNeedLen(n+1) <= win+1e-9 && n < 400 {
		n++
	}
	return n
}

// safeCharsFn: igual, pero cuando la ventana depende del propio texto (p. ej. lo que tarda en escribirse).
func safeCharsFn(win func(text string) float64) int {
	n := 0
	for n < 400 && readNeedLen(n+1) <= win(strings.Repeat("x", n+1))+1e-9 {
		n++
	}
	return n
}

// warnWindows avisa de las frases que no caben en la ventana de su animación (no corta nada).
func warnWindows(s *textSrc, g string, ps []phrase, fac map[string]bool, path string) {
	if s.win == nil {
		return
	}
	for i, p := range ps {
		w := s.win(g, i, p.es)
		if w <= 0 || fac[p.es] {
			continue
		}
		if need := readNeedPair(p.es, p.en); need > w+1e-9 {
			textWarn("%s: %q frase %d necesita %.1f s para leerse y la animación solo la enseña %.1f s (máximo seguro %d caracteres): %q",
				path, g, i+1, need, w, safeChars(w), p.es)
		}
	}
}

// limitNote: el texto de ayuda con el máximo seguro de cada frase de un grupo (en orden).
func limitNote(s *textSrc, g string) string {
	if f := s.freeOf[g]; f != "" {
		return f
	}
	if s.win == nil {
		return s.freeNote
	}
	b := s.builtin[g]
	lim := make([]string, len(b))
	same, any, star := true, false, false
	for i, l := range b {
		w := s.win(g, i, l)
		if w <= 0 {
			lim[i] = "sin límite"
			continue
		}
		any = true
		sc := safeCharsFn(func(t string) float64 { return s.win(g, i, t) })
		if fr := utf8.RuneCountInString(l); fr > sc { // la ventana de fábrica ya no cumple la regla de lectura: no la alargues
			lim[i] = fmt.Sprintf("%d*", fr)
			star = true
		} else {
			lim[i] = fmt.Sprint(sc)
		}
		if lim[i] != lim[0] {
			same = false
		}
	}
	if !any {
		return s.freeNote
	}
	starNote := ""
	if star {
		starNote = " (* = esa ventana de fábrica ya es más corta que la regla de lectura: no alargues esa frase)."
	}
	if same && len(lim) > 1 {
		return "Longitud máxima segura: " + lim[0] + " caracteres por frase (lo que se lee en el tiempo que sale en pantalla; cuenta la lengua más larga, español o inglés). Si te pasas, el juego avisa en la consola pero no corta nada." + starNote
	}
	return "Longitud máxima segura por frase, en orden: " + strings.Join(lim, ", ") + " (caracteres que se leen en el tiempo que sale en pantalla; cuenta la lengua más larga, español o inglés). Si te pasas, el juego avisa en la consola pero no corta nada." + starNote
}
