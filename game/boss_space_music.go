package game

// ---------------------------------------------------------------------------
// The four songs of DJ SUPERNOVA (boss_space.go), one per phase, composed by the machinery of the themed songs (themesongs.go) and
// registered on their own like those of the other bosses (boss_music.go): synthwave, space trance, industrial techno and the
// "supernova" at 170 bpm. The tempo of the game is untouched (the song of the boss is a track of its own).
// ---------------------------------------------------------------------------

var bossSpaceRecipes = [4]thRecipe{
	{name: "Órbita (synthwave)", bpm: 112, meter: 4, tonic: "A", mode: "minor", progA: "1 6 3 7", progB: "4 6 5 1",
		lead: "saw", lead2: "square", busy: 1, comp: "epiano", compPat: "arp8", pad: "pad", bass: "synbass", bassPat: "eighths", groove: "disco", fx: "B", seed: 6711},
	{name: "Gravedad cero (trance espacial)", bpm: 138, meter: 4, tonic: "F#", mode: "minor", progA: "1 1 6 7", progB: "4 5 6 7",
		lead: "saw", lead2: "celesta", busy: 2, comp: "saw", compPat: "arp16", pad: "strings", bass: "sub", bassPat: "sync", groove: "four", fx: "A", seed: 6712},
	{name: "Agujero negro (techno industrial)", bpm: 146, meter: 4, tonic: "D", mode: "phryg", progA: "1 1 2 1", progB: "6 2 1 7",
		lead: "square", lead2: "dist", busy: 2, comp: "dist", compPat: "chug", bass: "sub", bassPat: "gallop", groove: "garage", fx: "B", seed: 6713},
	{name: "Supernova", bpm: 170, meter: 4, tonic: "E", mode: "harm", progA: "1 6 4 5", progB: "6 7 1 5",
		lead: "saw", lead2: "dist", busy: 2, comp: "saw", compPat: "power", pad: "strings", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 6714},
}

func bossSpaceStyle(i int) string { return "th_bossspace_" + itoa(i) }

func init() {
	for i, rc := range bossSpaceRecipes {
		genreSongs[bossSpaceStyle(i)] = composeTheme(rc)
	}
}
