package main

import (
	"image/color"
	"math"
	"testing"
)

// lsSample: what the lighting pass does to one point of a level, in the model of lightsoft.go (the GPU pass can not be
// read back in a test). old = the pass before v1.7.0 (added, sharp (1-d)^2, x0.6, radius x1.6, no cap).
type lsStats struct {
	n, white, glare int
	add, maxAdd     float64
}

// lsLights: the static light sources of a level as drawLighting builds them (lamps, glows at full pulse, the light of
// the music style on each dance floor with the brightest style colour, the disco spots at their brightest).
func lsLights(def *LevelDef) []lightSrc {
	var out []lightSrc
	for _, p := range def.Props {
		k := propKinds[p.Kind]
		if k == nil || !k.Light {
			continue
		}
		r, col := 110.0, color.RGBA{150, 118, 52, 120}
		if k.LightR > 0 {
			r, col = k.LightR, k.LightC
		}
		out = append(out, lightSrc{Vec{p.X, p.Y - 44}, r, col, 0.95})
	}
	for _, gl := range def.Glows {
		out = append(out, lightSrc{gl.Pos, gl.R, gl.Col, 0.8})
	}
	for _, d := range def.Dance {
		r := math.Min(90, math.Max(40, math.Min(d.W, d.H)*0.9))
		out = append(out, lightSrc{d.Center(), r, color.RGBA{0xff / 2, 0x70 / 2, 0xd0 / 2, 110}, 0.45}) // pop pink, the brightest
		if def.Disco {
			for i := 0; i < 3; i++ {
				out = append(out, lightSrc{d.Center(), 70, color.RGBA{0xff / 3, 0x20 / 3, 0x90 / 3, 90}, 0.5})
			}
		}
	}
	return out
}

// lsBase: the colour under (x, y) before the lights: the floor there (its average), under the night layer.
func lsBase(def *LevelDef, x, y float64, avg map[string]color.RGBA) (color.RGBA, bool) {
	var fc color.RGBA
	found := false
	indoor := false
	for _, f := range def.Floors {
		if f.R.Has(x, y) {
			c, ok := avg[f.Kind]
			if !ok {
				c, ok = floorAvg(f.Kind)
				if !ok {
					c = rgb(0x707070) // a painted backdrop: a mid grey
				}
				avg[f.Kind] = c
			}
			fc, found, indoor = c, true, floorIndoor(f.Kind)
		}
	}
	if !found {
		return fc, false
	}
	aOut, aIn := nightAlphas(def)
	if indoor {
		return overNight(fc, def, aIn), true
	}
	return overNight(fc, def, aOut), true
}

func lsMeasure(def *LevelDef, old bool) lsStats {
	lights := lsLights(def)
	avg := map[string]color.RGBA{}
	var st lsStats
	for y := 2.0; y < def.H; y += 4 {
		for x := 2.0; x < def.W; x += 4 {
			base, ok := lsBase(def, x, y, avg)
			if !ok {
				continue
			}
			var L [3]float64
			for _, ls := range lights {
				var r, a float64
				var c color.RGBA
				if old {
					r = ls.r * 1.6
					d := math.Hypot(x-ls.pos.X, y-ls.pos.Y) / r
					if d >= 1 {
						continue
					}
					a = (1 - d) * (1 - d)
					c = scaleRGBA(ls.col, 0.6)
				} else {
					r = ls.r * glowLevelR
					d := math.Hypot(x-ls.pos.X, y-ls.pos.Y) / r
					a = softGlowA(d)
					c = softGlowCol(ls.col)
				}
				L[0] += a * float64(c.R)
				L[1] += a * float64(c.G)
				L[2] += a * float64(c.B)
			}
			b := [3]float64{float64(base.R), float64(base.G), float64(base.B)}
			var o [3]float64
			for i := range o {
				if old {
					o[i] = math.Min(255, b[i]+L[i])
				} else {
					l := math.Min(L[i], glowBufCap)
					o[i] = l + b[i]*(1-l/255)
				}
			}
			lb := 0.299*b[0] + 0.587*b[1] + 0.114*b[2]
			lo := 0.299*o[0] + 0.587*o[1] + 0.114*o[2]
			st.n++
			st.add += lo - lb
			st.maxAdd = math.Max(st.maxAdd, lo-lb)
			if math.Min(o[0], math.Min(o[1], o[2])) >= 225 {
				st.white++
			}
			if lo >= 200 && lo-lb > 25 { // a light that pushed the floor to glare
				st.glare++
			}
		}
	}
	if st.n > 0 {
		st.add /= float64(st.n)
	}
	return st
}

// TestSoftLightsEveryScreen: in every screen of the game (the 25 parties of the list, the retired ones, the secret
// island), the lights of the level (lamps, neons, stages, dance floors, the light of the music style) never turn a
// point of the floor near-white nor push it to glare, lift the floor on average by little and at most by
// lsMaxAdd luma. Before v1.7.0 MIAMI BEACH, LAS VEGAS and the discos burned whole areas (the log prints both).
func TestSoftLightsEveryScreen(t *testing.T) {
	const (
		lsMaxMean = 16.0 // mean luma added over the floor
		lsMaxAdd  = 80.0 // the most a light can add to one point (glowBufCap)
	)
	defs := builtinLevels()
	defs = append(defs, jurassicLevel())
	for _, def := range defs {
		o, n := lsMeasure(def, true), lsMeasure(def, false)
		if n.n == 0 {
			t.Errorf("%s: no floor sampled", def.Title)
			continue
		}
		pct := func(k, n int) float64 { return 100 * float64(k) / float64(n) }
		t.Logf("%-26s mean +%5.1f -> +%5.1f  max +%5.1f -> +%5.1f  white %5.2f%% -> %5.2f%%  glare %5.2f%% -> %5.2f%%",
			def.Title, o.add, n.add, o.maxAdd, n.maxAdd, pct(o.white, o.n), pct(n.white, n.n), pct(o.glare, o.n), pct(n.glare, n.n))
		if n.white > 0 {
			t.Errorf("%s: %d points of the floor turned near-white by the lights", def.Title, n.white)
		}
		if g := pct(n.glare, n.n); g > 0.5 {
			t.Errorf("%s: %.2f%% of the floor pushed to glare by the lights (want <= 0.5%%)", def.Title, g)
		}
		if n.add > lsMaxMean {
			t.Errorf("%s: the lights lift the floor by %.1f luma on average (want <= %.0f)", def.Title, n.add, lsMaxMean)
		}
		if n.maxAdd > lsMaxAdd+0.5 {
			t.Errorf("%s: a light adds %.1f luma to one point (want <= %.0f)", def.Title, n.maxAdd, lsMaxAdd)
		}
		// softer than before everywhere, though wider. Where the lights barely touch the floor (mean luma under 6, e.g. the
		// oval of NASHCAR, whose lower stands became street so the sampled floor changed) a hair of mean is only the area
		// average moving, so there the PEAK must be at least a quarter lower instead.
		if n.add > o.add*0.95+0.3 && !(n.add <= 6 && n.maxAdd <= o.maxAdd*0.75) {
			t.Errorf("%s: not softer than before (mean %.1f -> %.1f)", def.Title, o.add, n.add)
		}
	}
}

// TestSoftGlowShape: one knob, one cap, a wide flat-topped falloff, and the screen blend never reaches white.
func TestSoftGlowShape(t *testing.T) {
	if glowGain <= 0 || glowGain > 0.6 {
		t.Errorf("glowGain %.2f: want a soft gain in (0, 0.6]", glowGain)
	}
	for _, c := range []color.RGBA{{255, 255, 255, 255}, {255, 70, 180, 120}, {60, 200, 230, 80}, {255, 210, 70, 80}, {10, 10, 10, 10}} {
		s := softGlowCol(c)
		if m := max(s.R, s.G, s.B); m > glowChanCap {
			t.Errorf("softGlowCol(%v) = %v: channel %d > cap %d", c, s, m, glowChanCap)
		}
		// the hue is kept: the ratios of the channels do not change (within rounding)
		if c.R > 100 && c.G > 0 && math.Abs(float64(s.G)/float64(s.R)-float64(c.G)/float64(c.R)) > 0.05 {
			t.Errorf("softGlowCol(%v) = %v: the hue moved", c, s)
		}
	}
	if softGlowA(0) != 1 || softGlowA(1) != 0 || softGlowA(1.2) != 0 {
		t.Error("softGlowA: want 1 at the centre and 0 from the edge on")
	}
	prev := 1.0
	for d := 0.05; d < 1; d += 0.05 {
		a := softGlowA(d)
		if a > prev {
			t.Errorf("softGlowA not decreasing at %.2f", d)
		}
		prev = a
	}
	// flat top (no hot point) and wide: at a quarter of the radius it still has most of its light, at half a good part
	if a := softGlowA(0.25); a < 0.75 {
		t.Errorf("softGlowA(0.25) = %.2f: the centre is a sharp spot", a)
	}
	if a := softGlowA(0.5); a < 0.3 {
		t.Errorf("softGlowA(0.5) = %.2f: the light is not wide", a)
	}
	// ten full lights over a white-ish floor: the screen of the clamped sum stays off white
	base := 180.0
	l := math.Min(10*glowChanCap, glowBufCap)
	if o := l + base*(1-l/255); o >= 235 {
		t.Errorf("ten lights over a %v floor reach %.0f", base, o)
	}
	if glowLevelR < 1.6 {
		t.Errorf("glowLevelR %.2f: the lights must stay at least as wide as before (1.6)", glowLevelR)
	}
}

// TestFloorStyleNeverGlares: no cell of any dance floor style (and of the police palette) is brighter than floorLumCap.
func TestFloorStyleNeverGlares(t *testing.T) {
	for _, icon := range []string{"house", "festival", "beach"} {
		for _, st := range floorStyles {
			fx := &floorFX{style: st, icon: icon}
			fx.build()
			for i := range fx.rgbs {
				for _, c := range fx.rgbs[i] {
					if l := lum255(c); l > floorLumCap+0.5 {
						t.Errorf("%s/%s: cell %v luma %.0f > %d", icon, st, c, l, floorLumCap)
					}
				}
			}
		}
	}
	if c := capLum(color.RGBA{240, 240, 250, 255}, 150); lum255(c) > 150.5 || c.A != 255 {
		t.Errorf("capLum: %v", c)
	}
}

// TestCharGlowCaps: the halo of a character (cops of every type, guards, killers, every ranger suit) is visible but
// capped: the same peak for all types, hue kept, no channel above charGlowPeak, and not as hot as nothing at all.
func TestCharGlowCaps(t *testing.T) {
	cols := []color.RGBA{{35, 100, 255, 40}, {184, 66, 245, 44}, {60, 200, 70, 44}, {255, 202, 38, 44}, {90, 230, 150, 28},
		{230, 140, 30, 42}, {220, 20, 20, 48}, {220, 30, 30, 46}, {150, 150, 170, 46}}
	for _, c := range cols {
		o := charGlowCol(c)
		m := max(o.R, o.G, o.B)
		if m > charGlowPeak || m < charGlowPeak-2 {
			t.Errorf("%v: peak %d, want %d", c, m, charGlowPeak)
		}
		if int(m) <= glowChanCap {
			t.Errorf("%v: character halo (%d) not stronger than a level glow cap (%d)", c, m, glowChanCap)
		}
		if charGlowPeak > 180 {
			t.Errorf("character halo peak %d would dazzle", charGlowPeak)
		}
		// hue kept: the strongest channel stays the strongest
		if (c.R >= c.G && c.R >= c.B && o.R < o.G) || (c.B >= c.R && c.B >= c.G && o.B < o.G) {
			t.Errorf("%v -> %v: hue changed", c, o)
		}
	}
	if o := charGlowCol(color.RGBA{}); o != (color.RGBA{}) {
		t.Errorf("black halo = %v", o)
	}
}
