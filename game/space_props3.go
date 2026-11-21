package game

import "image/color"

// ---------------------------------------------------------------------------
// v1.9.2: the last household things of the ESTACIÓN ESPACIAL get a steel version that only the station uses (the
// other parties keep the wooden ones): the round table (stable), the chair (schair) and the yellow technicians'
// booth (stechphone, still YELLOW like the handset of phone_art.go). spaceVariant picks them by the sky of the level.
// ---------------------------------------------------------------------------

func init() {
	pk := propKinds
	pk["stable"] = &PropKind{W: 34, H: 26, FW: 26, FH: 9, Draw: drawSpaceTable}
	pk["schair"] = &PropKind{W: 18, H: 26, FW: 14, FH: 6, UseKind: "lounge", Use: []Vec{{0, 12}}, Vars: 2, Draw: drawSpaceChair}
	pk["stechphone"] = &PropKind{W: 24, H: 46, FW: 16, FH: 8, TechPhone: true, Draw: drawSpaceTechPhone}
}

// spaceVariants: the steel twin of a thing that the game adds on its own (items.go chairs, level.go yellow booth).
var spaceVariants = map[string]string{"chair": "schair", "techphone": "stechphone", "table": "stable"}

// spaceVariant: the name to use for a thing in this level (the station gets the steel twin).
func (l *Level) spaceVariant(name string) string {
	if l != nil && l.Def != nil && l.Def.Sky == "space" {
		if v, ok := spaceVariants[name]; ok && propKinds[v] != nil {
			return v
		}
	}
	return name
}

// drawSpaceTable: a steel pedestal table with a lit cyan rim and two drinks in cups.
func drawSpaceTable(b *pixBuf, v int) {
	b.ellipse(17, 24, 13, 2.5, color.RGBA{0, 0, 0, 80})
	b.rect(14, 12, 6, 11, ssBlack) // the pedestal
	b.rect(15, 12, 4, 11, ssSteelD)
	b.rect(15, 12, 1, 11, ssSteel)
	b.ellipse(17, 23, 8, 2.2, ssBlack)
	b.ellipse(17, 23, 7, 1.6, ssSteelD)
	b.ellipse(17, 10, 15, 7, ssBlack) // the round top
	b.ellipse(17, 9.5, 14, 6, ssSteelL)
	b.ellipse(17, 10.5, 12, 4.6, ssSteel)
	b.rect(5, 12, 24, 1, ssCyan)       // glowing rim on the front
	b.rect(11, 5, 3, 4, rgb(0xe8f4ff)) // a drink bulb and a cup
	b.rect(11, 5, 3, 1, ssCyan)
	b.rect(21, 6, 3, 3, ssOrange)
	b.rect(21, 6, 3, 1, rgb(0xffd890))
}

// drawSpaceChair: a steel chair with a cushioned dark seat, a visor-like back and chrome legs; the seat starts at row 13
// (seatFrontRow). Variant 1 has an orange cushion.
func drawSpaceChair(b *pixBuf, v int) {
	cush := []color.RGBA{rgb(0x2a5a8a), rgb(0xc87020)}[v%2]
	b.ellipse(9, 24, 7, 1.8, color.RGBA{0, 0, 0, 70})
	b.rect(3, 1, 12, 12, ssBlack) // back
	b.rect(4, 2, 10, 10, ssSteel)
	b.rect(4, 2, 10, 1, ssSteelL)
	b.rect(6, 4, 6, 5, cush)
	b.rect(6, 4, 6, 1, shade(cush, 1.3))
	b.rect(2, 13, 14, 4, ssBlack) // seat
	b.rect(3, 14, 12, 2, cush)
	b.rect(3, 14, 12, 1, shade(cush, 1.3))
	b.rect(8, 17, 2, 6, ssSteelD) // one central steel column and the base
	b.rect(8, 17, 1, 6, ssSteel)
	b.rect(3, 22, 12, 2, ssBlack)
	b.rect(4, 22, 10, 1, ssSteelL)
}

// drawSpaceTechPhone: the technicians' comm pod: a YELLOW capsule (same yellow as the handset of phone_art.go), a dark
// window with a little screen, orange-black hazard stripes and a spanner light.
func drawSpaceTechPhone(b *pixBuf, v int) {
	yel, yelD, yelL := c(0xf0c820), c(0xa8800c), c(0xfce070)
	b.ellipse(12, 44, 10, 2, color.RGBA{0, 0, 0, 80})
	ssBox(b, 2, 0, 20, 43, yel)
	b.rect(3, 1, 18, 1, yelL)
	b.rect(2, 40, 20, 3, yelD)
	for x := 3; x < 21; x += 4 { // hazard stripes on the base
		b.rect(x, 40, 2, 2, ssBlack)
	}
	b.rect(4, 3, 16, 3, ssBlack) // sign with a cyan light
	b.rect(6, 4, 12, 1, ssCyan)
	b.rect(4, 8, 16, 17, ssBlack) // the window
	b.rect(5, 9, 14, 15, rgb(0x0a2a4a))
	b.ellipse(12, 15, 4, 4, rgb(0x3a9ae0))
	b.rect(5, 15, 14, 1, rgb(0x60e8a0))
	b.rect(6, 10, 3, 12, rgb(0x2a5a8a))
	b.rect(5, 27, 14, 7, ssSteelD) // keypad
	for x := 6; x < 18; x += 3 {
		b.rect(x, 28, 2, 2, ssSteelL)
		b.rect(x, 31, 2, 2, ssSteelL)
	}
	b.rect(8, 36, 8, 2, ssBlack) // spanner
	b.rect(7, 35, 2, 4, ssBlack)
}
