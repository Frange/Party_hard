package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// MIAMI BEACH (v1.7.0, rebuilt from scratch after the user's photos: "es igual que el original"): the party keeps its
// index 1, its icon "beach", its title, its won_N, medal (the 3 lifeguards) and editor key c02_beach; only the map
// is new (levels.go level4 calls miamiLevel). An editor correction saved for the old beach concert is ignored
// (miamiStale), the file stays on disk.
//
// The map (960x540), seen in 3/4 at dusk:
//   - top: the sea at sunset (the painted "sea" sky, solid: addSeaShore) and the sand of South Beach with the two
//     chiringuitos, the pastel lifeguard hut, beach parasols and palms. The tide twist (twist_tide.go) still works:
//     it is the first "sand" floor under a "sea" sky.
//   - the low coral stone wall of the promenade, with two openings to the sand.
//   - the hotel deck (floor "miadeck", painted by code): the two art deco hotels with their neon (FLAMINGO, pink,
//     on the left; CORAL, turquoise, on the right; solid blocks, nobody walks behind them), the white band shell of
//     the DJ between them with palms wrapped in fairy lights and the dance floor in front, the TIKI bar under the
//     FLAMINGO, the big POOL with its sunbeds under the CORAL (the 3 lifeguards of the medal watch it: presets3.go
//     addLifeguards), patio tables with striped parasols.
//   - a hedge with two openings and OCEAN DRIVE along the bottom: the pavement with palms and lamps, classic
//     convertibles parked along the kerb and the road (police and ambulance arrive there; the start is on the pavement).
// The hotel names are invented (no real hotel); the city and the street keep their names.
// ---------------------------------------------------------------------------

const (
	miamiTitle  = "MIAMI BEACH"
	miaSandY    = 90.0  // the top of the sand (seaShoreY)
	miaDeckY    = 196.0 // the hotel deck starts here (the bottom of the sand)
	miaHedgeY   = 424.0 // the hedge between the deck and Ocean Drive
	miaHotelBot = 296.0 // the anchor (bottom) of the two hotels
	miaShellY   = 260.0 // the anchor of the band shell
	miaStartX   = 290.0
)

// landmarks (the tests use them too)
var (
	miaPool      = R(724, 312, 216, 78)
	miaDance     = R(390, 304, 180, 64)
	miaHedgeGaps = [][2]float64{{250, 330}, {620, 700}}
	miaCoralGaps = [][2]float64{{296, 352}, {608, 664}}
)

// miamiLevel builds the MIAMI BEACH party (campaign index 1, levels.go level4).
func miamiLevel() *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: miamiTitle, Icon: "beach",
		Intro: "Ocean Drive al atardecer: neones, piscina y un DJ entre palmeras.",
		W:     960, H: 540, Sky: "sea", Police: "car", Swim: true, Disco: true,
		Tint:    color.RGBA{40, 8, 44, 56},
		Start:   Vec{miaStartX, 456},
		CarFrom: Vec{1040, 512}, CarTo: Vec{640, 512},
		Guests: 46, CellSize: 16,
	}
	d.Floors = []Floor{
		F(0, miaSandY, 960, miaDeckY-miaSandY, "sand"), // the FIRST sand floor: the shore (water.go, the tide, the foam)
		F(0, miaDeckY, 960, miaHedgeY+8-miaDeckY, "miadeck"),
		F(0, 432, 960, 56, "pave"),
		F(0, 488, 960, 52, "asphalt"),
		F(0, 514, 960, 4, "dash"),
		F(miaDance.X, miaDance.Y, miaDance.W, miaDance.H, "dance"),
	}
	d.Walls = walls(
		hw(0, 960, miaHedgeY, 8, WallHedge, miaHedgeGaps[0], miaHedgeGaps[1]),
		vw(0, miaSandY, miaHedgeY, 6, WallFence),
		vw(954, miaSandY, miaHedgeY, 6, WallFence),
	)
	addSeaShore(d) // the sea above the sand is solid (water.go)
	d.Pools = []Rect{miaPool}

	p := []PropInst{
		// ---- the sand: chiringuitos, the lifeguard hut, parasols, sunbeds and palms
		PV("mia_shack", 110, 178, 0),
		PV("mia_shack", 860, 178, 1),
		P("mia_tower", 470, 176),
		PV("umbrella", 230, 172, 1), PV("sunbed", 268, 184, 1),
		PV("umbrella", 600, 172, 2), PV("sunbed", 640, 184, 2), PV("umbrella", 760, 172, 0),
		PV("palm", 20, 186, 0), PV("palm", 380, 182, 2), PV("palm", 940, 186, 1),
		// the toilets and the phones have their own places (the game would drop them on the open terrace otherwise)
		PV("portapotty", 170, 182, 0), PV("portapotty", 200, 182, 1),
		P("phone", 330, 446), P("phone", 930, 446), P("techphone", 410, 446),
		// ---- the coral stone wall of the promenade (two openings: miaCoralGaps)
		P("mia_coral", 264, 202), P("mia_coral", 384, 202), P("mia_coral", 448, 202), P("mia_coral", 512, 202),
		P("mia_coral", 576, 202), P("mia_coral", 696, 202),
		// ---- the hotels
		PV("mia_hotel", 120, miaHotelBot, 0),
		PV("mia_hotel", 840, miaHotelBot, 1),
		// ---- the DJ: the band shell, the booth, the speakers, the palms with lights
		P("mia_shell", 480, miaShellY),
		P("dj", 480, 296), P("speaker", 430, 296), P("speaker", 530, 296),
		PV("mia_palmlit", 380, 280, 0), PV("mia_palmlit", 580, 280, 3),
		PV("mia_palmlit", 262, 300, 1), PV("mia_palmlit", 698, 300, 2),
		// ---- the tiki bar under the FLAMINGO, patio tables
		P("mia_tiki", 120, 318), // against the hotel: nobody stands behind it
		PV("mia_table", 40, 420, 0), PV("mia_table", 210, 420, 1),
		PV("mia_table", 300, 404, 1), PV("mia_table", 650, 404, 0),
		PV("punch", 610, 330, 0),
		// ---- the pool under the CORAL: sunbeds along its front
		PV("sunbed", 748, 414, 0), PV("sunbed", 796, 414, 1), PV("sunbed", 844, 414, 2), PV("sunbed", 892, 414, 1),
		// ---- Ocean Drive: palms and lamps on the pavement, convertibles along the kerb
		PV("palm", 200, 448, 3), PV("palm", 460, 448, 1), PV("palm", 640, 448, 0), PV("palm", 830, 448, 2),
		P("lamp", 360, 446), P("lamp", 720, 446),
		PV("mia_car", 80, 486, 0), PV("mia_car", 390, 486, 1), PV("mia_car", 550, 486, 2),
		PV("mia_car", 740, 486, 3), PV("mia_car", 900, 486, 1),
	}
	d.Props = p
	d.Performers = []Perf{{Vec{480, 276}, "dj", DirDown}}
	d.Dance = []Rect{miaDance}
	d.Roam = []Rect{
		R(150, 100, 640, 54), // the sand (down to the water: the fairground bull finds its spot there, events_toro.go)
		R(390, 310, 180, 50), // the dance floor
		R(20, 334, 210, 64),  // the terrace of the FLAMINGO
		R(240, 330, 120, 40), // the deck, left of the dance floor
		R(590, 340, 100, 30), // and right of it
		R(20, 452, 920, 12),  // the pavement of Ocean Drive
	}
	d.Animals = []AnimalSpawn{{"dog", Vec{300, 150}, R(160, 140, 500, 16)}, {"cat", Vec{60, 356}, R(20, 346, 200, 22)}}
	d.Guards = [][]Vec{
		{{200, 150}, {760, 150}}, // the sand
		{{250, 378}, {700, 378}}, // the deck, in front of the dance floor
		{{30, 350}, {220, 350}},  // the terrace of the FLAMINGO
		{{712, 330}, {712, 408}}, // by the pool
	}
	d.Glows = []Glow{ // soft (v1.7.0, lightsoft.go): the shell, the floor and the pool no longer burn the plaza
		{Vec{480, 250}, color.RGBA{170, 50, 120, 80}, 110, true}, // the shell and the dance floor
		{Vec{480, 340}, color.RGBA{40, 130, 150, 55}, 90, true},
		{Vec{832, 350}, color.RGBA{30, 130, 150, 65}, 100, false}, // the pool
		{Vec{120, 290}, color.RGBA{180, 100, 35, 45}, 64, false},  // the tiki torches
		{Vec{120, 300}, color.RGBA{180, 55, 120, 35}, 90, false},  // the FLAMINGO
		{Vec{840, 300}, color.RGBA{30, 155, 150, 35}, 90, false},  // the CORAL
		{Vec{110, 160}, color.RGBA{180, 85, 140, 45}, 60, false},  // the chiringuitos
		{Vec{860, 160}, color.RGBA{180, 85, 140, 45}, 60, false},
	}
	d.Doors = append(d.Doors, doorLog...)
	return d
}

// miamiParty: is def MIAMI BEACH?
func miamiParty(def *LevelDef) bool {
	return def != nil && def.Title == miamiTitle
}

// miamiStale: an editor correction saved for the old beach concert (same key c02_beach) would lay the old stage,
// bungalow and boardwalk over the new map: it is ignored (the file stays on disk, untouched). A correction made on
// the new map (it has the hotels) is kept.
func miamiStale(la *LevelAsset, icon string) bool {
	if icon != "beach" || la == nil {
		return false
	}
	for _, p := range la.Meta.Props {
		if p.Kind == "mia_hotel" {
			return false
		}
	}
	return true
}

// drawMiamiDeck paints the terrazzo of the hotel deck: dusky pink tiles, a turquoise joint every four tiles and a
// few chips of colour.
func drawMiamiDeck(bg *ebiten.Image, r Rect) {
	k := 16 * wk
	a, b := rgb(0xa98896), rgb(0x9c7c8a)
	joint := rgb(0x4fa6a6)
	for yy, j := 0.0, 0; yy < r.H; yy, j = yy+k, j+1 {
		for xx, i := 0.0, 0; xx < r.W; xx, i = xx+k, i+1 {
			col := a
			if (i+j)%2 == 1 {
				col = b
			}
			w, h := math.Min(k, r.W-xx), math.Min(k, r.H-yy)
			fillRect(bg, r.X+xx, r.Y+yy, w, h, col)
			if i%4 == 0 {
				fillRect(bg, r.X+xx, r.Y+yy, math.Min(wk, w), h, joint)
			}
			if j%4 == 0 {
				fillRect(bg, r.X+xx, r.Y+yy, w, math.Min(wk, h), joint)
			}
			if n := miaHash(i, j) % 7; n < 2 && w > 6*wk && h > 6*wk {
				chip := []color.RGBA{rgb(0xd86a9a), rgb(0xd8cc90)}[n]
				fillRect(bg, r.X+xx+float64(3+miaHash(j, i)%8)*wk, r.Y+yy+float64(3+miaHash(i+5, j)%8)*wk, wk, wk, chip)
			}
		}
	}
}
