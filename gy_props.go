package main

import "image/color"

// ---------------------------------------------------------------------------
// CEMENTERIO decoration (v1.5.x): stone angel on a plinth, altar with flickering candles, coffin, scarecrow, gate posts
// and bones. Cold palette (greys, dark greens) with the warm accent of the candles. Footprints are small and solid like
// any other prop of the level; the bones are walk-over decoration.
// ---------------------------------------------------------------------------

func gyAltarDraw(b *pixBuf, f int) {
	st, lt, dk, bone := c(0x7a7e8c), c(0xa8acba), c(0x464a58), c(0xd8d4c0)
	b.ellipse(24, 31, 23, 3, color.RGBA{0, 0, 0, 90})
	b.rect(4, 20, 40, 11, st) // base
	b.rect(4, 20, 40, 1, lt)
	b.rect(42, 20, 2, 11, dk)
	b.rect(2, 17, 44, 4, lt) // top slab
	b.rect(2, 20, 44, 1, dk)
	b.rect(10, 24, 28, 5, dk) // tomb face
	b.rect(12, 26, 24, 1, st)
	// skull and bones on the slab
	b.ellipse(24, 12, 4, 4, bone)
	b.rect(22, 11, 2, 2, dk)
	b.rect(25, 11, 2, 2, dk)
	b.rect(23, 15, 3, 2, bone)
	b.rect(15, 15, 6, 1, bone)
	b.rect(28, 15, 6, 1, bone)
	// candles
	for i, x := range []int{7, 13, 34, 40} {
		b.rect(x, 11, 3, 7, c(0xe8e0c8))
		b.rect(x, 11, 1, 7, c(0xb8b09a))
		fl := (f + i) % 4
		h := 3 + fl%2
		b.rect(x+1, 11-h, 1, h, c(0xffa020))
		b.rect(x+1, 10-h+1, 1, 1, c(0xfff0a0))
		if fl == 2 {
			b.set(x, 9, c(0xff8020))
		}
	}
}

func gyAngelDraw(b *pixBuf) {
	st, lt, dk := c(0x8a8e9a), c(0xb8bcc8), c(0x565a68)
	b.ellipse(18, 57, 17, 2.5, color.RGBA{0, 0, 0, 90})
	b.rect(4, 52, 28, 6, dk) // plinth
	b.rect(4, 52, 28, 1, lt)
	b.rect(8, 40, 20, 12, st)
	b.rect(8, 40, 2, 12, lt)
	b.rect(26, 40, 2, 12, dk)
	b.rect(13, 44, 10, 4, dk)  // plaque
	for y := 12; y < 40; y++ { // wings, tapering feathers
		w := 9 - abs(y-24)*4/10
		if w < 2 {
			w = 2
		}
		b.rect(13-w, y, w, 1, st)
		b.rect(23, y, w, 1, st)
		if y%4 == 0 {
			b.rect(13-w, y, w, 1, lt)
			b.rect(23, y, w, 1, dk)
		}
	}
	b.rect(13, 22, 10, 18, lt) // robe
	b.rect(13, 22, 2, 18, st)
	b.rect(21, 22, 2, 18, dk)
	b.rect(14, 28, 8, 3, st)    // folded arms
	b.ellipse(18, 17, 4, 5, lt) // bowed head
	b.rect(15, 14, 6, 2, dk)
	b.rect(18, 3, 1, 1, c(0x5a7a5a))
	b.rect(10, 38, 3, 2, c(0x4a7a4a)) // moss
	b.rect(24, 50, 4, 2, c(0x4a7a4a))
}

func init() {
	pk := propKinds
	pk["gy_altar"] = &PropKind{W: 48, H: 32, FW: 40, FH: 10, Draw: func(b *pixBuf, v int) { gyAltarDraw(b, 0) }}
	propAnims["gy_altar"] = &propAnim{n: 4, fps: 6, draw: func(b *pixBuf, k *PropKind, v, f int) { gyAltarDraw(b, f) }}
	pk["gy_angel"] = &PropKind{W: 36, H: 60, FW: 24, FH: 8, Draw: func(b *pixBuf, v int) { gyAngelDraw(b) }}
	pk["gy_coffin"] = &PropKind{W: 38, H: 20, FW: 30, FH: 9, Draw: func(b *pixBuf, v int) {
		wd, lt, dk := c(0x5a3c28), c(0x7a5638), c(0x2e1e16)
		b.ellipse(19, 17, 18, 2.5, color.RGBA{0, 0, 0, 90})
		b.rect(6, 4, 26, 12, wd)
		b.rect(2, 7, 4, 6, wd)
		b.rect(32, 7, 4, 6, wd)
		b.rect(4, 5, 2, 2, wd)
		b.rect(6, 4, 26, 1, lt)
		b.rect(6, 15, 26, 1, dk)
		b.rect(10, 8, 18, 4, dk)         // lid inlay
		b.rect(18, 6, 2, 8, c(0x9a9aa8)) // cross
		b.rect(15, 8, 8, 2, c(0x9a9aa8))
	}}
	pk["gy_scarecrow"] = &PropKind{W: 26, H: 46, FW: 8, FH: 5, Draw: func(b *pixBuf, v int) {
		pole, straw, cloth, hat := c(0x4a3a2a), c(0xc8a850), c(0x4a5a6a), c(0x2a2a34)
		b.ellipse(13, 43, 7, 2, color.RGBA{0, 0, 0, 80})
		b.rect(12, 12, 2, 32, pole)
		b.rect(2, 17, 22, 2, pole)
		for _, x := range []int{0, 3, 20, 23} { // straw hands
			b.rect(x, 18, 2, 4, straw)
		}
		b.rect(8, 16, 10, 12, cloth)
		b.rect(10, 20, 3, 3, c(0x8a4a3a)) // patch
		b.rect(8, 28, 10, 2, straw)
		b.ellipse(13, 10, 5, 5, c(0xc8b080))
		b.set(11, 9, hat)
		b.set(15, 9, hat)
		b.rect(11, 13, 5, 1, hat)
		b.rect(6, 5, 14, 2, hat) // hat
		b.rect(9, 0, 8, 6, hat)
	}}
	pk["gy_post"] = &PropKind{W: 16, H: 38, FW: 12, FH: 5, Draw: func(b *pixBuf, v int) {
		st, lt, dk, ir := c(0x7a7e8c), c(0xa8acba), c(0x464a58), c(0x16161e)
		b.ellipse(8, 35, 7, 2, color.RGBA{0, 0, 0, 80})
		b.rect(3, 14, 10, 21, st)
		b.rect(3, 14, 2, 21, lt)
		b.rect(11, 14, 2, 21, dk)
		b.rect(1, 11, 14, 4, lt)
		b.rect(1, 14, 14, 1, dk)
		b.rect(1, 33, 14, 3, dk)
		b.rect(7, 1, 2, 10, ir) // iron spike
		b.rect(6, 4, 4, 2, ir)
		b.set(7, 0, ir)
	}}
	pk["gy_bones"] = &PropKind{W: 18, H: 8, FW: 8, FH: 3, NoSolid: true, Vars: 2, Draw: func(b *pixBuf, v int) {
		bone, dk := c(0xd8d4c0), c(0x2a2a34)
		b.ellipse(9, 6, 8, 1.5, color.RGBA{0, 0, 0, 60})
		if v == 0 { // skull
			b.ellipse(8, 3, 4, 3, bone)
			b.rect(6, 2, 1, 2, dk)
			b.rect(9, 2, 1, 2, dk)
			b.rect(7, 5, 3, 1, bone)
			b.rect(12, 5, 4, 1, bone)
		} else { // crossed bones
			b.line(2, 1, 15, 6, bone)
			b.line(2, 6, 15, 1, bone)
			b.set(2, 0, bone)
			b.set(15, 0, bone)
		}
	}}
}
