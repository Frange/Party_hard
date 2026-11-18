package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// LAS VEGAS (v1.6.x, rebuilt from scratch after the user's photos): the old CASINO keeps its index, its icon "casino"
// and its key c20_casino (nothing is renamed inside); the kind "casino" now builds THE STRIP AT NIGHT seen in 3/4.
//
// The map (960x540):
//   - top (y 0..vgBackH): the painted skyline, nobody walks into it (floor "vegas", vegas_backdrop.go): a purple night
//     sky over the mountains, the golden hotels and the needle tower on the left, the big cream BELLAGIA with its
//     central tower and dome in the middle, the Eiffel tower of the PARIZ hotel, and two animated props over it: the
//     big observation WHEEL (vg_wheel) and the SPHERE whose screen changes picture (vg_sphere).
//   - the row of the ground floors: the CASINO hall on the left (slots, roulette, blackjack, the bar), the LAKE of the
//     Bellagia in the middle with its golden fountain show (vg_lake, solid, animated) and the WEDDING CHAPEL on the right
//     (the heart arch, pews, couches: weddings with Elvis, the guests come dressed as him, venuecrowd.go).
//   - the STRIP: the upper pavement with palms, lamps and slot machines; the wide boulevard (floor "vgstrip": lanes,
//     crosswalks, the reflections of the neon) jammed with taxis and limousines, with the DJ and the dance floor in the
//     middle of the road; the lower pavement with the WELCOME sign, the neon pole signs, roulettes and slots in the
//     street (guests come and play them now and then, propplay.go), the punch and the benches.
//   - the usual small street along the bottom (genStreet: cars, police, ambulance; the start is there).
// Names of real hotels and brands have one letter changed (BELLAGIA, PARIZ, FABULOUZ); the city keeps its name.
// ---------------------------------------------------------------------------

const (
	vegasTitle = "LAS VEGAS"
	vgBackH    = 170.0 // the painted skyline (void)
	vgHallY    = 170.0 // the back wall of the ground floors
	vgFrontY   = 300.0 // their front wall (14 px)
	vgStripY0  = 340.0 // the boulevard
	vgStripY1  = 400.0
	vgFrontX   = 300.0 // the gate of the street fence and the start
)

// landmarks (the tests use them too)
var (
	vgCasino    = R(8, vgHallY, 282, vgFrontY+14-vgHallY)   // the casino hall (walls included)
	vgChapel    = R(670, vgHallY, 282, vgFrontY+14-vgHallY) // the wedding chapel
	vgCasDoors  = [][2]float64{{30, 90}, {226, 280}}
	vgChapDoors = [][2]float64{{684, 740}, {880, 936}} // (v1.6.1: the right door 4 px in, its corner closed it)
	vgLake      = Vec{480, 298}                        // the anchor of the lake (bottom centre of its foot)
	vgDance     = R(384, 350, 192, 46)
)

func genVegas(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: vegasTitle, Intro: "Fuentes, neones y hoteles dorados: aquí todos apuestan... su vida.",
		W: 960, H: 540, Sky: "none", Police: "car", Tint: color.RGBA{14, 4, 30, 46}, // (v1.6.1: a touch darker so the casino walls stand out from the pavement)
		Guests: 46 + rng.Intn(6), CellSize: 16,
	}
	d.Floors = []Floor{
		F(0, vgBackH, 960, 452-vgBackH, "sand"),
		F(0, 0, 960, vgBackH, "vegas"), // the painted skyline (vegas_backdrop.go)
		F(18, vgHallY+12, 262, vgFrontY-vgHallY-12, "carpet"),
		F(680, vgHallY+12, 262, vgFrontY-vgHallY-12, "marble"),
		F(0, vgStripY0, 960, vgStripY1-vgStripY0, "vgstrip"), // the boulevard (painted by code)
	}
	cas, chap := vgCasino, vgChapel
	d.Walls = walls(
		[]Wall{{R(0, 0, 960, vgBackH), WallVoid}},
		// the casino hall: two doors to the Strip
		hw(cas.X, cas.X+cas.W, vgHallY, 12, WallClub),
		vw(cas.X, vgHallY, vgFrontY+14, 10, WallClub),
		vw(cas.X+cas.W-10, vgHallY, vgFrontY+14, 10, WallClub),
		hw(cas.X, cas.X+cas.W, vgFrontY, 14, WallClub, vgCasDoors[0], vgCasDoors[1]),
		// the wedding chapel: white walls, two doors
		hw(chap.X, chap.X+chap.W, vgHallY, 12, WallPlaster),
		vw(chap.X, vgHallY, vgFrontY+14, 10, WallPlaster),
		vw(chap.X+chap.W-10, vgHallY, vgFrontY+14, 10, WallPlaster),
		hw(chap.X, chap.X+chap.W, vgFrontY, 14, WallPlaster, vgChapDoors[0], vgChapDoors[1]),
		vw(0, vgFrontY+14, 452, 6, WallFence), vw(954, vgFrontY+14, 452, 6, WallFence),
	)
	genStreet(d, vgFrontX)
	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}
	pl.avoid = append(pl.avoid, Vec{vgFrontX, 420}, Vec{vgFrontX, 380})

	// ---- over the skyline: the wheel and the sphere (animated scenery, never in the way)
	// (v1.7.0: smaller and lower, clear of the "?" and the trophy counter of the HUD, top right)
	pl.at("vg_wheel", 790, vgBackH, 0)
	pl.at("vg_sphere", 900, vgBackH, 0)

	// ---- the lake of the Bellagia with its fountain show
	pl.at("vg_lake", vgLake.X, vgLake.Y, 0)

	// ---- the casino hall: a row of slots and the bar at the back, the roulette and the blackjack between the doors
	for i, x := range []float64{34, 58, 82, 106, 130} {
		pl.at("slot", x, 224, i%2)
	}
	pl.at("bar", 222, 222, 1)
	pl.at("toilet", 151, 222, 0) // the casino's toilets, so that no portable one is dropped on the narrow pavements
	pl.at("toilet", 171, 222, 0)
	pl.at("roulette", 116, 270, 0)
	pl.at("vg_blackjack", 180, 270, 0)

	// ---- the wedding chapel: the heart arch at the back, the pews, couches in the corners
	pl.at("vg_altar", 811, 222, 0)
	pl.at("bench", 790, 262, 0)
	pl.at("bench", 850, 262, 0)
	pl.at("couch", 710, 222, 1)
	pl.at("couch", 912, 222, 2)

	// ---- the upper pavement: palms and lamps
	for i, x := range []float64{14, 946} {
		pl.at("palm", x, 334, i%4)
	}
	pl.at("lamp", 314, 330, 0) // the lamps at the corners of the lake's promenade
	pl.at("lamp", 646, 330, 0)

	// ---- the boulevard: the jam of taxis and limousines, the DJ and the dance floor in the middle of the road, slot
	// machines on an island by the dance floor
	pl.at("vg_limo", 160, 362, 0)
	pl.at("vg_taxi", 290, 398, 1)
	pl.at("vg_taxi", 700, 362, 0)
	pl.at("vg_limo", 800, 398, 0)
	pl.at("vg_limo", 880, 362, 1)
	for i, x := range []float64{600, 624} {
		pl.at("slot", x, 398, i%2)
	}
	cx := vgDance.X + vgDance.W/2
	pl.at("dj", cx, vgDance.Y-2, 0)
	pl.at("speaker", cx-58, vgDance.Y-2, 0)
	pl.at("speaker", cx+58, vgDance.Y-2, 0)
	d.Performers = []Perf{{Vec{cx, vgDance.Y - 18}, "dj", DirDown}}
	d.Dance = []Rect{vgDance}
	d.Floors = append(d.Floors, F(vgDance.X, vgDance.Y, vgDance.W, vgDance.H, "dance"))

	// ---- the lower pavement: the WELCOME sign, the neon pole signs, roulettes and slots in the street, the punch
	// (v1.7.0: the signs are small and drawn BEHIND everybody, so they never hide a player or a guest)
	pl.at("vg_welcome", 70, 440, 0)
	pl.at("vg_marquee", 164, 440, 0)
	pl.at("vg_marquee", 930, 440, 1)
	pl.at("punch", 350, 380, rng.Intn(2)) // by the dance floor, on the closed boulevard
	pl.at("roulette", 470, 440, 0)
	pl.at("roulette", 600, 440, 0)
	pl.at("phone", 660, 440, 0)
	for i, x := range []float64{704, 728, 752} {
		pl.at("slot", x, 440, i%2)
	}
	pl.at("palm", 126, 440, 3) // a palm by the WELCOME sign, like in the photos
	pl.at("palm", 404, 440, 1)
	pl.at("palm", 806, 440, 2)

	d.Props = props
	d.Roam = []Rect{
		R(24, 230, 240, 14),  // the casino, between the slots and the tables
		R(690, 276, 240, 16), // the chapel, behind the pews
		R(20, 316, 920, 14),  // the upper pavement
		R(20, 406, 920, 14),  // the lower pavement
		R(20, 368, 300, 12),  // the boulevard, between the cars
		R(640, 368, 300, 12),
	}
	d.Animals = []AnimalSpawn{{"cat", Vec{620, 420}, R(580, 412, 340, 20)}}
	d.Guards = [][]Vec{
		{{30, 240}, {270, 240}},  // the casino
		{{700, 284}, {930, 284}}, // the chapel
		{{30, 326}, {930, 326}},  // the upper pavement
		{{20, 424}, {900, 424}},  // the lower pavement
	}
	// (v1.7.0, the user: "demasiada luz, molesta"): soft, steady lights; the fountain and the casino no longer blind
	// the players, the night stays.
	d.Glows = []Glow{
		{Vec{400, 240}, color.RGBA{255, 190, 90, 34}, 100, false}, // the fountain show, all along the lake
		{Vec{560, 240}, color.RGBA{255, 190, 90, 34}, 100, false},
		{Vec{790, 110}, color.RGBA{255, 80, 190, 40}, 70, true},   // the wheel
		{Vec{900, 90}, color.RGBA{80, 180, 255, 40}, 60, false},   // the sphere
		{Vec{140, 240}, color.RGBA{255, 90, 160, 36}, 100, false}, // the casino
		{Vec{811, 230}, color.RGBA{255, 140, 200, 50}, 90, false},
		{Vec{cx, 380}, color.RGBA{120, 90, 255, 60}, 110, true},
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// vegasLevel: is def the LAS VEGAS party?
func vegasLevel(def *LevelDef) bool {
	return def != nil && (def.Title == vegasTitle || def.Icon == "casino")
}

// ---- the painted skyline and the boulevard (draw.go renderBG) ----------------------------------------------------

var (
	vgBackImg  *ebiten.Image
	vgStripImg *ebiten.Image
)

func vgSub(bg, img *ebiten.Image, r Rect, x0, y0, x1, y1 float64) {
	ax, ay := int(math.Max(x0, r.X)), int(math.Max(y0, r.Y))
	bx, by := int(math.Min(x1, r.X+r.W)), int(math.Min(y1, r.Y+r.H))
	if bx <= ax || by <= ay {
		return
	}
	sub := img.SubImage(image.Rect(ax-int(x0), ay-int(y0), bx-int(x0), by-int(y0))).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(ax), float64(ay))
	bg.DrawImage(sub, op)
}

// drawVegasFloor paints the part r of the skyline.
func drawVegasFloor(bg *ebiten.Image, r Rect) {
	if vgBackImg == nil {
		vgBackImg = vegasBackdrop().img()
	}
	vgSub(bg, vgBackImg, r, 0, 0, 960, vgBackH)
}

// drawVegasStripFloor paints the part r of the boulevard.
func drawVegasStripFloor(bg *ebiten.Image, r Rect) {
	if vgStripImg == nil {
		vgStripImg = vegasStrip().img()
	}
	vgSub(bg, vgStripImg, r, 0, vgStripY0, 960, vgStripY1)
}

// ---- small pixel fonts and the bits the slot machines and the roulette reuse (propanim.go) ----------------------

// vegasGlyph: a 3x5 pixel font.
var vegasGlyph = map[rune][5]string{
	'A': {".#.", "#.#", "###", "#.#", "#.#"}, 'B': {"##.", "#.#", "##.", "#.#", "##."},
	'C': {".##", "#..", "#..", "#..", ".##"}, 'D': {"##.", "#.#", "#.#", "#.#", "##."},
	'E': {"###", "#..", "##.", "#..", "###"}, 'F': {"###", "#..", "##.", "#..", "#.."},
	'G': {".##", "#..", "#.#", "#.#", ".##"}, 'H': {"#.#", "#.#", "###", "#.#", "#.#"},
	'I': {"###", ".#.", ".#.", ".#.", "###"}, 'J': {"..#", "..#", "..#", "#.#", ".#."},
	'K': {"#.#", "#.#", "##.", "#.#", "#.#"}, 'L': {"#..", "#..", "#..", "#..", "###"},
	'M': {"#.#", "###", "###", "#.#", "#.#"}, 'N': {"##.", "#.#", "#.#", "#.#", "#.#"},
	'O': {".#.", "#.#", "#.#", "#.#", ".#."}, 'P': {"##.", "#.#", "##.", "#..", "#.."},
	'R': {"##.", "#.#", "##.", "#.#", "#.#"}, 'S': {".##", "#..", ".#.", "..#", "##."},
	'T': {"###", ".#.", ".#.", ".#.", ".#."}, 'U': {"#.#", "#.#", "#.#", "#.#", "###"},
	'V': {"#.#", "#.#", "#.#", "#.#", ".#."}, 'W': {"#.#", "#.#", "###", "###", "#.#"},
	'Y': {"#.#", "#.#", ".#.", ".#.", ".#."}, 'Z': {"###", "..#", ".#.", "#..", "###"},
	'2': {"##.", "..#", ".#.", "#..", "###"}, '4': {"#.#", "#.#", "###", "..#", "..#"},
	'X': {"#.#", "#.#", ".#.", "#.#", "#.#"}, '7': {"###", "..#", ".#.", ".#.", ".#."},
}

// vegasText draws s with the 3x5 font at scale k from (x, y); returns the width drawn.
func vegasText(b *pixBuf, s string, x, y, k int, col color.RGBA) int {
	x0 := x
	for _, r := range s {
		if g, ok := vegasGlyph[r]; ok {
			for gy, row := range g {
				for gx, ch := range row {
					if ch == '#' {
						b.rect(x+gx*k, y+gy*k, k, k, col)
					}
				}
			}
		}
		x += 4 * k
	}
	return x - x0 - k
}

func vegasTextW(s string, k int) int { return len([]rune(s))*4*k - k }

// vegasNeon: a neon word: a dark halo one pixel round the letters, then the bright tube.
func vegasNeon(b *pixBuf, s string, x, y, k int, tube, halo color.RGBA) {
	for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		vegasText(b, s, x+o[0], y+o[1], k, halo)
	}
	vegasText(b, s, x, y, k, tube)
}

// vegasSevens: the red "777" of the marquee of a slot machine (3 sevens of 3x3 from (x, y)).
func vegasSevens(b *pixBuf, x, y int) {
	red := c(0xd01818)
	for i := 0; i < 3; i++ {
		ox := x + i*4
		b.rect(ox, y, 3, 1, red)
		b.set(ox+2, y+1, red)
		b.set(ox+1, y+2, red)
		b.set(ox+1, y+3, red)
	}
}

// vegasTableRim: the round table: a red and cream striped rim all round and a green felt (the 70x44 roulette).
func vegasTableRim(b *pixBuf) {
	red, cream := c(0xc83030), c(0xf2e6c4)
	for x := 4; x < 66; x++ { // the front of the rim, in stripes
		cc := red
		if (x/4)%2 == 1 {
			cc = cream
		}
		b.rect(x, 30, 1, 10, cc)
	}
	b.rect(4, 39, 62, 1, c(0x7a2020))
	for y := 14; y <= 42; y++ { // the top ring: stripes by angle
		for x := 2; x <= 68; x++ {
			dx, dy := (float64(x)+0.5-35)/33, (float64(y)+0.5-28)/14
			d := dx*dx + dy*dy
			if d > 1 || d < 0.88 {
				continue
			}
			cc := red
			if int(math.Floor((math.Atan2(dy, dx)+math.Pi)/(2*math.Pi)*28))%2 == 1 {
				cc = cream
			}
			b.set(x, y, cc)
		}
	}
	b.ellipse(35, 26, 31, 12, c(0x1e7a3e)) // green felt
	b.ellipse(35, 26, 28, 10, c(0x258a48))
}

// vegasTableCards: two cards and a stack of chips on the felt (on the free corner of the table, off the wheel).
func vegasTableCards(b *pixBuf) {
	b.rect(30, 30, 4, 5, c(0xf8f8f0))
	b.set(31, 31, c(0xd02020))
	b.rect(35, 31, 4, 5, c(0xf8f8f0))
	b.set(36, 32, c(0x181818))
	for i := 0; i < 3; i++ {
		b.rect(60, 29-i, 4, 1, c([]uint32{0xe03030, 0x2050d0, 0xf0f0f0}[i]))
	}
}
