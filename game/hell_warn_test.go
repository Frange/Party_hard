package game

import (
	"image/color"
	"math"
	"sort"
	"strings"
	"testing"
)

// relLum: the relative luminance (WCAG) of a colour.
func relLum(c color.RGBA) float64 {
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
}

func contrastRatio(a, b color.RGBA) float64 {
	la, lb := relLum(a), relLum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// over: a (straight alpha) colour drawn over a floor.
func over(top color.RGBA, a uint8, floor color.RGBA) color.RGBA {
	t := float64(a) / 255
	m := func(x, y uint8) uint8 { return uint8(float64(x)*t + float64(y)*(1-t)) }
	return color.RGBA{m(top.R, floor.R), m(top.G, floor.G), m(top.B, floor.B), 255}
}

// hellFloorSamples: the average colour of the painted ground of hell and the colour at the 90th percentile of luminance
// (every 7th pixel of the floor; the lava pools and the glowing pentagram are decor, not ground, so the very brightest are left out).
func hellFloorSamples() (avg color.RGBA, bright color.RGBA) {
	b := paintHell()
	var r, gg, bl float64
	var all []color.RGBA
	for y := int(hellFloor.Y) + 40; y < int(hellFloor.Y+hellFloor.H)-40; y += 7 {
		for x := int(hellFloor.X) + 40; x < int(hellFloor.X+hellFloor.W)-40; x += 7 {
			c := b.get(x, y)
			r, gg, bl = r+float64(c.R), gg+float64(c.G), bl+float64(c.B)
			all = append(all, c)
		}
	}
	n := float64(len(all))
	avg = color.RGBA{uint8(r / n), uint8(gg / n), uint8(bl / n), 255}
	sort.Slice(all, func(i, j int) bool { return relLum(all[i]) < relLum(all[j]) })
	bright = all[len(all)*9/10]
	return
}

// the warnings of hell are yellow, and the colour has enough contrast against the floor of hell, from the first frame of the
// wind-up to the last (line and filling), also against the brightest part of the floor.
func TestHellWarnYellowContrast(t *testing.T) {
	for _, c := range []color.RGBA{hellWarnEdge, hellWarnHot, hellWarnFill} {
		if !(c.R >= 0xf0 && c.G >= 0xc0 && c.B <= 0xd0 && c.G >= c.R-0x38) {
			t.Errorf("warning colour %v is not yellow", c)
		}
	}
	avg, bright := hellFloorSamples()
	for _, floor := range []color.RGBA{avg, bright} {
		for _, k := range []float64{0, 0.5, 1} {
			for _, tt := range []float64{0, 0.04, 0.09, 0.2} { // both phases of the flash: the line is never below the floor's own brightness
				c := hellWarnEdgeCol(tt, k)
				if d := relLum(over(c, 255, floor)) - relLum(floor); c.A == 255 && d < 0.1 {
					t.Errorf("flash t=%.2f k=%.1f gap %.2f", tt, k, d)
				}
			}
		}
		// the line at its faintest (alpha from hellWarnEdgeA(0)) over the floor, against the floor
		line := over(hellWarnEdge, hellWarnEdgeA(0), floor)
		if r := contrastRatio(line, floor); r < 1.6 {
			t.Errorf("edge over floor %v: contrast %.2f < 1.6", floor, r)
		}
		if d := relLum(line) - relLum(floor); d < 0.12 {
			t.Errorf("edge over floor %v: luminance gap %.2f < 0.12", floor, d)
		}
		fill := over(hellWarnFill, hellWarnFillA(0), floor)
		if d := relLum(fill) - relLum(floor); d < 0.04 {
			t.Errorf("filling over floor %v at k=0: luminance gap %.3f < 0.04", floor, d)
		}
		full := over(hellWarnFill, hellWarnFillA(1), floor)
		if r := contrastRatio(full, floor); r < 1.5 {
			t.Errorf("filling at k=1 over floor %v: contrast %.2f < 1.5", floor, r)
		}
		// the hot flash of the line
		if r := contrastRatio(hellWarnHot, floor); r < 2.0 {
			t.Errorf("hot line against floor %v: contrast %.2f < 2.0", floor, r)
		}
	}
	// the old red marks were close to the floor (kept as the proof that the change was needed)
	avgFloor, _ := hellFloorSamples()
	oldRed := over(rgb(0xff2810), 200, avgFloor)
	if r := contrastRatio(oldRed, avgFloor); r > contrastRatio(hellWarnEdge, avgFloor) {
		t.Errorf("the yellow must beat the old red: %.2f vs %.2f", r, contrastRatio(hellWarnEdge, avgFloor))
	}
}

// the alphas grow with the wind-up and stay in range; the time of the wind-up is untouched (same constants as before).
func TestHellWarnAlphaMonotonic(t *testing.T) {
	prevF, prevE := uint8(0), uint8(0)
	for k := 0.0; k <= 1.0001; k += 0.1 {
		f, e := hellWarnFillA(k), hellWarnEdgeA(k)
		if f < prevF || e < prevE {
			t.Fatalf("alpha must not fall with k: k=%.1f fill %d edge %d", k, f, e)
		}
		prevF, prevE = f, e
	}
	if hellWarnFillA(-3) != hellWarnFillA(0) || hellWarnFillA(9) != hellWarnFillA(1) {
		t.Fatal("k must be clamped")
	}
	if hellWindDur != [atkKinds]float64{hellWindT, 0.95, 0.85, 0.95} || hellRecoverDur != [atkKinds]float64{hellRecoverT, 1.7, 1.4, 1.5} {
		t.Fatal("the timings of the attacks must not change")
	}
}

// every wind-up of hell goes through the yellow helpers: no red telegraph colour is left in the drawing code.
func TestHellNoRedTelegraphLeft(t *testing.T) {
	for _, f := range []string{"hell_attacks.go", "hell_boss.go", "hell_2p.go", "hell_v2.go"} {
		b, _ := readSrcOrDie(f)
		for _, bad := range []string{"rgb(0xff2810)"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s still draws a warning in the old red %s", f, bad)
			}
		}
	}
}
