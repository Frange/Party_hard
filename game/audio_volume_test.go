package game

import (
	"bytes"
	"math"
	"regexp"
	"strings"
	"testing"
)

// volFor: the two volume settings as asked for this test (put back when it ends).
func volFor(t *testing.T, music, sfx int) {
	t.Helper()
	pm, ps := musicVolPct, sfxVolPct
	t.Cleanup(func() { musicVolPct, sfxVolPct = pm, ps })
	musicVolPct, sfxVolPct = music, sfx
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// At 100 % every output gets exactly the volume it always had; at another setting, that volume times the setting of
// its kind, and the other kind does not move. (Not verified by ear: the tests check the volumes the players are given.)
func TestVolumeGainsOfEveryOutput(t *testing.T) {
	s := &Sounds{volume: 1}
	type out struct {
		name  string
		music bool
		was   float64 // the volume before v1.9.207
		now   func() float64
	}
	outs := []out{
		{"sound effect", false, 1, s.sfxVolume},
		{"ambient loop of a party", false, ambientVolume, ambientLoopVolume},
		{"synthesised song", true, 0.5, trackVolume},
		{"mp3 song", true, 0.6, fileVolume},
		{"synthesised song, calm, no fade", true, 0.5, func() float64 { return reactVolume(false, 0, 1) }},
		{"mp3 song at full alert", true, 0.6 * (1 + musicReactBoost), func() float64 { return reactVolume(true, 1, 1) }},
		{"menu song half faded", true, 0.5 * 0.5, func() float64 { return reactVolume(false, 0, 0.5) }},
		{"bass of the neighbours at 0.7", true, 0.7 * thumpGain, func() float64 { return thumpVolume(0.7) }},
		{"bass of the neighbours over 1", true, thumpGain, func() float64 { return thumpVolume(1.6) }},
		{"scene layer (intro / ending) at 0.8", true, 0.8 * sceneGain, func() float64 { return sceneLayerVolume(0.8) }},
		{"scene layer below 0", true, 0, func() float64 { return sceneLayerVolume(-1) }},
	}
	volFor(t, 100, 100)
	for _, o := range outs {
		if !near(o.now(), o.was) {
			t.Errorf("at 100 %%: %s plays at %v, it was %v", o.name, o.now(), o.was)
		}
	}
	for _, c := range [][2]int{{70, 100}, {100, 30}, {0, 100}, {100, 0}, {50, 20}} {
		musicVolPct, sfxVolPct = c[0], c[1]
		for _, o := range outs {
			k := float64(c[1]) / 100
			if o.music {
				k = float64(c[0]) / 100
			}
			if !near(o.now(), o.was*k) {
				t.Errorf("music %d %% effects %d %%: %s plays at %v, want %v", c[0], c[1], o.name, o.now(), o.was*k)
			}
		}
	}
	// steps and limits
	if volStepped(100, 1) != 100 || volStepped(0, -1) != 0 || volStepped(50, 1) != 60 || volStepped(50, -1) != 40 || volCycled(100) != 0 || volCycled(90) != 100 {
		t.Error("the steps of the volume")
	}
	for in, want := range map[int]int{-20: 0, 0: 0, 4: 0, 5: 10, 55: 60, 99: 100, 100: 100, 180: 100} {
		if got := volClamp(in); got != want {
			t.Errorf("volClamp(%d) = %d, want %d", in, got, want)
		}
	}
}

// The real players: the song that is playing follows the MÚSICA setting at once (SetReact runs every frame), a new
// song starts with it, and with EFECTOS at 0 no effect is even started.
func TestVolumeAppliedToThePlayers(t *testing.T) {
	volFor(t, 100, 100)
	s := newSounds(true) // muted: the players are made and given their volume, nothing is heard
	pcm := make([]byte, 4*sampleRate/10)
	s.SetTrack("vol-test", func() []byte { return pcm })
	if s.music == nil {
		t.Fatal("no player for the song")
	}
	defer func() { s.music.Close() }()
	if !near(s.music.Volume(), 0.5) {
		t.Fatalf("a song at 100 %% plays at %v, want 0.5", s.music.Volume())
	}
	musicVolPct = 40
	s.SetReact(0)
	if !near(s.music.Volume(), 0.5*0.4) {
		t.Errorf("the song did not follow the setting: %v, want %v", s.music.Volume(), 0.5*0.4)
	}
	s.SetReact(1)
	if !near(s.music.Volume(), 0.5*(1+musicReactBoost)*0.4) {
		t.Errorf("the reactive volume lost the setting: %v", s.music.Volume())
	}
	s.isFile = true // as if it were an mp3 of music/ (they play a little louder)
	s.SetReact(0)
	if !near(s.music.Volume(), 0.6*0.4) {
		t.Errorf("an mp3 song at 40 %% plays at %v, want %v", s.music.Volume(), 0.6*0.4)
	}
	s.isFile = false
	s.fadeDip = 1 // the crossfade of the menu at its lowest
	s.SetReact(0)
	if !near(s.music.Volume(), 0) {
		t.Errorf("the crossfade was lost: %v", s.music.Volume())
	}
	s.fadeDip = 0
	s.SetTrack("vol-test-2", func() []byte { return pcm })
	if !near(s.music.Volume(), 0.5*0.4) {
		t.Errorf("a new song starts at %v, want %v", s.music.Volume(), 0.5*0.4)
	}
	musicVolPct = 0
	s.SetReact(0.5)
	if s.music.Volume() != 0 {
		t.Errorf("music at 0 %% still plays at %v", s.music.Volume())
	}
	// the effects are their own setting
	if !near(s.sfxVolume(), 1) {
		t.Errorf("the effects moved with the music: %v", s.sfxVolume())
	}
	sfxVolPct = 0
	if s.sfxVolume() != 0 {
		t.Errorf("effects at 0 %%: %v", s.sfxVolume())
	}
}

// Every player volume set in the game goes through the setting of its kind (or is the silent start of a loop).
func TestVolumeEveryOutputGoesThroughTheSetting(t *testing.T) {
	ok := []string{"trackVolume()", "fileVolume()", "reactVolume(", "thumpVolume(", "sceneLayerVolume(", "ambientLoopVolume()", "s.sfxVolume()", "SetVolume(0)"}
	call := regexp.MustCompile(`\.SetVolume\(.*`)
	files, _ := globSrc("*.go")
	found := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, _ := readSrcOrDie(f)
		for _, m := range call.FindAll(src, -1) {
			found++
			good := false
			for _, o := range ok {
				if bytes.Contains(m, []byte(o)) {
					good = true
				}
			}
			if !good {
				t.Errorf("%s sets a player volume without the MÚSICA / EFECTOS setting: %s", f, m)
			}
		}
		// a new kind of player must be looked at too: the ones known today
		if n := bytes.Count(src, []byte("NewPlayer")); n > 0 {
			switch f {
			case "audio.go", "musiclib.go", "scenemusic.go", "ambient_sound.go":
			default:
				t.Errorf("%s makes audio players: give them their volume through audio_volume.go and add the file here", f)
			}
		}
	}
	if found < 9 {
		t.Errorf("only %d SetVolume calls found: the sources were not read", found)
	}
	// Play gives up at once at 0 % (no player is even made)
	src, _ := readSrcOrDie("audio.go")
	if !bytes.Contains(src, []byte("if s.muted || sfxGain() == 0 {")) {
		t.Error("Sounds.Play does not stop at EFECTOS 0 %")
	}
}
