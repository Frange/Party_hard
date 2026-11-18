package main

import (
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// Instruments and percussion of the THEMED songs (themesongs.go, v1.7.0): the accordion of Paris, the mandolin of
// Italy, the tuba of the Oktoberfezt, the organ of the cemetery and of the hockey rink, a choir for the island, a banjo
// and a slide guitar for the Nashcar, a theremin for the space station... and one-shot sounds that the songs drop now and
// then (a siren in the police station, a distant roar on the island, a church bell, a train whistle, slot machine
// dings, storks clattering in Alcalá). All synthesised here: no recordings. Every sample is built once at start (init),
// so the background threads that render the songs only read them.
// ---------------------------------------------------------------------------

// harmSum is sum(w[k] * sin((k+1)*ph)) with the rotation recurrence (one sin and one cos per sample).
func harmSum(ph float64, w []float64) float64 {
	s1, c := math.Sincos(ph)
	c2 := 2 * c
	prev, cur := 0.0, s1
	v := s1 * w[0]
	for k := 1; k < len(w); k++ {
		prev, cur = cur, c2*cur-prev
		v += cur * w[k]
	}
	return v
}

// formantWeights: the harmonics of a sung "aah" (formants near 730, 1090 and 2440 Hz) for a note of frequency f.
func formantWeights(f float64) []float64 {
	n := int(3600 / f)
	if n < 3 {
		n = 3
	}
	if n > 24 {
		n = 24
	}
	w := make([]float64, n)
	for k := range w {
		h := f * float64(k+1)
		g := 0.25 / float64(k+1)
		for _, fm := range [][2]float64{{730, 1}, {1090, 0.55}, {2440, 0.22}} {
			d := (h - fm[0]) / (fm[0] * 0.18)
			g += fm[1] * math.Exp(-d*d)
		}
		w[k] = g
	}
	return w
}

func init() {
	// accordion (musette): two reeds slightly out of tune with each other, the beating that makes it French
	accW := []float64{1, 0.55, 0.42, 0.3, 0.22, 0.14, 0.09, 0.05}
	instruments["accordion"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.08) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			v := harmSum(2*math.Pi*f*0.9965*t, accW) + harmSum(2*math.Pi*f*1.0035*t, accW)
			out[i] = v * 0.22 * envAR(t, dur, 0.025, 0.06) * vol
		}
		return out
	}}
	// mandolin: a bright double course, plucked and quick to fade (the tremolo is written as repeated notes)
	instruments["mandolin"] = instrument{play: func(f, dur, vol float64) []float64 {
		n := int(math.Min(dur+0.25, 0.9) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			var v float64
			for _, d := range []float64{0.998, 1.002} {
				ph := 2 * math.Pi * f * d * t
				v += math.Sin(ph)*math.Exp(-5*t) + 0.5*math.Sin(2*ph)*math.Exp(-9*t) + 0.3*math.Sin(3*ph)*math.Exp(-14*t) + 0.15*math.Sin(5*ph)*math.Exp(-22*t)
			}
			out[i] = v * 0.45 * math.Min(1, t/0.0015) * smooth01(float64(n-i)/(0.05*sampleRate)) * vol
		}
		return out
	}}
	// organ: drawbars (16', 8', 4', 2 2/3', 2') with a slow rotary wobble
	orgW := []float64{1, 0.8, 0.45, 0.6, 0.25, 0.35, 0.1, 0.2}
	instruments["organ"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.12) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			wob := 1 + 0.0018*math.Sin(2*math.Pi*6.2*t)
			v := harmSum(math.Pi*f*t*wob, orgW) // the series starts one octave below the note (16')
			out[i] = v * 0.24 * (0.9 + 0.1*math.Sin(2*math.Pi*6.2*t)) * envAR(t, dur, 0.012, 0.08) * vol
		}
		return out
	}}
	// choir: three voices on a sung "aah", a slow swell and a gentle vibrato
	instruments["choir"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.45) * sampleRate)
		out := make([]float64, n)
		w := formantWeights(f)
		for i := range out {
			t := float64(i) / sampleRate
			var v float64
			for j, d := range []float64{0.994, 1, 1.006} {
				vib := 1 + 0.005*math.Sin(2*math.Pi*(4.6+0.4*float64(j))*t+float64(j))*smooth01(t/0.5)
				v += harmSum(2*math.Pi*f*d*t*vib, w)
			}
			out[i] = v * 0.16 * envAR(t, dur+0.2, 0.22, 0.4) * vol
		}
		return out
	}}
	// tuba: round low brass, short and bouncy (the oom of the oom-pah)
	tubaW := []float64{1, 0.6, 0.32, 0.15, 0.06}
	instruments["tuba"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.08) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			out[i] = harmSum(2*math.Pi*f*t, tubaW) * 0.5 * envAR(t, dur*0.85, 0.03, 0.07) * (0.75 + 0.25*math.Exp(-5*t)) * vol
		}
		return out
	}}
	// clarinet: the odd harmonics of a cylinder, warm and woody
	clW := []float64{1, 0.04, 0.38, 0.03, 0.2, 0.02, 0.1, 0.01, 0.05}
	instruments["clarinet"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.1) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			vib := 1 + 0.003*math.Sin(2*math.Pi*5*t)*smooth01((t-0.2)/0.3)
			out[i] = harmSum(2*math.Pi*f*t*vib, clW) * 0.55 * envAR(t, dur, 0.03, 0.07) * vol
		}
		return out
	}}
	// sax: a reedy brass with a little growl
	saxW := []float64{1, 0.85, 0.7, 0.5, 0.42, 0.28, 0.18, 0.1}
	instruments["sax"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.1) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			vib := 1 + 0.005*math.Sin(2*math.Pi*5.4*t)*smooth01((t-0.15)/0.3)
			growl := 1 + 0.08*math.Sin(2*math.Pi*31*t)*math.Exp(-6*t)
			out[i] = math.Tanh(1.3*harmSum(2*math.Pi*f*t*vib, saxW)*growl) * 0.42 * envAR(t, dur, 0.035, 0.08) * vol
		}
		return out
	}}
	// banjo: a twangy, very bright pluck with a fast decay
	instruments["banjo"] = instrument{play: func(f, dur, vol float64) []float64 {
		n := int(0.6 * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			ph := 2 * math.Pi * f * t
			v := math.Sin(ph)*math.Exp(-7*t) + 0.7*math.Sin(2*ph)*math.Exp(-10*t) + 0.5*math.Sin(3*ph)*math.Exp(-14*t) + 0.35*math.Sin(4*ph)*math.Exp(-18*t) + 0.2*math.Sin(6*ph)*math.Exp(-26*t)
			out[i] = v * 0.4 * math.Min(1, t/0.001) * smooth01(float64(n-i)/(0.05*sampleRate)) * vol
		}
		return out
	}}
	// slide guitar: an overdriven note that slides up into its pitch
	instruments["slide"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.1) * sampleRate)
		out := make([]float64, n)
		ph := 0.0
		for i := range out {
			t := float64(i) / sampleRate
			ff := f * (1 - 0.055*math.Exp(-t*11)) * (1 + 0.004*math.Sin(2*math.Pi*5.5*t)*smooth01((t-0.2)/0.3))
			ph += 2 * math.Pi * ff / sampleRate
			out[i] = math.Tanh(2*sawSum(ph, 6)) * 0.5 * envAR(t, dur, 0.01, 0.08) * vol
		}
		return out
	}}
	// theremin: a pure sine with a wide, slow vibrato (the old flying-saucer films)
	instruments["theremin"] = instrument{sustain: true, play: func(f, dur, vol float64) []float64 {
		n := int((dur + 0.15) * sampleRate)
		out := make([]float64, n)
		ph := 0.0
		for i := range out {
			t := float64(i) / sampleRate
			ff := f * (1 + 0.012*math.Sin(2*math.Pi*5.8*t)*smooth01(t/0.25)) * (1 - 0.03*math.Exp(-t*14))
			ph += 2 * math.Pi * ff / sampleRate
			out[i] = (math.Sin(ph) + 0.08*math.Sin(2*ph)) * 0.75 * envAR(t, dur+0.05, 0.06, 0.12) * vol
		}
		return out
	}}
	// steel pan: a bright metal note (the fundamental, its octave and a touch of the twelfth)
	instruments["steelpan"] = instrument{play: func(f, dur, vol float64) []float64 {
		n := int(1.0 * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			ph := 2 * math.Pi * f * t
			v := math.Sin(ph)*math.Exp(-3.5*t) + 0.55*math.Sin(2*ph)*math.Exp(-5*t) + 0.2*math.Sin(3.01*ph)*math.Exp(-9*t)
			out[i] = v * 0.6 * smooth01(t/0.004) * smooth01(float64(n-i)/(0.1*sampleRate)) * vol
		}
		return out
	}}
	// electric piano: a soft tine with a bell on top that fades first
	instruments["epiano"] = instrument{play: func(f, dur, vol float64) []float64 {
		n := int(math.Min(dur+0.6, 2.0) * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			ph := 2 * math.Pi * f * t
			v := math.Sin(ph+1.2*math.Exp(-5*t)*math.Sin(ph*1)) * math.Exp(-1.6*t)
			v += 0.25 * math.Sin(7*ph) * math.Exp(-12*t)
			out[i] = v * 0.7 * math.Min(1, t/0.002) * relEnv(t, dur, 0.3) * (0.85 + 0.15*math.Sin(2*math.Pi*4.5*t)) * vol
		}
		return out
	}}
	// tubular bell: inharmonic partials and a long ring
	instruments["bell"] = instrument{play: func(f, dur, vol float64) []float64 {
		n := int(2.4 * sampleRate)
		out := make([]float64, n)
		for i := range out {
			t := float64(i) / sampleRate
			ph := 2 * math.Pi * f * t
			v := math.Sin(ph)*math.Exp(-1.4*t) + 0.5*math.Sin(2.76*ph)*math.Exp(-2.6*t) + 0.3*math.Sin(5.4*ph)*math.Exp(-4.5*t) + 0.25*math.Sin(0.5*ph)*math.Exp(-1*t)
			out[i] = v * 0.5 * math.Min(1, t/0.002) * smooth01(float64(n-i)/(0.3*sampleRate)) * vol
		}
		return out
	}}

	// ---- one-shot percussion and sound effects of the themed songs (new letters of the kit, genres.go) ----
	themeKit := map[byte][]float64{
		'b': drumTone(0.18, 420, 320, 22, 0),   // bongo / conga
		'l': drumTone(0.3, 190, 160, 11, 0),    // log drum
		'q': jingle(0.16, 51, 0.45),            // tambourine
		'Q': castanets(),                       // castanets
		'v': cowbell(),                         // cowbell
		'B': bellHit(196, 3.0, 0.8),            // church bell
		'H': shipBell(),                        // ship's bell, two strokes
		'D': slotDings(),                       // slot machine: a little cascade of dings
		'S': sirenWhoop(),                      // police siren, one whoop up and down
		'R': distantRoar(),                     // a dinosaur roar far away in the jungle
		'Y': birdCalls(),                       // tropical birds
		'W': trainWhistle(),                    // a steam whistle
		'E': engineRev(),                       // an engine revving past
		'A': airHorn(),                         // the goal horn of the rink / stadium
		'Z': storkClatter(),                    // storks clattering their beaks on the bell tower (Alcalá)
		'U': spaceSweep(),                      // a flying-saucer sweep
		'O': crowdCheer(),                      // a crowd cheering
		'G': drumTone(0.5, 70, 52, 4.5, 0.004), // a big taiko / war drum
	}
	for k, s := range themeKit {
		kitCache[k] = s
	}
}

// drumTone: a pitched drum hit that falls from f0 to f1; noise adds a skin slap.
func drumTone(secs, f0, f1, dec, noiseAmt float64) []float64 {
	out := make([]float64, int(secs*sampleRate))
	r := rand.New(rand.NewSource(int64(f0)))
	ph := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		ph += 2 * math.Pi * (f1 + (f0-f1)*math.Exp(-t*40)) / sampleRate
		v := math.Sin(ph) * math.Exp(-dec*t)
		if noiseAmt > 0 {
			v += (r.Float64()*2 - 1) * noiseAmt * 60 * math.Exp(-60*t)
		}
		out[i] = v * 0.85 * math.Min(1, t/0.001)
	}
	return out
}

// jingle: high noise with metallic rings (tambourine, sleigh bells).
func jingle(secs float64, seed int64, vol float64) []float64 {
	n := int(secs * sampleRate)
	r := rand.New(rand.NewSource(seed))
	raw := make([]float64, n)
	for i := range raw {
		raw[i] = r.Float64()*2 - 1
	}
	lo := lowpass(raw, 4)
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / sampleRate
		ring := 0.3*math.Sin(2*math.Pi*6200*t) + 0.25*math.Sin(2*math.Pi*7900*t) + 0.2*math.Sin(2*math.Pi*9300*t)
		out[i] = ((raw[i]-lo[i])*0.8 + ring*0.5) * smooth01(t/0.004) * math.Exp(-22*t) * vol
	}
	return out
}

func castanets() []float64 {
	out := make([]float64, int(0.09*sampleRate))
	for i := range out {
		t := float64(i) / sampleRate
		v := math.Sin(2*math.Pi*2300*t)*math.Exp(-90*t) + 0.4*math.Sin(2*math.Pi*3400*t)*math.Exp(-120*t)
		if t > 0.018 { // the second shell, a moment later
			t2 := t - 0.018
			v += 0.7 * (math.Sin(2*math.Pi*2500*t2)*math.Exp(-100*t2) + 0.3*math.Sin(2*math.Pi*3600*t2)*math.Exp(-130*t2))
		}
		out[i] = v * 0.8
	}
	return out
}

func cowbell() []float64 {
	out := make([]float64, int(0.35*sampleRate))
	for i := range out {
		t := float64(i) / sampleRate
		a := math.Sin(2*math.Pi*562*t) + math.Sin(2*math.Pi*845*t)
		out[i] = math.Tanh(1.5*a) * 0.45 * math.Exp(-11*t) * math.Min(1, t/0.001)
	}
	return out
}

func bellHit(f, secs, vol float64) []float64 {
	out := make([]float64, int(secs*sampleRate))
	for i := range out {
		t := float64(i) / sampleRate
		ph := 2 * math.Pi * f * t
		v := 0.6*math.Sin(0.5*ph)*math.Exp(-0.9*t) + math.Sin(ph)*math.Exp(-1.3*t) + 0.6*math.Sin(1.19*ph)*math.Exp(-1.8*t) +
			0.45*math.Sin(1.5*ph)*math.Exp(-2.2*t) + 0.35*math.Sin(2.0*ph)*math.Exp(-2.6*t) + 0.2*math.Sin(2.74*ph)*math.Exp(-3.5*t)
		out[i] = v * 0.42 * vol * math.Min(1, t/0.002) * smooth01(float64(len(out)-i)/(0.4*sampleRate))
	}
	return out
}

func shipBell() []float64 {
	a := bellHit(880, 1.6, 0.5)
	out := make([]float64, int(1.9*sampleRate))
	copy(out, a)
	off := int(0.28 * sampleRate)
	for i, v := range a {
		if off+i < len(out) {
			out[off+i] += v
		}
	}
	return out
}

func slotDings() []float64 {
	out := make([]float64, int(1.2*sampleRate))
	for j, f := range []float64{1568, 1976, 2349, 3136} {
		at := int(float64(j) * 0.09 * sampleRate)
		for i := 0; at+i < len(out); i++ {
			t := float64(i) / sampleRate
			out[at+i] += (math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(2*math.Pi*f*2.7*t)*math.Exp(-8*t)) * math.Exp(-5*t) * 0.3 * math.Min(1, t/0.001)
		}
	}
	return out
}

func sirenWhoop() []float64 {
	secs := 1.8
	out := make([]float64, int(secs*sampleRate))
	ph := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		f := 620 + 380*math.Sin(math.Pi*t/secs)
		ph += 2 * math.Pi * f / sampleRate
		v := math.Sin(ph) + 0.3*math.Sin(2*ph) + 0.12*math.Sin(3*ph)
		out[i] = v * 0.32 * smooth01(t/0.08) * smooth01((secs-t)/0.25)
	}
	return out
}

// distantRoar: a low growl through a low pass with a long tail, far away (it must not sound like a jump scare).
func distantRoar() []float64 {
	secs := 2.6
	n := int(secs * sampleRate)
	r := rand.New(rand.NewSource(77))
	raw := make([]float64, n)
	for i := range raw {
		raw[i] = r.Float64()*2 - 1
	}
	noise := lowpass(lowpass(raw, 18), 10)
	out := make([]float64, n)
	ph := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		f := 72 + 30*math.Sin(math.Pi*math.Min(t/1.7, 1)) - 12*t
		ph += 2 * math.Pi * f / sampleRate
		rough := 1 + 0.6*math.Sin(2*math.Pi*23*t)
		env := smooth01(t/0.35) * math.Exp(-1.1*math.Max(0, t-0.9))
		v := math.Tanh(2.2*sawSum(ph, 5))*0.5*rough + noise[i]*4*rough
		out[i] = v * env * 0.5 * smooth01(float64(n-i)/(0.3*sampleRate))
	}
	return lowpass(out, 6)
}

func birdCalls() []float64 {
	out := make([]float64, int(1.4*sampleRate))
	calls := [][4]float64{{0, 2600, 3900, 0.09}, {0.13, 2700, 4100, 0.08}, {0.5, 3400, 2300, 0.18}, {0.9, 2900, 4300, 0.06}, {1.0, 2900, 4300, 0.06}}
	for _, c := range calls {
		at := int(c[0] * sampleRate)
		ph := 0.0
		for i := 0; i < int(c[3]*sampleRate) && at+i < len(out); i++ {
			t := float64(i) / sampleRate
			f := c[1] + (c[2]-c[1])*t/c[3]
			ph += 2 * math.Pi * f / sampleRate
			out[at+i] += math.Sin(ph) * 0.25 * math.Sin(math.Pi*t/c[3])
		}
	}
	return out
}

func trainWhistle() []float64 {
	secs := 1.5
	n := int(secs * sampleRate)
	r := rand.New(rand.NewSource(9))
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / sampleRate
		var v float64
		for _, f := range []float64{466, 587, 698} { // a sad minor-ish chord, like the old steam whistles
			v += math.Sin(2*math.Pi*f*t) + 0.25*math.Sin(4*math.Pi*f*t)
		}
		v += (r.Float64()*2 - 1) * 0.35
		out[i] = v * 0.18 * smooth01(t/0.12) * smooth01((secs-t)/0.3)
	}
	return lowpass(out, 3)
}

func engineRev() []float64 {
	secs := 1.6
	n := int(secs * sampleRate)
	out := make([]float64, n)
	ph := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		f := 55 + 75*smooth01(t/1.1)
		ph += 2 * math.Pi * f / sampleRate
		v := math.Tanh(2.5 * sawSum(ph, 8))
		out[i] = v * 0.3 * smooth01(t/0.15) * smooth01((secs-t)/0.4) * (1 + 0.3*math.Sin(2*math.Pi*f/2*t))
	}
	return lowpass(out, 4)
}

func airHorn() []float64 {
	secs := 1.4
	out := make([]float64, int(secs*sampleRate))
	for i := range out {
		t := float64(i) / sampleRate
		var v float64
		for _, f := range []float64{116.5, 146.8, 174.6} {
			v += sawSum(2*math.Pi*f*t, 10)
		}
		out[i] = math.Tanh(0.9*v) * 0.35 * smooth01(t/0.05) * smooth01((secs-t)/0.2)
	}
	return lowpass(out, 3)
}

func storkClatter() []float64 {
	out := make([]float64, int(1.0*sampleRate))
	for j := 0; j < 14; j++ {
		at := int((0.05 + float64(j)*0.055) * sampleRate)
		for i := 0; i < int(0.03*sampleRate) && at+i < len(out); i++ {
			t := float64(i) / sampleRate
			out[at+i] += math.Sin(2*math.Pi*1450*t) * math.Exp(-140*t) * 0.5 * (1 - float64(j)/20)
		}
	}
	return out
}

func spaceSweep() []float64 {
	secs := 1.6
	out := make([]float64, int(secs*sampleRate))
	ph := 0.0
	for i := range out {
		t := float64(i) / sampleRate
		f := 300 + 900*t/secs + 120*math.Sin(2*math.Pi*7*t)
		ph += 2 * math.Pi * f / sampleRate
		out[i] = math.Sin(ph) * 0.25 * smooth01(t/0.1) * smooth01((secs-t)/0.4)
	}
	return out
}

func crowdCheer() []float64 {
	secs := 2.0
	n := int(secs * sampleRate)
	r := rand.New(rand.NewSource(31))
	raw := make([]float64, n)
	for i := range raw {
		raw[i] = r.Float64()*2 - 1
	}
	band := lowpass(raw, 3)
	low := lowpass(band, 14)
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / sampleRate
		out[i] = (band[i] - low[i]) * 1.4 * smooth01(t/0.4) * smooth01((secs-t)/0.7) * (0.8 + 0.2*math.Sin(2*math.Pi*3*t))
	}
	return out
}
