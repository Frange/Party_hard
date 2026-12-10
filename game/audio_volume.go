package game

import (
	"encoding/json"
	"fmt"
)

// ---------------------------------------------------------------------------
// VOLUME (v1.9.207): SETTINGS > SONIDO has two rows, MÚSICA and EFECTOS, from 0 to 100 % in steps of 10 (settings.json
// "music_volume" and "sfx_volume"; a file without them: 100, the game sounds as it always did). M still mutes everything.
//
// Every real output of the game sets its player volume through musicVol or sfxVol (TestVolumeEveryOutputGoesThroughTheSetting
// reads the sources to make sure none is left out):
//
//	MUSIC    the synthesised songs of the parties and the menu (SetTrack, startMenuMusicAt, SetReact every frame),
//	         the mp3 files of music/, DJ/, bands/ and more/ (SetFile, then SetReact), the layers of the story scenes
//	         (intro, endings, interludes: the synthesised ones and the mp3 of intros/; SetSceneVolume every frame) and
//	         the bass of the neighbours' party in the bedroom (SetThumpVolume every frame);
//	EFFECTS  every sound effect (Sounds.Play) and the ambient loop of a party (ambient_sound.go, every frame).
// ---------------------------------------------------------------------------

const volStep = 10

// musicVolPct / sfxVolPct: the two settings, 0..100 in steps of volStep.
var musicVolPct, sfxVolPct = 100, 100

// volClamp: a value of the file made valid (0..100, a multiple of volStep).
func volClamp(v int) int {
	v = clampI(v, 0, 100)
	return (v + volStep/2) / volStep * volStep
}

func musicGain() float64 { return float64(volClamp(musicVolPct)) / 100 }
func sfxGain() float64   { return float64(volClamp(sfxVolPct)) / 100 }

// musicVol / sfxVol: the volume a player gets, given the volume the game wants for it.
func musicVol(v float64) float64 { return v * musicGain() }
func sfxVol(v float64) float64   { return v * sfxGain() }

// volStepped: one step up (dir > 0) or down, within 0..100.
func volStepped(v, dir int) int {
	if dir > 0 {
		return volClamp(v + volStep)
	}
	return volClamp(v - volStep)
}

// volCycled: one step up, and from 100 back to 0 (the confirm button, which has no direction).
func volCycled(v int) int {
	if volClamp(v) >= 100 {
		return 0
	}
	return volClamp(v + volStep)
}

// volText: "70 %" (Spanish) / "70%" (English).
func volText(v int) string {
	if uiLang == "en" {
		return fmt.Sprintf("%d%%", v)
	}
	return fmt.Sprintf("%d %%", v)
}

// the volumes each output asks for (pure, so the tests can check them without a sound card)
func (s *Sounds) sfxVolume() float64     { return sfxVol(s.volume) }
func trackVolume() float64               { return musicVol(0.5) }
func fileVolume() float64                { return musicVol(0.6) }
func thumpVolume(v float64) float64      { return musicVol(clampF(v, 0, 1) * thumpGain) }
func sceneLayerVolume(v float64) float64 { return musicVol(clampF(v, 0, 1) * sceneGain) }
func ambientLoopVolume() float64         { return sfxVol(ambientVolume) }
func reactVolume(file bool, k, fade float64) float64 {
	base := 0.5
	if file {
		base = 0.6
	}
	return musicVol(musicReactVolume(base, k) * fade)
}

// volSettingsLoad / volSettingsPut: the entries of settings.json (players.go, input.go).
func volSettingsLoad(raw map[string]json.RawMessage) {
	musicVolPct, sfxVolPct = 100, 100 // a file without them: full volume, as always
	for key, dst := range map[string]*int{"music_volume": &musicVolPct, "sfx_volume": &sfxVolPct} {
		if m, ok := raw[key]; ok {
			var v int
			if json.Unmarshal(m, &v) == nil {
				*dst = volClamp(v)
			}
		}
	}
}

func volSettingsPut(put func(key string, v any)) {
	put("music_volume", volClamp(musicVolPct))
	put("sfx_volume", volClamp(sfxVolPct))
}
