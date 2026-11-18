package main

import "strings"

// ---------------------------------------------------------------------------
// The secret island's first themed song (v1.7.0): the old score of the island (genres.go, "isla": the noble horn theme,
// strings, harp, celesta, the dark ostinato of the danger) with what the user missed: a choir on the chords, tribal
// drums (log drums, bongos, a war drum in the danger), tropical birds in the wonder and a dinosaur roaring FAR away when
// the danger comes. All of it original and synthesised (themesongs_inst.go). The other two island songs (themesongs_data.go)
// open with the same leitmotif: the jungle (flute, marimba, drums, choir) and the stampede (6/8, horns, strings, choir).
// ---------------------------------------------------------------------------

func themeIslandInit() {
	base, ok := genreSongs["isla"]
	if !ok {
		return
	}
	gs := base
	gs.tracks = append([]gTrack{}, base.tracks...)
	gs.perc = append([]gPerc{}, base.perc...)
	// the horn's leitmotif a little more in front than in the old mix
	for i := range gs.tracks {
		if gs.tracks[i].inst == "horn" {
			gs.tracks[i].vol *= 1.4
		}
	}
	// the choir sings the chords of the strings, softly
	for _, tr := range base.tracks {
		if tr.inst == "strings" {
			gs.tracks = append(gs.tracks, gTrack{"choir", tr.notes, 0.16, false})
			break
		}
	}
	// 16 bars of 16 steps: wonder (0-7), danger (8-11), the theme again (12-15)
	bars := func(f func(b int) string) string {
		var sb strings.Builder
		for b := 0; b < 16; b++ {
			s := f(b)
			if len(s) != 16 {
				panic("themesongs_isla: a bar of " + s)
			}
			sb.WriteString(s)
		}
		return sb.String()
	}
	quiet := dots(16)
	danger := func(b int) bool { return b >= 8 && b <= 11 }
	gs.perc = append(gs.perc,
		gPerc{bars(func(b int) string { // log drums: a lazy pattern in the wonder, a running one in the danger
			if danger(b) {
				return "l.l.l..l.l.l..l."
			}
			return "..l.....l..l...."
		}), 0.3},
		gPerc{bars(func(b int) string { // bongos answering
			if danger(b) {
				return quiet
			}
			return "......b.....b.b."
		}), 0.2},
		gPerc{bars(func(b int) string { // the war drum: the footsteps of something big
			switch {
			case danger(b):
				return "G.......G...G..."
			case b == 12:
				return "G..............."
			}
			return quiet
		}), 0.5},
		gPerc{bars(func(b int) string { // a shaker in the wonder
			if danger(b) {
				return quiet
			}
			return "s.s.s.s.s.s.s.s."
		}), 0.07},
		gPerc{bars(func(b int) string { // birds in the wonder
			switch b {
			case 1, 5:
				return "....Y..........."
			case 13:
				return "........Y......."
			}
			return quiet
		}), 0.35},
		gPerc{bars(func(b int) string { // the roar, far away, as the danger comes and once more inside it
			switch b {
			case 8:
				return "R..............."
			case 11:
				return "........R......."
			}
			return quiet
		}), 0.5},
	)
	genreSongs[themeStyleKey("jurassic", 0)] = gs
}
