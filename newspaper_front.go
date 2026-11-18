package main

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// THE FRONT PAGE OF THE PARTY (v1.6.x, the owner: "the papers still have no news of the party I finished; everything
// is random, with no soul"). The big headline and its subtitle now belong to the party that has just ended: every
// party of the list (and the secret island) has its own front pages (newspaper_front_data*.go), and each one asks for
// what really happened (no deaths, a massacre, a famous guest killed, the police, nobody saw anything, the medal...).
// A few shared front pages, still about the place ({TT} / {W}), tell the rarer results: the VIP killed, a party over
// in a flash or one that lasted ages, the character the player wore, two players, the big set pieces (UFO, zombies...).
//
// Choice: the front pages whose need the party meets; the big set pieces first, then a dead famous / VIP, then the
// party's own results, then the shared results, then the party's general ones. What the last parties of the session
// printed goes to the back of the line (the ids live with the template news, paperSession.tplRecent), so the same
// party played twice in a row never repeats its headline. Deterministic for one party (its seed), never g.rng.
//
// Slots (besides those of ptExpand: {V} a dead famous, {F} a famous guest, {G} a guest alive, {I} the VIP, {N} the
// kills, {M} the guests of the party): {TT} the name of the party in capitals, {W} the place with its article ("la
// plaza de toros"; {^W} capitalised), {T} the time ("4:10"), {H} the character the player wore.
// ---------------------------------------------------------------------------

// paperFrontTpl: one front page: the need, the headline and the subtitle, in Spanish and English.
type paperFrontTpl struct {
	need             string
	head, sub        string
	headEN, subEN    string
	shared, specific bool // filled by paperFrontAll
}

// pfr: one front page (need, headline ES, subtitle ES, headline EN, subtitle EN).
func pfr(need, head, sub, headEN, subEN string) paperFrontTpl {
	return paperFrontTpl{need: need, head: head, sub: sub, headEN: headEN, subEN: subEN}
}

var paperFrontBank = map[string][]paperFrontTpl{}

// paperPlaceInfo: how the paper names a party: the name in capitals (headlines) and the place with its article.
type paperPlaceInfo struct{ name, nameEN, place, placeEN string }

var paperPlaces = map[string]paperPlaceInfo{
	"house":        {"FIESTA EN CASA", "HOUSE PARTY", "la casa de la fiesta", "the party house"},
	"beach":        {"MIAMI BEACH", "MIAMI BEACH", "la playa de Miami", "the beach in Miami"},
	bankIcon:       {"EL BANCO", "THE BANK", "el banco", "the bank"},
	"ranch":        {"BARCELONA", "BARCELONA", "Barcelona", "Barcelona"},
	"bull":         {"PLAZA DE TOROS", "BULLRING", "la plaza de toros", "the bullring"},
	"eiffel":       {"PARÍS", "PARIS", "París", "Paris"},
	"alcala":       {"ALCALÁ DE HENARES", "ALCALÁ DE HENARES", "Alcalá de Henares", "Alcalá de Henares"},
	"boat":         {"CRUCERO NOCTURNO", "NIGHT CRUISE", "el crucero", "the cruise ship"},
	"funfair":      {"PARQUE DE ATRACCIONES", "FUNFAIR", "la feria", "the funfair"},
	"stadium":      {"ESTADIO", "STADIUM", "el estadio", "the stadium"},
	"festival":     {"COMISARÍA", "POLICE STATION", "la comisaría", "the police station"},
	"skate":        {"SKATE PARK", "SKATE PARK", "el skate park", "the skate park"},
	"grave":        {"CEMENTERIO", "GRAVEYARD", "el cementerio", "the graveyard"},
	"guadalajara":  {"GUADALAJARA", "GUADALAJARA", "Guadalajara", "Guadalajara"},
	"circuit":      {"NASHCAR", "NASHCAR", "el óvalo de Nashcar", "the Nashcar oval"},
	"snow":         {"ESTACIÓN DE ESQUÍ", "SKI RESORT", "la estación de esquí", "the ski resort"},
	"roof":         {"AZOTEA", "ROOFTOP", "la azotea", "the rooftop"},
	"casino":       {"LAS VEGAS", "LAS VEGAS", "Las Vegas", "Las Vegas"},
	"highway":      {"AUTOPISTA", "MOTORWAY", "la autopista", "the motorway"},
	"italy":        {"ITALIA", "ITALY", "Italia", "Italy"},
	"train":        {"ESTACIÓN DE TREN", "TRAIN STATION", "la estación de tren", "the train station"},
	oktoIcon:       {"OKTOBERFEZT", "OKTOBERFEZT", "la Oktoberfezt", "the Oktoberfezt"},
	"hockey":       {"PISTA DE HOCKEY", "HOCKEY RINK", "la pista de hockey", "the hockey rink"},
	"disco70":      {"DISCO SETENTERA", "70S DISCO", "la disco setentera", "the 70s disco"},
	"pirate":       {"BARCO PIRATA", "PIRATE SHIP", "el barco pirata", "the pirate ship"},
	"station":      {"ESTACIÓN ESPACIAL", "SPACE STATION", "la estación espacial", "the space station"},
	paperIslandKey: {"ISLA NUBLADA", "ISLA NUBLADA", "la Isla Nublada", "Isla Nublada"},
}

// paperIslandKey: the bank of the secret island (it is no party of the list).
const paperIslandKey = "jurassic"

// paperPlaceOf: the names of the party of these facts ("" key: a neutral "the party").
func paperPlaceOf(f paperFacts) paperPlaceInfo {
	if p, ok := paperPlaces[f.levelKey]; ok {
		return p
	}
	return paperPlaceInfo{"LA FIESTA", "THE PARTY", "la fiesta", "the party"}
}

// paperFrontNeedOK: the needs of the news of the party plus the results of the party.
func paperFrontNeedOK(f paperFacts, need string) bool {
	switch need {
	case "medal":
		return f.objMet
	case "nomedal":
		return f.medalOn && !f.objMet
	case "unseen":
		return f.seen == 0 && f.kills > 0
	case "seenmany":
		return f.seen >= 5
	case "fast":
		return f.secs > 0 && f.secs <= 150
	case "slow":
		return f.secs >= 480
	case "hero":
		return f.hero.name != ""
	case "two":
		return f.two
	case "few":
		return f.kills >= 1 && f.kills <= 3
	case "bloody":
		return f.kills >= 8
	case "stars":
		return f.stars >= 3
	}
	return paperLevelNeedOK(f, need)
}

// paperFrontAll: the front pages a party can print (its own and the shared ones).
func paperFrontAll(key string) []paperFrontTpl {
	var out []paperFrontTpl
	for _, t := range paperFrontBank[key] {
		t.specific = t.need != ""
		out = append(out, t)
	}
	for _, t := range paperFrontShared {
		t.shared = true
		out = append(out, t)
	}
	return out
}

// paperFrontID: the id of a front page (remembered by the session like the template news).
func paperFrontID(key string, t paperFrontTpl, i int) string {
	if t.shared {
		return "fr:*:" + strconv.Itoa(i)
	}
	return "fr:" + key + ":" + strconv.Itoa(i)
}

// paperFrontTier: lower = more newsworthy.
func paperFrontTier(t paperFrontTpl) uint64 {
	switch {
	case strings.HasPrefix(t.need, "rare:"):
		return 0
	case t.need == "vipdead" || t.need == "famousdead":
		return 1
	case t.specific:
		return 2
	case t.shared:
		return 3
	}
	return 4
}

// paperFrontPick: the front page of the party and its id.
type paperFrontPick struct {
	id            string
	head, sub     string
	headEN, subEN string
	tpl           paperFrontTpl
	ok            bool
}

func paperFrontChoose(f paperFacts) paperFrontPick {
	if len(paperFrontBank[f.levelKey]) == 0 { // a party outside the list (random mode extras): the general headline
		return paperFrontPick{}
	}
	all := paperFrontAll(f.levelKey)
	type kv struct {
		k uint64
		i int
	}
	var cand []kv
	ownN := len(paperFrontBank[f.levelKey])
	for i, t := range all {
		if !paperFrontNeedOK(f, t.need) {
			continue
		}
		idx := i
		if t.shared {
			idx = i - ownN
		}
		id := paperFrontID(f.levelKey, t, idx)
		k := paperFrontTier(t)<<56 | paperTplHash(f.seed, id, 31)>>8
		if f.tplLast[id] { // the headline of the very last party: only if nothing else is possible
			k |= 1 << 63
		} else if f.tplAvoid[id] {
			k |= 1 << 62
		}
		cand = append(cand, kv{k, i})
	}
	if len(cand) == 0 {
		return paperFrontPick{}
	}
	sort.SliceStable(cand, func(a, b int) bool { return cand[a].k < cand[b].k })
	i := cand[0].i
	t := all[i]
	idx := i
	if t.shared {
		idx = i - ownN
	}
	id := paperFrontID(f.levelKey, t, idx)
	v := paperFrontVals(f, id, t.need)
	return paperFrontPick{id: id, tpl: t, ok: true,
		head: strings.ToUpper(paperFrontExpand(t.head, "es", f, &v)), sub: paperFrontExpand(t.sub, "es", f, &v),
		headEN: strings.ToUpper(paperFrontExpand(t.headEN, "en", f, &v)), subEN: paperFrontExpand(t.subEN, "en", f, &v)}
}

// paperFrontVals: the people and numbers of a front page or news (the dead one fits the need when it asks for one).
func paperFrontVals(f paperFacts, id, need string) ptVals {
	h := func(salt uint64) int { return int(paperTplHash(f.seed, id, salt) >> 1) }
	v := paperTplValues(f, paperTpl{id: id, ctx: "level:" + f.theme})
	var cand []paperDeath
	for _, d := range f.deaths {
		switch {
		case strings.HasPrefix(need, "dead:") && d.cause != need[5:]:
		case need == "famousdead" && !d.famous:
		default:
			cand = append(cand, d)
		}
	}
	if len(cand) > 0 {
		d := cand[h(21)%len(cand)]
		v.V, v.C = d.who, d.cause
	} else {
		v.V, v.C = ptPerson{name: "un invitado", en: "a guest"}, "other"
	}
	if len(f.guests) > 0 {
		v.G = f.guests[h(22)%len(f.guests)]
	} else {
		v.G = ptPerson{name: "un invitado", en: "a guest"}
	}
	if len(f.famous) > 0 {
		v.F = f.famous[h(23)%len(f.famous)]
	}
	if f.vipHere {
		v.I = f.vip
	} else {
		v.I = ptPerson{name: "el VIP", en: "the VIP"}
	}
	v.N, v.M = f.kills, f.guestsTotal
	return v
}

// paperFrontExpand: the slots of the place, the time and the player's character, then the slots of ptExpand.
func paperFrontExpand(s, lang string, f paperFacts, v *ptVals) string {
	p := paperPlaceOf(f)
	name, place := p.name, p.place
	hero := f.hero.name
	if lang == "en" {
		name, place = p.nameEN, p.placeEN
		if f.hero.en != "" {
			hero = f.hero.en
		}
	}
	if hero == "" {
		hero = pick2(lang == "en", "someone", "alguien")
	}
	if lang != "en" { // "de el parque" -> "del parque", "a el barco" -> "al barco"
		if rest, ok := strings.CutPrefix(place, "el "); ok {
			s = strings.NewReplacer(" de {W}", " del "+rest, " a {W}", " al "+rest).Replace(s)
		}
	}
	r := strings.NewReplacer("{TT}", name, "{^W}", ptUpperFirst(place), "{W}", place, "{T}", lsFmtTime(float64(f.secs)),
		"{H}", hero)
	return ptExpand(r.Replace(s), lang, v)
}

// paperFrontIDs: the id the session remembers for this party (paperTplIDs).
func paperFrontIDs(f paperFacts) []string {
	if p := paperFrontChoose(f); p.ok {
		return []string{p.id}
	}
	return nil
}

// ---- the caption of the photo: about the place (and, when the party had them, its dead or its famous guest) ----

type paperCapTpl struct{ need, es, en string }

var paperFrontCaptions = []paperCapTpl{
	{"", "{^W}, minutos después del último baile. El confeti no era confeti.", "{^W}, minutes after the last dance. The confetti was not confetti."},
	{"", "Vista de {W} esta noche. Nuestro fotógrafo pide un plus de peligro.", "View of {W} tonight. Our photographer wants danger money."},
	{"", "{^W}, en plena fiesta. Si se fija, alguien ya no se mueve.", "{^W}, mid-party. Look closely: somebody has stopped moving."},
	{"", "Instantánea de {W}. Se ruega no ampliar la imagen.", "Snapshot of {W}. Readers are asked not to zoom in."},
	{"", "Así quedó {W}. El de la limpieza ha dimitido por carta.", "This is how {W} ended up. The cleaner resigned by letter."},
	{"", "{^W}, vista desde una silla. El fotógrafo no se atrevió a bajar.", "{^W}, seen from a chair. The photographer would not come down."},
	{"", "La foto de la noche en {W}. Nadie quiso salir sonriendo.", "The photo of the night at {W}. Nobody wanted to smile."},
	{"", "{^W}, poco antes del silencio. Al fondo, el asesino (borroso).", "{^W}, shortly before the silence. Back: the killer (blurred)."},
	{"", "Foto exclusiva de {W}. El flash fue lo único que no murió.", "Exclusive photo of {W}. The flash was the only thing that survived."},
	{"", "Imagen de {W}. Los forenses piden no tocar nada. Nadie toca nada.", "Image of {W}. Forensics say touch nothing. Nobody does."},
	{"dead", "Esto es {W}. {V} no sale: ya no estaba para fotos.", "This is {W}. {V} is not in it: no longer up for photos."},
	{"famous", "{F}, en algún lugar de la foto. Jura que es su lado bueno.", "{F}, somewhere in the photo. Swears it is the good side."},
	{"hero", "{H}, o alguien igualito, sale por la esquina de la foto.", "{H}, or a perfect lookalike, slips out of the corner of the photo."},
	{"calm", "{^W} sin una sola baja. La foto más aburrida del año.", "{^W} without a single death. The dullest photo of the year."},
}

// paperFrontCaptionIdx: the caption of the photo of the party (not one the last parties printed, when possible).
func paperFrontCaptionIdx(f paperFacts) int {
	best, bk := 0, ^uint64(0)
	for i, c := range paperFrontCaptions {
		if !paperFrontNeedOK(f, c.need) {
			continue
		}
		k := paperTplHash(f.seed, "cap:"+strconv.Itoa(i), 41) >> 1
		if f.avoid[c.es] {
			k |= 1 << 63
		}
		if k < bk {
			best, bk = i, k
		}
	}
	return best
}

// paperFrontCaption: the chosen caption, filled in both languages.
func paperFrontCaption(f paperFacts) (es, en string) {
	c := paperFrontCaptions[paperFrontCaptionIdx(f)]
	v := paperFrontVals(f, "cap", c.need)
	return paperFrontExpand(c.es, "es", f, &v), paperFrontExpand(c.en, "en", f, &v)
}

// paperLang: the text of the language on screen.
func paperLang(es, en string) string {
	if uiLang == "en" {
		return en
	}
	return es
}

// paperHeroNow: the character player 1 wore in the wardrobe (won or bought), as the paper names it; the default look
// and a character made in the editor have no name (the paper then says nothing about it).
func (g *Game) paperHeroNow() ptPerson {
	if g == nil || g.editedMainCharacter() {
		return ptPerson{}
	}
	slug := g.equipOf(0, "base")
	if !wardBaseValid(slug) {
		return ptPerson{}
	}
	cards := albumCards()
	for i := range cards {
		c := &cards[i]
		if c.kind() != cardChar || c.slug != slug {
			continue
		}
		n := paperFamousName(c.nameES)
		if n == "" {
			return ptPerson{}
		}
		p := ptPerson{name: n}
		if en, ok := langDataEN[n]; ok && en != n && paperFamousName(en) != "" {
			p.en = en
		}
		if mk := presetByName(slug); mk != nil {
			p.fem = mk(rand.New(rand.NewSource(1))).Female
		}
		return p
	}
	return ptPerson{}
}
