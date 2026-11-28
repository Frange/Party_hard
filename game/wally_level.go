package game

// ---------------------------------------------------------------------------
// ENCUENTRA AL DISTINTO (v1.9.204, bonus party, index wallyIdx, icon "wally"): everybody is dressed the same but one (the
// rules are bonus_play.go). The map is the big open square (genPlaza: 960x540, a fountain in the middle and room all
// around), by day, with no DJ, no police and no guards, so the crowd fills the whole screen.
// ---------------------------------------------------------------------------

const wallyTitle = "ENCUENTRA AL DISTINTO"

func init() { bonusBuild[wallyIcon] = wallyLevel }

// bonusOpenDef: a plain open map for a bonus party: no police, no guards, no performers, no DJ table.
func bonusOpenDef(kind string, seed int64, title, intro string, guests int) *LevelDef {
	var d *LevelDef
	for k := int64(0); d == nil && k < 80; k++ { // (with the asset store loaded some seeds do not validate: the next one does)
		d = genNamed(kind, seed+k*101, title)
	}
	if d == nil {
		return nil
	}
	d.Intro, d.Guests = intro, guests
	d.Police, d.Guards, d.Performers = "none", nil, nil
	d.Day = true
	var keep []PropInst
	for _, p := range d.Props {
		if p.Kind != "dj" && p.Kind != "speaker" {
			keep = append(keep, p)
		}
	}
	d.Props = keep
	return d
}

// wallyLevel: the definition the campaign keeps.
func wallyLevel() *LevelDef {
	return bonusOpenDef("plaza", 4101, wallyTitle, "Todos van igual menos uno. Encuentra al distinto y mátalo.", wallyGuests)
}
