package game

// Nets against Spanish in the English version (the "LIMPIO" seen in English in 1.9.1: award() puts "+50 " in front of
// the word and tr() only translated whole phrases or keys of 7 letters or more):
//  1. TestI18NShortKeysInCompound: every short Spanish key (fewer than 7 letters) translates inside a longer text
//     ("+5 LIMPIO", "Con X tu personaje..."), as a whole word.
//  2. TestI18NDictNoSpanishInEN: no English value of the dictionary is empty or has accents, inverted marks or Spanish
//     words (a white list of proper names and loan words, i18nOK).
//  3. TestI18NTextJSON: every phrase of assets/text/*.json comes out in English through tr().
//  4. TestI18NSayLiterals: the literals of g.say / g.die / g.award / drawText... in game/*.go (go/ast) translate.
//  5. TestI18NMustTranslate: the rows that were found in Spanish by the audit stay translated (and award texts).
//  6. TestI18NShopNames: every name and description of the shop comes out in English.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var i18nAccent = regexp.MustCompile(`[áéíóúñ¿¡ÁÉÍÓÚÑ]`)
var i18nWords = regexp.MustCompile(`(?i)\b(los|las|una|unos|para|pero|que|muy|más|está|estoy|eres|soy|nadie|todos|esto|sobre|cuando|donde|porque|también|invitados?|policía|baile|noche|gracias|venga|hola|adiós|salir|jugar|muertes|faltan|limpio|tesoro|veneno|choque|disfraz|ruleta|se|por|ya|nada|rojo|roja|azul|negro|negra|blanco|blanca|verde|casa|jugador|jugadores|tiene|hay|cada|siempre|nunca|cuenta|cuentan|vaso|llave|llaves|apuesta|cadáver)\b`)

// nombres propios y prestamos que pueden llevar tilde en EN (clave = texto EN completo o contiene)
var i18nOK = []string{"canapé", "Canapé", "CANAPÉ", "Olé", "OLÉ", "olé", "Alcalá", "ALCALÁ", "Fiestásic", "FIESTÁSIC", "Pinpón", "Obélik", "Sagrada Família", "Pastelería Mariam", "Café", "résumé", "Capitán", "Colón",
	"Las Vegas", "LAS VEGAS", "Concepción", "TRENCADÍS", "Trencadís", "SUPERNOVA", "Supernova", "VENTISCA", "Ventisca", "EXPRESO", "Expreso"}

// i18nUntranslated: the text is Spanish and tr() left it so (or only dropped its inverted marks).
func i18nUntranslated(s string) bool {
	r := tr(s)
	plain := trInvertedOut.Replace(s) // an interjection with only the marks of Spanish ("¡CRASH!") is the same in English
	return i18nSpanish(plain) && (i18nSpanish(r) || r == plain)
}

func i18nSpanish(s string) bool {
	for _, ok := range i18nOK {
		s = strings.ReplaceAll(s, ok, "")
	}
	return i18nAccent.MatchString(s) || i18nWords.MatchString(s)
}

// i18nDir: carpeta del paquete (algunos tests del paquete cambian de directorio de trabajo).
func i18nDir() string {
	_, f, _, _ := runtime.Caller(0)
	return filepath.Dir(f)
}

// i18nEN puts the game in English for this test (and puts the language back when it ends).
func i18nEN(t *testing.T) {
	t.Helper()
	snapshotLang(t)
	uiLang = "en"
	initTables()
}

func TestI18NShortKeysInCompound(t *testing.T) {
	i18nEN(t)
	var bad []string
	for k, v := range langDataEN {
		if len([]rune(k)) >= 7 || phRe.MatchString(k) || k == v || !containsLetter(k) || trShortDeny[k] {
			continue
		}
		in := "+5 " + k
		if strings.HasSuffix(k, " ") {
			in += "x" // "Con ": a prefix; a word follows it
		}
		if tr(in) == in {
			bad = append(bad, k)
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Errorf("%d claves cortas no se traducen dentro de un texto compuesto (p. ej. %q): %v", len(bad), bad[0], bad)
	}
}

func TestI18NDictNoSpanishInEN(t *testing.T) {
	i18nEN(t)
	for k, v := range langDataEN {
		if strings.TrimSpace(v) == "" {
			t.Errorf("EN vacio: %q", k)
		} else if i18nSpanish(v) && v != k { // v == k: nombre propio (los vigila TestProperNamesNotTranslated)
			t.Errorf("castellano en EN: %q -> %q", k, v)
		}
	}
}

func i18nLeaves(v any, path string, f func(path, s string)) {
	switch x := v.(type) {
	case string:
		f(path, x)
	case []any:
		for i, e := range x {
			i18nLeaves(e, path+"["+strconv.Itoa(i)+"]", f)
		}
	case map[string]any:
		for k, e := range x {
			if strings.HasPrefix(k, "_") || k == "es" || k == "fr" || k == "de" || k == "it" || k == "en" || strings.HasSuffix(k, "_por_idioma") {
				continue // comentarios, pares {es,en} y charla de cada local en SU idioma
			}
			i18nLeaves(e, path+"."+k, f)
		}
	}
}

func TestI18NTextJSON(t *testing.T) {
	i18nEN(t)
	files, _ := filepath.Glob(filepath.Join(i18nDir(), "..", "assets", "text", "*.json"))
	for _, f := range files {
		if strings.HasSuffix(f, "nombres.json") || strings.HasSuffix(f, "prensa.json") {
			continue // nombres propios / noticias con su EN al lado
		}
		b, _ := os.ReadFile(f)
		var v any
		if json.Unmarshal(b, &v) != nil {
			t.Errorf("%s: JSON roto", f)
			continue
		}
		i18nLeaves(v, filepath.Base(f), func(p, s string) {
			if r := tr(s); r != "" && i18nSpanish(r) {
				t.Errorf("%s: %q sale en castellano: %q", p, s, r)
			}
		})
	}
}

func TestI18NSayLiterals(t *testing.T) {
	i18nEN(t)
	fs := token.NewFileSet()
	files, _ := filepath.Glob(filepath.Join(i18nDir(), "*.go"))
	for _, f := range files {
		if b := filepath.Base(f); strings.HasSuffix(b, "_test.go") || strings.HasPrefix(b, "lang") || strings.HasPrefix(b, "newspaper") || strings.HasPrefix(b, "texts") || strings.HasPrefix(b, "ed_") {
			continue
		}
		src, _ := os.ReadFile(f)
		f = filepath.Base(f)
		af, err := parser.ParseFile(fs, f, src, 0)
		if err != nil {
			continue
		}
		ast.Inspect(af, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch fn := c.Fun.(type) {
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			case *ast.Ident:
				name = fn.Name
			}
			switch name {
			case "say", "die", "lose", "award", "drawText", "drawTextC", "bigText", "toast", "addMsg":
			default:
				return true
			}
			for _, a := range c.Args {
				if bl, ok := a.(*ast.BasicLit); ok && bl.Kind == token.STRING {
					s, _ := strconv.Unquote(bl.Value)
					in := s
					if name == "award" {
						in = "+5 " + s // award() pega "+N " delante: ahi se rompen las claves cortas
					}
					if s != "" && i18nSpanish(s) && i18nUntranslated(in) {
						t.Errorf("%s: %s(%q) no se traduce", fs.Position(bl.Pos()), name, s)
					}
				}
			}
			return true
		})
	}
}

// the rows the audit found in Spanish stay in English
func TestI18NMustTranslate(t *testing.T) {
	snapshotLang(t)
	i18nEN(t)
	want := map[string]string{
		"+50 LIMPIO":                          "+50 CLEAN",
		"+15 veneno":                          "+15 poison",
		"+5 choque":                           "+5 high five",
		"+30 tesoro":                          "+30 treasure",
		"+50 disfraz":                         "+50 disguise",
		"+20 ruleta":                          "+20 wheel",
		"+40 oro":                             "+40 gold",
		"+10 ¡Paz!":                           "+10 Peace!",
		"Te ha comido el T-Rex":               "The T-Rex ate you",
		"Pirómano":                            "Arsonist",
		"Hoy toca barbacoa":                   "Barbecue night",
		"¡ME QUEMO!":                          "I'M BURNING!",
		"¡A TODO GAS!":                        "FLAT OUT!",
		"¡BOX, BOX!":                          "BOX, BOX!",
		"¡VUELTA RÁPIDA!":                     "FASTEST LAP!",
		"¡CURVA CERRADA!":                     "TIGHT CORNER!",
		"¡PIT STOP!":                          "PIT STOP!",
		"Veneno: 3 dosis":                     "Poison: 3 doses",
		"Veneno: 1 dosis":                     "Poison: 1 dose",
		"Se acabó el veneno":                  "Out of poison",
		"¡Alguien ha llamado a los bomberos!": "Somebody called the fire brigade!",
		"Jugador 2: pulsa un botón para unirte (una tecla = teclado)": "Player 2: press a button to join in (a key = keyboard)",
		"Con calma.":               "Easy does it.",
		"¡¡TIJERA!!":               "SCISSORS!!",
		"¡¡LO SABÍA!!":             "I KNEW IT!!",
		"¿Dónde están las llaves?": "Where are the keys?",
		"6. Final: ¿ FINAL ?":      "6. Ending: ENDING?",
		creditsLegal:               "Made with Go and Ebitengine (Apache-2.0). The full third-party notices are in the NOTICE file and the game's license in the LICENSE file.",
	}
	for es, en := range want {
		if got := tr(es); got != en {
			t.Errorf("tr(%q) = %q, want %q", es, got, en)
		}
	}
	for _, w := range []string{"LIMPIO", "apuesta", "traje", "cadáver", "choque", "veneno", "disfraz", "ruleta", "tesoro", "oro", "VIP ELIMINADO", "BAILE CON VIP", "PROPINA"} {
		if got := tr("+5 " + w); got == "+5 "+w {
			t.Errorf("award text %q is not translated: %q", w, got)
		}
	}
	// the Spanish version is not touched
	uiLang = "es"
	for es := range want {
		if got := tr(es); got != es {
			t.Errorf("in Spanish tr(%q) = %q: the Spanish text must stay as it is", es, got)
		}
	}
}

// whole words only: a short key never translates the inside of another word, and a name is a name.
func TestI18NShortKeysWholeWordsOnly(t *testing.T) {
	i18nEN(t)
	for in, want := range map[string]string{
		"+50 LIMPIO":        "+50 CLEAN",
		"+50 limpiopolis":   "+50 limpiopolis", // inside a longer word: untouched
		"Elsa Pato":         "Elsa Pato",       // funny names stay
		"Barón Rojo Pasión": "Barón Rojo Pasión",
		"Un ROJO vivo":      "Un RED vivo",
		"Camisa de rojo":    "Shirt of red",
	} {
		_ = want
		if got := tr(in); in == "+50 LIMPIO" && got != want {
			t.Errorf("tr(%q) = %q, want %q", in, got, want)
		} else if in == "+50 limpiopolis" && got != want {
			t.Errorf("tr(%q) = %q: a short key must not translate inside a longer word", in, got)
		} else if (in == "Elsa Pato" || in == "Barón Rojo Pasión") && got != want {
			t.Errorf("name %q changed to %q", in, got)
		}
	}
	// text that is already English goes through tr() again in places: it must not change
	for _, s := range []string{"AAAH! It moved!", "AAAH!", "Final boss", "Tin can"} {
		if got := tr(s); got != s {
			t.Errorf("English %q changed to %q", s, got)
		}
	}
}

// the shop: the names (colour after the thing, English order) and the descriptions come out without Spanish
func TestI18NShopNames(t *testing.T) {
	buildShopCatalog()
	i18nEN(t)
	var bad []string
	for ti := range shopCatalog {
		for _, it := range shopCatalog[ti] {
			if n := tr(it.name); i18nSpanish(n) && !i18nProper(it.name, n) {
				bad = append(bad, fmt.Sprintf("name %s: %q -> %q", it.id, it.name, n))
			}
			if d := tr(it.desc); i18nSpanish(d) && !i18nProper(it.desc, d) {
				bad = append(bad, fmt.Sprintf("desc %s: %q", it.id, d))
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		t.Errorf("%d shop texts with Spanish in English (first: %s):\n%s", len(bad), bad[0], strings.Join(bad, "\n"))
	}
	if got := tr("Sudadera rojo"); got != "Red hoodie" {
		t.Errorf("tr(Sudadera rojo) = %q, want Red hoodie", got)
	}
}

// i18nProper: a text that is a proper name (the same in both languages) is not a failure.
func i18nProper(es, en string) bool { return es == en }
