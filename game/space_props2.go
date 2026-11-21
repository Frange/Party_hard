package game

import (
	"image/color"
)

// ---------------------------------------------------------------------------
// v1.9.2: ONLY space-station furniture for the ESTACIÓN ESPACIAL (the user's reference pictures: blue-grey metal
// panels, pipes, glowing tubes, consoles with colour screens, windows to a planet). They replace the household
// things the level had (wooden closets and bookshelf, lamps, plants, sofas, fridge, tv): a space locker that
// hides, a console, a light pylon, a hydroponic tube, a flight bench, a supply container and a wall monitor.
// ---------------------------------------------------------------------------

func init() {
	pk := propKinds
	pk["slocker"] = &PropKind{W: 28, H: 46, FW: 26, FH: 10, Hide: true, Vars: 2, Draw: drawSpaceLocker}
	pk["sconsole"] = &PropKind{W: 40, H: 34, FW: 38, FH: 10, Vars: 2, Draw: drawSpaceConsole}
	pk["sbeacon"] = &PropKind{W: 12, H: 52, FW: 6, FH: 4, Light: true, Draw: drawSpaceBeacon}
	pk["shydro"] = &PropKind{W: 16, H: 30, FW: 10, FH: 6, Draw: drawSpaceHydro}
	pk["sbench"] = &PropKind{W: 48, H: 26, FW: 46, FH: 12, UseKind: "lounge", Use: []Vec{{-12, 14}, {12, 14}}, Vars: 3, Draw: drawSpaceBench}
	pk["scrate"] = &PropKind{W: 22, H: 40, FW: 22, FH: 8, Vars: 2, Draw: drawSpaceCrate}
	pk["sphone"] = &PropKind{W: 24, H: 46, FW: 16, FH: 8, Phone: true, Draw: drawSpacePhone}
	pk["smonitor"] = &PropKind{W: 30, H: 32, FW: 24, FH: 8, UseKind: "lounge", Use: []Vec{{0, 14}}, Draw: drawSpaceMonitor}
}

var (
	ssSteel  = rgb(0x6a7890)
	ssSteelL = rgb(0xa8b8d0)
	ssSteelD = rgb(0x2e3648)
	ssBlack  = rgb(0x141a28)
	ssCyan   = rgb(0x40d8ff)
	ssOrange = rgb(0xff9a30)
)

func ssBox(b *pixBuf, x, y, w, h int, fill color.RGBA) {
	b.rect(x, y, w, h, ssBlack)
	b.rect(x+1, y+1, w-2, h-2, fill)
	b.rect(x+1, y+1, w-2, 1, ssSteelL)
	b.rect(x+1, y+h-2, w-2, 1, ssSteelD)
}

func drawSpaceLocker(b *pixBuf, v int) {
	b.ellipse(14, 44, 13, 2, color.RGBA{0, 0, 0, 80})
	stripe := []color.RGBA{rgb(0xff9a30), ssCyan}[v%2]
	ssBox(b, 1, 1, 26, 43, ssSteel)
	b.rect(13, 3, 2, 39, ssBlack) // the seam of the two doors
	b.rect(3, 4, 8, 3, stripe)    // hazard plate
	b.rect(17, 4, 8, 3, stripe)
	b.ellipse(7, 18, 4, 4, ssBlack) // round hatches with a suit inside
	b.ellipse(7, 18, 3, 3, rgb(0x20405a))
	b.ellipse(7, 17, 1.4, 1.4, rgb(0xe8f4ff))
	b.ellipse(21, 18, 4, 4, ssBlack)
	b.ellipse(21, 18, 3, 3, rgb(0x20405a))
	b.ellipse(21, 17, 1.4, 1.4, rgb(0xe8f4ff))
	for y := 28; y < 40; y += 3 { // vents
		b.rect(4, y, 6, 1, ssBlack)
		b.rect(18, y, 6, 1, ssBlack)
	}
	b.rect(11, 22, 1, 4, ssSteelL) // handles
	b.rect(16, 22, 1, 4, ssSteelL)
	b.set(12, 6, rgb(0x40e060))
	b.set(15, 6, rgb(0xe04040))
}

func drawSpaceConsole(b *pixBuf, v int) {
	b.ellipse(20, 32, 19, 2, color.RGBA{0, 0, 0, 80})
	ssBox(b, 0, 14, 40, 18, ssSteelD) // the desk with blinking lights
	for x := 3; x < 37; x += 4 {
		col := []color.RGBA{rgb(0xff5050), rgb(0xffb030), rgb(0x40e060), ssCyan}[(x/4+v)%4]
		b.rect(x, 26, 2, 2, col)
	}
	b.rect(2, 20, 36, 4, rgb(0x3e4a62)) // the keyboard band
	for x := 4; x < 36; x += 3 {
		b.rect(x, 21, 2, 2, ssSteelL)
	}
	ssBox(b, 3, 0, 15, 15, ssSteel) // two screens: planet map and a graph
	b.rect(5, 2, 11, 11, rgb(0x0a2a5a))
	b.ellipse(10, 7, 4, 4, rgb(0x3a9ae0))
	b.rect(6, 7, 9, 1, rgb(0x60e8a0))
	ssBox(b, 22, 0, 15, 15, ssSteel)
	b.rect(24, 2, 11, 11, rgb(0x3a1a08))
	for i := 0; i < 5; i++ {
		h := 2 + phHash(i+v*5, 3)%8
		b.rect(25+i*2, 12-h, 1, h, ssOrange)
	}
}

func drawSpaceBeacon(b *pixBuf, v int) {
	b.rect(4, 14, 4, 34, ssSteelD)
	b.rect(4, 14, 1, 34, ssSteel)
	for y := 18; y < 46; y += 7 {
		b.rect(3, y, 6, 2, ssSteel)
	}
	ssBox(b, 1, 47, 10, 5, ssSteelD)
	b.rect(1, 0, 10, 13, ssBlack) // the glowing cyan lamp tube on top
	b.rect(2, 1, 8, 11, rgba(0x40d8ff, 235))
	b.rect(3, 2, 2, 9, rgb(0xe8ffff))
	b.rect(0, 13, 12, 2, ssSteel)
}

func drawSpaceHydro(b *pixBuf, v int) {
	b.ellipse(8, 28, 7, 1.6, color.RGBA{0, 0, 0, 80})
	b.rect(1, 24, 14, 5, ssSteelD) // base
	b.rect(1, 24, 14, 1, ssSteelL)
	b.rect(3, 2, 10, 22, rgba(0x9ae0ff, 120)) // glass tube
	b.rect(3, 2, 1, 22, rgba(0xffffff, 200))
	b.rect(2, 1, 12, 2, ssSteel)
	b.rect(7, 8, 2, 16, rgb(0x2a7a3a)) // the stem and leaves
	for i, y := range []int{9, 13, 17, 21} {
		col := []color.RGBA{rgb(0x5ac05a), rgb(0x3a9a4a)}[i%2]
		b.rect(4+(i%2)*5, y, 4, 2, col)
	}
	b.rect(11, 5, 2, 1, rgb(0x60f0a0)) // nutrient light
}

func drawSpaceBench(b *pixBuf, v int) {
	b.ellipse(24, 24, 23, 2, color.RGBA{0, 0, 0, 80})
	cush := []color.RGBA{rgb(0x2a5ab0), rgb(0xd07020), rgb(0x2a8a6a)}[v%3]
	ssBox(b, 1, 6, 46, 10, cush) // the back
	ssBox(b, 1, 14, 46, 8, ssSteelD)
	b.rect(2, 15, 44, 2, cush)
	b.rect(4, 22, 3, 3, ssSteel) // legs
	b.rect(41, 22, 3, 3, ssSteel)
	for _, x := range []int{12, 33} { // safety straps
		b.rect(x, 7, 2, 9, ssOrange)
		b.rect(x-1, 12, 4, 2, ssSteelL)
	}
	b.rect(0, 4, 48, 2, ssSteel)
}

func drawSpaceCrate(b *pixBuf, v int) {
	b.ellipse(11, 38, 10, 2, color.RGBA{0, 0, 0, 80})
	ssBox(b, 1, 4, 20, 33, ssSteel)
	col := []color.RGBA{ssOrange, ssCyan}[v%2]
	for y := 8; y < 33; y += 8 {
		b.rect(2, y, 18, 3, col)
		for x := 2; x < 20; x += 4 {
			b.rect(x, y, 2, 3, ssBlack)
		}
	}
	b.rect(4, 0, 14, 4, ssSteelD) // handle
	b.rect(6, 1, 10, 2, ssSteelL)
	b.rect(9, 34, 4, 2, ssBlack)
}

func drawSpaceMonitor(b *pixBuf, v int) {
	b.ellipse(15, 30, 13, 2, color.RGBA{0, 0, 0, 80})
	ssBox(b, 1, 0, 28, 20, ssSteel)
	b.rect(3, 2, 24, 16, rgb(0x04102a))
	b.ellipse(15, 22, 11, 9, rgb(0x2a7ad0)) // a planet behind the sky
	b.rect(3, 15, 24, 3, ssSteel)
	for i := 0; i < 6; i++ {
		b.set(4+phHash(i, 5)%22, 3+phHash(i, 9)%9, rgb(0xe8f0ff))
	}
	b.rect(8, 6, 8, 1, rgb(0x60e8a0))
	b.rect(8, 9, 12, 1, ssCyan)
	b.rect(13, 20, 4, 7, ssSteelD) // stand
	b.rect(6, 27, 18, 3, ssSteelD)
	b.rect(6, 27, 18, 1, ssSteelL)
}

// drawSpacePhone: the emergency comm pod that is the phone of the station (a red-lit capsule with a handset).
func drawSpacePhone(b *pixBuf, v int) {
	b.ellipse(12, 44, 10, 2, color.RGBA{0, 0, 0, 80})
	ssBox(b, 2, 0, 20, 43, ssSteel)
	b.rect(4, 2, 16, 4, rgb(0xc82828)) // red alarm band with a light
	b.rect(6, 3, 12, 2, rgb(0xff8070))
	b.rect(4, 8, 16, 14, rgb(0x0a2a4a)) // the little screen
	b.ellipse(12, 15, 4, 4, rgb(0x3a9ae0))
	b.rect(5, 15, 14, 1, rgb(0x60e8a0))
	b.rect(5, 24, 14, 8, ssSteelD) // keypad
	for y := 25; y < 31; y += 3 {
		for x := 6; x < 18; x += 3 {
			b.rect(x, y, 2, 2, ssSteelL)
		}
	}
	b.rect(9, 34, 6, 5, rgb(0x20242e)) // the handset in its cradle
	b.rect(10, 35, 4, 1, ssCyan)
}
