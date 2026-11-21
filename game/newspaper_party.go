package game

import (
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ---------------------------------------------------------------------------
// THE NEWS OF THIS PARTY (v1.4.1): every party of the list has its own bank of 30+ small news (newspaper_party_news*.go)
// and the paper prints a few of them: up to two about what really happened in THIS party (who died and how, the famous
// guests who were there, the VIP, the police, the events) and one about the place itself. A news that needs a fact is
// only chosen when the party had it (never an invented death); with no facts the paper falls back to the news of the
// place. Slots (newspaper_tpl.go fills them): {V} a guest who died (his name), {C} how he died (a predicate that agrees
// with {V}), {F} a famous guest of the party, {G} a guest with a name who was there, {I} the VIP of the party.
//
// How a guest died: the game has no field for it, so killGuest's hook (pevGuestKilled, pe_fx.go) calls paperNoteDeath,
// which reads which function of the game killed him (the stab, the poison, the fire, a car...) and keeps it in memory
// for the party (paperDeathBook). Nothing is saved; nothing touches g.rng.
// ---------------------------------------------------------------------------

// paperLevelTpl: one news of a party. need: "" (about the place, always possible) or the fact it needs (paperLevelNeedOK).
type paperLevelTpl struct {
	need, head string
	es, en     string
}

// paperDeath: one guest who died in the party.
type paperDeath struct {
	who    ptPerson
	cause  string // knife, poison, trap, blast, elec, fire, car, animal, killer, police, event, other
	famous bool
	gu     *Guest // the guest, while his name is not known yet (killGuest names him right after: the body's label)
}

// paperCauses: the causes of death a news can ask for ("dead:fire"), with their predicates ({o} agrees with {V}).
var paperCauses = map[string][2]string{
	"knife":  {"acabó apuñalad{o}", "got stabbed"},
	"poison": {"murió envenenad{o}", "got poisoned"},
	"trap":   {"cayó en una trampa", "fell into a trap"},
	"blast":  {"saltó por los aires", "was blown sky-high"},
	"elec":   {"se electrocutó", "got electrocuted"},
	"fire":   {"acabó chamuscad{o}", "got toasted"},
	"car":    {"acabó atropellad{o}", "got run over"},
	"animal": {"perdió contra un animal", "lost a fight with an animal"},
	"killer": {"se cruzó con otro asesino", "met another killer"},
	"police": {"cayó a manos de la seguridad", "was taken down by security"},
	"event":  {"cayó en pleno desastre", "fell in the big disaster"},
	"other":  {"murió de forma rara", "died in a weird way"},
}

// paperDeathCallers: the function of the game that killed the guest -> the cause (prefix of the name, without the package).
var paperDeathCallers = []struct{ fn, cause string }{
	{"(*Game).stab", "knife"}, {"(*Game).debugCamKill", "knife"},
	{"(*Game).updatePoison", "poison"},
	{"(*Game).trapKill", "trap"}, {"(*Game).painterLands", "trap"}, {"(*Game).triggerTrapNow", "blast"},
	{"(*Game).stormStrike", "elec"}, {"(*Game).debugZapStep", "elec"},
	{"(*Game).fireHurt", "fire"},
	{"(*Game).runOver", "car"}, {"(*Game).roadRunOver", "car"}, {"(*Game).updateTrains", "car"}, {"(*Game).stepF1", "car"},
	{"(*Game).updateHorse", "animal"}, {"(*Game).animalKill", "animal"}, {"(*Game).venom", "animal"},
	{"(*Game).horseTrample", "animal"}, {"(*Game).stepStampede", "animal"}, {"(*Game).rexCandidates", "animal"},
	{"(*Game).stepRex", "animal"}, {"(*Game).gyBite", "animal"},
	{"(*Game).slasherThink", "killer"}, {"(*Game).updateKiller", "killer"}, {"(*Game).plagueTick", "killer"},
	{"(*Game).termShoot", "killer"},
	{"(*Game).copBrutal", "police"}, {"(*Game).vipPunishGuest", "police"}, {"(*Game).blameDemo", "police"},
	{"(*Game).stepEvent", "event"}, {"(*Game).gyZap", "event"},
}

// paperDeathBook: the deaths of the party on screen (memory only; a new level starts a new book).
var paperDeathBook struct {
	g    *Game
	lvl  *Level
	list []paperDeath
}

// paperDeathsOf: the deaths written down for this party of g, with their names (one with no name is left out).
func paperDeathsOf(g *Game) []paperDeath {
	b := &paperDeathBook
	if b.g != g || b.lvl != g.lvl {
		return nil
	}
	var out []paperDeath
	for _, d := range b.list {
		if d.who.name == "" && d.gu != nil {
			n := d.gu.name
			if n == "" {
				n = d.gu.nick
			}
			d.who.name = paperFamousName(n)
			if en, ok := langDataEN[d.who.name]; ok && en != d.who.name && paperFamousName(en) != "" {
				d.who.en = en
			}
		}
		d.gu = nil
		if d.who.name != "" {
			out = append(out, d)
		}
	}
	return out
}

// paperCauseFromStack: the cause of the death being dealt now, from the function of the game that called killGuest.
func paperCauseFromStack() string {
	if elecDeathNext {
		return "elec"
	}
	pcs := make([]uintptr, 12)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		fr, more := frames.Next()
		name := fr.Function // "main.(*Game).stab" (the binary) or "partyhardy.(*Game).stab" (the tests)
		if i := strings.LastIndexByte(name, '/'); i >= 0 {
			name = name[i+1:]
		}
		if i := strings.IndexByte(name, '.'); i >= 0 {
			name = name[i+1:]
		}
		if fr.Function != "" && !strings.Contains(name, "paperNoteDeath") && !strings.Contains(name, "pevGuestKilled") &&
			!strings.Contains(name, "killGuest") {
			for _, c := range paperDeathCallers {
				if strings.HasPrefix(name, c.fn) {
					return c.cause
				}
			}
			return "other"
		}
		if !more {
			return "other"
		}
	}
}

// paperNoteDeath: a guest has just died (called from killGuest through pevGuestKilled).
func (g *Game) paperNoteDeath(gu *Guest) {
	if g == nil || gu == nil {
		return
	}
	b := &paperDeathBook
	if b.g != g || b.lvl != g.lvl {
		b.g, b.lvl, b.list = g, g.lvl, nil
	}
	if len(b.list) >= 200 {
		return
	}
	famous := gu.cs != nil && gu.cs.Spec != nil && g.isFamous(gu.cs.Spec.Name)
	// the name is read later (paperDeathsOf): an ordinary guest gets his name from killGuest a moment after this, and
	// asking for it here would draw from the game's random numbers in another order
	fem := gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female
	b.list = append(b.list, paperDeath{who: ptPerson{fem: fem}, cause: paperCauseFromStack(), famous: famous, gu: gu})
}

// paperGuestsNow: up to 8 guests with a name who are alive at the end (only names the game already gave: nothing new
// is drawn from the name generator), sorted.
func (g *Game) paperGuestsNow() []ptPerson {
	var out []ptPerson
	seen := map[string]bool{}
	for _, gu := range g.guests {
		if gu == nil || gu.out() || gu.py != nil {
			continue
		}
		n := gu.name
		if n == "" {
			n = gu.nick
		}
		n = paperFamousName(n)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, ptPerson{name: n, fem: gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

// paperVIPNow: the VIP of the party (his name as the paper prints it) and whether he died.
func (g *Game) paperVIPNow() (vip ptPerson, here, dead bool) {
	for _, gd := range g.guards {
		if gd == nil || gd.vip != vipBoss {
			continue
		}
		d := vipByID(gd.vipID)
		if d == nil {
			continue
		}
		return paperVIPName(d), true, gd.dead
	}
	return ptPerson{}, false, false
}

// paperVIPName: "EL PADRINO NIPÓN" -> "el Padrino Nipón" (the article in lower case, the rest capitalised; roman
// numerals and abbreviations stay as they are).
func paperVIPName(d *vipDef) ptPerson {
	conv := func(s string) string {
		words := strings.Fields(s)
		for i, w := range words {
			lw := strings.ToLower(w)
			switch {
			case strings.Contains(w, ".") || (len(w) >= 2 && strings.Trim(w, "IVXLCDM") == ""):
			case lw == "el" || lw == "la" || lw == "los" || lw == "las" || lw == "the" || lw == "de" || lw == "del" || lw == "of":
				words[i] = lw
			default:
				r := []rune(lw)
				r[0] = unicode.ToUpper(r[0])
				words[i] = string(r)
			}
		}
		return strings.Join(words, " ")
	}
	p := ptPerson{name: conv(d.es), en: conv(d.en)}
	if paperFamousName(p.name) == "" || paperFamousName(p.en) == "" { // too long for a sentence: the short card name
		es, en := d.cardES, d.cardEN
		if es == "" {
			es = d.rankES
		}
		if en == "" {
			en = d.rankEN
		}
		p = ptPerson{name: conv(es), en: conv(en)}
	}
	if p.en == p.name {
		p.en = ""
	}
	p.fem = strings.HasPrefix(d.es, "LA ") // LA ESTRELLA DE CINE, LA SUPERESTRELLA DEL ROCK...
	return p
}

// paperLevelKeyOf: the key of the bank of a campaign party (its icon), "" outside the list or for a retired one.
func paperLevelKeyOf(idx int) string {
	if idx < 0 || idx >= campaignLen() || idx >= len(campaignLevels) || campaignLevels[idx].retired {
		return ""
	}
	return campaignLevels[idx].icon
}

// paperLevelNeedOK: does the party have what the news needs?
func paperLevelNeedOK(f paperFacts, need string) bool {
	switch {
	case need == "":
		return true
	case need == "dead":
		return len(f.deaths) > 0
	case strings.HasPrefix(need, "dead:"):
		for _, d := range f.deaths {
			if d.cause == need[5:] {
				return true
			}
		}
		return false
	case need == "famousdead":
		for _, d := range f.deaths {
			if d.famous {
				return true
			}
		}
		return false
	case need == "famous":
		return len(f.famous) > 0
	case need == "guest":
		return len(f.guests) > 0
	case need == "vip":
		return f.vipHere && !f.vipDead
	case need == "vipdead":
		return f.vipDead
	case need == "police":
		return f.cuffed > 0 || f.units != 0 || f.jailed
	case need == "calm":
		return f.kills == 0 && len(f.deaths) == 0 // nobody died at all (not even by the hand of others)
	case need == "many":
		return f.kills >= 15
	case need == "animal":
		return len(f.animalKinds) > 0
	case strings.HasPrefix(need, "event:"):
		return f.events[need[6:]]
	case strings.HasPrefix(need, "rare:"):
		return f.rare[need[5:]]
	}
	return false
}

// paperLevelID: the id of a news of the bank (the session remembers it with the template news).
func paperLevelID(key string, i int) string { return "lv:" + key + ":" + strconv.Itoa(i) }

// paperLevelPick: one chosen news of the party, filled in both languages.
type paperLevelPick struct {
	id, head, es, en string
	fact             bool // it tells a fact of the party (it needed one)
}

// paperLevelPicks: up to two news about what happened in this party and one about the place (all with different
// section heads); what the last parties of the session printed goes to the back of the line.
func paperLevelPicks(f paperFacts) []paperLevelPick {
	own := paperLevelBank[f.levelKey]
	if len(own) == 0 {
		return nil
	}
	// the party's own bank, then the shared news about its results (the place is named through {W}: newspaper_front.go)
	bank := append(append([]paperLevelTpl{}, own...), paperLevelResults...)
	idOf := func(i int) string {
		if i >= len(own) {
			return paperLevelID("*", i-len(own))
		}
		return paperLevelID(f.levelKey, i)
	}
	type kv struct {
		k uint64
		i int
	}
	var facts, place []kv
	for i, t := range bank {
		if !paperFrontNeedOK(f, t.need) {
			continue
		}
		id := idOf(i)
		// order: fresh first; then the ones of older parties; the very last party's ones go last of all (never twice
		// in a row while anything else is left); a shared result news never beats one of the party's own
		h := paperTplHash(f.seed, id, 11) >> 3
		if f.tplLast[id] {
			h |= 1 << 63
		} else if f.tplAvoid[id] {
			h |= 1 << 62
		}
		if i >= len(own) {
			h |= 1 << 61
		}
		if t.need == "" {
			place = append(place, kv{h, i})
		} else {
			facts = append(facts, kv{h, i})
		}
	}
	sort.SliceStable(facts, func(a, b int) bool { return facts[a].k < facts[b].k })
	sort.SliceStable(place, func(a, b int) bool { return place[a].k < place[b].k })
	heads := map[string]bool{}
	// one death per page: when the headline already tells one, the small news tell none (newspaper_front.go)
	fp := paperFrontChoose(f)
	deathTold := fp.ok && (strings.HasPrefix(fp.tpl.need, "dead") || fp.tpl.need == "famousdead")
	var out []paperLevelPick
	take := func(list []kv, n int, freshOnly bool) {
		got := 0
		for _, e := range list {
			if got >= n {
				return
			}
			if freshOnly && e.k&(3<<62) != 0 { // printed by one of the last parties: the place gets the room instead
				continue
			}
			t := bank[e.i]
			death := strings.HasPrefix(t.need, "dead") || t.need == "famousdead"
			if heads[t.head] || (death && deathTold) { // one death per page: two news would tell the same one twice
				continue
			}
			heads[t.head] = true
			deathTold = deathTold || death
			id := idOf(e.i)
			es, en := paperLevelFill(f, t, id)
			out = append(out, paperLevelPick{id, t.head, es, en, t.need != ""})
			got++
		}
	}
	// v1.6.x: the page is mostly about THIS party (the owner): up to three news of what happened, then its place
	room := paperLevelRoom - len(paperSpecialBriefs(f)) // the special news (secret guest, night's winner) take a place's room
	take(facts, minI(3, room), true)
	take(place, room-len(out), false) // with no facts the party gets more of its place
	return out
}

// paperLevelRoom: how many news of the party a page asks for (the layout prints the ones that fit, these first).
const paperLevelRoom = 7

// paperLevelFill fills one news of the bank with the facts of the party (deterministic from the seed and its id).
func paperLevelFill(f paperFacts, t paperLevelTpl, id string) (es, en string) {
	v := paperFrontVals(f, id, t.need)
	return paperFrontExpand(t.es, "es", f, &v), paperFrontExpand(t.en, "en", f, &v)
}

// paperLevelBriefs: the picks as small news.
func paperLevelBriefs(f paperFacts) []paperBrief {
	out := paperSpecialBriefs(f) // nightwinner.go: first, they are about this very party
	for _, p := range paperLevelPicks(f) {
		out = append(out, paperBrief{p.head, p.es, p.en})
	}
	return out
}

func init() {
	for k, v := range map[string]string{"ESQUELAS": "OBITUARIES", "POLICÍA": "POLICE", "SALUD": "HEALTH", "PRENSA": "PRESS",
		"TURISMO": "TOURISM", "FAMOSOS": "CELEBRITIES", "MISTERIO": "MYSTERY", "VIAJES": "TRAVEL", "CARTAS": "LETTERS",
		"OBJETOS PERDIDOS": "LOST PROPERTY", "DEPORTES": "SPORTS"} {
		if _, ok := paperBriefHeads[k]; !ok {
			paperBriefHeads[k] = v
		}
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}

// paperDemoDeaths: -leveldonedemo (debug, frozen progress) writes down three sample deaths with names of the party's
// guests (a famous one first if there is one), so the newspaper of the demo shows the news about the dead.
func (g *Game) paperDemoDeaths() {
	b := &paperDeathBook
	b.g, b.lvl, b.list = g, g.lvl, nil
	causes := []string{"knife", "fire", "poison"}
	var order []*Guest
	for _, gu := range g.guests {
		if gu != nil && !gu.out() && gu.cs != nil && gu.cs.Spec != nil && g.isFamous(gu.cs.Spec.Name) {
			order = append(order, gu)
			break
		}
	}
	for _, gu := range g.guests {
		if gu != nil && !gu.out() && gu.py == nil && (len(order) == 0 || gu != order[0]) {
			order = append(order, gu)
		}
	}
	for _, gu := range order {
		if len(b.list) >= len(causes) {
			break
		}
		n := paperFamousName(ensureNick(gu)) // debug only: the demo may draw names
		if n == "" {
			continue
		}
		famous := gu.cs != nil && gu.cs.Spec != nil && g.isFamous(gu.cs.Spec.Name)
		fem := gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female
		b.list = append(b.list, paperDeath{who: ptPerson{name: n, fem: fem}, cause: causes[len(b.list)], famous: famous})
	}
}
