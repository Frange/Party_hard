package game

import "math"

// ---------------------------------------------------------------------------
// The props of the BANCO (bank.go), drawn by code in the palette of the game (no anti-aliasing):
//   bank_steps    the stone steps of the main door (flat: people walk on them, never blocks)
//   bank_column   a marble column with its gold capital (solid, small)
//   bank_teller   a teller counter: marble front, wooden top and the glass screen with its frame (variant: the monitor side)
//   bank_atm      a cash machine (variant 1: the one of the street, lit)
//   bank_desk     an office desk with a computer and a chair
//   bank_monitors the CCTV wall of the security room, with its console
//   bank_vault    the big round steel door of the vault with its wheel and its locking bolts
//   bank_boxes    a wall of safe deposit boxes
//   bank_gold     a stack of gold bars (it can be taken: bank_gold.go)
// ---------------------------------------------------------------------------

func sin(a float64) float64 { return math.Sin(a) }
func cos(a float64) float64 { return math.Cos(a) }

func init() {
	pk := propKinds
	pk["bank_steps"] = &PropKind{W: 100, H: 20, FW: 4, FH: 3, NoSolid: true, SortOff: -600, Draw: drawBankSteps}
	pk["bank_column"] = &PropKind{W: 18, H: 66, FW: 12, FH: 8, Draw: drawBankColumn}
	pk["bank_teller"] = &PropKind{W: 76, H: 50, FW: 72, FH: 14, Vars: 2, Draw: drawBankTeller}
	pk["bank_atm"] = &PropKind{W: 28, H: 46, FW: 22, FH: 10, Vars: 2, Draw: drawBankATM}
	pk["bank_desk"] = &PropKind{W: 54, H: 40, FW: 50, FH: 14, Vars: 2, Draw: drawBankDesk}
	pk["bank_monitors"] = &PropKind{W: 120, H: 52, FW: 116, FH: 10, Draw: drawBankMonitors}
	pk["bank_vault"] = &PropKind{W: 96, H: 68, FW: 92, FH: 8, Draw: drawBankVault}
	pk["bank_boxes"] = &PropKind{W: 56, H: 54, FW: 52, FH: 10, Vars: 2, Draw: drawBankBoxes}
	// the gold can be TAKEN (bank_gold.go: points, and the guards come for the thief): flat like the pirates' treasure
	pk["bank_gold"] = &PropKind{W: 36, H: 22, FW: 30, FH: 10, Vars: 2, NoSolid: true, Item: "bankgold", Draw: drawBankGold}
	overlayKinds["bank_steps"] = true
}

func drawBankSteps(b *pixBuf, v int) {
	for i := 0; i < 3; i++ {
		y := i * 6
		w := 100 - i*8
		x := (100 - w) / 2
		b.rect(x, y, w, 5, bkMarbleL)
		b.rect(x, y+5, w, 1, bkMarbleD)
		b.rect(x, y+1, 1, 4, bkMarbleD)
		b.rect(x+w-1, y+1, 1, 4, bkMarbleD)
	}
	b.rect(0, 0, 3, 18, bkGold) // the gold handrails at both ends
	b.rect(97, 0, 3, 18, bkGold)
}

func drawBankColumn(b *pixBuf, v int) {
	bankShadow(b, 9, 64, 8)
	b.rect(1, 56, 16, 8, bkMarbleD) // the base
	b.rect(2, 54, 14, 3, bkMarbleL)
	b.rect(4, 10, 10, 46, bkMarbleL)
	b.rect(12, 10, 2, 46, bkMarbleD)
	for y := 12; y < 54; y += 6 {
		b.rect(7, y, 1, 4, bkMarbleD)
	}
	b.rect(1, 4, 16, 6, bkGold) // the capital
	b.rect(1, 4, 16, 1, bkGoldL)
	b.rect(1, 9, 16, 1, bkGoldD)
}

func drawBankTeller(b *pixBuf, v int) {
	bankShadow(b, 38, 47, 36)
	b.rect(2, 32, 72, 16, bkMarble) // the marble front
	b.rect(2, 32, 72, 2, bkMarbleL)
	b.rect(2, 46, 72, 2, bkMarbleD)
	for x := 8; x < 72; x += 16 {
		b.rect(x, 36, 8, 8, bkMarbleD)
		b.rect(x+1, 37, 6, 6, bkMarble)
	}
	b.rect(0, 28, 76, 5, bkWood) // the wooden top
	b.rect(0, 28, 76, 1, bkWoodL)
	b.rect(0, 32, 76, 1, bkWoodD)
	// the glass screen over the top, with its frame and a window to talk through
	b.rect(4, 4, 68, 24, bkSteelD)
	b.rect(5, 5, 66, 22, bkGlass)
	b.rect(5, 5, 66, 2, bkGlassL)
	for i := 0; i < 5; i++ {
		b.set(10+i, 8+i, bkGlassL)
		b.set(11+i, 8+i, bkGlassL)
		b.set(40+i, 8+i, bkGlassL)
	}
	b.rect(26, 20, 24, 7, bkSteelD) // the opening
	b.rect(27, 21, 22, 5, bkWoodD)
	mx := 56
	if v == 1 {
		mx = 8
	}
	b.rect(mx, 18, 10, 8, bkInk) // the monitor of the teller
	b.rect(mx+1, 19, 8, 5, rgb(0x3ac86a))
	b.rect(mx+3, 26, 4, 2, bkSteelD)
}

func drawBankATM(b *pixBuf, v int) {
	bankShadow(b, 14, 44, 12)
	b.rect(3, 4, 22, 40, bkSteelD)
	b.rect(4, 5, 20, 38, bkSteel)
	b.rect(4, 5, 20, 2, bkSteelL)
	b.rect(6, 8, 16, 11, bkInk) // the screen
	scr := rgb(0x30c868)
	if v == 1 {
		scr = rgb(0x50d8f0)
	}
	b.rect(7, 9, 14, 9, scr)
	b.rect(8, 10, 12, 1, bkGlassL)
	b.rect(6, 22, 16, 8, bkSteelD) // the keypad
	for ky := 0; ky < 2; ky++ {
		for kx := 0; kx < 4; kx++ {
			b.rect(7+kx*4, 23+ky*3, 3, 2, bkSteelL)
		}
	}
	b.rect(8, 33, 12, 3, bkInk)   // the card slot
	b.rect(8, 38, 12, 4, bkGoldD) // the cash tray
	b.rect(9, 39, 10, 2, bkGold)
}

func drawBankDesk(b *pixBuf, v int) {
	bankShadow(b, 27, 38, 25)
	b.rect(2, 22, 50, 6, bkWoodL) // the top
	b.rect(2, 27, 50, 10, bkWood)
	b.rect(2, 36, 50, 2, bkWoodD)
	b.rect(4, 29, 14, 7, bkWoodD) // the drawers
	b.rect(5, 30, 12, 5, bkWood)
	b.rect(10, 32, 2, 1, bkGold)
	cx := 28
	if v == 1 {
		cx = 22
	}
	b.rect(cx, 8, 16, 11, bkInk) // the computer
	b.rect(cx+1, 9, 14, 8, rgb(0x6aa8e8))
	b.rect(cx+1, 9, 14, 2, rgb(0xa8d0f8))
	b.rect(cx+6, 19, 4, 3, bkSteelD)
	b.rect(cx+2, 22, 12, 2, bkSteel)    // the keyboard
	b.rect(40, 24, 8, 3, rgb(0xf0f0e8)) // some paper
}

func drawBankMonitors(b *pixBuf, v int) {
	bankShadow(b, 60, 50, 56)
	b.rect(2, 2, 116, 36, bkSteelD) // the wall of screens
	for r := 0; r < 2; r++ {
		for c := 0; c < 5; c++ {
			x, y := 5+c*22, 5+r*16
			b.rect(x, y, 20, 14, bkInk)
			col := rgb(0x2a7a4a)
			if (r+c)%3 == 0 {
				col = rgb(0x2a5a8a)
			}
			b.rect(x+1, y+1, 18, 12, col)
			b.rect(x+1, y+1, 18, 1, rgb(0x6ad8a0))
			b.rect(x+4+c%3*3, y+5+r, 4, 5, bkInk) // a figure on the camera
			b.rect(x+14, y+10, 3, 2, rgb(0xd04040))
		}
	}
	b.rect(0, 38, 120, 12, bkSteel) // the console
	b.rect(0, 38, 120, 2, bkSteelL)
	b.rect(0, 48, 120, 2, bkSteelD)
	for x := 6; x < 112; x += 10 {
		b.rect(x, 42, 6, 3, bkSteelD)
		b.rect(x+1, 42, 1, 1, rgb(0x40e060))
	}
}

func drawBankVault(b *pixBuf, v int) {
	bankShadow(b, 48, 66, 44)
	b.rect(4, 2, 88, 62, bkSteelD) // the frame in the wall
	b.rect(6, 4, 84, 58, bkSteel)
	b.rect(6, 4, 84, 2, bkSteelL)
	b.ellipse(48, 33, 29, 29, bkSteelD) // the door
	b.ellipse(48, 33, 27, 27, bkSteelL)
	b.ellipse(48, 33, 24, 24, bkSteel)
	for i := 0; i < 12; i++ { // the bolts around it
		a := float64(i) * 0.5236
		b.rect(48+int(26*sin(a))-1, 33-int(26*cos(a))-1, 3, 3, bkGoldD)
	}
	b.ellipse(48, 33, 12, 12, bkSteelD) // the dial and the wheel
	b.ellipse(48, 33, 10, 10, bkSteel)
	for i := 0; i < 4; i++ { // four spokes
		a := float64(i) * 0.7854
		for r := 3; r <= 18; r++ {
			b.rect(48+int(float64(r)*sin(a)), 33-int(float64(r)*cos(a)), 2, 2, bkGold)
			b.rect(48-int(float64(r)*sin(a)), 33+int(float64(r)*cos(a)), 2, 2, bkGold)
		}
	}
	b.ellipse(48, 33, 4, 4, bkGoldD)
	b.ellipse(48, 33, 2.5, 2.5, bkGoldL)
	b.rect(74, 28, 6, 12, bkGoldD) // the hinge side
	b.rect(10, 30, 5, 6, bkInk)    // the lock
}

func drawBankBoxes(b *pixBuf, v int) {
	bankShadow(b, 28, 52, 26)
	b.rect(1, 2, 54, 48, bkSteelD)
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			x, y := 3+c*10, 4+r*9
			col := bkSteel
			if (r+c+v)%2 == 1 {
				col = bkSteelL
			}
			b.rect(x, y, 9, 8, col)
			b.rect(x+4, y+3, 1, 2, bkInk) // the keyhole
		}
	}
	b.rect(1, 48, 54, 2, bkSteelD)
}

func drawBankGold(b *pixBuf, v int) {
	bankShadow(b, 18, 20, 16)
	bar := func(x, y int) {
		b.rect(x, y, 10, 5, bkGold)
		b.rect(x, y, 10, 1, bkGoldL)
		b.rect(x, y+4, 10, 1, bkGoldD)
	}
	for i := 0; i < 3; i++ {
		bar(3+i*11, 14)
	}
	for i := 0; i < 2; i++ {
		bar(8+i*11, 9)
	}
	bar(13, 4)
	if v == 1 { // a bag of coins beside it
		b.ellipse(31, 16, 4, 4, rgb(0x8a6a3a))
		b.rect(29, 10, 4, 2, rgb(0x8a6a3a))
		b.rect(30, 14, 2, 3, bkGold)
	}
}
