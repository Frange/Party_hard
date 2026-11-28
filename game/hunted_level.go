package game

// ---------------------------------------------------------------------------
// TODOS CONTRA TI (v1.9.204, bonus party, index huntedIdx, icon "hunted"): every guest hunts you in staggered waves
// (chase_crowd.go, rules bonus_play.go), no police, no guards, 3 hearts per player; you win when everybody is dead.
// ---------------------------------------------------------------------------

const huntedTitle = "TODOS CONTRA TI"

func init() { bonusBuild[huntedIcon] = huntedLevel }

// huntedLevel: the definition the campaign keeps.
func huntedLevel() *LevelDef {
	return bonusOpenDef("skatepark", 4303, huntedTitle, "Todos los invitados van a por ti. Sobrevive y mátalos a todos.", huntGuests)
}
