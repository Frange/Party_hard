package game

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// the icons that must have three themed songs: every party of the campaign that is played, and the secret island
func themedIcons() []string {
	var out []string
	for _, e := range campaignLevels {
		if !e.retired {
			out = append(out, e.icon)
		}
	}
	return append(out, "jurassic")
}

// a fingerprint of everything that makes a song sound as it does
func themeFingerprint(gs genreSong) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%.2f|%.2f|%d|", gs.bpm, gs.beats, gs.swing)
	for _, tr := range gs.tracks {
		fmt.Fprintf(&sb, "%s:%s|", tr.inst, tr.notes)
	}
	for _, p := range gs.perc {
		fmt.Fprintf(&sb, "%s|", p.pattern)
	}
	return sb.String()
}

// Point 14: every party (by icon) has three songs of its own, all different from each other and from the songs of
// every other party, with a name; no recipe is left for an icon that is not a party.
func TestThemeSongsEveryPartyHasThreeOfItsOwn(t *testing.T) {
	icons := themedIcons()
	if len(icons) < 26 {
		t.Fatalf("only %d parties", len(icons))
	}
	seen := map[string]string{}
	want := map[string]bool{}
	for _, icon := range icons {
		want[icon] = true
		rs, ok := themeRecipes[icon]
		if !ok {
			t.Errorf("%s: no themed songs", icon)
			continue
		}
		names := map[string]bool{}
		for i, rc := range rs {
			if rc.name == "" || names[rc.name] {
				t.Errorf("%s %d: name %q missing or repeated", icon, i, rc.name)
			}
			names[rc.name] = true
			key := themeStyleKey(icon, i)
			gs, ok := genreSongs[key]
			if !ok {
				t.Fatalf("%s: song %s not registered", icon, key)
			}
			fp := themeFingerprint(gs)
			if other, dup := seen[fp]; dup {
				t.Errorf("%s is the same song as %s", key, other)
			}
			seen[fp] = key
			if gs.beats < 48 || len(gs.tracks) < 2 {
				t.Errorf("%s: %v beats, %d tracks", key, gs.beats, len(gs.tracks))
			}
			if themeSongName(key) != rc.name {
				t.Errorf("%s: name %q", key, themeSongName(key))
			}
		}
		pl := themePlaylist(icon, 0)
		if len(pl) != 3 {
			t.Fatalf("%s: playlist of %d", icon, len(pl))
		}
		st := map[string]bool{}
		for _, sp := range pl {
			st[sp.style] = true
			if _, ok := genreSongs[sp.style]; !ok {
				t.Errorf("%s: %s is not a song of the engine", icon, sp.style)
			}
		}
		if len(st) != 3 {
			t.Errorf("%s: the playlist repeats a song", icon)
		}
	}
	want["hell"] = true // the secret EL INFIERNO has its own songs (hell_music.go)
	for _, e := range campaignLevels {
		want[e.icon] = true // a retired party (campaign_retired.go) may keep its songs
	}
	for icon := range themeRecipes {
		if !want[icon] {
			t.Errorf("themed songs for %q, which is no party", icon)
		}
	}
	if len(seen) < 3*len(icons) {
		t.Errorf("%d different songs for %d parties", len(seen), len(icons))
	}
}

// The tunes follow the harmony: on every chord change the tune's note (if it plays) belongs to the scale of the song,
// and the A sections close on the tonic.
func TestThemeSongsTunesStayInTheirKey(t *testing.T) {
	for icon, rs := range themeRecipes {
		for i, rc := range rs {
			if rc.motif != "" {
				continue // the island leitmotif is written by hand
			}
			gs := genreSongs[themeStyleKey(icon, i)]
			sc := gs.scale
			lead := gs.tracks[0]
			out := 0
			notes := parseNotes(lead.notes)
			for _, n := range notes {
				for _, m := range n.midi {
					if !sc.has(m) {
						out++
					}
				}
			}
			if out > 0 {
				t.Errorf("%s %d (%s): %d notes outside %s", icon, i, rc.name, out, sc.name)
			}
			var last *songNote
			for j := range notes {
				if len(notes[j].midi) > 0 {
					last = &notes[j]
				}
			}
			if last == nil || ((last.midi[0]-sc.rootPC)%12+12)%12 != 0 {
				t.Errorf("%s %d (%s): the tune does not close on the tonic", icon, i, rc.name)
			}
		}
	}
}

// Every themed song renders: a seamless loop of the right length, loud enough, never clipping, and the tune is not
// buried. The songs are rendered in parallel, as the game would one by one in its background thread.
func TestThemeSongsRender(t *testing.T) {
	type res struct {
		key       string
		secs, dur float64
		rms, peak float64
		err       string
	}
	var keys []string
	for icon, rs := range themeRecipes {
		for i := range rs {
			keys = append(keys, themeStyleKey(icon, i))
		}
	}
	sort.Strings(keys)
	out := make([]res, len(keys))
	var wg sync.WaitGroup
	sem := make(chan bool, max(1, runtime.GOMAXPROCS(0)-1))
	for j, k := range keys {
		wg.Add(1)
		go func(j int, k string) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			gs := genreSongs[k]
			t0 := time.Now()
			pcm := genreSongPCM(songSpec{style: k, bpm: gs.bpm})
			r := res{key: k, dur: time.Since(t0).Seconds()}
			x := pcmSamples(pcm)
			r.secs = float64(len(x)) / sampleRate
			var sq float64
			for _, v := range x {
				if math.IsNaN(v) {
					r.err = "NaN"
				}
				sq += v * v
				r.peak = math.Max(r.peak, math.Abs(v))
			}
			r.rms = math.Sqrt(sq / float64(len(x)))
			var mean float64
			for _, v := range x {
				mean += v
			}
			if mean /= float64(len(x)); math.Abs(mean) > 0.005 {
				r.err = fmt.Sprintf("DC offset %.4f", mean)
			}
			// the seam: the jump from the last sample to the first is like any other (as TestGenreSongsRenderClean)
			diffs := make([]float64, 0, len(x)/50)
			for i := 1; i < len(x); i += 50 {
				diffs = append(diffs, math.Abs(x[i]-x[i-1]))
			}
			sort.Float64s(diffs)
			if p99 := diffs[len(diffs)*99/100]; math.Abs(x[0]-x[len(x)-1]) > 4*p99+0.03 {
				r.err = fmt.Sprintf("click at the loop seam (p99 %.3f)", p99)
			}
			want := gs.beats * 60 / gs.bpm
			if math.Abs(r.secs-want) > 0.05 {
				r.err = fmt.Sprintf("length %.2fs, want %.2fs", r.secs, want)
			}
			out[j] = r
		}(j, k)
	}
	wg.Wait()
	worst := 0.0
	for _, r := range out {
		worst = math.Max(worst, r.dur)
		if r.err != "" {
			t.Errorf("%s: %s", r.key, r.err)
		}
		if r.rms < 0.08 || r.rms > 0.2 || r.peak >= 0.98 {
			t.Errorf("%s: rms %.3f peak %.3f", r.key, r.rms, r.peak)
		}
		if r.secs < 12 || r.secs > 60 {
			t.Errorf("%s: a loop of %.1fs", r.key, r.secs)
		}
	}
	t.Logf("%d songs, slowest render %.2fs", len(out), worst)
}

// the tune can be heard: rendered alone (no drums, no bass), the tune is not much quieter than the chords
func TestThemeSongsLeadIsHeard(t *testing.T) {
	if testing.Short() {
		t.Skip("renders every song twice")
	}
	rmsOf := func(gs genreSong) float64 {
		gs.perc, gs.echo = nil, 0
		x := gs.render(0, 1, false)
		var sq float64
		for _, v := range x {
			sq += v * v
		}
		return math.Sqrt(sq / float64(len(x)))
	}
	for _, icon := range themedIcons() {
		for i := range themeRecipes[icon] {
			gs := genreSongs[themeStyleKey(icon, i)]
			lead, rest := gs, gs
			lead.tracks, rest.tracks = nil, nil
			tracks := gs.tracks
			if rc := themeRecipes[icon][i]; rc.bass != "" && !(icon == "jurassic" && i == 0) {
				tracks = tracks[:len(tracks)-1] // the bass: low and loud in the RMS, but it does not hide a tune
			}
			for _, tr := range tracks {
				if tr.inst == "ebass" || tr.inst == "sub" {
					continue // the island's old score: its bass
				}
				if tr.mel {
					lead.tracks = append(lead.tracks, tr)
				} else {
					rest.tracks = append(rest.tracks, tr)
				}
			}
			l, r := rmsOf(lead), rmsOf(rest)
			if l < 0.5*r {
				t.Errorf("%s %d: the tune (%s) is buried: rms %.3f under %.3f", icon, i, gs.tracks[0].inst, l, r)
			}
		}
	}
}

// The song that opens a party changes between games with the party's own dice: never the same as in the game before,
// every song gets its turn, and g.rng is not touched.
func TestThemeSongsRotateBetweenGames(t *testing.T) {
	prevRng, prevHist, prevSeed, prevNow := themeRng, themeHist, themeSeed, themeNow
	t.Cleanup(func() { themeRng, themeHist, themeSeed, themeNow = prevRng, prevHist, prevSeed, prevNow })
	themeReseed(4242)
	g := &Game{rng: rand.New(rand.NewSource(7))}
	ref := rand.New(rand.NewSource(7))
	for _, icon := range themedIcons() {
		title := "FIESTA " + icon
		if icon == "jurassic" {
			icon, title = "", "ISLA NUBLADA"
		}
		g.lvl = &Level{Def: &LevelDef{Title: title, Icon: icon}}
		key := musicIconOf(g.lvl.Def)
		prev := -1
		count := map[int]int{}
		for n := 0; n < 300; n++ {
			g.themeMusicReset()
			if !themeNow.on || themeNow.icon != key {
				t.Fatalf("%s: no themed music rolled", key)
			}
			s := themeNow.start
			if s == prev {
				t.Fatalf("%s: game %d opens with the same song as the game before (%d)", key, n, s)
			}
			pl := g.themePartyPlaylist()
			if pl[0].style != themeStyleKey(key, s) || pl[1].style != themeStyleKey(key, (s+1)%3) || pl[2].style != themeStyleKey(key, (s+2)%3) {
				t.Fatalf("%s: playlist %v for start %d", key, pl, s)
			}
			count[s]++
			prev = s
		}
		for s := 0; s < 3; s++ {
			if count[s] < 60 {
				t.Errorf("%s: song %d opened only %d of 300 games", key, s, count[s])
			}
		}
	}
	if g.rng.Int63() != ref.Int63() {
		t.Error("the rotation moved g.rng")
	}
}

// In a real party: loadLevel rolls the themed song (partyStyleReset) and the DJ's playlist is the party's own three
// songs; a party with the style of the night keeps its genre's playlist (partystyle.go).
func TestThemeSongsInARealParty(t *testing.T) {
	prev := *pstyleF
	t.Cleanup(func() { *pstyleF = prev })
	*pstyleF = "off"
	for _, icon := range []string{"eiffel", "italy", "cake", "pirate"} {
		idx := campaignIdx(icon)
		g := peLoad(t, idx, false)
		if g.partyStyleActive() {
			t.Fatalf("%s: style forced off", icon)
		}
		pl := g.partyPlaylist()
		if len(pl) != 3 || !strings.HasPrefix(pl[0].style, "th_"+icon+"_") {
			t.Fatalf("%s: the playlist is not its own: %+v", icon, pl)
		}
		if !themeNow.on || themeNow.icon != icon || pl[0].style != themeStyleKey(icon, themeNow.start) {
			t.Errorf("%s: loadLevel did not roll the opening song (%+v)", icon, themeNow)
		}
	}
}

// The themed songs are rendered in the background thread: asking for a song that is not ready costs the frame
// nothing (the previous track goes on) and the song is there a moment later.
func TestThemeSongsDoNotBlockTheFrame(t *testing.T) {
	g := firstRunGame()
	g.snd = newSounds(true)
	g.mode = ModePlay
	g.rng = rand.New(rand.NewSource(3))
	g.lib = &musicLib{level: map[int]string{}, bands: map[string][]string{}}
	g.lvl = &Level{Def: &LevelDef{Title: "PISTA DE PRUEBA", Icon: "pirate"}}
	g.nextSong = 1e9
	t.Cleanup(func() { g.snd.StopMusic() })
	genreMu.Lock()
	genreReady = map[string][]byte{}
	genreMu.Unlock()
	worst := time.Duration(0)
	for f := 0; f < 5; f++ {
		t0 := time.Now()
		g.syncMusic()
		worst = max(worst, time.Since(t0))
	}
	if worst > 30*time.Millisecond {
		t.Errorf("syncMusic took %v with the song not rendered yet", worst)
	}
	sp := g.partyPlaylist()[0]
	deadline := time.Now().Add(60 * time.Second)
	for genreReadyPCM(sp) == nil && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		g.syncMusic()
	}
	if genreReadyPCM(sp) == nil {
		t.Fatal("the background thread never rendered the song")
	}
	// the whole playlist (the other two songs) follows, so the next song and the next game need no wait
	for _, s := range g.partyPlaylist()[1:] {
		for genreReadyPCM(s) == nil && time.Now().Before(deadline) {
			time.Sleep(20 * time.Millisecond)
			g.syncMusic()
		}
		if genreReadyPCM(s) == nil {
			t.Errorf("%s was not rendered beforehand", s.style)
		}
	}
	t.Logf("syncMusic worst %v", worst)
}

// The island's first song is its old score with the choir, the tribal drums, the birds and the roar; the other two
// open with its leitmotif.
func TestThemeSongsIsland(t *testing.T) {
	gs := genreSongs[themeStyleKey("jurassic", 0)]
	old := genreSongs["isla"]
	if len(gs.tracks) != len(old.tracks)+1 || gs.tracks[len(gs.tracks)-1].inst != "choir" {
		t.Error("no choir on the island's chords")
	}
	all := ""
	for _, p := range gs.perc {
		all += p.pattern
	}
	for _, k := range "lbGYR" {
		if !strings.ContainsRune(all, k) {
			t.Errorf("no %c in the island's drums", k)
		}
	}
	for i := 1; i < 3; i++ {
		rc := themeRecipes["jurassic"][i]
		if rc.motif == "" || !strings.Contains(genreSongs[themeStyleKey("jurassic", i)].tracks[0].notes, rc.motif) {
			t.Errorf("island song %d does not carry the leitmotif", i)
		}
		if !strings.ContainsRune(rc.fx, 'R') {
			t.Errorf("island song %d: no roar", i)
		}
	}
}

// THEME_DUMP=dir go test -run TestThemeSongsDump: one WAV per party (16-bit mono, 24 kHz) with the opening of its
// three songs one after the other, to listen to them. Nothing is written without the variable.
func TestThemeSongsDump(t *testing.T) {
	dir := os.Getenv("THEME_DUMP")
	if dir == "" {
		t.Skip("THEME_DUMP not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const excerpt = 20.0
	var wg sync.WaitGroup
	sem := make(chan bool, max(1, runtime.GOMAXPROCS(0)-1))
	idx := map[string]int{}
	for i, e := range campaignLevels {
		idx[e.icon] = i
	}
	for _, icon := range themedIcons() {
		wg.Add(1)
		go func(icon string) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			var mono []float64
			for i := range themeRecipes[icon] {
				gs := genreSongs[themeStyleKey(icon, i)]
				x := pcmSamples(genreSongPCM(songSpec{style: themeStyleKey(icon, i), bpm: gs.bpm}))
				n := min(len(x), int(excerpt*sampleRate))
				for j := 0; j+1 < n; j += 2 {
					fade := math.Min(1, math.Min(float64(j)/(0.3*sampleRate), float64(n-j)/(0.8*sampleRate)))
					mono = append(mono, (x[j]+x[j+1])/2*fade)
				}
				mono = append(mono, make([]float64, sampleRate/2)...) // half a second of silence (24 kHz)
			}
			name := fmt.Sprintf("%02d_%s.wav", idx[icon]+1, icon)
			if icon == "jurassic" {
				name = "99_isla_nublada.wav"
			}
			if err := writeWAV(filepath.Join(dir, name), mono, sampleRate/2); err != nil {
				t.Error(err)
			}
		}(icon)
	}
	wg.Wait()
	var sb strings.Builder
	for _, icon := range themedIcons() {
		sb.WriteString(icon + ":\n")
		for i, rc := range themeRecipes[icon] {
			fmt.Fprintf(&sb, "  %d) %s (%g bpm, %s %s, %s)\n", i+1, rc.name, rc.bpm, rc.tonic, rc.mode, rc.lead)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "LISTA.txt"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeWAV(path string, x []float64, rate int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	data := make([]byte, len(x)*2)
	for i, v := range x {
		binary.LittleEndian.PutUint16(data[i*2:], uint16(int16(math.Max(-1, math.Min(1, v))*32000)))
	}
	h := make([]byte, 44)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(36+len(data)))
	copy(h[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(h[16:], 16)
	binary.LittleEndian.PutUint16(h[20:], 1)
	binary.LittleEndian.PutUint16(h[22:], 1)
	binary.LittleEndian.PutUint32(h[24:], uint32(rate))
	binary.LittleEndian.PutUint32(h[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(h[32:], 2)
	binary.LittleEndian.PutUint16(h[34:], 16)
	copy(h[36:], "data")
	binary.LittleEndian.PutUint32(h[40:], uint32(len(data)))
	if _, err := f.Write(h); err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}
