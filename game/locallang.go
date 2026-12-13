package game

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ---------------------------------------------------------------------------
// IDIOMA LOCAL (v1.7.0): in the parties set in a real country, some of the guests are locals and speak the
// language of the place, whatever the language of the game: PARÍS in French, ITALIA in Italian, OKTOBERFEZT in German,
// the Spanish places (BARCELONA, PLAZA DE TOROS, ALCALÁ, GUADALAJARA) in Spanish and MIAMI BEACH / LAS VEGAS in
// English. When the game is already in that language nothing changes. About localShare of the guests are locals
// (famous ones too: decided once per guest with dice of their own, g.rng untouched); a local always chats in his language and shouts
// in it when something bad happens (reactions.go). The local lines are never translated: the bubble draws them raw
// (localRaw, bubbles.go / draw.go). Max 48 characters per line; no real names.
// ---------------------------------------------------------------------------

const localShare = 0.6

// localLangByIcon: the language of the place of each party (by Def.Icon); parties not listed have none.
var localLangByIcon = map[string]string{
	"eiffel":      "fr", // PARÍS
	"italy":       "it", // ITALIA
	oktoIcon:      "de", // OKTOBERFEZT
	"ranch":       "es", // BARCELONA
	"bull":        "es", // PLAZA DE TOROS
	"alcala":      "es", // ALCALÁ DE HENARES
	"guadalajara": "es", // GUADALAJARA
	"beach":       "en", // MIAMI BEACH
	"casino":      "en", // LAS VEGAS
}

// localChatter: what a local says while standing around, per language (at least 20 each).
var localChatter = map[string][]string{
	"fr": {
		"Oh là là, quelle soirée magnifique !",
		"Ce DJ est un génie, ou un boulanger",
		"Encore un croissant et je danse",
		"Le vin est bon, la musique un peu moins",
		"Je suis en grève de danse, désolé",
		"Où est mon béret ? Ah, sur ma tête",
		"C'est très chic, mais un peu bruyant",
		"Une baguette ? UNE baguette, monsieur !",
		"Ici, même les pigeons ont du style",
		"Le fromage pue, mais il est divin",
		"Je ne regrette rien... sauf ce punch",
		"Attention, le mime me regarde encore",
		"Je danse comme un escargot amoureux",
		"Pardon, c'est mon pied ou le vôtre ?",
		"On mange à quelle heure ? J'ai faim",
		"Ce champagne pétille comme moi",
		"Bof. J'ai vu mieux. Hier. Ici.",
		"Le métro était plus calme que ça",
		"Vive la fête ! Et vive le fromage !",
		"Mon chat danse mieux que ce monsieur",
		"Un petit verre et on refait le monde",
		"La tour brille pour moi ce soir",
	},
	"it": {
		"Che festa, ragazzi! Che festa!",
		"Questa pasta è al dente, come me",
		"Mia nonna balla meglio di te",
		"Un altro spritz e canto l'opera",
		"Che bella serata, che brutto DJ",
		"Ma dove sono finiti i grissini?",
		"La pizza con l'ananas? Vergogna!",
		"Parlo con le mani: attento al naso",
		"Il gelato si scioglie, io no",
		"Mi sento un gladiatore stasera",
		"Andiamo a ballare, amore mio!",
		"Qui fa più caldo che al Colosseo",
		"Un caffè e torno a ballare",
		"Basta! Domani dieta. Forse.",
		"Il mio motorino è parcheggiato male",
		"Che casino! Però mi piace",
		"Ho perso la forchetta e la dignità",
		"Tutto bene? Tutto benissimo!",
		"Ballo come un tenore stonato",
		"Chi ha mangiato la mia lasagna?",
		"Dolce vita, ma con molto rumore",
		"Mio cugino conosce il DJ. Dice lui",
	},
	"de": {
		"Prost! Noch eine Maß, bitte!",
		"Das Bier ist kalt, mein Herz ist warm",
		"Meine Lederhose kneift ein bisschen",
		"Wo ist die Brezel? Ich hatte Hunger",
		"Ein Prosit der Gemütlichkeit!",
		"Polka bis zum Morgengrauen!",
		"Die Musik ist laut. Sehr gut so",
		"Ich tanze nicht, ich schunkle",
		"Noch ein Würstchen, dann gehe ich",
		"Ordnung muss sein, auch beim Feiern",
		"Wer hat meinen Krug versteckt?",
		"Ich bin nicht betrunken, nur fröhlich",
		"Oma tanzt besser als der DJ",
		"Hier ist es gemütlich, aber eng",
		"Sauerkraut macht stark, sagt Papa",
		"Zum Wohl! Und noch mal zum Wohl!",
		"Das Zelt dreht sich... oder ich?",
		"Morgen arbeite ich. Vielleicht.",
		"Kein Bier vor vier? Es ist halb vier",
		"Jodeln ist hier erlaubt, oder?",
		"So ein Fest gibt es nur einmal im Jahr",
		"Mein Hut hat drei Ecken. Nein, zwei",
	},
	"es": {
		"¡Hostia, qué fiestón tenemos aquí!",
		"Yo de aquí no me muevo ni con grúa",
		"Ponme otra caña, que se me seca el alma",
		"¿Alguien ha visto mi abanico?",
		"Mañana madrugo. Es mentira, claro",
		"Esto está más animado que una boda",
		"¡Qué arte tiene el pinchadiscos!",
		"Mi abuela baila mejor que tú, chaval",
		"¿Pedimos unas bravas o qué?",
		"¡Vaya tela con la musiquita!",
		"Aquí se viene a gozar, no a mirar",
		"Me he dejado el bocata en el autobús",
		"¿La última y nos vamos? Ya, claro...",
		"Esta noche no duerme ni el sereno",
		"Qué calor, por favor, qué calor",
		"Con dos cañas más me marco una sevillana",
		"¡Venga, que esto no se acaba nunca!",
		"Esto está a reventar, chiquillo",
		"Me duelen los pies, pero aquí sigo",
		"¡Que viva la fiesta y quien la paga!",
		"Ni la siesta me ha preparado para esto",
		"Mejor que la verbena de mi pueblo",
	},
	"en": {
		"Dude, this party is totally lit!",
		"My sunscreen is now mostly tequila",
		"I came for one drink. That was Tuesday",
		"Is the DJ okay? He looks so sweaty",
		"Bro, has anyone seen my flip-flops?",
		"Best. Party. Ever. Again.",
		"I'm not dancing, I'm stretching",
		"Who ordered the giant flamingo?",
		"My wallet is crying, but I'm not",
		"Let's go all in! ...on nachos",
		"This beat slaps, no cap",
		"I'm gonna need a bigger cocktail",
		"Somebody call my mom, I'm famous now",
		"What happens here stays here. Shhh",
		"I lost my hat, my keys and my dignity",
		"OMG, they're playing my song!",
		"Is it hot in here or is it just me?",
		"Selfie time! Everybody say cheese!",
		"I feel lucky tonight. Very lucky",
		"Party now, sleep next month",
		"Yo, who spilled punch on my shoes?",
		"Y'all, this is my fourth brunch today",
	},
}

// localShouts: what a local shouts when something bad happens (a body, a blast, the police...), per language.
var localShouts = map[string][]string{
	"fr": {"Mon Dieu !", "Oh là là, quelle horreur !", "Au secours !", "Sacrebleu !", "Quoi ?! Non, non, non !", "C'est pas possible !"},
	"it": {"Santo cielo!", "Aiuto! Aiuto!", "Ma che succede?!", "Oddio, no!", "Porca miseria!", "Che paura, ragazzi!"},
	"de": {"Ach du lieber Himmel!", "Hilfe! Hilfe!", "Was ist denn hier los?!", "Um Gottes willen!", "Oh nein, nein!", "Donnerwetter!"},
	"es": {"¡Ay, mi madre, qué susto!", "¡Hala! ¿Qué ha pasado?", "¡Pero bueno, qué barbaridad!", "¡Ay, que me da algo!", "¡Virgen santa, socorro!", "¡Que alguien llame a una ambulancia!"},
	"en": {"Oh my God! Oh my God!", "What the heck?!", "Help! Somebody, help!", "No way, dude! No way!", "Holy moly!", "Somebody call 911!"},
}

// localRaw: every local line, drawn as it is (never through tr).
var localRaw = map[string]bool{}

func init() {
	for _, m := range []map[string][]string{localChatter, localShouts} {
		for _, ls := range m {
			for _, l := range ls {
				localRaw[l] = true
			}
		}
	}
}

var (
	localRng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	localOf    = map[*Guest]bool{} // who is a local in this party (decided the first time he talks)
	localOfLvl *Level
)

// localLang: the language the locals of this party speak, "" when there are none or the game is in that language.
func (g *Game) localLang() string {
	if g.lvl == nil || g.lvl.Def == nil {
		return ""
	}
	l := localLangByIcon[g.lvl.Def.Icon]
	if l == "" || l == gameLang {
		return ""
	}
	return l
}

// isLocal: a guest of a party with locals is one with probability localShare (once per guest and party); the ones with
// a quirk of their own (the moonwalker, the masked one, the cartoon pairs...) keep their act.
func (g *Game) isLocal(gu *Guest) bool {
	if gu == nil || gu.quirk != "" || g.localLang() == "" {
		return false
	}
	if localOfLvl != g.lvl {
		localOf, localOfLvl = map[*Guest]bool{}, g.lvl
	}
	v, ok := localOf[gu]
	if !ok {
		v = localRng.Float64() < localShare
		localOf[gu] = v
	}
	return v
}

// localTalk: the chatter of a local in his language ("" for anybody else: the normal chatter stays).
func (g *Game) localTalk(gu *Guest) string {
	if !g.isLocal(gu) {
		return ""
	}
	l := g.localLang()
	if s := g.freshPhrase("local/"+l, localChatter[l], localRng.Intn); s != "" {
		return s
	}
	return localChatter[l][localRng.Intn(len(localChatter[l]))] // all said lately: a local still never switches language
}

// localShout: what a local shouts about a bad thing ("" for anybody else).
func (g *Game) localShout(gu *Guest, k rxKind) string {
	switch k {
	case rxFamous, rxConga, rxPogo, rxWedding, rxDanceCrew: // good news: the normal lines
		return ""
	}
	if !g.isLocal(gu) {
		return ""
	}
	l := g.localLang()
	return g.freshPhrase("localshout/"+l, localShouts[l], localRng.Intn)
}

// textWRaw / drawTextRaw: textW and drawText without the translation (the local lines).
func (g *Game) textWRaw(s string, scale float64) float64 {
	w, _ := text.Measure(s, g.face, 0)
	return w * pxScale(scale)
}

func (g *Game) drawTextRaw(dst *ebiten.Image, s string, x, y float64, c color.RGBA, scale float64) {
	scale = pxScale(scale)
	x, y = math.Round(x), math.Round(y)
	g.recText(dst, "drawText", s, x, y, scale)
	if g.hiCapture(dst, s, x, y, c, scale) {
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x+pxOff(scale), y+pxOff(scale))
	op.ColorScale.ScaleWithColor(color.RGBA{0, 0, 0, 255})
	text.Draw(dst, s, g.face, op)
	op = &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, g.face, op)
}
