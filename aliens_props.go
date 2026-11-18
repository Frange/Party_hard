package main

import (
	"image/color"
	"math"
)

// ---------------------------------------------------------------------------
// More props of the ESTACIÓN ESPACIAL for its alien guests (v1.7.0, point 16): a teleporter tube (a glass column on
// a glowing pad; the level gives it a pulsing light, ships.go) and a cryogenic pod with an alien asleep behind the
// glass (three colours). The big windows with planets are the swindow of space_props.go. Static pixel art.
// ---------------------------------------------------------------------------

func init() {
	pk := propKinds
	pk["steleport"] = &PropKind{W: 28, H: 50, FW: 24, FH: 10, Draw: drawTeleporter}
	pk["scryopod"] = &PropKind{W: 22, H: 42, FW: 18, FH: 8, Vars: 3, Draw: drawCryoPod}
}

func drawTeleporter(b *pixBuf, v int) {
	b.ellipse(14, 47, 13, 2.6, color.RGBA{0, 0, 0, 80})
	steel, steelL, steelD := rgb(0x5a6070), rgb(0x9aa0b0), rgb(0x343844)
	b.ellipse(14, 44, 13, 4, steelD) // the base pad
	b.ellipse(14, 43, 12, 3.4, steel)
	b.ellipse(14, 43, 9, 2.4, rgb(0x60f0e0)) // its glowing ring
	b.ellipse(14, 43, 7, 1.6, rgb(0xc8fff8))
	beam, beamL := rgba(0x80f8ff, 170), rgba(0xe0ffff, 200)
	for y := 8; y < 42; y++ { // the glass tube with the beam inside
		b.rect(5, y, 18, 1, rgba(0x9adcf0, 120))
		b.rect(9, y, 10, 1, beam)
		if (y/3)%2 == 0 {
			b.rect(11, y, 6, 1, beamL)
		}
		b.set(5, y, steelL)
		b.set(22, y, steelD)
	}
	b.rect(7, 12, 1, 24, rgba(0xffffff, 150)) // the shine of the glass
	for _, y := range []int{16, 26, 36} {     // energy rings going up
		b.rect(6, y, 16, 1, rgb(0x60f0e0))
	}
	b.ellipse(14, 7, 10, 3.4, steelD) // the cap
	b.ellipse(14, 6, 9, 2.8, steel)
	b.rect(6, 5, 16, 1, steelL)
	b.rect(12, 1, 4, 3, steelD) // the emitter
	b.set(13, 1, rgb(0xff5050))
	b.set(14, 1, rgb(0xff5050))
}

func drawCryoPod(b *pixBuf, v int) {
	b.ellipse(11, 40, 10, 2, color.RGBA{0, 0, 0, 80})
	shell, shellL, shellD := rgb(0xd8dce4), rgb(0xffffff), rgb(0x8a90a0)
	for y := 2; y < 39; y++ { // the capsule, rounded at both ends
		w := 9.0
		if y < 8 {
			w = 9 * math.Sqrt(1-math.Pow(float64(8-y)/7, 2))
		}
		if y > 33 {
			w = 9 * math.Sqrt(1-math.Pow(float64(y-33)/7, 2))
		}
		x0 := int(math.Round(11 - w))
		x1 := int(math.Round(11 + w))
		b.rect(x0, y, x1-x0, 1, shell)
		b.set(x0, y, shellL)
		b.set(x1-1, y, shellD)
	}
	skin := []uint32{0x6ad04a, 0xf0a0c0, 0x5a9ae8}[v%3]
	glass := rgb(0x2a4a6a)
	b.ellipse(11, 18, 6, 10, glass)      // the window
	b.ellipse(11, 13, 3.6, 4, rgb(skin)) // the sleeping alien: its big head...
	b.rect(9, 13, 2, 1, rgb(0x1a2030))   // ...closed eyes
	b.rect(12, 13, 2, 1, rgb(0x1a2030))
	b.rect(8, 18, 6, 8, shade(rgb(skin), 0.7)) // ...and its body
	b.rect(6, 9, 1, 14, rgba(0xc8f0ff, 160))   // frost on the glass
	b.set(14, 22, rgba(0xc8f0ff, 200))
	b.set(15, 16, rgba(0xc8f0ff, 200))
	b.rect(8, 31, 6, 2, rgb(0x3a3e4a)) // the panel with its lights
	b.set(9, 31, rgb(0x40f080))
	b.set(12, 31, rgb(0x60c0ff))
}
