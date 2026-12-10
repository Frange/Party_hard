package game

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ---------------------------------------------------------------------------
// Languages. All the text in the code is written in Spanish (a few HUD labels
// and titles in English); tr() translates whatever is about to be drawn into
// the language in force. The dictionary (lang_data.go) maps whole strings, and
// templates with %s / %d / {name} placeholders are matched by pattern so that
// formatted messages are translated too. The game and the editor each have
// their own language.
// ---------------------------------------------------------------------------

var (
	gameLang   = "es"
	editorLang = "es"
	uiLang     = "es" // the language of whatever is being drawn right now
)

type langFile struct {
	Game   string `json:"game"`
	Editor string `json:"editor"`
}

func langPath() string {
	root := assetsRoot(true)
	if root == "" {
		return ""
	}
	return filepath.Join(root, "language.json")
}

// langFileOff: the test binary never reads or writes the user's assets/language.json (TestMain sets it): a
// "game":"en" there would leave every test in English.
var langFileOff bool

func loadLanguages() {
	p := langPath()
	if p == "" || noAssets || langFileOff {
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var lf langFile
	if json.Unmarshal(data, &lf) != nil {
		return
	}
	if lf.Game == "en" || lf.Game == "es" {
		gameLang = lf.Game
	}
	if lf.Editor == "en" || lf.Editor == "es" {
		editorLang = lf.Editor
	}
}

func saveLanguages() {
	p := langPath()
	if p == "" || noAssets || progressFrozen || langFileOff {
		return
	}
	data, _ := json.MarshalIndent(langFile{gameLang, editorLang}, "", "  ")
	if os.WriteFile(p, data, 0o644) == nil {
		mirrorSaved(p) // its copy in the user folder (userdir.go)
	}
}

func otherLang(l string) string {
	if l == "en" {
		return "es"
	}
	return "en"
}

// ---- translation ------------------------------------------------------------------

type trTemplate struct {
	re   *regexp.Regexp
	to   string
	keep []bool // true: the capture is a number/format that is copied as is
}

type trTable struct {
	exact    map[string]string
	tpls     []trTemplate
	replacer *strings.Replacer
	cache    map[string]string
	// short: the keys of fewer than 7 letters ("LIMPIO", "cable", "Con "). They are not in the replacer (they would
	// hit the inside of other words), so inside a longer text ("+50 LIMPIO") they translate here, as whole words only.
	short    map[string]string
	shortLen []int // distinct byte lengths of short, longest first
	// noInverted: English never uses the inverted ! and ? of Spanish; they are dropped after translating.
	noInverted bool
}

const (
	trMarkOpen  = "\uE000" // wraps what the replacer already translated, so the short pass leaves it alone
	trMarkClose = "\uE001"
)

var trInvertedOut = strings.NewReplacer("¡", "", "¿", "")

// trShortDeny: short keys that are also plain English words: left to the exact match only.
var trShortDeny = map[string]bool{"tin": true, "Final": true, "AAAH": true}

var phRe = regexp.MustCompile(`%[-+#0-9.]*[sdvqfgxXtc%]|\{[a-z_]+\}`)

func buildTable(src map[string]string, shortWords bool) *trTable {
	t := &trTable{exact: src, cache: map[string]string{}}
	var keys []string
	for k := range src {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	var pairs []string
	frag := map[string]string{}
	for _, k := range keys {
		v := src[k]
		if phRe.MatchString(k) {
			if tp, ok := makeTemplate(k, v); ok {
				t.tpls = append(t.tpls, tp)
			}
			// the text between the placeholders also translates on its own, which
			// catches the same sentence with something added at the end
			ks, vs := phRe.Split(k, -1), phRe.Split(v, -1)
			if len(ks) == len(vs) {
				for i := range ks {
					if len(strings.TrimSpace(ks[i])) >= 5 && ks[i] != vs[i] && containsLetter(ks[i]) {
						frag[ks[i]] = vs[i]
					}
				}
			}
			continue
		}
		if len([]rune(k)) >= 7 {
			pairs = append(pairs, k, v)
		} else if shortWords && v != k && containsLetter(k) && !trShortDeny[k] {
			if t.short == nil {
				t.short = map[string]string{}
			}
			t.short[k] = v
		}
	}
	if t.short != nil {
		seen := map[int]bool{}
		for k := range t.short {
			if !seen[len(k)] {
				seen[len(k)] = true
				t.shortLen = append(t.shortLen, len(k))
			}
		}
		sort.Sort(sort.Reverse(sort.IntSlice(t.shortLen)))
	}
	var fk []string
	for k := range frag {
		if _, dup := src[k]; !dup {
			fk = append(fk, k)
		}
	}
	sort.Slice(fk, func(i, j int) bool { return len(fk[i]) > len(fk[j]) })
	for _, k := range fk {
		pairs = append(pairs, k, frag[k])
	}
	// longest first, so that the most specific piece wins
	type kv struct{ k, v string }
	var all []kv
	for i := 0; i+1 < len(pairs); i += 2 {
		v := pairs[i+1]
		if t.short != nil {
			v = trMarkOpen + v + trMarkClose
		}
		all = append(all, kv{pairs[i], v})
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i].k) > len(all[j].k) })
	pairs = pairs[:0]
	for _, e := range all {
		pairs = append(pairs, e.k, e.v)
	}
	if len(pairs) > 0 {
		t.replacer = strings.NewReplacer(pairs...)
	}
	return t
}

func makeTemplate(key, val string) (trTemplate, bool) {
	var sb strings.Builder
	sb.WriteString("^")
	var keep []bool
	last := 0
	for _, loc := range phRe.FindAllStringIndex(key, -1) {
		sb.WriteString(regexp.QuoteMeta(key[last:loc[0]]))
		tok := key[loc[0]:loc[1]]
		switch {
		case tok == "%%":
			sb.WriteString("%")
		case strings.HasSuffix(tok, "d"), strings.HasSuffix(tok, "f"), strings.HasSuffix(tok, "g"):
			sb.WriteString(`(-?[\d.,]+)`)
			keep = append(keep, true)
		default:
			sb.WriteString(`(.+?)`)
			keep = append(keep, false)
		}
		last = loc[1]
	}
	sb.WriteString(regexp.QuoteMeta(key[last:]))
	sb.WriteString("$")
	re, err := regexp.Compile(sb.String())
	if err != nil {
		return trTemplate{}, false
	}
	return trTemplate{re: re, to: val, keep: keep}, true
}

var trEN, trES *trTable

func initTables() {
	if trEN == nil {
		keepProperNames() // proper names are never translated (ipnames.go)
		trEN = buildTable(langDataEN, true)
		trEN.noInverted = true
		trES = buildTable(langDataES, false)
	}
}

// tr translates s into the language in force (uiLang).
func tr(s string) string {
	if s == "" {
		return s
	}
	initTables()
	t := trES
	if uiLang == "en" {
		t = trEN
	}
	if r, ok := t.cache[s]; ok {
		return r
	}
	r := t.translate(s, 0)
	if t.noInverted {
		r = trInvertedOut.Replace(r)
	}
	if len(t.cache) > 20000 {
		t.cache = map[string]string{}
	}
	t.cache[s] = r
	return r
}

func (t *trTable) translate(s string, depth int) string {
	if r, ok := t.exact[s]; ok {
		return r
	}
	if depth < 2 {
		for _, tp := range t.tpls {
			m := tp.re.FindStringSubmatch(s)
			if m == nil {
				continue
			}
			i := 0
			out := phRe.ReplaceAllStringFunc(tp.to, func(tok string) string {
				if tok == "%%" {
					return "%"
				}
				if i+1 >= len(m) {
					return tok
				}
				cap := m[i+1]
				k := i
				i++
				if k < len(tp.keep) && tp.keep[k] {
					return cap
				}
				return t.translate(cap, depth+1)
			})
			return out
		}
	}
	if t.replacer != nil {
		s = t.replacer.Replace(s)
	}
	if t.short != nil {
		s = t.translateShort(s)
	}
	return s
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// translateShort translates the short keys that stand as whole words in s, outside what the replacer already did.
func (t *trTable) translateShort(s string) string {
	var sb strings.Builder
	inDone := false
	prev := rune(0)
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == '\uE000':
			inDone = true
			i += n
			continue
		case r == '\uE001':
			inDone = false
			i += n
			prev = r
			continue
		case inDone:
			sb.WriteString(s[i : i+n])
			prev = r
			i += n
			continue
		}
		hit := false
		if !isWordRune(r) || !isWordRune(prev) {
			for _, L := range t.shortLen {
				if i+L > len(s) {
					continue
				}
				w := s[i : i+L]
				v, ok := t.lookupShort(w)
				if !ok {
					continue
				}
				first, _ := utf8.DecodeRuneInString(w)
				last, _ := utf8.DecodeLastRuneInString(w)
				if isWordRune(first) && isWordRune(prev) {
					continue
				}
				if isWordRune(last) && i+L < len(s) {
					if nr, _ := utf8.DecodeRuneInString(s[i+L:]); isWordRune(nr) && nr != '\uE000' {
						continue
					}
				}
				sb.WriteString(v)
				prev = last
				i += L
				hit = true
				break
			}
		}
		if !hit {
			sb.WriteString(s[i : i+n])
			prev = r
			i += n
		}
	}
	return sb.String()
}

// pickLanguage sets the language used while the game (or the editor) updates and draws.
func (g *Game) pickLanguage() {
	if g.mode == ModeEditor {
		uiLang = editorLang
	} else {
		uiLang = gameLang
	}
}

func containsLetter(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127 {
			return true
		}
	}
	return false
}

// lookupShort finds the short key for w. A word that only differs in the case of its first letter ("rojo" for "Rojo",
// "Oro" for "oro") or that is all in capitals ("ROJO") also matches, and the translation takes the same case.
func (t *trTable) lookupShort(w string) (string, bool) {
	if v, ok := t.short[w]; ok {
		return v, true
	}
	first, n := utf8.DecodeRuneInString(w)
	if !unicode.IsLetter(first) {
		return "", false
	}
	flip := func(s string, up bool) string {
		r, n := utf8.DecodeRuneInString(s)
		if up {
			return string(unicode.ToUpper(r)) + s[n:]
		}
		return string(unicode.ToLower(r)) + s[n:]
	}
	if unicode.IsLower(first) {
		if v, ok := t.short[flip(w, true)]; ok && !isAllUpper(v) {
			return flip(v, false), true
		}
	} else if rest := w[n:]; rest != strings.ToUpper(rest) || len([]rune(w)) < 2 { // "Oro" for "oro", not for "ORO"
		if v, ok := t.short[flip(w, false)]; ok {
			return flip(v, true), true
		}
	} else if v, ok := t.short[flip(strings.ToLower(w), true)]; ok && !isAllUpper(v) { // ROJO for Rojo
		return strings.ToUpper(v), true
	} else if v, ok := t.short[strings.ToLower(w)]; ok && !isAllUpper(v) { // ORO for oro
		return strings.ToUpper(v), true
	}
	return "", false
}

func isAllUpper(s string) bool { return s == strings.ToUpper(s) && s != strings.ToLower(s) }
