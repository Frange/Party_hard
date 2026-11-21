package game

import "image/color"

// Zombie tint: a saturated, sickly lime so zombies stand out against fog and night.
const (
	zombieScaleR = 0.50
	zombieScaleG = 1.30
	zombieScaleB = 0.42
)

// zombieSkin returns the colour a skin tone takes when drawn as a zombie.
func zombieSkin(c color.RGBA) color.RGBA {
	f := func(v uint8, k float64) uint8 {
		x := float64(v) * k
		if x > 255 {
			x = 255
		}
		return uint8(x)
	}
	return color.RGBA{f(c.R, zombieScaleR), f(c.G, zombieScaleG), f(c.B, zombieScaleB), c.A}
}
