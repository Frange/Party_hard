package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MEDALS (idea 210; ONE medal per level since v1.5.0). Every campaign party has ONE medal: it is won by WINNING the
// party AND meeting the OBJECTIVE of that level in the same party (levelobjectives.go). Until v1.4.1 there were
// bronze / silver / gold by points; the testers found gold too easy, so the points no longer give medals (they stay in
// the newspaper and the shop).
//
// Which parties: the campaign list (campaign.go) - the parties that exist at that moment. NOT the secret island /
// Jurassic park (just for fun), NOT the random mode, NOT the RETO DE HOY, NOT the stealth mode, NOT a test party from
// the editor (partyMedalOn). TWO PLAYERS: the counters of the objective add both players; a "never" one fails if
// either player breaks it.
//
// Save: Progress.Medals, by the party's ICON (stable when a party is inserted). The single medal is stored as
// medalGold (3), so an older game reading the save sees gold. MedalRev 2 (medalLegacyInit): any medal of an older
// save (1 bronze, 2 silver, 3 gold) became the new medal (3), once. The trophy "Bañado en oro" (medalTrophy) wants the
// medal in every party of the list at that moment (the retired ones never count).
//
// API kept from the three medals (v1.5.0 contracts): medalNone / medalGold are "not won" / "won"; medalBronze and
// medalSilver remain as constants only (old saves); medalOf() returns medalGold for ANY stored medal; goldCount,
// medalAllGold, medalSync, medalLevels, partyMedalOn keep their names. Gone: medalThresholds, medalFor,
// medalReasonableMax, medalLine, medalLive and medalToastLines (no points, no live points toast: the objective toasts
// live in levelobjectives.go).
// ---------------------------------------------------------------------------

const (
	medalNone = iota
	medalBronze
	medalSilver
	medalGold // the single medal of a level
)

const (
	medalTrophy = "t_goldall"  // the medal in every campaign party (the island does not count)
	medalStat   = "goldmedals" // how many medals right now (shown as x/N in OBJETIVOS)
	medalRevNow = 2            // MedalRev of a save that has been through the single medal (medalLegacyInit)
)

// medalLevels: the icons of the parties that give a medal (the campaign list as it is now; never the island, never a
// retired party: its medal stays in the save but it no longer counts, campaign_retired.go).
func medalLevels() []string {
	var out []string
	for _, e := range campaignLevels { // (by index; the list order is campaignOrder, campaign_retired.go)
		if e.icon != "" && e.icon != "jurassic" && !e.retired {
			out = append(out, e.icon)
		}
	}
	return out
}

func medalLevel(icon string) bool {
	for _, k := range medalLevels() {
		if k == icon {
			return true
		}
	}
	return false
}

// medalGoalFor: the kill target of a party for ONE player (the party list): the normal cap or the guest maximum of
// the settings + 5, plus the big-crowd extra of that party (cap.go goalMax / crowdBonusFor).
func (g *Game) medalGoalFor(def *LevelDef) int {
	if def == nil {
		return goalCap
	}
	return minI(maxI(goalCap, g.guestMax()+5)+clampI(bigCrowd[def.Icon], 0, crowdMax), totalCapOne) // the hard ceiling (cap.go totalCap)
}

// partyMedalOn: the party being played gives a medal.
func (g *Game) partyMedalOn() bool {
	return g.lvl != nil && g.lvl.Def != nil && g.levelIdx >= 0 && g.levelIdx < campaignN && g.dc == nil && !g.challenge &&
		!g.stealth && !g.fromEditor && medalLevel(g.lvl.Def.Icon)
}

// medalOf: medalGold when the medal of that party is won (any value an older save kept counts), medalNone otherwise.
func (g *Game) medalOf(icon string) int {
	if g.progress.Medals[icon] > 0 {
		return medalGold
	}
	return medalNone
}

// goldCount: medals among the parties of the list now.
func (g *Game) goldCount() int {
	n := 0
	for _, k := range medalLevels() { // = the icons of the rows of the party selector (TestStatsMatchSelectorRows)
		if g.medalOf(k) == medalGold {
			n++
		}
	}
	return n
}

// awardMedal: the party was won (completeLevel, after finishScore). The medal = the party won + its objective met
// (levelobjectives.go objMet). Once per party (a second call changes nothing); saved by bankPoints.
func (g *Game) awardMedal() {
	r := &g.run
	if r.medalSet {
		return
	}
	r.medalSet = true
	r.medal, r.medalNew, r.medalOn, r.objMet = medalNone, false, false, false
	if !g.partyMedalOn() {
		return
	}
	r.medalOn = true
	if !g.objMet() {
		g.objTry()
		return
	}
	r.objMet = true
	r.medal = medalGold
	icon := g.lvl.Def.Icon
	if g.medalOf(icon) == medalNone {
		if g.progress.Medals == nil {
			g.progress.Medals = map[string]int{}
		}
		g.progress.Medals[icon] = medalGold
		r.medalNew = true
		g.medalSync()
	}
}

// medalSfx adds the chime of the medal toast the first time it is needed (a medal is not a trophy: its own sound).
func (g *Game) medalSfx() {
	if g.snd == nil || g.snd.sfx == nil || g.snd.sfx["medal"] != nil {
		return
	}
	g.snd.sfx["medal"] = mix(tone(1320, 0.08, 0.35, 10, 1), shift(tone(1760, 0.16, 0.35, 8, 1), 0.08))
}

// medalToastDemo: the debug flag -medaltoast N (1 the objective met, 2 the objective failed; levelobjectives.go).
var medalToastDemo int

// medalSync: the x/N of the trophy follows the list of parties and the golds of the save.
func (g *Game) medalSync() {
	for i := range trophyList {
		if trophyList[i].id == medalTrophy {
			trophyList[i].need = len(medalLevels())
		}
	}
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	n := g.goldCount()
	g.statMax("goldmedals", n)           // = medalStat (TestTrophyStatsAreWritten looks for the writer)
	if g.progress.Stats[medalStat] > n { // a party inserted later (no gold yet) lowers it
		g.progress.Stats[medalStat] = n
	}
	g.trophyDirty = true
}

// medalAllGold: the medal in every party of the list (the trophy).
func (g *Game) medalAllGold() bool {
	n := len(medalLevels())
	return n > 0 && g.goldCount() >= n
}

// ---- the menu tier that never goes down (menutier.go) --------------------------------------------------------------
//
// The new trophy raises the total by one, so whoever had every trophy / COMPLETADO 100 % in v1.0.0 would lose the
// silver / gold menu until winning gold everywhere. Progress.MenuTier keeps the best tier ever reached; a save from
// before the medals (MedalRev 0) gets it computed once as v1.0.0 would (without the new trophy). Nothing achieved is
// taken away; the new trophy still shows as missing in OBJETIVOS and under the 100 % ("Nuevo: 1 trofeo").

// medalLegacyInit runs once the game is loaded (newGame).
// MedalRev 1 -> 2 (v1.5.0, ONE medal per level): any medal of the save (bronze, silver or gold) becomes the new medal
// (medalGold), once; the keys never change.
func (g *Game) medalLegacyInit() {
	if g.progress.MedalRev == 0 {
		g.progress.MenuTier = maxI(g.progress.MenuTier, g.v100MenuTier())
		g.progress.MedalRev = 1
	}
	if g.progress.MedalRev < medalRevNow {
		migrateMedalsV2(&g.progress)
	}
	g.medalSync()
}

// migrateMedalsV2: bronze / silver / gold -> the single medal; the save is marked MedalRev 2. Idempotent.
func migrateMedalsV2(p *Progress) {
	for k, v := range p.Medals {
		if v > 0 {
			p.Medals[k] = medalGold
		} else {
			delete(p.Medals, k)
		}
	}
	if p.MedalRev < medalRevNow {
		p.MedalRev = medalRevNow
	}
}

// v100MenuTier: the menu tier v1.0.0 gave this (already migrated) save, with the rules of v1.0.0: 25 parties (every
// campaign party but the BARCO PIRATA, new in v1.1.0, and ALCALÁ DE HENARES and GUADALAJARA, new in v1.4.0) and 70 trophies (every one but medalTrophy).
// The album and the shop are the same as in v1.0.0. Whatever the new party and the new trophy add counts only from
// now on (under the kept 100 % it shows as "Nuevo:", completion.go).
func (g *Game) v100MenuTier() int {
	won, all := 0, 0
	for i := 0; i < campaignN; i++ {
		if i == pirateIdx || i == alcalaIdx || i == guadalajaraIdx || isBonusIdx(i) { // ALCALÁ DE HENARES and GUADALAJARA are new in v1.4.0 too
			continue
		}
		all++
		if g.progress.Stats[fmt.Sprintf("won_%d", i)] > 0 {
			won++
		}
	}
	finished := all > 0 && won >= all
	allOld := g.progress.Trophies[legendTrophy] && g.othersDoneExcept(medalTrophy)
	parts := g.complParts()
	for i := range parts {
		switch parts[i].one {
		case "1 fiesta":
			parts[i].got, parts[i].all = won, all
		case "1 trofeo":
			parts[i].all = maxI(0, parts[i].all-1)
			if g.progress.Trophies[medalTrophy] {
				parts[i].got--
			}
		}
	}
	shopAll := false
	for _, p := range parts {
		if p.one == "1 de tienda" {
			shopAll = p.all > 0 && p.got >= p.all
		}
	}
	return menuTierOf(finished, allOld || shopAll, complPercent(parts) >= 100)
}

// othersDoneExcept: othersDone (powers.go) without one trophy.
func (g *Game) othersDoneExcept(skip string) bool {
	for _, t := range trophyList {
		if t.id != legendTrophy && t.id != skip && !secretTrophy[t.id] && !t.optional() && !g.progress.Trophies[t.id] {
			return false
		}
	}
	return true
}

// medalDemo: the debug flag -medaldemo (progress frozen by the caller): every party open, every other one with its medal.
func (g *Game) medalDemo() {
	g.progress = cloneProgress(g.progress)
	g.progress.Unlocked = maxI(g.progress.Unlocked, campaignN)
	g.progress.Medals = map[string]int{}
	for i, k := range medalLevels() {
		if i%2 == 0 {
			g.progress.Medals[k] = medalGold
		}
	}
	g.medalSync()
}

// ---- texts and drawing -----------------------------------------------------------------------------------------

func medalName(m int) string {
	switch m {
	case medalGold:
		return "ORO"
	case medalSilver:
		return "PLATA"
	case medalBronze:
		return "BRONCE"
	}
	return ""
}

// medalHintLine: the objective line of the hint plate at the start of a medal party ("" otherwise).
func (g *Game) medalHintLine() string {
	if !g.partyMedalOn() || g.obj == nil {
		return ""
	}
	return objGoalLine(g.lvl.Def.Icon)
}

// medal colours: rim, face, light
func medalCols(m int) (rim, face, hi color.RGBA) {
	if m == medalNone { // the medal not won yet: a dim grey one (party list, failed toast)
		return rgb(0x2e3440), rgb(0x4a5260), rgb(0x5e6676)
	}
	return rgb(0x8a5a10), rgb(0xf0c030), rgb(0xfff0a0) // any medal is THE medal (gold)
}

const medalIconW, medalIconH = 10.0, 14.0

// levelLineCX: the centre of the points line of the party list, moved in so it keeps 16 px from the panel (230-930).
func levelLineCX(cx, w float64) float64 {
	return float64(int(clampF(cx, 230+16+w/2+1, 930-16-w/2-1)))
}

// levelMedalX: the medal of a row of the party list sits 8 px right of its centred name (label width w).
func levelMedalX(cx, w float64) float64 { return float64(int(cx + w/2 + 8)) }

// levelWonMarkX: the little "won" check of a row of the party list sits 6 px right of where its medal ends (the island
// has no medal: its check takes the medal's place). v1.8.0: "won" and "gold medal" are different things.
func levelWonMarkX(cx, w float64, medal bool) float64 {
	x := levelMedalX(cx, w)
	if medal {
		x += medalIconW + 6
	}
	return x
}

const wonMarkW, wonMarkH = 7.0, 6.0

// drawWonMark: a small green pixel check (7 x 6), top left at x, y; a dark edge keeps it readable on any colour.
func drawWonMark(dst *ebiten.Image, x, y float64) {
	x, y = float64(int(x)), float64(int(y))
	pts := [][2]float64{{0, 3}, {1, 4}, {2, 5}, {3, 4}, {4, 3}, {5, 2}, {6, 1}, {6, 0}} // the stroke
	for _, p := range pts {
		fillRect(dst, x+p[0]-1, y+p[1], 3, 1, rgba(0x06140c, 200)) // shadow row, one pixel either side
	}
	for _, p := range pts {
		fillRect(dst, x+p[0], y+p[1], 1, 1, rgb(0x5cd88a))
	}
}

// levelWon: has the party at campaign index i been won (stat won_N)? The secret island is the 'island' row of the list
// (won_island, or its ending already seen in older saves).
func (g *Game) levelWon(i int) bool {
	return g.progress.Stats[fmt.Sprintf("won_%d", i)] > 0
}

func (g *Game) islandWon() bool {
	return g.progress.Stats["won_island"] > 0 || g.progress.Stats["seen_end2"] > 0
}

// drawMedal paints a small pixel medal (ribbon + disc) with its top left corner at x, y: medalIconW x medalIconH.
func drawMedal(dst *ebiten.Image, x, y float64, m int) { drawMedalS(dst, x, y, m, 1) }

// drawMedalS: drawMedal with whole pixels of s x s (the toast uses 3: 30 x 42).
func drawMedalS(dst *ebiten.Image, x, y float64, m int, s float64) {
	if m == medalNone {
		return
	}
	drawMedalRaw(dst, x, y, m, s)
}

// drawMedalEmpty: the medal not won yet (grey), same size as drawMedalS.
func drawMedalEmpty(dst *ebiten.Image, x, y float64, s float64) {
	drawMedalRaw(dst, x, y, medalNone, s)
}

func drawMedalRaw(dst *ebiten.Image, x, y float64, m int, s float64) {
	rim, face, hi := medalCols(m)
	x, y = float64(int(x)), float64(int(y))
	r := func(dx, dy, w, h float64, c color.RGBA) { fillRect(dst, x+dx*s, y+dy*s, w*s, h*s, c) }
	rl, rr := rgb(0xd02a3a), rgb(0x2a5ad0) // ribbon
	if m == medalNone {
		rl, rr = rgb(0x4a4450), rgb(0x3e4656)
	}
	r(1, 0, 3, 5, rl)
	r(6, 0, 3, 5, rr)
	r(2, 4, 6, 10, rim) // the disc: an octagon of 10 x 10
	r(1, 5, 8, 8, rim)
	r(0, 6, 10, 6, rim)
	r(2, 5, 6, 8, face)
	r(1, 6, 8, 6, face)
	r(3, 6, 2, 2, hi)
	r(4, 8, 2, 3, rim) // a little "1"
}

// paperMedal: the medal in the head of the points table of the newspaper and the "Objetivo cumplido" row (only
// parties that give one).
func (g *Game) paperMedal(d *paperData) {
	r := &g.run
	if !r.medalOn || !r.done {
		return
	}
	if r.medal == medalNone {
		d.scoreTag = tr("SIN MEDALLA")
		return
	}
	d.medal = r.medal
	if r.objMet && g.obj != nil { // the row of the objective (the RETO has the same kind of row, without points)
		d.score = append(d.score, [2]string{tr("Objetivo cumplido"), "OK"})
	}
	if r.medalNew {
		d.scoreTag = tr("¡NUEVA MEDALLA!")
		return
	}
	d.scoreTag = tr("MEDALLA")
}

// medal on the newspaper canvas: 9 x 12, ribbon + disc, with its top left corner at x, y.
func (c *pcv) medal(x, y, m int) {
	rim, face, hi := medalCols(m)
	if c.lay != nil {
		c.lay.medals = append(c.lay.medals, prect{"medal", x, y, 9, 12})
	}
	c.fill(x+1, y, 2, 4, color.RGBA{0xb0, 0x20, 0x20, 255})
	c.fill(x+6, y, 2, 4, color.RGBA{0x20, 0x40, 0xa0, 255})
	c.fill(x+2, y+3, 5, 9, rim)
	c.fill(x, y+5, 9, 5, rim)
	c.fill(x+1, y+4, 7, 7, rim)
	c.fill(x+2, y+5, 5, 5, face)
	c.fill(x+1, y+6, 7, 3, face)
	c.fill(x+3, y+5, 1, 2, hi)
}

func init() {
	medal := Trophy{medalTrophy, "Bañado en oro", "Consigue la medalla de todas las fiestas: gánalas cumpliendo su objetivo.",
		medalStat, len(medalLevels()), evr("medal:goldall", "Vitrina de oro", "Tus medallas brillan en la lista de fiestas. La gloria no se come, pero luce mucho.")}
	at := len(trophyList)
	for i, t := range trophyList {
		if t.id == legendTrophy {
			at = i
		}
	}
	rest := append([]Trophy(nil), trophyList[at:]...)
	trophyList = append(append(trophyList[:at:at], medal), rest...)
	for k, v := range map[string]string{
		"Bañado en oro": "Dipped in gold",
		"Consigue la medalla de todas las fiestas: gánalas cumpliendo su objetivo.": "Get the medal of every party: win each one meeting its goal.",
		"Vitrina de oro": "Golden showcase",
		"Tus medallas brillan en la lista de fiestas. La gloria no se come, pero luce mucho.": "Your medals shine on the party list. You can't eat glory, but it looks great.",
		"MEDALLA":         "MEDAL",
		"¡NUEVA MEDALLA!": "NEW MEDAL!",
		"SIN MEDALLA":     "NO MEDAL",
		"Nuevo:":          "New:",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
