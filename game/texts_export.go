package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Exportador: vuelca los valores de fábrica (las tablas del código) a assets/text/*.json con formato legible.
//   go run ./tools/mktext            (desde la raíz del repo)
//   PH_WRITE_TEXT=1 go test -run TestExportText ./game/
// Es la ÚNICA forma de actualizar esos ficheros cuando cambia una frase en el código.

func jsonStr(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(s)
	return strings.TrimRight(b.String(), "\n")
}

func exportPhrase(es string, raw bool, en0 string) string {
	if !raw {
		if en0 != "" && en0 != es {
			return "{\"es\": " + jsonStr(es) + ", \"en\": " + jsonStr(en0) + "}"
		}
		if en, ok := langDataEN[es]; ok && en != "" && en != es {
			return "{\"es\": " + jsonStr(es) + ", \"en\": " + jsonStr(en) + "}"
		}
	}
	return jsonStr(es)
}

func writeHelpList(sb *strings.Builder, indent string, lines []string) {
	sb.WriteString(indent + "\"_ayuda\": [\n")
	for i, l := range lines {
		sb.WriteString(indent + "  " + jsonStr(l))
		if i < len(lines)-1 {
			sb.WriteString(",")
		}
		sb.WriteString("\n")
	}
	sb.WriteString(indent + "]")
}

// renderTextFiles: contenido de cada fichero (nombre -> bytes), a partir de los valores de FÁBRICA.
func renderTextFiles() map[string][]byte {
	initTextSrcs()
	out := map[string][]byte{}
	for _, f := range textFileOrder() {
		var sb strings.Builder
		sb.WriteString("{\n")
		writeHelpList(&sb, "  ", append(append([]string{}, textFileHelp[f]...),
			"Las claves que empiezan por _ son comentarios y el juego las ignora. Más ayuda: assets/text/LEEME_TEXTOS.txt."))
		for _, s := range textSrcs {
			if s.file != f {
				continue
			}
			sb.WriteString(",\n  " + jsonStr(s.section) + ": {\n")
			sb.WriteString("    \"_ayuda\": " + jsonStr(s.help))
			for _, g := range sortedKeys(s.builtin) {
				if d := groupComment(s, g); d != "" {
					sb.WriteString(",\n    " + jsonStr("_"+g) + ": " + jsonStr(d))
				}
				sb.WriteString(",\n    " + jsonStr(g) + ": [")
				for i, l := range s.builtin[g] {
					if i > 0 {
						sb.WriteString(",")
					}
					en0 := ""
					if s.enOf != nil {
						en0 = s.enOf(g, i)
					}
					sb.WriteString("\n      " + exportPhrase(l, s.raw, en0))
				}
				sb.WriteString("\n    ]")
			}
			sb.WriteString("\n  }")
		}
		sb.WriteString("\n}\n")
		out[f] = []byte(sb.String())
	}
	return out
}

// ExportTexts escribe los ficheros de fábrica en dir (normalmente assets/text). Lo usa tools/mktext.
func ExportTexts(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, data := range renderTextFiles() {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// groupComment: el comentario "_grupo" del JSON: cuándo sale + número de frases fijo + límite de longitud.
func groupComment(s *textSrc, g string) string {
	var parts []string
	if s.desc != nil {
		if d := s.desc(g); d != "" {
			parts = append(parts, d)
		}
	}
	if (s.fixedLen || s.fixedOf[g]) && len(s.builtin[g]) > 1 {
		parts = append(parts, fmt.Sprintf("Deja EXACTAMENTE %d frases (una por hueco, en este orden).", len(s.builtin[g])))
	}
	if n := limitNote(s, g); n != "" {
		parts = append(parts, n)
	}
	return strings.Join(parts, " ")
}
