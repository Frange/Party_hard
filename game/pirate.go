package game

import (
	"image/color"
	"math"
	"math/rand"
)

// ---------------------------------------------------------------------------
// BARCO PIRATA (campaign row 21, index 26): a pirate party on board a GALLEON anchored off a skull island on a stormy
// night (v1.7.0: rebuilt so that it no longer looks like the CRUCERO NOCTURNO). The hull is curved: a flat transom at
// the stern (left) under the raised quarterdeck with the captain's cabin and the giant helm, a wide waist with the DJ,
// the main mast with its black sail, cannons on both sides and the open hold full of rum, and a bow that narrows to the
// beakhead and the bowsprit (right) under the forecastle with the anchor and the treasure. Stairs lead up to both
// castles. A plank to walk sticks out over the north rail. A gangplank goes down to a small wooden dock where every
// boat ties up (guests, police, ambulance...: Transit "sea"). Everything else is open sea: solid (Shape + voidWalls).
// Night by moonlight: a cold blue wash, the warmth only in the lanterns (Day + Tint, checked by pirate_test.go).
// The sky, the sea, the island, the hull, the planks and the dock are painted once by code (pirate_scene.go, drawn
// through the floor "bay" and "galleon": draw.go renderBG); the moving sea, the fog, the ghost ship, the lightning and
// the kraken are drawn every frame (pirate_sea.go, pirate_night.go). Props: pirate_props.go, pirate_more_props.go,
// pirate_galleon.go; the acts of the ship (treasure wheel, talking parrot, kraken, the plank): pirate_acts.go; texts
// and tables: pirate_text.go; the icon of the list: pirate_icon.go.
// ---------------------------------------------------------------------------

const (
	pirateTitle = "BARCO PIRATA"
	pirateSky   = "pirnight" // its own sky (painted by pirate_scene.go: not the sunset of Sky "sea", not the cruise)

	pirX0   = 96.0  // the transom (the flat stern)
	pirXs   = 300.0 // where the stern has widened to the full beam
	pirX1   = 600.0 // where the bow starts to narrow
	pirTip  = 884.0 // the tip of the bow (the stem; the beakhead and the bowsprit stick out further over the water)
	pirTop  = 152.0 // the north rail at the widest point
	pirBot  = 400.0 // the south rail at the widest point
	pirQD   = 258.0 // the rail of the quarterdeck (the raised stern), 8 px thick
	pirFC   = 700.0 // the rail of the forecastle (the raised bow), 8 px thick
	pirRail = 8.0
	pirSea  = 0.0  // the painted scene covers the whole screen (sky, horizon and sea)
	pirHor  = 70.0 // the horizon line
)

var (
	pirPlank = Rect{464, 400, 32, 56}  // the gangplank, from the south rail down to the dock
	pirDock  = Rect{328, 456, 320, 48} // the little dock where the boats tie up
	// the stairs: openings in the rails of the two castles (y ranges)
	pirQDStairs = [2][2]float64{{176, 208}, {344, 376}}
	pirFCStairs = [2][2]float64{{184, 216}, {336, 368}}
)

// pirateMid: the centre line of the ship.
const pirateMid = (pirTop + pirBot) / 2

// pirateBeam: half the beam at its widest.
const pirateBeam = (pirBot - pirTop) / 2

// pirateDeck: is (x,y) on the deck of the galleon grown by g px (g may be negative)?
func pirateDeck(x, y, g float64) bool {
	if x < pirX0-g || x > pirTip+g {
		return false
	}
	return math.Abs(y-pirateMid) <= pirateHalf(x)+g
}

// pirateHalf: half the width of the deck at x: a little narrower at the transom, swelling to the full beam in the
// waist, and an ogive bow that closes to a point at pirTip (the curved hull of a galleon).
func pirateHalf(x float64) float64 {
	switch {
	case x <= pirX0:
		return pirateBeam * 0.8
	case x < pirXs:
		k := (x - pirX0) / (pirXs - pirX0)
		return pirateBeam * (0.8 + 0.2*math.Sin(math.Pi/2*k))
	case x <= pirX1:
		return pirateBeam
	case x >= pirTip:
		return 0
	}
	k := (x - pirX1) / (pirTip - pirX1)
	return pirateBeam * math.Pow(1-k*k, 0.6)
}

// pirateShape: the walkable outline of the party (deck, gangplank and dock); everything outside is the sea.
func pirateShape(x, y, g float64) bool {
	return pirateDeck(x, y, g) || pirPlank.Grow(g).Has(x, y) || pirDock.Grow(g).Has(x, y)
}

// pirateBay: is this level the pirate party (its random-mode roll too)?
func pirateBay(def *LevelDef) bool { return def != nil && def.Title == pirateTitle }

// pirateRails: the invisible solid strips of the two castle rails, open at the stairs (the rails themselves are
// painted in the background). Plain walls: no door is drawn in the openings.
func pirateRails() []Wall {
	var out []Wall
	add := func(x float64, gaps [2][2]float64) {
		y := pirTop
		for _, gp := range gaps {
			out = append(out, Wall{R(x, y, pirRail, gp[0]-y), WallVoid})
			y = gp[1]
		}
		out = append(out, Wall{R(x, y, pirRail, pirBot-y), WallVoid})
	}
	add(pirQD, pirQDStairs)
	add(pirFC, pirFCStairs)
	return out
}

func genPirate(rng *rand.Rand) *LevelDef {
	doorLog = nil
	d := &LevelDef{
		Title: pirateTitle, Intro: "Ron, cañones y un capitán que no sabe nadar.",
		W: 960, H: 540, Sky: pirateSky, Police: "car", Transit: "sea", Day: true, Tint: color.RGBA{14, 22, 60, 40},
		CarFrom: Vec{1040, 528}, CarTo: Vec{600, 528}, ParkX0: 400, ParkX1: 600, LaneOff: 6,
		Start: Vec{548, 376}, Guests: 44 + rng.Intn(6), CellSize: 16, Shape: pirateShape,
	}
	d.Floors = []Floor{
		F(0, pirSea, 960, 540-pirSea, "bay"),
		{R: Rect{pirX0, pirTop, pirTip - pirX0, pirBot - pirTop}, Kind: "galleon"},
		{R: pirPlank, Kind: "galleon"},
		{R: pirDock, Kind: "galleon"},
	}
	d.Walls = append(pirateRails(), voidWalls(pirateShape, d.W, d.H)...)

	var props []PropInst
	pl := &genPlacer{rng: rng, out: &props}
	jx := func(n int) float64 { return float64(rng.Intn(2*n+1) - n) } // a few pixels of jitter for the loose things

	// the quarterdeck (the raised stern): the captain's cabin against the transom, the giant helm, the captain's
	// table, the mizzen mast, the fiddler, the talking parrot, a chest to hide in and the lanterns
	pl.at("pcabin", 138, 304, 0)
	pl.at("phelm", 196, 300, 0)
	pl.at("pcaptable", 196, 238, 0)
	pl.at("pmast", 226, 372, 2) // furled black sails
	pl.at("pparrot", 240, 268, 0)
	pl.at("pchest", 134, 356, rng.Intn(2))
	pl.at("plantern", 150, 186, 0)
	pl.at("plantern", 112, 340, 0)

	// the main deck: the DJ, the main mast with its black sail and the flag, cannons on both sides, the open hold with
	// the rum, the treasure wheel, the cage, the plank to walk, barrels, ropes and the net
	pl.at("dj", 340, 206, 0)
	pl.at("speaker", 300, 214, 0)
	pl.at("speaker", 394, 204, 0)
	pl.at("pmast", 480, 296, 0) // the main mast: the big black sail and the skull flag
	pl.at("pmast", 640, 268, 2)
	for _, x := range []float64{456, 560, 664} {
		pl.at("pcannon", x, 176, 0) // pointing out over the north rail
	}
	for _, x := range []float64{300, 396, 588, 628} {
		pl.at("pcannonr", x, 396, 1) // pointing out over the south rail (run out: no room behind it to light it)
	}
	pl.at("pplank", 420, 170, 0) // the plank to walk, out over the north rail
	pl.at("phold", 560, 352, 0)  // the open hold: rum barrels down below
	pl.at("pwheelfort", 372, 356, 0)
	pl.at("pcage", 516, 204, 0)
	// the two rum racks are the two places to poison of the party (poisonspots.go): one near the DJ, one far from
	// it at the other end of the waist
	pl.at("prum", 300, 300, rng.Intn(2))
	pl.at("prum", 668, 340, rng.Intn(2))
	pl.at("pbarrel", 452, 214+jx(2), 0)
	pl.at("pbarrel", 430, 356, 1)
	pl.at("pcoil", 404, 300+jx(3), 0)
	pl.at("pcoil", 662, 304, 1)
	pl.at("pnet", 532, 392, 0)
	pl.at("plantern", 300, 166, 0)
	pl.at("plantern", 690, 168, 0)

	// the forecastle: the anchor, a chest, barrels, a lantern and the treasure at the bow
	pl.at("panchor", 756, 268, 0)
	pl.at("pchest", 744, 330, rng.Intn(2))
	pl.at("pbarrel", 764, 204, 1)
	pl.at("ptreasure", 826, 290, 0)
	pl.at("plantern", 812, 238, 0)

	// gunpowder with dynamite (a trap) and loot spilled on the planks (pirate_more_props.go)
	pl.at("pdynamite", 560, 266, 0)
	pl.at("pdynamite", 786, 330, 0)
	pl.at("pgold", 236, 322, 0)
	pl.at("pgold", 612, 368, 1)
	pl.at("pgold", 600, 494, 0)

	// the dock: crates, a barrel, mooring posts and a lantern
	pl.at("crate", 346, 482, 0)
	pl.at("pbarrel", 374, 480, 0)
	pl.at("plantern", 634, 474, 0)

	d.Props = props
	d.Performers = []Perf{{Vec{340, 192}, "dj", DirDown}, {Vec{226, 196}, "guitar", DirDown}}
	d.Roam = []Rect{
		R(280, 228, 400, 150), // the main deck
		R(160, 316, 90, 50),   // the quarterdeck, south of the cabin
		R(120, 196, 120, 40),  // the quarterdeck, north of the cabin
		R(716, 220, 64, 100),  // the forecastle
		R(392, 464, 220, 32),  // the dock
		R(480, 168, 200, 40),  // along the north rail
	}
	d.Dance = []Rect{R(290, 228, 150, 56)}
	d.Guards = [][]Vec{{{300, 340}, {660, 300}}, {{170, 334}, {240, 334}}}
	d.Doors = append(d.Doors, doorLog...)
	return d
}
