package game

import "fmt"

// ---------------------------------------------------------------------------
// The 28 fixed campaign scenarios (three retired, campaign_retired.go). Their index is their save key; the LIST
// order (and the unlock chain: one at a time by finishing the previous one, progress.go) is campaignOrder. Everything else
// (extraLevels below, plus a second roll of every campaign kind with a
// different seed) only feeds the free "random" mode and never gates
// progress.
// ---------------------------------------------------------------------------

type campaignEntry struct {
	level func() *LevelDef // set for the 4 hand-authored levels
	kind  string           // set for generated levels (goes through genNamed)
	seed  int64
	title string
	icon  string
	// retired: the party stays in the list (its index, its won_N, its editor key and its album/medal data are kept, so no
	// save breaks) but it is not played any more: not shown in the list, skipped by the unlock chain, the counts and
	// the random mode (campaign_retired.go). v1.4.0: DISCOTECA and CINE.
	retired bool
}

var campaignLevels = []campaignEntry{
	{level: level1, icon: "house"},
	{level: level4, icon: "beach"},
	// BANCO (v1.5.0, bank.go) took the place of GLOW NEON: same index, same icon "neon", same won_N, medal and editor
	// key, so the saves keep everything (nothing to migrate)
	{kind: "bank", seed: 411, title: bankTitle, icon: "neon"},
	// BARCELONA (v1.4.0, barcelona.go) took the place of the old ranch: same index, same icon "ranch", same won_N,
	// medal and editor key, so the saves keep everything (nothing to migrate)
	{kind: "barcelona", seed: 733, title: barcelonaTitle, icon: "ranch"},
	{kind: "bullring", seed: 11, title: "PLAZA DE TOROS", icon: "bull"},
	// PARÍS (v1.4.0: it was called TORRE EIFFEL; the tower stays, the city came around it: paris.go). Same icon "eiffel".
	{kind: "paris", seed: 83, title: parisTitle, icon: "eiffel"},
	// ALCALÁ DE HENARES (v1.4.0, alcala.go): the 7th party of the list; saves of the 26-party layout are moved by
	// progress_migrate.go (CampaignRev 5)
	{kind: "alcala", seed: 577, title: alcalaTitle, icon: "alcala"},
	{kind: "yacht", seed: 149, title: "CRUCERO NOCTURNO", icon: "boat"},
	// PARQUE DE ATRACCIONES: retired in v1.7.0 (user: "eliminar el Parque de atracciones"; campaign_retired.go). It keeps
	// its index 8, its won_8, its editor key c09_funfair and its medal entry, so no save breaks; it is never shown.
	{kind: "funfair", seed: 107, title: "PARQUE DE ATRACCIONES", icon: "funfair", retired: true},
	{kind: "stadium", seed: 59, title: "ESTADIO", icon: "stadium"},
	{kind: "club", seed: 23, title: "DISCOTECA", icon: "disco", retired: true}, // retired in v1.4.0 (campaign_retired.go)
	// COMISARÍA (v1.5.0, comisaria.go) took the place of the FESTIVAL: same index, same icon "festival", same won_N,
	// medal and editor key, so the saves keep everything (nothing to migrate)
	{kind: "comisaria", seed: 95, title: comisariaTitle, icon: "festival"},
	{kind: "skatepark", seed: 211, title: "SKATE PARK", icon: "skate"},
	{kind: "graveyard", seed: 311, title: "CEMENTERIO", icon: "grave"},
	{kind: "cinema", seed: 47, title: "CINE", icon: "cinema", retired: true}, // retired in v1.4.0 (campaign_retired.go)
	// GUADALAJARA (v1.4.0, guadalajara.go): the 14th row of the list (index 15, behind the retired CINE); saves of the
	// 27-party layout are moved by progress_migrate.go (CampaignRev 6)
	{kind: "guadalajara", seed: 691, title: guadalajaraTitle, icon: "guadalajara"},
	{kind: "circuit", seed: 223, title: "CIRCUITO DE NASHCAR", icon: "circuit"},
	{kind: "ski", seed: 353, title: "ESTACIÓN DE ESQUÍ", icon: "snow"},
	{level: level2, icon: "roof"},
	{kind: "casino", seed: 397, title: vegasTitle, icon: "casino"},
	{kind: "highway", seed: 131, title: "AUTOPISTA", icon: "highway"},
	// ITALIA goes right after the highway (italy.go); saves of the 24-party layout are moved by progress_migrate.go
	{kind: "italy", seed: 509, title: "ITALIA", icon: "italy"},
	{kind: "trainstation", seed: 71, title: "ESTACIÓN DE TREN", icon: "train"},
	// OKTOBERFEZT (v1.5.x, oktoberfest.go) took the place of the FIESTA DE CUMPLEAÑOS: same index, same icon "cake"
	// (oktoIcon), same won_N, medal and editor key, so the saves keep everything (nothing to migrate)
	{kind: "oktoberfest", seed: oktoberSeed, title: oktoberTitle, icon: oktoIcon},
	{kind: "hockey", seed: 173, title: "PISTA DE HOCKEY", icon: "hockey"},
	{kind: "disco70", seed: 257, title: "DISCO SETENTERA", icon: "disco70"},
	// the BARCO PIRATA goes right before the space station (pirate.go); saves of the 25-party layout are moved by
	// progress_migrate.go (CampaignRev 3)
	{kind: "pirate", seed: 613, title: "BARCO PIRATA", icon: "pirate"},
	// the LABERINTONTO (v1.9.3, maze.go family) goes right before the space station in the INDEX list (mazeIdx = 27: the
	// station moved to 28, CampaignRev 8) but sits between the FIESTA EN LA AZOTEA and the BARCO PIRATA in the party LIST
	// (campaignOrder): never next to a party with a boss. Its definition is rebuilt with a new seed every time it is loaded.
	{level: mazeLevel, icon: mazeIcon},
	// THE THREE BONUS PARTIES OF v1.9.204 (bonus_parties.go, CampaignRev 9): WALLY (index 28), the ROYALE (29) and ALL AGAINST YOU
	// (30); the space station moved from 28 to 31. In the LIST they are spread between normal parties (campaignOrder).
	{level: func() *LevelDef { return bonusBuild[wallyIcon]() }, icon: wallyIcon},
	{level: func() *LevelDef { return bonusBuild[royaleIcon]() }, icon: royaleIcon},
	{level: func() *LevelDef { return bonusBuild[huntedIcon]() }, icon: huntedIcon},
	// RULE: the last two parties are ALWAYS the space station and then the secret island (jurassic.go, not listed here).
	{kind: "station", seed: 239, title: "ESTACIÓN ESPACIAL", icon: "station"},
}

// campaignOrder (v1.7.0, CampaignRev 7): the order of the party LIST, by icon. The index of a party in campaignLevels
// is its save key (won_N, the editor key cNN_icon, the numbered mp3 N_*, -level N) and never moves; this list only
// decides in which order the parties are shown, numbered and unlocked (campaign_retired.go campaignSlots). A party
// that is not retired and is missing here is appended at the end (before the station) so nothing gets lost.
// RULE: the space station is always the last one; the secret island comes after it (outside the list).
var campaignOrder = []string{
	"house",       //  1 FIESTA EN CASA
	"boat",        //  2 CRUCERO NOCTURNO
	"ranch",       //  3 BARCELONA (boss)
	"stadium",     //  4 ESTADIO
	"hunted",      //  5 TODOS CONTRA TI (bonus; v1.9.205, CampaignRev 10: it moved here from row 26; rows 5..25 moved one down)
	"circuit",     //  6 CIRCUITO DE NASHCAR
	"beach",       //  7 MIAMI BEACH
	"guadalajara", //  8 GUADALAJARA
	"bull",        //  9 PLAZA DE TOROS
	"neon",        // 10 BANCO
	"casino",      // 11 LAS VEGAS
	"snow",        // 12 ESTACIÓN DE ESQUÍ (boss)
	"alcala",      // 13 ALCALÁ DE HENARES
	"highway",     // 14 AUTOPISTA
	"italy",       // 15 ITALIA
	"skate",       // 16 SKATE PARK
	"hockey",      // 17 PISTA DE HOCKEY
	"eiffel",      // 18 PARÍS
	"train",       // 19 ESTACIÓN DE TREN (boss)
	"cake",        // 20 OKTOBERFEZT
	"wally",       // 21 ENCUENTRA AL DISTINTO (bonus: never next to a boss, the maze or another bonus)
	"roof",        // 22 FIESTA EN LA AZOTEA
	"maze",        // 23 LABERINTONTO (bonus)
	"pirate",      // 24 BARCO PIRATA
	"royale",      // 25 ROYALE de 300 (bonus)
	"grave",       // 26 CEMENTERIO
	"disco70",     // 27 DISCO SETENTERA
	"festival",    // 28 COMISARÍA
	"station",     // 29 ESTACIÓN ESPACIAL
}

// legacyStationKey: the editor override name of the space station in the 21-party campaign.
const legacyStationKey = "c21_station"

// campaignIdx: the position (0 based) of the campaign party with that icon, -1 if there is none.
func campaignIdx(icon string) int {
	for i, e := range campaignLevels {
		if e.icon == icon {
			return i
		}
	}
	return -1
}

// rev8Index: where party i (current layout) was in the 29-party layout (rev 8, before the three bonus parties of rev 9 were inserted
// at wallyIdx..huntedIdx); -1 for those three. Only the space station moved (28 -> 31).
func rev8Index(i int) int {
	switch {
	case isNewBonusIdx(i):
		return -1
	case i > huntedIdx:
		return i - 3
	}
	return i
}

// campaignKeyRev8: the editor key that party i had in the 29-party layout: only the space station moved (c29_station -> c32_station);
// "" for every other party.
func campaignKeyRev8(i int) string {
	if i <= huntedIdx || i >= len(campaignLevels) {
		return ""
	}
	return fmt.Sprintf("c%02d_%s", rev8Index(i)+1, campaignLevels[i].icon)
}

// rev7Index: where party i (current layout) was in the 28-party layout (rev 7, before the LABERINTONTO was inserted at
// mazeIdx); -1 for the maze itself. The older key helpers below read the index of the layout they know.
func rev7Index(i int) int {
	i = rev8Index(i)
	switch {
	case i < 0 || i == mazeIdx:
		return -1
	case i > mazeIdx:
		return i - 1
	}
	return i
}

// rev5Index: where party i (current layout) was in the 27-party layout (rev 5, before GUADALAJARA was inserted at
// guadalajaraIdx); -1 for GUADALAJARA itself.
func rev5Index(i int) int {
	switch {
	case i == guadalajaraIdx:
		return -1
	case i > guadalajaraIdx:
		return i - 1
	}
	return i
}

// rev3Index: where party i (current layout) was in the 26-party layout (rev 3/4, before ALCALÁ DE HENARES was
// inserted at alcalaIdx and GUADALAJARA at guadalajaraIdx); -1 for those two.
func rev3Index(i int) int {
	j := rev5Index(i)
	switch {
	case j < 0 || j == alcalaIdx:
		return -1
	case j > alcalaIdx:
		return j - 1
	}
	return j
}

// campaignKeyRev1: the editor key that party i had in the 24-party layout (before ITALIA was inserted at
// rev2ItalyIdx and the BARCO PIRATA at rev3PirateIdx), "" for those two, for ALCALÁ and for the parties that did not
// move.
func campaignKeyRev1(i int) string {
	i7 := rev7Index(i)
	j := rev3Index(i7)
	if i7 < 0 || j < 0 || j <= rev2ItalyIdx || j == rev3PirateIdx || i >= len(campaignLevels) {
		return ""
	}
	old := j - 1 // the parties behind ITALIA moved one place
	if j > rev3PirateIdx {
		old-- // ...and the ones behind the pirate ship one more
	}
	return fmt.Sprintf("c%02d_%s", old+1, campaignLevels[i].icon)
}

// campaignKeyRev2: the editor key that party i had in the 25-party layout (before the BARCO PIRATA was inserted at
// rev3PirateIdx), "" for the pirate ship, ALCALÁ and the parties that did not move.
func campaignKeyRev2(i int) string {
	i7 := rev7Index(i)
	j := rev3Index(i7)
	if i7 < 0 || j < 0 || j <= rev3PirateIdx || i >= len(campaignLevels) {
		return ""
	}
	return fmt.Sprintf("c%02d_%s", j, campaignLevels[i].icon)
}

// campaignKeyRev3: the editor key that party i had in the 26-party layout (before ALCALÁ DE HENARES was inserted at
// alcalaIdx), "" for ALCALÁ, GUADALAJARA and the parties before ALCALÁ (their key did not change).
func campaignKeyRev3(i int) string {
	i7 := rev7Index(i)
	j := rev5Index(i7)
	if i7 < 0 || j <= alcalaIdx || i >= len(campaignLevels) {
		return ""
	}
	return fmt.Sprintf("c%02d_%s", j, campaignLevels[i].icon)
}

// campaignKeyRev7: the editor key that party i had in the 28-party layout (before the LABERINTONTO was inserted at
// mazeIdx): only the space station moved (c28_station -> c29_station); "" for every other party.
func campaignKeyRev7(i int) string {
	if i >= len(campaignLevels) {
		return ""
	}
	j := rev8Index(i) // the index in the 29-party layout
	if j <= mazeIdx {
		return ""
	}
	return fmt.Sprintf("c%02d_%s", j, campaignLevels[i].icon)
}

// campaignKeyRev5: the editor key that party i had in the 27-party layout (before GUADALAJARA was inserted at
// guadalajaraIdx), "" for GUADALAJARA and the parties before it (their key did not change).
func campaignKeyRev5(i int) string {
	i7 := rev7Index(i)
	if i7 < 0 || i7 <= guadalajaraIdx || i >= len(campaignLevels) {
		return ""
	}
	return fmt.Sprintf("c%02d_%s", i7, campaignLevels[i].icon)
}

// campaignN: how many campaign levels built successfully. Filled in by
// builtinLevels(); the menu and the unlock logic use it to know where the
// fixed campaign block ends and the random pool begins.
var campaignN int

func resolveCampaign(e campaignEntry) *LevelDef {
	if e.level != nil {
		d := e.level()
		resolveOverlaps(d)
		addMurray(d)
		return d
	}
	d := genNamed(e.kind, e.seed, e.title)
	addMurray(d)
	return d
}

func builtinLevels() []*LevelDef {
	var out []*LevelDef
	for i, e := range campaignLevels {
		if d := resolveCampaign(e); d != nil {
			d.Icon = e.icon
			la := levelOverrides[campaignKey(i)]
			for _, k := range []string{campaignKeyRev8(i), campaignKeyRev7(i), campaignKeyRev5(i), campaignKeyRev3(i), campaignKeyRev2(i), campaignKeyRev1(i)} { // an editor
				if la == nil && k != "" { // correction saved before GUADALAJARA, ALCALÁ, the BARCO PIRATA or ITALIA keeps the old number
					la = levelOverrides[k]
				}
			}
			if la == nil && e.icon == "station" { // before the 3 new parties the station was the 21st (c21_station)
				la = levelOverrides[legacyStationKey]
			}
			if la != nil && staleOverride(la, e.icon) {
				la = nil // an editor correction of the old ranch / festival / birthday: not the layout of the party that replaced it
			}
			if la != nil {
				applyLevelOverride(d, la)
				d.edited = true // the user's correction wins: this party keeps its layout (layout.go)
				addMurray(d)    // an edited level may have moved things next to him: re-check his spot
			}
			lowerForBand(d, e.icon)  // the band across the top and the scenery under it (bandlower.go)
			addMirrorBall(d, e.icon) // the dance parties under a roof hang a mirror ball (discoball.go)
			out = append(out, d)
		}
	}
	campaignN = len(out)
	// Random-mode pool: a few venues that are not part of the campaign, plus
	// a second, differently-seeded roll of every generated campaign kind so
	// "random" does not just repeat the same 20 layouts.
	for _, e := range extraLevels {
		if d := genNamed(e.kind, e.seed, e.title); d != nil {
			out = append(out, d)
		}
	}
	for _, e := range campaignLevels {
		if e.kind == "" || e.retired { // a retired party is not played in the random mode either
			continue
		}
		if d := genNamed(e.kind, e.seed+1013, e.title); d != nil {
			lowerForBand(d, e.icon)
			addMirrorBall(d, e.icon)
			out = append(out, d)
		}
	}
	return out
}
