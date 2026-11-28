package game

import "fmt"

// ---------------------------------------------------------------------------
// The BONUS parties (the LABERINTONTO of v1.9.3 and the three of v1.9.204, CampaignRev 9): WALLY ("Encuentra al distinto",
// wally_*.go), the ROYALE ("royale_*.go") and ALL AGAINST YOU ("hunted_*.go"). They are rows of the list like any other
// (a trophy, a medal, the album, the 100 %) but they do not count for "Veterano" / "Imbatible" (goalstats.go) nor for the
// selector unlock (stealth_select.go), and they never get a festival / a stray dog / a conga / a phone (festExcludedIcons,
// dogNoIcons, comNoPhones). Their place in the LIST is spread between normal parties, never next to each other, a boss or the
// maze (campaignOrder, campaign.go).
// ---------------------------------------------------------------------------

// bonusBuild: the constructors of the three bonus levels, filled in by init (a plain reference from campaignLevels would be an
// initialization cycle: the generators read the campaign).
var bonusBuild = map[string]func() *LevelDef{}

const (
	wallyIcon  = "wally"
	royaleIcon = "royale"
	huntedIcon = "hunted"
	wallyIdx   = 28 // their places in campaignLevels (the space station moved from 28 to 31: CampaignRev 9)
	royaleIdx  = 29
	huntedIdx  = 30
)

// isNewBonusIdx: one of the three bonus parties of rev 9.
func isNewBonusIdx(i int) bool { return i >= wallyIdx && i <= huntedIdx }

// isBonusIdx: a bonus party (the maze or one of the three of rev 9): not counted for the "all parties" trophies.
func isBonusIdx(i int) bool { return i == mazeIdx || isNewBonusIdx(i) }

// isBonusIcon: the same by the party's icon.
func isBonusIcon(icon string) bool {
	return icon == mazeIcon || icon == wallyIcon || icon == royaleIcon || icon == huntedIcon
}

const (
	rev8CampaignN = 29 // rev 8: parties (the station is the last, index 28)
	rev9Rows      = 29 // rows of the list now (26 + the three bonus parties)
)

// rev9OldRowOffset: where the old row o (rev 8 list, 26 rows) is in the new list: three rows were inserted before the old
// rows 5 (WALLY, before MIAMI), 13 (the ROYALE, before ITALIA) and 23 (ALL AGAINST YOU, before the DISCO SETENTERA).
func rev9NewRow(o int) int {
	n := o
	for _, p := range [3]int{19, 22, 23} {
		if o >= p {
			n++
		}
	}
	return n
}

// migrateRev9: 29 parties -> 32 (the three bonus parties inserted at wallyIdx..huntedIdx). Only the space station changes its
// index (28 -> 31): its won_28 moves to won_31. The open rows: the furthest open party of the old list keeps its place in the new
// one and every new party before it opens too (not won); a party that was not open stays closed. Nobody loses a party, nobody
// gets a win.
func migrateRev9(p *Progress) {
	if !campaignCustom && p.Unlocked > 0 {
		if p.Unlocked >= rev9Rows-3 { // everything was open (the station too): everything stays open
			p.Unlocked = rev9Rows
		} else {
			p.Unlocked = rev9NewRow(p.Unlocked-1) + 1
		}
	}
	if p.Stats != nil {
		for i := rev8CampaignN - 1; i >= wallyIdx; i-- { // from the end, so nothing is overwritten
			moveStat(p.Stats, fmt.Sprintf("won_%d", i), fmt.Sprintf("won_%d", i+3))
		}
	}
}

func init() {
	bonusBuild[royaleIcon] = func() *LevelDef { // (a generator seed that does not validate with the asset store must not drop the party)
		if d := royaleLevel(); d != nil {
			return d
		}
		return bonusOpenDef("stadium", 4202, royaleTitle, "", 46)
	} // (here and not in royale_level.go: that file is the royale team's)
	levelObjectives = append(levelObjectives,
		levelObjective{
			key: wallyIcon, id: "wally_fast",
			name:    [2]string{"Ojo de lince", "Eagle eye"},
			goal:    [2]string{"Encuentra al distinto antes de 1:30", "Find the odd one before 1:30"},
			special: [2]string{"Todos van igual menos uno", "Everybody looks alike but one"},
			tip:     [2]string{"Mira de cerca: un detalle es distinto", "Look closely: one detail differs"},
			kind:    rkFast, secs: 90,
		},
		levelObjective{
			key: royaleIcon, id: "royale_fast",
			name:    [2]string{"Última en pie", "Last one standing"},
			goal:    [2]string{"Gana el Battle Royal antes de 5:00", "Win the Battle Royal before 5:00"},
			special: [2]string{"Un montón de gente se pelea entre sí", "A huge crowd fights each other"},
			tip:     [2]string{"Deja que se maten entre ellos", "Let them kill each other"},
			kind:    rkFast, secs: 300,
		},
		levelObjective{
			key: huntedIcon, id: "hunted_fast",
			name:    [2]string{"Cazador cazado", "Hunter hunted"},
			goal:    [2]string{"Sobrevive y gana antes de 6:00", "Survive and win before 6:00"},
			special: [2]string{"Todos los invitados van a por ti", "Every guest is out to get you"},
			tip:     [2]string{"Usa los muros para romper su vista", "Use walls to break their sight"},
			kind:    rkFast, secs: 360,
		})
}
