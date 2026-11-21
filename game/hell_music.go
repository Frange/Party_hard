package game

import "math"

// The songs of EL INFIERNO: slow, low and dark (the themed-song machinery of themesongs.go composes them at start-up).
func init() {
	themeRecipes["hell"] = [3]thRecipe{
		{name: "Réquiem de azufre", bpm: 78, meter: 4, tonic: "D", mode: "harm", progA: "1 5 1 5", progB: "4 1 5 1",
			lead: "organ", busy: 1, pad: "choir", bass: "organ", bassPat: "root", groove: "organ", fx: "B", seed: 6601},
		{name: "Metal de las calderas", bpm: 148, meter: 4, tonic: "E", mode: "phryg", progA: "1 2 1 7", progB: "6 3 2 1",
			lead: "saw", lead2: "organ", busy: 1, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 6602},
		{name: "Marcha de los condenados", bpm: 96, meter: 4, tonic: "C", mode: "phryg", progA: "1 7 1 2", progB: "6 5 2 1",
			lead: "strings", busy: 2, pad: "choir", bass: "tuba", bassPat: "root", groove: "march", fx: "B", seed: 6603},
	}
}

// THE FALL INTO HELL has heavy metal (v1.9.1): a distorted-guitar riff (chugging power chords in E minor), a double-kick drum
// (the "blast" groove: a kick on every eighth), a galloping bass and a screaming saw lead, at 172 beats a minute. It is composed by the
// same machinery as the songs of the parties but registered on its own (it is not a party's song: no playlist, no rotation).
const hellFallStyle = "th_hellfall_0"

var hellFallRecipe = thRecipe{name: "Caída de calderas", bpm: 172, meter: 4, tonic: "E", mode: "minor", progA: "1 1 6 7", progB: "6 7 1 5",
	lead: "saw", lead2: "dist", busy: 2, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 6611}

func init() { genreSongs[hellFallStyle] = composeTheme(hellFallRecipe) }

// hellFallSpec: the song of the fall.
func hellFallSpec() songSpec {
	return songSpec{style: hellFallStyle, bpm: genreSongs[hellFallStyle].bpm, seed: 6611, bars: thBars}
}

// hellFallMusicFade: seconds the metal takes to fade in when the fall starts.
const hellFallMusicFade = 1.6

// hellFallWarm: render the metal in the background (about a second): asked when the blood starts and again when the fall begins.
func hellFallWarm() { genreWarm([]songSpec{hellFallSpec()}) }

// hellFallMusic: every frame of the fall: when the song is rendered it starts (with a fade-in over hellFallMusicFade); a muted game
// stays silent (SetTrack respects the mute). Returns true once it plays. The fall's own sounds go over it.
func (g *Game) hellFallMusic(t float64) bool {
	if g.snd == nil || g.snd.ctx == nil || g.snd.tracks == nil { // (a test's silent stub has no audio)
		return false
	}
	sp := hellFallSpec()
	pcm := genreReadyPCM(sp)
	if pcm == nil {
		hellFallWarm()
		return false
	}
	g.snd.SetTrack(trackKey(sp.style, int(sp.seed%1000), "hellfall"), func() []byte { return pcm })
	g.snd.fadeDip = math.Max(0, 1-t/hellFallMusicFade) // SetReact multiplies the volume by what the fade leaves
	return true
}
