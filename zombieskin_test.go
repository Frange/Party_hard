package main

import (
	"image/color"
	"math"
	"testing"
)

func TestZombieSkinMoreGreen(t *testing.T) {
	skin := color.RGBA{225, 180, 140, 255}
	z := zombieSkin(skin)
	old := color.RGBA{139, 180, 92, 255}
	gs := func(c color.RGBA) float64 { return float64(c.G) - float64(c.R+c.B)/2 }
	if gs(z) <= gs(old)+30 {
		t.Fatalf("zombie green dominance %v not above old %v", gs(z), gs(old))
	}
	d := math.Hypot(math.Hypot(float64(z.R)-float64(skin.R), float64(z.G)-float64(skin.G)), float64(z.B)-float64(skin.B))
	if d < 80 {
		t.Fatalf("zombie skin too close to normal skin: %v", d)
	}
}
