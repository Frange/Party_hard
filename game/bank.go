package game

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// BANCO (v1.5.0, EN "BANK"): the anniversary party of a bank. It takes the place of GLOW NEON (index 2 of
// campaignLevels, the rooftop that looked too much like ROOFTOP PARTY): the SAME index and the same internal icon
// "neon" (Progress.Medals, won_2, the album and the editor key c03_neon stay as they were, like COMISARÍA kept
// "festival"): nothing to migrate, no CampaignRev. An editor correction saved for the old neon rooftop is ignored
// (staleOverride, bankStale). level3() (the rooftop) stays in classicLevels for the editor / old tests only.
//
// The map (960x540):
//   - top: the facade of the bank, a painted band nobody walks into (floor "bank", bank_backdrop.go: columns, arched
//     windows, the big clock and the BANCO / BANK sign in the language of the menu). Under it the building.
//   - the back zone (y 76..224): offices (carpet, desks, plants) | the SECURITY ROOM (CCTV wall, desk) | the VAULT
//     (the big steel door with its wheel, deposit boxes, gold). The wall between the back zone and the public hall has
//     three doorways: A (offices), B (security room) and C (the vault). B, C and the main entrance E have walk-through
//     metal detector ARCHES (metaldet.go: they beep when a player crosses). The vault can be reached by two ways: the
//     door C, or the door B through the security room and its inner door (x 590).
//   - the public hall (y 234..376): waiting room with the DJ and the dance floor (left), the lobby with the columns,
//     the cash machines and the checker marble floor (middle, the main door E at the bottom, with its steps outside),
//     the tellers behind glass counters, the queues and the sofas (right). Side doors on both walls: four ways out.
//   - outside: the street front with the steps, a cash machine, planters, benches, lamps and parked cars. The street
//     fence has two gates. Start is on the street, in front of the steps.
//
// SEVEN guard rounds (bankRoutes: the lobby, the tellers, the offices, the security room, two in the vault and the vault
// door); with the special guard the party has 8 at most. guardFixedIcons keeps these routes as they are.
// The TWO VIPS of the vault (bank_vip.go) are two ordinary guests dressed as VIPs: the 70 ceiling does not move.
// ---------------------------------------------------------------------------

const (
	bankTitle = "BANCO"
	bankIcon  = "neon" // the internal icon (Def.Icon) kept from the party it replaced: saves, medals, editor key

	bankX0     = 100.0 // outer walls of the building
	bankX1     = 860.0
	bankBackH  = 76.0  // the painted facade (void)
	bankDivY   = 224.0 // the wall between the back zone and the public hall
	bankFrontY = 376.0 // the front wall of the building (12 px thick)
)

// landmarks (the tests use them too)
var (
	bankEntrance = [2]float64{350, 450} // E: the main door in the front wall (x range)
	bankDoorA    = [2]float64{150, 250} // A: offices
	bankDoorB    = [2]float64{390, 490} // B: security room (arches)
	bankDoorC    = [2]float64{650, 760} // C: the vault (arches)
	bankInner    = [2]float64{130, 190} // the inner door security room -> vault (x 590, y range)
	bankOfficeD  = [2]float64{120, 176} // offices -> security room (x 330, y range)
	bankSideL    = [2]float64{250, 300} // side doors (left and right walls), y range
	bankSideR    = [2]float64{300, 350}
	bankPedGate  = [2]float64{30, 110} // the second gate of the street fence
	bankVIPSpots = [2]Vec{{662, 178}, {788, 178}}
	bankVault    = R(600, 76, 250, 148)
)

func genBank(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: bankTitle, Intro: "Aniversario del banco: clientes, cajeros y dos VIP bajo llave.",
		W: 960, H: 540, Sky: "none", Police: "car", Tint: color.RGBA{14, 12, 30, 40},
		Guests: 46 + rng.Intn(4), CellSize: 16,
	}
	const frontX = 400.0
	d.Floors = []Floor{
		F(0, 0, 960, 452, "pave"),
		F(bankX0, 0, bankX1-bankX0, bankBackH, "bank"), // the painted facade (bank_backdrop.go)
		F(110, bankBackH, 220, bankDivY-bankBackH, "carpet"),
		F(330, bankBackH, 260, bankDivY-bankBackH, "tile"),
		F(590, bankBackH, 260, bankDivY-bankBackH, "concrete"),
		F(110, bankDivY, 220, bankFrontY-bankDivY, "carpet"),
		F(330, bankDivY, 200, bankFrontY-bankDivY, "bankchk"), // the checker marble of the lobby
		F(530, bankDivY, 320, bankFrontY-bankDivY, "parquet"),
	}
	d.Walls = walls(
		[]Wall{{R(bankX0, 0, bankX1-bankX0, bankBackH), WallVoid}},
		hw(0, bankX0, 0, 12, WallFence), hw(bankX1, 960, 0, 12, WallFence),
		vw(0, 0, 452, 10, WallFence), vw(950, 0, 452, 10, WallFence),
		// the building: the front wall with the main door, a side door on each side
		hw(bankX0, bankX1, bankFrontY, 12, WallPlaster, bankEntrance),
		vw(bankX0, bankBackH, bankFrontY+12, 10, WallPlaster, bankSideL),
		vw(bankX1-10, bankBackH, bankFrontY+12, 10, WallPlaster, bankSideR),
		// the wall of the back zone: the doors of the offices, the security room and the vault
		hw(bankX0+10, bankX1-10, bankDivY, 10, WallPlaster, bankDoorA, bankDoorB, bankDoorC),
		vw(330, bankBackH, bankDivY, 8, WallPlaster, bankOfficeD),
		vw(590, bankBackH, bankDivY, 10, WallBrick, bankInner), // the vault: stone walls
	)
	genStreetGates(d, frontX, bankPedGate)
	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}

	// ---- outside: the steps, the columns, the cash machine, planters, benches, lamps, parked cars
	pl.at("bank_steps", 400, 408, 0)
	pl.at("bank_column", 330, 402, 0)
	pl.at("bank_column", 470, 402, 0)
	pl.at("bank_atm", 560, 408, 1)
	pl.at("planter", 262, 404, rng.Intn(3))
	pl.at("planter", 668, 404, rng.Intn(3))
	pl.at("bench", 190, 410, 0)
	pl.at("bench", 780, 410, 0)
	pl.at("lamp", 130, 424, 0)
	pl.at("lamp", 860, 424, 0)
	pl.at("lamp", 300, 436, 0)
	pl.at("car", 170, 532, rng.Intn(6))
	pl.at("car", 620, 536, rng.Intn(6))
	pl.at("lamp", 40, 120, 0)
	pl.at("lamp", 920, 120, 0)

	// ---- the offices
	pl.at("bank_desk", 140, 126, 0)
	pl.at("bank_desk", 206, 126, 1)
	pl.at("bank_desk", 280, 190, 0)
	pl.at("plant", 126, 206, 0)
	pl.at("plant", 126, 100, 0)
	pl.at("bookshelf", 230, 100, 0)

	// ---- the security room: the CCTV wall and the desk (the strip in front of door B stays free for the arches)
	pl.at("bank_monitors", 450, 124, 0)
	pl.at("bank_desk", 392, 160, 1)
	pl.at("bank_desk", 535, 170, 0)
	pl.at("plant", 566, 100, 0)

	// ---- the vault: the big door with its wheel at the back, the boxes at its sides, the gold in the corners
	pl.at("bank_vault", 725, 148, 0)
	pl.at("bank_boxes", 644, 148, 0)
	pl.at("bank_boxes", 818, 148, 1)
	pl.at("bank_gold", 622, 214, 0)
	pl.at("bank_gold", 830, 214, 1)

	// ---- the waiting room: the DJ, the dance floor, the sofas and the plants
	pl.at("dj", 225, 264, 0)
	pl.at("speaker", 170, 260, 0)
	pl.at("speaker", 280, 260, 0)
	d.Performers = []Perf{{Vec{225, 248}, "dj", DirDown}}
	pl.at("sofa", 128, 358, 1)
	pl.at("sofa", 312, 358, 0)
	pl.at("plant", 130, 244, 0)
	pl.at("plant", 320, 244, 0)

	// ---- the lobby: columns, cash machines, plants
	pl.at("bank_column", 352, 262, 0)
	pl.at("bank_column", 508, 262, 0)
	pl.at("bank_atm", 480, 356, 0)
	pl.at("bank_atm", 510, 356, 0)
	pl.at("plant", 338, 360, 0)

	// ---- the tellers behind the glass, the queues, the waiting sofas, the phone
	pl.at("bank_teller", 574, 290, 0)
	pl.at("bank_teller", 806, 282, 1)
	pl.at("rope", 560, 336, 0)
	pl.at("rope", 800, 330, 0)
	pl.at("sofa", 570, 364, 2)
	pl.at("table", 700, 356, 0)
	pl.at("plant", 836, 248, 0)
	pl.at("phone", 838, 372, 0)
	pl.at("bank_atm", 540, 252, 1)
	// the anniversary bar of the right half and a portable toilet on the street right (v1.7.0: the people were all in the
	// top-left corner, where the only drink and the toilets were; now there is something to do on every side)
	pl.at("bar", 705, 300, 1)
	pl.at("portapotty", 905, 440, 0)

	d.Props = props
	// where the guests wander (by area; v1.7.0: everybody ended in the top-left corner): the right half (the queues,
	// the bar, the street right) weighs about as much as the left one; the waiting room has no roaming area of its
	// own (its dance floor already pulls people there)
	d.Roam = []Rect{
		R(392, 292, 170, 46), // the lobby (centred on the main door)
		R(540, 306, 300, 40), // the queues
		R(600, 250, 230, 24), // in front of the tellers and the bar
		R(364, 184, 130, 26), // the security room (the strip by its door stays free)
		R(130, 140, 180, 66), // the offices
		R(30, 396, 290, 38),  // the street front
		R(500, 396, 420, 38),
	}
	// the dance floor of the DJ, and the queue of the tellers by the bar, where the clients dance while they wait
	// (v1.7.0: with one floor on the left everybody ended on that side; no painted floor there)
	d.Dance = []Rect{R(150, 282, 150, 62), R(624, 320, 104, 22)}
	d.Floors = append(d.Floors, F(150, 282, 150, 62, "dance"))
	d.Guards = bankRoutes()
	d.Glows = []Glow{
		{Vec{450, 300}, color.RGBA{255, 220, 150, 90}, 120, false},
		{Vec{725, 120}, color.RGBA{255, 205, 90, 120}, 90, true},
		{Vec{225, 300}, color.RGBA{200, 120, 220, 90}, 80, true},
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// bankRoutes: the seven rounds of the guards: the lobby, the tellers, the offices, the security room, two in the vault
// and the vault door (the special guard of the party makes the 8th at most).
func bankRoutes() [][]Vec {
	return [][]Vec{
		{{360, 330}, {440, 330}}, // the lobby, by the arches of the main door
		{{600, 330}, {830, 326}}, // the tellers
		{{140, 200}, {310, 150}}, // the offices
		{{360, 120}, {570, 200}}, // the security room
		{{620, 190}, {830, 190}}, // the vault
		{{618, 162}, {836, 162}}, // the vault, at the back
		{{660, 246}, {760, 246}}, // in front of the vault door
	}
}

// ---- the painted facade (the floor "bank", draw.go renderBG) --------------------------------------------------

var bankBackImg = map[string]*ebiten.Image{} // one picture per language of the sign

func drawBankFloor(bg *ebiten.Image, r Rect) {
	lang := comSignLang()
	img := bankBackImg[lang]
	if img == nil {
		img = bankBackdrop(lang).img()
		bankBackImg[lang] = img
	}
	x0, y0 := int(math.Max(bankX0, r.X)), int(math.Max(0, r.Y))
	x1, y1 := int(math.Min(bankX1, r.X+r.W)), int(math.Min(bankBackH, r.Y+r.H))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	sub := img.SubImage(image.Rect(x0-int(bankX0), y0, x1-int(bankX0), y1)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x0), float64(y0))
	bg.DrawImage(sub, op)
}

// drawBankChkFloor: the checker marble of the lobby (16 px tiles, cream and grey-green).
func drawBankChkFloor(bg *ebiten.Image, r Rect) {
	k := 16 * wk
	a, b := rgb(0xe6dfcc), rgb(0xa9b3a4)
	for yy, j := 0.0, 0; yy < r.H; yy, j = yy+k, j+1 {
		for xx, i := 0.0, 0; xx < r.W; xx, i = xx+k, i+1 {
			c := a
			if (i+j)%2 == 1 {
				c = b
			}
			fillRect(bg, r.X+xx, r.Y+yy, math.Min(k, r.W-xx), math.Min(k, r.H-yy), c)
		}
	}
}

// bankLevel: is def the bank?
func bankLevel(def *LevelDef) bool {
	return def != nil && (def.Title == bankTitle || def.Icon == bankIcon)
}

// bankStale: an editor correction saved for the old GLOW NEON (same key c03_neon) would lay the rooftop over the bank:
// it is ignored (the file stays on disk, untouched).
func bankStale(la *LevelAsset, icon string) bool {
	return icon == bankIcon && la != nil && la.Meta.Title != "" && la.Meta.Title != bankTitle
}

// bankGate: the gap of a door of the bank as the arches see it (x range, wall y and thickness).
func bankGate(x [2]float64, y, t float64) Rect { return Rect{x[0], y, x[1] - x[0], t} }

// bankInnerGate: the gap of the inner door security room -> vault (the vertical wall at x 590): the vault's second door,
// which has its arches too (user 2026-11-17: "detectores de metales en AMBAS puertas" of the vault).
func bankInnerGate() Rect { return Rect{590, bankInner[0], 10, bankInner[1] - bankInner[0]} }
