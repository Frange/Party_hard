package main

import (
	"strings"
)

// ---------------------------------------------------------------------------
// THE NIGHT'S WINNER in the newspaper (v1.4.1): when a party is completed the paper may tell who drank the most, who
// danced the most or who was the last one to leave, with his name. Counters per guest live in the Guest itself
// (Guest.drinks, Guest.danceT; game.go adds to them) and the last one to go out in nightBook: memory of the party
// only, nothing is saved. Only guests the game ALREADY named (a famous or named guest, or the label a body got) can
// win: nothing is drawn from the name generator here, and with no data the news is simply not printed.
//
// The secret guest found (secretguest.go) gets a small news of its own too. Both are "special" news of the party: they
// take the room of a news of the place, so the paper keeps its three news of the party (newspaper_party.go).
// ---------------------------------------------------------------------------

const (
	nightMinDrinks = 3    // the most drinks must be at least this
	nightMinDance  = 60.0 // seconds danced (printed in whole minutes)
)

// paperWinner: one category of the night (kind "" = nobody).
type paperWinner struct {
	kind string // drunk, dance, last
	who  ptPerson
	n    int // drinks / minutes danced
}

// nightBook: the last guest who went out in the party on screen.
var nightBook struct {
	g    *Game
	lvl  *Level
	last *Guest
}

// nightNoteOut: killGuest's hook: this guest has just gone out of the party.
func nightNoteOut(g *Game, gu *Guest) {
	if g == nil || gu == nil || gu.perf != "" || gu.py != nil {
		return
	}
	nightBook.g, nightBook.lvl, nightBook.last = g, g.lvl, gu
}

// nightName: the name the game already gave this guest ("" when none, or too long for a sentence).
func nightName(gu *Guest) ptPerson {
	n := gu.name
	if n == "" {
		n = gu.nick
	}
	n = paperFamousName(n)
	if n == "" {
		return ptPerson{}
	}
	p := ptPerson{name: n, fem: gu.cs != nil && gu.cs.Spec != nil && gu.cs.Spec.Female}
	if en, ok := langDataEN[n]; ok && en != n && paperFamousName(en) != "" {
		p.en = en
	}
	return p
}

// paperNightNow: the winners of each category of this party (those with enough data and a name).
func (g *Game) paperNightNow() []paperWinner {
	var drunk, dance *Guest
	for _, gu := range g.guests {
		if gu == nil || gu.perf != "" || gu.py != nil || nightName(gu).name == "" {
			continue
		}
		if gu.drinks >= nightMinDrinks && (drunk == nil || gu.drinks > drunk.drinks) {
			drunk = gu
		}
		if gu.danceT >= nightMinDance && (dance == nil || gu.danceT > dance.danceT) {
			dance = gu
		}
	}
	var out []paperWinner
	if drunk != nil {
		out = append(out, paperWinner{"drunk", nightName(drunk), drunk.drinks})
	}
	if dance != nil {
		out = append(out, paperWinner{"dance", nightName(dance), int(dance.danceT / 60)})
	}
	if b := &nightBook; b.g == g && b.lvl == g.lvl && b.last != nil {
		if p := nightName(b.last); p.name != "" {
			out = append(out, paperWinner{kind: "last", who: p})
		}
	}
	return out
}

// nightDemo: -leveldonedemo with -secretguest: a sample drinker and dancer for the demo newspaper (debug only).
func (g *Game) nightDemo() {
	if secretForce == 0 {
		return
	}
	for _, gu := range g.guests {
		if gu != nil && !gu.out() && gu.perf == "" && gu.py == nil {
			ensureNick(gu) // debug only: the demo may draw names
			if paperFamousName(ensureNick(gu)) != "" {
				gu.drinks, gu.danceT = 7, 200
				return
			}
		}
	}
}

// paperNightTexts: the news of each category (Spanish, English), two of each.
var paperNightTexts = map[string][][2]string{
	"drunk": {
		{"{^G} se tomó {N} copas y nadie bebió más en toda la fiesta. Pidió la última... dos veces.",
			"{G} had {N} drinks and nobody drank more all party long. {^G.he} ordered the last one... twice."},
		{"Premio a la barra: {G}, con {N} copas. El camarero ya {G.lo} llama por su nombre.",
			"Bar award: {G}, with {N} drinks. The barman now calls {G.him} by name."},
	},
	"dance": {
		{"{^G} bailó más que nadie: {N} min en la pista. Sus zapatos han pedido el día libre.",
			"{G} danced more than anyone: {N} min on the floor. {^G.his} shoes have asked for a day off."},
		{"Premio a la pista: {G}, {N} min bailando sin parar. Nadie sabe qué canción oía.",
			"Dance-floor award: {G}, {N} min dancing non-stop. Nobody knows which song {G.he} heard."},
	},
	"last": {
		{"{^G} fue {G.el} últim{G.o} en irse de la fiesta. Dice que solo volvía a por su chaqueta.",
			"{G} was the last one to leave the party. {^G.he} says {G.he} only came back for {G.his} jacket."},
		{"Premio a la resistencia: {G} aguantó hasta el final. Luego ya no aguantó más.",
			"Stamina award: {G} held on until the very end. Then {G.he} didn't."},
	},
}

// paperSecretTexts: the news of the secret guest found ({G} = him).
var paperSecretTexts = [][2]string{
	{"{^G} era {G.el} invitad{G.o} secret{G.o} de la noche. Nadie lo sabía... salvo quien {G.lo} encontró primero.",
		"{G} was the secret guest of the night. Nobody knew... except whoever found {G.him} first."},
	{"Misterio resuelto: {G} llevaba una estrella dorada en la cabeza y no era un adorno. Era una diana.",
		"Mystery solved: {G} wore a golden star on {G.his} head and it was no decoration. It was a target."},
	{"Se busca: {G}, invitad{G.o} secret{G.o} de la fiesta. Ya no hace falta buscar{G.lo}: {G.lo} encontraron.",
		"Wanted: {G}, the secret guest of the party. No need to look any more: somebody found {G.him}."},
}

const (
	paperNightHead  = "PREMIOS DE LA NOCHE"
	paperSecretHead = "INVITADO SECRETO"
)

// paperSpecialBriefs: the special news of the party (the secret guest found, the night's winner), already filled in
// both languages. At most one of each.
func paperSpecialBriefs(f paperFacts) []paperBrief {
	var out []paperBrief
	fill := func(t [2]string, who ptPerson, n int) (string, string) {
		v := ptVals{G: who, N: n}
		return ptExpand(t[0], "es", &v), ptExpand(t[1], "en", &v)
	}
	if f.secretGot.name != "" {
		t := paperSecretTexts[int(paperTplHash(f.seed, "secret", 31)>>1)%len(paperSecretTexts)]
		es, en := fill(t, f.secretGot, 0)
		out = append(out, paperBrief{paperSecretHead, es, en})
	}
	if len(f.night) > 0 {
		w := f.night[int(paperTplHash(f.seed, "night", 32)>>1)%len(f.night)]
		texts := paperNightTexts[w.kind]
		t := texts[int(paperTplHash(f.seed, "night:"+w.kind, 33)>>1)%len(texts)]
		es, en := fill(t, w.who, w.n)
		if !strings.ContainsAny(es+en, "{}") {
			out = append(out, paperBrief{paperNightHead, es, en})
		}
	}
	out = append(out, paperBdayBriefs(f)...)          // the birthday of the party (pe_cumple.go)
	out = append(out, paperBadBriefs(f, len(out))...) // the bad-day guest eliminated (personality.go)
	out = append(out, paperRivalBriefs(f)...)         // the dance duel of two famous rivals (rivalry.go)
	out = append(out, paperDuelBriefs(f)...)          // the deadly dance duel of two guests (duelo.go)
	if len(out) > paperSpecialMax {                   // the page keeps room for the news of the place
		out = out[:paperSpecialMax]
	}
	return out
}

// paperSpecialMax: special news on one page at most.
const paperSpecialMax = 3

func init() {
	for k, v := range map[string]string{paperNightHead: "NIGHT AWARDS", paperSecretHead: "SECRET GUEST"} {
		if _, ok := paperBriefHeads[k]; !ok {
			paperBriefHeads[k] = v
		}
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
