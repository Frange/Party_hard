package game

// The short names of every RETO and objective for their row in the band (topband.go): 15 characters at most, in both
// languages. The full sentence is said in the middle box when the party starts and in the detail box (Q / click).

var retoShortES = map[string][2]string{
	"calma":       {"Sangre fría", "Cold blood"},
	"fantasma":    {"Fantasma", "Ghost"},
	"sincuchillo": {"Sin cuchillo", "No knife"},
	"expres":      {"Exprés", "Express"},
	"sirenas":     {"Sin sirenas", "No sirens"},
	"pasito":      {"Sin correr", "No running"},
	"esposas":     {"Sin esposas", "No cuffs"},
	"estrellas":   {"Perfil bajo", "Low profile"},
	"cadena":      {"En cadena", "Chain"},
	"limpieza":    {"Esconde cuerpos", "Hide bodies"},
	"trampero":    {"Con trampas", "Trap kills"},
	"sinrastro":   {"Bajas limpias", "Clean kills"},
}

var objShortES = map[string][2]string{
	"house":       {"Oculta cuerpos", "Hide bodies"},
	"eiffel":      {"Bajas limpias", "Clean kills"},
	"hockey":      {"Sin trampas", "No traps"},
	"beach":       {"Socorristas", "Lifeguards"},
	"neon":        {"VIP del banco", "Bank VIPs"},
	"ranch":       {"Envenena", "Poison"},
	"alcala":      {"En terrazas", "Terrace kills"},
	"boat":        {"Que no te vean", "Stay unseen"},
	"stadium":     {"En el césped", "On the pitch"},
	"guadalajara": {"DJ al final", "DJ last"},
	"circuit":     {"Antes de 8:00", "Under 8:00"},
	"snow":        {"Esquiadores", "Skiers"},
	"roof":        {"En la piscina", "Pool zaps"},
	"highway":     {"Pocos hallazgos", "Bodies hidden"},
	"italy":       {"Anfiteatro", "Arena kills"},
	"train":       {"En las vías", "On the tracks"},
	"cake":        {"Mientras beben", "While drinking"},
	"disco70":     {"Mientras bailan", "While dancing"},
	"pirate":      {"A cañonazos", "Cannon kills"},
	"station":     {"Ingravidez", "Zero-g"},
	"bull":        {"Sin cuchillo", "No knife"},
	"festival":    {"De cada cuerpo", "Each unit"},
	"grave":       {"Asesinos", "Killers"},
	"casino":      {"VIP", "VIPs"},
	"skate":       {"Tecnoblade", "Tecnoblade"},
	royaleIcon:    {"Antes de 5:00", "Under 5:00"},
	huntedIcon:    {"Antes de 6:00", "Under 6:00"},
	wallyIcon:     {"Ojo de lince", "Eagle eye"},
	mazeIcon:      {"Atajos", "Shortcuts"},
}

func retoShort(id, name string) string {
	if v, ok := retoShortES[id]; ok {
		return objLang(v)
	}
	return tr(name)
}

// objShort: the key's short name, or fallback (already in the language of the game).
func objShort(key, fallback string) string {
	if v, ok := objShortES[key]; ok {
		return objLang(v)
	}
	return fallback
}
