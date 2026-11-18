package main

import (
	"flag"
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// THE STYLE OF THE PARTY (v1.4.1): some parties change their usual genre for a close one.
//
//   - loadLevel calls partyStyleReset after building the level. With its OWN dice (pstyleDice, never g.rng) a party
//     whose icon is in partyStyleOptions gets, partyStyleChance of the time, one of its close genres; the rest of the
//     parties keep the genre of always (genreOfTitle). Nothing is saved in the progress.
//   - What changes with the style: the synthesised playlist (three songs of the new genre: the DJ still changes song
//     inside it), the dances of the floor (four existing dance animations per family of genres), the energy (speed of
//     the dance animation and share of guests that go to the floor: +-15..25 %) and a soft light of the colour of the
//     style over each dance floor. The title card already says the genre ("Música: Rock") through levelGenreLabel.
//   - What never changes: the music after the DJ dies, the bands with their own style, the menus, interludes and
//     cinematics, the events and the levels with a fixed music: PLAZA DE TOROS (bull), CEMENTERIO (grave), ESTACIÓN DE
//     TREN (train), DISCO SETENTERA (disco70), BARCO PIRATA (pirate), ESTACIÓN ESPACIAL (station), the secret island
//     (jurassic), the retired parties, the extra levels of the random mode and the levels of the user (not in the map),
//     and the STEALTH mode.
//   - A real mp3 of the user still wins (musicplan.go) when its name says the genre that is heard; a level mp3 named
//     after the usual genre gives way to the synthesised music of the new style for that party.
//   - -partystyle <genre> forces that genre in the level given (if it is one of its close ones); "off" forces none.
// ---------------------------------------------------------------------------

const partyStyleChance = 0.45 // chance per party (with options) of playing a close genre instead of the usual one

// partyStyleOptions: the close genres of each party, by Def.Icon. Parties not listed keep their music always.
var partyStyleOptions = map[string][]string{
	"house":       {"electro", "disco", "pop"},   // HOUSE PARTY (house)
	"beach":       {"pop", "house"},              // MIAMI BEACH (reggaeton)
	"neon":        {"pop", "house"},              // BANCO (jazz)
	"ranch":       {"pop", "house"},              // BARCELONA (reggaeton)
	"eiffel":      {"jazz"},                      // PARÍS (clásica)
	"alcala":      {"pop"},                       // ALCALÁ DE HENARES (pasodoble)
	"boat":        {"house", "pop", "reggaeton"}, // CRUCERO NOCTURNO (disco)
	"stadium":     {"rock", "electro"},           // ESTADIO (pop)
	"festival":    {"pop", "house"},              // COMISARÍA (disco)
	"skate":       {"rock", "hiphop"},            // SKATE PARK (punk)
	"guadalajara": {"pop"},                       // GUADALAJARA (pasodoble)
	"circuit":     {"techno", "rock"},            // CIRCUITO (electro)
	"snow":        {"house", "disco"},            // ESTACIÓN DE ESQUÍ (pop)
	"roof":        {"rap", "house", "reggaeton"}, // ROOFTOP PARTY (hip-hop)
	"casino":      {"disco", "clasica"},          // CASINO (jazz)
	"highway":     {"punk", "metal"},             // AUTOPISTA (rock)
	"italy":       {"pop", "jazz"},               // ITALIA (clásica)
	"cake":        {"rock", "pop"},               // OKTOBERFEZT (polka)
	"hockey":      {"punk", "pop"},               // PISTA DE HOCKEY (rock)
}

// partyStyleFixed: the parties whose music never changes (documented here and checked by the tests).
var partyStyleFixed = []string{"bull", "grave", "train", "disco70", "pirate", "station", "jurassic"}

// partyStyleEnergy: how lively a genre is when it replaces the usual one (never 1: the change must be felt).
var partyStyleEnergy = map[string]float64{
	"punk": 1.25, "metal": 1.25, "techno": 1.2, "electro": 1.2, "rock": 1.2, "chiptune": 1.2,
	"house": 1.15, "disco": 1.15, "pop": 1.15, "reggaeton": 1.15, "flamenco": 1.15,
	"synthwave": 0.85, "hiphop": 0.85, "rap": 0.85, "country": 0.85, "jazz": 0.8, "clasica": 0.8,
}

// partyStyleDances: the four dances of the floor for every family of genres (existing animations, chars.go).
var partyStyleDances = map[string][4]int{
	"rock":      {AnimDance3, AnimDance0, AnimDance3, AnimDance7}, // headbang, fist pump, sprinkler
	"punk":      {AnimDance3, AnimDance0, AnimDance3, AnimDance7},
	"metal":     {AnimDance3, AnimDance3, AnimDance0, AnimDance7},
	"electro":   {AnimDance0, AnimDance5, AnimDance9, AnimDance1}, // fist pump, robot, floss
	"techno":    {AnimDance0, AnimDance5, AnimDance9, AnimDance5},
	"house":     {AnimDance0, AnimDance1, AnimDance9, AnimDance2},
	"disco":     {AnimDance1, AnimDance2, AnimDance11, AnimDance10}, // disco point, twist, jazz hands, moonwalk
	"pop":       {AnimDance1, AnimDance2, AnimDance11, AnimDance9},
	"reggaeton": {AnimDance6, AnimDance2, AnimDance6, AnimDance9}, // salsa, twist
	"flamenco":  {AnimDance6, AnimDance11, AnimDance6, AnimDance2},
	"hiphop":    {AnimDance4, AnimDance9, AnimDance3, AnimDance10}, // breakdance, floss
	"rap":       {AnimDance4, AnimDance9, AnimDance10, AnimDance3},
	"jazz":      {AnimDance11, AnimDance6, AnimDance2, AnimDance1},
	"clasica":   {AnimDance11, AnimDance2, AnimDance6, AnimDance11},
	"country":   {AnimDance2, AnimDance6, AnimDance0, AnimDance11},
	"chiptune":  {AnimDance5, AnimDance8, AnimDance1, AnimDance10}, // robot, shopping cart
	"synthwave": {AnimDance5, AnimDance8, AnimDance10, AnimDance1},
}

// partyStyleColour: the colour of the soft light over the dance floor of a style.
var partyStyleColour = map[string]uint32{
	"rock": 0xff4020, "punk": 0xff2060, "metal": 0xc01818, "electro": 0x20c0ff, "techno": 0x40ff60, "house": 0xffa020,
	"disco": 0xff40c0, "pop": 0xff70d0, "reggaeton": 0xffd020, "flamenco": 0xff3030, "hiphop": 0xa060ff, "rap": 0x8080ff,
	"jazz": 0x4080ff, "clasica": 0xffe0a0, "country": 0xffb060, "chiptune": 0x60ff60, "synthwave": 0xff40ff,
}

type partyStyleState struct {
	on          bool
	title, icon string // the party it was rolled for (a level built without loadLevel never takes it)
	base, id    string // the usual genre and the one that plays
	energy      float64
}

var (
	pstyle     partyStyleState
	pstyleRng  *rand.Rand
	pstyleSeed int64 // tests: non-zero = deterministic dice
	pstyleF    = flag.String("partystyle", "", "debug: force the music style of the party in the level given (a close genre of that party, e.g. rock; off = the usual one)")
)

func pstyleDice() *rand.Rand {
	if pstyleRng == nil {
		sd := pstyleSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		pstyleRng = rand.New(rand.NewSource(sd))
	}
	return pstyleRng
}

// pstyleReseed: tests. Starts the dice again with that seed.
func pstyleReseed(seed int64) { pstyleSeed, pstyleRng = seed, nil }

// partyStyleRoll: the style of a party with these dice ("" = the usual genre). force is the -partystyle value.
func partyStyleRoll(r *rand.Rand, icon, base, force string) string {
	opts := partyStyleOptions[icon]
	if len(opts) == 0 {
		return ""
	}
	if force != "" {
		for _, id := range opts {
			if id == force && id != base {
				return id
			}
		}
		return ""
	}
	if r.Float64() >= partyStyleChance {
		return ""
	}
	id := opts[r.Intn(len(opts))]
	if id == base {
		return ""
	}
	return id
}

// partyStyleReset: loadLevel, after the level is built. Own dice; g.rng is not touched.
func (g *Game) partyStyleReset() {
	pstyle = partyStyleState{}
	g.themeMusicReset() // which of the party's three themed songs opens it today, own dice (themesongs.go)
	if g.lvl == nil || g.stealth || g.levelIdx == specialJurassic {
		return
	}
	def := g.lvl.Def
	base := genreForTitle(def.Title).id
	force := *pstyleF
	if force == "off" {
		return
	}
	id := partyStyleRoll(pstyleDice(), def.Icon, base, force)
	if force != "" && id == "" {
		fmt.Printf("partystyle: %q no es un estilo posible en %s (opciones: %v; las fiestas de música fija no cambian)\n", force, def.Title, partyStyleOptions[def.Icon])
	}
	if id == "" {
		return
	}
	if _, ok := genreTable[id]; !ok {
		return
	}
	pstyle = partyStyleState{on: true, title: def.Title, icon: def.Icon, base: base, id: id, energy: partyStyleEnergy[id]}
	if pstyle.energy == 0 {
		pstyle.energy = 1
	}
}

// partyStyleActive: the party being played has a style of its own.
func (g *Game) partyStyleActive() bool {
	return pstyle.on && g.lvl != nil && g.lvl.Def.Title == pstyle.title && g.lvl.Def.Icon == pstyle.icon
}

// partyGenre: the genre that plays in this party (the usual one or the style of today).
func (g *Game) partyGenre() genreInfo {
	if g.partyStyleActive() {
		return genreTable[pstyle.id]
	}
	return genreForTitle(g.lvl.Def.Title)
}

// partyPlaylist: the three songs of the party: its themed songs (themesongs.go), or those of the genre of today.
func (g *Game) partyPlaylist() []songSpec {
	if g.partyStyleActive() {
		return genrePlaylistOf(g.lvl.Def.Title, genreTable[pstyle.id])
	}
	if pl := g.themePartyPlaylist(); pl != nil { // the three songs of its own (themesongs.go)
		return pl
	}
	return playlistFor(g.lvl.Def.Title)
}

// partyStyleEnergyK: the energy of the floor (1 = as always).
func (g *Game) partyStyleEnergyK() float64 {
	if g.partyStyleActive() {
		return pstyle.energy
	}
	return 1
}

// partyStyleDance: the dance animation of a guest with that style number.
func (g *Game) partyStyleDance(style int) int {
	if g.partyStyleActive() {
		if set, ok := partyStyleDances[pstyle.id]; ok {
			return set[((style%4)+4)%4]
		}
	}
	return AnimDance0 + style%4
}

// partyStyleRemap: the share of guests that choose the dance floor (0.28 in pickActivity, game.go) scaled by the
// energy, taking the difference from the other activities in proportion. The identity when there is no style.
func partyStyleRemap(r, e float64) float64 {
	const share = 0.28
	if e == 1 || e <= 0 {
		return r
	}
	s := share * e
	if s >= 0.95 {
		s = 0.95
	}
	if r < s {
		return r / s * share
	}
	return share + (r-s)*(1-share)/(1-s)
}

// partyStyleLights: a soft light of the colour of the style over every dance floor, pulsing with the beat.
func (g *Game) partyStyleLights() []lightSrc {
	if !g.partyStyleActive() || len(g.lvl.Def.Dance) == 0 {
		return nil
	}
	c := rgb(partyStyleColour[pstyle.id])
	bpm := genreTable[pstyle.id].bpm
	if bpm <= 0 {
		bpm = 120
	}
	k := 0.7 + 0.3*math.Max(0, math.Cos(2*math.Pi*g.time*bpm/60))
	out := make([]lightSrc, 0, len(g.lvl.Def.Dance))
	for _, d := range g.lvl.Def.Dance {
		r := math.Min(90, math.Max(40, math.Min(d.W, d.H)*0.9))
		out = append(out, lightSrc{d.Center(), r * (0.9 + 0.1*k), color.RGBA{uint8(float64(c.R) * k / 2), uint8(float64(c.G) * k / 2), uint8(float64(c.B) * k / 2), uint8(110 * k)}, 0.45 * k})
	}
	return out
}
