package game

import (
	"image/color"
	"math/rand"
	"testing"
)

// v1.7.0, the user after playing LAS VEGAS: "demasiada luz, molesta" (the fountain of the Bellagia and the casino),
// "los carteles tapan el mapa", "que se muevan las tragaperras y las ruletas", and the sphere must not hide under the
// trophy counter.

func vgMeanLum(b *pixBuf, x0, y0, x1, y1 int) float64 {
	sum, n := 0.0, 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := b.get(x, y)
			if c.A == 0 {
				continue
			}
			sum += 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// The lake with its fountain is calm: the water and the jets together stay dark enough to see the people round it,
// in every frame, and the lights of the level are soft (few, low alpha, the fountain and the casino steady).
func TestVegasLessGlare(t *testing.T) {
	for f := 0; f < vgLakeFrames; f++ {
		b := newPix(vgLakeW, vgLakeH)
		drawVgLake(b, f)
		l := vgMeanLum(b, 0, 60, vgLakeW, 196)
		if f == 0 {
			t.Logf("lake luminance %.1f", l)
		}
		if l > 75 {
			t.Errorf("lake frame %d: mean luminance %.1f, want <= 75 (too bright)", f, l)
		}
		bright := 0
		for y := 60; y < 196; y++ {
			for x := 0; x < vgLakeW; x++ {
				if c := b.get(x, y); c.A > 0 && int(c.R)+int(c.G)+int(c.B) > 600 {
					bright++
				}
			}
		}
		if bright > 0 {
			t.Errorf("lake frame %d: %d near-white pixels", f, bright)
		}
	}
	bd := vegasBackdrop()
	l := vgMeanLum(bd, 290, 0, 670, int(vgBackH))
	t.Logf("Bellagia luminance %.1f", l)
	if l > 110 {
		t.Errorf("the Bellagia skyline: mean luminance %.1f, want <= 110", l)
	}
	d := genVegas(rand.New(rand.NewSource(1)))
	total := 0
	for _, gl := range d.Glows {
		total += int(gl.Col.A)
		if gl.Col.A > 60 {
			t.Errorf("glow at %v too strong (alpha %d)", gl.Pos, gl.Col.A)
		}
		if gl.Pulse && gl.Pos.Y > vgHallY && gl.Pos.Y < vgFrontY && (gl.Pos.X < 300 || gl.Pos.X > 340 && gl.Pos.X < 620) {
			t.Errorf("glow at %v flickers over the fountain or the casino", gl.Pos)
		}
	}
	if total > 340 {
		t.Errorf("sum of the glow alphas %d, want <= 340", total)
	}
}

// The signs are small and drawn behind everybody; the wheel and the sphere stay clear of the "?" and of the trophy
// counter of the HUD (top right).
func TestVegasSignsSmallAndHudClear(t *testing.T) {
	for _, n := range []string{"vg_welcome", "vg_marquee"} {
		k := propKinds[n]
		if k.H > 64 || k.W > 64 || k.SortOff > -300 {
			t.Errorf("%s: %dx%d sort %v: want small (<= 64) and drawn behind people", n, k.W, k.H, k.SortOff)
		}
	}
	d := genVegas(rand.New(rand.NewSource(1)))
	hud := R(trophyHudX-50, 0, 960-(trophyHudX-50), trophyHudY+trophyHudH+12) // the "?" and the counter + margin
	for _, p := range d.Props {
		if p.Kind != "vg_wheel" && p.Kind != "vg_sphere" {
			continue
		}
		k := propKinds[p.Kind]
		b := newPix(k.W, k.H)
		k.Draw(b, 0)
		x0, y0 := int(p.X)-k.W/2, int(p.Y)-k.H
		for y := 0; y < k.H; y++ {
			for x := 0; x < k.W; x++ {
				if b.get(x, y).A == 0 {
					continue
				}
				mx, my := float64(x0+x), float64(y0+y)
				if mx >= 960 {
					t.Fatalf("%s goes out of the screen at x %v", p.Kind, mx)
				}
				if hud.Has(mx, my) {
					t.Fatalf("%s under the HUD at (%v,%v)", p.Kind, mx, my)
				}
			}
		}
	}
}

// The slot machines move all the time (the reels roll at rest too, faster while played, with coins), the roulette
// turns, the card table deals.
func TestVegasMachinesMove(t *testing.T) {
	frame := func(draw func(b *pixBuf, f int), w, h, f int) []color.RGBA {
		b := newPix(w, h)
		draw(b, f)
		out := make([]color.RGBA, 0, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out = append(out, b.get(x, y))
			}
		}
		return out
	}
	diff := func(a, b []color.RGBA) int {
		n := 0
		for i := range a {
			if a[i] != b[i] {
				n++
			}
		}
		return n
	}
	reel := func(draw func(b *pixBuf, f int), f int) []color.RGBA { // only the reels window
		b := newPix(24, 42)
		draw(b, f)
		var out []color.RGBA
		for y := 15; y < 25; y++ {
			for x := 4; x < 18; x++ {
				out = append(out, b.get(x, y))
			}
		}
		return out
	}
	slot := func(b *pixBuf, f int) { drawSlotFrame(b, nil, 0, f) }
	for f := 0; f < 4; f++ {
		if diff(reel(slot, f), reel(slot, (f+1)%4)) == 0 {
			t.Errorf("slot at rest: the reels do not roll between frames %d and %d", f, (f+1)%4)
		}
		if diff(reel(slot, 4+f), reel(slot, 4+(f+1)%4)) == 0 {
			t.Errorf("slot played: the reels do not spin between frames %d and %d", 4+f, 4+(f+1)%4)
		}
	}
	if diff(frame(slot, 24, 42, 0), frame(slot, 24, 42, 5)) < 10 {
		t.Error("slot: playing looks like resting (coins, lever)")
	}
	rou := func(b *pixBuf, f int) { drawRouletteFrame(b, nil, 0, f) }
	for f := 0; f < 16; f++ {
		if diff(frame(rou, 70, 44, f), frame(rou, 70, 44, (f+1)%16)) < 4 {
			t.Errorf("roulette frames %d and %d look the same", f, (f+1)%16)
		}
	}
	if propAnims["vg_blackjack"] == nil {
		t.Fatal("the card table is not animated")
	}
	for f := 0; f < propAnims["vg_blackjack"].n; f++ {
		if diff(frame(drawVgBlackjackF, 64, 40, f), frame(drawVgBlackjackF, 64, 40, (f+1)%propAnims["vg_blackjack"].n)) == 0 {
			t.Errorf("card table frames %d and %d are the same", f, f+1)
		}
	}
	// the drawn still sprite of the table is its frame 0 (the animation starts from what the editor exports)
	if diff(frame(func(b *pixBuf, f int) { drawVgBlackjack(b, 0) }, 64, 40, 0), frame(drawVgBlackjackF, 64, 40, 0)) != 0 {
		t.Error("blackjack still sprite differs from frame 0")
	}
}
