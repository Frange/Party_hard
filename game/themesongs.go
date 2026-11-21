package game

import (
	"flag"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// THEMED SONGS (v1.7.0, point 14 of the user): every party of the campaign has THREE songs of its own that follow its
// theme (an accordion musette in Paris, a tarantella with mandolin in Italy, oom-pah polka in the Oktoberfezt, big band
// in Las Vegas, a sea shanty on the pirate ship, a gothic organ in the cemetery...), and the secret island has a better
// score of its own (jungle, tribal drums, a choir, roars far away and an epic leitmotif written here).
//
//   - The songs are COMPOSED by code from a short recipe (themesongs_data.go: tempo, metre, key, mode, two chord
//     progressions, instruments, accompaniment, bass line, drum groove and a few one-shot sounds). A seeded composer
//     writes a 16-bar tune in the form A A' B A'' over those chords and the accompaniment, bass and drums around it;
//     the result is an ordinary genreSong (genres.go), so it is rendered by the same engine, in the same background
//     thread (genreWarm) and with the same loudness. No mp3, no recordings: nothing is added to the zips.
//   - The music is chosen by the ICON of the level (Def.Icon; the island by its title), never by its place in the
//     list, so reordering or removing parties does not move the songs.
//   - Rotation: loadLevel (partyStyleReset) rolls with OWN dice (themeDice, never g.rng) which of the three songs opens
//     the party; it is never the one that opened the previous game of that party (memory of the session, nothing saved).
//     Inside a party the DJ goes on through the other two (songIdx, music2.go).
//   - What keeps its own rules: a real mp3 of the user (musicplan.go), the style of the night (partystyle.go: a close
//     genre some parties take, with its own playlist), the music after the DJ dies, the bands, the menus and scenes.
//   - -themesong N (debug) forces the song (1..3) that opens the party.
// ---------------------------------------------------------------------------

// thRecipe: how one themed song is made.
type thRecipe struct {
	name    string  // the song, in a few words (ES): for the dump and the tests
	bpm     float64 // for metre 6 it is the EIGHTH note (6/8 at 120 dotted quarters = 360)
	meter   int     // beats per bar: 4, 3 or 6 (6/8 counted in eighths)
	tonic   string  // the key: C, C#, Db, D ... B
	mode    string  // major, minor, harm (harmonic minor), dorian, mixo, phryg, spanish (phrygian dominant), lyd
	progA   string  // the four chords of the A section: scale degrees 1..7 ("1 5 6 4")
	progB   string  // the four chords of the B section
	lead    string  // instrument of the tune
	lead2   string  // the instrument of the B section ("" = the lead)
	leadOct int     // octaves up/down of the tune
	busy    int     // 0 calm, 1 medium, 2 busy: the rhythms of the tune
	comp    string  // the chords' instrument ("" = none)
	compPat string  // pad, oompah, offbeat, stabs, arp8, arp16, strum, rumba, pompe, montuno, comp, power, trem, bossa, halves, chug
	pad     string  // a held chord under everything ("" = none)
	bass    string
	bassPat string // root, halves, oompah, walk, octave, eighths, tumbao, dembow, sync, boogie, gallop, jig, drone
	groove  string // the drums (thGrooves)
	swing   int    // 1 = swung eighths (the tune and the drums)
	fx      string // one-shot sounds (letters of the kit, themesongs_inst.go), dropped at fxBars
	fxBars  []int  // bars where the fx sound (default 2 and 10)
	motif   string // a fixed tune for the A sections (4 bars of note text); "" = composed
	motifB  string // a fixed tune for the B section ("" = composed)
	seed    int64
	wet     float64 // the echo (0 = 0.12)
}

var themeSongF = flag.Int("themesong", 0, "debug: the themed song (1..3) that opens the party")

// themeScales: the steps of the modes.
var themeScales = map[string][]int{
	"major":    {0, 2, 4, 5, 7, 9, 11},
	"minor":    {0, 2, 3, 5, 7, 8, 10},
	"harm":     {0, 2, 3, 5, 7, 8, 11},
	"dorian":   {0, 2, 3, 5, 7, 9, 10},
	"mixo":     {0, 2, 4, 5, 7, 9, 10},
	"phryg":    {0, 1, 3, 5, 7, 8, 10},
	"spanish":  {0, 1, 4, 5, 7, 8, 10},
	"lyd":      {0, 2, 4, 6, 7, 9, 11},
	"flamenco": {0, 1, 3, 5, 7, 8, 10}, // phrygian with a major tonic chord (thKey.majorI)
}

var themePC = map[string]int{"C": 0, "C#": 1, "Db": 1, "D": 2, "D#": 3, "Eb": 3, "E": 4, "F": 5, "F#": 6, "Gb": 6, "G": 7, "G#": 8, "Ab": 8, "A": 9, "A#": 10, "Bb": 10, "B": 11}

// thKey: a key and a mode, to turn scale degrees (0-based, any octave) into semitones over the tonic.
type thKey struct {
	pc     int
	steps  []int
	majorI bool // "flamenco": the phrygian mode whose tonic chord is major (the Andalusian cadence Am G F E)
}

func (k thKey) semis(deg int) int {
	o := int(math.Floor(float64(deg) / 7))
	return k.steps[deg-o*7] + 12*o
}

// chord: the semitones of the triad on a degree (0-based).
func (k thKey) chord(deg int) [3]int {
	c := [3]int{k.semis(deg), k.semis(deg + 2), k.semis(deg + 4)}
	if k.majorI && ((deg%7)+7)%7 == 0 {
		c[1] = c[0] + 4
	}
	return c
}

func parseProg(s string) []int {
	var out []int
	for _, f := range strings.Fields(s) {
		d, err := strconv.Atoi(f)
		if err != nil || d < 1 || d > 7 {
			panic("themesongs: bad chord degree " + f)
		}
		out = append(out, d-1)
	}
	if len(out) != 4 {
		panic("themesongs: a progression has four chords: " + s)
	}
	return out
}

// ---- the tune ------------------------------------------------------------------------------------

// rhythms of one bar of the tune (beats; a negative length is a rest), by metre and how busy the song is.
var thRhythms = map[int][3][][]float64{
	4: {
		{{2, 2}, {1, 1, 2}, {3, 1}, {1.5, 0.5, 2}, {2, 1, 1}, {-1, 1, 2}},
		{{1, 1, 1, 1}, {1.5, 0.5, 1, 1}, {1, 0.5, 0.5, 2}, {0.5, 0.5, 1, 1, 1}, {-1, 1, 1, 1}, {1, 1, 0.5, 0.5, 1}, {1.5, 0.5, 2}},
		{{0.5, 0.5, 0.5, 0.5, 0.5, 0.5, 1}, {0.5, 0.5, 1, 0.5, 0.5, 1}, {0.75, 0.75, 0.5, 1, 1}, {-0.5, 0.5, 0.5, 0.5, 1, 1}, {0.25, 0.25, 0.5, 0.5, 0.5, 1, 1}, {1, 0.5, 0.5, 0.5, 0.5, 1}},
	},
	3: {
		{{3}, {2, 1}, {1, 2}, {-1, 2}},
		{{1, 1, 1}, {1.5, 0.5, 1}, {2, 1}, {-1, 1, 1}, {1, 0.5, 0.5, 1}},
		{{0.5, 0.5, 1, 1}, {0.5, 0.5, 0.5, 0.5, 1}, {1, 0.5, 0.5, 0.5, 0.5}, {-0.5, 0.5, 0.5, 0.5, 1}},
	},
	6: {
		{{6}, {3, 3}, {4, 2}, {-3, 3}},
		{{3, 2, 1}, {2, 1, 3}, {2, 1, 2, 1}, {3, 1, 1, 1}, {-1, 2, 1, 2}},
		{{1, 1, 1, 1, 1, 1}, {2, 1, 1, 1, 1}, {1, 1, 1, 3}, {1, 1, 1, 2, 1}, {2, 1, 1, 2}},
	},
}

// cadence bars: the last bar of a phrase rests on a long note.
var thCadence = map[int][][]float64{
	4: {{2, 2}, {1, 3}, {4}, {1, 1, 2}},
	3: {{3}, {1, 2}, {2, 1}},
	6: {{6}, {3, 3}, {2, 1, 3}},
}

type thNote struct {
	dur  float64
	rest bool
	deg  int // scale degree of the tune (0 = the tonic of the tune's octave)
}

// thPhrase: the rhythm of four bars and the steps of the contour, so the A sections are the same tune.
type thPhrase struct {
	bars  [4][]float64
	steps [4][]int
}

func thPick(r *rand.Rand, list [][]float64) []float64 { return list[r.Intn(len(list))] }

func thStep(r *rand.Rand, busy int) int {
	steps := []int{-1, 1, -1, 1, -2, 2, 0, 3, -3, 1, -1, 4, -4, 2, -2}
	if busy == 2 {
		steps = []int{-1, 1, -1, 1, -1, 1, -2, 2, 0, 2, -2, 3, -3}
	}
	return steps[r.Intn(len(steps))]
}

func newPhrase(r *rand.Rand, meter, busy int) thPhrase {
	var p thPhrase
	lib := thRhythms[meter][busy]
	a, b := thPick(r, lib), thPick(r, lib)
	p.bars = [4][]float64{a, b, a, thPick(r, thCadence[meter])}
	if r.Intn(3) == 0 { // sometimes the third bar answers instead of repeating
		p.bars[2] = thPick(r, lib)
	}
	for i := range p.bars {
		for range p.bars[i] {
			p.steps[i] = append(p.steps[i], thStep(r, busy))
		}
	}
	return p
}

// strongBeat: a note that starts on a strong beat (or is long) lands on a tone of the chord.
func strongBeat(pos, dur float64, meter int) bool {
	switch meter {
	case 3:
		return pos == 0 || dur >= 2
	case 6:
		return pos == 0 || pos == 3 || dur >= 3
	}
	return pos == 0 || pos == 2 || dur >= 2
}

// snapChord: the nearest degree to d whose class is a tone of the chord on degree c.
func snapChord(d, c int) int {
	in := func(x int) bool {
		k := ((x-c)%7 + 7) % 7
		return k == 0 || k == 2 || k == 4
	}
	for _, o := range []int{0, 1, -1, 2, -2, 3, -3} {
		if in(d + o) {
			return d + o
		}
	}
	return d
}

const thLo, thHi = -3, 9 // the range of the tune, in degrees around its tonic

func thClamp(d int) int {
	for d > thHi {
		d -= 3
	}
	for d < thLo {
		d += 3
	}
	return d
}

// sing walks a phrase over four chords; base is the register it starts from; end: 0 open, 1 closes on the tonic.
func sing(p thPhrase, chords []int, base int, closeOnTonic bool, meter int) []thNote {
	var out []thNote
	cur := base
	for bar := 0; bar < 4; bar++ {
		pos := 0.0
		for i, d := range p.bars[bar] {
			if d < 0 {
				out = append(out, thNote{dur: -d, rest: true})
				pos += -d
				continue
			}
			cur = thClamp(cur + p.steps[bar][i])
			if strongBeat(pos, d, meter) {
				cur = snapChord(cur, chords[bar])
			}
			last := bar == 3 && i == len(p.bars[bar])-1
			if last {
				if closeOnTonic {
					// the very last note: the tonic itself, the nearest one
					o := ((cur % 7) + 7) % 7
					if o <= 3 {
						cur -= o
					} else {
						cur += 7 - o
					}
				} else {
					cur = snapChord(cur, chords[bar])
				}
			}
			out = append(out, thNote{dur: d, deg: cur})
			pos += d
		}
	}
	return out
}

// swingNotes: a pair of eighths on the beat becomes a long-short triplet pair.
func swingNotes(ns []thNote) []thNote {
	pos := 0.0
	for i := 0; i+1 < len(ns); i++ {
		if ns[i].dur == 0.5 && ns[i+1].dur == 0.5 && math.Mod(pos, 1) == 0 {
			ns[i].dur, ns[i+1].dur = 0.6667, 0.3333
			pos += 1
			i++
			continue
		}
		pos += ns[i].dur
	}
	return ns
}

func notesText(ns []thNote, k thKey, tonicMidi int) string {
	p := make([]string, 0, len(ns))
	for _, n := range ns {
		if n.rest {
			p = append(p, "R"+gDur(n.dur))
			continue
		}
		p = append(p, midiName(tonicMidi+k.semis(n.deg))+gDur(n.dur))
	}
	return strings.Join(p, " ")
}

// ---- accompaniment, bass and drums -----------------------------------------------------------------

func thChordStr(ms []int, d float64) string { return gChord(ms...) + gDur(d) }

// compBar: one bar of the chords' instrument.
func compBar(pat string, ch []int, meter int) string {
	m := float64(meter)
	c := func(d float64) string { return thChordStr(ch, d) }
	n := func(i int, d float64) string { return midiName(ch[i%len(ch)]+12*(i/len(ch))) + gDur(d) }
	rep := func(s string, k int) string { return strings.TrimSpace(strings.Repeat(s+" ", k)) }
	switch pat {
	case "pad":
		return c(m)
	case "halves":
		if meter == 4 {
			return c(2) + " " + c(2)
		}
		return c(m)
	case "oompah", "offbeat":
		switch meter {
		case 3:
			return "R:1 " + c(1) + " " + c(1)
		case 6:
			return "R:1 " + c(1) + " " + c(1) + " R:1 " + c(1) + " " + c(1)
		}
		if pat == "offbeat" {
			return rep("R:0.5 "+c(0.5), 4)
		}
		return "R:1 " + c(1) + " R:1 " + c(1)
	case "stabs":
		switch meter {
		case 3:
			return c(0.5) + " R:1 " + c(0.5) + " R:1"
		case 6:
			return c(1) + " R:2 " + c(1) + " R:2"
		}
		return c(0.5) + " R:1 " + c(0.5) + " R:0.5 " + c(0.5) + " R:1"
	case "arp8", "arp16":
		d := 0.5
		if pat == "arp16" {
			d = 0.25
		}
		if meter == 6 {
			d *= 2
		}
		k := int(math.Round(m / d))
		idx := []int{0, 1, 2, 3, 2, 1}
		p := make([]string, k)
		for i := range p {
			p[i] = n(idx[i%len(idx)], d)
		}
		return strings.Join(p, " ")
	case "strum":
		switch meter {
		case 3:
			return c(1) + " " + c(0.5) + " " + c(0.5) + " " + c(1)
		case 6:
			return c(2) + " " + c(1) + " " + c(2) + " " + c(1)
		}
		return c(1) + " " + c(0.5) + " " + c(0.5) + " R:0.5 " + c(0.5) + " " + c(1)
	case "rumba": // the "ventilador" of the rumba: fast strums with a push on the off beat
		if meter != 4 {
			return compBar("strum", ch, meter)
		}
		return c(0.5) + " " + c(0.25) + " " + c(0.25) + " " + c(0.5) + " " + c(0.5) + " " + c(0.5) + " " + c(0.25) + " " + c(0.25) + " " + c(0.5) + " " + c(0.5)
	case "pompe": // the gypsy-jazz rhythm guitar: short chords on every beat
		if meter != 4 {
			return compBar("oompah", ch, meter)
		}
		return rep(c(0.4)+" R:0.6", 4)
	case "montuno":
		if meter != 4 {
			return compBar("arp8", ch, meter)
		}
		return "R:0.5 " + n(1, 0.5) + " " + n(2, 0.5) + " " + n(3, 0.5) + " R:0.5 " + n(1, 0.5) + " " + n(2, 0.5) + " " + n(1, 0.5)
	case "comp": // jazz comping, swung
		if meter != 4 {
			return compBar("oompah", ch, meter)
		}
		return "R:0.6667 " + c(0.3333) + " R:1 " + c(0.6667) + " R:1.3333"
	case "bossa":
		if meter != 4 {
			return compBar("strum", ch, meter)
		}
		return c(1) + " R:0.5 " + c(1) + " R:0.5 " + c(1)
	case "power", "chug":
		pw := []int{ch[0] - 12, ch[2] - 12} // root and the chord's own fifth (a diminished chord keeps it in the key)
		p := func(d float64) string { return gChord(pw...) + gDur(d) }
		if pat == "chug" {
			if meter == 4 {
				return p(0.25) + " " + p(0.25) + " " + p(0.5) + " " + p(0.25) + " " + p(0.25) + " " + p(0.5) + " " + p(0.5) + " " + p(0.5) + " " + p(1)
			}
		}
		d := 0.5
		if meter == 6 {
			d = 1
		}
		return rep(p(d), int(m/d))
	case "trem": // mandolin tremolo: the top of the chord, again and again
		d := 0.25
		if meter == 6 {
			d = 0.5
		}
		k := int(math.Round(m / d))
		p := make([]string, k)
		for i := range p {
			p[i] = n(2-(i/2)%2, d)
		}
		return strings.Join(p, " ")
	}
	panic("themesongs: no comp pattern " + pat)
}

// bassBar: one bar of the bass. r is the root, nx the next root, ch the chord (MIDI).
func bassBar(pat string, r, nx int, ch []int, meter int, in func(int) bool) string {
	m := float64(meter)
	N := func(x int, d float64) string { return midiName(x) + gDur(d) }
	third, fifth := r+(ch[1]-ch[0]), r+(ch[2]-ch[0])
	low5 := fifth - 12
	rep := func(s string, k int) string { return strings.TrimSpace(strings.Repeat(s+" ", k)) }
	// fit: the nearest note of the key at or below x (the bass never plays out of the key)
	fit := func(x int) int {
		for i := 0; i < 3 && !in(x); i++ {
			x--
		}
		return x
	}
	approach := fit(nx - 1)
	if nx < r {
		approach = nx + 2
		for i := 0; i < 2 && !in(approach); i++ {
			approach--
		}
	}
	switch pat {
	case "root", "drone":
		return N(r, m)
	case "halves":
		if meter == 4 {
			return N(r, 2) + " " + N(fifth, 2)
		}
		if meter == 6 {
			return N(r, 3) + " " + N(low5, 3)
		}
		return N(r, 3)
	case "oompah":
		switch meter {
		case 3:
			return N(r, 1) + " R:2"
		case 6:
			return N(r, 1) + " R:2 " + N(low5, 1) + " R:2"
		}
		return N(r, 1) + " R:1 " + N(low5, 1) + " R:1"
	case "walk":
		switch meter {
		case 3:
			return N(r, 1) + " " + N(third, 1) + " " + N(fifth, 1)
		case 6:
			return N(r, 3) + " " + N(fifth, 2) + " " + N(approach, 1)
		}
		return N(r, 1) + " " + N(third, 1) + " " + N(fifth, 1) + " " + N(approach, 1)
	case "octave":
		d := 0.5
		if meter == 6 {
			d = 1
		}
		p := make([]string, int(m/d))
		for i := range p {
			x := r
			if i%2 == 1 {
				x += 12
			}
			p[i] = N(x, d)
		}
		return strings.Join(p, " ")
	case "eighths":
		d := 0.5
		if meter == 6 {
			d = 1
		}
		return rep(N(r, d), int(m/d))
	case "tumbao":
		if meter != 4 {
			return bassBar("halves", r, nx, ch, meter, in)
		}
		return "R:1.5 " + N(fifth, 1) + " " + N(r, 1.5)
	case "dembow":
		if meter != 4 {
			return bassBar("oompah", r, nx, ch, meter, in)
		}
		return N(r, 0.75) + " " + N(r, 0.75) + " " + N(r, 0.5) + " " + N(fifth, 0.75) + " " + N(r, 0.75) + " " + N(r, 0.5)
	case "sync":
		if meter != 4 {
			return bassBar("octave", r, nx, ch, meter, in)
		}
		return N(r, 0.75) + " " + N(r, 0.25) + " R:0.5 " + N(r+12, 0.5) + " " + N(r, 0.5) + " R:0.5 " + N(fifth, 0.5) + " " + N(approach, 0.5)
	case "boogie":
		if meter != 4 {
			return bassBar("walk", r, nx, ch, meter, in)
		}
		return strings.Join([]string{N(r, 0.5), N(third, 0.5), N(fifth, 0.5), N(fit(r+9), 0.5), N(fit(r+10), 0.5), N(fit(r+9), 0.5), N(fifth, 0.5), N(third, 0.5)}, " ")
	case "gallop":
		switch meter {
		case 3:
			return rep(N(r, 0.5)+" "+N(r, 0.25)+" "+N(r, 0.25), 3)
		case 6:
			return rep(N(r, 1)+" "+N(r, 0.5)+" "+N(r, 0.5), 3)
		}
		return rep(N(r, 0.5)+" "+N(r, 0.25)+" "+N(r, 0.25), 4)
	case "jig":
		if meter != 6 {
			return bassBar("oompah", r, nx, ch, meter, in)
		}
		return N(r, 2) + " " + N(r, 1) + " " + N(low5, 2) + " " + N(fifth, 1)
	}
	panic("themesongs: no bass pattern " + pat)
}

// thGroove: a drum line of one bar per metre.
type thLine struct {
	k   byte
	pat map[int]string // metre -> one bar ('x' marks a hit)
	vol float64
}

func gl(k byte, vol float64, p4, p3, p6 string) thLine {
	return thLine{k, map[int]string{4: p4, 3: p3, 6: p6}, vol}
}

// thGrooves: the drums of the themed songs (4/4 = 16 steps, 3/4 = 12, 6/8 = 24, a hit is 'x').
var thGrooves = map[string][]thLine{
	"four": {gl('k', 0.75, "x...x...x...x...", "x...........", "x...........x..........."), gl('c', 0.35, "....x.......x...", "....x...x...", "............x..........."),
		gl('o', 0.12, "..x...x...x...x.", "..x...x...x.", "....x.......x.......x..."), gl('h', 0.1, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"disco": {gl('k', 0.75, "x...x...x...x...", "x...x...x...", "x...........x..........."), gl('c', 0.35, "....x.......x...", "....x...x...", "............x..........."),
		gl('o', 0.14, "..x...x...x...x.", "..x...x...x.", "....x.......x.......x..."), gl('h', 0.08, "xxxxxxxxxxxxxxxx", "xxxxxxxxxxxx", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"garage": {gl('k', 0.75, "x......x..x.....", "x.....x.....", "x.......x..........x...."), gl('c', 0.4, "....x.......x...", "....x.......", "............x..........."),
		gl('h', 0.12, "x..x.x..x..x.x..", "x..x.x..x..x", "x.x...x.x...x.x...x.x...")},
	"backbeat": {gl('k', 0.7, "x.....x.x.......", "x.....x.....", "x.....x.....x.....x....."), gl('n', 0.55, "....x.......x...", "....x.......", "............x..........."),
		gl('h', 0.15, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"rock8": {gl('k', 0.75, "x...x.x.x...x...", "x...x.x.....", "x.......x...x.......x..."), gl('n', 0.6, "....x.......x...", "....x...x...", "............x..........."),
		gl('o', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"punk": {gl('k', 0.8, "x.x...x.x.x...x.", "x.x...x.....", "x...x...x...x...x...x..."), gl('n', 0.65, "....x.......x...", "....x...x...", "............x..........."),
		gl('o', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"halftime": {gl('k', 0.8, "x.........x.....", "x.....x.....", "x...........x..x........"), gl('n', 0.55, "........x.......", "......x.....", "............x..........."),
		gl('h', 0.13, "x.x.x.x.x.x.x.xx", "x.x.x.x.x.xx", "x.x.x.x.x.x.x.x.x.x.x.xx")},
	"boombap": {gl('k', 0.8, "x.....x...x.....", "x.....x.....", "x.......x...........x..."), gl('n', 0.55, "....x.......x...", "....x.......", "............x..........."),
		gl('g', 0.25, "..............x.", "..........x.", "......................x."), gl('h', 0.14, "x.xxx.x.x.xxx.x.", "x.xxx.x.x.xx", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"dembow": {gl('k', 0.8, "x...x...x...x...", "x...x...x...", "x.....x.....x.....x....."), gl('n', 0.45, "...x..x....x..x.", "...x..x....x", "......x..x.......x..x..."),
		gl('h', 0.08, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"latin": {gl('k', 0.55, "x.....x.x.....x.", "x.....x.....", "x.......x...x.......x..."), gl('w', 0.3, "x..x..x...x.x...", "x..x..x.....", "x.....x.....x.....x....."),
		gl('b', 0.35, "..x.x..x..x.x..x", "..x.x..x..x.", "..x.x...x.....x.x...x..."), gl('s', 0.14, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x."),
		gl('v', 0.12, "x...x...x...x...", "x...x...x...", "x.....x.....x.....x.....")},
	"bossa": {gl('K', 0.5, "x..x....x..x....", "x..x........", "x.....x.....x.....x....."), gl('r', 0.3, "x..x..x...x..x..", "x..x..x.....", "x.....x.....x....x......"),
		gl('s', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"swing": {gl('j', 0.4, "x...x.x.x...x.x.", "x...x.x.x...", "x.....x.x...x.....x.x..."), gl('h', 0.2, "....x.......x...", "....x...x...", "......x...........x....."),
		gl('K', 0.25, "x.......x.......", "x...........", "x...........x...........")},
	"shuffle": {gl('k', 0.7, "x.......x.x.....", "x.......x...", "x...........x....x......"), gl('n', 0.55, "....x.......x...", "....x.......", "......x...........x....."),
		gl('h', 0.15, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"polka": {gl('K', 0.55, "x.......x.......", "x...........", "x...........x..........."), gl('r', 0.4, "....x.......x...", "....x...x...", "....x...x.......x...x..."),
		gl('o', 0.08, "....x.......x...", "....x...x...", "....x...x.......x...x..."), gl('q', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"march": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('n', 0.42, "x...x.x.x...x.xx", "x...x.x.x.x.", "x...x.x.x...x...x.x.x..."),
		gl('g', 0.18, "..x.......x.....", "..x.........", "..x.........x..........."), gl('x', 0.12, "........x.......", "............", "............x...........")},
	"waltz": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('r', 0.3, "....x...x...x...", "....x...x...", "....x...x.......x...x..."),
		gl('h', 0.08, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"jota": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('Q', 0.45, "x.x.x.xxx.x.x.x.", "x.x.xxx.x.x.", "x...x.x.x...x...x.x.x..."),
		gl('r', 0.25, "....x.......x...", "....x...x...", "....x...x.......x...x...")},
	"sixeight": {gl('K', 0.6, "x.......x.......", "x...........", "x...........x..........."), gl('c', 0.35, "....x.......x...", "......x.....", "............x..........."),
		gl('q', 0.14, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"jig": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('r', 0.25, "..x.x...x.x.x.x.", "..x.x.x.x.x.", "....x...x.......x...x..."),
		gl('h', 0.1, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"tarantella": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('q', 0.4, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x..."),
		gl('r', 0.2, "....x.......x...", "....x...x...", "........x...........x...")},
	"tribal": {gl('t', 0.55, "x..x..x...x.x...", "x..x..x...x.", "x.....x...x.x.....x....."), gl('G', 0.6, "x.......x.......", "x...........", "x...........x..........."),
		gl('l', 0.35, "..x...x...x..x..", "..x...x...x.", "....x.......x.....x.x..."), gl('s', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"epic": {gl('T', 0.55, "x.......x.......", "x...........", "x...........x..........."), gl('t', 0.45, "x..x..x...x.x...", "x..x..x...x.", "x.....x...x.x.....x.x.x."),
		gl('G', 0.4, "x...............", "x...........", "x.......................")},
	"funk": {gl('k', 0.75, "x.....x...x..x..", "x.....x.....", "x.....x.....x..x........"), gl('n', 0.55, "....x.......x...", "....x.......", "............x..........."),
		gl('g', 0.2, "..x....x..x....x", "..x....x..x.", "..x.......x.....x.....x."), gl('h', 0.1, "xxxxxxxxxxxxxxxx", "xxxxxxxxxxxx", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"skank": {gl('k', 0.7, "x.......x.......", "x...........", "x...........x..........."), gl('n', 0.55, "....x.......x...", "....x.......", "............x..........."),
		gl('h', 0.14, "..x...x...x...x.", "..x...x...x.", "..x...x...x...x...x...x.")},
	"stomp": {gl('k', 0.8, "x.x.....x.x.....", "x.x.........", "x...x.......x...x......."), gl('c', 0.55, "....x.......x...", "......x.....", "........x...........x..."),
		gl('h', 0.1, "x...x...x...x...", "x...x...x...", "x.....x.....x.....x.....")},
	"blast": {gl('k', 0.6, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x."), gl('n', 0.6, "....x.......x...", "....x...x...", "......x...........x....."),
		gl('o', 0.12, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x...x...x...x...x...x...")},
	"drive": {gl('k', 0.75, "x...x...x...x...", "x...x...x...", "x.....x.....x.....x....."), gl('n', 0.5, "....x.......x...", "....x.......", "......x...........x....."),
		gl('h', 0.1, "xxxxxxxxxxxxxxxx", "xxxxxxxxxxxx", "x.x.x.x.x.x.x.x.x.x.x.x.")},
	"spacey": {gl('K', 0.5, "x.......x.......", "x...........", "x...........x..........."), gl('c', 0.25, "....x.......x...", "......x.....", "............x..........."),
		gl('s', 0.1, "..x...x...x...x.", "..x...x...x.", "..x...x...x...x...x...x.")},
	"clock": {gl('w', 0.3, "x...x...x...x...", "x...x...x...", "x.....x.....x.....x....."), gl('K', 0.4, "x.........x.....", "x...........", "x...........x..........."),
		gl('j', 0.18, "x...x.x.x...x.x.", "x...x.x.x...", "x.....x.x...x.....x.x...")},
	"breaks": {gl('k', 0.75, "x.........x.....", "x.......x...", "x...........x.x........."), gl('n', 0.55, "....x.......x..x", "....x.....x.", "......x...........x...x."),
		gl('h', 0.12, "xxxxxxxxxxxxxxxx", "xxxxxxxxxxxx", "x.x.x.x.x.x.x.x.x.x.x.x."), gl('g', 0.2, "..x....x..x....x", "..x....x..x.", "..x.......x.......x.....")},
	"palmas": {gl('K', 0.45, "x.......x.......", "x...........", "x...........x..........."), gl('c', 0.4, "..x.x..x..x.x...", "x.x.x.x.x.x.", "x...x...x.x...x...x.x..."),
		gl('Q', 0.3, "x...x.x...x.x.x.", "....x...x...", "....x.......x.......x...")},
	"organ": {gl('T', 0.4, "x...............", "x...........", "x.......................")},
	"sleigh": {gl('K', 0.45, "x.......x.......", "x...........", "x...........x..........."), gl('q', 0.2, "x.x.x.x.x.x.x.x.", "x.x.x.x.x.x.", "x.x.x.x.x.x.x.x.x.x.x.x."),
		gl('r', 0.25, "....x.......x...", "....x...x...", "......x...........x.....")},
	"none": nil,
}

// grooveLoop writes the drum lines of a whole song: a crash at the top and at the B section, a little fill closing
// the 8th and the 16th bar, and the one-shot sounds of the recipe.
func grooveLoop(rc thRecipe, bars int) []gPerc {
	steps := rc.meter * 4
	lines := thGrooves[rc.groove]
	if lines == nil && rc.groove != "none" {
		panic("themesongs: no groove " + rc.groove)
	}
	var out []gPerc
	fillable := map[byte]bool{'n': true, 't': true, 'T': true, 'G': true, 'r': true}
	for _, ln := range lines {
		bar, ok := ln.pat[rc.meter]
		if !ok || len(bar) != steps {
			panic(fmt.Sprintf("themesongs: groove %s %c has no bar of %d steps", rc.groove, ln.k, steps))
		}
		var sb strings.Builder
		for b := 0; b < bars; b++ {
			s := []byte(bar)
			if fillable[ln.k] && (b == 7 || b == bars-1) {
				copy(s[steps-4:], ".xxx")
			}
			sb.Write(s)
		}
		out = append(out, gPerc{strings.Map(func(r rune) rune {
			if r == 'x' {
				return rune(ln.k)
			}
			return '.'
		}, sb.String()), ln.vol})
	}
	if rc.groove != "none" && rc.groove != "organ" {
		out = append(out, gPerc{markAt(bars, steps, 'x', []int{0, 8}), 0.22})
	}
	fxBars := rc.fxBars
	if len(fxBars) == 0 {
		fxBars = []int{2, 10}
	}
	for i := 0; i < len(rc.fx); i++ {
		bs := fxBars
		if len(rc.fx) > 1 { // several sounds: each one in its own bar
			bs = []int{fxBars[i%len(fxBars)]}
		}
		out = append(out, gPerc{markAt(bars, steps, rc.fx[i], bs), 0.55})
	}
	return out
}

// markAt: a pattern for a whole song with one hit of k at the top of each of those bars.
func markAt(bars, steps int, k byte, at []int) string {
	s := []byte(strings.Repeat(".", bars*steps))
	for _, b := range at {
		if b >= 0 && b < bars {
			s[b*steps] = k
		}
	}
	return string(s)
}

// ---- the song ----------------------------------------------------------------------------------

const thBars = 16 // A A' B A'', four bars each

// the mix: the tune on top; the busier the accompaniment, the softer it plays
const thLeadVol = 0.46

// thLeadBoost: the plucked instruments are short and quiet next to the held ones: they play a little louder as a tune
func thLeadBoost(inst string) float64 {
	switch inst {
	case "guitar":
		return 2
	case "banjo", "marimba", "harp":
		return 1.5
	case "mandolin", "celesta", "steelpan", "piano", "epiano", "box":
		return 1.25
	}
	return 1
}

var thCompVol = map[string]float64{
	"pad": 0.16, "halves": 0.18, "oompah": 0.2, "offbeat": 0.18, "stabs": 0.2, "arp8": 0.17, "arp16": 0.12, "strum": 0.17,
	"rumba": 0.15, "pompe": 0.2, "montuno": 0.15, "comp": 0.2, "power": 0.15, "chug": 0.13, "trem": 0.13, "bossa": 0.18,
}

// composeTheme writes a recipe as a genreSong.
func composeTheme(rc thRecipe) genreSong {
	steps, ok := themeScales[rc.mode]
	if !ok {
		panic("themesongs: no mode " + rc.mode)
	}
	pc, ok := themePC[rc.tonic]
	if !ok {
		panic("themesongs: no key " + rc.tonic)
	}
	if _, ok := thRhythms[rc.meter]; !ok {
		panic("themesongs: no metre " + strconv.Itoa(rc.meter))
	}
	k := thKey{pc, steps, rc.mode == "flamenco"}
	scSteps := steps
	if k.majorI { // the major third of the tonic chord belongs to the key too
		scSteps = []int{0, 1, 3, 4, 5, 7, 8, 10}
	}
	sc := scaleDef{rc.tonic + " " + rc.mode, pc, scSteps}
	r := rand.New(rand.NewSource(rc.seed))
	pa, pb := parseProg(rc.progA), parseProg(rc.progB)
	chords := make([]int, 0, thBars)
	for s := 0; s < 4; s++ {
		if s == 2 {
			chords = append(chords, pb...)
		} else {
			chords = append(chords, pa...)
		}
	}
	m := float64(rc.meter)

	// the tune
	leadT := 60 + pc
	if pc < 5 {
		leadT += 12
	}
	leadT += 12 * rc.leadOct
	var leadA, leadB string
	if rc.motif != "" {
		leadA = rc.motif
	} else {
		phA := newPhrase(r, rc.meter, rc.busy)
		start := []int{0, 2, 4}[r.Intn(3)]
		a1 := sing(phA, chords[0:4], start, false, rc.meter)
		a2 := sing(phA, chords[4:8], start, true, rc.meter)
		if rc.swing == 1 {
			a1, a2 = swingNotes(a1), swingNotes(a2)
		}
		leadA = notesText(a1, k, leadT) + " | " + notesText(a2, k, leadT)
	}
	if rc.motifB != "" {
		leadB = rc.motifB
	} else {
		pB := newPhrase(r, rc.meter, rc.busy)
		b := sing(pB, chords[8:12], 2+r.Intn(3), false, rc.meter)
		if rc.swing == 1 {
			b = swingNotes(b)
		}
		leadB = notesText(b, k, leadT)
	}
	var leadLast string
	if rc.motif != "" {
		leadLast = rc.motif
	} else {
		leadLast = strings.SplitN(leadA, " | ", 2)[1] // A'' = A', closing on the tonic
	}
	if rc.motif != "" {
		leadA = rc.motif + " | " + rc.motif
	}
	rest := gRep("R"+gDur(m), 4)
	lead2 := rc.lead2
	if lead2 == "" {
		lead2 = rc.lead
	}
	var tracks []gTrack
	lv, lv2 := thLeadVol*thLeadBoost(rc.lead), thLeadVol*thLeadBoost(lead2)
	if lead2 == rc.lead {
		tracks = append(tracks, gTrack{rc.lead, leadA + " | " + leadB + " | " + leadLast, lv, true})
	} else {
		tracks = append(tracks, gTrack{rc.lead, leadA + " | " + rest + " | " + leadLast, lv, true},
			gTrack{lead2, rest + " | " + rest + " | " + leadB + " | " + rest, lv2, true})
	}

	// the chords and the bass
	compBase := 60 + pc
	if pc >= 7 {
		compBase -= 12
	}
	bassBase := 36 + pc
	if pc >= 8 {
		bassBase -= 12
	}
	voice := func(deg int) []int {
		c := k.chord(deg)
		out := make([]int, 3)
		for i, s := range c {
			x := compBase + s
			for x > compBase+12 {
				x -= 12
			}
			out[i] = x
		}
		sort.Ints(out)
		return out
	}
	rootOf := func(deg int) int {
		x := bassBase + k.semis(deg)
		for x > bassBase+7 {
			x -= 12
		}
		return x
	}
	if rc.comp != "" {
		tracks = append(tracks, gTrack{rc.comp, perBar(thBars, func(i int) string { return compBar(rc.compPat, voice(chords[i]), rc.meter) }), thCompVol[rc.compPat], false})
	}
	if rc.pad != "" {
		tracks = append(tracks, gTrack{rc.pad, perBar(thBars, func(i int) string { return thChordStr(voice(chords[i]), m) }), 0.13, false})
	}
	if rc.bass != "" {
		tracks = append(tracks, gTrack{rc.bass, perBar(thBars, func(i int) string {
			c := k.chord(chords[i])
			r0 := rootOf(chords[i])
			ch := []int{r0, r0 + c[1] - c[0], r0 + c[2] - c[0]}
			return bassBar(rc.bassPat, r0, rootOf(chords[(i+1)%thBars]), ch, rc.meter, sc.has)
		}), 0.45, false})
	}
	wet := rc.wet
	if wet == 0 {
		wet = 0.12
	}
	echo := 0.75
	if rc.meter == 6 {
		echo = 1.5
	}
	return genreSong{bpm: rc.bpm, beats: m * thBars, scale: sc, tracks: tracks,
		perc: grooveLoop(rc, thBars), swing: rc.swing, noRetro: true, echo: echo, fb: 0.25, wet: wet}
}

// ---- the songs of every party ----------------------------------------------------------------------

func themeStyleKey(icon string, i int) string { return "th_" + icon + "_" + strconv.Itoa(i) }

func init() {
	for icon, rs := range themeRecipes {
		for i, rc := range rs {
			genreSongs[themeStyleKey(icon, i)] = composeTheme(rc)
		}
	}
	themeIslandInit() // the island's first song builds on the old score (themesongs_isla.go)
}

// musicIconOf: the key of the themed songs of a level: its icon; the island has none and goes by its title.
func musicIconOf(d *LevelDef) string {
	if d == nil {
		return ""
	}
	if d.Icon != "" {
		return d.Icon
	}
	if strings.EqualFold(d.Title, "ISLA NUBLADA") {
		return "jurassic"
	}
	if strings.EqualFold(d.Title, "EL INFIERNO") { // the secret hell has its own dark songs (hell_music.go)
		return "hell"
	}
	return ""
}

// themePlaylist: the three songs of a party, starting by song start (nil if the party has no themed songs).
func themePlaylist(icon string, start int) []songSpec {
	rs, ok := themeRecipes[icon]
	if !ok {
		return nil
	}
	h := fnv.New32a()
	h.Write([]byte(icon))
	base := int64(h.Sum32()%9000) * 3
	out := make([]songSpec, 0, len(rs))
	for j := range rs {
		i := (start + j) % len(rs)
		key := themeStyleKey(icon, i)
		out = append(out, songSpec{style: key, bpm: genreSongs[key].bpm, seed: base + int64(i), bars: thBars})
	}
	return out
}

// ---- the rotation between games ------------------------------------------------------------------

var (
	themeRng  *rand.Rand
	themeSeed int64                // tests: non-zero = deterministic dice
	themeHist = map[string][]int{} // icon -> the songs that opened the last games there (newest last; session only)
	themeNow  struct {
		on          bool
		icon, title string
		start       int
	}
)

func themeDice() *rand.Rand {
	if themeRng == nil {
		sd := themeSeed
		if sd == 0 {
			sd = time.Now().UnixNano()
		}
		themeRng = rand.New(rand.NewSource(sd))
	}
	return themeRng
}

// themeReseed: tests. The dice again with that seed and no memory.
func themeReseed(seed int64) { themeSeed, themeRng, themeHist = seed, nil, map[string][]int{} }

// themeRoll: the song that opens a new game of that party: never the one that opened the last game, and if the
// other two are free, the one heard longest ago is a little more likely.
func themeRoll(r *rand.Rand, icon string, n int) int {
	h := themeHist[icon]
	if len(h) == 0 || n < 2 {
		return r.Intn(n)
	}
	last := h[len(h)-1]
	var cand []int
	for i := 0; i < n; i++ {
		if i != last {
			cand = append(cand, i)
		}
	}
	if len(h) >= 2 && len(cand) == 2 && r.Float64() < 0.7 {
		prev := h[len(h)-2]
		for _, c := range cand {
			if c != prev {
				return c // the one not heard in the last two games
			}
		}
	}
	return cand[r.Intn(len(cand))]
}

// themeMusicReset: loadLevel (from partyStyleReset), after the level is built. Own dice; g.rng is not touched.
func (g *Game) themeMusicReset() {
	themeNow.on = false
	if g.lvl == nil {
		return
	}
	icon := musicIconOf(g.lvl.Def)
	rs, ok := themeRecipes[icon]
	if !ok {
		return
	}
	start := themeRoll(themeDice(), icon, len(rs))
	if f := *themeSongF; f >= 1 && f <= len(rs) {
		start = f - 1
	}
	h := append(themeHist[icon], start)
	if len(h) > 4 {
		h = h[len(h)-4:]
	}
	themeHist[icon] = h
	themeNow.on, themeNow.icon, themeNow.title, themeNow.start = true, icon, g.lvl.Def.Title, start
}

// themePartyPlaylist: the themed songs of the party being played, in the order of today (nil if it has none).
func (g *Game) themePartyPlaylist() []songSpec {
	if g.lvl == nil {
		return nil
	}
	icon := musicIconOf(g.lvl.Def)
	start := 0
	if themeNow.on && themeNow.icon == icon && themeNow.title == g.lvl.Def.Title {
		start = themeNow.start
	}
	return themePlaylist(icon, start)
}

// themeGenreInfo: the tempo range of a themed song, for the tests of every song of the engine (genres_test.go).
func themeGenreInfo(style string) (genreInfo, bool) {
	gs, ok := genreSongs[style]
	if !ok || !strings.HasPrefix(style, "th_") {
		return genreInfo{}, false
	}
	return genreInfo{id: style, bpm: gs.bpm, lo: gs.bpm - 1, hi: gs.bpm + 1}, true
}

// themeSongName: the name of a themed song style ("" if it is not one).
func themeSongName(style string) string {
	if !strings.HasPrefix(style, "th_") {
		return ""
	}
	i := strings.LastIndex(style, "_")
	n, err := strconv.Atoi(style[i+1:])
	if err != nil {
		return ""
	}
	rs := themeRecipes[style[3:i]]
	if n < 0 || n >= len(rs) {
		return ""
	}
	return rs[n].name
}
