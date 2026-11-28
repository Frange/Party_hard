package game

// ---------------------------------------------------------------------------
// The songs of the DJ bosses (boss_core.go): ONE SONG PER PHASE, composed by the machinery of the themed songs of the
// parties (themesongs.go) and registered here on their own (they are no party's playlist: no rotation, no mp3). The song
// changes when the phase does (and starts when he leaps); the tempo of the game is untouched.
// ---------------------------------------------------------------------------

// the three songs of the DJ of BARCELONA: electro house, techno, and a hard drop
var bossBcnRecipes = [3]thRecipe{
	{name: "Trencadís (electro house)", bpm: 126, meter: 4, tonic: "A", mode: "minor", progA: "1 6 3 7", progB: "4 5 6 7",
		lead: "saw", lead2: "square", busy: 1, comp: "piano", compPat: "stabs", bass: "synbass", bassPat: "octave", groove: "four", fx: "B", seed: 6701},
	{name: "Hora punta (techno)", bpm: 138, meter: 4, tonic: "D", mode: "minor", progA: "1 1 7 6", progB: "6 7 1 5",
		lead: "square", busy: 2, comp: "saw", compPat: "arp16", pad: "pad", bass: "sub", bassPat: "sync", groove: "garage", fx: "B", seed: 6702},
	{name: "El Drop (hard)", bpm: 150, meter: 4, tonic: "E", mode: "phryg", progA: "1 2 1 7", progB: "6 3 2 1",
		lead: "saw", lead2: "dist", busy: 2, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 6703},
}

func bossBcnStyle(i int) string { return "th_bossbcn_" + itoa(i) }

func init() {
	for i, rc := range bossBcnRecipes {
		genreSongs[bossBcnStyle(i)] = composeTheme(rc)
	}
}

// bossSongSpec: the song of phase i of this boss.
func (b *bossState) songSpec(i int) songSpec {
	st := b.def.songs[clampI(i, 0, len(b.def.songs)-1)]
	return songSpec{style: st, bpm: genreSongs[st].bpm, seed: 6700 + int64(i), bars: thBars}
}

// bossSong: the phase i song is the one to play now (it starts as soon as it is rendered).
func (g *Game) bossSong(i int) {
	b := g.boss
	b.songPhase = i
	genreWarm([]songSpec{b.songSpec(i)})
}

// bossMusic: syncMusic asks every frame: true when the song of the boss is in charge of the music.
func (g *Game) bossMusic() bool {
	b := g.boss
	if b == nil || b.songPhase < 0 || b.phase < bpJump || b.phase >= bpDone {
		return false
	}
	sp := b.songSpec(b.songPhase)
	pcm := genreReadyPCM(sp)
	if pcm == nil {
		genreWarm([]songSpec{sp}) // (still rendering: the song of before plays meanwhile)
		return true
	}
	g.snd.SetTrack(trackKey(sp.style, int(sp.seed%1000), "boss"), func() []byte { return pcm })
	return true
}
