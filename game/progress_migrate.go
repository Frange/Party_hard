package game

import "fmt"

// ---------------------------------------------------------------------------
// Saves from older campaign layouts. Progress.CampaignRev tells which layout a save was written with (it is stamped
// on save); every step below moves a save one layout forward, in order, and each step runs only once.
//
// Rev 0 -> 1: the 3 new parties (birthday, ice hockey, 70s disco).
//   Old campaign: 21 parties, the space station was the 21st (index 20: stats "won_20", editor key c21_station).
//   New campaign: 24 parties, the station is the 24th (index 23) and the three new ones sit at 20, 21, 22.
//
// Rev 1 -> 2: ITALIA inserted right after the AUTOPISTA (index italyIdx = 19).
//   Every party from index 19 on (train station, birthday, hockey, 70s disco, station) moves one place forward:
//   won_19..won_23 become won_20..won_24 and the unlock frontier moves with them when it was past the highway.
//
// Rev 2 -> 3: the BARCO PIRATA inserted right before the space station (index pirateIdx = 24).
//   Only the station moves (24 -> 25): won_24 becomes won_25, and whoever had the station open (frontier 25, the
//   70s disco beaten) keeps it open and gets the pirate ship open too (frontier 26). Nothing else is keyed by the
//   index of a party: the album, the trophies, the stats and the medals go by name; "jp_unlocked" (the island),
//   the scenes ("seen_*") and the counters stay as they are.
//
// Rev 3 -> 4 (v1.4.0): the DISCOTECA (index 9) and the CINE (index 13) are RETIRED (campaign_retired.go). Nothing is
//   renumbered: they keep their index, their won_N, their editor key and their album/medal data. Only the frontier
//   moves: a save whose newest open party (Unlocked-1) was one of them gets the next party open (Unlocked+1), so the
//   party it was about to play is the next one of the list. Everything else stays exactly as it was. (This step reads
//   the retired parties at their rev-3 places, 9 and 13: the rev-5 insertion below moved them to 10 and 14.)
//
// Rev 4 -> 5 (v1.4.0): ALCALÁ DE HENARES inserted at index alcalaIdx = 6 (right after the TORRE EIFFEL, the 7th row
//   of the list). Every party from index 6 on moves one place forward: won_6..won_25 become won_7..won_26, and
//   whoever had beaten the TORRE EIFFEL (frontier past it) keeps everything open and gets ALCALÁ open too (not won).
//   Medals, album, trophies and the island go by name/icon: untouched.
//
// Rev 5 -> 6 (v1.4.0): GUADALAJARA inserted at index guadalajaraIdx = 15 (right after the retired CINE, the 14th row
//   of the list, before the CIRCUITO). Every party from index 15 on moves one place forward: won_15..won_26 become
//   won_16..won_27, and whoever had the CIRCUITO open (frontier past the CEMENTERIO, the retired CINE skipped) keeps
//   everything open and gets GUADALAJARA open too (not won). The retired parties (10 and 14) do not move.
//   Medals, album, trophies and the island go by name/icon: untouched.
//
// Rev 6 -> 7 (v1.7.0): the PARQUE DE ATRACCIONES (index 8) is RETIRED and the LIST is reordered (campaign.go
//   campaignOrder). No party changes its index: won_N, the editor keys, the medals (by icon), the album, the trophies
//   and the numbered mp3 stay exactly as they were. Only the meaning of Unlocked changes: it was an index frontier
//   (every index below it open), it becomes the number of open ROWS of the new list. The open rows are as many as
//   needed so that every party that was open stays open (the row after the furthest one, rev7Order, + 1); a save that
//   had everything open keeps everything open. Some parties that come before it in the new order open too (they were
//   further along in the old one): nobody loses a party, nobody gets a win (won_N untouched).
//
// Rules (nobody loses anything, nobody gets a win they did not earn):
//   - won_N below the insertion point and the frontier below it stay exactly as they were.
//   - Whoever had already passed the party before the insertion keeps everything open that was open, and the new
//     parties open too (nothing that was playable gets locked).
//   - The new parties start as NOT won. "distinct" (the count of different parties won) is untouched.
//   - Editor corrections keep working: their keys are looked up with the old number too (campaign.go).
// ---------------------------------------------------------------------------

const (
	campaignRev      = 10 // v1.9.205: TODOS CONTRA TI moved from row 26 to row 5 (rows 5..25 one down, no index changes). rev 9 (v1.9.3): 29 parties, three retired (the LABERINTONTO inserted at mazeIdx); rev 7 = the list in the order of campaignOrder (Unlocked = open rows)
	rev6CampaignN    = 28 // rev 6: parties (two retired: 10 and 14)
	oldCampaignN     = 21 // rev 0: parties before the three new ones
	oldStationIdx    = 20 // rev 0: index of the space station
	firstNewPartyIdx = 20 // rev 1: the birthday party: where the three new parties start
	rev1StationIdx   = 23 // rev 1: index of the space station (24 parties)
	rev2ItalyIdx     = 19 // rev 2: ITALIA, right after the AUTOPISTA (index 18 then)
	rev1CampaignN    = 24
	rev3PirateIdx    = 24 // rev 3: the BARCO PIRATA, right before the space station (then)
	rev2CampaignN    = 25 // rev 2: parties before the pirate ship
	rev3CampaignN    = 26 // rev 3 and 4: parties before ALCALÁ DE HENARES
	alcalaIdx        = 6  // rev 5: ALCALÁ DE HENARES, right after the TORRE EIFFEL
	rev5CampaignN    = 27 // rev 5: parties before GUADALAJARA
	guadalajaraIdx   = 15 // rev 6: GUADALAJARA, right after the retired CINE (the 14th row of the list)
	// where those parties are NOW (the current layout)
	italyIdx  = 21
	pirateIdx = 26
)

// rev3Retired: the retired parties at their places in the rev-3 layout (the DISCOTECA and the CINE).
var rev3Retired = map[int]bool{9: true, 13: true}

// migrateProgress brings a save written with an old layout to the current one. Idempotent.
func migrateProgress(p *Progress) {
	migrateProgressTo(p, campaignRev)
	// Not a campaign layout: the POLICÍAS cards of the police types the career kills have not brought yet are cleared
	// (goalcops.go reconcileCopCards; only "cop:N" album keys, nothing else). Its own counter, CampaignRev stays.
	if p.CopRev < copRev {
		reconcileCopCards(p)
		p.CopRev = copRev
	}
}

// migrateProgressTo runs the campaign layout steps up to rev (the tests of an old step stop at its layout).
func migrateProgressTo(p *Progress, rev int) {
	if p.CampaignRev < 1 && rev >= 1 {
		migrateRev1(p)
		p.CampaignRev = 1
	}
	if p.CampaignRev < 2 && rev >= 2 {
		migrateRev2(p)
		p.CampaignRev = 2
	}
	if p.CampaignRev < 3 && rev >= 3 {
		migrateRev3(p)
		p.CampaignRev = 3
	}
	if p.CampaignRev < 4 && rev >= 4 {
		migrateRev4(p)
		p.CampaignRev = 4
	}
	if p.CampaignRev < 5 && rev >= 5 {
		migrateRev5(p)
		p.CampaignRev = 5
	}
	if p.CampaignRev < 6 && rev >= 6 {
		migrateRev6(p)
		p.CampaignRev = 6
	}
	if p.CampaignRev < 7 && rev >= 7 {
		migrateRev7(p)
		p.CampaignRev = 7
	}
	if p.CampaignRev < 8 && rev >= 8 {
		migrateRev8(p)
		p.CampaignRev = 8
	}
	if p.CampaignRev < 9 && rev >= 9 {
		migrateRev9(p)
		p.CampaignRev = 9
	}
	if p.CampaignRev < 10 && rev >= 10 {
		migrateRev10(p)
		p.CampaignRev = 10
	}
}

// copRev: the revision of the POLICÍAS cards reconciliation (Progress.CopRev).
const copRev = 1

// migrateRev1: 21 parties -> 24 (the three new ones before the station).
func migrateRev1(p *Progress) {
	if p.Unlocked >= oldCampaignN { // the station was open: it stays open, and so do the new three
		p.Unlocked = rev1StationIdx + 1
	}
	if p.Stats != nil {
		moveStat(p.Stats, fmt.Sprintf("won_%d", oldStationIdx), fmt.Sprintf("won_%d", rev1StationIdx))
	}
}

// migrateRev2: 24 parties -> 25 (ITALIA inserted at italyIdx).
func migrateRev2(p *Progress) {
	if p.Unlocked > rev2ItalyIdx { // the highway had been beaten: the frontier moves with its party and ITALIA is open
		p.Unlocked = minI(p.Unlocked+1, rev1CampaignN+1)
	}
	if p.Stats != nil {
		for i := rev1CampaignN - 1; i >= rev2ItalyIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+1))
		}
	}
}

// migrateRev3: 25 parties -> 26 (the BARCO PIRATA inserted at pirateIdx, before the station).
func migrateRev3(p *Progress) {
	if p.Unlocked > rev3PirateIdx { // the station was open: it stays open, and the pirate ship opens too (not won)
		p.Unlocked = minI(p.Unlocked+1, rev2CampaignN+1)
	}
	if p.Stats != nil {
		for i := rev2CampaignN - 1; i >= rev3PirateIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+1))
		}
	}
}

// migrateRev4: the DISCOTECA and the CINE retired (v1.4.0): a frontier sitting on one of them moves to the next party.
// It reads the rev-3 layout (rev3Retired), not campaignLevels: rev 5 moved the retired parties one place.
func migrateRev4(p *Progress) {
	for !campaignCustom && p.Unlocked >= 1 && p.Unlocked < rev3CampaignN && rev3Retired[p.Unlocked-1] {
		p.Unlocked++
	}
}

// migrateRev5: 26 parties -> 27 (ALCALÁ DE HENARES inserted at alcalaIdx, right after the TORRE EIFFEL).
func migrateRev5(p *Progress) {
	if p.Unlocked > alcalaIdx { // the TORRE EIFFEL had been beaten: the frontier moves with its party, ALCALÁ opens
		p.Unlocked = minI(p.Unlocked+1, rev3CampaignN+1)
	}
	if p.Stats != nil {
		for i := rev3CampaignN - 1; i >= alcalaIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+1))
		}
	}
}

// rev5Retired: the retired parties at their places in the rev-5 layout (the DISCOTECA and the CINE; GUADALAJARA is
// inserted behind both, so they keep these places).
var rev5Retired = map[int]bool{10: true, 14: true}

// migrateRev6: 27 parties -> 28 (GUADALAJARA inserted at guadalajaraIdx, right after the retired CINE).
func migrateRev6(p *Progress) {
	// the CIRCUITO (rev-5 index 15) was open: the frontier moves with its party and GUADALAJARA opens. A frontier that
	// sat on the retired CINE (Unlocked 15) meant the CIRCUITO was open too (campaignFrontier skips the retired one).
	if p.Unlocked > guadalajaraIdx || !campaignCustom && p.Unlocked == guadalajaraIdx && rev5Retired[guadalajaraIdx-1] {
		p.Unlocked = minI(maxI(p.Unlocked, guadalajaraIdx+1)+1, rev5CampaignN+1)
	}
	if p.Stats != nil {
		for i := rev5CampaignN - 1; i >= guadalajaraIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+1))
		}
	}
}

// rev6Icons: the icon of every party of the rev-6 layout, by index (the DISCOTECA 10 and the CINE 14 retired).
var rev6Icons = []string{"house", "beach", "neon", "ranch", "bull", "eiffel", "alcala", "boat", "funfair", "stadium",
	"disco", "festival", "skate", "grave", "cinema", "guadalajara", "circuit", "snow", "roof", "casino", "highway",
	"italy", "train", "cake", "hockey", "disco70", "pirate", "station"}

// rev7Order: the list of the rev-7 layout (v1.7.0), by icon (campaignOrder as it was written for rev 7; a later
// reorder adds its own step instead of changing this one).
var rev7Order = []string{"house", "boat", "ranch", "stadium", "circuit", "beach", "guadalajara", "bull", "neon",
	"casino", "snow", "alcala", "highway", "italy", "skate", "hockey", "eiffel", "train", "cake", "roof", "pirate",
	"grave", "disco70", "festival", "station"}

// migrateRev7: the index frontier of rev 6 becomes the open rows of the rev-7 list (see the header).
func migrateRev7(p *Progress) {
	if campaignCustom { // a custom campaign keeps its own order: an index frontier is a row count already
		return
	}
	row := map[string]int{}
	for s, ic := range rev7Order {
		row[ic] = s
	}
	u := clampI(p.Unlocked, 1, rev6CampaignN)
	open := 1 // the first row (FIESTA EN CASA) is always open
	for i := 0; i < u; i++ {
		if s, ok := row[rev6Icons[i]]; ok { // the retired ones (DISCOTECA, CINE, PARQUE DE ATRACCIONES) have no row
			open = maxI(open, s+1)
		}
	}
	p.Unlocked = open
}

// Rev 7 -> 8 (v1.9.3): the LABERINTONTO is inserted at mazeIdx (27), right before the space station, and in the LIST between
// the FIESTA EN LA AZOTEA and the BARCO PIRATA (campaignOrder). Only the station changes its index (27 -> 28): its won_27 moves to
// won_28; every other won_N, medal (by icon), album card and trophy stays. The open rows: whoever had passed the FIESTA EN LA AZOTEA
// (the BARCO PIRATA or later was open) keeps everything that was open and the maze opens too (not won); whoever had not
// keeps exactly what was open (the maze is the next one after the AZOTEA). Nobody loses a party, nobody gets a win.
const (
	rev7CampaignN = 28 // rev 7: parties (the station is the last, index 27)
	rev8MazeRow   = 20 // the row (0 based) of the LABERINTONTO in the list
	rev8Rows      = 26 // rows of the list now (25 + the maze)
)

// migrateRev8: 28 parties -> 29 (the LABERINTONTO inserted at mazeIdx).
func migrateRev8(p *Progress) {
	if !campaignCustom && p.Unlocked > rev8MazeRow {
		p.Unlocked = minI(p.Unlocked+1, rev8Rows)
	}
	if p.Stats != nil {
		for i := rev7CampaignN - 1; i >= mazeIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+1))
		}
	}
}

// moveStat renames a stat (a zero or a missing value just disappears from the old name).
func moveStat(st map[string]int, from, to string) {
	v, ok := st[from]
	if !ok {
		return
	}
	delete(st, from)
	if v > 0 {
		st[to] = v
	}
}

// Rev 9 -> 10 (v1.9.205): TODOS CONTRA TI moves from row 26 of the list to row 5, and the rows 5..25 move one place down (the
// rows from 27 on do not change). NO party changes its index, so won_N, the editor keys, the medals (by icon), the album and the
// trophies stay exactly as they were; only Unlocked (open ROWS) changes. A row that was open stays open (the party that was at
// old row o is at the new row rev10NewRow(o)) and the new row 5 opens when the row before it (row 4) is open, which is the
// case whenever the old save had 5 or more rows open ("they find it open when they reach the row before"): a save with fewer than
// 5 rows open keeps them and meets TODOS CONTRA TI as soon as it beats the 4th row. Nobody loses a party, nobody gets a win.
const (
	rev10HuntedRow = 4  // the row (0 based) of TODOS CONTRA TI now
	rev10OldHunted = 25 // ...and before (0 based)
)

// rev10NewRow: where the party that was at old row o is now.
func rev10NewRow(o int) int {
	switch {
	case o == rev10OldHunted:
		return rev10HuntedRow
	case o >= rev10HuntedRow && o < rev10OldHunted:
		return o + 1
	}
	return o
}

func migrateRev10(p *Progress) {
	if campaignCustom || p.Unlocked < 1 {
		return
	}
	open := p.Unlocked
	if open > rev10HuntedRow { // the old row 5 (circuit) or any later one was open: the hunt (row 5) is open too
		if open > rev10OldHunted { // everything up to the old hunt was open: the same rows stay open
			open = p.Unlocked
		} else {
			open = p.Unlocked + 1
		}
	}
	p.Unlocked = minI(open, rev9Rows)
}

// bonusWon: the campaign party with that icon ("hunted", "wally", "royale", ...) has been won at least once (won_N of its index).
func (g *Game) bonusWon(icon string) bool {
	i := campaignIdx(icon)
	return i >= 0 && g.progress.Stats[fmt.Sprintf("won_%d", i)] > 0
}

// huntedWon: TODOS CONTRA TI has been won at least once (the key that unlocks the ambient blood, to be done by another agent).
func (g *Game) huntedWon() bool { return g.bonusWon(huntedIcon) }
