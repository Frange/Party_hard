package game

import "math/rand"

// ---------------------------------------------------------------------------
// More cast: films, series, cartoons and TV. Some can turn up at any party,
// the "shop only" ones have to be bought first (see allowedSlug).
// ---------------------------------------------------------------------------

var castPresets2 = []presetEntry{
	// The Fifth Element
	def("leeloo", fem(), hairc(0xf08a20, HairBob), tops(TopSwim, 0xf4f4f4, 0xf4f4f4), pantsc(0xf4f4f4), suspc(0xf08a20), shoesc(0xf4f4f4), bodyc(BodySlim), stat(1)),
	def("korben", hairc(0xe8c860, HairShort), tops(TopTank, 0xf08a20, 0xf08a20), pantsc(0xa89a70), shoesc(0x3a2a1a), bodyc(BodyBig), stat(-1)),
	// Conan, He-Man
	def("conan", hairc(0x14101a, HairLong), tops(TopBare, 0xd0a070, 0xd0a070), skinc(0xd0a070), bottomc(BotShorts, 0x6a4a2a), shoesc(0x5a3a1a), bodyc(BodyGiant), stat(-3), weaponc(HoldMachete)),
	def("he_man", hairc(0xe8d060, HairBob), tops(TopBare, 0xe8b890, 0xe8b890), skinc(0xe8b890), bottomc(BotShorts, 0x6a4a2a), shoesc(0x6a3a1a), capec(0x2a8a4a), bodyc(BodyGiant), stat(-3), weaponc(HoldMachete)),
	// Back to the Future
	def("marty_mcfly", hairc(0x5a3a22, HairShort), tops(TopLong, 0x5a7ab0, 0x5a7ab0), pantsc(0x3a5a9a), shoesc(0xf4f4f4)),
	def("doc_brown", hairc(0xf4f4f4, HairMessy), tops(TopSuit, 0xf4f4f0, 0xd8d8e0), pantsc(0x3a3a46), glass(GlassBig), bodyc(BodySlim), stat(-1)),
	// The Mask, Taz, Donkey
	def("la_mascara", skinc(0x60c040), hairc(0x14101a, HairComb), hatc(HatFedora, 0xf0d020), tops(TopSuit, 0xf0d020, 0xf0d020), pantsc(0xf0d020), accentc(0xc82a2a), shoesc(0x14141a), headc(HeadBig)),
	def("taz", skinc(0x6a4020), hairc(0x2a1a10, HairSpiky), tops(TopBare, 0x6a4020, 0x6a4020), bottomc(BotShorts, 0x6a4020), shoesc(0x6a4020), bodyc(BodyFat), headc(HeadBig), stat(3)),
	def("burro_shrek", skinc(0x9a9aa6), hairc(0x6a6a76, HairMessy), earsn(3), tops(TopLong, 0x9a9aa6, 0x9a9aa6), pantsc(0x8a8a96), shoesc(0x4a4a56), headc(HeadBig), stat(3)),
	// Michael Jackson
	def("michael_jackson", skinc(0xc8946a), hairc(0x101014, HairBob), hatc(HatFedora, 0x14141a), tops(TopSuit, 0x14141a, 0xf4f4f4), pantsc(0x14141a), shoesc(0x101012), accentc(0xf4f4f4), bodyc(BodySlim), stat(-1)), // stage outfit: socks and glove in ptf_art.go
	// Ninja Turtles
	def("tortuga_leonardo", skinc(0x5ab040), hatc(HatBeanie, 0x2a5ac8), tops(TopBare, 0x5ab040, 0x5ab040), bottomc(BotShorts, 0x5ab040), shoesc(0x5ab040), capec(0x8a5a2a), bodyc(BodyBig), weaponc(HoldMachete), stat(1)),
	def("tortuga_donatello", skinc(0x5ab040), hatc(HatBeanie, 0x7a2aa8), tops(TopBare, 0x5ab040, 0x5ab040), bottomc(BotShorts, 0x5ab040), shoesc(0x5ab040), capec(0x8a5a2a), bodyc(BodyBig), stat(1)), // his bo is drawn by genTurtle (turtles_art.go)
	def("tortuga_raphael", skinc(0x5ab040), hairs(HairBald), tops(TopBare, 0x5ab040, 0x5ab040), bottomc(BotShorts, 0x5ab040), shoesc(0x5ab040), bodyc(BodyBig), weaponc(HoldKnife), stat(1)),
	def("tortuga_michelangelo", skinc(0x5ab040), hatc(HatBeanie, 0xf08a20), tops(TopBare, 0x5ab040, 0x5ab040), bottomc(BotShorts, 0x5ab040), shoesc(0x5ab040), capec(0x8a5a2a), bodyc(BodyBig), stat(1)),
	// Ghostbusters
	def("gb_venkman", hairc(0x3a2a1a, HairComb), tops(TopLong, 0x8a8a6a, 0x8a8a6a), pantsc(0x8a8a6a), capec(0x4a4a52), shoesc(0x3a2a1a)),
	def("gb_stantz", hairc(0x5a3a22, HairShort), glass(GlassRound), tops(TopLong, 0x8a8a6a, 0x8a8a6a), pantsc(0x8a8a6a), capec(0x4a4a52), shoesc(0x3a2a1a), bodyc(BodyBig)),
	def("gb_spengler", hairc(0x2a1a10, HairBowl), glass(GlassBig), tops(TopLong, 0x8a8a6a, 0x8a8a6a), pantsc(0x8a8a6a), capec(0x4a4a52), shoesc(0x3a2a1a), bodyc(BodySlim)),
	def("gb_winston", hairs(HairShort), skinc(0x8a5a3a), hatc(HatCap, 0x8a8a6a), tops(TopLong, 0x8a8a6a, 0x8a8a6a), pantsc(0x8a8a6a), capec(0x4a4a52), shoesc(0x3a2a1a)),
	// 80s TV
	def("alf", skinc(0xb08050), hairc(0x8a6030, HairMessy), earsn(2), headc(HeadBig), tops(TopLong, 0xa87a48, 0xa87a48), pantsc(0x8a6a3a), shoesc(0x5a3a1a), stat(3)),
	def("johnny5", skinc(0xb0b4bc), hairs(HairBald), hatc(HatAntenna, 0x8a8e98), glass(GlassBig), bodyc(BodyRobot), shoesc(0x4a4e58), headc(HeadBig)),
	def("inspector_gadget", hatc(HatFedora, 0x6a7a8a), beardc(BeardStubble), tops(TopRobe, 0x7a8a9a, 0x7a8a9a), pantsc(0x4a5a6a), shoesc(0x3a3a46), bodyc(BodyBig), stat(-1), earsn(1)),
	def("capitan_planeta", skinc(0x5aa8e0), hairc(0x3aa040, HairMohawk), tops(TopTank, 0xd02828, 0xd02828), bottomc(BotTrunks, 0x5aa8e0), accentc(0xd02828), shoesc(0xd02828), bodyc(BodyBig), stat(-1)), // suit, emblem, boots: planet_art.go
	// Star Trek
	def("picard", hairs(HairBald), tops(TopUniform, 0xb82828, 0xe8c840), accentc(0x14141a), pantsc(0x14141a), shoesc(0x14141a), bodyc(BodyNormal), stat(-1)),
	// cartoons
	def("johnny_bravo", hairc(0xf0d848, HairComb), glass(GlassShades), tops(TopTank, 0x14141a, 0x14141a), pantsc(0x3a5a9a), shoesc(0x14141a), bodyc(BodyGiant), stat(-3)),
	def("pedro_picapiedra", hairc(0x14101a, HairShort), tops(TopTee, 0xf08a20, 0x14141a), patn(3), pantsc(0xf08a20), shoesc(0xc8a070), accentc(0x2a4ab8), bodyc(BodyFat), stat(-1)),
	def("wilma", fem(), hairc(0xe86a20, HairBun), tops(TopDress, 0xf4f4f0, 0xf4f4f0), shoesc(0xc8a070)),
	def("pablo_marmol", hairc(0xe8d060, HairShort), tops(TopTee, 0x6a4a2a, 0x6a4a2a), pantsc(0x6a4a2a), shoesc(0xc8a070), bodyc(BodyBig), stat(3)),
	def("betty", fem(), hairc(0x14101a, HairBob), tops(TopDress, 0x3a8aca, 0x3a8aca), shoesc(0xc8a070), stat(2)),
	def("pitufo", skinc(0x3a8ae0), hairs(HairBald), hatc(HatNone, 0xf4f4f4), tops(TopBare, 0x3a8ae0, 0x3a8ae0), pantsc(0xf4f4f4), shoesc(0xf4f4f4), headc(HeadBig), stat(4), bodyc(BodyBig)),
	def("papa_pitufo", skinc(0x3a8ae0), hatc(HatNone, 0xd02828), beardc(BeardFull), hairc(0xf4f4f4, HairBald), tops(TopBare, 0x3a8ae0, 0x3a8ae0), pantsc(0xd02828), shoesc(0xd02828), headc(HeadBig), stat(4), bodyc(BodyBig)),
	def("pitufina", fem(), skinc(0x3a8ae0), hatc(HatNone, 0xf4f4f4), hairc(0xe8d060, HairLong), tops(TopDress, 0xf4f4f4, 0xf4f4f4), shoesc(0xf4f4f4), headc(HeadBig), stat(4)),
	def("lagarto_juancho", skinc(0x6ab048), hairs(HairBald), hatc(HatCap, 0xd02828), tops(TopHawaiian, 0xf0d020, 0xd02828), bottomc(BotShorts, 0x3a5ab8), shoesc(0x14141a), headc(HeadBig), stat(2)),
	def("bob_esponja", skinc(0xf0e040), hairs(HairBald), glass(GlassBig), tops(TopTee, 0xf4f4f4, 0xf4f4f4), accentc(0xd02828), pantsc(0x8a6a2a), shoesc(0x14141a), bodyc(BodyBig), headc(HeadBig), stat(3)),
	def("beavis", skinc(0xf4c8a0), hairc(0xe89a1c, HairSpiky), tops(TopTee, 0x2a86c0, 0x2a86c0), bottomc(BotShorts, 0x2a3a5c), shoesc(0x14141a), stat(-2), bodyc(BodySlim)),   // blond quiff, blue tee (toon3.go)
	def("butthead", skinc(0xf4c8a0), hairc(0x6a3a1c, HairShort), tops(TopTee, 0x30343e, 0x30343e), bottomc(BotShorts, 0xa42424), shoesc(0x14141a), stat(-2), bodyc(BodySlim)), // brown hair, dark tee, red shorts (toon3.go)
	def("doraemon", skinc(0x2a8ad8), hairs(HairBald), glass(GlassNone), tops(TopTee, 0x2a8ad8, 0xf4f4f4), accentc(0xd02828), pantsc(0x2a8ad8), shoesc(0xf4f4f4), headc(HeadHuge), bodyc(BodyFat), stat(5)),
	def("nobita", hairc(0x14101a, HairShort), glass(GlassRound), tops(TopTee, 0xf0d020, 0xf0d020), bottomc(BotShorts, 0x3a5ab8), shoesc(0xf4f4f4), headc(HeadBig), stat(4)),
}

// shopOnly: the reward characters of the trophies only turn up once the trophy is won (they are added by trophies.go
// and powers.go). The characters of the old shop are free to appear now: killing one unlocks it (goalchars.go).
var shopOnly = map[string]bool{}

// allowedSlug: may this character appear without owning its trophy reward?
func allowedSlug(slug string) bool { return !shopOnly[slug] || ownedID("skin:"+slug) }

func init() {
	famousPresets = append(famousPresets, asFuncs(castPresets2)...)
	for k, v := range map[string]string{
		"leeloo": "Leelou", "korben": "Korben Dalas", "conan": "Coman el Bárbaro", "he_man": "He-Mann", "marty_mcfly": "Marty McFry", "doc_brown": "Dr. Emmett Braun",
		"la_mascara": "La Máskara", "taz": "El Diablo de Tazmania", "burro_shrek": "Burro", "michael_jackson": "Michael Jakson",
		"tortuga_leonardo": "Leomardo", "tortuga_donatello": "Donatelo", "tortuga_raphael": "Rafaello", "tortuga_michelangelo": "Miguel Ángelo",
		"gb_venkman": "Cazafantasmos Petter", "gb_stantz": "Cazafantasmos Rai", "gb_spengler": "Cazafantasmos Egonn", "gb_winston": "Cazafantasmos Winstone",
		"alf": "ALFO", "johnny5": "Cortocirquito", "inspector_gadget": "Inspector Gadjet", "capitan_planeta": "Capitán Planetta", "picard": "Capitán Pickard",
		"johnny_bravo": "Johnny Brabo", "pedro_picapiedra": "Pedro Picapiedras", "wilma": "Willma", "pablo_marmol": "Pablo Márbol", "betty": "Betti",
		"pitufo": "Pitubo", "papa_pitufo": "Papá Pitubo", "pitufina": "Pitubina", "lagarto_juancho": "Lagarto Juanchi", "bob_esponja": "Bob Esponjo",
		"beavis": "Beabis", "butthead": "Butt-Hed", "doraemon": "Doramon", "nobita": "Nobito",
	} {
		displayNameOverrides[k] = v
	}
	starGroups = append(starGroups,
		[]string{"tortuga_leonardo", "tortuga_donatello", "tortuga_raphael", "tortuga_michelangelo"},
		[]string{"pedro_picapiedra", "wilma", "pablo_marmol", "betty"},
		[]string{"papa_pitufo", "pitufo", "pitufo", "pitufina"},
		[]string{"beavis", "butthead"},
		[]string{"doraemon", "nobita"},
		[]string{"marty_mcfly", "doc_brown"},
		[]string{"leeloo", "korben"},
	)
}

// specialPool: characters that turn up on their own, a few in every party.
var specialPool = []string{
	"yoda", "vader", "indy", "et", "capitan_america", "terminator", "robocop", "batman", "superman", "spiderman", "hulk", "goku", "mario", "sonic", "shrek", "minion",
	"jack_sparrow", "elvis", "freddie", "homer", "bart", "bender", "fry", "cartman", "luffy", "nami", "sanji", "zoro", "chopper", "mortadelo", "filemon", "asterix", "obelix", "wally", "pantera_rosa", "espinete",
	"conan", "he_man", "marty_mcfly", "doc_brown", "la_mascara", "taz", "burro_shrek", "michael_jackson", "alf", "johnny5", "inspector_gadget", "capitan_planeta", "picard",
	"johnny_bravo", "lagarto_juancho", "bob_esponja", "doraemon", "nobita", "pitufo", "papa_pitufo", "pitufina", "pedro_picapiedra", "wilma", "beavis", "butthead", "kirk", "spock",
}

// quirkOf: characters with their own mad behaviour.
func quirkOf(slug string) string {
	if q, ok := monkeyQuirk[slug]; ok {
		return q
	}
	if q, ok := skelQuirk[slug]; ok {
		return q
	}
	switch slug {
	case "michael_jackson":
		return "mj"
	case "la_mascara":
		return "mask"
	case "taz":
		return "taz"
	case "beavis":
		return "beavis"
	case "butthead":
		return "butthead"
	case "sam_sam", "cesar", "diego":
		return "kid"
	}
	return ""
}

var quirkLines = map[string][]string{
	"mj":       {"¡Hee-hee!", "¡Chamone!", "¡Auuu!", "¡Moonwalk!"},
	"mask":     {"¡SSSMOKIN'!", "¡Fiuuu!", "¡Me gusta!", "¡Estoy de lujo!", "¡Alegría!"},
	"taz":      {"¡Grrrr!", "¡Aaarrgh!", "¡Rrrr!"},
	"beavis":   {"¡Heh heh!", "¡Soy Cornolio!", "¡Necesito papel higiénico!", "¡Fuego! ¡Fuego!", "¡Heh heh, dijo 'mojar'!"},
	"butthead": {"Huh huh... mola.", "Huh huh huh, dijo 'culo'.", "Eres idiota, Beabis.", "Esto es un rollo.", "Huh huh, qué asco."},
}

var quirkAnims = map[string][]int{
	"mj":       {AnimDance10, AnimPirouette, AnimLean, AnimDance10, AnimDance4, AnimLean},
	"mask":     {AnimDance3, AnimPirouette, AnimLaugh, AnimDance7, AnimPanic, AnimDance9, AnimLove, AnimDance5},
	"taz":      {AnimPirouette, AnimPirouette, AnimPanic},
	"beavis":   {AnimLaugh, AnimDance6, AnimLaugh},
	"butthead": {AnimLaugh, AnimTalk},
}

// quirkPose is the animation of a guest with a quirk while standing around.
func (g *Game) quirkPose(gu *Guest) (int, float64, bool) {
	list := quirkAnims[gu.quirk]
	if len(list) == 0 {
		return 0, 0, false
	}
	slot := int(g.time/2.2 + gu.off)
	a := list[slot%len(list)]
	speed := 7.0
	if a == AnimPirouette {
		speed = 10
	}
	return a, g.time*speed + gu.off, true
}

// updateQuirk: things they shout, and the Lean needs him to face sideways.
func (g *Game) updateQuirk(gu *Guest, dt float64) {
	if gu.quirk == rwQuirk {
		return // the workers of the roadworks talk through roadworks.go (own dice)
	}
	if gu.quirk == "kid" {
		g.updateKid(gu)
	}
	gu.quirkT -= dt
	if gu.quirkT <= 0 {
		gu.quirkT = 4 + g.rng.Float64()*6
		if l := quirkLines[gu.quirk]; len(l) > 0 && gu.icon == "" && !gu.moving {
			gu.icon, gu.iconT = l[g.rng.Intn(len(l))], 2.2
		}
	}
	if gu.quirk == "mj" && !gu.moving {
		if list := quirkAnims[gu.quirk]; list[int(g.time/2.2+gu.off)%len(list)] == AnimLean {
			gu.dir = DirRight
		}
	}
}

func _unusedRand(r *rand.Rand) {}
